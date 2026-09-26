import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';

import 'package:fcom_mobile/app/app.dart';
import 'package:fcom_mobile/core/network/api_client.dart';
import 'package:fcom_mobile/core/theme/app_colors.dart';
import 'package:fcom_mobile/features/auth/presentation/screens/login_screen.dart';
import 'package:fcom_mobile/features/auth/providers/auth_provider.dart';

void main() {
  setUpAll(() {
    // Không fetch font qua mạng khi chạy test offline.
    GoogleFonts.config.allowRuntimeFetching = false;
  });

  setUp(() {
    // Storage mock sạch — app bắt đầu ở trạng thái chưa đăng nhập.
    FlutterSecureStorage.setMockInitialValues(<String, String>{});
  });

  Future<void> pumpApp(WidgetTester tester) async {
    await tester.pumpWidget(
      ProviderScope(
        overrides: <Override>[
          apiClientProvider.overrideWithValue(_StubApiClient()),
        ],
        child: const FcomApp(),
      ),
    );
    await tester.pumpAndSettle();
  }

  Future<void> login(WidgetTester tester) async {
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
  }

  testWidgets(
      'App hiển thị Login khi chưa đăng nhập, rồi shell Binance Dark 5 tab sau khi đăng nhập',
      (WidgetTester tester) async {
    await pumpApp(tester);

    // Chưa đăng nhập → Auth Guard redirect về /login.
    expect(find.byType(LoginScreen), findsOneWidget);
    expect(find.byType(BottomNavigationBar), findsNothing);

    await login(tester);

    // Đã đăng nhập → shell Binance Dark với BottomNavigationBar 5 tab.
    expect(find.byType(BottomNavigationBar), findsOneWidget);
    final nav = tester.widget<BottomNavigationBar>(find.byType(BottomNavigationBar));
    expect(nav.items.length, 5);

    final context = tester.element(find.byType(BottomNavigationBar));
    final theme = Theme.of(context);
    expect(theme.scaffoldBackgroundColor, AppColors.canvasDark);
    expect(theme.bottomNavigationBarTheme.selectedItemColor, AppColors.primaryYellow);
  });

  testWidgets('Sau khi đăng nhập, landing tại tab Trang chủ', (WidgetTester tester) async {
    await pumpApp(tester);
    await login(tester);

    // Navigation điều hướng tới placeholder Trang chủ.
    expect(find.text('Trang chủ'), findsWidgets);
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