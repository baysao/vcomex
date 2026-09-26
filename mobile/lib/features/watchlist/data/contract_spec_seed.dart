import 'package:decimal/decimal.dart';

import '../models/contract_spec.dart';

/// Spec seed cho 14 mã trong catalog (`marketSeedRows` 08-03).
///
/// Symbol KHÔNG có trong map → dùng `ContractSpec.fallback`.
/// Mọi số là `Decimal` — không float (FCom Rule #1).
final Map<String, ContractSpec> contractSpecSeed = <String, ContractSpec>{
  // ── Nông sản ──
  'KHOAI TAY_LS218': ContractSpec(
    symbol: 'KHOAI TAY_LS218',
    tickSize: Decimal.parse('500'),
    contractSize: Decimal.parse('4'),
  ),
  'CA PHE_ROBUSTA_LS220': ContractSpec(
    symbol: 'CA PHE_ROBUSTA_LS220',
    tickSize: Decimal.parse('100'),
    contractSize: Decimal.parse('5'),
  ),
  'CA CAO_LS218': ContractSpec(
    symbol: 'CA CAO_LS218',
    tickSize: Decimal.parse('50'),
    contractSize: Decimal.parse('5'),
  ),
  'GAO_TE_LS220': ContractSpec(
    symbol: 'GAO_TE_LS220',
    tickSize: Decimal.parse('10'),
    contractSize: Decimal.parse('10'),
  ),
  // ── Kim loại ──
  'ĐỒNG_LS220': ContractSpec(
    symbol: 'ĐỒNG_LS220',
    tickSize: Decimal.parse('50'),
    contractSize: Decimal.parse('5'),
  ),
  'QUẶNG SẮT_LS218': ContractSpec(
    symbol: 'QUẶNG SẮT_LS218',
    tickSize: Decimal.parse('100'),
    contractSize: Decimal.parse('5'),
  ),
  'NHÔM_LS220': ContractSpec(
    symbol: 'NHÔM_LS220',
    tickSize: Decimal.parse('10'),
    contractSize: Decimal.parse('5'),
  ),
  'KẼM_LS219': ContractSpec(
    symbol: 'KẼM_LS219',
    tickSize: Decimal.parse('10'),
    contractSize: Decimal.parse('5'),
  ),
  // ── Năng lượng ──
  'DẦU THÔ_WTI_LS220': ContractSpec(
    symbol: 'DẦU THÔ_WTI_LS220',
    tickSize: Decimal.parse('100'),
    contractSize: Decimal.parse('10'),
  ),
  'DẦU THÔ_BRENT_LS219': ContractSpec(
    symbol: 'DẦU THÔ_BRENT_LS219',
    tickSize: Decimal.parse('100'),
    contractSize: Decimal.parse('10'),
  ),
  'KHÍ TỰ NHIÊN_LS221': ContractSpec(
    symbol: 'KHÍ TỰ NHIÊN_LS221',
    tickSize: Decimal.parse('10'),
    contractSize: Decimal.parse('5'),
  ),
  'XĂNG_RBOB_LS220': ContractSpec(
    symbol: 'XĂNG_RBOB_LS220',
    tickSize: Decimal.parse('10'),
    contractSize: Decimal.parse('5'),
  ),
  // ── Nguyên liệu công nghiệp ──
  'BÔNG_LS219': ContractSpec(
    symbol: 'BÔNG_LS219',
    tickSize: Decimal.parse('10'),
    contractSize: Decimal.parse('5'),
  ),
  'ĐƯỜNG_LS220': ContractSpec(
    symbol: 'ĐƯỜNG_LS220',
    tickSize: Decimal.parse('10'),
    contractSize: Decimal.parse('5'),
  ),
};

/// Tra cứu spec — fallback nếu symbol chưa có seed.
ContractSpec contractSpecOf(String symbol) =>
    contractSpecSeed[symbol] ?? ContractSpec.fallback;