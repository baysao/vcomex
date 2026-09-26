import 'package:decimal/decimal.dart';

/// Loại lệnh theo chuẩn MXV: LO (Limit), MKT (Market), STP (Stop), STL (Stop Limit).
class OrderRequest {
  const OrderRequest({
    required this.symbol,
    required this.orderType,
    required this.side,
    required this.price,
    required this.quantity,
    this.stopPrice,
  });

  /// Mã hợp đồng.
  final String symbol;

  /// Loại lệnh: LO | MKT | STP | STL.
  final String orderType;

  /// Hướng lệnh: BUY | SELL.
  final String side;

  /// Giá đặt (LO/STL) hoặc giá kích hoạt (STP).
  final Decimal price;

  /// Khối lượng.
  final Decimal quantity;

  /// Giá trigger cho STP/STL (null với LO/MKT).
  final Decimal? stopPrice;

  factory OrderRequest.fromJson(Map<String, dynamic> json) {
    return OrderRequest(
      symbol: json['symbol'] as String,
      orderType: json['orderType'] as String,
      side: json['side'] as String,
      price: _toDecimal(json['price']),
      quantity: _toDecimal(json['quantity']),
      stopPrice: json['stopPrice'] == null ? null : _toDecimal(json['stopPrice']),
    );
  }

  Map<String, dynamic> toJson() {
    return <String, dynamic>{
      'symbol': symbol,
      'orderType': orderType,
      'side': side,
      'price': price.toString(),
      'quantity': quantity.toString(),
      'stopPrice': stopPrice?.toString(),
    };
  }

  static Decimal _toDecimal(dynamic value) {
    if (value is Decimal) return value;
    return Decimal.parse(value.toString());
  }
}