import 'package:decimal/decimal.dart';

/// Tick giá realtime từ kênh `ticker@{symbol}` (API §8.3.1).
///
/// DTO riêng cho kênh ticker — khác `MarketData` (08-01) vì kênh ticker
/// KHÔNG mang Bid/Ask (Bid/Ask realtime thuộc kênh `depth@`, plan 08-05).
/// Mọi số dùng `Decimal` (FCom Rule #1 — NUMERIC(18,4), không float).
class MarketTick {
  const MarketTick({
    required this.symbol,
    required this.lastPrice,
    required this.changePercent,
    required this.high,
    required this.low,
    required this.volume,
    required this.openInterest,
    required this.timestamp,
  });

  /// Mã hợp đồng (VD: "KHOAI TAY_LS218" / ZCU26).
  final String symbol;

  /// Giá gần nhất.
  final Decimal lastPrice;

  /// Biến động phần trăm so với giá tham chiếu.
  final Decimal changePercent;

  /// Giá cao nhất phiên.
  final Decimal high;

  /// Giá thấp nhất phiên.
  final Decimal low;

  /// Khối lượng khớp lệnh.
  final Decimal volume;

  /// Khối lượng mở (open interest).
  final Decimal openInterest;

  /// Thời điểm push (epoch ms).
  final int timestamp;

  /// Map đúng khung push snake_case API §8.3.1:
  /// `last_price`, `price_change_percent`, `high`, `low`, `volume`,
  /// `open_interest`, `timestamp` trong object `data`.
  factory MarketTick.fromTickerJson(Map<String, dynamic> json) {
    return MarketTick(
      symbol: json['symbol'] as String,
      lastPrice: _toDecimal(json['last_price']),
      changePercent: _toDecimal(json['price_change_percent']),
      high: _toDecimal(json['high']),
      low: _toDecimal(json['low']),
      volume: _toDecimal(json['volume']),
      openInterest: _toDecimal(json['open_interest']),
      timestamp: (json['timestamp'] as num).toInt(),
    );
  }

  static Decimal _toDecimal(dynamic value) {
    if (value is Decimal) return value;
    return Decimal.parse(value.toString());
  }
}