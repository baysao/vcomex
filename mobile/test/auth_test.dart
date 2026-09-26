import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:fcom_mobile/core/network/api_client.dart';
import 'package:fcom_mobile/core/security/privacy_guard_widget.dart';
import 'package:fcom_mobile/features/auth/domain/pin_service.dart';
import 'package:fcom_mobile/features/auth/providers/auth_provider.dart';

void main() {
  setUp(() {
    FlutterSecureStorage.setMockInitialValues(<String, String>{});
  });

  group('PinService', () {
    test('setPin → verifyPin đúng/sai; hash + salt không chứa PIN plaintext', () async {
      final service = PinService();
      expect(await service.hasPin(), isFalse);

      await service.setPin('123456');
      expect(await service.hasPin(), isTrue);
      expect(await service.verifyPin('123456'), isTrue);
      expect(await service.verifyPin('654321'), isFalse);

      final storage = const FlutterSecureStorage();
      final salt = await storage.read(key: PinService.saltKey);
      final hash = await storage.read(key: PinService.hashKey);
      expect(salt, isNotNull);
      expect(salt, isNot(contains('123456')));
      expect(hash, isNotNull);
      expect(hash, isNot(contains('123456')));
      expect(hash, isNot(equals('123456')));
    });

    test('verifyPin trả false khi chưa đặt PIN', () async {
      final service = PinService();
      expect(await service.verifyPin('123456'), isFalse);
    });
  });

  group('AuthProvider', () {
    test('login → authenticated (token lưu secure storage); logout → unauthenticated', () async {
      final container = ProviderContainer(
        overrides: <Override>[
          apiClientProvider.overrideWithValue(_StubApiClient()),
        ],
      );
      addTearDown(container.dispose);

      final notifier = container.read(authProvider.notifier);
      expect(container.read(authProvider).isAuthenticated, isFalse);

      await notifier.login('trader01', 'Secret!123');
      expect(container.read(authProvider).isAuthenticated, isTrue);
      expect(
        await container
            .read(secureStorageProvider)
            .read(key: AuthStateNotifier.accessTokenKey),
        'test-access-token',
      );

      await notifier.logout();
      expect(container.read(authProvider).isAuthenticated, isFalse);
      expect(
        await container
            .read(secureStorageProvider)
            .read(key: AuthStateNotifier.accessTokenKey),
        isNull,
      );
    });

    test('errorMessage hiển thị khi mật khẩu rỗng (không gọi API)', () async {
      final container = ProviderContainer();
      addTearDown(container.dispose);

      final notifier = container.read(authProvider.notifier);
      await notifier.login('trader01', '');
      expect(container.read(authProvider).isAuthenticated, isFalse);
      expect(container.read(authProvider).errorMessage, isNotNull);
    });

    test('markPinRequired / markPinVerified chuyển state đúng', () async {
      final container = ProviderContainer();
      addTearDown(container.dispose);

      final notifier = container.read(authProvider.notifier);
      notifier.markPinRequired();
      expect(container.read(authProvider).status, AuthStatus.pinRequired);

      notifier.markPinVerified();
      expect(container.read(authProvider).pinVerified, isTrue);
    });
  });

  group('PrivacyGuard', () {
    testWidgets('phủ overlay khi paused; biến mất khi resumed', (WidgetTester tester) async {
      await tester.pumpWidget(
        const MaterialApp(
          home: PrivacyGuard(
            child: Scaffold(body: Text('Số dư: 1.000.000 VND')),
          ),
        ),
      );

      // Bình thường không có overlay.
      expect(find.text('FCom Mobile'), findsNothing);

      // Vào background → overlay phủ (che nội dung nhạy cảm).
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.paused);
      await tester.pump();
      expect(find.text('FCom Mobile'), findsOneWidget);

      // Trở lại foreground → overlay biến mất.
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
      await tester.pump();
      expect(find.text('FCom Mobile'), findsNothing);
    });
  });
}

/// ApiClient stub cho test — trả token hợp lệ cho /auth/login.
class _StubApiClient extends ApiClient {
  _StubApiClient();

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