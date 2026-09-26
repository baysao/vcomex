import 'package:decimal/decimal.dart';

/// Thông tin giá thị trường theo chuẩn NUMERIC(18,4) — không float.
///
/// Mọi giá/khối lượng dùng `Decimal` để tuần tự hóa không mất độ chính xác.
class MarketData {
  const MarketData({
    required this.symbol,
    required this.lastPrice,
    required this.changePercent,
    required this.bidPrice,
    required this.askPrice,
    required this.volume,
  });

  /// Mã hợp đồng (VD: "KHOAI TAY_LS218").
  final String symbol;

  /// Giá gần nhất.
  final Decimal lastPrice;

  /// Biến động phần trăm so với giá tham chiếu.
  final Decimal changePercent;

  /// Giá bid (mua).
  final Decimal bidPrice;

  /// Giá ask (bán).
  final Decimal askPrice;

  /// Khối lượng khớp lệnh.
  final Decimal volume;

  factory MarketData.fromJson(Map<String, dynamic> json) {
    return MarketData(
      symbol: json['symbol'] as String,
      lastPrice: _toDecimal(json['lastPrice']),
      changePercent: _toDecimal(json['changePercent']),
      bidPrice: _toDecimal(json['bidPrice']),
      askPrice: _toDecimal(json['askPrice']),
      volume: _toDecimal(json['volume']),
    );
  }

  Map<String, dynamic> toJson() {
    return <String, dynamic>{
      'symbol': symbol,
      'lastPrice': lastPrice.toString(),
      'changePercent': changePercent.toString(),
      'bidPrice': bidPrice.toString(),
      'askPrice': askPrice.toString(),
      'volume': volume.toString(),
    };
  }

  static Decimal _toDecimal(dynamic value) {
    if (value is Decimal) return value;
    return Decimal.parse(value.toString());
  }
}