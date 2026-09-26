import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../../../core/models/market_data.dart';
import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../data/contract_spec_seed.dart';
import '../../providers/watchlist_provider.dart';
import 'blinking_price_cell.dart';

/// Chi tiết mã chứng khoán (HDSD 2.2.6) — BottomSheet 3 tab:
/// Tổng quan (giá realtime) · Biểu đồ (placeholder — chart thật plan sau) ·
/// Thông tin hợp đồng (Bước giá / Size từ `contractSpecSeed`).
/// Nút "Đặt lệnh" → `/trade` (màn Giao dịch 08-05).
class ContractDetailSheet extends ConsumerStatefulWidget {
  const ContractDetailSheet({super.key, required this.symbol});

  final String symbol;

  static Future<void> show(BuildContext context, String symbol) {
    return showModalBottomSheet<void>(
      context: context,
      backgroundColor: AppColors.surfaceCard,
      isScrollControlled: true,
      builder: (_) => ContractDetailSheet(symbol: symbol),
    );
  }

  @override
  ConsumerState<ContractDetailSheet> createState() =>
      _ContractDetailSheetState();
}

class _ContractDetailSheetState extends ConsumerState<ContractDetailSheet> {
  int _tab = 0; // 0 = Tổng quan, 1 = Biểu đồ, 2 = Thông tin hợp đồng.

  @override
  Widget build(BuildContext context) {
    return SafeArea(
      child: Padding(
        padding: EdgeInsets.only(
          left: 16,
          right: 16,
          bottom: MediaQuery.of(context).viewInsets.bottom + 8,
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Row(
              children: <Widget>[
                Expanded(
                  child: Text(
                    widget.symbol,
                    style: AppTypography.tabular(
                      fontSize: 18,
                      fontWeight: FontWeight.w700,
                      color: AppColors.textWhite,
                    ),
                  ),
                ),
                IconButton(
                  icon: const Icon(Icons.close, color: AppColors.textMuted),
                  onPressed: () => Navigator.of(context).pop(),
                ),
              ],
            ),
            const SizedBox(height: 6),
            SizedBox(
              height: 40,
              child: ListView(
                scrollDirection: Axis.horizontal,
                children: <Widget>[
                  for (final (index, label) in const [
                    (0, 'Tổng quan'),
                    (1, 'Biểu đồ'),
                    (2, 'Thông tin hợp đồng'),
                  ])
                    Padding(
                      padding: const EdgeInsets.only(right: 8),
                      child: ChoiceChip(
                        label: Text(label),
                        selected: _tab == index,
                        onSelected: (_) => setState(() => _tab = index),
                      ),
                    ),
                ],
              ),
            ),
            const SizedBox(height: 12),
            switch (_tab) {
              0 => _buildOverview(),
              1 => _buildChartPlaceholder(),
              _ => _buildContractInfo(),
            },
            const SizedBox(height: 16),
            SizedBox(
              width: double.infinity,
              child: ElevatedButton(
                style: ElevatedButton.styleFrom(
                  backgroundColor: AppColors.primaryYellow,
                  foregroundColor: AppColors.textOnPrimary,
                  minimumSize: const Size.fromHeight(44),
                ),
                onPressed: () {
                  Navigator.of(context).pop();
                  context.go('/trade');
                },
                child: const Text(
                  'Đặt lệnh',
                  style: TextStyle(fontWeight: FontWeight.w700),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }

  // ── Tab Tổng quan: giá realtime + bid/ask + KL + high/low ──
  Widget _buildOverview() {
    final state = ref.watch(watchlistProvider);
    final data = state.snapshot[widget.symbol];
    if (data == null) {
      return const Padding(
        padding: EdgeInsets.symmetric(vertical: 12),
        child: Text(
          'Không có dữ liệu cho mã này.',
          style: TextStyle(color: AppColors.textMuted),
        ),
      );
    }
    return _OverviewGrid(data: data);
  }

  // ── Tab Biểu đồ: placeholder (chart library plan sau) ──
  Widget _buildChartPlaceholder() {
    return Container(
      height: 160,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: AppColors.surfaceElevated,
        borderRadius: BorderRadius.circular(8),
      ),
      child: const Text(
        'Biểu đồ giá — sẽ cập nhật ở plan sau',
        style: TextStyle(color: AppColors.textMuted, fontSize: 12),
      ),
    );
  }

  // ── Tab Thông tin hợp đồng: Bước giá / Size (HDSD 2.2.6) ──
  Widget _buildContractInfo() {
    final spec = contractSpecOf(widget.symbol);
    return Column(
      children: <Widget>[
        _InfoRow(label: 'Mã hợp đồng', value: widget.symbol),
        _InfoRow(
          label: 'Bước giá (tick size)',
          value: spec.tickSize.toString(),
        ),
        _InfoRow(
          label: 'Size hợp đồng',
          value: spec.contractSize.toString(),
        ),
      ],
    );
  }
}

class _OverviewGrid extends StatelessWidget {
  const _OverviewGrid({required this.data});

  final MarketData data;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: <Widget>[
        Row(
          children: <Widget>[
            Expanded(child: BlinkingPriceCell(data: data)),
            const SizedBox(width: 16),
            Text(
              '${data.changePercent >= Decimal.zero ? '+' : ''}'
              '${data.changePercent.toStringAsFixed(2)}%',
              style: AppTypography.tabular(
                fontSize: 14,
                fontWeight: FontWeight.w600,
                color: data.changePercent >= Decimal.zero
                    ? AppColors.tradingUp
                    : AppColors.tradingDown,
              ),
            ),
          ],
        ),
        const SizedBox(height: 12),
        Row(
          children: <Widget>[
            _OverviewItem(label: 'Bid', value: data.bidPrice.toString()),
            _OverviewItem(label: 'Ask', value: data.askPrice.toString()),
            _OverviewItem(label: 'KL', value: data.volume.toString()),
          ],
        ),
      ],
    );
  }
}

class _OverviewItem extends StatelessWidget {
  const _OverviewItem({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Expanded(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(
            label,
            style: AppTypography.tabular(
              fontSize: 11,
              color: AppColors.textMuted,
            ),
          ),
          const SizedBox(height: 4),
          Text(
            value,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: AppTypography.tabular(
              fontSize: 13,
              color: AppColors.textBody,
            ),
          ),
        ],
      ),
    );
  }
}

class _InfoRow extends StatelessWidget {
  const _InfoRow({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 6),
      child: Row(
        children: <Widget>[
          Expanded(
            child: Text(
              label,
              style: AppTypography.tabular(
                fontSize: 12,
                color: AppColors.textMuted,
              ),
            ),
          ),
          Text(
            value,
            style: AppTypography.tabular(
              fontSize: 13,
              color: AppColors.textBody,
            ),
          ),
        ],
      ),
    );
  }
}