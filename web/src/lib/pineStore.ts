/**
 * 07-43 — Local stores cho dialog chỉ báo (favorites + Pine scripts của user).
 * Pure helpers qua localStorage, try/catch khi storage khóa. Không mạng, không backend.
 */

export interface SavedPineScript {
  id: string;
  name: string;
  source: string;
  updatedAt: number;
}

const FAV_KEY = 'fcom_indicator_favs';
const PINE_KEY = 'fcom_pine_scripts';

function read<T>(key: string, fallback: T): T {
  try {
    const raw = localStorage.getItem(key);
    if (!raw) return fallback;
    return JSON.parse(raw) as T;
  } catch {
    return fallback;
  }
}

function write(key: string, value: unknown): void {
  try {
    localStorage.setItem(key, JSON.stringify(value));
  } catch {
    /* storage khóa — giữ state memory ở caller */
  }
}

/** Fav key: `tech:<IndicatorId>` hoặc `pine:<scriptId>`. */
export function loadFavs(): string[] {
  const v = read<unknown>(FAV_KEY, []);
  return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string') : [];
}

export function toggleFav(key: string): string[] {
  const cur = loadFavs();
  const next = cur.includes(key) ? cur.filter((k) => k !== key) : [...cur, key];
  write(FAV_KEY, next);
  return next;
}

function validScript(x: unknown): x is SavedPineScript {
  if (typeof x !== 'object' || x === null) return false;
  const s = x as Record<string, unknown>;
  return typeof s.id === 'string' && typeof s.name === 'string' && typeof s.source === 'string' && typeof s.updatedAt === 'number';
}

export function loadScripts(): SavedPineScript[] {
  const v = read<unknown>(PINE_KEY, []);
  return Array.isArray(v) ? v.filter(validScript) : [];
}

/** Lưu theo tên (trùng tên thì ghi đè script cũ, giữ id cũ để fav không gãy). */
export function saveScript(name: string, source: string): SavedPineScript[] {
  const cur = loadScripts();
  const clean = name.trim();
  if (!clean || !source.trim()) return cur;
  const prev = cur.find((s) => s.name === clean);
  const next = prev
    ? cur.map((s) => (s.name === clean ? { ...s, source, updatedAt: Date.now() } : s))
    : [...cur, { id: `pine-${Date.now()}`, name: clean, source, updatedAt: Date.now() }];
  write(PINE_KEY, next);
  return next;
}

export function removeScript(id: string): SavedPineScript[] {
  const next = loadScripts().filter((s) => s.id !== id);
  write(PINE_KEY, next);
  return next;
}
