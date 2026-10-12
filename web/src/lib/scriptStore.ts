/**
 * 07-44 Task 1 — Extended store cho My Scripts (Pine + Openscript + kinds + gates).
 * Mo rong tu pineStore.ts: giu key storage cu (fcom_pine_scripts) — khong mat du lieu user.
 * Script cu mac dinh: lang=pine, kind=indicator, engine=vela.
 */

export type ScriptLang = 'pine' | 'oscript';
export type ScriptKind = 'indicator' | 'strategy' | 'library';
export type EngineKind = 'vela' | 'openalgo';

export interface SavedScript {
  id: string;
  name: string;
  source: string;
  lang: ScriptLang;
  kind: ScriptKind;
  engine: EngineKind;
  updatedAt: number;
}

const PINE_KEY = 'fcom_pine_scripts';
const FAV_KEY = 'fcom_indicator_favs';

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
    /* storage khoa — giu state memory o caller */
  }
}

function validScript(x: unknown): x is SavedScript {
  if (typeof x !== 'object' || x === null) return false;
  const s = x as Record<string, unknown>;
  return typeof s.id === 'string' &&
    typeof s.name === 'string' &&
    typeof s.source === 'string' &&
    typeof s.lang === 'string' &&
    typeof s.kind === 'string' &&
    typeof s.engine === 'string' &&
    typeof s.updatedAt === 'number';
}

/** Load & migrate old pine scripts (add default lang/kind/engine). */
function loadRawScripts(): SavedScript[] {
  const v = read<unknown>(PINE_KEY, []);
  if (!Array.isArray(v)) return [];
  return v.map((item) => {
    if (validScript(item)) return item;
    // Old format: { id, name, source, updatedAt }
    const old = item as Record<string, unknown>;
    if (typeof old.id === 'string' && typeof old.name === 'string' && typeof old.source === 'string' && typeof old.updatedAt === 'number') {
      return {
        id: old.id,
        name: old.name,
        source: old.source,
        lang: 'pine',
        kind: 'indicator',
        engine: 'vela',
        updatedAt: old.updatedAt,
      };
    }
    return null;
  }).filter((x): x is SavedScript => x !== null);
}

/** Fav key: `tech:<IndicatorId>` hoặc `pine:<scriptId>` hoặc `oscript:<scriptId>`. */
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

export function loadScripts(): SavedScript[] {
  return loadRawScripts();
}

/** Luu theo ten (trung ten thi ghi de script cu, giu id cu de fav khong gay). */
export function saveScript(name: string, source: string, lang: ScriptLang = 'pine', kind: ScriptKind = 'indicator', engine: EngineKind = 'vela'): SavedScript[] {
  const cur = loadScripts();
  const clean = name.trim();
  if (!clean || !source.trim()) return cur;
  const prev = cur.find((s) => s.name === clean);
  const next = prev
    ? cur.map((s) => (s.name === clean ? { ...s, source, lang, kind, engine, updatedAt: Date.now() } : s))
    : [...cur, { id: `${lang}-${Date.now()}`, name: clean, source, lang, kind, engine, updatedAt: Date.now() }];
  write(PINE_KEY, next);
  return next;
}

export function removeScript(id: string): SavedScript[] {
  const next = loadScripts().filter((s) => s.id !== id);
  write(PINE_KEY, next);
  return next;
}

/** Gates: Strategy/Library/Built-in OFF + GATE_NOTE ly do. */
export const SUPPORTS = {
  pineIndicator: true,
  oscriptIndicator: true,
  pineStrategy: false,
  oscriptStrategy: false,
  library: false,
  builtinPack: false,
} as const;

export type SupportKey = keyof typeof SUPPORTS;

export const GATE_NOTE: Record<SupportKey, string> = {
  pineIndicator: '',
  oscriptIndicator: '',
  pineStrategy: 'Strategy chua dat parity (07-38/07-42) — engine khong ho tro chay order/simulate.',
  oscriptStrategy: 'Strategy chua dat parity (07-38/07-42) — engine khong ho tro chay order/simulate.',
  library: 'Library: PineTS chua ho tro import (#375) — khong the compile script co `import`.',
  builtinPack: 'Built-in pack: chua nguon license sach — khong phat hanh bundle chi bao.',
};

/** Tra ve engine mac dinh cua kind/lang (neu kind/engine OFF thi fallback ve indicator). */
export function defaultEngineFor(lang: ScriptLang, kind: ScriptKind): EngineKind {
  if (kind === 'indicator') return lang === 'pine' ? 'vela' : 'openalgo';
  return lang === 'pine' ? 'vela' : 'openalgo'; // strategy/library gated — fallback
}

/** Kiem tra xem (lang, kind) co duoc ho tro khong. */
export function isSupported(lang: ScriptLang, kind: ScriptKind): boolean {
  const key = `${lang}${kind.charAt(0).toUpperCase() + kind.slice(1)}` as SupportKey;
  return SUPPORTS[key] === true;
}