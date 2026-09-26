import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:fcom_mobile/app/app.dart';
import 'package:fcom_mobile/core/models/account_summary.dart';
import 'package:fcom_mobile/core/network/api_client.dart';
import 'package:fcom_mobile/core/theme/app_colors.dart';
import 'package:fcom_mobile/core/theme/app_theme.dart';
import 'package:fcom_mobile/features/auth/presentation/screens/login_screen.dart';
import 'package:fcom_mobile/features/auth/providers/auth_provider.dart';
import 'package:fcom_mobile/features/home/presentation/screens/home_screen.dart';
import 'package:fcom_mobile/features/home/presentation/widgets/home_top_bar.dart';
import 'package:fcom_mobile/features/home/presentation/widgets/market_overview_slider.dart';
import 'package:fcom_mobile/features/home/presentation/widgets/net_asset_card.dart';
import 'package:fcom_mobile/features/home/presentation/widgets/news_feed_widget.dart';
import 'package:fcom_mobile/features/home/presentation/widgets/quick_menu_customizer_sheet.dart';
import 'package:fcom_mobile/features/home/presentation/widgets/quick_menu_widget.dart';
import 'package:fcom_mobile/features/home/providers/quick_menu_provider.dart';

void main() {
  setUpAll(() {
    // Không fetch font qua mạng khi chạy test offline.
    GoogleFonts.config.allowRuntimeFetching = false;
  });

  setUp(() {
    // Storage mock sạch: prefs UI (Quick Menu) + secure storage (auth 08-02).
    SharedPreferences.setMockInitialValues(<String, String>{});
    FlutterSecureStorage.setMockInitialValues(<String, String>{});
  });

  group('QuickMenuProvider', () {
    test('khởi tạo 4 mặc định khi chưa có prefs', () async {
      final container = ProviderContainer();
      addTearDown(container.dispose);
      await container.read(quickMenuProvider.notifier).restore();

      final state = container.read(quickMenuProvider);
      expect(
        state.items.map((e) => e.id),
        <String>['dat_lenh', 'bang_gia', 'nap_tien', 'vi_the'],
      );
      expect(state.canAdd, isTrue);
      expect(state.canRemove, isTrue);
    });

    test('remove chặn cứng khi còn đúng 3', () async {
      final container = ProviderContainer();
      addTearDown(container.dispose);
      final notifier = container.read(quickMenuProvider.notifier);
      await notifier.restore();

      await notifier.remove('nap_tien'); // 4 → 3
      await notifier.remove('vi_the'); // Chặn cứng: còn đúng 3.

      final state = container.read(quickMenuProvider);
      expect(state.items.length, 3);
      expect(state.items.any((e) => e.id == 'vi_the'), isTrue);
      expect(state.canRemove, isFalse);
    });

    test('add chặn cứng khi đủ 7', () async {
      final container = ProviderContainer();
      addTearDown(container.dispose);
      final notifier = container.read(quickMenuProvider.notifier);
      await notifier.restore();

      await notifier.add('rut_tien'); // 5
      await notifier.add('chuyen_tien_mxv'); // 6
      await notifier.add('cai_dat'); // 7
      await notifier.add('cai_dat'); // Đủ 7 → chặn cứng.
      await notifier.add('rut_tien'); // Đã có trong danh sách → no-op.

      final state = container.read(quickMenuProvider);
      expect(state.items.length, 7);
      expect(state.canAdd, isFalse);
    });

    test('add không nhận id ngoài pool', () async {
      final container = ProviderContainer();
      addTearDown(container.dispose);
      final notifier = container.read(quickMenuProvider.notifier);
      await notifier.restore();

      await notifier.add('khong-ton-tai');
      expect(container.read(quickMenuProvider).items.length, 4);
    });

    test('move sắp xếp lại thứ tự', () async {
      final container = ProviderContainer();
      addTearDown(container.dispose);
      final notifier = container.read(quickMenuProvider.notifier);
      await notifier.restore();

      await notifier.move(0, 2); // dat_lenh về vị trí thứ 2.
      final ids =
          container.read(quickMenuProvider).items.map((e) => e.id).toList();
      expect(ids, <String>['bang_gia', 'dat_lenh', 'nap_tien', 'vi_the']);
    });

    test('persist qua shared_preferences rồi restore ở provider mới', () async {
      final container = ProviderContainer();
      addTearDown(container.dispose);
      final notifier = container.read(quickMenuProvider.notifier);
      await notifier.restore();

      await notifier.remove('nap_tien'); // Còn 3 → persist.
      final prefs = await SharedPreferences.getInstance();
      final raw = prefs.getString(QuickMenuLimits.storageKey);
      expect(raw, isNotNull);
      expect(raw, isNot(contains('nap_tien')));

      final container2 = ProviderContainer();
      addTearDown(container2.dispose);
      await container2.read(quickMenuProvider.notifier).restore();
      final restored = container2.read(quickMenuProvider);
      expect(restored.items.length, 3);
      expect(restored.items.any((e) => e.id == 'nap_tien'), isFalse);
    });

    test('dữ liệu prefs hỏng → giữ mặc định 4', () async {
      SharedPreferences.setMockInitialValues(<String, String>{
        QuickMenuLimits.storageKey: 'not-json{{{',
      });
      final container = ProviderContainer();
      addTearDown(container.dispose);
      await container.read(quickMenuProvider.notifier).restore();

      expect(container.read(quickMenuProvider).items.length, 4);
    });

    test('dữ liệu prefs chứa id ngoài pool → lọc bỏ', () async {
      SharedPreferences.setMockInitialValues(<String, String>{
        QuickMenuLimits.storageKey: '["dat_lenh","fake_id","bang_gia","rut_tien"]',
      });
      final container = ProviderContainer();
      addTearDown(container.dispose);
      await container.read(quickMenuProvider.notifier).restore();

      final ids =
          container.read(quickMenuProvider).items.map((e) => e.id).toList();
      expect(ids, <String>['dat_lenh', 'bang_gia', 'rut_tien']);
    });
  });

  group('NetAssetCard', () {
    final summary = AccountSummary(
      usableBalance: Decimal.fromInt(98500000),
      netAssetValue: Decimal.fromInt(150000000),
      marginRatio: Decimal.fromInt(112),
    );

    Future<void> pumpCard(WidgetTester tester, {AccountSummary? data}) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(body: NetAssetCard(summary: data ?? summary)),
        ),
      );
    }

    testWidgets('eye-toggle ẩn/hiện số VND đúng định dạng', (tester) async {
      await pumpCard(tester);

      expect(find.text('150,000,000 VND'), findsOneWidget);
      expect(find.text('***,***,*** VND'), findsNothing);

      await tester.tap(find.byIcon(Icons.visibility));
      await tester.pump();

      expect(find.text('***,***,*** VND'), findsOneWidget);
      expect(find.text('150,000,000 VND'), findsNothing);

      await tester.tap(find.byIcon(Icons.visibility_off));
      await tester.pump();

      expect(find.text('150,000,000 VND'), findsOneWidget);
      expect(find.text('98,500,000 VND'), findsOneWidget);
    });

    testWidgets('số tiền dùng FontFeature.tabularFigures (tabular-nums)',
        (tester) async {
      await pumpCard(tester);

      final nav = tester.widget<Text>(find.text('150,000,000 VND'));
      expect(
        nav.style?.fontFeatures,
        contains(const FontFeature.tabularFigures()),
      );
    });

    testWidgets('marginRatio màu theo ngưỡng: >=120 An toàn, 100–120 Warning, <100 Nguy hiểm',
        (tester) async {
      AccountSummary make(Decimal ratio) => AccountSummary(
            usableBalance: Decimal.fromInt(1),
            netAssetValue: Decimal.fromInt(1),
            marginRatio: ratio,
          );
      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(
            body: Column(
              children: <Widget>[
                NetAssetCard(summary: make(Decimal.fromInt(120))),
                NetAssetCard(summary: make(Decimal.fromInt(112))),
                NetAssetCard(summary: make(Decimal.fromInt(99))),
              ],
            ),
          ),
        ),
      );

      expect(tester.widget<Text>(find.text('AN TOÀN')).style?.color,
          AppColors.tradingUp);
      expect(tester.widget<Text>(find.text('WARNING')).style?.color,
          AppColors.primaryYellow);
      expect(tester.widget<Text>(find.text('NGUY HIỂM')).style?.color,
          AppColors.tradingDown);
    });
  });

  group('QuickMenuCustomizerSheet', () {
    Future<void> pumpSheet(WidgetTester tester) async {
      await tester.pumpWidget(
        ProviderScope(
          child: MaterialApp(
            theme: AppTheme.darkTheme,
            home: const Scaffold(body: QuickMenuCustomizerSheet()),
          ),
        ),
      );
      await tester.pumpAndSettle();
    }

    testWidgets('xoá đến 3 rồi nút xoá bị chặn cứng', (tester) async {
      await pumpSheet(tester);

      expect(find.byIcon(Icons.remove_circle_outline), findsNWidgets(4));

      await tester.tap(find.byIcon(Icons.remove_circle_outline).first);
      await tester.pumpAndSettle();
      expect(find.byIcon(Icons.remove_circle_outline), findsNWidgets(3));

      // Cố xoá tiếp → bị chặn cứng (vẫn còn 3).
      await tester.tap(find.byIcon(Icons.remove_circle_outline).first);
      await tester.pumpAndSettle();
      expect(find.byIcon(Icons.remove_circle_outline), findsNWidgets(3));

      final disabled = tester.widget<IconButton>(
        find.widgetWithIcon(IconButton, Icons.remove_circle_outline).first,
      );
      expect(disabled.onPressed, isNull);
    });

    testWidgets('thêm đến 7 rồi ngừng hiện chip thêm + bộ đếm 7/7',
        (tester) async {
      await pumpSheet(tester);

      // Chưa hiển thị: Rút tiền, Chuyển tiền MXV, Cài đặt.
      expect(find.byType(ActionChip), findsNWidgets(3));

      await tester.tap(find.widgetWithText(ActionChip, 'Rút tiền'));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(ActionChip, 'Chuyển tiền MXV'));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(ActionChip, 'Cài đặt'));
      await tester.pumpAndSettle();

      // Đã đủ 7 → hết chip thêm, bộ đếm đỏ.
      expect(find.byType(ActionChip), findsNothing);
      final counter = tester.widget<Text>(find.text('7/7'));
      expect(counter.style?.color, AppColors.tradingDown);
    });
  });

  group('MarketOverviewSlider', () {
    Future<void> pumpSlider(WidgetTester tester) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: const Scaffold(body: MarketOverviewSlider()),
        ),
      );
      await tester.pumpAndSettle();
    }

    double dyOf(WidgetTester tester, String text) =>
        tester.getTopLeft(find.text(text)).dy;

    testWidgets('mặc định nhóm Kim loại + tab Top Khối lượng sort volume desc',
        (tester) async {
      await pumpSlider(tester);

      // Kim loại theo volume desc: QUẶNG SẮT(32100), KẼM(15600), ĐỒNG(12450), NHÔM(8700).
      expect(dyOf(tester, 'QUẶNG SẮT_LS218'),
          lessThan(dyOf(tester, 'ĐỒNG_LS220')));
      expect(dyOf(tester, 'ĐỒNG_LS220'), lessThan(dyOf(tester, 'NHÔM_LS220')));

      // Chuyển sang nhóm Nông sản → danh sách đổi theo chip lọc.
      await tester.tap(find.text('Nông sản'));
      await tester.pumpAndSettle();
      expect(find.text('QUẶNG SẮT_LS218'), findsNothing);
      expect(find.text('KHOAI TAY_LS218'), findsWidgets);
    });

    testWidgets('tab Top Tăng mạnh sort changePercent desc; Top Giảm mạnh asc',
        (tester) async {
      await pumpSlider(tester);

      await tester.tap(find.text('Top Tăng mạnh'));
      await tester.pumpAndSettle();
      // Kim loại: ĐỒNG(+1.85) > NHÔM(+0.42) > KẼM(-0.78) > QUẶNG SẮT(-2.64).
      expect(dyOf(tester, 'ĐỒNG_LS220'),
          lessThan(dyOf(tester, 'QUẶNG SẮT_LS218')));

      await tester.tap(find.text('Top Giảm mạnh'));
      await tester.pumpAndSettle();
      expect(dyOf(tester, 'QUẶNG SẮT_LS218'),
          lessThan(dyOf(tester, 'ĐỒNG_LS220')));
      expect(dyOf(tester, 'KẼM_LS219'), lessThan(dyOf(tester, 'NHÔM_LS220')));
    });

    testWidgets('giá trị +/- dùng màu tradingUp/tradingDown', (tester) async {
      await pumpSlider(tester);

      expect(tester.widget<Text>(find.text('+1.85%')).style?.color,
          AppColors.tradingUp);
      expect(tester.widget<Text>(find.text('-2.64%')).style?.color,
          AppColors.tradingDown);
    });
  });

  group('HomeScreen', () {
    testWidgets('render đủ 5 khu vực + NAV hiển thị', (tester) async {
      await tester.pumpWidget(
        ProviderScope(
          child: MaterialApp(
            theme: AppTheme.darkTheme,
            home: const HomeScreen(),
          ),
        ),
      );
      await tester.pumpAndSettle();

      // Các khu vực trên cùng viewport: Top Bar, Thẻ NAV, Quick Menu, Slider.
      expect(find.byType(HomeTopBar), findsOneWidget);
      expect(find.byType(NetAssetCard), findsOneWidget);
      expect(find.byType(QuickMenuWidget), findsOneWidget);
      expect(find.byType(MarketOverviewSlider), findsOneWidget);

      expect(find.text('045C000123-1'), findsOneWidget);
      expect(find.text('150,000,000 VND'), findsOneWidget);
      expect(find.text('Menu nhanh'), findsOneWidget);
      expect(find.text('Thị trường'), findsOneWidget);

      // Khu vực Tin tức nằm dưới viewport — ListView build lazily,
      // nên cuộn xuống trước khi assert.
      await tester.scrollUntilVisible(
        find.byType(NewsFeedWidget),
        300,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();

      expect(find.byType(NewsFeedWidget), findsOneWidget);
      expect(find.text('Tin tức'), findsOneWidget);
      expect(find.text('Xem thêm'), findsOneWidget);
    });
  });

  group('Router /home', () {
    Future<void> pumpAppAndLogin(WidgetTester tester) async {
      await tester.pumpWidget(
        ProviderScope(
          overrides: <Override>[
            apiClientProvider.overrideWithValue(_StubApiClient()),
          ],
          child: const FcomApp(),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byType(LoginScreen), findsOneWidget);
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

    testWidgets('sau đăng nhập /home là HomeScreen thay vì placeholder',
        (tester) async {
      await pumpAppAndLogin(tester);

      expect(find.byType(HomeScreen), findsOneWidget);
      expect(find.byType(BottomNavigationBar), findsOneWidget);
      expect(find.text('150,000,000 VND'), findsOneWidget);
      // Các tab khác vẫn là placeholder (08-01) và Guard vẫn giữ /login.
      expect(find.text('Bảng giá'), findsWidgets);
    });
  });
}

/// ApiClient stub cho router smoke — trả token hợp lệ cho /auth/login.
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