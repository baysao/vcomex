import 'dart:async';

import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:fcom_mobile/app/app.dart';
import 'package:fcom_mobile/core/models/market_data.dart';
import 'package:fcom_mobile/core/models/market_tick.dart';
import 'package:fcom_mobile/core/network/api_client.dart';
import 'package:fcom_mobile/core/network/websocket_client.dart';
import 'package:fcom_mobile/core/theme/app_colors.dart';
import 'package:fcom_mobile/features/auth/providers/auth_provider.dart';
import 'package:fcom_mobile/features/watchlist/data/contract_spec_seed.dart';
import 'package:fcom_mobile/features/watchlist/presentation/screens/watchlist_screen.dart';
import 'package:fcom_mobile/features/watchlist/presentation/widgets/blinking_price_cell.dart';
import 'package:fcom_mobile/features/watchlist/presentation/widgets/contract_detail_sheet.dart';
import 'package:fcom_mobile/features/watchlist/presentation/widgets/watchlist_ticker_table.dart';
import 'package:fcom_mobile/features/watchlist/providers/watchlist_provider.dart';

/// Stub ApiClient — trả token cho /auth/login (pattern widget_test 08-02).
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

void main() {
  setUpAll(() {
    GoogleFonts.config.allowRuntimeFetching = false;
  });

  setUp(() {
    SharedPreferences.setMockInitialValues(<String, String>{});
    FlutterSecureStorage.setMockInitialValues(<String, String>{});
  });

  // ── TC_MKT_004 / API §8.3.1: parse ticker envelope ──
  group('MarketTick.fromTickerJson (API §8.3.1)', () {
    test('map đúng snake_case → Decimal, mọi số không phải float', () {
      final tick = MarketTick.fromTickerJson(<String, dynamic>{
        'symbol': 'ZCU26',
        'last_price': 450.25,
        'price_change_percent': 0.56,
        'high': 455.00,
        'low': 448.00,
        'volume': 12500,
        'open_interest': 84200,
        'timestamp': 1774261200123,
      });

      expect(tick.symbol, 'ZCU26');
      expect(tick.lastPrice, Decimal.parse('450.25'));
      expect(tick.changePercent, Decimal.parse('0.56'));
      expect(tick.high, Decimal.parse('455.00'));
      expect(tick.low, Decimal.parse('448.00'));
      expect(tick.volume, Decimal.parse('12500'));
      expect(tick.openInterest, Decimal.parse('84200'));
      expect(tick.timestamp, 1774261200123);
    });
  });

  // ── API §8.2: SUBSCRIBE envelope ──
  group('WebSocketClient.subscribePayload (API §8.2)', () {
    test('gửi đúng envelope SUBSCRIBE với danh sách kênh', () {
      final payload = WebSocketClient.subscribePayload(<String>[
        'ticker@ZCU26',
        'ticker@KHOAI TAY_LS218',
      ]);
      expect(payload['action'], 'SUBSCRIBE');
      expect(
        payload['channels'],
        <String>['ticker@ZCU26', 'ticker@KHOAI TAY_LS218'],
      );
    });
  });

  // ── WatchlistProvider: snapshot init + merge tick + CRUD ──
  group('WatchlistProvider', () {
    late StreamController<MarketTick> tickController;

    ProviderContainer makeContainer() {
      tickController = StreamController<MarketTick>.broadcast();
      final container = ProviderContainer(
        overrides: <Override>[
          // Seam: KHÔNG kết nối WS thật khi test.
          watchlistStreamProvider.overrideWith((ref) => tickController.stream),
        ],
      );
      addTearDown(() async {
        await tickController.close();
        container.dispose();
      });
      return container;
    }

    // Một tick cho symbol đã có trong catalog seed.
    MarketTick tick(String symbol, String lastPrice) => MarketTick(
          symbol: symbol,
          lastPrice: Decimal.parse(lastPrice),
          changePercent: Decimal.parse('0.10'),
          high: Decimal.parse('999999'),
          low: Decimal.parse('1'),
          volume: Decimal.parse('1000'),
          openInterest: Decimal.parse('5000'),
          timestamp: 1774261200123,
        );

    test('snapshot khởi tạo đủ 14 mã Decimal từ seed; mặc định tab nắm giữ', () {
      final container = makeContainer();
      final state = container.read(watchlistProvider);

      expect(state.snapshot.length, 14);
      expect(state.selectedCategory.id, 'danh-muc-nam-giu');
      expect(state.selectedCategory.name, 'Danh mục nắm giữ');
      // Mặc định chỉ hiện 2 mã nắm giữ (HDSD 2.2.1).
      expect(state.selectedRows.length, 2);
      // Danh mục hệ thống đủ: nắm giữ + tổng hợp + 4 nhóm.
      expect(state.categories.length, 6);
      expect(state.categories.every((c) => c.isSystem), isTrue);
    });

    test('merge tick cập nhật lastPrice/volume realtime, giữ Bid/Ask seed', () async {
      final container = makeContainer();
      final state = container.read(watchlistProvider);
      final seed = state.snapshot['KHOAI TAY_LS218']!;
      expect(seed.lastPrice, isNot(Decimal.parse('2000000')));

      tickController.add(tick('KHOAI TAY_LS218', '2000000'));
      await Future<void>.delayed(Duration.zero);

      final updated = container.read(watchlistProvider).snapshot['KHOAI TAY_LS218']!;
      expect(updated.lastPrice, Decimal.parse('2000000'));
      expect(updated.volume, Decimal.parse('1000'));
      // Bid/Ask giữ seed (kênh depth@ thuộc 08-05).
      expect(updated.bidPrice, seed.bidPrice);
      expect(updated.askPrice, seed.askPrice);
    });

    test('tick của mã ngoài catalog bị bỏ qua', () async {
      final container = makeContainer();
      tickController.add(tick('ZCU26', '450.25'));
      await Future<void>.delayed(Duration.zero);

      expect(
        container.read(watchlistProvider).snapshot.containsKey('ZCU26'),
        isFalse,
      );
    });

    test('create/add/remove/delete danh mục tùy chỉnh hoạt động', () async {
      final container = makeContainer();
      final notifier = container.read(watchlistProvider.notifier);

      await notifier.createCategory('Danh mục test');
      var state = container.read(watchlistProvider);
      final cat = state.customCategories.single;
      expect(cat.name, 'Danh mục test');
      expect(state.selectedCategoryId, cat.id); // Tự chọn tab mới.

      await notifier.addSymbolToCategory(cat.id, 'ĐỒNG_LS220');
      await notifier.addSymbolToCategory(cat.id, 'NHÔM_LS220');
      state = container.read(watchlistProvider);
      expect(state.customCategories.single.symbolCodes.length, 2);

      await notifier.removeSymbolFromCategory(cat.id, 'NHÔM_LS220');
      expect(
        container.read(watchlistProvider).customCategories.single.symbolCodes,
        <String>['ĐỒNG_LS220'],
      );

      await notifier.deleteCategory(cat.id);
      state = container.read(watchlistProvider);
      expect(state.customCategories, isEmpty);
      // Quay về tab mặc định khi xóa tab đang chọn.
      expect(state.selectedCategoryId, 'danh-muc-nam-giu');
    });

    test('xóa danh mục hệ thống bị chặn cứng', () async {
      final container = makeContainer();
      final notifier = container.read(watchlistProvider.notifier);

      await notifier.deleteCategory('tong-hop');
      await notifier.deleteCategory('danh-muc-nam-giu');

      final state = container.read(watchlistProvider);
      expect(state.categories.length, 6);
      expect(state.categories.every((c) => c.isSystem), isTrue);
    });

    test('persist + restore danh mục tùy chỉnh qua shared_preferences', () async {
      final container = makeContainer();
      final notifier = container.read(watchlistProvider.notifier);

      await notifier.createCategory('Lệnh đang theo dõi');
      final cat = container.read(watchlistProvider).customCategories.single;
      await notifier.addSymbolToCategory(cat.id, 'DẦU THÔ_WTI_LS220');
      await notifier.deleteCategory('danh-muc-nam-giu'); // chặn system

      // Container mới (cùng prefs mock) → restore tái tạo danh mục.
      final container2 = ProviderContainer(
        overrides: <Override>[
          watchlistStreamProvider.overrideWith((ref) => tickController.stream),
        ],
      );
      addTearDown(container2.dispose);
      await container2.read(watchlistProvider.notifier).restore();

      final restored = container2.read(watchlistProvider);
      expect(restored.customCategories.length, 1);
      expect(restored.customCategories.single.name, 'Lệnh đang theo dõi');
      expect(
        restored.customCategories.single.symbolCodes,
        <String>['DẦU THÔ_WTI_LS220'],
      );
    });

    test('selectCategory đổi tab; id không tồn tại bị no-op', () {
      final container = makeContainer();
      final notifier = container.read(watchlistProvider.notifier);

      notifier.selectCategory('tong-hop');
      expect(container.read(watchlistProvider).selectedCategoryId, 'tong-hop');
      expect(container.read(watchlistProvider).selectedRows.length, 14);

      notifier.selectCategory('khong-ton-tai');
      expect(container.read(watchlistProvider).selectedCategoryId, 'tong-hop');
    });
  });

  // ── BlinkingPriceCell: flash 300ms đúng hướng ──
  group('BlinkingPriceCell', () {
    MarketData md(String symbol, String price) => MarketData(
          symbol: symbol,
          lastPrice: Decimal.parse(price),
          changePercent: Decimal.parse('0.10'),
          bidPrice: Decimal.parse('100'),
          askPrice: Decimal.parse('101'),
          volume: Decimal.parse('10'),
        );

    Future<void> pump(WidgetTester tester, MarketData data) async {
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(body: BlinkingPriceCell(data: data)),
        ),
      );
    }

    testWidgets('giá tăng → tradingUpBg trong 300ms rồi về bình thường',
        (tester) async {
      await pump(tester, md('A', '1000'));
      await pump(tester, md('A', '1100')); // didUpdateWidget → flash up.

      BoxDecoration? cell() => tester
          .widget<Container>(
            find.descendant(
              of: find.byType(BlinkingPriceCell),
              matching: find.byType(Container),
            ),
          )
          .decoration as BoxDecoration?;
      expect(cell()?.color, AppColors.tradingUpBg);

      await tester.pump(const Duration(milliseconds: 301));
      expect(cell()?.color, isNull);
    });

    testWidgets('giá giảm → tradingDownBg trong 300ms rồi về bình thường',
        (tester) async {
      await pump(tester, md('B', '1000'));
      await pump(tester, md('B', '900'));

      BoxDecoration? cell() => tester
          .widget<Container>(
            find.descendant(
              of: find.byType(BlinkingPriceCell),
              matching: find.byType(Container),
            ),
          )
          .decoration as BoxDecoration?;
      expect(cell()?.color, AppColors.tradingDownBg);

      await tester.pump(const Duration(milliseconds: 301));
      expect(cell()?.color, isNull);
    });

    testWidgets('giá không đổi → không nhấp nháy', (tester) async {
      await pump(tester, md('C', '1000'));
      await pump(tester, md('C', '1000'));

      final cell = tester.widget<Container>(
        find.descendant(
          of: find.byType(BlinkingPriceCell),
          matching: find.byType(Container),
        ),
      );
      expect((cell.decoration as BoxDecoration?)?.color, isNull);
    });
  });

  // ── WatchlistTickerTable: lọc theo tab + màu % ──
  group('WatchlistTickerTable', () {
    late StreamController<MarketTick> tickController;

    ProviderContainer pumpTable(WidgetTester tester) {
      tickController = StreamController<MarketTick>.broadcast();
      addTearDown(tickController.close);
      final container = ProviderContainer(
        overrides: <Override>[
          watchlistStreamProvider.overrideWith((ref) => tickController.stream),
        ],
      );
      addTearDown(container.dispose);
      return container;
    }

    testWidgets('tab Tổng hợp hiện đủ 14 mã; tab Kim loại chỉ 4 mã kim loại',
        (tester) async {
      final container = pumpTable(tester);
      await tester.pumpWidget(
        UncontrolledProviderScope(
          container: container,
          child: MaterialApp(
            home: Scaffold(
              body: WatchlistTickerTable(onTapSymbol: (_) {}),
            ),
          ),
        ),
      );
      await tester.pump();

      // Mặc định tab Danh mục nắm giữ (2 mã).
      expect(find.text('KHOAI TAY_LS218'), findsOneWidget);
      expect(find.text('ĐỒNG_LS220'), findsOneWidget);

      final notifier = container.read(watchlistProvider.notifier);
      // Chuyển sang Tổng hợp → 14 mã.
      notifier.selectCategory('tong-hop');
      await tester.pump();
      expect(find.text('KHOAI TAY_LS218'), findsOneWidget);
      expect(find.text('DẦU THÔ_WTI_LS220'), findsOneWidget);

      // Tab Kim loại → chỉ 4 mã kim loại.
      notifier.selectCategory('nhom-kimLoai');
      await tester.pump();
      expect(find.text('ĐỒNG_LS220'), findsOneWidget);
      expect(find.text('NHÔM_LS220'), findsOneWidget);
      expect(find.text('KHOAI TAY_LS218'), findsNothing);
      expect(find.text('DẦU THÔ_WTI_LS220'), findsNothing);
    });

    testWidgets('bảng hiển thị % màu tradingDown khi âm', (tester) async {
      final container = pumpTable(tester);
      await tester.pumpWidget(
        UncontrolledProviderScope(
          container: container,
          child: MaterialApp(
            home: Scaffold(
              body: WatchlistTickerTable(onTapSymbol: (_) {}),
            ),
          ),
        ),
      );
      await tester.pump();
      container.read(watchlistProvider.notifier).selectCategory('tong-hop');
      await tester.pump();

      // 'CA PHE_ROBUSTA_LS220' có changePercent -0.86 → màu đỏ.
      final changeText = tester.widget<Text>(find.text('-0.86%'));
      expect(changeText.style?.color, AppColors.tradingDown);
    });
  });

  // ── WatchlistScreen smoke + router ──
  group('WatchlistScreen', () {
    late StreamController<MarketTick> tickController;

    setUp(() {
      tickController = StreamController<MarketTick>.broadcast();
      addTearDown(tickController.close);
    });

    testWidgets('screen render: tab bar + bảng + nút quản lý danh mục',
        (tester) async {
      await tester.pumpWidget(
        ProviderScope(
          overrides: <Override>[
            watchlistStreamProvider.overrideWith((ref) => tickController.stream),
          ],
          child: const MaterialApp(home: WatchlistScreen()),
        ),
      );
      await tester.pump();

      expect(find.text('Bảng giá'), findsOneWidget);
      expect(find.text('Danh mục nắm giữ'), findsOneWidget);
      expect(find.text('Tổng hợp'), findsOneWidget);
      expect(find.text('Nông sản'), findsOneWidget);
      expect(find.text('Kim loại'), findsOneWidget);
      expect(find.text('Năng lượng'), findsOneWidget);
      expect(find.text('Nguyên liệu công nghiệp'), findsOneWidget);
      expect(find.byIcon(Icons.tune), findsOneWidget);
    });

    testWidgets(
        'sau đăng nhập, tab Bảng giá (nav) hiển thị WatchlistScreen thay placeholder',
        (tester) async {
      await tester.pumpWidget(
        ProviderScope(
          overrides: <Override>[
            apiClientProvider.overrideWithValue(_StubApiClient()),
            watchlistStreamProvider.overrideWith((ref) => tickController.stream),
          ],
          child: const FcomApp(),
        ),
      );
      await tester.pumpAndSettle();

      // Đăng nhập để vào shell.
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

      expect(find.byType(WatchlistScreen), findsNothing); // đang ở Home.

      await tester.tap(find.descendant(
        of: find.byType(BottomNavigationBar),
        matching: find.text('Bảng giá'),
      ));
      await tester.pumpAndSettle();

      expect(find.byType(WatchlistScreen), findsOneWidget);
      expect(find.text('Danh mục nắm giữ'), findsOneWidget);
    });
  });

  // ── ContractDetailSheet (HDSD 2.2.6): spec + nút Đặt lệnh → /trade ──
  group('ContractDetailSheet', () {
    late StreamController<MarketTick> tickController;

    setUp(() {
      tickController = StreamController<MarketTick>.broadcast();
      addTearDown(tickController.close);
    });

    testWidgets('hiện 3 tab + Bước giá/Size hợp đồng Decimal + nút Đặt lệnh',
        (tester) async {
      final router = GoRouter(
        routes: <RouteBase>[
          GoRoute(path: '/', builder: (_, __) => const SizedBox()),
          GoRoute(path: '/trade', builder: (_, __) => const Scaffold()),
        ],
      );
      await tester.pumpWidget(
        ProviderScope(
          overrides: <Override>[
            watchlistStreamProvider.overrideWith((ref) => tickController.stream),
          ],
          child: MaterialApp.router(
            routerConfig: router,
          ),
        ),
      );

      // Fire-and-forget: Future của showModalBottomSheet chỉ hoàn thành khi
      // sheet bị dismiss → không await, để pumpAndSettle chạy animation mở.
      ContractDetailSheet.show(
        tester.element(find.byType(SizedBox).first),
        'KHOAI TAY_LS218',
      );
      await tester.pumpAndSettle();

      expect(find.text('Tổng quan'), findsOneWidget);
      expect(find.text('Biểu đồ'), findsOneWidget);
      expect(find.text('Thông tin hợp đồng'), findsOneWidget);

      // Tab Thông tin hợp đồng → spec Decimal.
      await tester.tap(find.text('Thông tin hợp đồng'));
      await tester.pump();
      final spec = contractSpecOf('KHOAI TAY_LS218');
      expect(find.text(spec.tickSize.toString()), findsWidgets);
      expect(find.text(spec.contractSize.toString()), findsWidgets);
      expect(spec.tickSize, isA<Decimal>());

      // Nút Đặt lệnh → /trade.
      await tester.tap(find.text('Đặt lệnh'));
      await tester.pumpAndSettle();
      expect(router.routerDelegate.currentConfiguration.uri.path, '/trade');
    });
  });

  // ── WatchlistManagerSheet (HDSD 2.2.2–2.2.5): UI thật ──
  group('WatchlistManagerSheet', () {
    late StreamController<MarketTick> tickController;

    setUp(() {
      tickController = StreamController<MarketTick>.broadcast();
      addTearDown(tickController.close);
    });

    Future<ProviderContainer> pumpScreen(WidgetTester tester) async {
      final container = ProviderContainer(
        overrides: <Override>[
          watchlistStreamProvider.overrideWith((ref) => tickController.stream),
        ],
      );
      addTearDown(container.dispose);
      await tester.pumpWidget(
        UncontrolledProviderScope(
          container: container,
          child: const MaterialApp(home: WatchlistScreen()),
        ),
      );
      await tester.pump();
      await tester.tap(find.byIcon(Icons.tune)); // Mở manager sheet.
      await tester.pumpAndSettle();
      return container;
    }

    testWidgets('tạo danh mục mới + tìm kiếm "ĐỒNG" + thêm mã (HDSD 2.2.2–2.2.4)',
        (tester) async {
      final container = await pumpScreen(tester);

      // Tạo danh mục cá nhân.
      await tester.enterText(find.byType(TextField).first, 'Nhóm thép');
      await tester.tap(find.widgetWithText(ElevatedButton, 'Tạo'));
      await tester.pumpAndSettle();

      var state = container.read(watchlistProvider);
      expect(state.customCategories.single.name, 'Nhóm thép');

      // Tìm kiếm mã — chỉ lọc catalog theo symbol (HDSD 2.2.3).
      await tester.enterText(find.byType(TextField).last, 'ĐỒNG');
      await tester.pumpAndSettle();
      expect(find.text('ĐỒNG_LS220'), findsOneWidget);
      expect(find.text('DẦU THÔ_WTI_LS220'), findsNothing);

      // Thêm mã vào danh mục đang chọn.
      await tester.tap(find.byIcon(Icons.add_circle_outline));
      await tester.pumpAndSettle();
      state = container.read(watchlistProvider);
      expect(
        state.customCategories.single.symbolCodes,
        <String>['ĐỒNG_LS220'],
      );

      // Đóng sheet → tab bar có danh mục mới (cuộn ngang để mount tab khỏi màn).
      await tester.tap(find.text('Đóng'));
      await tester.pumpAndSettle();
      state = container.read(watchlistProvider);
      expect(state.selectedCategory.name, 'Nhóm thép'); // Tự chọn tab mới.
      await tester.scrollUntilVisible(
        find.text('Nhóm thép'),
        100,
        scrollable: find.byType(Scrollable).first,
      );
      expect(find.text('Nhóm thép'), findsOneWidget);
    });

    testWidgets('checkbox xóa danh mục cá nhân; hệ thống không hiển thị để xóa',
        (tester) async {
      final container = await pumpScreen(tester);

      // Tạo 1 danh mục cá nhân để xóa.
      await tester.enterText(find.byType(TextField).first, 'Danh mục tạm');
      await tester.tap(find.widgetWithText(ElevatedButton, 'Tạo'));
      await tester.pumpAndSettle();

      // Chuyển sang chế độ quản lý/xóa (HDSD 2.2.5).
      await tester.tap(find.text('Chế độ quản lý'));
      await tester.pumpAndSettle();

      // Chỉ danh mục cá nhân có checkbox — hệ thống không nằm trong list.
      final checkboxes = find.byType(CheckboxListTile);
      expect(checkboxes, findsOneWidget);
      expect(
        find.descendant(
          of: checkboxes,
          matching: find.text('Danh mục tạm'),
        ),
        findsOneWidget,
      );
      expect(
        find.descendant(
          of: checkboxes,
          matching: find.text('Danh mục nắm giữ'),
        ),
        findsNothing,
      );

      // Chọn checkbox → nút Xóa → category biến mất.
      await tester.tap(find.byType(CheckboxListTile));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Xóa (1)'));
      await tester.pumpAndSettle();

      expect(container.read(watchlistProvider).customCategories, isEmpty);
      expect(find.text('Chưa có danh mục cá nhân.'), findsOneWidget);
      // Danh mục hệ thống còn nguyên sau khi xóa.
      expect(container.read(watchlistProvider).categories.length, 6);
    });
  });
}