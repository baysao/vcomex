import 'package:decimal/decimal.dart';

/// Một cấp giá trong sổ lệnh độ sâu (DOM) — Bid hoặc Ask (API §8.3.2).
class DepthLevel {
  const DepthLevel({required this.price, required this.quantity});

  /// Giá tại cấp độ sâu này.
  final Decimal price;

  /// Khối lượng tích lũy tại cấp giá này.
  final Decimal quantity;

  factory DepthLevel.fromJson(Map<String, dynamic> json) {
    return DepthLevel(
      price: _toDecimal(json['price']),
      quantity: _toDecimal(json['quantity']),
    );
  }

  static Decimal _toDecimal(dynamic value) {
    if (value is Decimal) return value;
    return Decimal.parse(value.toString());
  }
}

/// Sổ lệnh độ sâu realtime từ kênh `depth@{symbol}` (API §8.3.2).
///
/// DTO riêng cho kênh depth — Bid/Ask thật thay cho Bid/Ask seed 08-04.
/// Mọi số dùng `Decimal` (FCom Rule #1 — NUMERIC(18,4), không float).
class MarketDepth {
  const MarketDepth({
    required this.symbol,
    required this.bids,
    required this.asks,
    required this.timestamp,
  });

  /// Mã hợp đồng (VD: "KHOAI TAY_LS218").
  final String symbol;

  /// Các cấp giá Mua (từ tốt nhất xuống dưới).
  final List<DepthLevel> bids;

  /// Các cấp giá Bán (từ tốt nhất xuống dưới).
  final List<DepthLevel> asks;

  /// Thời điểm push (epoch ms).
  final int timestamp;

  /// Best Bid — null nếu chưa có bid.
  Decimal? get bestBid => bids.isEmpty ? null : bids.first.price;

  /// Best Ask — null nếu chưa có ask.
  Decimal? get bestAsk => asks.isEmpty ? null : asks.first.price;

  /// Map đúng khung push snake_case API §8.3.2:
  /// `{ "stream": "depth@<symbol>", "data": { "symbol", "bids": [{price,quantity}], "asks": [...], "timestamp" } }`.
  factory MarketDepth.fromDepthJson(Map<String, dynamic> json) {
    return MarketDepth(
      symbol: json['symbol'] as String,
      bids: _parseLevels(json['bids']),
      asks: _parseLevels(json['asks']),
      timestamp: (json['timestamp'] as num?)?.toInt() ?? 0,
    );
  }

  static List<DepthLevel> _parseLevels(dynamic raw) {
    if (raw is! List) return const <DepthLevel>[];
    return raw
        .whereType<Map<String, dynamic>>()
        .map(DepthLevel.fromJson)
        .toList();
  }
}