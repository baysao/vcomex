import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../../../../core/network/api_client.dart';
import '../domain/biometric_service.dart';
import '../domain/pin_service.dart';

/// Trạng thái xác thực của người dùng.
enum AuthStatus { unauthenticated, authenticated, pinRequired }

class AuthState {
  const AuthState({
    this.status = AuthStatus.unauthenticated,
    this.errorMessage,
    this.pinVerified = false,
  });

  final AuthStatus status;
  final String? errorMessage;
  final bool pinVerified;

  bool get isAuthenticated => status == AuthStatus.authenticated;

  AuthState copyWith({
    AuthStatus? status,
    String? Function()? errorMessage,
    bool? pinVerified,
  }) {
    return AuthState(
      status: status ?? this.status,
      errorMessage: errorMessage != null ? errorMessage() : this.errorMessage,
      pinVerified: pinVerified ?? this.pinVerified,
    );
  }
}

final secureStorageProvider = Provider<FlutterSecureStorage>(
  (ref) => const FlutterSecureStorage(),
);

final pinServiceProvider = Provider<PinService>(
  (ref) => PinService(storage: ref.watch(secureStorageProvider)),
);

final biometricServiceProvider = Provider<BiometricService>(
  (ref) => BiometricService(),
);

final apiClientProvider = Provider<ApiClient>(
  (ref) => ApiClient(),
);

final authProvider = StateNotifierProvider<AuthStateNotifier, AuthState>((ref) {
  return AuthStateNotifier(
    storage: ref.watch(secureStorageProvider),
    biometrics: ref.watch(biometricServiceProvider),
    api: ref.watch(apiClientProvider),
  );
});

/// Quản lý xác thực: login mật khẩu, sinh trắc học, khôi phục phiên, logout.
///
/// Không giữ secret trong state public; không log token/pin (FCom Rule #6).
class AuthStateNotifier extends StateNotifier<AuthState> {
  AuthStateNotifier({
    required this.storage,
    required BiometricService biometrics,
    required ApiClient api,
  })  : _biometrics = biometrics,
        _api = api,
        super(const AuthState()) {
    restoreSession();
  }

  static const accessTokenKey = 'auth.access_token';
  static const refreshTokenKey = 'auth.refresh_token';

  final FlutterSecureStorage storage;

  final BiometricService _biometrics;
  final ApiClient _api;

  /// Khôi phục phiên từ token đã lưu (Keystore/Keychain).
  Future<void> restoreSession() async {
    try {
      final token = await storage.read(key: accessTokenKey);
      if (token != null && token.isNotEmpty) {
        state = const AuthState(status: AuthStatus.authenticated);
      }
    } catch (_) {
      // Storage không khả dụng — coi như chưa đăng nhập.
    }
  }

  /// Đăng nhập bằng tài khoản/mật khẩu qua `/auth/login` (envelope FCom).
  /// Trong test dùng mock `ApiClient` — luồng mạng thật khi có backend.
  Future<void> login(String username, String password) async {
    if (username.isEmpty || password.isEmpty) {
      state = state.copyWith(
        errorMessage: () => 'Vui lòng nhập tài khoản và mật khẩu',
      );
      return;
    }
    try {
      final data = await _api.postData<dynamic>(
        '/auth/login',
        body: <String, dynamic>{
          'username': username,
          'password': password,
        },
        decoder: (dynamic data) => data,
      );
      final accessToken = _readToken(data, 'accessToken');
      if (accessToken == null || accessToken.isEmpty) {
        state = state.copyWith(
          errorMessage: () => 'Phản hồi đăng nhập không hợp lệ',
        );
        return;
      }
      await storage.write(key: accessTokenKey, value: accessToken);
      final refreshToken = _readToken(data, 'refreshToken');
      if (refreshToken != null && refreshToken.isNotEmpty) {
        await storage.write(key: refreshTokenKey, value: refreshToken);
      }
      state = const AuthState(status: AuthStatus.authenticated);
    } on ApiException catch (e) {
      state = state.copyWith(errorMessage: () => e.message);
    } catch (_) {
      state = state.copyWith(errorMessage: () => 'Không thể kết nối máy chủ');
    }
  }

  /// Quick-login sinh trắc học (TC_AUTH_004).
  Future<void> authenticateWithBiometrics() async {
    final result = await _biometrics.authenticate();
    if (result.isSuccess) {
      state = const AuthState(status: AuthStatus.authenticated);
    } else {
      state = state.copyWith(
        errorMessage: () => 'Xác thực sinh trắc học không thành công',
      );
    }
  }

  /// Yêu cầu nhập PIN trước thao tác quan trọng.
  void markPinRequired() => state = state.copyWith(status: AuthStatus.pinRequired);

  /// Xác nhận đã qua xác thực PIN trong phiên.
  void markPinVerified() => state = state.copyWith(pinVerified: true);

  /// Đăng xuất — xoá token, về trạng thái chưa đăng nhập.
  Future<void> logout() async {
    try {
      await storage.delete(key: accessTokenKey);
      await storage.delete(key: refreshTokenKey);
    } catch (_) {
      // Bỏ qua — vẫn đổi state.
    }
    state = const AuthState();
  }

  String? _readToken(dynamic data, String key) {
    if (data is Map<String, dynamic>) {
      final value = data[key];
      return value is String ? value : null;
    }
    return null;
  }
}