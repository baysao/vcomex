import 'package:decimal/decimal.dart';

/// `decimal 3.x` không có sẵn `toInt()` — tiện ích cục bộ chuyển Decimal → int
/// (lot, luôn là số nguyên dương trong code) qua `toBigInt().toInt()`.
extension DecimalIntX on Decimal {
  int toInt() => toBigInt().toInt();
}

/// Hướng lệnh (side) — 1 chiều cho mọi loại lệnh Mua/Bán (HDSD 2.3).
enum OrderSide { buy, sell }

extension OrderSideX on OrderSide {
  /// Nhãn VN hiển thị trong form/sổ lệnh (HDSD 2.3).
  String get label => this == OrderSide.buy ? 'Mua' : 'Bán';

  /// Giá trị gửi lên API (PlaceOrderRequest.side, DTO §3.1).
  String get apiValue => this == OrderSide.buy ? 'BUY' : 'SELL';

  static OrderSide fromApiValue(String value) =>
      value == 'SELL' ? OrderSide.sell : OrderSide.buy;
}

/// Loại lệnh — đủ 4 loại HDSD 2.3.1–2.3.4 (OCO/TRAILING_STOP ngoài scope).
enum OrderType { lo, mkt, stp, stl }

extension OrderTypeX on OrderType {
  String get label => switch (this) {
        OrderType.lo => 'LO',
        OrderType.mkt => 'MKT',
        OrderType.stp => 'STP',
        OrderType.stl => 'STL',
      };

  String get apiValue => label;

  /// LO là lệnh giới hạn, MKT là lệnh thị trường.
  bool get isLimit => this == OrderType.lo || this == OrderType.stl;

  bool get isConditional => this == OrderType.stp || this == OrderType.stl;

  static OrderType fromApiValue(String value) => switch (value) {
        'MKT' => OrderType.mkt,
        'STP' => OrderType.stp,
        'STL' => OrderType.stl,
        _ => OrderType.lo,
      };
}

/// Ngày hiệu lực (HDSD 2.3.1 Bước 2) — DAY mặc định / GTC / GTD.
enum ValidityType { day, gtc, gtd }

extension ValidityTypeX on ValidityType {
  String get label => switch (this) {
        ValidityType.day => 'Trong ngày',
        ValidityType.gtc => 'GTC',
        ValidityType.gtd => 'GTD',
      };

  String get apiValue => switch (this) {
        ValidityType.day => 'DAY',
        ValidityType.gtc => 'GTC',
        ValidityType.gtd => 'GTD',
      };

  static ValidityType fromApiValue(String value) => switch (value) {
        'GTC' => ValidityType.gtc,
        'GTD' => ValidityType.gtd,
        _ => ValidityType.day,
      };
}

/// Trạng thái lệnh — nhãn VN chuẩn HDSD 2.3.5 (orderStatus OrderDTO).
enum OrderStatus {
  pendingSend,
  sent,
  partialFilled,
  filled,
  canceled,
  rejected,
  expired,
}

extension OrderStatusX on OrderStatus {
  String get label => switch (this) {
        OrderStatus.pendingSend => 'Chờ gửi',
        OrderStatus.sent => 'Đã gửi',
        OrderStatus.partialFilled => 'Khớp 1 phần',
        OrderStatus.filled => 'Khớp hết',
        OrderStatus.canceled => 'Đã hủy',
        OrderStatus.rejected => 'Từ chối',
        OrderStatus.expired => 'Hết hiệu lực',
      };

  String get apiValue => switch (this) {
        OrderStatus.pendingSend => 'PENDING_SEND',
        OrderStatus.sent => 'SENT',
        OrderStatus.partialFilled => 'PARTIAL_FILLED',
        OrderStatus.filled => 'FILLED',
        OrderStatus.canceled => 'CANCELED',
        OrderStatus.rejected => 'REJECTED',
        OrderStatus.expired => 'EXPIRED',
      };

  static OrderStatus fromApiValue(String value) => switch (value) {
        'PENDING_SEND' => OrderStatus.pendingSend,
        'PARTIAL_FILLED' => OrderStatus.partialFilled,
        'FILLED' => OrderStatus.filled,
        'CANCELED' => OrderStatus.canceled,
        'REJECTED' => OrderStatus.rejected,
        'EXPIRED' => OrderStatus.expired,
        _ => OrderStatus.sent,
      };
}

/// Tab của Sổ lệnh (HDSD 2.3.5): Sổ lệnh · Sổ lệnh điều kiện · Vị thế mở · Xem thêm.
enum OrderBookTab { active, conditional, positions, more }

extension OrderBookTabX on OrderBookTab {
  String get label => switch (this) {
        OrderBookTab.active => 'Sổ lệnh',
        OrderBookTab.conditional => 'Sổ lệnh điều kiện',
        OrderBookTab.positions => 'Vị thế mở',
        OrderBookTab.more => 'Xem thêm',
      };
}

/// Một lệnh trong Sổ lệnh (orderStatus OrderDTO) — MỌI giá/khối lượng `Decimal`
/// (FCom Rule #1 — NUMERIC(18,4), không float).
class TradingOrder {
  const TradingOrder({
    required this.id,
    required this.clientOrderId,
    required this.contractCode,
    required this.side,
    required this.type,
    required this.price,
    required this.stopPrice,
    required this.quantity,
    required this.filledQuantity,
    required this.avgFilledPrice,
    required this.status,
    required this.validity,
    required this.createdAt,
  });

  /// Order ID FCom (chuỗi hoá từ `orderId` số — tránh mất precision).
  final String id;

  /// Client UUID do frontend sinh (clientOrderId).
  final String clientOrderId;

  /// Mã hợp đồng (contractCode — VD: "KHOAI TAY_LS218").
  final String contractCode;

  /// Hướng Mua/Bán.
  final OrderSide side;

  /// Loại lệnh LO/MKT/STP/STL.
  final OrderType type;

  /// Giá đặt (LO/STL) — `0` khi MKT/STP.
  final Decimal price;

  /// Giá dừng (STP/STL) — `0` khi LO/MKT.
  final Decimal stopPrice;

  /// Khối lượng đặt (lot, nguyên dương).
  final Decimal quantity;

  /// Khối lượng đã khớp.
  final Decimal filledQuantity;

  /// Giá khớp bình quân.
  final Decimal avgFilledPrice;

  /// Trạng thái lệnh (HDSD 2.3.5).
  final OrderStatus status;

  /// Ngày hiệu lực.
  final ValidityType validity;

  /// Thời điểm tạo/đặt lệnh.
  final DateTime createdAt;

  /// Lệnh còn hủy được: Chờ gửi / Đã gửi / Khớp 1 phần (HDSD 2.3.8).
  bool get isCancellable =>
      status == OrderStatus.pendingSend ||
      status == OrderStatus.sent ||
      status == OrderStatus.partialFilled;

  /// Lệnh chờ khớp — có thể Sửa (HDSD 2.3.7, TC_ORD_006).
  bool get isAmendable =>
      status == OrderStatus.sent || status == OrderStatus.partialFilled;

  TradingOrder copyWith({
    OrderStatus? status,
    Decimal? price,
    Decimal? stopPrice,
    Decimal? quantity,
    Decimal? filledQuantity,
    Decimal? avgFilledPrice,
  }) {
    return TradingOrder(
      id: id,
      clientOrderId: clientOrderId,
      contractCode: contractCode,
      side: side,
      type: type,
      price: price ?? this.price,
      stopPrice: stopPrice ?? this.stopPrice,
      quantity: quantity ?? this.quantity,
      filledQuantity: filledQuantity ?? this.filledQuantity,
      avgFilledPrice: avgFilledPrice ?? this.avgFilledPrice,
      status: status ?? this.status,
      validity: validity,
      createdAt: createdAt,
    );
  }

  /// Parse OrderDTO (API §4, DTO §3.1) — snake_case như spec.
  factory TradingOrder.fromOrderJson(Map<String, dynamic> json) {
    final orderId = json['orderId'];
    final clientOrderId = json['clientOrderId'] as String? ?? '';
    final createdAtRaw = json['createdAt'] as String?;
    return TradingOrder(
      // API trả orderId dạng số (123456); stub/seed round-trip để String.
      // Cả hai đều nhận → id ổn định cho so sánh trong sổ lệnh.
      id: orderId is num || orderId is String
          ? orderId.toString()
          : clientOrderId,
      clientOrderId: clientOrderId,
      contractCode: json['contractCode'] as String? ?? '',
      side: OrderSideX.fromApiValue(json['side'] as String? ?? 'BUY'),
      type: OrderTypeX.fromApiValue(json['orderType'] as String? ?? 'LO'),
      price: _toDecimal(json['price']),
      stopPrice: _toDecimal(json['stopPrice']),
      quantity: _toDecimal(json['quantity']),
      filledQuantity: _toDecimal(json['filledQuantity']),
      avgFilledPrice: _toDecimal(json['avgFilledPrice']),
      status: OrderStatusX.fromApiValue(json['orderStatus'] as String? ?? 'SENT'),
      validity: ValidityTypeX.fromApiValue(
        json['validityType'] as String? ?? 'DAY',
      ),
      createdAt: createdAtRaw != null
          ? DateTime.tryParse(createdAtRaw) ?? DateTime.now()
          : DateTime.now(),
    );
  }

  /// Serialize sang OrderDTO map (snake_case) — dùng cho stub test round-trip.
  Map<String, dynamic> toOrderJson() {
    return <String, dynamic>{
      'orderId': id,
      'clientOrderId': clientOrderId,
      'contractCode': contractCode,
      'side': side.apiValue,
      'orderType': type.apiValue,
      'price': price.toString(),
      'stopPrice': stopPrice.toString(),
      'quantity': quantity.toInt(),
      'filledQuantity': filledQuantity.toInt(),
      'avgFilledPrice': avgFilledPrice.toString(),
      'orderStatus': status.apiValue,
      'validityType': validity.apiValue,
      'createdAt': createdAt.toIso8601String(),
    };
  }

  static Decimal _toDecimal(dynamic value) {
    if (value is Decimal) return value;
    if (value is num) return Decimal.parse(value.toString());
    if (value is String && value.isNotEmpty) return Decimal.parse(value);
    return Decimal.zero;
  }
}