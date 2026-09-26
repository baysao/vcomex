import 'dart:async';
import 'dart:convert';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../../core/models/market_data.dart';
import '../../../core/models/market_tick.dart';
import '../../../core/network/websocket_client.dart';
import '../../home/data/seed_market_data.dart';

/// Key lưu trữ danh mục tùy chỉnh (chỉ custom, không gồm hệ thống).
abstract final class WatchlistLimits {
  static const String storageKey = 'watchlist.categories';

  /// Mã nắm giữ seed (HDSD 2.2.1 — mặc định hiện tab Danh mục nắm giữ).
  static const List<String> heldSymbols = ['KHOAI TAY_LS218', 'ĐỒNG_LS220'];
}

/// Một danh mục trong Bảng giá (HDSD 2.2).
class WatchCategory {
  const WatchCategory({
    required this.id,
    required this.name,
    required this.isSystem,
    required this.symbolCodes,
  });

  final String id;
  final String name;

  /// `true` = hệ thống (nắm giữ/Tổng hợp/4 nhóm MXV) — không xóa/sửa.
  final bool isSystem;

  /// Danh sách mã hợp đồng trong danh mục.
  final List<String> symbolCodes;
}

/// Trạng thái Bảng giá: snapshot giá realtime + danh mục + tab đang chọn.
class WatchlistState {
  const WatchlistState({
    required this.snapshot,
    required this.categories,
    required this.selectedCategoryId,
    this.errorMessage,
  });

  /// Giá mới nhất theo symbol — khởi tạo từ `marketSeedRows` (Bid/Ask seed),
  /// merge liên tục từ tick stream (lastPrice/changePercent/volume realtime).
  final Map<String, MarketData> snapshot;

  /// Danh mục: hệ thống + tùy chỉnh.
  final List<WatchCategory> categories;

  /// Danh mục đang hiển thị.
  final String selectedCategoryId;

  final String? errorMessage;

  /// Danh mục hệ thống mặc định khi vào Bảng giá (HDSD 2.2.1: nắm giữ).
  WatchCategory get selectedCategory =>
      categories.firstWhere(
        (c) => c.id == selectedCategoryId,
        orElse: () => categories.first,
      );

  /// Các dòng giá của tab đang chọn, giữ thứ tự catalog.
  List<MarketData> get selectedRows =>
      selectedCategory.symbolCodes
          .map((s) => snapshot[s])
          .whereType<MarketData>()
          .toList();

  /// Toàn bộ mã trong catalog — dùng cho tìm kiếm/Thêm mã (HDSD 2.2.3).
  List<String> get catalogSymbols => snapshot.keys.toList();

  /// Danh mục tùy chỉnh (không phải hệ thống) — để persist.
  List<WatchCategory> get customCategories =>
      categories.where((c) => !c.isSystem).toList();
}

final watchlistProvider =
    StateNotifierProvider<WatchlistNotifier, WatchlistState>((ref) {
  return WatchlistNotifier(ref);
});

/// Seam realtime — override trong test bằng StreamController, không cần mạng.
final watchlistStreamProvider = StreamProvider<MarketTick>((ref) {
  final client = WebSocketClient(url: 'wss://ws-market.fcomtrading.vn/ws/v1');
  final channels = [
    for (final row in marketSeedRows) 'ticker@${row.data.symbol}',
  ];
  // Ghi danh sách kênh trước (re-subscribe khi reconnect — TC_MKT_004),
  // rồi connect: sau khi socket sẵn sàng sẽ tự gửi SUBSCRIBE (API §8.2).
  unawaited(client.subscribe(channels));
  unawaited(client.connect());
  ref.onDispose(client.close);
  return client.tickerStream;
});

class WatchlistNotifier extends StateNotifier<WatchlistState> {
  WatchlistNotifier(this._ref) : super(_buildInitialState()) {
    // Merge tick realtime vào snapshot (lastPrice/changePercent/volume),
    // Bid/Ask giữ seed (kênh depth@ thuộc 08-05).
    _ref.listen<AsyncValue<MarketTick>>(watchlistStreamProvider, (_, next) {
      final tick = next.valueOrNull;
      if (tick == null) return;
      _mergeTick(tick);
    });
    restore();
  }

  final Ref _ref;

  /// Dựng state ban đầu: snapshot từ seed + danh mục hệ thống.
  static WatchlistState _buildInitialState() {
    final snapshot = <String, MarketData>{
      for (final row in marketSeedRows) row.data.symbol: row.data,
    };
    return WatchlistState(
      snapshot: snapshot,
      categories: _systemCategories(),
      // HDSD 2.2.1: mặc định tab Danh mục nắm giữ (nếu có mã nắm giữ seed),
      // ngược lại tab Tổng hợp.
      selectedCategoryId: WatchlistLimits.heldSymbols
              .any(snapshot.containsKey)
          ? 'danh-muc-nam-giu'
          : 'tong-hop',
    );
  }

  /// Danh mục hệ thống cố định (HDSD 2.2.1 + 2.2.7–2.2.11).
  static List<WatchCategory> _systemCategories() {
    final all = marketSeedRows.map((r) => r.data.symbol).toList();
    return <WatchCategory>[
      WatchCategory(
        id: 'danh-muc-nam-giu',
        name: 'Danh mục nắm giữ',
        isSystem: true,
        symbolCodes: WatchlistLimits.heldSymbols
            .where(all.contains)
            .toList(),
      ),
      WatchCategory(
        id: 'tong-hop',
        name: 'Tổng hợp',
        isSystem: true,
        symbolCodes: all,
      ),
      for (final group in CommodityGroup.values)
        WatchCategory(
          id: 'nhom-${group.name}',
          name: group.label,
          isSystem: true,
          symbolCodes: marketSeedRows
              .where((r) => r.group == group)
              .map((r) => r.data.symbol)
              .toList(),
        ),
    ];
  }

  /// Khôi phục danh mục tùy chỉnh từ `shared_preferences`; hỏng/thiếu → mặc định.
  Future<void> restore() async {
    final prefs = await SharedPreferences.getInstance();
    final raw = prefs.getString(WatchlistLimits.storageKey);
    if (raw == null) return;
    try {
      final items = (jsonDecode(raw) as List<dynamic>).cast<Map<String, dynamic>>();
      final restored = <WatchCategory>[];
      for (final item in items) {
        final id = item['id'] as String?;
        final name = item['name'] as String?;
        final codesRaw = item['symbolCodes'] as List<dynamic>?;
        if (id == null || name == null || name.isEmpty || codesRaw == null) {
          continue; // Bản ghi hỏng → bỏ qua.
        }
        final codes = codesRaw.cast<String>()
            .where((s) => state.snapshot.containsKey(s))
            .toList();
        restored.add(WatchCategory(
          id: id,
          name: name,
          isSystem: false,
          symbolCodes: codes,
        ));
      }
      if (restored.isEmpty) return;
      state = WatchlistState(
        snapshot: state.snapshot,
        categories: <WatchCategory>[..._systemCategories(), ...restored],
        selectedCategoryId: state.selectedCategoryId,
      );
    } catch (_) {
      // JSON không hợp lệ → giữ mặc định, không crash.
    }
  }

  /// Merge một tick vào snapshot (chỉ đổi các trường kênh ticker có).
  void _mergeTick(MarketTick tick) {
    final current = state.snapshot[tick.symbol];
    if (current == null) {
      // Tick của mã ngoài catalog — bỏ qua (không thêm bừa).
      return;
    }
    state = WatchlistState(
      snapshot: <String, MarketData>{
        ...state.snapshot,
        tick.symbol: MarketData(
          symbol: current.symbol,
          lastPrice: tick.lastPrice,
          changePercent: tick.changePercent,
          bidPrice: current.bidPrice, // Bid/Ask seed — depth@ thuộc 08-05.
          askPrice: current.askPrice,
          volume: tick.volume,
        ),
      },
      categories: state.categories,
      selectedCategoryId: state.selectedCategoryId,
    );
  }

  /// Tạo danh mục tùy chỉnh (HDSD 2.2.2) — tên không rỗng/trùng id.
  Future<void> createCategory(String name) async {
    final trimmed = name.trim();
    if (trimmed.isEmpty) return;
    final id = 'custom-${DateTime.now().microsecondsSinceEpoch}';
    if (state.categories.any((c) => c.name == trimmed)) return;
    final category = WatchCategory(
      id: id,
      name: trimmed,
      isSystem: false,
      symbolCodes: const <String>[],
    );
    state = WatchlistState(
      snapshot: state.snapshot,
      categories: <WatchCategory>[...state.categories, category],
      selectedCategoryId: id,
    );
    await _persist();
  }

  /// Thêm mã vào danh mục (HDSD 2.2.3) — chỉ mã có trong catalog, tránh trùng.
  Future<void> addSymbolToCategory(String categoryId, String symbol) async {
    if (!state.snapshot.containsKey(symbol)) return;
    final cat = state.categories.firstWhere((c) => c.id == categoryId);
    if (cat.symbolCodes.contains(symbol)) return;
    final updated = _replaceCategory(cat, <String>[...cat.symbolCodes, symbol]);
    state = WatchlistState(
      snapshot: state.snapshot,
      categories: updated,
      selectedCategoryId: state.selectedCategoryId,
    );
    await _persist();
  }

  /// Xóa mã khỏi danh mục (HDSD 2.2.4).
  Future<void> removeSymbolFromCategory(String categoryId, String symbol) async {
    final cat = state.categories.firstWhere((c) => c.id == categoryId);
    if (!cat.symbolCodes.contains(symbol)) return;
    final updated = _replaceCategory(
      cat,
      cat.symbolCodes.where((s) => s != symbol).toList(),
    );
    state = WatchlistState(
      snapshot: state.snapshot,
      categories: updated,
      selectedCategoryId: state.selectedCategoryId,
    );
    await _persist();
  }

  /// Xóa danh mục (HDSD 2.2.5) — danh mục hệ thống bị chặn; nếu xóa tab
  /// đang chọn → quay về tab mặc định.
  Future<void> deleteCategory(String categoryId) async {
    final cat = state.categories.firstWhere((c) => c.id == categoryId);
    if (cat.isSystem) return;
    final remaining = state.categories.where((c) => c.id != categoryId).toList();
    if (remaining.length == state.categories.length) return;
    final selected = state.selectedCategoryId == categoryId
        ? remaining.first.id
        : state.selectedCategoryId;
    state = WatchlistState(
      snapshot: state.snapshot,
      categories: remaining,
      selectedCategoryId: selected,
    );
    await _persist();
  }

  /// Chọn tab danh mục để hiển thị.
  void selectCategory(String categoryId) {
    if (!state.categories.any((c) => c.id == categoryId)) return;
    state = WatchlistState(
      snapshot: state.snapshot,
      categories: state.categories,
      selectedCategoryId: categoryId,
    );
  }

  /// Cập nhật danh mục nắm giữ (vị thế thật thuộc 08-06; seed mặc định 2 mã).
  void setHeldSymbols(List<String> symbols) {
    final heldId = 'danh-muc-nam-giu';
    final held = state.categories.firstWhere((c) => c.id == heldId);
    final valid = symbols.where(state.snapshot.containsKey).toList();
    final updated = state.categories
        .map((c) => c.id == heldId
            ? WatchCategory(
                id: held.id,
                name: held.name,
                isSystem: true,
                symbolCodes: valid,
              )
            : c)
        .toList();
    state = WatchlistState(
      snapshot: state.snapshot,
      categories: updated,
      selectedCategoryId: state.selectedCategoryId,
    );
  }

  List<WatchCategory> _replaceCategory(WatchCategory old, List<String> codes) {
    return state.categories
        .map((c) =>
            c.id == old.id
                ? WatchCategory(
                    id: old.id,
                    name: old.name,
                    isSystem: old.isSystem,
                    symbolCodes: codes,
                  )
                : c)
        .toList();
  }

  /// Ghi JSON danh mục tùy chỉnh (không gồm hệ thống).
  Future<void> _persist() async {
    final prefs = await SharedPreferences.getInstance();
    final payload = state.customCategories
        .map((c) => <String, dynamic>{
              'id': c.id,
              'name': c.name,
              'symbolCodes': c.symbolCodes,
            })
        .toList();
    await prefs.setString(WatchlistLimits.storageKey, jsonEncode(payload));
  }
}