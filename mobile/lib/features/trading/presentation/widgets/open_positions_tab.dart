import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../../auth/presentation/screens/pin_verification_screen.dart';
import '../../models/position_models.dart';
import '../../providers/positions_provider.dart';
import 'order_form_widget.dart' show tradingFormatAmount;

/// Tab Vị thế mở (HDSD 2.3.5.3): danh sách vị thế + floating PnL realtime,
/// Đóng (toàn phần / một phần) + Đảo chiều qua dialog xác nhận + PIN gate.
///
/// Widget này SỞ HỮU DUY NHẤT listener `positionsProvider.pinRequired`
/// (`ref.listenManual` + dispose — pattern OrderFormWidget 08-05);
/// TradingScreen KHÔNG thêm listener thứ 2 (tránh double-push).
/// Toast của positions tự hiển thị SnackBar tại đây (provider riêng).
class OpenPositionsTab extends ConsumerStatefulWidget {
  const OpenPositionsTab({super.key});

  @override
  ConsumerState<OpenPositionsTab> createState() => _OpenPositionsTabState();
}

class _OpenPositionsTabState extends ConsumerState<OpenPositionsTab> {
  bool _pinDialogOpen = false;

  ProviderSubscription<bool>? _pinSub;

  @override
  void initState() {
    super.initState();
    _pinSub = ref.listenManual<bool>(
      positionsProvider.select((s) => s.pinRequired),
      (_, next) {
        if (!next || _pinDialogOpen) return;
        _pinDialogOpen = true;
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (!mounted) return;
          _openPinGate();
        });
      },
    );
  }

  @override
  void dispose() {
    _pinSub?.close();
    super.dispose();
  }

  Future<void> _openPinGate() async {
    final ok = await Navigator.of(context).push<bool>(
      MaterialPageRoute<bool>(
        builder: (_) => const PinVerificationScreen(),
      ),
    );
    _pinDialogOpen = false;
    if (ok != true && mounted) {
      ref.read(positionsProvider.notifier).cancelPinGate();
    }
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(positionsProvider);
    final notifier = ref.read(positionsProvider.notifier);

    ref.listen<String?>(positionsProvider.select((s) => s.toastMessage),
        (_, next) {
      if (next == null) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(next), duration: const Duration(seconds: 4)),
      );
      notifier.clearToast();
    });

    if (state.positions.isEmpty) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 24),
        child: Center(
          child: Text(
            'Chưa có vị thế mở',
            style: AppTypography.tabular(
              fontSize: 12,
              color: AppColors.textMuted,
            ),
          ),
        ),
      );
    }

    return Column(
      children: <Widget>[
        for (final position in state.positions)
          _PositionRow(
            position: position,
            onClose: () => _confirmClose(context, ref, position),
            onReverse: () => _confirmReverse(context, ref, position),
          ),
      ],
    );
  }

  /// Popup Xác nhận đóng vị thế (HDSD 2.3.5.3): stepper KL 1..KL mở,
  /// Realized PnL tạm tính → Xác nhận → `closePosition` (PIN gate provider).
  Future<void> _confirmClose(
    BuildContext context,
    WidgetRef ref,
    OpenPosition position,
  ) async {
    var qty = position.openQuantity.toInt();
    final picked = await showDialog<int>(
      context: context,
      builder: (context) => StatefulBuilder(
        builder: (context, setDialogState) {
          final estimate = ClosedPosition.fromClose(
            position,
            Decimal.fromInt(qty),
            position.marketPrice,
            DateTime.now(),
          ).realizedPnl;
          final isProfit = estimate >= Decimal.zero;
          return AlertDialog(
            backgroundColor: AppColors.surfaceCard,
            title: Text(
              'Xác nhận đóng vị thế',
              style: AppTypography.tabular(
                fontSize: 15,
                fontWeight: FontWeight.w700,
                color: AppColors.textWhite,
              ),
            ),
            content: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  '${position.contractCode} ${position.side.label}'
                  ' · đang mở ${tradingFormatAmount(position.openQuantity)} lô',
                  style: AppTypography.tabular(
                    fontSize: 12,
                    color: AppColors.textBody,
                  ),
                ),
                const SizedBox(height: 12),
                Row(
                  children: <Widget>[
                    Text(
                      'Khối lượng đóng',
                      style: AppTypography.tabular(
                        fontSize: 12,
                        color: AppColors.textMuted,
                      ),
                    ),
                    const Spacer(),
                    IconButton(
                      icon: const Icon(Icons.remove),
                      color: AppColors.textBody,
                      onPressed: qty > 1
                          ? () => setDialogState(() => qty--)
                          : null,
                    ),
                    Text(
                      '$qty',
                      style: AppTypography.tabular(
                        fontSize: 14,
                        fontWeight: FontWeight.w700,
                        color: AppColors.textWhite,
                      ),
                    ),
                    IconButton(
                      icon: const Icon(Icons.add),
                      color: AppColors.textBody,
                      onPressed: qty < position.openQuantity.toInt()
                          ? () => setDialogState(() => qty++)
                          : null,
                    ),
                  ],
                ),
                const SizedBox(height: 4),
                Text(
                  'Lãi/lỗ thực tế (tạm tính): '
                  '${isProfit ? '+' : ''}${tradingFormatAmount(estimate)}',
                  style: AppTypography.tabular(
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                    color: isProfit
                        ? AppColors.tradingUp
                        : AppColors.tradingDown,
                  ),
                ),
              ],
            ),
            actions: <Widget>[
              TextButton(
                onPressed: () => Navigator.of(context).pop(),
                child: Text(
                  'Quay lại',
                  style: AppTypography.tabular(
                    fontSize: 13,
                    color: AppColors.textMuted,
                  ),
                ),
              ),
              TextButton(
                onPressed: () => Navigator.of(context).pop(qty),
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
          );
        },
      ),
    );
    if (picked != null) {
      ref
          .read(positionsProvider.notifier)
          .closePosition(position.positionId, Decimal.fromInt(picked));
    }
  }

  /// Popup xác nhận đảo chiều (HDSD 2.3.5.3): cảnh báo lệnh MKT ngược
  /// chiều KL gấp đôi (đóng + mở mới) → Xác nhận → `reversePosition`.
  Future<void> _confirmReverse(
    BuildContext context,
    WidgetRef ref,
    OpenPosition position,
  ) async {
    final opposite =
        position.side == PositionSide.long ? 'Bán' : 'Mua';
    final qty = position.openQuantity.toInt();
    final ok = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        backgroundColor: AppColors.surfaceCard,
        title: Text(
          'Xác nhận đảo chiều vị thế',
          style: AppTypography.tabular(
            fontSize: 15,
            fontWeight: FontWeight.w700,
            color: AppColors.textWhite,
          ),
        ),
        content: Text(
          '${position.contractCode} ${position.side.label} $qty lô → '
          'hệ thống sẽ đặt lệnh MKT $opposite khối lượng ${qty * 2} '
          '($qty đóng vị thế + $qty mở vị thế mới).',
          style: AppTypography.tabular(
            fontSize: 12,
            color: AppColors.textBody,
          ),
        ),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: Text(
              'Quay lại',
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
                color: AppColors.primaryYellow,
              ),
            ),
          ),
        ],
      ),
    );
    if (ok == true) {
      ref
          .read(positionsProvider.notifier)
          .reversePosition(position.positionId);
    }
  }
}

/// Một dòng vị thế 2-dòng (pattern row Sổ lệnh 08-05 — tránh overflow):
/// dòng 1 — mã + badge LONG/SHORT + PnL + nút Đảo chiều/Đóng;
/// dòng 2 — KL · Vốn · Hiện tại · Ký quỹ giữ + tỷ lệ %.
class _PositionRow extends StatelessWidget {
  const _PositionRow({
    required this.position,
    required this.onClose,
    required this.onReverse,
  });

  final OpenPosition position;
  final VoidCallback onClose;
  final VoidCallback onReverse;

  @override
  Widget build(BuildContext context) {
    final pnl = position.floatingPnL;
    final isProfit = pnl >= Decimal.zero;
    final pnlColor =
        isProfit ? AppColors.tradingUp : AppColors.tradingDown;
    final sideColor = position.side == PositionSide.long
        ? AppColors.tradingUp
        : AppColors.tradingDown;
    return Container(
      margin: const EdgeInsets.fromLTRB(12, 4, 12, 4),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
      decoration: BoxDecoration(
        color: AppColors.surfaceCard,
        borderRadius: BorderRadius.circular(8),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              Text(
                position.contractCode,
                style: AppTypography.tabular(
                  fontSize: 13,
                  fontWeight: FontWeight.w700,
                  color: AppColors.textWhite,
                ),
              ),
              const SizedBox(width: 6),
              Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: 6,
                  vertical: 2,
                ),
                decoration: BoxDecoration(
                  color: sideColor.withValues(alpha: 0.15),
                  borderRadius: BorderRadius.circular(4),
                ),
                child: Text(
                  position.side.label,
                  style: AppTypography.tabular(
                    fontSize: 11,
                    fontWeight: FontWeight.w700,
                    color: sideColor,
                  ),
                ),
              ),
              const Spacer(),
              Text(
                '${isProfit ? '+' : ''}${tradingFormatAmount(pnl)}',
                style: AppTypography.tabular(
                  fontSize: 13,
                  fontWeight: FontWeight.w700,
                  color: pnlColor,
                ),
              ),
              IconButton(
                icon: const Icon(Icons.swap_horiz),
                color: AppColors.primaryYellow,
                tooltip: 'Đảo chiều vị thế',
                onPressed: onReverse,
              ),
              TextButton(
                onPressed: onClose,
                style: TextButton.styleFrom(
                  foregroundColor: AppColors.textBody,
                  padding: const EdgeInsets.symmetric(horizontal: 8),
                  minimumSize: const Size(0, 32),
                ),
                child: Text(
                  'Đóng',
                  style: AppTypography.tabular(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                    color: AppColors.textBody,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 2),
          Text(
            'KL ${tradingFormatAmount(position.openQuantity)}'
            ' · Vốn ${tradingFormatAmount(position.avgCostPrice)}'
            ' · Hiện tại ${tradingFormatAmount(position.marketPrice)}'
            ' · Giữ ${tradingFormatAmount(position.requiredMargin)}'
            ' (${position.floatingPct.toStringAsFixed(2)}%)',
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
