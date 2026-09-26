import 'dart:async';

import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:fcom_mobile/core/models/market_depth.dart';
import 'package:fcom_mobile/core/network/api_client.dart';
import 'package:fcom_mobile/features/auth/presentation/screens/pin_verification_screen.dart';
import 'package:fcom_mobile/features/auth/providers/auth_provider.dart';
import 'package:fcom_mobile/features/trading/data/position_seed.dart';
import 'package:fcom_mobile/features/trading/models/position_models.dart';
import 'package:fcom_mobile/features/trading/presentation/widgets/open_positions_tab.dart';
import 'package:fcom_mobile/features/trading/providers/positions_provider.dart';
import 'package:fcom_mobile/features/trading/providers/trading_provider.dart'
    show depthStreamProvider;

/// Stub ApiClient cho vị thế — ghi nhận request, không cần mạng thật.
/// `/positions/open` → seed JSON; close/reverse → envelope FCom; reverse
/// có `failReverse` để test nhánh ApiException.
class _PositionsStubApiClient extends ApiClient {
  _PositionsStubApiClient();

  final List<String> calls = <String>[];
  final List<Map<String, dynamic>> closeBodies = <Map<String, dynamic>>[];
  final List<Map<String, dynamic>> reverseBodies = <Map<String, dynamic>>[];

  /// `false` → GET /positions/open trả null (backend chưa wire) → fallback seed.
  bool returnOpen = true;

  /// `true` → GET /positions/open treo mãi (test empty state widget).
  bool hangOpen = false;

  /// `true` → POST /positions/reverse ném ApiException (test nhánh lỗi).
  bool failReverse = false;

  /// Response §10.1: `new_side` / `quantity`.
  String newSide = 'SHORT';
  int quantity = 2;

  final Completer<void> _hang = Completer<void>();

  @override
  Future<T?> getData<T>(
    String path, {
    Map<String, dynamic>? queryParameters,
    required T Function(dynamic data) decoder,
  }) async {
    calls.add('GET $path');
    if (path == '/positions/open') {
      if (hangOpen) {
        await _hang.future; // không bao giờ resolve — state giữ empty.
        return null;
      }
      if (!returnOpen) return null;
      return decoder(
        positionSeed.map((p) => p.toPositionJson()).toList(),
      );
    }
    return null;
  }

  @override
  Future<T?> postData<T>(
    String path, {
    Object? body,
    required T Function(dynamic data) decoder,
  }) async {
    calls.add('POST $path');
    final b = body as Map<String, dynamic>;
    if (path == '/positions/close') {
      closeBodies.add(b);
      return decoder(<String, dynamic>{
        'status': 'SUCCESS',
        'code': 'SUCCESS',
        'data': <String, dynamic>{'ok': true},
        'error': null,
      });
    }
    if (path == '/positions/reverse') {
      if (failReverse) {
        throw const ApiException('POS_REVERSE_FAILED', 'Không thể đảo chiều vị thế');
      }
      reverseBodies.add(b);
      return decoder(<String, dynamic>{
        'closed_position_id': '999',
        'new_order_id': 9001,
        'new_side': newSide,
        'quantity': quantity,
      });
    }
    return null;
  }
}

void main() {
  // FlutterSecureStorage cần mock để AuthStateNotifier.restoreSession chạy.
  setUpAll(() {
    FlutterSecureStorage.setMockInitialValues(<String, String>{});
  });

  late StreamController<MarketDepth> depthController;
  late _PositionsStubApiClient stub;

  ProviderContainer makeContainer() {
    depthController = StreamController<MarketDepth>.broadcast();
    stub = _PositionsStubApiClient();
    final container = ProviderContainer(
      overrides: <Override>[
        apiClientProvider.overrideWithValue(stub),
        depthStreamProvider.overrideWith((ref) => depthController.stream),
      ],
    );
    // Dựng notifier NGAY → `unawaited(loadOpenPositions())` bắt đầu.
    container.read(positionsProvider.notifier);
    return container;
  }

  /// Chờ mọi microtask của provider (loadOpenPositions / pending sau PIN).
  Future<void> settle() async {
    for (var i = 0; i < 5; i++) {
      await Future<void>.delayed(Duration.zero);
    }
  }

  // ── Task 1: Models (API §5, §8.3.4) ──
  group('OpenPosition/ClosedPosition models (API §5, §8.3.4)', () {
    test('fromPositionJson parse đúng snake_case → Decimal (không float)', () {
      final p = OpenPosition.fromPositionJson(<String, dynamic>{
        'position_id': 1052,
        'contract_code': 'KHOAI TAY_LS218',
        'position_side': 'LONG',
        'open_quantity': '2',
        'avg_cost_price': '1320000',
        'market_price': '1325000',
        'unrealized_pnl': '40000', // chỉ để đối chiếu — KHÔNG làm source PnL
        'updated_at': '2026-09-26T07:30:00.000Z',
      });

      expect(p.positionId, '1052');
      expect(p.contractCode, 'KHOAI TAY_LS218');
      expect(p.side, PositionSide.long);
      expect(p.openQuantity, isA<Decimal>());
      expect(p.openQuantity, Decimal.parse('2'));
      expect(p.avgCostPrice, Decimal.parse('1320000'));
      expect(p.marketPrice, Decimal.parse('1325000'));
    });

    test('floatingPnL LONG: (market − avg) × qty × size (TC_POS_001)', () {
      // KHOAI TAY_LS218: size 4, Long 2, avg 1.320.000, market 1.325.000.
      final p = positionSeed.firstWhere((x) => x.positionId == 'POS-98121');
      expect(p.floatingPnL, Decimal.parse('40000'));
      expect(p.spec.contractSize, Decimal.parse('4'));
    });

    test('floatingPnL SHORT đảo dấu: (avg − market) × qty × size', () {
      // ĐỒNG_LS220: size 5, Short 1, avg 93.500, market 92.950.
      final p = positionSeed.firstWhere((x) => x.positionId == 'POS-98122');
      expect(p.floatingPnL, Decimal.parse('2750'));
    });

    test('floatingPct + requiredMargin Decimal đúng công thức', () {
      final p = positionSeed.firstWhere((x) => x.positionId == 'POS-98121');
      // % = 40.000 / (1.320.000×2×4) × 100 ≈ 0,38%.
      expect(p.floatingPct.toStringAsFixed(2), '0.38');
      // ký quỹ giữ = 2×4×1.320.000×0.07 = 739.200.
      expect(p.requiredMargin, Decimal.parse('739200'));
    });

    test('ClosedPosition.fromClose — realized PnL tại giá đóng (AC-2)', () {
      final p = positionSeed.firstWhere((x) => x.positionId == 'POS-98121');
      final full = ClosedPosition.fromClose(
        p,
        Decimal.fromInt(2),
        p.marketPrice,
        DateTime.utc(2026, 9, 26, 8, 0),
      );
      expect(full.closedQuantity, Decimal.fromInt(2));
      expect(full.realizedPnl, Decimal.parse('40000'));

      final partial = ClosedPosition.fromClose(
        p,
        Decimal.one,
        p.marketPrice,
        DateTime.utc(2026, 9, 26, 8, 0),
      );
      expect(partial.realizedPnl, Decimal.parse('20000'));
    });

    test('positionSeed: 4 vị thế, mix LONG/SHORT × lãi/lỗ, mọi số Decimal', () {
      expect(positionSeed.length, 4);
      final longs = positionSeed.where((p) => p.side == PositionSide.long);
      final shorts = positionSeed.where((p) => p.side == PositionSide.short);
      expect(longs.length, 2);
      expect(shorts.length, 2);
      expect(positionSeed.any((p) => p.floatingPnL >= Decimal.zero), isTrue);
      expect(positionSeed.any((p) => p.floatingPnL < Decimal.zero), isTrue);
      for (final p in positionSeed) {
        expect(p.openQuantity, isA<Decimal>());
        expect(p.avgCostPrice, isA<Decimal>());
        expect(p.marketPrice, isA<Decimal>());
      }
    });
  });

  // ── Task 2: Provider (AC-2 + AC-3) ──
  group('PositionsProvider — load/close/reverse/PIN/depth', () {
    test('loadOpenPositions: GET /positions/open → 4 vị thế từ API', () async {
      final container = makeContainer();
      await settle();

      final state = container.read(positionsProvider);
      expect(stub.calls, contains('GET /positions/open'));
      expect(state.positions.length, 4);
      expect(state.positions.first.positionId, 'POS-98121');
    });

    test('loadOpenPositions: API null → fallback positionSeed (pattern 08-05)', () async {
      stub.returnOpen = false;
      final container = makeContainer();
      await settle();

      final state = container.read(positionsProvider);
      expect(state.positions.length, positionSeed.length);
      expect(state.positions.map((p) => p.positionId),
          positionSeed.map((p) => p.positionId));
    });

    test('close toàn phần → xóa khỏi mở + ClosedPosition + toast (TC_POS_002)', () async {
      final container = makeContainer();
      await settle();
      container.read(authProvider.notifier).markPinVerified();
      await settle();

      await container
          .read(positionsProvider.notifier)
          .closePosition('POS-98121', Decimal.fromInt(2));
      await settle();

      final state = container.read(positionsProvider);
      expect(state.positions.any((p) => p.positionId == 'POS-98121'), isFalse);
      expect(state.closedPositions.length, 1);
      expect(state.closedPositions.single.realizedPnl, Decimal.parse('40000'));
      expect(state.toastMessage, 'Đóng vị thế thành công');
      expect(stub.calls, contains('POST /positions/close'));
      expect(stub.closeBodies.single, <String, dynamic>{
        'position_id': 'POS-98121',
        'close_quantity': 2,
      });
    });

    test('close một phần → giam openQuantity + closed tương ứng (TC_POS_003)', () async {
      final container = makeContainer();
      await settle();
      container.read(authProvider.notifier).markPinVerified();
      await settle();

      await container
          .read(positionsProvider.notifier)
          .closePosition('POS-98121', Decimal.one);
      await settle();

      final state = container.read(positionsProvider);
      final khoai = state.positions.firstWhere((p) => p.positionId == 'POS-98121');
      expect(khoai.openQuantity, Decimal.one);
      expect(state.closedPositions.single.realizedPnl, Decimal.parse('20000'));
      expect(state.toastMessage, 'Đóng vị thế thành công');
    });

    test('closeQty không hợp lệ (0 / > KL mở / lẻ lô) → chặn, KHÔNG gọi API', () async {
      final container = makeContainer();
      await settle();
      container.read(authProvider.notifier).markPinVerified();
      await settle();
      final notifier = container.read(positionsProvider.notifier);

      await notifier.closePosition('POS-98121', Decimal.zero);
      expect(container.read(positionsProvider).errorMessage, isNotNull);
      expect(stub.calls.where((c) => c.contains('/positions/close')), isEmpty);

      await notifier.closePosition('POS-98121', Decimal.fromInt(3));
      expect(container.read(positionsProvider).errorMessage, isNotNull);
      expect(stub.calls.where((c) => c.contains('/positions/close')), isEmpty);

      await notifier.closePosition('POS-98121', Decimal.parse('1.5'));
      expect(container.read(positionsProvider).errorMessage, isNotNull);
      expect(stub.calls.where((c) => c.contains('/positions/close')), isEmpty);
    });

    test('reverse LONG→SHORT: POST /positions/reverse {position_id} + toast (TC_POS_004)', () async {
      final container = makeContainer();
      await settle();
      container.read(authProvider.notifier).markPinVerified();
      await settle();
      stub.newSide = 'SHORT';
      stub.quantity = 2;

      await container.read(positionsProvider.notifier).reversePosition('POS-98121');
      await settle();

      final state = container.read(positionsProvider);
      final khoai = state.positions.firstWhere((p) => p.positionId == 'POS-98121');
      expect(khoai.side, PositionSide.short);
      expect(khoai.openQuantity, Decimal.fromInt(2));
      expect(state.toastMessage, 'Đảo chiều vị thế thành công');
      expect(stub.calls, contains('POST /positions/reverse'));
      expect(stub.reverseBodies.single, <String, dynamic>{
        'position_id': 'POS-98121',
      });
    });

    test('reverse SHORT→LONG (giá trị response §10.1 new_side)', () async {
      final container = makeContainer();
      await settle();
      container.read(authProvider.notifier).markPinVerified();
      await settle();
      stub.newSide = 'LONG';
      stub.quantity = 1;

      await container.read(positionsProvider.notifier).reversePosition('POS-98122');
      await settle();

      final dong = container
          .read(positionsProvider)
          .positions
          .firstWhere((p) => p.positionId == 'POS-98122');
      expect(dong.side, PositionSide.long);
      expect(dong.openQuantity, Decimal.one);
    });

    test('API reverse lỗi → errorMessage, KHÔNG đổi side, không toast', () async {
      final container = makeContainer();
      await settle();
      container.read(authProvider.notifier).markPinVerified();
      await settle();
      stub.failReverse = true;

      await container.read(positionsProvider.notifier).reversePosition('POS-98121');
      await settle();

      final state = container.read(positionsProvider);
      // Pattern 08-05: errorMessage = `e.message` (không kèm mã code).
      expect(state.errorMessage, 'Không thể đảo chiều vị thế');
      expect(
        state.positions.firstWhere((p) => p.positionId == 'POS-98121').side,
        PositionSide.long,
      );
      expect(state.toastMessage, isNull);
    });

    test('PIN gate: chưa verify → pinRequired, KHÔNG gọi API; verify → tự gửi', () async {
      final container = makeContainer();
      await settle();
      final notifier = container.read(positionsProvider.notifier);

      await notifier.closePosition('POS-98121', Decimal.fromInt(2));
      var state = container.read(positionsProvider);
      expect(state.pinRequired, isTrue);
      expect(stub.calls.where((c) => c.contains('/positions/close')), isEmpty);

      container.read(authProvider.notifier).markPinVerified();
      await settle();

      state = container.read(positionsProvider);
      expect(state.pinRequired, isFalse);
      expect(stub.calls, contains('POST /positions/close'));
      expect(state.toastMessage, 'Đóng vị thế thành công');
      // Rule #6: body KHÔNG bao giờ chứa PIN.
      final body = stub.closeBodies.single;
      expect(
        body.keys.any((k) => k.toLowerCase().contains('pin')),
        isFalse,
        reason: 'Rule #6: không gửi PIN qua wire',
      );
      expect(body.containsKey('tradingPin'), isFalse);
    });

    test('cancelPinGate: bỏ màn PIN → hủy hành động chờ, không gửi lệnh', () async {
      final container = makeContainer();
      await settle();

      await container
          .read(positionsProvider.notifier)
          .closePosition('POS-98121', Decimal.fromInt(2));
      expect(container.read(positionsProvider).pinRequired, isTrue);

      container.read(positionsProvider.notifier).cancelPinGate();
      expect(container.read(positionsProvider).pinRequired, isFalse);

      container.read(authProvider.notifier).markPinVerified();
      await settle();
      expect(stub.calls.where((c) => c.contains('/positions/close')), isEmpty);
    });

    test('depth tick → marketPrice cập nhật realtime (LONG←Bid, SHORT←Ask)', () async {
      final container = makeContainer();
      await settle();

      // LONG KHOAI: Bid 1.324.000 (Ask 1.324.500 bị bỏ qua).
      depthController.add(MarketDepth(
        symbol: 'KHOAI TAY_LS218',
        bids: <DepthLevel>[
          DepthLevel(price: Decimal.parse('1324000'), quantity: Decimal.one),
        ],
        asks: <DepthLevel>[
          DepthLevel(price: Decimal.parse('1324500'), quantity: Decimal.one),
        ],
        timestamp: 1,
      ));
      // SHORT ĐỒNG: Ask 93.000.
      depthController.add(MarketDepth(
        symbol: 'ĐỒNG_LS220',
        bids: <DepthLevel>[
          DepthLevel(price: Decimal.parse('92900'), quantity: Decimal.one),
        ],
        asks: <DepthLevel>[
          DepthLevel(price: Decimal.parse('93000'), quantity: Decimal.one),
        ],
        timestamp: 2,
      ));
      await settle();

      final state = container.read(positionsProvider);
      final khoai = state.positions.firstWhere((p) => p.positionId == 'POS-98121');
      expect(khoai.marketPrice, Decimal.parse('1324000')); // LONG dùng Bid
      expect(khoai.floatingPnL, Decimal.parse('32000')); // (4000)×2×4

      final dong = state.positions.firstWhere((p) => p.positionId == 'POS-98122');
      expect(dong.marketPrice, Decimal.parse('93000')); // SHORT dùng Ask
      expect(dong.floatingPnL, Decimal.parse('2500')); // (500)×1×5
    });
  });

  // ── Task 3: Widget OpenPositionsTab (AC-1/2/3 UI) ──

  Future<(ProviderContainer, _PositionsStubApiClient,
      StreamController<MarketDepth>)>
      pumpTab(WidgetTester tester) async {
    final depthController = StreamController<MarketDepth>.broadcast();
    final stub = _PositionsStubApiClient();
    final container = ProviderContainer(
      overrides: <Override>[
        apiClientProvider.overrideWithValue(stub),
        depthStreamProvider.overrideWith((ref) => depthController.stream),
      ],
    );
    addTearDown(container.dispose);
    addTearDown(depthController.close);
    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: MaterialApp(
          home: Scaffold(
            body: SingleChildScrollView(
              padding: const EdgeInsets.all(16),
              child: const OpenPositionsTab(),
            ),
          ),
        ),
      ),
    );
    // Chờ loadOpenPositions (REST → fallback seed) hoàn tất.
    await tester.pump();
    await tester.pump();
    return (container, stub, depthController);
  }

  group('OpenPositionsTab — render, dialogs, PIN (HDSD 2.3.5.3)', () {
    testWidgets('Render danh sách: mã + badge LONG/SHORT + PnL tabular 2 màu (AC-1)',
        (tester) async {
      final (_, _, _) = await pumpTab(tester);

      expect(find.text('KHOAI TAY_LS218'), findsOneWidget);
      expect(find.text('CA CAO_LS218'), findsOneWidget);
      expect(find.text('LONG'), findsNWidgets(2));
      expect(find.text('SHORT'), findsNWidgets(2));
      expect(find.text('+40.000'), findsOneWidget); // KHOAI Long lãi
      expect(find.text('-13.500'), findsOneWidget); // CA CAO Long lỗ
      expect(find.text('Đóng'), findsNWidgets(4));
      expect(find.byIcon(Icons.swap_horiz), findsNWidgets(4));
      // Không còn placeholder 08-05.
      expect(find.textContaining('Plan 08-06'), findsNothing);
    });

    testWidgets('Không có vị thế mở → empty state "Chưa có vị thế mở" (AC-1)', (tester) async {
      final depthController = StreamController<MarketDepth>.broadcast();
      final stub = _PositionsStubApiClient()..hangOpen = true;
      final container = ProviderContainer(
        overrides: <Override>[
          apiClientProvider.overrideWithValue(stub),
          depthStreamProvider.overrideWith((ref) => depthController.stream),
        ],
      );
      addTearDown(container.dispose);
      addTearDown(depthController.close);
      await tester.pumpWidget(
        UncontrolledProviderScope(
          container: container,
          child: MaterialApp(
            home: Scaffold(
              body: const OpenPositionsTab(),
            ),
          ),
        ),
      );
      await tester.pump();

      expect(find.text('Chưa có vị thế mở'), findsOneWidget);
      expect(find.text('Đóng'), findsNothing);
    });

    testWidgets('Đóng toàn phần: dialog → Xác nhận → toast + vị thế biến mất (TC_POS_002)',
        (tester) async {
      final (container, stub, _) = await pumpTab(tester);
      container.read(authProvider.notifier).markPinVerified();
      await tester.pump();

      await tester.ensureVisible(find.text('Đóng').first);
      await tester.pump();
      await tester.tap(find.text('Đóng').first);
      await tester.pump();
      expect(find.text('Xác nhận đóng vị thế'), findsOneWidget);
      expect(find.textContaining('đang mở 2 lô'), findsOneWidget);

      await tester.tap(find.text('Xác nhận'));
      await tester.pump();
      await tester.pump();

      expect(find.text('KHOAI TAY_LS218'), findsNothing);
      expect(find.text('Đóng vị thế thành công'), findsOneWidget);
      expect(stub.calls, contains('POST /positions/close'));
      expect(container.read(positionsProvider).closedPositions.single.realizedPnl,
          Decimal.parse('40000'));
      // Flush SnackBar 4s để hết timer trước khi kết thúc test.
      await tester.pump(const Duration(seconds: 5));
    });

    testWidgets('Đóng một phần: stepper − → KL 1 lô → còn "KL 1" + toast (TC_POS_003)',
        (tester) async {
      final (container, _, _) = await pumpTab(tester);
      container.read(authProvider.notifier).markPinVerified();
      await tester.pump();

      await tester.ensureVisible(find.text('Đóng').first);
      await tester.pump();
      await tester.tap(find.text('Đóng').first);
      await tester.pump();

      await tester.tap(find.byIcon(Icons.remove));
      await tester.pump();
      await tester.tap(find.text('Xác nhận'));
      await tester.pump();
      await tester.pump();

      expect(find.textContaining('KL 1'), findsOneWidget); // KHOAI còn 1 lô
      expect(container.read(positionsProvider).closedPositions.single.realizedPnl,
          Decimal.parse('20000'));
      expect(find.text('Đóng vị thế thành công'), findsOneWidget);
      await tester.pump(const Duration(seconds: 5));
    });

    testWidgets('Đảo chiều đã verify PIN → toast + side flip LONG→SHORT (TC_POS_004)',
        (tester) async {
      final (container, stub, _) = await pumpTab(tester);
      container.read(authProvider.notifier).markPinVerified();
      await tester.pump();

      await tester.ensureVisible(find.byIcon(Icons.swap_horiz).first);
      await tester.pump();
      await tester.tap(find.byIcon(Icons.swap_horiz).first);
      await tester.pump();
      expect(find.text('Xác nhận đảo chiều vị thế'), findsOneWidget);
      expect(find.textContaining('lệnh MKT Bán khối lượng 4'), findsOneWidget);

      await tester.tap(find.text('Xác nhận'));
      await tester.pump();
      await tester.pump();

      // KHOAI LONG → SHORT: giờ 3 SHORT + 1 LONG (CA CAO).
      expect(find.text('Đảo chiều vị thế thành công'), findsOneWidget);
      expect(find.text('SHORT'), findsNWidgets(3));
      expect(find.text('LONG'), findsOneWidget);
      expect(stub.calls, contains('POST /positions/reverse'));
      await tester.pump(const Duration(seconds: 5));
    });

    testWidgets('Đảo chiều chưa verify PIN → mở PinVerificationScreen, chưa gọi API (AC-3)',
        (tester) async {
      // PinVerificationScreen (08-02) có pad PIN cao — tăng viewport như 08-05.
      tester.view.physicalSize = const Size(1080, 1800);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);

      final (container, stub, _) = await pumpTab(tester);

      await tester.ensureVisible(find.byIcon(Icons.swap_horiz).first);
      await tester.pump();
      await tester.tap(find.byIcon(Icons.swap_horiz).first);
      await tester.pump();
      await tester.tap(find.text('Xác nhận'));
      await tester.pump();

      expect(container.read(positionsProvider).pinRequired, isTrue);
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 350)); // route transition.

      expect(find.byType(PinVerificationScreen), findsOneWidget);
      expect(stub.calls.where((c) => c.contains('/positions/reverse')), isEmpty);
    });

    testWidgets('Depth tick → floating PnL cập nhật realtime (TC_POS_001)',
        (tester) async {
      final (container, _, depthController) = await pumpTab(tester);

      expect(find.text('+40.000'), findsOneWidget); // trước tick

      depthController.add(MarketDepth(
        symbol: 'KHOAI TAY_LS218',
        bids: <DepthLevel>[
          DepthLevel(price: Decimal.parse('1324000'), quantity: Decimal.one),
        ],
        asks: <DepthLevel>[
          DepthLevel(price: Decimal.parse('1324500'), quantity: Decimal.one),
        ],
        timestamp: 1,
      ));
      await tester.pump();
      await tester.pump();

      expect(find.text('+32.000'), findsOneWidget); // (1.324.000−1.320.000)×2×4
      expect(find.text('+40.000'), findsNothing);
      final khoai = container
          .read(positionsProvider)
          .positions
          .firstWhere((p) => p.positionId == 'POS-98121');
      expect(khoai.marketPrice, Decimal.parse('1324000'));
    });
  });
}