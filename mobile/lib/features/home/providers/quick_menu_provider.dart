import 'dart:convert';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../models/quick_menu_item.dart';

/// Ràng buộc Quick Menu & key lưu trữ (HDSD 2.1.2, AC-2).
abstract final class QuickMenuLimits {
  static const int minItems = 3;
  static const int maxItems = 7;
  static const String storageKey = 'home.quick_menu.items';
}

/// Trạng thái Quick Menu: danh sách đang hiển thị + cờ ràng buộc cho UI.
///
/// Không dùng `List<QuickMenuItem>` trần làm state vì UI cần biết khi nào
/// disable nút thêm/xoá (AC-2 "chặn cứng").
class QuickMenuState {
  const QuickMenuState({required this.items, this.errorMessage});

  final List<QuickMenuItem> items;
  final String? errorMessage;

  /// Không thể thêm khi đã đủ 7 (HDSD 2.1.2).
  bool get canAdd => items.length < QuickMenuLimits.maxItems;

  /// Không thể xoá khi chỉ còn 3 (HDSD 2.1.2).
  bool get canRemove => items.length > QuickMenuLimits.minItems;
}

final quickMenuProvider =
    StateNotifierProvider<QuickMenuNotifier, QuickMenuState>((ref) {
  return QuickMenuNotifier();
});

class QuickMenuNotifier extends StateNotifier<QuickMenuState> {
  QuickMenuNotifier()
      : super(const QuickMenuState(items: QuickMenuCatalog.defaultSelected)) {
    // Nạp nội dung cá nhân hóa trước đó (nếu có) — UI mặc định không bị chặn.
    restore();
  }

  /// Đọc danh sách từ `shared_preferences`; dữ liệu thiếu/hỏng → giữ mặc định.
  Future<void> restore() async {
    final prefs = await SharedPreferences.getInstance();
    final raw = prefs.getString(QuickMenuLimits.storageKey);
    if (raw == null) return; // Lần đầu dùng → giữ 4 mặc định.
    try {
      final ids = (jsonDecode(raw) as List<dynamic>).cast<String>();
      final items = <QuickMenuItem>[];
      for (final id in ids) {
        final item = QuickMenuCatalog.byId(id);
        if (item != null && !items.any((e) => e.id == id)) items.add(item);
      }
      if (items.length < QuickMenuLimits.minItems) return; // Dữ liệu hỏng.
      state = QuickMenuState(items: items);
    } catch (_) {
      // JSON không hợp lệ → giữ mặc định, không làm crash app.
    }
  }

  /// Thêm chức năng — chặn cứng khi đủ 7 hoặc id ngoài pool/trùng (AC-2).
  Future<void> add(String id) async {
    if (!state.canAdd) return;
    final item = QuickMenuCatalog.byId(id);
    if (item == null || state.items.any((e) => e.id == id)) return;
    state = QuickMenuState(items: <QuickMenuItem>[...state.items, item]);
    await _persist();
  }

  /// Xoá chức năng — chặn cứng khi còn đúng 3 (AC-2).
  Future<void> remove(String id) async {
    if (!state.canRemove) return;
    state = QuickMenuState(items: state.items.where((e) => e.id != id).toList());
    await _persist();
  }

  /// Sắp xếp lại thứ tự theo ReorderableListView semantics: khi `newIndex >
  /// oldIndex` thì trừ 1 vì phần tử đã bị gỡ khỏi list trước khi chèn lại.
  Future<void> move(int oldIndex, int newIndex) async {
    if (oldIndex < 0 ||
        oldIndex >= state.items.length ||
        newIndex < 0 ||
        newIndex >= state.items.length) {
      return;
    }
    final items = List<QuickMenuItem>.of(state.items);
    final item = items.removeAt(oldIndex);
    items.insert(newIndex > oldIndex ? newIndex - 1 : newIndex, item);
    state = QuickMenuState(items: items);
    await _persist();
  }

  /// Ghi JSON list `id` — không giữ id đã xoá (AC-2 "Hoàn tất").
  Future<void> _persist() async {
    final prefs = await SharedPreferences.getInstance();
    final ids = state.items.map((e) => e.id).toList();
    await prefs.setString(QuickMenuLimits.storageKey, jsonEncode(ids));
  }
}