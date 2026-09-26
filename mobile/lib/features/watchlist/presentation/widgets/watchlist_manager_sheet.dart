import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../../home/data/seed_market_data.dart';
import '../../providers/watchlist_provider.dart';

/// Quản lý danh mục (HDSD 2.2.2–2.2.5):
/// 1. Chế độ sửa: tạo danh mục mới, thêm mã (có tìm kiếm HDSD 2.2.3),
///    xóa mã khỏi danh mục (HDSD 2.2.4).
/// 2. Chế độ quản lý/xóa: Checkbox chọn danh mục + nút Xóa (HDSD 2.2.5).
class WatchlistManagerSheet extends ConsumerStatefulWidget {
  const WatchlistManagerSheet({super.key});

  static Future<void> show(BuildContext context) {
    return showModalBottomSheet<void>(
      context: context,
      backgroundColor: AppColors.surfaceCard,
      isScrollControlled: true,
      builder: (_) => const WatchlistManagerSheet(),
    );
  }

  @override
  ConsumerState<WatchlistManagerSheet> createState() =>
      _WatchlistManagerSheetState();
}

class _WatchlistManagerSheetState extends ConsumerState<WatchlistManagerSheet> {
  bool _manageMode = false; // false = sửa/thêm mã; true = quản lý/xóa danh mục.
  final TextEditingController _nameController = TextEditingController();
  final TextEditingController _searchController = TextEditingController();
  String _editCategoryId = ''; // Danh mục đang chỉnh sửa.
  final Set<String> _deleteChecked = <String>{};

  @override
  void dispose() {
    _nameController.dispose();
    _searchController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(watchlistProvider);
    return SafeArea(
      child: Padding(
        padding: EdgeInsets.only(
          left: 16,
          right: 16,
          bottom: MediaQuery.of(context).viewInsets.bottom + 16,
        ),
        child: _manageMode
            ? _buildManageMode(state)
            : _buildEditMode(state),
      ),
    );
  }

  // ── Chế độ SỬA: tạo danh mục + thêm/xóa mã (HDSD 2.2.2–2.2.4) ──
  Widget _buildEditMode(WatchlistState state) {
    final editable = state.categories.where((c) => !c.isSystem).toList();
    // Nếu chưa chọn danh mục sửa, mặc định chọn tab đang hiển thị (nếu tùy chỉnh).
    String? editingId = _editCategoryId.isEmpty
        ? (state.selectedCategory.isSystem
            ? (editable.isNotEmpty ? editable.first.id : null)
            : state.selectedCategory.id)
        : _editCategoryId;
    final editCat = editingId == null
        ? null
        : state.categories.firstWhere(
            (c) => c.id == editingId,
            orElse: () => state.categories.first,
          );

    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        _SheetHeader(
          title: 'Quản lý danh mục',
          onManage: () => setState(() => _manageMode = true),
        ),
        const SizedBox(height: 12),
        // Tạo danh mục mới (HDSD 2.2.2).
        Row(
          children: <Widget>[
            Expanded(
              child: TextField(
                controller: _nameController,
                style: AppTypography.tabular(),
                decoration: const InputDecoration(
                  hintText: 'Tên danh mục mới…',
                  hintStyle: TextStyle(color: AppColors.textMuted),
                  enabledBorder: UnderlineInputBorder(
                    borderSide: BorderSide(color: AppColors.hairline),
                  ),
                ),
              ),
            ),
            const SizedBox(width: 8),
            ElevatedButton(
              style: ElevatedButton.styleFrom(
                backgroundColor: AppColors.primaryYellow,
                foregroundColor: AppColors.textOnPrimary,
              ),
              onPressed: () {
                final name = _nameController.text.trim();
                if (name.isEmpty) return;
                ref
                    .read(watchlistProvider.notifier)
                    .createCategory(name)
                    .then((_) {
                  if (!mounted) return;
                  _nameController.clear();
                  setState(() =>
                      _editCategoryId = ref.read(watchlistProvider).customCategories.last.id);
                });
              },
              child: const Text('Tạo'),
            ),
          ],
        ),
        const SizedBox(height: 16),
        // Chọn danh mục để chỉnh sửa.
        if (editable.isEmpty)
          const Padding(
            padding: EdgeInsets.symmetric(vertical: 8),
            child: Text(
              'Chưa có danh mục cá nhân. Tạo danh mục mới ở trên.',
              style: TextStyle(color: AppColors.textMuted, fontSize: 12),
            ),
          )
        else
          SizedBox(
            height: 40,
            child: ListView(
              scrollDirection: Axis.horizontal,
              children: [
                for (final cat in editable)
                  Padding(
                    padding: const EdgeInsets.only(right: 8),
                    child: ChoiceChip(
                      label: Text(cat.name),
                      selected: cat.id == editingId,
                      onSelected: (_) => setState(() => _editCategoryId = cat.id),
                    ),
                  ),
              ],
            ),
          ),
        const SizedBox(height: 12),
        if (editCat != null) ...[
          Text(
            'Mã trong "${editCat.name}"',
            style: AppTypography.tabular(
              fontSize: 12,
              color: AppColors.textMuted,
            ),
          ),
          const SizedBox(height: 6),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              for (final symbol in editCat.symbolCodes)
                InputChip(
                  label: Text(symbol),
                  onDeleted: () => ref
                      .read(watchlistProvider.notifier)
                      .removeSymbolFromCategory(editCat.id, symbol),
                  deleteIcon: const Icon(Icons.close, size: 16),
                  backgroundColor: AppColors.surfaceElevated,
                  labelStyle: AppTypography.tabular(fontSize: 12),
                  deleteIconColor: AppColors.textMuted,
                ),
            ],
          ),
          const SizedBox(height: 16),
          // Thêm mã — ô tìm kiếm lọc catalog (HDSD 2.2.3).
          TextField(
            controller: _searchController,
            style: AppTypography.tabular(),
            decoration: const InputDecoration(
              hintText: 'Tìm mã hợp đồng… (VD: ĐỒNG)',
              hintStyle: TextStyle(color: AppColors.textMuted),
              prefixIcon: Icon(Icons.search, color: AppColors.textMuted),
              enabledBorder: UnderlineInputBorder(
                borderSide: BorderSide(color: AppColors.hairline),
              ),
            ),
            onChanged: (_) => setState(() {}),
          ),
          const SizedBox(height: 8),
          _buildSearchResults(state, editCat),
        ],
        const SizedBox(height: 8),
        Row(
          mainAxisAlignment: MainAxisAlignment.end,
          children: <Widget>[
            TextButton(
              onPressed: () => Navigator.of(context).pop(),
              child: const Text('Đóng'),
            ),
          ],
        ),
      ],
    );
  }

  Widget _buildSearchResults(WatchlistState state, WatchCategory editCat) {
    final query = _searchController.text.trim().toLowerCase();
    if (query.isEmpty) {
      return Container();
    }
    final matches = marketSeedRows
        .where((row) => row.data.symbol.toLowerCase().contains(query))
        .map((row) => row.data.symbol)
        .where((s) => !editCat.symbolCodes.contains(s))
        .take(6)
        .toList();
    if (matches.isEmpty) {
      return const Padding(
        padding: EdgeInsets.symmetric(vertical: 8),
        child: Text(
          'Không tìm thấy mã nào.',
          style: TextStyle(color: AppColors.textMuted, fontSize: 12),
        ),
      );
    }
    return Column(
      children: [
        for (final symbol in matches)
          ListTile(
            dense: true,
            contentPadding: EdgeInsets.zero,
            title: Text(symbol, style: AppTypography.tabular(fontSize: 12)),
            trailing: InkWell(
              onTap: () => ref
                  .read(watchlistProvider.notifier)
                  .addSymbolToCategory(editCat.id, symbol),
              child: const Icon(Icons.add_circle_outline,
                  color: AppColors.primaryYellow, size: 22),
            ),
          ),
      ],
    );
  }

  // ── Chế độ QUẢN LÝ/XÓA: checkbox + nút xóa (HDSD 2.2.5) ──
  Widget _buildManageMode(WatchlistState state) {
    final custom = state.customCategories;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        _SheetHeader(
          title: 'Quản lý danh mục',
          onManage: () => setState(() => _manageMode = false),
        ),
        const SizedBox(height: 8),
        Row(
          children: [
            const Icon(Icons.info_outline,
                color: AppColors.textMuted, size: 16),
            const SizedBox(width: 6),
            const Expanded(
              child: Text(
                'Chỉ danh mục cá nhân mới bị xóa. Danh mục hệ thống cố định.',
                style: TextStyle(color: AppColors.textMuted, fontSize: 11),
              ),
            ),
          ],
        ),
        const SizedBox(height: 8),
        if (custom.isEmpty)
          const Padding(
            padding: EdgeInsets.symmetric(vertical: 12),
            child: Text(
              'Chưa có danh mục cá nhân.',
              style: TextStyle(color: AppColors.textMuted, fontSize: 12),
            ),
          )
        else
          for (final cat in custom)
            CheckboxListTile(
              dense: true,
              contentPadding: EdgeInsets.zero,
              title: Text(cat.name, style: AppTypography.tabular(fontSize: 13)),
              value: _deleteChecked.contains(cat.id),
              activeColor: AppColors.tradingDown,
              onChanged: (checked) => setState(() {
                if (checked == true) {
                  _deleteChecked.add(cat.id);
                } else {
                  _deleteChecked.remove(cat.id);
                }
              }),
            ),
        if (_deleteChecked.isNotEmpty)
          Align(
            alignment: Alignment.centerRight,
            child: ElevatedButton(
              style: ElevatedButton.styleFrom(
                backgroundColor: AppColors.tradingDown,
                foregroundColor: AppColors.textWhite,
              ),
              onPressed: () {
                final notifier = ref.read(watchlistProvider.notifier);
                for (final id in _deleteChecked.toList()) {
                  notifier.deleteCategory(id);
                }
                setState(_deleteChecked.clear);
              },
              child: Text('Xóa (${_deleteChecked.length})'),
            ),
          ),
        const SizedBox(height: 8),
      ],
    );
  }
}

class _SheetHeader extends StatelessWidget {
  const _SheetHeader({required this.title, required this.onManage});

  final String title;
  final VoidCallback onManage;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: <Widget>[
        Expanded(
          child: Text(
            title,
            style: AppTypography.tabular(
              fontSize: 16,
              fontWeight: FontWeight.w700,
              color: AppColors.textWhite,
            ),
          ),
        ),
        TextButton(
          onPressed: onManage,
          child: const Text('Chế độ quản lý'),
        ),
      ],
    );
  }
}