import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../../../core/models/market_data.dart';
import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../data/seed_market_data.dart';

/// Thị trường nổi bật (HDSD 2.1.3): 3 tab Top Khối lượng / Top Tăng mạnh /
/// Top Giảm mạnh + bộ lọc 4 nhóm hàng hóa (mặc định Kim loại).
///
/// Dữ liệu seed tĩnh dạng `Decimal` — 08-04 thay bằng WebSocket stream,
/// giữ nguyên cấu trúc sort/filter.
class MarketOverviewSlider extends StatefulWidget {
  const MarketOverviewSlider({super.key});

  @override
  State<MarketOverviewSlider> createState() => _MarketOverviewSliderState();
}

enum _MarketTab { topVolume, topGainers, topLosers }

class _MarketOverviewSliderState extends State<MarketOverviewSlider>
    with SingleTickerProviderStateMixin {
  static final NumberFormat _number = NumberFormat('#,##0');

  late final TabController _tabController;
  CommodityGroup _group = CommodityGroup.kimLoai; // Mặc định theo HDSD 2.1.3.

  @override
  void initState() {
    super.initState();
    _tabController = TabController(length: 3, vsync: this);
    _tabController.addListener(_handleTabChange);
  }

  @override
  void dispose() {
    _tabController
      ..removeListener(_handleTabChange)
      ..dispose();
    super.dispose();
  }

  void _handleTabChange() {
    if (!mounted || _tabController.indexIsChanging) return;
    setState(() {});
  }

  /// Danh sách mã theo nhóm đang chọn, sắp xếp theo tab đang mở.
  List<MarketData> get _rows {
    final rows = marketSeedRows
        .where((r) => r.group == _group)
        .map((r) => r.data)
        .toList();
    switch (_MarketTab.values[_tabController.index]) {
      case _MarketTab.topVolume:
        rows.sort((a, b) => b.volume.compareTo(a.volume));
      case _MarketTab.topGainers:
        rows.sort((a, b) => b.changePercent.compareTo(a.changePercent));
      case _MarketTab.topLosers:
        rows.sort((a, b) => a.changePercent.compareTo(b.changePercent));
    }
    return rows;
  }

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16),
            child: Text(
              'Thị trường',
              style: AppTypography.tabular(
                fontSize: 14,
                fontWeight: FontWeight.w600,
                color: AppColors.textBody,
              ),
            ),
          ),
          const SizedBox(height: 10),
          SizedBox(
            height: 32,
            child: ListView(
              scrollDirection: Axis.horizontal,
              padding: const EdgeInsets.symmetric(horizontal: 16),
              children: [
                for (final group in CommodityGroup.values)
                  Padding(
                    padding: const EdgeInsets.only(right: 8),
                    child: _GroupChip(
                      label: group.label,
                      selected: group == _group,
                      onTap: () => setState(() => _group = group),
                    ),
                  ),
              ],
            ),
          ),
          const SizedBox(height: 8),
          TabBar(
            controller: _tabController,
            labelColor: AppColors.primaryYellow,
            unselectedLabelColor: AppColors.textMuted,
            indicatorColor: AppColors.primaryYellow,
            labelStyle: const TextStyle(fontSize: 12, fontWeight: FontWeight.w600),
            tabs: const [
              Tab(text: 'Top Khối lượng'),
              Tab(text: 'Top Tăng mạnh'),
              Tab(text: 'Top Giảm mạnh'),
            ],
          ),
          SizedBox(
            height: 220,
            child: TabBarView(
              controller: _tabController,
              children: [
                _buildRows(_rows),
                _buildRows(_rows),
                _buildRows(_rows),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildRows(List<MarketData> rows) {
    return ListView.separated(
      padding: const EdgeInsets.symmetric(horizontal: 16),
      itemCount: rows.length,
      separatorBuilder: (_, __) =>
          const Divider(color: AppColors.hairline, height: 1),
      itemBuilder: (context, index) => _MarketRow(data: rows[index], formatter: _number),
    );
  }
}

/// Chip bộ lọc nhóm hàng hóa.
class _GroupChip extends StatelessWidget {
  const _GroupChip({
    required this.label,
    required this.selected,
    required this.onTap,
  });

  final String label;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      onTap: onTap,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
        decoration: BoxDecoration(
          color: selected ? AppColors.primaryYellow : AppColors.surfaceElevated,
          borderRadius: BorderRadius.circular(16),
        ),
        child: Text(
          label,
          style: AppTypography.tabular(
            fontSize: 12,
            fontWeight: FontWeight.w600,
            color: selected ? AppColors.textOnPrimary : AppColors.textBody,
          ),
        ),
      ),
    );
  }
}

/// Một dòng mã: symbol | giá (tabular) | % thay đổi (tradingUp/tradingDown).
class _MarketRow extends StatelessWidget {
  const _MarketRow({required this.data, required this.formatter});

  final MarketData data;
  final NumberFormat formatter;

  @override
  Widget build(BuildContext context) {
    final isUp = data.changePercent >= Decimal.zero;
    final changeColor = isUp ? AppColors.tradingUp : AppColors.tradingDown;
    final sign = isUp ? '+' : '';
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Row(
        children: [
          Expanded(
            child: Text(
              data.symbol,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: AppTypography.tabular(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: AppColors.textWhite,
              ),
            ),
          ),
          Text(
            formatter.format(int.parse(data.lastPrice.round().toString())),
            style: AppTypography.tabular(fontSize: 12, color: AppColors.textBody),
          ),
          const SizedBox(width: 16),
          SizedBox(
            width: 76,
            child: Text(
              '$sign${data.changePercent.toStringAsFixed(2)}%',
              textAlign: TextAlign.right,
              style: AppTypography.tabular(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: changeColor,
              ),
            ),
          ),
        ],
      ),
    );
  }
}