import 'dart:async';

import 'package:decimal/decimal.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/models/account_summary.dart';
import '../../../core/models/market_depth.dart';
import '../../../core/network/api_client.dart';
import '../../../core/network/websocket_client.dart';
import '../../auth/providers/auth_provider.dart';
import '../../home/data/seed_market_data.dart';
import '../../watchlist/data/contract_spec_seed.dart';
import '../../watchlist/models/contract_spec.dart';
import '../data/order_seed.dart';
import '../models/order_models.dart';

/// Tỷ lệ ký quỹ ban đầu seed (`initialMarginRate` — MXV, ghi chú nguồn).
/// Mọi số `Decimal` (FCom Rule #1). Khi có backend thật → API trả tỷ lệ ký quỹ.
final Decimal tradingInitialMarginRate = Decimal.parse('0.07');

/// Trạng thái màn Giao dịch: form đặt lệnh + sổ lệnh + ký quỹ + PIN gate.
class TradingState {
  const TradingState({
    required this.selectedSymbol,
    required this.side,
    required this.orderType,
    required this.price,
    required this.stopPrice,
    required this.quantity,
    required this.validity,
    required this.expireDate,
    required this.marginPercent,
    required this.orders,
    required this.visibleCount,
    required this.tab,
    required this.account,
    required this.lastDepth,
    required this.pinRequired,
    required this.errorMessage,
    required this.toastMessage,
  });

  /// Mã hợp đồng đang chọn (mặc định mã đầu catalog 08-03).
  final String selectedSymbol;

  /// Hướng lệnh: Mua (LONG) / Bán (SHORT).
  final OrderSide side;

  /// Loại lệnh LO/MKT/STP/STL.
  final OrderType orderType;

  /// Giá đặt (LO/STL) — `0` = chưa nhập.
  final Decimal price;

  /// Giá dừng (STP/STL) — `0` = chưa nhập.
  final Decimal stopPrice;

  /// Khối lượng (lot, nguyên dương).
  final Decimal quantity;

  /// Ngày hiệu lực (HDSD 2.3.1 Bước 2).
  final ValidityType validity;

  /// Ngày hết hiệu lực khi GTD.
  final DateTime? expireDate;

  /// Tỷ lệ ký quỹ dùng (25/50/75/100% KL tối đa) — HDSD 2.3.1.
  final Decimal marginPercent;

  /// Sổ lệnh (REST `/orders/active` + seed fallback).
  final List<TradingOrder> orders;

  /// Số lệnh đang render — mặc định 10, "Tải thêm" tăng dần (HDSD 2.3.5).
  final int visibleCount;

  /// Tab đang xem trong Sổ lệnh.
  final OrderBookTab tab;

  /// Ký quỹ khả dụng seed (AccountSummary 08-01 — hiển thị tabular).
  final AccountSummary account;

  /// Độ sâu DOM mới nhất từ kênh `depth@{symbol}` (08-05) — null khi chưa có.
  final MarketDepth? lastDepth;

  /// `true` = cần mở PinVerificationScreen trước khi thực hiện thao tác.
  final bool pinRequired;

  /// Lỗi nghiệp vụ/API hiện tại (inline).
  final String? errorMessage;

  /// Toast thành công một lần (đọc xong → `clearToast`).
  final String? toastMessage;

  // ── Derived getters ──

  /// Spec hợp đồng (tickSize/contractSize) theo symbol đang chọn.
  ContractSpec get spec => contractSpecOf(selectedSymbol);

  /// Giá tham chiếu (reference) từ seed catalog 08-03.
  Decimal get referencePrice {
    for (final row in marketSeedRows) {
      if (row.data.symbol == selectedSymbol) return row.data.lastPrice;
    }
    return Decimal.zero;
  }

  /// Bid seed (kênh depth@ chưa có tick → fallback Bid 08-03).
  Decimal get seedBidPrice {
    for (final row in marketSeedRows) {
      if (row.data.symbol == selectedSymbol) return row.data.bidPrice;
    }
    return Decimal.zero;
  }

  /// Ask seed (fallback khi chưa có depth realtime).
  Decimal get seedAskPrice {
    for (final row in marketSeedRows) {
      if (row.data.symbol == selectedSymbol) return row.data.askPrice;
    }
    return Decimal.zero;
  }

  /// Bid realtime (depth@) — fallback seed khi chưa có tick.
  Decimal get bidPrice => lastDepth?.bestBid ?? seedBidPrice;

  /// Ask realtime (depth@) — fallback seed khi chưa có tick.
  Decimal get askPrice => lastDepth?.bestAsk ?? seedAskPrice;

  /// Giá dùng để tạm tính ký quỹ: Giá đặt (LO/STL) hoặc Giá tham chiếu
  /// khi loại lệnh không nhập giá (MKT/STP).
  Decimal get priceForMargin =>
      price > Decimal.zero ? price : referencePrice;

  /// Tạm tính ký quỹ pre-trade (Rule #2):
  /// `KL × Size hợp đồng × Giá × tỷ lệ ký quỹ` — Decimal, tabular.
  Decimal get estimatedMargin =>
      quantity * spec.contractSize * priceForMargin * tradingInitialMarginRate;

  /// KL tối đa theo ký quỹ khả dụng (lot, làm tròn xuống).
  Decimal get maxQtyByMargin {
    final denominator =
        priceForMargin * spec.contractSize * tradingInitialMarginRate;
    if (denominator <= Decimal.zero) return Decimal.zero;
    final lots = (account.usableBalance / denominator).floor().toInt();
    return lots < 1 ? Decimal.zero : Decimal.fromInt(lots);
  }

  /// Đủ ký quỹ để đặt lênh không? (TC_ORD_002).
  bool get hasMargin => estimatedMargin <= account.usableBalance;

  /// Các lệnh đang render theo `visibleCount` (HDSD 2.3.5: mặc định 10).
  List<TradingOrder> get visibleOrders =>
      orders.take(visibleCount).toList();

  /// Lệnh còn hủy được — dùng cho nút "Hủy tất cả" (HDSD 2.3.6).
  List<TradingOrder> get cancellableOrders =>
      orders.where((o) => o.isCancellable).toList();

  /// Lệnh điều kiện STP/STL — tab "Sổ lệnh điều kiện" (HDSD 2.3.5).
  List<TradingOrder> get conditionalOrders =>
      orders
          .where((o) => o.type == OrderType.stp || o.type == OrderType.stl)
          .toList();

  /// Lỗi nghiệp vụ đầu tiên của form (rỗng/null = hợp lệ).
  ///
  /// Quy tắc theo TC_ORD_004/005 + Rule #2: KL ≥ 1 lô nguyên, giá > 0 và
  /// đúng bước giá `tickSize`; STP/STL ràng buộc Giá dừng so với giá thị
  /// trường theo chiều Mua (dừng > thị trường) / Bán (dừng < thị trường).
  String? get validationError {
    if (quantity < Decimal.one || quantity != Decimal.fromInt(quantity.toInt())) {
      return 'Khối lượng phải từ 1 lô';
    }
    switch (orderType) {
      case OrderType.lo:
        if (price <= Decimal.zero) return 'Vui lòng nhập giá đặt';
        if (price % spec.tickSize != Decimal.zero) {
          return 'Giá đặt phải là bội số của bước giá (tickSize)';
        }
      case OrderType.mkt:
        break; // MKT không cần giá (TC_ORD_003).
      case OrderType.stp:
        final stopError = _stopPriceError('STP');
        if (stopError != null) return stopError;
      case OrderType.stl:
        if (stopPrice <= Decimal.zero) return 'Vui lòng nhập giá dừng';
        if (price <= Decimal.zero) return 'Vui lòng nhập giá đặt';
        if (price % spec.tickSize != Decimal.zero ||
            stopPrice % spec.tickSize != Decimal.zero) {
          return 'Giá phải là bội số của bước giá (tickSize)';
        }
        final stopError = _stopPriceError('STL');
        if (stopError != null) return stopError;
        if (side == OrderSide.buy && price < stopPrice) {
          return 'Lệnh STL BUY yêu cầu Giá đặt phải lớn hơn hoặc bằng Giá dừng';
        }
        if (side == OrderSide.sell && price > stopPrice) {
          return 'Lệnh STL SELL yêu cầu Giá đặt phải nhỏ hơn hoặc bằng Giá dừng';
        }
    }
    if (validity == ValidityType.gtd && expireDate == null) {
      return 'Vui lòng chọn ngày hết hiệu lực';
    }
    return null;
  }

  String? _stopPriceError(String label) {
    if (stopPrice <= Decimal.zero) return 'Vui lòng nhập giá dừng';
    if (stopPrice % spec.tickSize != Decimal.zero) {
      return 'Giá dừng phải là bội số của bước giá (tickSize)';
    }
    if (side == OrderSide.buy && stopPrice <= referencePrice) {
      return 'Lệnh $label BUY yêu cầu Giá dừng phải lớn hơn Giá thị trường hiện tại';
    }
    if (side == OrderSide.sell && stopPrice >= referencePrice) {
      return 'Lệnh $label SELL yêu cầu Giá dừng phải nhỏ hơn Giá thị trường hiện tại';
    }
    return null;
  }

  TradingState copyWith({
    String? selectedSymbol,
    OrderSide? side,
    OrderType? orderType,
    Decimal? price,
    Decimal? stopPrice,
    Decimal? quantity,
    ValidityType? validity,
    DateTime? Function()? expireDate,
    Decimal? marginPercent,
    List<TradingOrder>? orders,
    int? visibleCount,
    OrderBookTab? tab,
    AccountSummary? account,
    MarketDepth? Function()? lastDepth,
    bool? pinRequired,
    String? Function()? errorMessage,
    String? Function()? toastMessage,
  }) {
    return TradingState(
      selectedSymbol: selectedSymbol ?? this.selectedSymbol,
      side: side ?? this.side,
      orderType: orderType ?? this.orderType,
      price: price ?? this.price,
      stopPrice: stopPrice ?? this.stopPrice,
      quantity: quantity ?? this.quantity,
      validity: validity ?? this.validity,
      expireDate: expireDate != null ? expireDate() : this.expireDate,
      marginPercent: marginPercent ?? this.marginPercent,
      orders: orders ?? this.orders,
      visibleCount: visibleCount ?? this.visibleCount,
      tab: tab ?? this.tab,
      account: account ?? this.account,
      lastDepth: lastDepth != null ? lastDepth() : this.lastDepth,
      pinRequired: pinRequired ?? this.pinRequired,
      errorMessage: errorMessage != null ? errorMessage() : this.errorMessage,
      toastMessage: toastMessage != null ? toastMessage() : this.toastMessage,
    );
  }
}

final tradingProvider =
    StateNotifierProvider<TradingNotifier, TradingState>((ref) {
  return TradingNotifier(ref);
});

/// Seam realtime depth@{symbol} (API §8.3.2) — override trong test bằng
/// `StreamController<MarketDepth>` (pattern `watchlistStreamProvider` 08-04),
/// KHÔNG kết nối mạng khi test. Production subscribe depth@ của mã đang chọn.
final depthStreamProvider = StreamProvider<MarketDepth>((ref) {
  final symbol = ref.watch(tradingProvider.select((s) => s.selectedSymbol));
  final client = WebSocketClient(url: 'wss://ws-market.fcomtrading.vn/ws/v1');
  unawaited(client.subscribe(<String>['depth@$symbol']));
  unawaited(client.connect());
  ref.onDispose(client.close);
  return client.depthStream;
});

/// Ký quỹ khả dụng seed — khớp số liệu home_test 08-03 (AccountSummary DTO).
AccountSummary _seedAccountSummary() {
  return AccountSummary(
    usableBalance: Decimal.parse('98500000'),
    netAssetValue: Decimal.parse('150000000'),
    marginRatio: Decimal.parse('112'),
  );
}

class TradingNotifier extends StateNotifier<TradingState> {
  TradingNotifier(this._ref) : super(_initialState()) {
    // Merge depth realtime vào Bid/Ask của mã đang chọn (TC_MKT_002).
    _ref.listen<AsyncValue<MarketDepth>>(depthStreamProvider, (_, next) {
      final depth = next.valueOrNull;
      if (depth == null || depth.symbol != state.selectedSymbol) return;
      state = state.copyWith(lastDepth: () => depth);
    });
    // PIN được xác thực (08-02) → tự tiếp tục thao tác đang chờ (place/amend/cancelAll).
    _ref.listen<AuthState>(authProvider, (_, next) {
      if (!next.pinVerified) return;
      final pending = _pendingAction;
      _pendingAction = null;
      if (pending != null) {
        state = state.copyWith(pinRequired: false);
        pending();
      }
    });
    // Sổ lệnh: REST /orders/active; chưa wire backend → fallback seed.
    unawaited(loadActiveOrders());
  }

  final Ref _ref;

  /// Hành động chờ sau khi PIN được xác thực — KHÔNG lưu PIN (Rule #6).
  Future<void> Function()? _pendingAction;

  ApiClient get _api => _ref.read(apiClientProvider);

  static TradingState _initialState() {
    return TradingState(
      selectedSymbol: marketSeedRows.first.data.symbol,
      side: OrderSide.buy,
      orderType: OrderType.lo,
      price: Decimal.zero,
      stopPrice: Decimal.zero,
      quantity: Decimal.zero,
      validity: ValidityType.day,
      expireDate: null,
      marginPercent: Decimal.fromInt(25),
      orders: const <TradingOrder>[],
      visibleCount: 10,
      tab: OrderBookTab.active,
      account: _seedAccountSummary(),
      lastDepth: null,
      pinRequired: false,
      errorMessage: null,
      toastMessage: null,
    );
  }

  // ── Form actions ──

  /// Chọn mã hợp đồng — reset depth của mã cũ.
  void selectSymbol(String symbol) {
    if (!marketSeedRows.any((r) => r.data.symbol == symbol)) return;
    state = state.copyWith(
      selectedSymbol: symbol,
      lastDepth: () => null,
      errorMessage: () => null,
    );
  }

  void setSide(OrderSide side) => state = state.copyWith(side: side);

  void setOrderType(OrderType type) => state = state.copyWith(orderType: type);

  /// Bước giá ± `tickSize` (nút +/−).
  void stepPrice(Decimal delta) {
    final next = state.price + delta;
    state = state.copyWith(
      price: next < Decimal.zero ? Decimal.zero : next,
      errorMessage: () => null,
    );
  }

  void setPrice(Decimal value) =>
      state = state.copyWith(
        price: value < Decimal.zero ? Decimal.zero : value,
        errorMessage: () => null,
      );

  void setStopPrice(Decimal value) =>
      state = state.copyWith(
        stopPrice: value < Decimal.zero ? Decimal.zero : value,
        errorMessage: () => null,
      );

  void stepQuantity(Decimal delta) {
    final next = state.quantity + delta;
    state = state.copyWith(quantity: next < Decimal.zero ? Decimal.zero : next);
  }

  void setQuantity(Decimal value) =>
      state = state.copyWith(
        quantity: value < Decimal.zero ? Decimal.zero : value,
        errorMessage: () => null,
      );

  /// Thanh trượt tỷ lệ ký quỹ 25/50/75/100% → KL = maxQtyByMargin × pct
  /// (làm tròn xuống lot) — HDSD 2.3.1 "thanh khéo theo % KL tối đa".
  void setMarginPercent(Decimal pct) {
    if (pct != Decimal.fromInt(25) &&
        pct != Decimal.fromInt(50) &&
        pct != Decimal.fromInt(75) &&
        pct != Decimal.fromInt(100)) {
      return;
    }
    final raw = state.maxQtyByMargin * pct / Decimal.fromInt(100);
    final qty = raw.floor().toInt();
    state = state.copyWith(
      marginPercent: pct,
      quantity: qty < 1 ? Decimal.zero : Decimal.fromInt(qty),
      errorMessage: () => null,
    );
  }

  void setValidity(ValidityType type) => state = state.copyWith(validity: type);

  /// Ngày hết hiệu lực (GTD).
  void setExpireDate(DateTime? date) =>
      state = state.copyWith(expireDate: () => date);

  void selectTab(OrderBookTab tab) => state = state.copyWith(tab: tab);

  void clearError() => state = state.copyWith(errorMessage: () => null);

  void clearToast() => state = state.copyWith(toastMessage: () => null);

  /// Người dùng bỏ màn PIN → hủy hành động chờ, không gửi lệnh.
  void cancelPinGate() {
    _pendingAction = null;
    state = state.copyWith(pinRequired: false);
  }

  // ── Đặt / Sửa / Hủy lệnh (HDSD 2.3.1–2.3.8) ──

  /// Đặt lệnh (TC_ORD_002/003/004/005): validate → ký quỹ → PIN gate → API.
  Future<void> placeOrder() async {
    final error = state.validationError;
    if (error != null) {
      state = state.copyWith(errorMessage: () => error);
      return;
    }
    if (!state.hasMargin) {
      state = state.copyWith(
        errorMessage: () => 'INSUFFICIENT_MARGIN: Ký quỹ khả dụng không đủ',
      );
      return;
    }
    await _withPinGate(_submitPlace);
  }

  /// Sửa lệnh chờ khớp (HDSD 2.3.7, TC_ORD_006) — PIN gate.
  Future<void> amendOrder(
    String orderId,
    Decimal newPrice,
    Decimal newQty,
  ) async {
    await _withPinGate(() => _submitAmend(orderId, newPrice, newQty));
  }

  /// Hủy 1 lệnh (HDSD 2.3.8) — popup xác nhận ở UI, không cần PIN.
  Future<void> cancelOrder(String orderId) async {
    try {
      final data = await _api.postData<TradingOrder>(
        '/orders/$orderId/cancel',
        decoder: (dynamic d) =>
            TradingOrder.fromOrderJson(d as Map<String, dynamic>),
      );
      if (data == null) {
        throw const ApiException('EMPTY_RESPONSE', 'Phản hồi trống');
      }
      _replaceOrder(data, toast: 'Hủy lệnh thành công');
    } on ApiException catch (e) {
      state = state.copyWith(errorMessage: () => e.message);
    } catch (_) {
      state = state.copyWith(errorMessage: () => 'Không thể hủy lệnh — thử lại');
    }
  }

  /// Hủy tất cả lệnh hủy được (HDSD 2.3.6, TC_ORD_008) — PIN gate.
  Future<void> cancelAll() async {
    await _withPinGate(_submitCancelAll);
  }

  /// Load sổ lệnh REST `/orders/active`; chưa wire backend → seed fallback.
  Future<void> loadActiveOrders() async {
    try {
      final data = await _api.getData<dynamic>(
        '/orders/active',
        decoder: (dynamic d) => d,
      );
      final rows = (data as List<dynamic>?)?.cast<Map<String, dynamic>>();
      if (rows == null || rows.isEmpty) {
        throw const ApiException('EMPTY_RESPONSE', 'Sổ lệnh trống');
      }
      final orders = rows.map(TradingOrder.fromOrderJson).toList();
      _setOrders(orders);
    } catch (_) {
      // Backend chưa wire — seed sổ lệnh (session, ghi chú UNIFY).
      _setOrders(orderSeed);
    }
  }

  /// Tải thêm lệnh cuối bảng (HDSD 2.3.5) — mỗi lần +10.
  void loadMore() {
    if (state.visibleCount >= state.orders.length) return;
    final next = state.visibleCount + 10;
    state = state.copyWith(
      visibleCount: next > state.orders.length
          ? state.orders.length
          : next,
    );
  }

  void _setOrders(List<TradingOrder> orders) {
    state = state.copyWith(
      orders: orders,
      visibleCount: orders.length < 10 ? orders.length : 10,
      errorMessage: () => null,
    );
  }

  /// PIN gate: chưa `markPinVerified` → lưu hành động chờ + báo UI mở
  /// PinVerificationScreen (08-02); đúng PIN → notifier tự tiếp tục.
  Future<void> _withPinGate(Future<void> Function() action) async {
    if (_ref.read(authProvider).pinVerified) {
      await action();
      return;
    }
    _pendingAction = action;
    state = state.copyWith(pinRequired: true);
  }

  Future<void> _submitPlace() async {
    final clientOrderId = 'CO${DateTime.now().microsecondsSinceEpoch}';
    try {
      final data = await _api.postData<TradingOrder>(
        '/orders/place',
        body: <String, dynamic>{
          'contractCode': state.selectedSymbol,
          'side': state.side.apiValue,
          'orderType': state.orderType.apiValue,
          'price': state.orderType.isLimit && state.price > Decimal.zero
              ? state.price.toString()
              : null,
          'stopPrice': state.orderType.isConditional &&
                  state.stopPrice > Decimal.zero
              ? state.stopPrice.toString()
              : null,
          'quantity': state.quantity.toInt(),
          'validityType': state.validity.apiValue,
          'expireDate': state.validity == ValidityType.gtd &&
                  state.expireDate != null
              ? _formatDate(state.expireDate!)
              : null,
          // Rule #6: KHÔNG bao giờ gửi/lưu PIN qua wire — xác thực cục bộ 08-02.
          'clientOrderId': clientOrderId,
        },
        decoder: (dynamic d) =>
            TradingOrder.fromOrderJson(d as Map<String, dynamic>),
      );
      if (data == null) {
        throw const ApiException('EMPTY_RESPONSE', 'Phản hồi đặt lệnh trống');
      }
      _setOrders(<TradingOrder>[data, ...state.orders]);
      state = state.copyWith(
        toastMessage: () => 'Đặt lệnh thành công',
        errorMessage: () => null,
      );
    } on ApiException catch (e) {
      state = state.copyWith(
        errorMessage: () =>
            e.code == 'INSUFFICIENT_MARGIN'
                ? 'INSUFFICIENT_MARGIN: Ký quỹ khả dụng không đủ'
                : e.message,
      );
    } catch (_) {
      state = state.copyWith(errorMessage: () => 'Không thể gửi lệnh — thử lại');
    }
  }

  Future<void> _submitAmend(
    String orderId,
    Decimal newPrice,
    Decimal newQty,
  ) async {
    try {
      final data = await _api.putData<TradingOrder>(
        '/orders/$orderId/amend',
        body: <String, dynamic>{
          'price': newPrice.toString(),
          'quantity': newQty.toInt(),
        },
        decoder: (dynamic d) =>
            TradingOrder.fromOrderJson(d as Map<String, dynamic>),
      );
      if (data == null) {
        throw const ApiException('EMPTY_RESPONSE', 'Phản hồi sửa lệnh trống');
      }
      _replaceOrder(data, toast: 'Sửa lệnh thành công');
    } on ApiException catch (e) {
      state = state.copyWith(errorMessage: () => e.message);
    } catch (_) {
      state = state.copyWith(errorMessage: () => 'Không thể sửa lệnh — thử lại');
    }
  }

  Future<void> _submitCancelAll() async {
    try {
      await _api.postData<Object?>(
        '/orders/cancel-all',
        body: <String, dynamic>{},
        decoder: (dynamic d) => d,
      );
      // Toàn bộ lệnh hủy được chuyển "Đã hủy" (HDSD 2.3.6, TC_ORD_008).
      final orders = <TradingOrder>[
        for (final order in state.orders)
          order.isCancellable
              ? order.copyWith(status: OrderStatus.canceled)
              : order,
      ];
      state = state.copyWith(
        orders: orders,
        toastMessage: () => 'Hủy lệnh thành công',
        errorMessage: () => null,
      );
    } on ApiException catch (e) {
      state = state.copyWith(errorMessage: () => e.message);
    } catch (_) {
      state = state.copyWith(errorMessage: () => 'Không thể hủy lệnh — thử lại');
    }
  }

  void _replaceOrder(TradingOrder order, {required String toast}) {
    final orders = <TradingOrder>[
      for (final existing in state.orders)
        existing.id == order.id ? order : existing,
    ];
    state = state.copyWith(
      orders: orders,
      toastMessage: () => toast,
      errorMessage: () => null,
    );
  }

  static String _formatDate(DateTime date) {
    final month = date.month.toString().padLeft(2, '0');
    final day = date.day.toString().padLeft(2, '0');
    return '${date.year}-$month-$day';
  }
}