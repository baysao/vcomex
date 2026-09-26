import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../models/quick_menu_item.dart';
import '../../providers/quick_menu_provider.dart';
import 'quick_menu_customizer_sheet.dart';

/// Khu vực Menu nhanh (HDSD 2.1.2): grid 4 cột các chức năng đang chọn
/// + nút mở BottomSheet tùy chỉnh.
class QuickMenuWidget extends ConsumerWidget {
  const QuickMenuWidget({super.key});

  Future<void> _openCustomizer(BuildContext context) async {
    await showModalBottomSheet<void>(
      context: context,
      backgroundColor: AppColors.surfaceCard,
      isScrollControlled: true,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(16)),
      ),
      builder: (_) => const QuickMenuCustomizerSheet(),
    );
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final items = ref.watch(quickMenuProvider).items;
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  'Menu nhanh',
                  style: AppTypography.tabular(
                    fontSize: 14,
                    fontWeight: FontWeight.w600,
                    color: AppColors.textBody,
                  ),
                ),
              ),
              IconButton(
                tooltip: 'Tùy chỉnh menu nhanh',
                icon: const Icon(Icons.tune, color: AppColors.textMuted),
                onPressed: () => _openCustomizer(context),
              ),
            ],
          ),
          GridView.count(
            crossAxisCount: 4,
            shrinkWrap: true,
            physics: const NeverScrollableScrollPhysics(),
            mainAxisSpacing: 12,
            crossAxisSpacing: 12,
            children: [
              for (final item in items) _QuickMenuItemView(item: item),
            ],
          ),
        ],
      ),
    );
  }
}

/// Một ô chức năng trong grid (icon + label).
class _QuickMenuItemView extends StatelessWidget {
  const _QuickMenuItemView({required this.item});

  final QuickMenuItem item;

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        Container(
          width: 48,
          height: 48,
          decoration: BoxDecoration(
            color: AppColors.surfaceElevated,
            borderRadius: BorderRadius.circular(12),
          ),
          child: Icon(item.icon, color: AppColors.primaryYellow, size: 22),
        ),
        const SizedBox(height: 6),
        Text(
          item.label,
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          textAlign: TextAlign.center,
          style: AppTypography.tabular(fontSize: 10, color: AppColors.textMuted),
        ),
      ],
    );
  }
}