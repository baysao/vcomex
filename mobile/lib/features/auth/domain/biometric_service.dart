import 'package:flutter/services.dart';
import 'package:local_auth/local_auth.dart';

/// Kết quả xác thực sinh trắc học — mọi trường hợp đều map thành kết quả rõ ràng,
/// KHÔNG bao giờ throw crash (AC-1, TC_AUTH_004).
enum BiometricResult { success, notAvailable, denied, failed }

extension BiometricResultX on BiometricResult {
  bool get isSuccess => this == BiometricResult.success;
}

/// Bọc `local_auth` — FaceID / TouchID / Vân tay thiết bị.
///
/// Không log tham số nhạy cảm (FCom Rule #6).
class BiometricService {
  BiometricService({LocalAuthentication? localAuthentication})
      : _auth = localAuthentication ?? LocalAuthentication();

  final LocalAuthentication _auth;

  /// Thiết bị có hỗ trợ sinh trắc học và đã cài đặt/sẵn sàng không?
  Future<bool> canAuthenticate() async {
    try {
      final canCheck = await _auth.canCheckBiometrics;
      final supported = await _auth.isDeviceSupported();
      return canCheck && supported;
    } on PlatformException {
      return false;
    } on UnsupportedError {
      return false;
    } catch (_) {
      return false;
    }
  }

  /// Danh sách loại sinh trắc học khả dụng — dùng cho icon theo platform
  /// (FaceID iOS / vân tay Android).
  Future<List<BiometricType>> availableBiometrics() async {
    try {
      return await _auth.getAvailableBiometrics();
    } catch (_) {
      return const <BiometricType>[];
    }
  }

  /// Gọi prompt xác thực của hệ điều hành; map mọi lỗi thành kết quả rõ ràng.
  Future<BiometricResult> authenticate() async {
    if (!await canAuthenticate()) {
      return BiometricResult.notAvailable;
    }
    try {
      final ok = await _auth.authenticate(
        localizedReason: 'Đăng nhập SACT bằng sinh trắc học',
        options: const AuthenticationOptions(stickyAuth: true),
      );
      return ok ? BiometricResult.success : BiometricResult.failed;
    } on PlatformException catch (e) {
      // NotAvailable / NotEnrolled / PasscodeNotSet → thiết bị chưa sẵn sàng.
      if (e.code == 'NotAvailable' ||
          e.code == 'NotEnrolled' ||
          e.code == 'PasscodeNotSet') {
        return BiometricResult.notAvailable;
      }
      // UserCanceled → người dùng từ chối; các lỗi còn lại → failed.
      return e.code == 'UserCanceled' ? BiometricResult.denied : BiometricResult.failed;
    } catch (_) {
      return BiometricResult.notAvailable;
    }
  }
}