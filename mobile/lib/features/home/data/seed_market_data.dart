import 'package:decimal/decimal.dart';

import '../../../core/models/market_data.dart';

/// 4 nhóm hàng hóa MXV cho bộ lọc Thị trường nổi bật (HDSD 2.1.3).
enum CommodityGroup { nongSan, kimLoai, nangLuong, nguyenLieuCongNghiep }

extension CommodityGroupX on CommodityGroup {
  String get label => switch (this) {
        CommodityGroup.nongSan => 'Nông sản',
        CommodityGroup.kimLoai => 'Kim loại',
        CommodityGroup.nangLuong => 'Năng lượng',
        CommodityGroup.nguyenLieuCongNghiep => 'Nguyên liệu công nghiệp',
      };
}

/// Một dòng seed (nhóm hàng hóa + dữ liệu giá) — 08-04 thay seed bằng stream.
class MarketSeedRow {
  const MarketSeedRow({required this.group, required this.data});

  final CommodityGroup group;
  final MarketData data;
}

/// Dữ liệu mẫu cố định 14 mã MXV — MỌI giá/khối lượng đều là `Decimal`
/// theo FCom Rule #1 (NUMERIC(18,4), tuyệt đối không dùng kiểu số thực).
final List<MarketSeedRow> marketSeedRows = <MarketSeedRow>[
  // ── Nông sản ──
  MarketSeedRow(
    group: CommodityGroup.nongSan,
    data: MarketData(
      symbol: 'KHOAI TAY_LS218',
      lastPrice: Decimal.parse('1325000'),
      changePercent: Decimal.parse('1.25'),
      bidPrice: Decimal.parse('1324000'),
      askPrice: Decimal.parse('1326000'),
      volume: Decimal.parse('18300'),
    ),
  ),
  MarketSeedRow(
    group: CommodityGroup.nongSan,
    data: MarketData(
      symbol: 'CA PHE_ROBUSTA_LS220',
      lastPrice: Decimal.parse('115200'),
      changePercent: Decimal.parse('-0.86'),
      bidPrice: Decimal.parse('115100'),
      askPrice: Decimal.parse('115300'),
      volume: Decimal.parse('45200'),
    ),
  ),
  MarketSeedRow(
    group: CommodityGroup.nongSan,
    data: MarketData(
      symbol: 'CA CAO_LS218',
      lastPrice: Decimal.parse('92100'),
      changePercent: Decimal.parse('2.10'),
      bidPrice: Decimal.parse('92050'),
      askPrice: Decimal.parse('92150'),
      volume: Decimal.parse('12400'),
    ),
  ),
  MarketSeedRow(
    group: CommodityGroup.nongSan,
    data: MarketData(
      symbol: 'GAO_TE_LS220',
      lastPrice: Decimal.parse('15130'),
      changePercent: Decimal.parse('0.58'),
      bidPrice: Decimal.parse('15120'),
      askPrice: Decimal.parse('15140'),
      volume: Decimal.parse('9800'),
    ),
  ),
  // ── Kim loại (mặc định HDSD 2.1.3) ──
  MarketSeedRow(
    group: CommodityGroup.kimLoai,
    data: MarketData(
      symbol: 'ĐỒNG_LS220',
      lastPrice: Decimal.parse('93000'),
      changePercent: Decimal.parse('1.85'),
      bidPrice: Decimal.parse('92950'),
      askPrice: Decimal.parse('93050'),
      volume: Decimal.parse('12450'),
    ),
  ),
  MarketSeedRow(
    group: CommodityGroup.kimLoai,
    data: MarketData(
      symbol: 'QUẶNG SẮT_LS218',
      lastPrice: Decimal.parse('78400'),
      changePercent: Decimal.parse('-2.64'),
      bidPrice: Decimal.parse('78350'),
      askPrice: Decimal.parse('78450'),
      volume: Decimal.parse('32100'),
    ),
  ),
  MarketSeedRow(
    group: CommodityGroup.kimLoai,
    data: MarketData(
      symbol: 'NHÔM_LS220',
      lastPrice: Decimal.parse('25800'),
      changePercent: Decimal.parse('0.42'),
      bidPrice: Decimal.parse('25790'),
      askPrice: Decimal.parse('25810'),
      volume: Decimal.parse('8700'),
    ),
  ),
  MarketSeedRow(
    group: CommodityGroup.kimLoai,
    data: MarketData(
      symbol: 'KẼM_LS219',
      lastPrice: Decimal.parse('24650'),
      changePercent: Decimal.parse('-0.78'),
      bidPrice: Decimal.parse('24600'),
      askPrice: Decimal.parse('24700'),
      volume: Decimal.parse('15600'),
    ),
  ),
  // ── Năng lượng ──
  MarketSeedRow(
    group: CommodityGroup.nangLuong,
    data: MarketData(
      symbol: 'DẦU THÔ_WTI_LS220',
      lastPrice: Decimal.parse('2135000'),
      changePercent: Decimal.parse('-1.32'),
      bidPrice: Decimal.parse('2134000'),
      askPrice: Decimal.parse('2136000'),
      volume: Decimal.parse('27800'),
    ),
  ),
  MarketSeedRow(
    group: CommodityGroup.nangLuong,
    data: MarketData(
      symbol: 'DẦU THÔ_BRENT_LS219',
      lastPrice: Decimal.parse('2198000'),
      changePercent: Decimal.parse('-1.05'),
      bidPrice: Decimal.parse('2197000'),
      askPrice: Decimal.parse('2199000'),
      volume: Decimal.parse('20400'),
    ),
  ),
  MarketSeedRow(
    group: CommodityGroup.nangLuong,
    data: MarketData(
      symbol: 'KHÍ TỰ NHIÊN_LS221',
      lastPrice: Decimal.parse('31200'),
      changePercent: Decimal.parse('0.95'),
      bidPrice: Decimal.parse('31180'),
      askPrice: Decimal.parse('31220'),
      volume: Decimal.parse('11800'),
    ),
  ),
  MarketSeedRow(
    group: CommodityGroup.nangLuong,
    data: MarketData(
      symbol: 'XĂNG_RBOB_LS220',
      lastPrice: Decimal.parse('24500'),
      changePercent: Decimal.parse('-2.10'),
      bidPrice: Decimal.parse('24450'),
      askPrice: Decimal.parse('24550'),
      volume: Decimal.parse('16200'),
    ),
  ),
  // ── Nguyên liệu công nghiệp ──
  MarketSeedRow(
    group: CommodityGroup.nguyenLieuCongNghiep,
    data: MarketData(
      symbol: 'BÔNG_LS219',
      lastPrice: Decimal.parse('25700'),
      changePercent: Decimal.parse('0.67'),
      bidPrice: Decimal.parse('25680'),
      askPrice: Decimal.parse('25720'),
      volume: Decimal.parse('9300'),
    ),
  ),
  MarketSeedRow(
    group: CommodityGroup.nguyenLieuCongNghiep,
    data: MarketData(
      symbol: 'ĐƯỜNG_LS220',
      lastPrice: Decimal.parse('18650'),
      changePercent: Decimal.parse('1.12'),
      bidPrice: Decimal.parse('18630'),
      askPrice: Decimal.parse('18670'),
      volume: Decimal.parse('14200'),
    ),
  ),
];