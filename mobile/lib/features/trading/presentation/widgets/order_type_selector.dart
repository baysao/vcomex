import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../models/order_models.dart';
import '../../providers/trading_provider.dart';

/// Chọn loại lệnh LO / MKT / STP / STL (HDSD 2.3.1–2.3.4).
///
/// - Chip đang chọn nền `surfaceElevated` + chữ trắng.
/// - Lệnh điều kiện STP/STL có viền accent `accentTurquoise`.
/// - Đổi loại → `setOrderType`; form hiện/ẩn trường Giá/Giá dừng theo loại.
class OrderTypeSelector extends StatelessWidget {
  const OrderTypeSelector({super.key});

  @override
  Widget build(BuildContext context) {
    return Consumer(builder: (context, ref, _) {
      final selected = ref.watch(tradingProvider.select((s) => s.orderType));
      return SizedBox(
        height: 36,
        child: ListView(
          scrollDirection: Axis.horizontal,
          children: <Widget>[
            for (final type in OrderType.values)
              Padding(
                padding: const EdgeInsets.only(right: 8),
                child: _TypeChip(
                  type: type,
                  selected: type == selected,
                  onTap: () =>
                      ref.read(tradingProvider.notifier).setOrderType(type),
                ),
              ),
          ],
        ),
      );
    });
  }
}

class _TypeChip extends StatelessWidget {
  const _TypeChip({
    required this.type,
    required this.selected,
    required this.onTap,
  });

  final OrderType type;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final isConditional = type.isConditional;
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(6),
      child: Container(
        height: 32,
        alignment: Alignment.center,
        padding: const EdgeInsets.symmetric(horizontal: 14),
        decoration: BoxDecoration(
          color: selected ? AppColors.surfaceElevated : AppColors.surfaceCard,
          borderRadius: BorderRadius.circular(6),
          border: Border.all(
            color: isConditional
                ? AppColors.accentTurquoise
                : AppColors.hairline,
            width: selected && isConditional ? 1.4 : 1,
          ),
        ),
        child: Text(
          type.label,
          style: AppTypography.tabular(
            fontSize: 13,
            fontWeight: selected ? FontWeight.w700 : FontWeight.w500,
            color: selected
                ? AppColors.textWhite
                : isConditional
                    ? AppColors.accentTurquoise
                    : AppColors.textMuted,
          ),
        ),
      ),
    );
  }
}