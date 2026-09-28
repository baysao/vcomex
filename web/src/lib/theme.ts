/**
 * Theme switch — FDS v2.0 §3.1/§3.2 (Phase 07-01 compliance).
 *
 * - Mặc định `dark` toàn app; trading workspace giữ dark (§3.1 bắt buộc).
 * - Light (`[data-theme="light"]`, token §3.2) mở cho backoffice/transactional.
 * - Persisted vào localStorage key `fcom-theme`; đọc sớm để tránh flash.
 */

export type AppTheme = 'dark' | 'light';

const STORAGE_KEY = 'fcom-theme';

export function getStoredTheme(): AppTheme {
  if (typeof window === 'undefined') return 'dark';
  try {
    return window.localStorage.getItem(STORAGE_KEY) === 'light' ? 'light' : 'dark';
  } catch {
    return 'dark';
  }
}

export function applyTheme(theme: AppTheme): void {
  if (typeof document === 'undefined') return;
  const root = document.documentElement;
  if (theme === 'light') {
    root.setAttribute('data-theme', 'light');
    root.classList.add('light-mode');
  } else {
    root.removeAttribute('data-theme');
    root.classList.remove('light-mode');
  }
  try {
    window.localStorage.setItem(STORAGE_KEY, theme);
  } catch {
    /* storage không khả dụng (SSR/private mode) — giữ theme memory */
  }
}

/** Gọi 1 lần ở client root để áp theme đã lưu trước first paint. */
export function initTheme(): AppTheme {
  const theme = getStoredTheme();
  applyTheme(theme);
  return theme;
}
