import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../providers/trading_provider.dart';

/// Thanh số lô nhanh + thanh trượt % KL tối đa (HDSD 2.3.1).
///
/// - Nút [+1] [+5] [+10] → tăng khối lượng theo lot.
/// - Nút [Max] → khối lượng tối đa theo ký quỹ (`maxQtyByMargin`).
/// - Thanh trượt 25/50/75/100% → `setMarginPercent` → KL = maxQty × pct
///   (làm tròn xuống lot). Giá trị % được lưu `Decimal` (Rule #1).
class QuickQtySlider extends StatelessWidget {
  const QuickQtySlider({super.key});

  @override
  Widget build(BuildContext context) {
    return Consumer(builder: (context, ref, _) {
      final state = ref.watch(tradingProvider);
      final notifier = ref.read(tradingProvider.notifier);
      final maxQty = state.maxQtyByMargin;
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              for (final delta in const <int>[1, 5, 10])
                Padding(
                  padding: const EdgeInsets.only(right: 8),
                  child: _QtyChip(
                    label: '+$delta',
                    onTap: () =>
                        notifier.stepQuantity(Decimal.fromInt(delta)),
                  ),
                ),
              _QtyChip(
                label: 'Max',
                onTap: maxQty > Decimal.zero
                    ? () => notifier.setQuantity(maxQty)
                    : null,
              ),
            ],
          ),
          const SizedBox(height: 4),
          // Slider chỉ là điều khiển UI (double) — giá trị % lưu Decimal.
          Slider(
            value: state.marginPercent.toDouble(),
            min: 25,
            max: 100,
            divisions: 3,
            activeColor: AppColors.primaryYellow,
            inactiveColor: AppColors.surfaceElevated,
            onChanged: (double value) =>
                notifier.setMarginPercent(Decimal.fromInt(value.round())),
          ),
          const _PercentLabels(),
        ],
      );
    });
  }
}

class _PercentLabels extends StatelessWidget {
  const _PercentLabels();

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.spaceBetween,
      children: <Widget>[
        for (final pct in const <String>['25%', '50%', '75%', '100%'])
          Text(
            pct,
            style: AppTypography.tabular(
              fontSize: 11,
              color: AppColors.textMuted,
            ),
          ),
      ],
    );
  }
}

class _QtyChip extends StatelessWidget {
  const _QtyChip({required this.label, required this.onTap});

  final String label;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(6),
      child: Container(
        height: 28,
        alignment: Alignment.center,
        padding: const EdgeInsets.symmetric(horizontal: 12),
        decoration: BoxDecoration(
          color: AppColors.surfaceElevated,
          borderRadius: BorderRadius.circular(6),
          border: Border.all(color: AppColors.hairline),
        ),
        child: Text(
          label,
          style: AppTypography.tabular(
            fontSize: 12,
            fontWeight: FontWeight.w600,
            color: AppColors.textWhite,
          ),
        ),
      ),
    );
  }
}