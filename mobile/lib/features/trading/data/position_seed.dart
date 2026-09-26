import 'package:decimal/decimal.dart';

import '../models/position_models.dart';

/// Seed vị thế mở — 4 vị thế phủ catalog + mix LONG/SHORT × lãi/lỗ.
/// MỌI số `Decimal` (FCom Rule #1). Giá market khớp reference seed 08-03:
/// - KHOAI TAY_LS218: last/bid/ask 1.325.000 / 1.324.000 / 1.326.000 (size 4)
/// - ĐỒNG_LS220: last 93.000 (size 5)
/// - CA CAO_LS218: last 92.100 (size 5)
/// - GẠO_TẺ_LS220: last 15.130 (size 10)
final List<OpenPosition> positionSeed = <OpenPosition>[
  // Long lãi: (1.325.000 - 1.320.000) × 2 × 4 = 40.000.
  OpenPosition(
    positionId: 'POS-98121',
    contractCode: 'KHOAI TAY_LS218',
    side: PositionSide.long,
    openQuantity: Decimal.fromInt(2),
    avgCostPrice: Decimal.parse('1320000'),
    marketPrice: Decimal.parse('1325000'),
    updatedAt: DateTime.utc(2026, 9, 26, 7, 30),
  ),
  // Short lãi: (93.500 - 92.950) × 1 × 5 = 2.750.
  OpenPosition(
    positionId: 'POS-98122',
    contractCode: 'ĐỒNG_LS220',
    side: PositionSide.short,
    openQuantity: Decimal.fromInt(1),
    avgCostPrice: Decimal.parse('93500'),
    marketPrice: Decimal.parse('92950'),
    updatedAt: DateTime.utc(2026, 9, 26, 7, 31),
  ),
  // Long lỗ: (92.100 - 93.000) × 3 × 5 = -13.500.
  OpenPosition(
    positionId: 'POS-98123',
    contractCode: 'CA CAO_LS218',
    side: PositionSide.long,
    openQuantity: Decimal.fromInt(3),
    avgCostPrice: Decimal.parse('93000'),
    marketPrice: Decimal.parse('92100'),
    updatedAt: DateTime.utc(2026, 9, 26, 7, 32),
  ),
  // Short lãi: (15.200 - 15.130) × 2 × 10 = 1.400.
  OpenPosition(
    positionId: 'POS-98124',
    contractCode: 'GAO_TE_LS220',
    side: PositionSide.short,
    openQuantity: Decimal.fromInt(2),
    avgCostPrice: Decimal.parse('15200'),
    marketPrice: Decimal.parse('15130'),
    updatedAt: DateTime.utc(2026, 9, 26, 7, 33),
  ),
];
