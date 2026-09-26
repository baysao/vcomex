import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:decimal/decimal.dart';
import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:fcom_mobile/app/app.dart';
import 'package:fcom_mobile/core/models/market_depth.dart';
import 'package:fcom_mobile/core/network/api_client.dart';
import 'package:fcom_mobile/core/network/websocket_client.dart';
import 'package:fcom_mobile/features/auth/presentation/screens/login_screen.dart';
import 'package:fcom_mobile/features/auth/presentation/screens/pin_verification_screen.dart';
import 'package:fcom_mobile/features/auth/providers/auth_provider.dart';
import 'package:fcom_mobile/features/trading/data/order_seed.dart';
import 'package:fcom_mobile/features/trading/models/order_models.dart';
import 'package:fcom_mobile/features/trading/presentation/screens/trading_screen.dart';
import 'package:fcom_mobile/features/trading/presentation/widgets/order_book_list.dart';
import 'package:fcom_mobile/features/trading/presentation/widgets/order_form_widget.dart';
import 'package:fcom_mobile/features/trading/providers/trading_provider.dart';

/// Stub ApiClient cho trading — ghi nhận request, không cần mạng thật.
/// `/orders/active` → seed; place/amend/cancel/cancel-all → trả OrderDTO.
class _TradingStubApiClient extends ApiClient {
  _TradingStubApiClient({this.failPlace = false});

  /// Khi `true`, POST /orders/place ném ApiException INSUFFICIENT_MARGIN.
  final bool failPlace;

  final List<String> calls = <String>[];
  final List<Map<String, dynamic>> placedBodies = <Map<String, dynamic>>[];

  @override
  Future<T?> getData<T>(
    String path, {
    Map<String, dynamic>? queryParameters,
    required T Function(dynamic data) decoder,
  }) async {
    calls.add('GET $path');
    if (path == '/orders/active') {
      return decoder(orderSeed.map((o) => o.toOrderJson()).toList());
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
    if (path == '/auth/login') {
      return decoder(<String, dynamic>{
        'accessToken': 'test-access-token',
        'refreshToken': 'test-refresh-token',
      });
    }
    if (path == '/orders/place') {
      if (failPlace) {
        throw const ApiException('INSUFFICIENT_MARGIN', 'Ký quỹ khả dụng không đủ');
      }
      final b = body as Map<String, dynamic>;
      placedBodies.add(b);
      return decoder(<String, dynamic>{
        'orderId': 9001,
        'clientOrderId': b['clientOrderId'],
        'contractCode': b['contractCode'],
        'side': b['side'],
        'orderType': b['orderType'],
        'price': b['price'],
        'stopPrice': b['stopPrice'],
        'quantity': b['quantity'],
        'filledQuantity': 0,
        'avgFilledPrice': '0',
        'orderStatus': 'SENT',
        'validityType': b['validityType'],
        'expireDate': b['expireDate'],
        'createdAt': '2026-09-26T08:00:00.000Z',
      });
    }
    if (path == '/orders/cancel-all') {
      return decoder(<String, dynamic>{'canceled': 8});
    }
    if (path.startsWith('/orders/') && path.endsWith('/cancel')) {
      final id = path.split('/')[2];
      return decoder(<String, dynamic>{
        ..._findOrder(id).toOrderJson(),
        'orderStatus': 'CANCELED',
      });
    }
    return null;
  }

  @override
  Future<T?> putData<T>(
    String path, {
    Object? body,
    required T Function(dynamic data) decoder,
  }) async {
    calls.add('PUT $path');
    final b = body as Map<String, dynamic>;
    final id = path.split('/')[2];
    return decoder(<String, dynamic>{
      ..._findOrder(id).toOrderJson(),
      'price': b['price'],
      'quantity': b['quantity'],
    });
  }

  TradingOrder _findOrder(String id) {
    return orderSeed.firstWhere(
      (o) => o.id == id,
      orElse: () => orderSeed.first,
    );
  }
}

/// Adapter ghi lại (method, path) của mọi request — unit test putData
/// KHÔNG cần mạng thật.
class _RecordingAdapter implements HttpClientAdapter {
  final List<(String, String)> requests = <(String, String)>[];

  @override
  Future<ResponseBody> fetch(
    RequestOptions options,
    Stream<Uint8List>? requestStream,
    Future<void>? cancelFuture,
  ) async {
    requests.add((options.method, options.path));
    return ResponseBody.fromString(
      jsonEncode(<String, dynamic>{
        'status': 'SUCCESS',
        'code': 'SUCCESS',
        'data': <String, dynamic>{'ok': true},
        'error': null,
      }),
      200,
      headers: <String, List<String>>{
        Headers.contentTypeHeader: <String>[Headers.jsonContentType],
      },
    );
  }

  @override
  void close({bool force = false}) {}
}

void main() {
  // ── Task 1: MarketDepth DTO (API §8.3.2) ──
  group('MarketDepth.fromDepthJson (API §8.3.2)', () {
    test('map đúng snake_case → Decimal, Bid/Ask đúng thứ tự', () {
      final depth = MarketDepth.fromDepthJson(<String, dynamic>{
        'symbol': 'KHOAI TAY_LS218',
        'bids': <Map<String, dynamic>>[
          <String, dynamic>{'price': 1955000, 'quantity': 10},
          <String, dynamic>{'price': 1954000, 'quantity': 25},
        ],
        'asks': <Map<String, dynamic>>[
          <String, dynamic>{'price': 1956000, 'quantity': 8},
        ],
        'timestamp': 1774261200123,
      });

      expect(depth.symbol, 'KHOAI TAY_LS218');
      expect(depth.bids.length, 2);
      expect(depth.bids[0].price, Decimal.parse('1955000'));
      expect(depth.bids[0].quantity, Decimal.parse('10'));
      expect(depth.bids[1].price, Decimal.parse('1954000'));
      expect(depth.bids[1].quantity, Decimal.parse('25'));
      expect(depth.asks.length, 1);
      expect(depth.asks[0].price, Decimal.parse('1956000'));
      expect(depth.asks[0].quantity, Decimal.parse('8'));
      expect(depth.bestBid, Decimal.parse('1955000'));
      expect(depth.bestAsk, Decimal.parse('1956000'));
      expect(depth.timestamp, 1774261200123);
    });

    test('thiếu bids/asks → danh sách rỗng, bestBid/bestAsk null', () {
      final depth = MarketDepth.fromDepthJson(<String, dynamic>{
        'symbol': 'ZCU26',
        'timestamp': 1774261200123,
      });

      expect(depth.bids, isEmpty);
      expect(depth.asks, isEmpty);
      expect(depth.bestBid, isNull);
      expect(depth.bestAsk, isNull);
    });

    test('mọi số là Decimal (FCom Rule #1 — không float)', () {
      final depth = MarketDepth.fromDepthJson(<String, dynamic>{
        'symbol': 'ĐỒNG_LS220',
        'bids': <Map<String, dynamic>>[
          <String, dynamic>{'price': 182000, 'quantity': 5.5},
        ],
        'asks': <Map<String, dynamic>>[],
        'timestamp': 1774261200123,
      });

      expect(depth.bids[0].price, isA<Decimal>());
      expect(depth.bids[0].quantity, isA<Decimal>());
      expect(depth.bids[0].quantity, Decimal.parse('5.5'));
    });
  });

  // ── Task 1: depthStream routing qua depth@ envelope ──
  group('WebSocketClient.decodeDepthEnvelope (API §8.3.2)', () {
    test('decode đúng khung push depth@ → MarketDepth', () {
      final depth = WebSocketClient.decodeDepthEnvelope(jsonEncode(
        <String, dynamic>{
          'stream': 'depth@KHOAI TAY_LS218',
          'data': <String, dynamic>{
            'symbol': 'KHOAI TAY_LS218',
            'bids': <Map<String, dynamic>>[
              <String, dynamic>{'price': 1955000, 'quantity': 10},
            ],
            'asks': <Map<String, dynamic>>[
              <String, dynamic>{'price': 1956000, 'quantity': 8},
            ],
            'timestamp': 1774261200123,
          },
        },
      ));

      expect(depth, isNotNull);
      expect(depth!.symbol, 'KHOAI TAY_LS218');
      expect(depth.bestBid, Decimal.parse('1955000'));
      expect(depth.bestAsk, Decimal.parse('1956000'));
    });

    test('trả null cho tin không phải depth@/payload không hợp lệ', () {
      expect(
        WebSocketClient.decodeDepthEnvelope(
          jsonEncode(<String, dynamic>{
            'stream': 'ticker@ZCU26',
            'data': <String, dynamic>{},
          }),
        ),
        isNull,
      );
      expect(WebSocketClient.decodeDepthEnvelope('không phải json'), isNull);
    });
  });

  // ── Task 1: close() đóng cả 2 controller — không leak dòng chảy ──
  group('WebSocketClient.close (đóng cả ticker + depth)', () {
    test('đóng cả 2 stream sau close(), không cần socket thật', () async {
      final client = WebSocketClient(url: 'wss://example.test/ws');
      var tickDone = false;
      var depthDone = false;
      client.tickerStream.listen((_) {}, onDone: () => tickDone = true);
      client.depthStream.listen((_) {}, onDone: () => depthDone = true);

      client.close();
      await Future<void>.delayed(Duration.zero);

      expect(tickDone, isTrue);
      expect(depthDone, isTrue);
    });
  });

  // ── Task 1: ApiClient.putData (PUT /orders/{id}/amend, API §4.2) ──
  group('ApiClient.putData (API §4.2)', () {
    test('gửi PUT đúng path + body và unwrap envelope', () async {
      final dio = Dio(BaseOptions(baseUrl: 'https://api.test'));
      final adapter = _RecordingAdapter();
      dio.httpClientAdapter = adapter;
      final client = ApiClient(dio: dio);

      final result = await client.putData<Map<String, dynamic>>(
        '/orders/ORD123/amend',
        body: <String, dynamic>{'price': '450.25'},
        decoder: (data) => data as Map<String, dynamic>,
      );

      expect(result?['ok'], isTrue);
      expect(adapter.requests, isNotEmpty);
      expect(adapter.requests.first.$1, 'PUT');
      expect(adapter.requests.first.$2, '/orders/ORD123/amend');
    });
  });

  // ── Task 2: TradingProvider — margin engine, validation, PIN, CRUD ──

  setUpAll(() {
    // AuthProvider.restoreSession đọc secure storage — mock cho mọi test.
    FlutterSecureStorage.setMockInitialValues(<String, String>{});
  });

  late StreamController<MarketDepth> depthController;
  late _TradingStubApiClient stub;

  ProviderContainer makeTradingContainer() {
    depthController = StreamController<MarketDepth>.broadcast();
    stub = _TradingStubApiClient();
    final container = ProviderContainer(
      overrides: <Override>[
        apiClientProvider.overrideWithValue(stub),
        depthStreamProvider.overrideWith((ref) => depthController.stream),
      ],
    );
    // Dựng notifier NGAY tại đây → `unawaited(loadActiveOrders())` bắt đầu;
    // test gọi `await settle()` sau đó để chờ sổ lệnh nạp xong.
    container.read(tradingProvider.notifier);
    return container;
  }

  /// Chờ mọi microtask của provider (loadActiveOrders / pending action sau PIN).
  Future<void> settle() async {
    for (var i = 0; i < 5; i++) {
      await Future<void>.delayed(Duration.zero);
    }
  }

  group('TradingProvider — margin engine (Rule #2, TC_ORD_002)', () {
    test('tạm tính ký quỹ đúng công thức Decimal; vượt ký quỹ → chặn không gọi API', () async {
      final container = makeTradingContainer();
      await settle();
      final notifier = container.read(tradingProvider.notifier);

      // KHOAI TAY_LS218: tick 500, size 4, ref 1325000.
      // estimatedMargin = 10 × 4 × 1,325,000 × 0.07 = 3,710,000.
      notifier.setQuantity(Decimal.fromInt(10));
      notifier.setPrice(Decimal.parse('1325000'));
      var state = container.read(tradingProvider);
      expect(state.estimatedMargin, Decimal.parse('3710000'));
      expect(state.hasMargin, isTrue);

      // maxQty = floor(98,500,000 ÷ 371,000) = 265 lot.
      expect(state.maxQtyByMargin, Decimal.fromInt(265));

      notifier.setQuantity(Decimal.fromInt(266));
      state = container.read(tradingProvider);
      expect(state.hasMargin, isFalse);

      await notifier.placeOrder();
      state = container.read(tradingProvider);
      expect(
        state.errorMessage,
        'INSUFFICIENT_MARGIN: Ký quỹ khả dụng không đủ',
      );
      expect(stub.calls.where((c) => c.contains('/orders/place')), isEmpty);
    });

    test('số liệu tất cả là Decimal (không float)', () async {
      final container = makeTradingContainer();
      await settle();
      final notifier = container.read(tradingProvider.notifier);
      notifier.setQuantity(Decimal.fromInt(3));
      notifier.setPrice(Decimal.parse('1325000'));
      final state = container.read(tradingProvider);
      expect(state.estimatedMargin, isA<Decimal>());
      expect(state.maxQtyByMargin, isA<Decimal>());
      expect(state.referencePrice, isA<Decimal>());
      expect(state.bidPrice, isA<Decimal>());
      expect(state.askPrice, isA<Decimal>());
    });
  });

  group('TradingProvider — validation STP/STL (TC_ORD_004/005)', () {
    test('STP BUY chặn Giá dừng ≤ giá thị trường; STP SELL chặn Giá dừng ≥ thị trường', () {
      final container = makeTradingContainer();
      final notifier = container.read(tradingProvider.notifier);
      notifier.setOrderType(OrderType.stp);
      notifier.setQuantity(Decimal.one);

      notifier.setSide(OrderSide.buy);
      notifier.setStopPrice(Decimal.parse('1324000'));
      expect(
        container.read(tradingProvider).validationError,
        'Lệnh STP BUY yêu cầu Giá dừng phải lớn hơn Giá thị trường hiện tại',
      );

      notifier.setSide(OrderSide.sell);
      notifier.setStopPrice(Decimal.parse('1326000'));
      expect(
        container.read(tradingProvider).validationError,
        'Lệnh STP SELL yêu cầu Giá dừng phải nhỏ hơn Giá thị trường hiện tại',
      );
    });

    test('STL đủ 4 chiều ràng buộc Giá dừng/Giá đặt; STL SELL hợp lệ theo TC_ORD_005', () {
      final container = makeTradingContainer();
      final notifier = container.read(tradingProvider.notifier);
      notifier.setOrderType(OrderType.stl);
      notifier.setQuantity(Decimal.one);
      // Giá đặt hợp lệ trước → cô lập đúng ràng buộc Giá dừng/Giá đặt.
      notifier.setPrice(Decimal.parse('1325000'));

      // BUY: muốn dừng > thị trường và Giá đặt ≥ Giá dừng.
      notifier.setSide(OrderSide.buy);
      notifier.setStopPrice(Decimal.parse('1324000')); // ≤ thị trường → lỗi
      expect(
        container.read(tradingProvider).validationError,
        'Lệnh STL BUY yêu cầu Giá dừng phải lớn hơn Giá thị trường hiện tại',
      );
      notifier.setStopPrice(Decimal.parse('1329000'));
      notifier.setPrice(Decimal.parse('1324000')); // < dừng → lỗi
      expect(
        container.read(tradingProvider).validationError,
        'Lệnh STL BUY yêu cầu Giá đặt phải lớn hơn hoặc bằng Giá dừng',
      );

      // SELL: muốn dừng < thị trường và Giá đặt ≤ Giá dừng.
      notifier.setSide(OrderSide.sell);
      notifier.setStopPrice(Decimal.parse('1326000')); // ≥ thị trường → lỗi
      expect(
        container.read(tradingProvider).validationError,
        'Lệnh STL SELL yêu cầu Giá dừng phải nhỏ hơn Giá thị trường hiện tại',
      );
      notifier.setStopPrice(Decimal.parse('1310000'));
      notifier.setPrice(Decimal.parse('1315000')); // > dừng → lỗi
      expect(
        container.read(tradingProvider).validationError,
        'Lệnh STL SELL yêu cầu Giá đặt phải nhỏ hơn hoặc bằng Giá dừng',
      );

      // TC_ORD_005: dừng 1310000 < thị trường, giá 1309000 ≤ dừng → hợp lệ.
      notifier.setPrice(Decimal.parse('1309000'));
      expect(container.read(tradingProvider).validationError, isNull);
    });

    test('LO cần giá > 0 và là bội số tickSize; KL ≥ 1 lô nguyên', () {
      final container = makeTradingContainer();
      final notifier = container.read(tradingProvider.notifier);

      expect(
        container.read(tradingProvider).validationError,
        'Khối lượng phải từ 1 lô',
      );

      notifier.setQuantity(Decimal.parse('2.5'));
      expect(
        container.read(tradingProvider).validationError,
        'Khối lượng phải từ 1 lô',
      );

      notifier.setQuantity(Decimal.one);
      notifier.setPrice(Decimal.parse('1324501')); // không chia hết 500
      expect(
        container.read(tradingProvider).validationError,
        'Giá đặt phải là bội số của bước giá (tickSize)',
      );

      notifier.setPrice(Decimal.parse('1325000'));
      expect(container.read(tradingProvider).validationError, isNull);

      notifier.setPrice(Decimal.zero); // chưa nhập giá
      expect(
        container.read(tradingProvider).validationError,
        'Vui lòng nhập giá đặt',
      );
    });

    test('MKT không cần giá (TC_ORD_003); GTD cần ngày hết hiệu lực', () {
      final container = makeTradingContainer();
      final notifier = container.read(tradingProvider.notifier);

      notifier.setOrderType(OrderType.mkt);
      notifier.setQuantity(Decimal.one);
      expect(container.read(tradingProvider).validationError, isNull);

      notifier.setOrderType(OrderType.lo);
      notifier.setQuantity(Decimal.one);
      notifier.setPrice(Decimal.parse('1325000'));
      notifier.setValidity(ValidityType.gtd);
      expect(
        container.read(tradingProvider).validationError,
        'Vui lòng chọn ngày hết hiệu lực',
      );
      notifier.setExpireDate(DateTime(2026, 10, 5));
      expect(container.read(tradingProvider).validationError, isNull);
    });
  });

  group('TradingProvider — margin slider (HDSD 2.3.1)', () {
    test('25/50/75/100% tính đúng KL theo % KL tối đa, làm tròn xuống lot', () async {
      final container = makeTradingContainer();
      await settle();
      final notifier = container.read(tradingProvider.notifier);

      notifier.setMarginPercent(Decimal.fromInt(25));
      expect(
        container.read(tradingProvider).quantity,
        Decimal.fromInt(66),
      ); // 265 × 0.25 = 66.25 → 66
      notifier.setMarginPercent(Decimal.fromInt(50));
      expect(
        container.read(tradingProvider).quantity,
        Decimal.fromInt(132),
      ); // 132.5 → 132
      notifier.setMarginPercent(Decimal.fromInt(75));
      expect(
        container.read(tradingProvider).quantity,
        Decimal.fromInt(198),
      ); // 198.75 → 198
      notifier.setMarginPercent(Decimal.fromInt(100));
      expect(
        container.read(tradingProvider).quantity,
        Decimal.fromInt(265),
      );

      expect(
        container.read(tradingProvider).marginPercent,
        Decimal.fromInt(100),
      );
    });
  });

  group('TradingProvider — PIN gate (TC_AUTH_004)', () {
    test('chưa verify PIN → placeOrder mở pinRequired, KHÔNG gọi API', () async {
      final container = makeTradingContainer();
      await settle();
      final notifier = container.read(tradingProvider.notifier);

      notifier.setQuantity(Decimal.one);
      notifier.setPrice(Decimal.parse('1325000'));
      await notifier.placeOrder();

      final state = container.read(tradingProvider);
      expect(state.pinRequired, isTrue);
      expect(stub.calls.where((c) => c.contains('/orders/place')), isEmpty);
    });

    test('markPinVerified → tự tiếp tục gửi lệnh đúng path/body; không gửi PIN (Rule #6)', () async {
      final container = makeTradingContainer();
      await settle();
      final notifier = container.read(tradingProvider.notifier);

      notifier.setQuantity(Decimal.one);
      notifier.setPrice(Decimal.parse('1325000'));
      await notifier.placeOrder();

      container.read(authProvider.notifier).markPinVerified();
      await settle();

      final state = container.read(tradingProvider);
      expect(state.pinRequired, isFalse);
      expect(state.orders.first.id, '9001');
      expect(state.orders.first.contractCode, 'KHOAI TAY_LS218');
      expect(state.toastMessage, 'Đặt lệnh thành công');
      expect(stub.calls, contains('POST /orders/place'));

      final body = stub.placedBodies.single;
      expect(body['contractCode'], 'KHOAI TAY_LS218');
      expect(body['side'], 'BUY');
      expect(body['orderType'], 'LO');
      expect(body['price'], '1325000');
      expect(body['quantity'], 1);
      expect(body['validityType'], 'DAY');
      expect(body['clientOrderId'], isNotEmpty);
      expect(body.containsKey('tradingPin'), isFalse); // Rule #6
      expect(body['stopPrice'], isNull); // LO không gửi giá dừng
    });

    test('API trả INSUFFICIENT_MARGIN → báo lỗi ký quỹ (nhánh catch)', () async {
      depthController = StreamController<MarketDepth>.broadcast();
      stub = _TradingStubApiClient(failPlace: true);
      final container = ProviderContainer(
        overrides: <Override>[
          apiClientProvider.overrideWithValue(stub),
          depthStreamProvider.overrideWith((ref) => depthController.stream),
        ],
      );
      container.read(tradingProvider.notifier);
      await settle();
      final notifier = container.read(tradingProvider.notifier);

      notifier.setQuantity(Decimal.one);
      notifier.setPrice(Decimal.parse('1325000'));
      container.read(authProvider.notifier).markPinVerified();
      await settle();

      await notifier.placeOrder();
      await settle();

      expect(
        container.read(tradingProvider).errorMessage,
        'INSUFFICIENT_MARGIN: Ký quỹ khả dụng không đủ',
      );
    });
  });

  group('TradingProvider — sổ lệnh CRUD + load more (HDSD 2.3.5–2.3.8)', () {
    test('Sổ lệnh mặc định 10 lệnh; loadMore mở rộng tới hết danh sách', () async {
      final container = makeTradingContainer();
      await settle();
      final state = container.read(tradingProvider);

      expect(state.orders.length, orderSeed.length); // 14 từ seed
      expect(state.visibleOrders.length, 10);

      container.read(tradingProvider.notifier).loadMore();
      expect(container.read(tradingProvider).visibleOrders.length, 14);

      container.read(tradingProvider.notifier).loadMore();
      expect(container.read(tradingProvider).visibleOrders.length, 14);
    });

    test('Hủy 1 lệnh → POST cancel → Đã hủy + toast (HDSD 2.3.8)', () async {
      final container = makeTradingContainer();
      await settle();
      final notifier = container.read(tradingProvider.notifier);

      await notifier.cancelOrder('ORD005'); // Khớp 1 phần → hủy được

      final state = container.read(tradingProvider);
      final order = state.orders.firstWhere((o) => o.id == 'ORD005');
      expect(order.status, OrderStatus.canceled);
      expect(state.toastMessage, 'Hủy lệnh thành công');
      expect(stub.calls, contains('POST /orders/ORD005/cancel'));
    });

    test('Hủy tất cả → PIN gate → toàn bộ lệnh hủy được chuyển Đã hủy (HDSD 2.3.6)', () async {
      final container = makeTradingContainer();
      await settle();
      final notifier = container.read(tradingProvider.notifier);

      final cancellableBefore =
          container.read(tradingProvider).cancellableOrders.length;
      expect(cancellableBefore, greaterThan(0));

      await notifier.cancelAll();
      expect(container.read(tradingProvider).pinRequired, isTrue);
      expect(stub.calls.where((c) => c.contains('/orders/cancel-all')), isEmpty);

      container.read(authProvider.notifier).markPinVerified();
      await settle();

      final state = container.read(tradingProvider);
      expect(state.cancellableOrders, isEmpty);
      expect(stub.calls, contains('POST /orders/cancel-all'));
      expect(state.toastMessage, 'Hủy lệnh thành công');
    });

    test('Sửa lệnh → PIN gate → PUT amend đổi Giá/KL + toast (HDSD 2.3.7)', () async {
      final container = makeTradingContainer();
      await settle();
      final notifier = container.read(tradingProvider.notifier);

      await notifier.amendOrder('ORD001', Decimal.parse('1326000'), Decimal.fromInt(3));
      expect(container.read(tradingProvider).pinRequired, isTrue);

      container.read(authProvider.notifier).markPinVerified();
      await settle();

      final state = container.read(tradingProvider);
      final order = state.orders.firstWhere((o) => o.id == 'ORD001');
      expect(order.price, Decimal.parse('1326000'));
      expect(order.quantity, Decimal.fromInt(3));
      expect(state.toastMessage, 'Sửa lệnh thành công');
      expect(stub.calls, contains('PUT /orders/ORD001/amend'));
    });
  });

  group('TradingProvider — depth@ merge Bid/Ask (TC_MKT_002)', () {
    test('depth của mã đang chọn cập nhật bid/ask realtime; mã khác bị bỏ qua', () async {
      final container = makeTradingContainer();
      await settle();
      final notifier = container.read(tradingProvider.notifier);
      notifier.setQuantity(Decimal.one);
      notifier.setPrice(Decimal.parse('1325000'));

      depthController.add(MarketDepth(
        symbol: 'KHOAI TAY_LS218',
        bids: <DepthLevel>[
          DepthLevel(price: Decimal.parse('1324500'), quantity: Decimal.fromInt(10)),
        ],
        asks: <DepthLevel>[
          DepthLevel(price: Decimal.parse('1325500'), quantity: Decimal.fromInt(5)),
        ],
        timestamp: 1774261200123,
      ));
      await settle();

      var state = container.read(tradingProvider);
      expect(state.bidPrice, Decimal.parse('1324500'));
      expect(state.askPrice, Decimal.parse('1325500'));
      expect(state.estimatedMargin, Decimal.parse('371000')); // 1 × 4 × 1,325,000 × 0.07

      // depth mã khác → giữ nguyên bid/ask.
      depthController.add(MarketDepth(
        symbol: 'ĐỒNG_LS220',
        bids: <DepthLevel>[
          DepthLevel(price: Decimal.parse('92950'), quantity: Decimal.fromInt(3)),
        ],
        asks: <DepthLevel>[],
        timestamp: 1774261200124,
      ));
      await settle();

      state = container.read(tradingProvider);
      expect(state.bidPrice, Decimal.parse('1324500'));
      expect(state.askPrice, Decimal.parse('1325500'));
    });

    test('selectSymbol đổi mã → reset depth cũ', () async {
      final container = makeTradingContainer();
      await settle();
      final notifier = container.read(tradingProvider.notifier);

      depthController.add(MarketDepth(
        symbol: 'KHOAI TAY_LS218',
        bids: <DepthLevel>[
          DepthLevel(price: Decimal.parse('1324500'), quantity: Decimal.fromInt(10)),
        ],
        asks: <DepthLevel>[],
        timestamp: 1774261200123,
      ));
      await settle();
      expect(container.read(tradingProvider).bidPrice, Decimal.parse('1324500'));

      notifier.selectSymbol('ĐỒNG_LS220');
      final state = container.read(tradingProvider);
      expect(state.selectedSymbol, 'ĐỒNG_LS220');
      expect(state.bidPrice, Decimal.parse('92950')); // fallback seed ĐỒNG
    });
  });

  // ── Task 3: Widgets form đặt lệnh (HDSD 2.3.1–2.3.4) ──

  // Helper chung cho widget tests (Task 3 + Task 4).
  Finder fieldOf(String key) => find.descendant(
        of: find.byKey(ValueKey<String>(key)),
        matching: find.byType(TextField),
      );

  Future<void> tapVisible(WidgetTester tester, Finder finder) async {
    await tester.ensureVisible(finder);
    await tester.pump();
    await tester.tap(finder);
    await tester.pump();
  }

  /// Dựng shell test chung (UncontrolledProviderScope + MaterialApp + scroll):
  /// override apiClientProvider/depthStreamProvider, notifier dựng NGAY.
  Future<(ProviderContainer, _TradingStubApiClient,
      StreamController<MarketDepth>)> pumpShell(
    WidgetTester tester, {
    required Widget child,
  }) async {
    final depthController = StreamController<MarketDepth>.broadcast();
    final stub = _TradingStubApiClient();
    final container = ProviderContainer(
      overrides: <Override>[
        apiClientProvider.overrideWithValue(stub),
        depthStreamProvider.overrideWith((ref) => depthController.stream),
      ],
    );
    addTearDown(container.dispose);
    addTearDown(depthController.close);
    // Dựng notifier NGAY → loadActiveOrders chạy; widget đọc cùng instance.
    container.read(tradingProvider.notifier);
    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: MaterialApp(
          home: Scaffold(
            body: SingleChildScrollView(
              padding: const EdgeInsets.all(16),
              child: child,
            ),
          ),
        ),
      ),
    );
    await tester.pump();
    return (container, stub, depthController);
  }

  Future<(ProviderContainer, _TradingStubApiClient,
      StreamController<MarketDepth>)> pumpForm(
    WidgetTester tester,
  ) async {
    return pumpShell(tester, child: const OrderFormWidget());
  }

  /// Dựng TradingScreen trực tiếp — MaterialApp + Scaffold nội tại (screen tự
  /// cuộn, không cần wrapper scroll như pumpShell).
  Future<(ProviderContainer, _TradingStubApiClient,
      StreamController<MarketDepth>)> pumpTradeScreen(
    WidgetTester tester,
  ) async {
    final depthController = StreamController<MarketDepth>.broadcast();
    final stub = _TradingStubApiClient();
    final container = ProviderContainer(
      overrides: <Override>[
        apiClientProvider.overrideWithValue(stub),
        depthStreamProvider.overrideWith((ref) => depthController.stream),
      ],
    );
    addTearDown(container.dispose);
    addTearDown(depthController.close);
    container.read(tradingProvider.notifier);
    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: const MaterialApp(home: TradingScreen()),
      ),
    );
    await tester.pump();
    return (container, stub, depthController);
  }

  group('OrderFormWidget — form widgets (HDSD 2.3)', () {

    testWidgets('Mua/LONG mặc định; bấm Bán → nút chính "Đặt lệnh Bán"',
        (tester) async {
      final (container, _, _) = await pumpForm(tester);

      expect(find.text('Đặt lệnh Mua'), findsOneWidget);
      expect(container.read(tradingProvider).side, OrderSide.buy);

      await tapVisible(tester, find.text('Bán'));
      expect(find.text('Đặt lệnh Bán'), findsOneWidget);
      expect(container.read(tradingProvider).side, OrderSide.sell);
    });

    testWidgets('Đổi loại lệnh → hiện/ẩn trường Giá đặt / Giá dừng đúng HDSD',
        (tester) async {
      final (_, _, _) = await pumpForm(tester);

      // LO mặc định: chỉ có Giá đặt.
      expect(fieldOf('trading.priceField'), findsOneWidget);
      expect(fieldOf('trading.stopField'), findsNothing);

      // MKT: không cần giá (TC_ORD_003).
      await tapVisible(tester, find.text('MKT'));
      expect(fieldOf('trading.priceField'), findsNothing);
      expect(fieldOf('trading.stopField'), findsNothing);

      // STP: chỉ có Giá dừng.
      await tapVisible(tester, find.text('STP'));
      expect(fieldOf('trading.stopField'), findsOneWidget);
      expect(fieldOf('trading.priceField'), findsNothing);

      // STL: cả Giá dừng + Giá đặt.
      await tapVisible(tester, find.text('STL'));
      expect(fieldOf('trading.stopField'), findsOneWidget);
      expect(fieldOf('trading.priceField'), findsOneWidget);
    });

    testWidgets('Nhập giá + nút ± bước tickSize (KHOAI TAY: 500)', (tester) async {
      final (container, _, _) = await pumpForm(tester);
      final priceField = fieldOf('trading.priceField');

      await tester.enterText(priceField, '1325000');
      await tester.pump();
      expect(container.read(tradingProvider).price, Decimal.parse('1325000'));

      final plus = find.descendant(
        of: find.byKey(const ValueKey<String>('trading.priceField')),
        matching: find.text('+'),
      );
      await tapVisible(tester, plus);
      expect(container.read(tradingProvider).price, Decimal.parse('1325500'));

      final minus = find.descendant(
        of: find.byKey(const ValueKey<String>('trading.priceField')),
        matching: find.text('-'),
      );
      await tapVisible(tester, minus);
      expect(container.read(tradingProvider).price, Decimal.parse('1325000'));
    });

    testWidgets('QuickQtySlider: +1/+5/+10/Max cập nhật KL; slider đổi % KL',
        (tester) async {
      final (container, _, _) = await pumpForm(tester);

      await tapVisible(tester, find.text('+1'));
      expect(container.read(tradingProvider).quantity, Decimal.one);

      await tapVisible(tester, find.text('+5'));
      expect(container.read(tradingProvider).quantity, Decimal.fromInt(6));

      await tapVisible(tester, find.text('Max'));
      expect(
        container.read(tradingProvider).quantity,
        Decimal.fromInt(265), // maxQtyByMargin KHOAI TAY (tick 500, size 4).
      );

      // Bấm thanh trượt ở ~75% → setMarginPercent(75) → 265 × 0.75 = 198 lô.
      final slider = find.byType(Slider);
      await tester.ensureVisible(slider);
      await tester.pump();
      final rect = tester.getRect(slider);
      await tester.tapAt(Offset(rect.left + rect.width * 0.55, rect.center.dy));
      await tester.pump();
      expect(container.read(tradingProvider).quantity, Decimal.fromInt(198));
      expect(container.read(tradingProvider).marginPercent, Decimal.fromInt(75));
    });

    testWidgets('Validity GTD → hiện ô chọn ngày hết hiệu lực', (tester) async {
      final _ = await pumpForm(tester);

      expect(find.text('Chọn ngày'), findsNothing);
      await tapVisible(tester, find.text('GTD'));
      expect(find.text('Chọn ngày'), findsOneWidget);

      await tapVisible(tester, find.text('Trong ngày'));
      expect(find.text('Chọn ngày'), findsNothing);
    });

    testWidgets('Đặt lệnh chưa verify PIN → mở PinVerificationScreen, chưa gọi API',
        (tester) async {
      // PinVerificationScreen (08-02) có pad PIN cao — test surface mặc định
      // 600px bị overflow; tăng chiều cao viewport cho test này.
      tester.view.physicalSize = const Size(1080, 1800);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);

      final (container, stub, _) = await pumpForm(tester);

      await tester.enterText(fieldOf('trading.priceField'), '1325000');
      await tester.enterText(fieldOf('trading.qtyField'), '1');
      await tester.pump();

      final button = find.text('Đặt lệnh Mua');
      await tester.ensureVisible(button);
      await tester.pump();
      await tester.tap(button);
      await tester.pump();
      expect(
        container.read(tradingProvider).pinRequired,
        isTrue,
        reason: 'PIN gate bật trạng thái chờ',
      );
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 350)); // route transition.

      expect(find.byType(PinVerificationScreen), findsOneWidget);
      expect(container.read(tradingProvider).pinRequired, isTrue);
      expect(stub.calls.where((c) => c.contains('/orders/place')), isEmpty);
    });

    testWidgets('Đã verify PIN → gửi lệnh đúng body, KHÔNG bao giờ gửi PIN',
        (tester) async {
      final (container, stub, _) = await pumpForm(tester);
      container.read(authProvider.notifier).markPinVerified();

      await tester.enterText(fieldOf('trading.priceField'), '1325000');
      await tester.enterText(fieldOf('trading.qtyField'), '1');
      await tester.pump();

      final button = find.text('Đặt lệnh Mua');
      await tester.ensureVisible(button);
      await tester.pump();
      await tester.tap(button);
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 50));

      final state = container.read(tradingProvider);
      expect(state.toastMessage, 'Đặt lệnh thành công');
      expect(state.orders.first.id, '9001');
      expect(stub.calls, contains('POST /orders/place'));

      final body = stub.placedBodies.single;
      expect(body['contractCode'], 'KHOAI TAY_LS218');
      expect(body['side'], 'BUY');
      expect(body['orderType'], 'LO');
      expect(body['price'], '1325000');
      expect(body['quantity'], 1);
      expect(body['validityType'], 'DAY');
      expect(body.containsKey('tradingPin'), isFalse); // Rule #6
      expect(body['stopPrice'], isNull);
    });

    testWidgets('Vượt ký quỹ → cảnh báo đỏ, nút "Đặt lệnh" bị tắt (Rule #2)',
        (tester) async {
      final (container, stub, _) = await pumpForm(tester);

      await tester.enterText(fieldOf('trading.priceField'), '1325000');
      await tester.enterText(fieldOf('trading.qtyField'), '400'); // 400 lô > max 265.
      await tester.pump();

      expect(find.text('Ký quỹ khả dụng không đủ để đặt lệnh này'), findsOneWidget);

      ElevatedButton button(String label) =>
          tester.widget<ElevatedButton>(
            find.ancestor(
              of: find.text(label),
              matching: find.byType(ElevatedButton),
            ),
          );
      expect(button('Đặt lệnh Mua').onPressed, isNull);

      await tester.tap(find.text('Đặt lệnh Mua'), warnIfMissed: false);
      await tester.pump();
      expect(stub.calls.where((c) => c.contains('/orders/place')), isEmpty);
      expect(container.read(tradingProvider).errorMessage, isNull);
    });

    testWidgets('depth@ realtime → Bid/Ask hiển thị tabular (TC_MKT_002)',
        (tester) async {
      final (container, _, depthController) = await pumpForm(tester);

      depthController.add(MarketDepth(
        symbol: 'KHOAI TAY_LS218',
        bids: <DepthLevel>[
          DepthLevel(price: Decimal.parse('1324500'), quantity: Decimal.fromInt(10)),
        ],
        asks: <DepthLevel>[
          DepthLevel(price: Decimal.parse('1325500'), quantity: Decimal.fromInt(5)),
        ],
        timestamp: 1774261200123,
      ));
      await tester.pump();
      await tester.pump();

      expect(find.text('1.324.500'), findsOneWidget);
      expect(find.text('1.325.500'), findsOneWidget);
      expect(container.read(tradingProvider).bidPrice, Decimal.parse('1324500'));
    });

    testWidgets('Đổi mã hợp đồng qua dropdown → Bid/Ask seed mã mới', (tester) async {
      final (container, _, _) = await pumpForm(tester);

      await tester.tap(find.text('KHOAI TAY_LS218'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('ĐỒNG_LS220').last);
      await tester.pumpAndSettle();

      expect(container.read(tradingProvider).selectedSymbol, 'ĐỒNG_LS220');
      // Seed bid ĐỒNG_LS220 = 92.950 → format VN "92.950".
      expect(find.text('92.950'), findsOneWidget);
    });
  });

  // ── Task 4: Sổ lệnh + Sửa/Hủy lệnh (HDSD 2.3.5–2.3.8) ──

  group('OrderBookList — sổ lệnh (HDSD 2.3.5–2.3.8)', () {
    testWidgets('Tab đổi → lọc điều kiện; Vị thế mở hiện vị thế thật (08-06), Xem thêm placeholder',
        (tester) async {
      final (_, _, _) = await pumpShell(tester, child: const OrderBookList());

      // Tab Sổ lệnh mặc định: 10 lệnh đầu; dòng ORD001 có KL 2/0 + Giá tabular.
      expect(find.text('KHOAI TAY_LS218'), findsOneWidget);
      expect(find.text('KL 2/0 · Giá 1.325.000'), findsOneWidget);
      expect(find.text('Hủy tất cả'), findsOneWidget);
      // Lệnh khớp hết (filled) / không hủy được → 7 nút ✕ cho 10 lệnh đầu.
      expect(find.byIcon(Icons.close), findsNWidgets(7));

      // Tab Sổ lệnh điều kiện: chỉ STP/STL (3 trong 10 đầu).
      await tapVisible(tester, find.text('Sổ lệnh điều kiện'));
      expect(find.text('CA PHE_ROBUSTA_LS220'), findsOneWidget);
      expect(find.text('QUẶNG SẮT_LS218'), findsOneWidget);
      expect(find.text('GAO_TE_LS220'), findsOneWidget);
      expect(find.text('KHOAI TAY_LS218'), findsNothing);
      expect(find.byIcon(Icons.close), findsNWidgets(3));

      // Tab Vị thế mở (08-06): danh sách vị thế thật — stub `/positions/open`
      // trả null → fallback positionSeed (4 vị thế: KHOAI Long lãi +40.000...).
      await tapVisible(tester, find.text('Vị thế mở'));
      await tester.pump();
      await tester.pump();
      expect(find.text('Chưa có vị thế mở'), findsNothing);
      expect(find.text('Đóng'), findsNWidgets(4));
      expect(find.text('+40.000'), findsOneWidget); // Long KHOAI TAY PnL seed.
      expect(find.text('-13.500'), findsOneWidget); // Long CA CAO lỗ.

      await tapVisible(tester, find.text('Xem thêm'));
      expect(find.text('Lịch sử lệnh · Quản lý Sổ lệnh đầy đủ — Plan sau'),
          findsOneWidget);
    });

    testWidgets('Tải thêm → 14 lệnh hiện đủ, nút biến mất (HDSD 2.3.5)',
        (tester) async {
      final (container, _, _) = await pumpShell(tester, child: const OrderBookList());

      expect(find.text('KHÍ TỰ NHIÊN_LS221'), findsNothing); // ORD011 chưa hiện
      await tapVisible(tester, find.text('Tải thêm'));

      expect(find.text('KHÍ TỰ NHIÊN_LS221'), findsOneWidget);
      expect(find.text('BÔNG_LS219'), findsOneWidget); // ORD013 expired hiện ra
      expect(container.read(tradingProvider).visibleCount, 14);
      expect(find.text('Tải thêm'), findsNothing); // đã hết lệnh trong seed
    });

    testWidgets('Hủy 1 lệnh: popup xác nhận → "Đã hủy", KHÔNG cần PIN (2.3.8)',
        (tester) async {
      final (container, stub, _) = await pumpShell(tester, child: const OrderBookList());

      await tapVisible(tester, find.byIcon(Icons.close).first);
      expect(find.text('Hủy lệnh'), findsOneWidget);
      expect(find.text('Hủy lệnh KHOAI TAY_LS218 Mua 2 lô?'), findsOneWidget);

      // Chọn "Hủy bỏ" → không làm gì.
      await tapVisible(tester, find.text('Hủy bỏ'));
      expect(
        container.read(tradingProvider).orders.firstWhere((o) => o.id == 'ORD001').status,
        OrderStatus.sent,
      );

      // Mở lại + xác nhận → hủy thật.
      await tapVisible(tester, find.byIcon(Icons.close).first);
      await tapVisible(tester, find.text('Xác nhận'));
      await tester.pumpAndSettle();

      final order =
          container.read(tradingProvider).orders.firstWhere((o) => o.id == 'ORD001');
      expect(order.status, OrderStatus.canceled);
      expect(stub.calls, contains('POST /orders/ORD001/cancel'));
      expect(container.read(tradingProvider).toastMessage, 'Hủy lệnh thành công');
      expect(find.text('Hủy tất cả'), findsOneWidget); // còn 6 lệnh hủy được
    });

    testWidgets('Hủy tất cả: popup liệt kê 8 lệnh → xác nhận + PIN → toàn bộ Đã hủy (2.3.6)',
        (tester) async {
      final (container, stub, _) = await pumpShell(tester, child: const OrderBookList());
      container.read(authProvider.notifier).markPinVerified();

      await tapVisible(tester, find.text('Hủy tất cả'));
      expect(find.text('Hủy tất cả lệnh (8)'), findsOneWidget);
      expect(find.textContaining('KHOAI TAY_LS218 Mua LO'), findsOneWidget);

      await tapVisible(tester, find.text('Xác nhận'));
      await tester.pumpAndSettle();

      final state = container.read(tradingProvider);
      expect(state.orders.every((o) => !o.isCancellable), isTrue);
      expect(state.toastMessage, 'Hủy lệnh thành công');
      expect(stub.calls, contains('POST /orders/cancel-all'));
      expect(find.text('Hủy tất cả'), findsNothing); // hết lệnh để hủy
    });

    testWidgets('Sửa lệnh: sheet sửa Giá/KL → PUT /amend qua PIN gate (2.3.7)',
        (tester) async {
      final (container, stub, _) = await pumpShell(tester, child: const OrderBookList());
      container.read(authProvider.notifier).markPinVerified();

      await tapVisible(tester, find.text('Sửa').first);
      await tester.pumpAndSettle(); // sheet animate

      expect(find.text('Sửa lệnh ORD001'), findsOneWidget);
      expect(find.text('Sửa lệnh ORD001'), findsOneWidget);

      final priceField = find.descendant(
        of: find.byKey(const ValueKey<String>('modify.priceField')),
        matching: find.byType(TextField),
      );
      await tester.enterText(priceField, '1326000');
      final qtyField = find.descendant(
        of: find.byKey(const ValueKey<String>('modify.qtyField')),
        matching: find.byType(TextField),
      );
      await tester.enterText(qtyField, '3');
      await tester.pump();

      await tapVisible(tester, find.text('Xác nhận sửa'));
      await tester.pumpAndSettle(); // sheet đóng + amend hoàn tất

      final order =
          container.read(tradingProvider).orders.firstWhere((o) => o.id == 'ORD001');
      expect(order.price, Decimal.parse('1326000'));
      expect(order.quantity, Decimal.fromInt(3));
      expect(stub.calls, contains('PUT /orders/ORD001/amend'));
      expect(container.read(tradingProvider).toastMessage, 'Sửa lệnh thành công');
    });
  });

  // ── Task 5: TradingScreen + route /trade (HDSD Mục 2.3) ──

  group('TradingScreen — /trade (HDSD 2.3)', () {
    setUp(() {
      SharedPreferences.setMockInitialValues({});
    });

    testWidgets('form + Sổ lệnh hiển thị; đặt lệnh thành công → SnackBar toast',
        (tester) async {
      final (container, stub, _) = await pumpTradeScreen(tester);
      container.read(authProvider.notifier).markPinVerified();

      expect(find.text('Giao dịch'), findsOneWidget); // AppBar
      expect(find.text('Đặt lệnh Mua'), findsOneWidget);
      expect(find.text('Sổ lệnh'), findsWidgets); // header + tab chip active

      // Đặt lệnh LO hợp lệ → toast 'Đặt lệnh thành công' qua SnackBar.
      await tester.enterText(fieldOf('trading.priceField'), '1325000');
      await tester.enterText(fieldOf('trading.qtyField'), '1');
      await tester.pump();
      await tapVisible(tester, find.text('Đặt lệnh Mua'));
      await tester.pump(); // placeOrder future hoàn tất
      await tester.pump(const Duration(milliseconds: 300)); // SnackBar vào

      expect(find.text('Đặt lệnh thành công'), findsOneWidget);
      expect(stub.calls, contains('POST /orders/place'));

      // Đẩy SnackBar hết timer 4s để test không còn pending timer.
      await tester.pump(const Duration(seconds: 5));
      await tester.pumpAndSettle();
    });

    testWidgets('router smoke: đăng nhập → tab Giao dịch = TradingScreen',
        (tester) async {
      final depthController = StreamController<MarketDepth>.broadcast();
      addTearDown(depthController.close);
      final stub = _TradingStubApiClient();
      final container = ProviderContainer(
        overrides: <Override>[
          apiClientProvider.overrideWithValue(stub),
          depthStreamProvider.overrideWith((ref) => depthController.stream),
        ],
      );
      addTearDown(container.dispose);

      await tester.pumpWidget(
        UncontrolledProviderScope(
          container: container,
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

      // Tab Giao dịch (BottomNavigationBar) → /trade → TradingScreen.
      await tester.tap(find.text('Giao dịch'));
      await tester.pumpAndSettle();

      expect(find.byType(TradingScreen), findsOneWidget);
      expect(find.text('Sổ lệnh'), findsWidgets); // thay vì placeholder 08-01
    });
  });
}