import 'package:decimal/decimal.dart';

/// Đặc tả hợp đồng (Thông tin hợp đồng — HDSD 2.2.6).
///
/// Cả hai số dùng `Decimal` (FCom Rule #1 — không float).
class ContractSpec {
  const ContractSpec({
    required this.symbol,
    required this.tickSize,
    required this.contractSize,
  });

  /// Mã hợp đồng (khớp symbol trong catalog).
  final String symbol;

  /// Bước giá (tick size) — mức biến động giá tối thiểu.
  final Decimal tickSize;

  /// Size hợp đồng (khối lượng 1 lot).
  final Decimal contractSize;

  /// Fallback khi symbol chưa có spec seed (Decimal.one không phải const).
  static final ContractSpec fallback = ContractSpec(
    symbol: '',
    tickSize: Decimal.one,
    contractSize: Decimal.one,
  );
}