import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';

import '../../../../core/models/market_data.dart';
import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../providers/watchlist_provider.dart';
import 'blinking_price_cell.dart';

/// Bảng giá dòng mỏng kiểu Binance cho tab đang chọn (HDSD 2.2.7–2.2.11).
///
/// Cột: Mã hợp đồng | Giá (blink 300ms) | ±% | Bid | Ask | KL.
/// Mọi số dùng `Decimal` + `AppTypography.tabular` (tabular-nums).
class WatchlistTickerTable extends ConsumerWidget {
  const WatchlistTickerTable({super.key, required this.onTapSymbol});

  /// Chạm mã → mở BottomSheet chi tiết hợp đồng (HDSD 2.2.6).
  final ValueChanged<String> onTapSymbol;

  static final NumberFormat _number = NumberFormat('#,##0');

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(watchlistProvider);
    return Column(
      children: <Widget>[
        _HeaderRow(),
        Divider(color: AppColors.hairline, height: 1),
        if (state.selectedRows.isEmpty)
          Expanded(
            child: Center(
              child: Text(
                'Không có mã trong danh mục',
                style: AppTypography.tabular(color: AppColors.textMuted),
              ),
            ),
          )
        else
          Expanded(
            child: ListView.separated(
              itemCount: state.selectedRows.length,
              separatorBuilder: (_, __) =>
                  const Divider(color: AppColors.hairline, height: 1),
              itemBuilder: (context, index) {
                final data = state.selectedRows[index];
                return _TickerRow(
                  key: ValueKey<String>(data.symbol),
                  data: data,
                  onTap: () => onTapSymbol(data.symbol),
                );
              },
            ),
          ),
      ],
    );
  }
}

class _HeaderRow extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    final cell = <String, double>{
      'Mã hợp đồng': 0.34,
      'Giá': 0.18,
      '±%': 0.10,
      'Bid': 0.13,
      'Ask': 0.13,
      'KL': 0.12,
    };
    return Container(
      color: AppColors.surfaceCard,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      child: Row(
        children: [
          for (final entry in cell.entries)
            Expanded(
              flex: (entry.value * 100).round(),
              child: Text(
                entry.key,
                textAlign: TextAlign.right,
                style: AppTypography.tabular(
                  fontSize: 11,
                  color: AppColors.textMuted,
                ),
              ),
            ),
        ],
      ),
    );
  }
}

class _TickerRow extends StatelessWidget {
  const _TickerRow({super.key, required this.data, required this.onTap});

  final MarketData data;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final isUp = data.changePercent >= Decimal.zero;
    final changeColor = isUp ? AppColors.tradingUp : AppColors.tradingDown;
    final sign = isUp ? '+' : '';
    final formatter = WatchlistTickerTable._number;

    return InkWell(
      onTap: onTap,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
        color: AppColors.canvasDark,
        child: Row(
          children: <Widget>[
            Expanded(
              flex: 34,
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
            Expanded(
              flex: 18,
              child: BlinkingPriceCell(data: data),
            ),
            Expanded(
              flex: 10,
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
            Expanded(
              flex: 13,
              child: Text(
                formatter.format(int.parse(data.bidPrice.round().toString())),
                textAlign: TextAlign.right,
                style: AppTypography.tabular(fontSize: 12),
              ),
            ),
            Expanded(
              flex: 13,
              child: Text(
                formatter.format(int.parse(data.askPrice.round().toString())),
                textAlign: TextAlign.right,
                style: AppTypography.tabular(fontSize: 12),
              ),
            ),
            Expanded(
              flex: 12,
              child: Text(
                formatter.format(int.parse(data.volume.round().toString())),
                textAlign: TextAlign.right,
                style: AppTypography.tabular(
                  fontSize: 12,
                  color: AppColors.textMuted,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}