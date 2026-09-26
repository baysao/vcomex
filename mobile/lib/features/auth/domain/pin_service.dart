import 'dart:convert';
import 'dart:math';

import 'package:crypto/crypto.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

/// Lưu trữ PIN giao dịch an toàn — SHA-256(salt:pin) với salt 16 bytes ngẫu nhiên,
/// lưu qua `flutter_secure_storage` (Keystore/Keychain, hardware-backed).
///
/// TUYỆT ĐỐI không lưu / log PIN plaintext (FCom Rule #6); không dùng MD5.
class PinService {
  PinService({FlutterSecureStorage? storage})
      : _storage = storage ?? const FlutterSecureStorage();

  /// Keys dùng chung với test (`auth_test.dart`).
  static const saltKey = 'auth.pin.salt';
  static const hashKey = 'auth.pin.hash';

  final FlutterSecureStorage _storage;

  /// Đã từng đặt PIN chưa?
  Future<bool> hasPin() async {
    final hash = await _storage.read(key: hashKey);
    return hash != null && hash.isNotEmpty;
  }

  /// Tạo salt mới + lưu SHA-256(salt:pin).
  Future<void> setPin(String pin) async {
    if (pin.isEmpty) {
      throw ArgumentError.value(pin, 'pin', 'PIN không được rỗng');
    }
    final salt = _generateSalt();
    await _storage.write(key: saltKey, value: salt);
    await _storage.write(key: hashKey, value: _hash(salt, pin));
  }

  /// Xác thực PIN — so sánh băm theo thời gian hằng số (chống timing attack).
  Future<bool> verifyPin(String pin) async {
    final salt = await _storage.read(key: saltKey);
    final expected = await _storage.read(key: hashKey);
    if (salt == null || expected == null) return false;
    return _constantTimeEquals(_hash(salt, pin), expected);
  }

  String _generateSalt() {
    final random = Random.secure();
    final bytes = List<int>.generate(16, (_) => random.nextInt(256));
    return base64Encode(bytes);
  }

  String _hash(String salt, String pin) {
    return sha256.convert(utf8.encode('$salt:$pin')).toString();
  }

  /// So sánh chuỗi băm với thời gian không phụ thuộc dữ liệu.
  /// (crypto 3.x đã gỡ bỏ `constantTimeBytesEquality` tích hợp — tự triển khai.)
  bool _constantTimeEquals(String a, String b) {
    final aBytes = utf8.encode(a);
    final bBytes = utf8.encode(b);
    if (aBytes.length != bBytes.length) return false;
    var diff = 0;
    for (var i = 0; i < aBytes.length; i++) {
      diff |= aBytes[i] ^ bBytes[i];
    }
    return diff == 0;
  }
}