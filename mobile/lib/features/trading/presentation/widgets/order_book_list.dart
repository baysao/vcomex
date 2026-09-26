import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../models/order_models.dart';
import '../../providers/trading_provider.dart';
import 'modify_order_sheet.dart';
import 'open_positions_tab.dart';
import 'order_form_widget.dart' show tradingFormatAmount;

/// Sổ lệnh (HDSD 2.3.5): tabs Sổ lệnh · Sổ lệnh điều kiện · Vị thế mở · Xem thêm.
/// - Hủy tất cả (2.3.6): popup liệt kê lệnh sẽ hủy → PIN gate (provider).
/// - Sửa lệnh (2.3.7): sheet Giá/KL mới → PIN gate (provider).
/// - Hủy 1 lệnh (2.3.8): popup xác nhận (không cần PIN).
/// - Lệnh khớp hết / đã hủy / hết hiệu lực → không hiện nút Hủy / Sửa.
/// Mọi số `Decimal` (Rule #1), hiển thị tabular (Rule #4), màu từ `AppColors`.
class OrderBookList extends ConsumerWidget {
  const OrderBookList({super.key});

  List<TradingOrder> _rowsFor(TradingState state) {
    switch (state.tab) {
      case OrderBookTab.active:
        return state.visibleOrders;
      case OrderBookTab.conditional:
        return state.visibleOrders
            .where((o) => o.type == OrderType.stp || o.type == OrderType.stl)
            .toList();
      case OrderBookTab.positions:
      case OrderBookTab.more:
        return const <TradingOrder>[];
    }
  }

  Future<void> _confirmCancelAll(BuildContext context, WidgetRef ref) async {
    final state = ref.read(tradingProvider);
    final rows = state.cancellableOrders;
    final ok = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        backgroundColor: AppColors.surfaceCard,
        title: Text(
          'Hủy tất cả lệnh (${rows.length})',
          style: AppTypography.tabular(
            fontSize: 15,
            fontWeight: FontWeight.w700,
            color: AppColors.textWhite,
          ),
        ),
        content: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(
                'Các lệnh sau sẽ bị hủy:',
                style: AppTypography.tabular(
                  fontSize: 12,
                  color: AppColors.textMuted,
                ),
              ),
              const SizedBox(height: 8),
              for (final o in rows)
                Padding(
                  padding: const EdgeInsets.only(bottom: 4),
                  child: Text(
                    '• ${o.contractCode} ${o.side.label} ${o.type.label}'
                    ' · ${tradingFormatAmount(o.quantity)} lô',
                    style: AppTypography.tabular(
                      fontSize: 12,
                      color: AppColors.textBody,
                    ),
                  ),
                ),
            ],
          ),
        ),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: Text(
              'Hủy bỏ',
              style: AppTypography.tabular(
                fontSize: 13,
                color: AppColors.textMuted,
              ),
            ),
          ),
          TextButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: Text(
              'Xác nhận',
              style: AppTypography.tabular(
                fontSize: 13,
                fontWeight: FontWeight.w700,
                color: AppColors.tradingDown,
              ),
            ),
          ),
        ],
      ),
    );
    if (ok == true) {
      ref.read(tradingProvider.notifier).cancelAll();
    }
  }

  Future<void> _confirmCancelOne(
    BuildContext context,
    WidgetRef ref,
    TradingOrder order,
  ) async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        backgroundColor: AppColors.surfaceCard,
        title: Text(
          'Hủy lệnh',
          style: AppTypography.tabular(
            fontSize: 15,
            fontWeight: FontWeight.w700,
            color: AppColors.textWhite,
          ),
        ),
        content: Text(
          'Hủy lệnh ${order.contractCode} ${order.side.label}'
          ' ${tradingFormatAmount(order.quantity)} lô?',
          style: AppTypography.tabular(
            fontSize: 13,
            color: AppColors.textBody,
          ),
        ),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: Text(
              'Hủy bỏ',
              style: AppTypography.tabular(
                fontSize: 13,
                color: AppColors.textMuted,
              ),
            ),
          ),
          TextButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: Text(
              'Xác nhận',
              style: AppTypography.tabular(
                fontSize: 13,
                fontWeight: FontWeight.w700,
                color: AppColors.tradingDown,
              ),
            ),
          ),
        ],
      ),
    );
    if (ok == true) {
      ref.read(tradingProvider.notifier).cancelOrder(order.id);
    }
  }

  void _openModify(BuildContext context, TradingOrder order) {
    showModalBottomSheet<void>(
      context: context,
      backgroundColor: AppColors.surfaceCard,
      isScrollControlled: true,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(12)),
      ),
      builder: (_) => ModifyOrderSheet(order: order),
    );
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(tradingProvider);
    final notifier = ref.read(tradingProvider.notifier);
    final rows = _rowsFor(state);
    final hasCancellable = state.cancellableOrders.isNotEmpty;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        // ── Thanh tab Sổ lệnh (pattern WatchlistTabBar 08-04) ──
        SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          child: Row(
            children: <Widget>[
              for (final tab in OrderBookTab.values)
                Padding(
                  padding: const EdgeInsets.only(right: 8),
                  child: _TabChip(
                    label: tab.label,
                    selected: tab == state.tab,
                    onTap: () => notifier.selectTab(tab),
                  ),
                ),
            ],
          ),
        ),
        const SizedBox(height: 10),

        // ── Header tác vụ: tiêu đề + Hủy tất cả ──
        Row(
          children: <Widget>[
            Text(
              'Sổ lệnh',
              style: AppTypography.tabular(
                fontSize: 14,
                fontWeight: FontWeight.w700,
                color: AppColors.textWhite,
              ),
            ),
            const Spacer(),
            if (state.tab == OrderBookTab.active && hasCancellable)
              TextButton(
                onPressed: () => _confirmCancelAll(context, ref),
                style: TextButton.styleFrom(
                  foregroundColor: AppColors.tradingDown,
                  padding: const EdgeInsets.symmetric(horizontal: 8),
                  minimumSize: const Size(0, 32),
                ),
                child: Text(
                  'Hủy tất cả',
                  style: AppTypography.tabular(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                    color: AppColors.tradingDown,
                  ),
                ),
              ),
          ],
        ),
        const SizedBox(height: 2),

        // ── Bảng Sổ lệnh ──
        if (state.tab == OrderBookTab.positions) ...<Widget>[
          // Tab Vị thế mở (08-06): Đóng / Đảo chiều + PnL realtime.
          const OpenPositionsTab(),
        ] else if (state.tab == OrderBookTab.more) ...<Widget>[
          _PlaceholderCard(
            title: 'Xem thêm',
            message: 'Lịch sử lệnh · Quản lý Sổ lệnh đầy đủ — Plan sau',
          ),
        ] else if (rows.isEmpty) ...<Widget>[
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 24),
            child: Center(
              child: Text(
                state.tab == OrderBookTab.conditional
                    ? 'Không có lệnh điều kiện'
                    : 'Không có lệnh',
                style: AppTypography.tabular(
                  fontSize: 12,
                  color: AppColors.textMuted,
                ),
              ),
            ),
          ),
        ] else ...<Widget>[
          // Header bảng.
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 4, 12, 4),
            child: Row(
              children: <Widget>[
                Expanded(
                  flex: 5,
                  child: Text(
                    'Mã hợp đồng / Hướng',
                    style: AppTypography.tabular(
                      fontSize: 10,
                      color: AppColors.textMuted,
                    ),
                  ),
                ),
                SizedBox(
                  width: 64,
                  child: Text(
                    'Trạng thái',
                    textAlign: TextAlign.end,
                    style: AppTypography.tabular(
                      fontSize: 10,
                      color: AppColors.textMuted,
                    ),
                  ),
                ),
                const SizedBox(width: 8),
                SizedBox(
                  width: 56,
                  child: Text(
                    'Loại',
                    textAlign: TextAlign.end,
                    style: AppTypography.tabular(
                      fontSize: 10,
                      color: AppColors.textMuted,
                    ),
                  ),
                ),
                const SizedBox(width: 10),
                SizedBox(
                  width: 76,
                  child: Text(
                    'KL đặt/khớp',
                    textAlign: TextAlign.end,
                    style: AppTypography.tabular(
                      fontSize: 10,
                      color: AppColors.textMuted,
                    ),
                  ),
                ),
                const SizedBox(width: 10),
                SizedBox(
                  width: 90,
                  child: Text(
                    'Giá đặt/khớp',
                    textAlign: TextAlign.end,
                    style: AppTypography.tabular(
                      fontSize: 10,
                      color: AppColors.textMuted,
                    ),
                  ),
                ),
              ],
            ),
          ),
          // Dòng lệnh.
          for (final order in rows)
            _OrderRow(
              order: order,
              onModify: order.isAmendable
                  ? () => _openModify(context, order)
                  : null,
              onCancel: order.isCancellable
                  ? () => _confirmCancelOne(context, ref, order)
                  : null,
            ),
          // Tải thêm (HDSD 2.3.5 — mỗi lần +10).
          if (state.visibleCount < state.orders.length)
            Center(
              child: TextButton(
                onPressed: notifier.loadMore,
                child: Text(
                  'Tải thêm',
                  style: AppTypography.tabular(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                    color: AppColors.accentTurquoise,
                  ),
                ),
              ),
            ),
        ],
      ],
    );
  }
}

/// Dòng lệnh: mã + badge hướng + trạng thái / loại + KL + Giá + nút Sửa/Hủy.
class _OrderRow extends StatelessWidget {
  const _OrderRow({
    required this.order,
    required this.onModify,
    required this.onCancel,
  });

  final TradingOrder order;
  final VoidCallback? onModify;
  final VoidCallback? onCancel;

  String get _priceText {
    if (order.price > Decimal.zero) return tradingFormatAmount(order.price);
    if (order.stopPrice > Decimal.zero) {
      return tradingFormatAmount(order.stopPrice);
    }
    if (order.avgFilledPrice > Decimal.zero) {
      return tradingFormatAmount(order.avgFilledPrice);
    }
    return '—';
  }

  @override
  Widget build(BuildContext context) {
    final sideColor =
        order.side == OrderSide.buy ? AppColors.tradingUp : AppColors.tradingDown;
    final statusColor = switch (order.status) {
      OrderStatus.filled => AppColors.tradingUp,
      OrderStatus.partialFilled => AppColors.primaryYellow,
      OrderStatus.canceled ||
      OrderStatus.rejected ||
      OrderStatus.expired => AppColors.textMuted,
      _ => AppColors.textBody,
    };
    return Container(
      padding: const EdgeInsets.fromLTRB(12, 8, 4, 8),
      decoration: const BoxDecoration(
        border: Border(top: BorderSide(color: AppColors.surfaceCard)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              Expanded(
                flex: 5,
                child: Text(
                  order.contractCode,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: AppTypography.tabular(
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                    color: AppColors.textWhite,
                  ),
                ),
              ),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                decoration: BoxDecoration(
                  color: order.side == OrderSide.buy
                      ? AppColors.tradingUpBg
                      : AppColors.tradingDownBg,
                  borderRadius: BorderRadius.circular(4),
                ),
                child: Text(
                  order.side.label,
                  style: AppTypography.tabular(
                    fontSize: 10,
                    fontWeight: FontWeight.w700,
                    color: sideColor,
                  ),
                ),
              ),
              const SizedBox(width: 8),
              Text(
                order.status.label,
                style: AppTypography.tabular(
                  fontSize: 11,
                  fontWeight: FontWeight.w600,
                  color: statusColor,
                ),
              ),
              const Spacer(),
              if (onModify != null)
                TextButton(
                  onPressed: onModify,
                  style: TextButton.styleFrom(
                    foregroundColor: AppColors.accentTurquoise,
                    padding: const EdgeInsets.symmetric(horizontal: 8),
                    minimumSize: const Size(0, 28),
                    visualDensity: VisualDensity.compact,
                  ),
                  child: Text(
                    'Sửa',
                    style: AppTypography.tabular(
                      fontSize: 12,
                      fontWeight: FontWeight.w600,
                      color: AppColors.accentTurquoise,
                    ),
                  ),
                ),
              if (onCancel != null)
                IconButton(
                  onPressed: onCancel,
                  icon: const Icon(Icons.close, size: 16),
                  color: AppColors.textMuted,
                  padding: const EdgeInsets.all(4),
                  constraints: const BoxConstraints.tightFor(width: 28, height: 28),
                  tooltip: 'Hủy lệnh',
                ),
            ],
          ),
          const SizedBox(height: 4),
          Row(
            children: <Widget>[
              Text(
                '${order.type.label} · ${order.validity.label}',
                style: AppTypography.tabular(
                  fontSize: 10,
                  color: AppColors.textMuted,
                ),
              ),
              const Spacer(),
              Text(
                'KL ${tradingFormatAmount(order.quantity)}/'
                '${tradingFormatAmount(order.filledQuantity)}'
                ' · Giá $_priceText',
                style: AppTypography.tabular(
                  fontSize: 11,
                  color: AppColors.textBody,
                ),
              ),
              const SizedBox(width: 4),
            ],
          ),
        ],
      ),
    );
  }
}

class _TabChip extends StatelessWidget {
  const _TabChip({
    required this.label,
    required this.selected,
    required this.onTap,
  });

  final String label;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(6),
      child: Container(
        height: 30,
        alignment: Alignment.center,
        padding: const EdgeInsets.symmetric(horizontal: 12),
        decoration: BoxDecoration(
          color: selected ? AppColors.surfaceElevated : AppColors.surfaceCard,
          borderRadius: BorderRadius.circular(6),
          border: Border.all(
            color: selected ? AppColors.primaryYellow : AppColors.hairline,
          ),
        ),
        child: Text(
          label,
          style: AppTypography.tabular(
            fontSize: 12,
            fontWeight: selected ? FontWeight.w700 : FontWeight.w500,
            color: selected ? AppColors.textWhite : AppColors.textMuted,
          ),
        ),
      ),
    );
  }
}

/// Card placeholder cho tab chưa triển khai (Vị thế mở / Xem thêm).
class _PlaceholderCard extends StatelessWidget {
  const _PlaceholderCard({required this.title, required this.message});

  final String title;
  final String message;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: AppColors.surfaceCard,
        borderRadius: BorderRadius.circular(6),
        border: Border.all(color: AppColors.hairline),
      ),
      child: Column(
        children: <Widget>[
          Text(
            title,
            style: AppTypography.tabular(
              fontSize: 13,
              fontWeight: FontWeight.w700,
              color: AppColors.textBody,
            ),
          ),
          const SizedBox(height: 4),
          Text(
            message,
            textAlign: TextAlign.center,
            style: AppTypography.tabular(
              fontSize: 11,
              color: AppColors.textMuted,
            ),
          ),
        ],
      ),
    );
  }
}