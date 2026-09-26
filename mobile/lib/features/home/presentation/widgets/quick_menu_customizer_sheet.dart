import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../models/quick_menu_item.dart';
import '../../providers/quick_menu_provider.dart';

/// BottomSheet Tùy chỉnh menu nhanh (HDSD 2.1.2).
///
/// 2 khu vực: "Đang hiển thị" (nút mũi tên sắp xếp + nút xoá) và
/// "Chưa hiển thị" (nút thêm). Ràng buộc 3–7 được chặn cứng qua
/// `canRemove`/`canAdd` (AC-2); "Hoàn tất" pop + trạng thái đã persist
/// qua provider khi mỗi thao tác thay đổi.
class QuickMenuCustomizerSheet extends ConsumerWidget {
  const QuickMenuCustomizerSheet({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(quickMenuProvider);
    final selected = state.items;
    final notifier = ref.read(quickMenuProvider.notifier);
    final available = QuickMenuCatalog.pool
        .where((item) => !selected.any((s) => s.id == item.id))
        .toList();

    return SafeArea(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 20, 16, 16),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            _header(state, selected),
            const SizedBox(height: 16),
            const _SectionTitle('ĐANG HIỂN THỊ'),
            const SizedBox(height: 4),
            ..._buildSelectedRows(selected, notifier),
            if (available.isNotEmpty) ...[
              const SizedBox(height: 16),
              const _SectionTitle('CHƯA HIỂN THỊ'),
              const SizedBox(height: 8),
              _buildAvailableChips(available, notifier, state),
            ],
            const SizedBox(height: 20),
            Align(
              alignment: Alignment.centerRight,
              child: FilledButton(
                style: FilledButton.styleFrom(
                  backgroundColor: AppColors.primaryYellow,
                  foregroundColor: AppColors.textOnPrimary,
                ),
                onPressed: () => Navigator.of(context).pop(),
                child: const Text('Hoàn tất'),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _header(QuickMenuState state, List<QuickMenuItem> selected) {
    return Row(
      children: [
        Expanded(
          child: Text(
            'Tùy chỉnh menu nhanh',
            style: AppTypography.tabular(
              fontSize: 16,
              fontWeight: FontWeight.w600,
              color: AppColors.textWhite,
            ),
          ),
        ),
        Text(
          '${selected.length}/${QuickMenuLimits.maxItems}',
          style: AppTypography.tabular(
            fontSize: 12,
            color: state.canAdd ? AppColors.textMuted : AppColors.tradingDown,
          ),
        ),
      ],
    );
  }

  List<Widget> _buildSelectedRows(
    List<QuickMenuItem> selected,
    QuickMenuNotifier notifier,
  ) {
    return <Widget>[
      for (var i = 0; i < selected.length; i++)
        _SelectedRow(
          index: i,
          item: selected[i],
          canMoveUp: i > 0,
          canMoveDown: i < selected.length - 1,
          canRemove: selected.length > QuickMenuLimits.minItems,
          onMoveUp: () => notifier.move(i, i - 1),
          onMoveDown: () => notifier.move(i, i + 1),
          onRemove: () => notifier.remove(selected[i].id),
        ),
    ];
  }

  Widget _buildAvailableChips(
    List<QuickMenuItem> available,
    QuickMenuNotifier notifier,
    QuickMenuState state,
  ) {
    return Wrap(
      spacing: 8,
      runSpacing: 8,
      children: [
        for (final item in available)
          ActionChip(
            avatar: Icon(item.icon, size: 16, color: AppColors.primaryYellow),
            label: Text(item.label),
            backgroundColor: AppColors.surfaceElevated,
            side: BorderSide(color: AppColors.hairline),
            labelStyle: AppTypography.tabular(
              fontSize: 12,
              color: AppColors.textBody,
            ),
            // Chặn cứng khi đã chọn đủ 7 (AC-2).
            onPressed: state.canAdd ? () => notifier.add(item.id) : null,
          ),
      ],
    );
  }
}

/// Tiêu đề khu vực (ĐANG / CHƯA HIỂN THỊ).
class _SectionTitle extends StatelessWidget {
  const _SectionTitle(this.title);

  final String title;

  @override
  Widget build(BuildContext context) {
    return Text(
      title,
      style: AppTypography.tabular(
        fontSize: 11,
        fontWeight: FontWeight.w700,
        color: AppColors.textMuted,
      ),
    );
  }
}

/// Một dòng chức năng đang hiển thị (sắp xếp + xoá, tôn trọng ràng buộc 3–7).
class _SelectedRow extends StatelessWidget {
  const _SelectedRow({
    required this.index,
    required this.item,
    required this.canMoveUp,
    required this.canMoveDown,
    required this.canRemove,
    required this.onMoveUp,
    required this.onMoveDown,
    required this.onRemove,
  });

  final int index;
  final QuickMenuItem item;
  final bool canMoveUp;
  final bool canMoveDown;
  final bool canRemove;
  final VoidCallback onMoveUp;
  final VoidCallback onMoveDown;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 4),
      child: Row(
        children: [
          Text(
            '${index + 1}',
            style: AppTypography.tabular(fontSize: 12, color: AppColors.textMuted),
          ),
          const SizedBox(width: 12),
          Icon(item.icon, color: AppColors.primaryYellow, size: 18),
          const SizedBox(width: 10),
          Expanded(
            child: Text(
              item.label,
              style: AppTypography.tabular(
                fontSize: 14,
                fontWeight: FontWeight.w600,
                color: AppColors.textBody,
              ),
            ),
          ),
          IconButton(
            tooltip: canMoveUp ? 'Di chuyển lên' : 'Đã ở vị trí đầu',
            visualDensity: VisualDensity.compact,
            icon: const Icon(Icons.arrow_upward, size: 18, color: AppColors.textMuted),
            onPressed: canMoveUp ? onMoveUp : null,
          ),
          IconButton(
            tooltip: canMoveDown ? 'Di chuyển xuống' : 'Đã ở vị trí cuối',
            visualDensity: VisualDensity.compact,
            icon: const Icon(Icons.arrow_downward, size: 18, color: AppColors.textMuted),
            onPressed: canMoveDown ? onMoveDown : null,
          ),
          IconButton(
            tooltip: canRemove ? 'Xoá khỏi menu' : 'Tối thiểu 3 chức năng',
            visualDensity: VisualDensity.compact,
            icon: Icon(
              Icons.remove_circle_outline,
              size: 18,
              color: canRemove ? AppColors.tradingDown : AppColors.textMuted,
            ),
            onPressed: canRemove ? onRemove : null,
          ),
        ],
      ),
    );
  }
}