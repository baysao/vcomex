import 'package:decimal/decimal.dart';

import '../../watchlist/data/contract_spec_seed.dart';
import '../../watchlist/models/contract_spec.dart';
import '../providers/trading_provider.dart' show tradingInitialMarginRate;

/// Hướng vị thế — LONG / SHORT (API §5 `position_side`).
enum PositionSide { long, short }

extension PositionSideX on PositionSide {
  /// Nhãn hiển thị trong tab Vị thế mở (HDSD 2.3.5.3).
  String get label => this == PositionSide.long ? 'LONG' : 'SHORT';

  /// Giá trị API (`position_side`, `new_side` §10.1).
  String get apiValue => label;

  static PositionSide fromApiValue(String value) =>
      value == 'SHORT' ? PositionSide.short : PositionSide.long;
}

/// Một vị thế mở (`GET /positions/open`, kenh `positions@` §8.3.4) —
/// MỌI giá/khối lượng `Decimal` (FCom Rule #1, không float).
///
/// PnL hiển thị tính LOCAL từ giá realtime (depth@ 08-05), KHÔNG dùng
/// `unrealized_pnl` server làm source (chỉ để đối chiếu khi cần).
class OpenPosition {
  const OpenPosition({
    required this.positionId,
    required this.contractCode,
    required this.side,
    required this.openQuantity,
    required this.avgCostPrice,
    required this.marketPrice,
    required this.updatedAt,
  });

  /// Position ID FCom (chuỗi hoá từ số — tránh mất precision).
  final String positionId;

  /// Mã hợp đồng (contract_code — VD: "KHOAI TAY_LS218").
  final String contractCode;

  /// Hướng LONG / SHORT.
  final PositionSide side;

  /// Khối lượng đang mở (lot, nguyên dương).
  final Decimal openQuantity;

  /// Giá vốn bình quân.
  final Decimal avgCostPrice;

  /// Giá thị trường hiện tại (realtime depth@, fallback seed).
  final Decimal marketPrice;

  /// Thời điểm cập nhật cuối.
  final DateTime updatedAt;

  /// Spec hợp đồng (contractSize làm multiplier PnL/ký quỹ).
  ContractSpec get spec => contractSpecOf(contractCode);

  /// Lãi/lỗ tạm tính (TC_POS_001):
  /// LONG: `(market - avg) × qty × size`; SHORT đảo dấu.
  Decimal get floatingPnL {
    final diff = side == PositionSide.long
        ? marketPrice - avgCostPrice
        : avgCostPrice - marketPrice;
    return diff * openQuantity * spec.contractSize;
  }

  /// Tỷ lệ lãi/lỗ so với giá trị vốn giữ (%, guard chia 0 → 0).
  /// `Decimal / Decimal` trả `Rational` (decimal 3.x) → `toDecimal` với
  /// `scaleOnInfinitePrecision` (phân số vô hạn như %, VD 0.378…).
  Decimal get floatingPct {
    final base = avgCostPrice * openQuantity * spec.contractSize;
    if (base == Decimal.zero) return Decimal.zero;
    final ratio = floatingPnL * Decimal.fromInt(100) / base;
    return ratio.toDecimal(scaleOnInfinitePrecision: 18);
  }

  /// Ký quỹ đang giữ = `qty × size × avg × initialMarginRate` (08-05).
  Decimal get requiredMargin =>
      openQuantity * spec.contractSize * avgCostPrice * tradingInitialMarginRate;

  OpenPosition copyWith({
    PositionSide? side,
    Decimal? openQuantity,
    Decimal? marketPrice,
    DateTime? updatedAt,
  }) {
    return OpenPosition(
      positionId: positionId,
      contractCode: contractCode,
      side: side ?? this.side,
      openQuantity: openQuantity ?? this.openQuantity,
      avgCostPrice: avgCostPrice,
      marketPrice: marketPrice ?? this.marketPrice,
      updatedAt: updatedAt ?? this.updatedAt,
    );
  }

  /// Parse position (§5 `GET /positions/open`, §8.3.4 `positions@`) —
  /// snake_case như spec.
  factory OpenPosition.fromPositionJson(Map<String, dynamic> json) {
    final positionId = json['position_id'];
    final updatedAtRaw =
        (json['updatedAt'] ?? json['updated_at']) as String?;
    return OpenPosition(
      positionId: positionId is num || positionId is String
          ? positionId.toString()
          : '',
      contractCode: json['contract_code'] as String? ?? '',
      side: PositionSideX.fromApiValue(
        json['position_side'] as String? ?? 'LONG',
      ),
      openQuantity: _toDecimal(json['open_quantity']),
      avgCostPrice: _toDecimal(json['avg_cost_price']),
      marketPrice: _toDecimal(json['market_price']),
      updatedAt: updatedAtRaw != null
          ? DateTime.tryParse(updatedAtRaw) ?? DateTime.now()
          : DateTime.now(),
    );
  }

  /// Serialize cho stub test round-trip.
  Map<String, dynamic> toPositionJson() {
    return <String, dynamic>{
      'position_id': positionId,
      'contract_code': contractCode,
      'position_side': side.apiValue,
      'open_quantity': openQuantity.toInt(),
      'avg_cost_price': avgCostPrice.toString(),
      'market_price': marketPrice.toString(),
      'updated_at': updatedAt.toIso8601String(),
    };
  }

  static Decimal _toDecimal(dynamic value) {
    if (value is Decimal) return value;
    if (value is num) return Decimal.parse(value.toString());
    if (value is String && value.isNotEmpty) return Decimal.parse(value);
    return Decimal.zero;
  }
}

/// Một vị thế đã đóng — Realized PnL tính sẵn tại giá đóng (TC_POS_002/003).
class ClosedPosition {
  const ClosedPosition({
    required this.positionId,
    required this.contractCode,
    required this.side,
    required this.closedQuantity,
    required this.avgCostPrice,
    required this.closePrice,
    required this.realizedPnl,
    required this.closedAt,
  });

  final String positionId;
  final String contractCode;
  final PositionSide side;
  final Decimal closedQuantity;
  final Decimal avgCostPrice;
  final Decimal closePrice;
  final Decimal realizedPnl;
  final DateTime closedAt;

  /// Dựng bản ghi đóng từ vị thế mở + KL đóng + giá đóng hiện tại.
  factory ClosedPosition.fromClose(
    OpenPosition position,
    Decimal closeQty,
    Decimal closePrice,
    DateTime closedAt,
  ) {
    final diff = position.side == PositionSide.long
        ? closePrice - position.avgCostPrice
        : position.avgCostPrice - closePrice;
    return ClosedPosition(
      positionId: position.positionId,
      contractCode: position.contractCode,
      side: position.side,
      closedQuantity: closeQty,
      avgCostPrice: position.avgCostPrice,
      closePrice: closePrice,
      realizedPnl: diff * closeQty * position.spec.contractSize,
      closedAt: closedAt,
    );
  }
}

/// `decimal 3.x` không có sẵn `toInt()` — tiện ích cục bộ (mirror order_models).
extension PositionDecimalIntX on Decimal {
  int toInt() => toBigInt().toInt();
}
