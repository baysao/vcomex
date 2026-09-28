'use client';

/**
 * Đồng bộ highlight nav cho mục menu có query (?tab=, ?action=, ...).
 *
 * VÌ SAO CẦN: Next.js App Router không re-render layout subtree khi điều
 * hướng cùng-pathname-khác-query, nên hook (useSearchParams) trong sidebar
 * không bao giờ chạy lại — URL đổi mà mục sáng đứng yên (09-07 UAT-008).
 * Event này do các trang query bắn ra (chúng re-render đáng tin cậy).
 *
 * QUY ƯỚC: trang nào thêm mục nav có query phải gọi `notifyNav()` trong
 * effect theo query của nó. Hiện tại: risk/margin-violations (?tab=),
 * operations/system-status (?action=).
 */

type NavListener = () => void;

const listeners = new Set<NavListener>();

export function notifyNav(): void {
  listeners.forEach((fn) => fn());
}

export function subscribeNav(fn: NavListener): () => void {
  listeners.add(fn);
  return () => {
    listeners.delete(fn);
  };
}
