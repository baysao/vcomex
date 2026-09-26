import 'dart:async';
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:fcom_mobile/app/app.dart';
import 'package:fcom_mobile/core/network/api_client.dart';
import 'package:fcom_mobile/core/notifications/push_notification_service.dart';
import 'package:fcom_mobile/features/auth/domain/biometric_service.dart';
import 'package:fcom_mobile/features/auth/domain/pin_service.dart';
import 'package:fcom_mobile/features/auth/presentation/screens/pin_verification_screen.dart';
import 'package:fcom_mobile/features/auth/providers/auth_provider.dart';
import 'package:fcom_mobile/features/settings/presentation/screens/menu_settings_screen.dart';
import 'package:fcom_mobile/features/settings/providers/settings_provider.dart';

/// Zero-delay retry để test chạy nhanh + deterministic.
const List<Duration> _zeroRetry = [Duration.zero, Duration.zero];

void main() {
  setUp(() {
    FlutterSecureStorage.setMockInitialValues(<String, String>{});
    SharedPreferences.setMockInitialValues(<String, Object>{});
  });

  group('NotificationTopic + PendingNav (HDSD 2.4.6)', () {
    test('3 topic: khớp lệnh / tiền / ký quỹ — topicName + prefKey + label',
        () {
      expect(NotificationTopic.values, hasLength(3));
      expect(NotificationTopic.orderFill.topicName, '/topics/fcom_order_fill_vn');
      expect(NotificationTopic.orderFill.label, 'Khớp lệnh');
      expect(NotificationTopic.orderFill.prefKey, 'push.topic.orderFill');
      expect(NotificationTopic.cash.topicName, '/topics/fcom_cash_vn');
      expect(NotificationTopic.cash.label, 'Giao dịch tiền');
      expect(NotificationTopic.margin.topicName, '/topics/fcom_margin_vn');
      expect(NotificationTopic.margin.label, 'Biến động ký quỹ');
    });

    test('payload → route: fills→/trade; cash/margin→/assets; lạ → null (ref giữ)',
        () {
      expect(pendingNavFor(const <String, dynamic>{'type': 'fills', 'ref': 'DF123'})?.route,
          '/trade');
      expect(pendingNavFor(const <String, dynamic>{'type': 'fills', 'ref': 'DF123'})?.refId,
          'DF123');
      expect(pendingNavFor(const <String, dynamic>{'type': 'cash'})?.route, '/assets');
      expect(pendingNavFor(const <String, dynamic>{'type': 'margin'})?.route, '/assets');
      expect(pendingNavFor(const <String, dynamic>{'type': 'price_alert'}), isNull);
      expect(pendingNavFor(const <String, dynamic>{}), isNull);
    });
  });

  group('PushNotificationService (retry ≤3, FCM stub trong debug)', () {
    PushNotificationService service({Future<bool> Function(NotificationTopic, bool)? changer}) {
      return PushNotificationService(
        debug: true,
        fixedToken: 'tok-1',
        retryDelays: _zeroRetry,
        topicChanger: changer,
      );
    }

    test('retry: thành công ở lần 2 sau 2 lần fail → trả kết quả, đúng 3 attempt',
        () async {
      final svc = service();
      var attempts = 0;
      final result = await svc.retry<String>(() async {
        attempts++;
        if (attempts < 3) throw Exception('fcm down');
        return 'ok';
      });
      expect(result, 'ok');
      expect(attempts, PushNotificationService.maxAttempts);
    });

    test('retry: toàn bộ fail → null + đúng maxAttempts lần gọi', () async {
      final svc = service();
      var attempts = 0;
      final result = await svc.retry<String>(() async {
        attempts++;
        throw Exception('fcm down');
      });
      expect(result, isNull);
      expect(attempts, PushNotificationService.maxAttempts);
    });

    test('setTopicEnabled bật/tắt thành công → cập nhật tập + 1 lần gọi hook',
        () async {
      final calls = <String>[];
      final svc = service(changer: (t, e) async {
        calls.add('${t.name}:$e');
        return true;
      });
      expect(await svc.setTopicEnabled(NotificationTopic.cash, true), isTrue);
      expect(await svc.setTopicEnabled(NotificationTopic.cash, false), isTrue);
      expect(calls, <String>['cash:true', 'cash:false']);
      expect(svc.enabledTopicCount, 0);
    });

    test('setTopicEnabled thất bại → false + KHÔNG cập nhật tập + retry hết 3',
        () async {
      var attempts = 0;
      final svc = service(changer: (t, e) async {
        attempts++;
        throw Exception('subscribe fail');
      });
      expect(await svc.setTopicEnabled(NotificationTopic.orderFill, true), isFalse);
      expect(svc.enabledTopicCount, 0);
      expect(attempts, PushNotificationService.maxAttempts);
    });

    test('init debug → stub token + đăng ký topic đang bật (1 lần)', () async {
      final calls = <String>[];
      final svc = service(changer: (t, e) async {
        calls.add('${t.name}:$e');
        return true;
      });
      final ok = await svc.init(topicsEnabled: const <NotificationTopic, bool>{
        NotificationTopic.orderFill: true,
        NotificationTopic.cash: false,
        NotificationTopic.margin: true,
      });
      expect(ok, isTrue);
      expect(svc.initSucceeded, isTrue);
      expect(svc.lastToken, 'tok-1');
      // orderFill + margin (2 topic BẬT) được đăng ký.
      expect(svc.enabledTopicCount, 2);
      expect(calls.where((c) => c.endsWith(':true')), hasLength(2));

      // lần 2 init → KHÔNG chạy lại (tổng calls không tăng).
      final again = await svc.init(topicsEnabled: const <NotificationTopic, bool>{
        NotificationTopic.orderFill: true,
      });
      expect(again, isTrue);
      expect(calls.where((c) => c.endsWith(':true')), hasLength(2));
    });

    test('chạm thông báo → PendingNav đẩy vào stream (payload {type, ref})',
        () async {
      final svc = service();
      final completer = Completer<PendingNav>();
      final sub = svc.pendingNavStream.listen(completer.complete);
      svc.handleTapFromPayload(
          jsonEncode(<String, dynamic>{'type': 'fills', 'ref': 'DF12345'}));
      final nav = await completer.future;
      expect(nav.route, '/trade');
      expect(nav.refId, 'DF12345');
      await sub.cancel();
    });
  });

  group('notificationPrefsProvider (persist + toggle, retry)', () {
    Future<ProviderContainer> pumpPrefs(
      WidgetTester tester,
      PushNotificationService svc,
    ) async {
      final container = ProviderContainer(
        overrides: <Override>[pushServiceProvider.overrideWithValue(svc)],
      );
      addTearDown(container.dispose);
      // Tạo notifier → constructor chạy restoreAndInit; pumpAndSettle đợi async
      // hoàn tất trước khi assert (deterministic hơn pumpEventQueue).
      container.read(notificationPrefsProvider);
      await tester.pumpAndSettle();
      return container;
    }

    testWidgets('restore: đọc lựa chọn đã lưu (cash/margin OFF), orderFill giữ default ON',
        (tester) async {
      SharedPreferences.setMockInitialValues(<String, Object>{
        'push.topic.cash': false,
        'push.topic.margin': false,
      });
      final container = await pumpPrefs(
        tester,
        PushNotificationService(debug: true, retryDelays: _zeroRetry),
      );
      final prefs = container.read(notificationPrefsProvider);
      expect(prefs.enabledFor(NotificationTopic.orderFill), isTrue);
      expect(prefs.enabledFor(NotificationTopic.cash), isFalse);
      expect(prefs.enabledFor(NotificationTopic.margin), isFalse);
    });

    testWidgets('toggle thành công → state + shared_preferences, đúng 1 lần gọi hook',
        (tester) async {
      final calls = <String>[];
      final container = await pumpPrefs(
        tester,
        PushNotificationService(
          debug: true,
          retryDelays: _zeroRetry,
          topicChanger: (t, e) async {
            calls.add('${t.name}:$e');
            return true;
          },
        ),
      );
      await container
          .read(notificationPrefsProvider.notifier)
          .toggle(NotificationTopic.cash, false);

      expect(container.read(notificationPrefsProvider).enabledFor(NotificationTopic.cash),
          isFalse);
      expect(container.read(notificationPrefsProvider).syncingTopic, isNull);
      expect(container.read(notificationPrefsProvider).errorMessage, isNull);
      final stored = await SharedPreferences.getInstance();
      expect(stored.getBool('push.topic.cash'), isFalse);
      expect(calls.where((c) => c == 'cash:false'), hasLength(1));
    });

    testWidgets('toggle thất bại → errorMessage + GIỮ giá trị cũ + retry hết 3',
        (tester) async {
      var phase = 'init';
      var initCalls = 0;
      var toggleCalls = 0;
      final container = await pumpPrefs(
        tester,
        PushNotificationService(
          debug: true,
          retryDelays: _zeroRetry,
          topicChanger: (t, e) async {
            if (phase == 'init') {
              initCalls++;
              throw Exception('init fail');
            }
            toggleCalls++;
            throw Exception('toggle fail');
          },
        ),
      );
      // Init đã hoàn tất: 3 topic × 3 retry = 9 lần gọi thất bại (không ảnh
      // hưởng state UI — init chỉ đăng ký, không set error).
      expect(initCalls, 9);
      phase = 'toggle';

      await container
          .read(notificationPrefsProvider.notifier)
          .toggle(NotificationTopic.orderFill, false);

      expect(container.read(notificationPrefsProvider).errorMessage, isNotNull);
      expect(container.read(notificationPrefsProvider).errorMessage,
          contains('Khớp lệnh'));
      // Giữ giá trị cũ (ON).
      expect(container.read(notificationPrefsProvider).enabledFor(NotificationTopic.orderFill),
          isTrue);
      expect(toggleCalls, PushNotificationService.maxAttempts);
      expect(container.read(notificationPrefsProvider).syncingTopic, isNull);
    });

    testWidgets('clearError → errorMessage null', (tester) async {
      final container = await pumpPrefs(
        tester,
        PushNotificationService(
          debug: true,
          retryDelays: _zeroRetry,
          topicChanger: (t, e) async => throw Exception('fail'),
        ),
      );
      container.read(notificationPrefsProvider.notifier).clearError();
      expect(container.read(notificationPrefsProvider).errorMessage, isNull);
    });
  });

  group('settingsProvider (ngôn ngữ / theme / biometric)', () {
    testWidgets('default: VI + Tối + biometric OFF', (tester) async {
      final container = ProviderContainer();
      addTearDown(container.dispose);
      container.read(settingsProvider); // construct → restore()
      await tester.pumpAndSettle();
      final s = container.read(settingsProvider);
      expect(s.language, AppLanguage.vi);
      expect(s.themeMode, ThemeMode.dark);
      expect(s.biometricEnabled, isFalse);
    });

    testWidgets('restore: đọc lựa chọn đã lưu (en/light/true)', (tester) async {
      SharedPreferences.setMockInitialValues(<String, Object>{
        'app.language': 'en',
        'app.theme': 'light',
        'app.biometric': true,
      });
      final container = ProviderContainer();
      addTearDown(container.dispose);
      container.read(settingsProvider); // construct → restore()
      await tester.pumpAndSettle();
      final s = container.read(settingsProvider);
      expect(s.language, AppLanguage.en);
      expect(s.themeMode, ThemeMode.light);
      expect(s.biometricEnabled, isTrue);
    });

    testWidgets('setLanguage / setThemeMode / setBiometricEnabled → state + persist',
        (tester) async {
      final container = ProviderContainer();
      addTearDown(container.dispose);
      final notifier = container.read(settingsProvider.notifier);

      await notifier.setLanguage(AppLanguage.en);
      await notifier.setThemeMode(ThemeMode.light);
      await notifier.setBiometricEnabled(true);

      final s = container.read(settingsProvider);
      expect(s.language, AppLanguage.en);
      expect(s.themeMode, ThemeMode.light);
      expect(s.biometricEnabled, isTrue);

      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getString('app.language'), 'en');
      expect(prefs.getString('app.theme'), 'light');
      expect(prefs.getBool('app.biometric'), isTrue);
    });
  });

  // ── Task 2 UI: MenuSettingsScreen /menu (AC-2, HDSD 2.4.6) ──

  Future<ProviderContainer> pumpMenu(
    WidgetTester tester, {
    Future<bool> Function(NotificationTopic topic, bool enabled)? topicChanger,
    BiometricService? biometrics,
  }) async {
    tester.view.physicalSize = const Size(1080, 2600);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    final container = ProviderContainer(
      overrides: <Override>[
        pushServiceProvider.overrideWithValue(PushNotificationService(
          debug: true,
          fixedToken: 'tok-1',
          retryDelays: _zeroRetry,
          topicChanger:
              topicChanger ?? (t, e) async => true,
        )),
        if (biometrics != null)
          biometricServiceProvider.overrideWithValue(biometrics),
      ],
    );
    addTearDown(container.dispose);

    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: const MaterialApp(home: MenuSettingsScreen()),
      ),
    );
    await tester.pumpAndSettle();
    return container;
  }

  group('MenuSettingsScreen /menu (AC-2)', () {
    testWidgets('Hiển thị đủ sections: header + bảo mật + ngôn ngữ + thông báo '
        '+ chế độ nền + đăng xuất', (tester) async {
      await pumpMenu(tester);

      expect(find.text('Menu'), findsOneWidget); // AppBar
      expect(find.text('Tài khoản TVKD'), findsOneWidget);
      expect(find.text('045C001234.01'), findsOneWidget);
      expect(find.text('Đổi mã PIN'), findsOneWidget);
      expect(find.text('Sinh trắc học'), findsOneWidget);
      expect(find.text('Ngôn ngữ'), findsOneWidget);
      expect(find.text('Tiếng Việt'), findsOneWidget);
      expect(find.text('English'), findsOneWidget);
      expect(find.text('Cài đặt thông báo'), findsOneWidget);
      expect(find.text('Khớp lệnh'), findsOneWidget);
      expect(find.text('Giao dịch tiền'), findsOneWidget);
      expect(find.text('Biến động ký quỹ'), findsOneWidget);
      expect(find.text('Chế độ nền'), findsOneWidget);
      expect(find.text('Chế độ sáng'), findsOneWidget);
      expect(find.text('Đăng xuất'), findsOneWidget);
    });

    testWidgets('Ngôn ngữ: chọn English → persist app.language + tick', (tester) async {
      final container = await pumpMenu(tester);

      await tester.tap(find.text('English'));
      await tester.pumpAndSettle();

      expect(container.read(settingsProvider).language, AppLanguage.en);
      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getString('app.language'), 'en');
      // Đúng 1 radio có tick.
      expect(find.byIcon(Icons.radio_button_checked), findsOneWidget);
    });

    testWidgets('Chế độ nền: bật Chế độ sáng → themeMode light + persist',
        (tester) async {
      final container = await pumpMenu(tester);

      await tester.tap(find.text('Chế độ sáng'));
      await tester.pumpAndSettle();

      expect(container.read(settingsProvider).themeMode, ThemeMode.light);
      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getString('app.theme'), 'light');
      final tile = tester.widget<SwitchListTile>(
          find.widgetWithText(SwitchListTile, 'Chế độ sáng'));
      expect(tile.value, isTrue);
    });

    testWidgets('Thông báo: tắt "Giao dịch tiền" → unsubscribe topic + persist',
        (tester) async {
      final calls = <String>[];
      final container = await pumpMenu(
        tester,
        topicChanger: (t, e) async {
          calls.add('${t.name}:$e');
          return true;
        },
      );
      // Init đã đăng ký 3 topic mặc định.
      expect(calls.where((c) => c.endsWith(':true')), hasLength(3));

      await tester.tap(find.text('Giao dịch tiền'));
      await tester.pumpAndSettle();

      expect(container.read(notificationPrefsProvider).enabledFor(NotificationTopic.cash),
          isFalse);
      expect(calls, contains('cash:false'));
      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getBool('push.topic.cash'), isFalse);
    });

    testWidgets('Thông báo thất bại → lỗi inline + switch GIỮ nguyên ON',
        (tester) async {
      final container = await pumpMenu(
        tester,
        topicChanger: (t, e) async {
          if (e == false) throw Exception('server down');
          return true;
        },
      );

      await tester.tap(find.text('Giao dịch tiền'));
      await tester.pumpAndSettle();

      expect(
          find.textContaining('Không thể cập nhật thông báo'), findsOneWidget);
      expect(container.read(notificationPrefsProvider).enabledFor(NotificationTopic.cash),
          isTrue);
      final tile = tester.widget<SwitchListTile>(
          find.widgetWithText(SwitchListTile, 'Giao dịch tiền'));
      expect(tile.value, isTrue);
    });

    testWidgets('Sinh trắc học: bật → xác thực thiết bị OK → persist true',
        (tester) async {
      final biometrics = _FakeBiometricService(supported: true, success: true);
      final container = await pumpMenu(tester, biometrics: biometrics);

      await tester.tap(find.text('Sinh trắc học'));
      await tester.pumpAndSettle();

      expect(biometrics.authenticateCalls, 1);
      expect(container.read(settingsProvider).biometricEnabled, isTrue);
      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getBool('app.biometric'), isTrue);
    });

    testWidgets('Sinh trắc học: xác thực thất bại → KHÔNG bật + SnackBar',
        (tester) async {
      final biometrics = _FakeBiometricService(supported: true, success: false);
      final container = await pumpMenu(tester, biometrics: biometrics);

      await tester.tap(find.text('Sinh trắc học'));
      await tester.pumpAndSettle();

      expect(container.read(settingsProvider).biometricEnabled, isFalse);
      expect(find.text('Xác thực sinh trắc học không thành công'), findsOneWidget);
      await tester.pump(const Duration(seconds: 5)); // flush SnackBar
    });

    testWidgets('Đổi mã PIN (chưa có PIN): thẳng sheet đặt PIN mới, 2 lần khớp '
        '→ setPin + snackbar', (tester) async {
      await pumpMenu(tester);

      await tester.tap(find.text('Đổi mã PIN'));
      await tester.pumpAndSettle();

      // Chưa đặt PIN → bỏ qua xác minh, mở thẳng sheet.
      expect(find.byType(PinVerificationScreen), findsNothing);
      expect(find.text('Nhập mã PIN mới'), findsOneWidget);

      for (final d in <String>['1', '2', '3', '4', '5', '6']) {
        await tester.tap(find.text(d));
        await tester.pump();
      }
      expect(find.text('Nhập lại mã PIN mới'), findsOneWidget);

      for (final d in <String>['1', '2', '3', '4', '5', '6']) {
        await tester.tap(find.text(d));
        await tester.pump();
      }
      await tester.pumpAndSettle();

      expect(find.text('Đã đổi mã PIN thành công'), findsOneWidget);
      expect(await PinService().verifyPin('123456'), isTrue);
      await tester.pump(const Duration(seconds: 5)); // flush SnackBar
    });

    testWidgets('Đổi mã PIN: nhập lại không khớp → lỗi + pad reset (chưa set PIN)',
        (tester) async {
      await pumpMenu(tester);

      await tester.tap(find.text('Đổi mã PIN'));
      await tester.pumpAndSettle();

      for (final d in <String>['1', '2', '3', '4', '5', '6']) {
        await tester.tap(find.text(d));
        await tester.pump();
      }
      for (final d in <String>['6', '5', '4', '3', '2', '1']) {
        await tester.tap(find.text(d));
        await tester.pump();
      }
      await tester.pump();

      expect(find.textContaining('không khớp'), findsOneWidget);
      // Nhập lại đúng → vẫn nhập được (pad đã reset), PIN chưa được set.
      expect(await PinService().hasPin(), isFalse);
    });

    testWidgets('Đổi mã PIN (đã có PIN): xác minh PIN hiện tại trước',
        (tester) async {
      await PinService().setPin('111111');
      await pumpMenu(tester);

      await tester.tap(find.text('Đổi mã PIN'));
      await tester.pumpAndSettle();

      expect(find.byType(PinVerificationScreen), findsOneWidget);
    });

    testWidgets('Đăng xuất: dialog xác nhận → logout xoá token (session an toàn)',
        (tester) async {
      FlutterSecureStorage.setMockInitialValues(<String, String>{
        'auth.access_token': 'token-abc',
      });
      final container = await pumpMenu(tester);
      // Construct authProvider → restoreSession đọc token → authenticated.
      container.read(authProvider);
      await tester.pumpAndSettle();
      expect(container.read(authProvider).isAuthenticated, isTrue);

      await tester.tap(find.text('Đăng xuất'));
      await tester.pumpAndSettle();
      expect(find.text('Đăng xuất?'), findsOneWidget); // dialog

      await tester.tap(find.descendant(
        of: find.byType(AlertDialog),
        matching: find.text('Đăng xuất'),
      ));
      await tester.pumpAndSettle();

      expect(container.read(authProvider).isAuthenticated, isFalse);
      expect(
        await container.read(secureStorageProvider).read(key: 'auth.access_token'),
        isNull,
      );
    });
  });

  group('Router smoke /menu (AC-3)', () {
    testWidgets('Sau đăng nhập, tab Menu = MenuSettingsScreen; themeMode áp dụng',
        (tester) async {
      tester.view.physicalSize = const Size(1080, 2600);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);

      await tester.pumpWidget(
        ProviderScope(
          overrides: <Override>[
            apiClientProvider.overrideWithValue(_SettingsStubApiClient()),
            pushServiceProvider.overrideWithValue(PushNotificationService(
              debug: true,
              retryDelays: _zeroRetry,
            )),
          ],
          child: const FcomApp(),
        ),
      );
      await tester.pumpAndSettle();

      // Chưa đăng nhập → Auth Guard redirect /login.
      expect(find.byType(MenuSettingsScreen), findsNothing);

      await tester.enterText(
        find.widgetWithText(TextFormField, 'Tên đăng nhập'),
        'trader01',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Mật khẩu'),
        'Secret!123',
      );
      await tester.tap(find.widgetWithText(FilledButton, 'Đăng nhập'));
      await tester.pumpAndSettle();

      await tester.tap(find.descendant(
        of: find.byType(BottomNavigationBar),
        matching: find.text('Menu'),
      ));
      await tester.pumpAndSettle();

      expect(find.byType(MenuSettingsScreen), findsOneWidget);
      expect(find.text('Tài khoản TVKD'), findsOneWidget);

      // Chuyển chế độ sáng → FcomApp (MaterialApp.router) đổi themeMode.
      await tester.tap(find.text('Chế độ sáng'));
      await tester.pumpAndSettle();
      final materialApp = tester.widget<MaterialApp>(find.byType(MaterialApp));
      expect(materialApp.themeMode, ThemeMode.light);
    });
  });
}

/// BiometricService giả — kiểm soát hỗ trợ/kết quả trong test.
class _FakeBiometricService extends BiometricService {
  _FakeBiometricService({required this.supported, required this.success});

  final bool supported;
  final bool success;
  int authenticateCalls = 0;

  @override
  Future<bool> canAuthenticate() async => supported;

  @override
  Future<BiometricResult> authenticate() async {
    authenticateCalls++;
    return success ? BiometricResult.success : BiometricResult.denied;
  }
}

/// ApiClient stub cho router smoke: /auth/login trả token; GET → null (seeds).
class _SettingsStubApiClient extends ApiClient {
  @override
  Future<T?> getData<T>(
    String path, {
    Map<String, dynamic>? queryParameters,
    required T Function(dynamic data) decoder,
  }) async {
    return null;
  }

  @override
  Future<T?> postData<T>(
    String path, {
    Object? body,
    required T Function(dynamic data) decoder,
  }) async {
    if (path == '/auth/login') {
      return decoder(<String, dynamic>{
        'accessToken': 'test-access-token',
        'refreshToken': 'test-refresh-token',
      });
    }
    throw ApiException('NOT_FOUND', 'Endpoint not stubbed: $path');
  }
}