import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../providers/watchlist_provider.dart';

/// Tab bar cuộn ngang các danh mục (HDSD 2.2.7–2.2.11):
/// Danh mục nắm giữ · Tổng hợp · Nông sản · Kim loại · Năng lượng ·
/// Nguyên liệu công nghiệp · danh mục tùy chỉnh · [+].
class WatchlistTabBar extends StatelessWidget {
  const WatchlistTabBar({super.key, required this.onAddCategory});

  /// Nhấn nút [+] → mở sheet tạo danh mục (HDSD 2.2.2).
  final VoidCallback onAddCategory;

  @override
  Widget build(BuildContext context) {
    return Consumer(builder: (context, ref, _) {
      final state = ref.watch(watchlistProvider);
      final categories = state.categories;
      final selectedId = state.selectedCategoryId;
      return Container(
        color: AppColors.surfaceCard,
        height: 44,
        child: ListView(
          scrollDirection: Axis.horizontal,
          children: <Widget>[
            for (final category in categories)
              _TabItem(
                label: category.name,
                selected: category.id == selectedId,
                onTap: () =>
                    ref.read(watchlistProvider.notifier).selectCategory(category.id),
              ),
            _AddButton(onTap: onAddCategory),
          ],
        ),
      );
    });
  }
}

class _TabItem extends StatelessWidget {
  const _TabItem({required this.label, required this.selected, required this.onTap});

  final String label;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      child: Container(
        alignment: Alignment.center,
        padding: const EdgeInsets.symmetric(horizontal: 14),
        decoration: BoxDecoration(
          color: selected ? AppColors.surfaceElevated : Colors.transparent,
          border: Border(
            bottom: BorderSide(
              color: selected ? AppColors.primaryYellow : Colors.transparent,
              width: 2,
            ),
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

class _AddButton extends StatelessWidget {
  const _AddButton({required this.onTap});

  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      child: Container(
        width: 44,
        alignment: Alignment.center,
        child: const Icon(Icons.add, size: 18, color: AppColors.primaryYellow),
      ),
    );
  }
}