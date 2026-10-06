/**
 * 07-10-FIX F3 — Danh mục Bảng giá của người dùng (guide §3.1 a/b/c).
 *
 * Lưu trong `localStorage` theo thiết bị (khoá `fcom.watchlists.v1`).
 * Mọi hàm đều thuần: đọc mảng hiện tại → áp thay đổi → ghi lại → trả mảng mới,
 * để component chỉ cần `setWatchlists(addGroup(...))`.
 */

/** Một danh mục do người dùng tạo: tên tuỳ ý + danh sách mã. */
export interface Watchlist {
  id: string;
  name: string;
  symbols: string[];
}

const STORAGE_KEY = 'fcom.watchlists.v1';

/** Đọc danh sách danh mục. Chưa có gì ⇒ mảng rỗng (component hiện toàn bộ).
 *
 *  ponytail: dữ liệu CHỈ cục bộ thiết bị (localStorage), không đồng bộ giữa các
 *  thiết bị và chưa có API. Khi có endpoint danh mục phía server thì thay toàn bộ
 *  file này bằng client gọi API — chữ ký các hàm giữ nguyên để component không
 *  phải sửa (load/addGroup/renameGroup/deleteGroup/addSymbol/removeSymbol). */
export function load(): Watchlist[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw) as Watchlist[];
    if (!Array.isArray(parsed)) return [];
    // Lọc bản ghi hỏng thay vì vỡ cả màn hình.
    return parsed.filter(
      (w) => w && typeof w.id === 'string' && typeof w.name === 'string' && Array.isArray(w.symbols)
    );
  } catch {
    return [];
  }
}

function save(list: Watchlist[]): Watchlist[] {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(list));
  } catch {
    /* storage đầy/khoá — giữ trong memory, mất khi tải lại (đã ghi chú ở load) */
  }
  return list;
}

/** Tạo danh mục mới (tên rỗng ⇒ không tạo). Trả mảng mới. */
export function addGroup(name: string): Watchlist[] {
  const clean = name.trim();
  if (clean === '') return load();
  const list = load();
  const item: Watchlist = {
    id: `wl-${Date.now()}`,
    name: clean,
    symbols: [],
  };
  return save([...list, item]);
}

/** Đổi tên danh mục (tên rỗng ⇒ giữ nguyên). */
export function renameGroup(id: string, name: string): Watchlist[] {
  const clean = name.trim();
  if (clean === '') return load();
  return save(load().map((w) => (w.id === id ? { ...w, name: clean } : w)));
}

/** Xoá danh mục. Component gọi xong PHẢI chuyển khỏi id đã xoá
 *  (về danh mục còn lại hoặc về xem tất cả) — không để selected trỏ rác. */
export function deleteGroup(id: string): Watchlist[] {
  return save(load().filter((w) => w.id !== id));
}

/** Thêm mã vào danh mục. Đã có ⇒ no-op (không nhân bản). */
export function addSymbol(groupId: string, symbol: string): Watchlist[] {
  const code = symbol.trim();
  if (code === '') return load();
  return save(
    load().map((w) =>
      w.id === groupId && !w.symbols.includes(code)
        ? { ...w, symbols: [...w.symbols, code] }
        : w
    )
  );
}

/** Gỡ mã khỏi danh mục. */
export function removeSymbol(groupId: string, symbol: string): Watchlist[] {
  return save(
    load().map((w) =>
      w.id === groupId ? { ...w, symbols: w.symbols.filter((s) => s !== symbol) } : w
    )
  );
}
