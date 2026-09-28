import 'dart:async';
import 'dart:convert';

import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// Loại thông báo push — mỗi loại map 1 topic FCM (HDSD 2.4.6).
enum NotificationTopic {
  orderFill('fcom_order_fill_vn', 'Khớp lệnh'),
  cash('fcom_cash_vn', 'Giao dịch tiền'),
  margin('fcom_margin_vn', 'Biến động ký quỹ');

  const NotificationTopic(this.topicSuffix, this.label);

  /// Phần đuôi tên topic — topic đầy đủ là `/topics/<suffix>`.
  final String topicSuffix;
  final String label;

  String get topicName => '/topics/$topicSuffix';

  /// Key shared_preferences lưu bật/tắt (HDSD 2.4.6).
  String get prefKey => 'push.topic.$name';
}

/// Điều hướng đang chờ sau khi người dùng chạm thông báo (HDSD 2.4.6).
///
/// Backend gửi payload `{type, ref}`; client map thành route nhưng CHƯA tự
/// điều hướng — cần màn hình chi tiết lệnh/giao dịch (để lại UNIFY).
class PendingNav {
  const PendingNav({required this.route, this.refId});

  final String route;
  final String? refId;
}

/// Map payload push → route: `fills` → /trade; `cash`/`margin` → /assets.
PendingNav? pendingNavFor(Map<String, dynamic> data) {
  final type = data['type'];
  final String route;
  if (type == 'fills') {
    route = '/trade';
  } else if (type == 'cash' || type == 'margin') {
    route = '/assets';
  } else {
    return null;
  }
  return PendingNav(route: route, refId: data['ref'] as String?);
}

/// Background handler tối thiểu khi app bị kill (FcmApp).
///
/// KHÔNG log payload (Rule #6) — chỉ ghi `type` không nhạy cảm để đối chiếu
/// backend; đẩy thông báo hệ thống đã do FCM xử lý sẵn.
@pragma('vm:entry-point')
Future<void> fcmBackgroundHandler(RemoteMessage message) async {
  final type = message.data['type'];
  if (type is String && type.isNotEmpty) {
    debugPrint('fcm background type=$type');
  }
}

/// Bọc FCM/APNs (HDSD 2.4.6): xin quyền → token (retry ≤ 3), đăng ký/huỷ topic
/// theo loại (retry ≤ 3), foreground → local notification, tap → [PendingNav],
/// `onTokenRefresh` → re-register các topic đang bật.
///
/// - Trong `debug` (mặc định `kDebugMode`): KHÔNG chạm platform — stub token,
///   topic no-op, để analyze/test trên host an toàn khi chưa có
///   `google-services.json` (cấu hình build thật để lại UNIFY).
/// - Mọi thất bại platform map thành `false`/`null` — không crash app.
/// - Không log token thật / payload (Rule #6).
class PushNotificationService {
  PushNotificationService({
    bool? debug,
    String? fixedToken,
    List<Duration>? retryDelays,
    Future<bool> Function(NotificationTopic topic, bool enabled)? topicChanger,
    Future<bool> Function()? permissionRequester,
  })  : _debug = debug ?? kDebugMode,
        _fixedToken = fixedToken,
        _retryDelays = retryDelays ?? const [
            Duration(milliseconds: 300),
            Duration(milliseconds: 600),
          ],
        _topicChanger = topicChanger,
        _permissionRequester = permissionRequester;

  /// Retry tối đa (HDSD 2.4.6: "retry tối đa 3 lần").
  static const int maxAttempts = 3;

  /// SharedPreferences key lưu token FCM.
  static const String tokenKey = 'push.fcm_token';

  final bool _debug;
  final String? _fixedToken;
  final List<Duration> _retryDelays;

  /// Hook topic (test) — mặc định: debug no-op, production gọi FCM.
  final Future<bool> Function(NotificationTopic topic, bool enabled)?
      _topicChanger;
  final Future<bool> Function()? _permissionRequester;

  bool _initStarted = false;
  bool _initSucceeded = false;
  final Set<NotificationTopic> _enabledTopics = <NotificationTopic>{};

  /// Token FCM mới nhất — KHÔNG hiển thị/log (Rule #6); dùng đối chiếu test.
  String? lastToken;

  bool get isInitialized => _initStarted;
  bool get initSucceeded => _initSucceeded;
  int get enabledTopicCount => _enabledTopics.length;

  final StreamController<PendingNav> _pendingNav =
      StreamController<PendingNav>.broadcast();

  /// Sự kiện điều hướng chờ khi chạm thông báo.
  Stream<PendingNav> get pendingNavStream => _pendingNav.stream;

  /// Khởi tạo 1 lần (gọi lazy sau đăng nhập — Menu mở → notifier tạo).
  Future<bool> init({required Map<NotificationTopic, bool> topicsEnabled}) async {
    if (_initStarted) return _initSucceeded;
    _initStarted = true;
    for (final entry in topicsEnabled.entries) {
      if (entry.value) _enabledTopics.add(entry.key);
    }

    if (_debug) {
      lastToken = _fixedToken ?? 'stub-token';
      _initSucceeded = true;
      await _registerEnabledTopics();
      return true;
    }

    try {
      await Firebase.initializeApp();
      final messenger = FirebaseMessaging.instance;
      final granted = await (_permissionRequester?.call() ??
          _requestPermission(messenger));
      if (!granted) return false;

      lastToken = await retry<String?>(() => messenger.getToken());
      if (lastToken != null && lastToken!.isNotEmpty) {
        final prefs = await SharedPreferences.getInstance();
        await prefs.setString(tokenKey, lastToken!);
      }
      messenger.onTokenRefresh.listen(_onTokenRefreshed);
      FirebaseMessaging.onMessage.listen(_onForegroundMessage);
      FirebaseMessaging.onMessageOpenedApp.listen((message) =>
          handleTapFromPayload(_payloadString(message.data)));
      FirebaseMessaging.onBackgroundMessage(fcmBackgroundHandler);
      _initSucceeded = true;
      await _registerEnabledTopics();
      return true;
    } catch (_) {
      return false;
    }
  }

  /// Thực thi với retry ≤ [maxAttempts], backoff [retryDelays] giữa các lần.
  /// Trả kết quả thành công đầu tiên; toàn bộ thất bại → `null`.
  ///
  /// Bỏ qua sleep khi delay = 0 (test dùng backoff zero để deterministic).
  Future<T?> retry<T>(Future<T> Function() fn) async {
    for (var attempt = 0; attempt < maxAttempts; attempt++) {
      try {
        return await fn();
      } catch (_) {
        if (attempt >= maxAttempts - 1) break;
        final delay = _retryDelays[attempt];
        if (delay > Duration.zero) {
          await Future<void>.delayed(delay);
        }
      }
    }
    return null;
  }

  /// Bật/tắt 1 topic — retry ≤ 3; thành công mới cập nhật tập đang bật.
  Future<bool> setTopicEnabled(NotificationTopic topic, bool enabled) async {
    final ok = await retry(
      () => (_topicChanger ?? _defaultTopicChanger)(topic, enabled),
    );
    if (ok == true) {
      if (enabled) {
        _enabledTopics.add(topic);
      } else {
        _enabledTopics.remove(topic);
      }
    }
    return ok ?? false;
  }

  /// Xử lý chạm thông báo (payload string) → [PendingNav] vào stream.
  void handleTapFromPayload(String? payload) {
    if (payload == null || payload.isEmpty) return;
    try {
      final data = jsonDecode(payload) as Map<String, dynamic>;
      final nav = pendingNavFor(data);
      if (nav != null) _pendingNav.add(nav);
    } catch (_) {
      // Payload hỏng — bỏ qua, không log (Rule #6).
    }
  }

  Future<void> _onTokenRefreshed(String token) async {
    lastToken = token;
    try {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setString(tokenKey, token);
    } catch (_) {
      // Storage lỗi — token vẫn cập nhật trong bộ nhớ.
    }
    await _registerEnabledTopics();
  }

  Future<void> _onForegroundMessage(RemoteMessage message) async {
    final notif = message.notification;
    if (notif == null) return;
    await _showLocalNotification(message);
  }

  Future<void> _showLocalNotification(RemoteMessage message) async {
    final notif = message.notification;
    if (notif == null) return;
    final plugin = FlutterLocalNotificationsPlugin();
    const initSettings = InitializationSettings(
      android: AndroidInitializationSettings('@mipmap/ic_launcher'),
      iOS: DarwinInitializationSettings(),
    );
    await plugin.initialize(initSettings,
        onDidReceiveNotificationResponse: (response) =>
            handleTapFromPayload(response.payload));
    await plugin.show(
      notif.hashCode & 0x7fffffff,
      notif.title ?? 'SACT',
      notif.body ?? '',
      const NotificationDetails(
        android: AndroidNotificationDetails(
          'fcom_trading_channel',
          'SACT Trading',
          channelDescription: 'Khớp lệnh, giao dịch tiền và ký quỹ',
          importance: Importance.high,
          priority: Priority.high,
        ),
        iOS: DarwinNotificationDetails(),
      ),
      payload: _payloadString(message.data),
    );
  }

  Future<void> _registerEnabledTopics() async {
    for (final topic in _enabledTopics.toList()) {
      await setTopicEnabled(topic, true);
    }
  }

  Future<bool> _defaultTopicChanger(
      NotificationTopic topic, bool enabled) async {
    final messenger = FirebaseMessaging.instance;
    if (enabled) {
      await messenger.subscribeToTopic(topic.topicName);
    } else {
      await messenger.unsubscribeFromTopic(topic.topicName);
    }
    return true;
  }

  Future<bool> _requestPermission(FirebaseMessaging messenger) async {
    final settings = await messenger.requestPermission(
      alert: true,
      badge: true,
      sound: true,
    );
    final status = settings.authorizationStatus;
    return status == AuthorizationStatus.authorized ||
        status == AuthorizationStatus.provisional;
  }

  String? _payloadString(Map<String, dynamic> data) =>
      data.isEmpty ? null : jsonEncode(data);
}

/// Dịch vụ push dùng chung; override trong test bằng instance cấu hình sẵn
/// (injected `topicChanger`/`permissionRequester`, `retryDelays` ngắn).
final pushServiceProvider = Provider<PushNotificationService>(
  (ref) => PushNotificationService(),
);

/// Trạng thái bật/tắt từng topic (HDSD 2.4.6): persist shared_preferences,
/// init service 1 lần (lazy sau đăng nhập), toggle qua service (retry ≤ 3)
/// → thành công mới đổi giá trị; thất bại giữ giá trị cũ + errorMessage.
class PushPrefsState {
  const PushPrefsState({
    required this.enabled,
    this.syncingTopic,
    this.errorMessage,
  });

  /// Trạng thái từng topic — mặc định tất cả BẬT (HDSD 2.4.6).
  final Map<NotificationTopic, bool> enabled;
  final NotificationTopic? syncingTopic;
  final String? errorMessage;

  bool enabledFor(NotificationTopic topic) => enabled[topic] ?? true;

  PushPrefsState copyWith({
    Map<NotificationTopic, bool>? enabled,
    NotificationTopic? Function()? syncingTopic,
    String? Function()? errorMessage,
  }) {
    return PushPrefsState(
      enabled: enabled ?? this.enabled,
      syncingTopic: syncingTopic != null ? syncingTopic() : this.syncingTopic,
      errorMessage: errorMessage != null ? errorMessage() : this.errorMessage,
    );
  }
}

final notificationPrefsProvider =
    StateNotifierProvider<PushPrefsNotifier, PushPrefsState>((ref) {
  return PushPrefsNotifier(ref.watch(pushServiceProvider));
});

class PushPrefsNotifier extends StateNotifier<PushPrefsState> {
  PushPrefsNotifier(this._service)
      : super(PushPrefsState(
          enabled: <NotificationTopic, bool>{
            for (final topic in NotificationTopic.values) topic: true,
          },
        )) {
    restoreAndInit();
  }

  final PushNotificationService _service;

  /// Đọc lựa chọn đã lưu + khởi tạo service (đăng ký topic đang bật).
  Future<void> restoreAndInit() async {
    final prefs = await SharedPreferences.getInstance();
    final restored = <NotificationTopic, bool>{...state.enabled};
    for (final topic in NotificationTopic.values) {
      final saved = prefs.getBool(topic.prefKey);
      if (saved != null) restored[topic] = saved;
    }
    if (!mounted) return;
    state = state.copyWith(enabled: restored);
    await _service.init(topicsEnabled: restored);
  }

  /// Bật/tắt 1 topic: syncing → service (retry ≤ 3) → thành công mới persist
  /// + cập nhật state; thất bại → errorMessage + giữ giá trị cũ.
  Future<void> toggle(NotificationTopic topic, bool value) async {
    if (state.syncingTopic != null) return;
    state = state.copyWith(
      syncingTopic: () => topic,
      errorMessage: () => null,
    );
    final ok = await _service.setTopicEnabled(topic, value);
    if (!mounted) return;
    if (ok) {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setBool(topic.prefKey, value);
      if (!mounted) return;
      state = state.copyWith(
        enabled: <NotificationTopic, bool>{...state.enabled, topic: value},
        syncingTopic: () => null,
      );
    } else {
      state = state.copyWith(
        syncingTopic: () => null,
        errorMessage: () =>
            'Không thể cập nhật thông báo "${topic.label}". Vui lòng thử lại.',
      );
    }
  }

  void clearError() => state = state.copyWith(errorMessage: () => null);
}