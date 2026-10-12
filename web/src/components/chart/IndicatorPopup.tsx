'use client';

import React, { useEffect, useState } from 'react';
import {
  IndicatorId,
  IndicatorSpec,
  IndicatorSource,
  MAIN_INDICATORS,
  SUB_INDICATORS,
  INDICATOR_DEFS,
  LINE_COLORS,
  defaultSpecs,
} from '@/lib/chartEngine';
import { loadFavs, toggleFav, loadScripts, removeScript, SavedScript, GATE_NOTE, ScriptLang } from '@/lib/scriptStore';
import { TrendingUp, BarChart3, Star, User, Users, ShoppingBag, Store, CandlestickChart, Bookmark, Flame, Code2, Trash2, type LucideIcon } from 'lucide-react';

interface IndicatorPopupProps {
  open: boolean;
  specs: IndicatorSpec[];
  onSave: (specs: IndicatorSpec[]) => void;
  onClose: () => void;
  /** 07-44-FIX3: mở editor cạnh chart ở fullscreen split. */
  onOpenCode?: (s: SavedScript) => void;
  /** Click tên script = add to chart (đúng engine tự chuyển). */
  onApplyScript?: (s: SavedScript) => void;
  /** 07-44-FIX13: Create từ chooser → split fullscreen (thay editor dialog). */
  onCreateSplit?: (lang: ScriptLang) => void;
  isVela?: boolean;
}

type Section =
  | 'favorites' | 'myscripts' | 'invite' | 'purchased'
  | 'technicals' | 'fundamentals'
  | 'editors' | 'top' | 'trending' | 'marketplace';
type TopTab = 'indicators' | 'strategies' | 'profiles' | 'patterns' | 'options';

const SIDEBAR: { group: string; items: { id: Section; label: string }[] }[] = [
  { group: 'Personal', items: [
    { id: 'favorites', label: 'Favorites' },
    { id: 'myscripts', label: 'My scripts' },
    { id: 'invite', label: 'Invite-only' },
    { id: 'purchased', label: 'Purchased' },
  ] },
  { group: 'Built-in', items: [
    { id: 'technicals', label: 'Technicals' },
    { id: 'fundamentals', label: 'Fundamentals' },
  ] },
  { group: 'Community', items: [
    { id: 'editors', label: "Editors' picks" },
    { id: 'top', label: 'Top' },
    { id: 'trending', label: 'Trending' },
    { id: 'marketplace', label: 'Marketplace' },
  ] },
];

const TOP_TABS: { id: TopTab; label: string }[] = [
  { id: 'indicators', label: 'Indicators' },
  { id: 'strategies', label: 'Strategies' },
  { id: 'profiles', label: 'Profiles' },
  { id: 'patterns', label: 'Patterns' },
  { id: 'options', label: 'Options' },
];

/** Empty-state trung thực: mục chưa có nguồn thì nói rõ, không bịa entry. */
const EMPTY_NOTE: Record<Section, string> = {
  favorites: 'Chưa có mục yêu thích — bấm ☆ ở Technicals hoặc My scripts để ghim.',
  myscripts: 'Chưa lưu script nào — soạn Pine ở panel Vela rồi bấm Lưu.',
  invite: 'Chưa kết nối nguồn script mời riêng — liên hệ quản trị khi được cấp quyền.',
  purchased: 'Chưa có gói đã mua nào trên tài khoản này.',
  technicals: '',
  fundamentals: 'Hợp đồng tương lai không có chỉ số cơ bản kiểu cổ phiếu — mục này để trống.',
  editors: 'Cần feed thư viện cộng đồng — chưa có nguồn nên không hiển thị dữ liệu mẫu.',
  top: 'Cần feed thư viện cộng đồng — chưa có nguồn nên không hiển thị dữ liệu mẫu.',
  trending: 'Cần feed thư viện cộng đồng — chưa có nguồn nên không hiển thị dữ liệu mẫu.',
  marketplace: 'Cần feed thư viện cộng đồng — chưa có nguồn nên không hiển thị dữ liệu mẫu.',
};

const SOURCE_LABELS: Record<IndicatorSource, string> = {
  close: 'Đóng',
  open: 'Mở',
  high: 'Cao',
  low: 'Thấp',
};

const PINE_RSI = `//@version=6
indicator("RSI 14", overlay=false)
plot(ta.rsi(close, 14), "RSI", color.orange)
`;

function labelOf(id: IndicatorId): string {
  return INDICATOR_DEFS.find((d) => d.id === id)?.label ?? id;
}

function linesFor(spec: IndicatorSpec | undefined, count: number, fallbackPeriod: number): IndicatorSpec['lines'] {
  const out: IndicatorSpec['lines'] = [];
  for (let i = 0; i < count; i++) {
    const prev = spec?.lines[i];
    out.push(prev ?? { enabled: false, period: fallbackPeriod, color: LINE_COLORS[i % LINE_COLORS.length], source: 'close' as IndicatorSource });
  }
  return out;
}

const ALL_TECHNICALS: IndicatorId[] = [...MAIN_INDICATORS, ...SUB_INDICATORS];

// 07-44-FIX: icon sidebar menu cấp 1 (kiểu TV — ảnh mẫu user).
// KHÔNG icon ở dòng chỉ báo (community tạo, không có icon).
const SECTION_ICON: Record<Section, LucideIcon> = {
  favorites: Star,
  myscripts: User,
  invite: Users,
  purchased: ShoppingBag,
  technicals: CandlestickChart,
  fundamentals: BarChart3,
  editors: Bookmark,
  top: TrendingUp,
  trending: Flame,
  marketplace: Store,
};

/**
 * 07-43 — Dialog chỉ báo kiểu TradingView (ảnh mẫu user): title + search + sidebar
 * Personal/Built-in/Community + pills Indicators/... Editors 7 chỉ báo transplant
 * từ popup Binance cũ (draft Đặt lại/Lưu lại giữ nguyên contract với page).
 */
export const IndicatorPopup: React.FC<IndicatorPopupProps> = ({ open, specs, onSave, onClose, onOpenCode, onCreateSplit, onApplyScript, isVela }) => {
  const [section, setSection] = useState<Section>('technicals');
  const [topTab, setTopTab] = useState<TopTab>('indicators');
  const [query, setQuery] = useState('');
  const [selected, setSelected] = useState<IndicatorId>('sma');
  const [draft, setDraft] = useState<IndicatorSpec[]>(specs);
  const [favs, setFavs] = useState<string[]>([]);
  const [scripts, setScripts] = useState<SavedScript[]>([]);

  // 07-44: My Scripts chooser + filters (editor dialog đã xóa — soạn qua split).
  const [showChooser, setShowChooser] = useState(false);
  // 07-44-FIX12: dropdown Create ở toolbar (2 lựa chọn, tái dùng renderChooser).
  const [createOpen, setCreateOpen] = useState(false);

  // 07-44: Editor settings + filters
  const [kindFilter, setKindFilter] = useState<'all' | 'indicator' | 'strategy' | 'library'>('all');
  const [engineFilter, setEngineFilter] = useState<'all' | 'vela' | 'openalgo'>('all');
  // 07-44-FIX3: hover row mới hiện actions (inline style không làm được :hover)
  const [hoverId, setHoverId] = useState<string | null>(null);

  useEffect(() => {
    if (open) {
      setDraft(specs.map((s) => ({ ...s, lines: s.lines.map((l) => ({ ...l })) })));
      setSection('technicals');
      setTopTab('indicators');
      setQuery('');
      setSelected('sma');
      setFavs(loadFavs());
      setScripts(loadScripts());
      // Reset chooser state
      setShowChooser(false);
      setCreateOpen(false);
    }
  }, [open]); // eslint-disable-line react-hooks/exhaustive-deps

  if (!open) return null;

  const get = (id: IndicatorId): IndicatorSpec | undefined => draft.find((s) => s.id === id);
  const lineCount = (id: IndicatorId): number =>
    id === 'sma' || id === 'ema' || id === 'wma' ? 3 : 1;
  const fallbackPeriod = (id: IndicatorId): number => (id === 'rsi' ? 14 : 20);

  const patchLine = (id: IndicatorId, idx: number, patch: Partial<IndicatorSpec['lines'][number]>) => {
    setDraft((prev) => {
      const next = prev.map((s) => (s.id === id ? { ...s, lines: s.lines.map((l, i) => (i === idx ? { ...l, ...patch } : l)) } : s));
      if (!next.some((s) => s.id === id)) {
        next.push({ id, lines: linesFor(undefined, lineCount(id), fallbackPeriod(id)).map((l, i) => (i === idx ? { ...l, ...patch } : l)) });
      }
      return next;
    });
  };

  const toggleAll = (id: IndicatorId, on: boolean) => {
    setDraft((prev) => {
      const cur = prev.find((s) => s.id === id);
      const lines = linesFor(cur, lineCount(id), fallbackPeriod(id)).map((l) => ({ ...l, enabled: on }));
      const next = prev.filter((s) => s.id !== id);
      next.push(id === 'bollinger' ? { id, lines, stdDev: cur?.stdDev ?? 2 } : { id, lines });
      return next;
    });
  };

  const flipFav = (key: string) => setFavs(toggleFav(key));
  const delScript = (id: string) => {
    setScripts(removeScript(id));
    setFavs((prev) => {
      const next = prev.filter((k) => k !== `pine:${id}` && k !== `oscript:${id}`);
      try {
        localStorage.setItem('fcom_indicator_favs', JSON.stringify(next));
      } catch { /* storage khoa */ }
      return next;
    });
  };

  const q = query.trim().toLowerCase();
  const techList = ALL_TECHNICALS.filter((id) => !q || labelOf(id).toLowerCase().includes(q) || id.includes(q));
  const filteredScripts = scripts.filter((s) => {
    if (q && !s.name.toLowerCase().includes(q)) return false;
    if (kindFilter !== 'all' && s.kind !== kindFilter) return false;
    if (engineFilter !== 'all' && s.engine !== engineFilter) return false;
    return true;
  });
  const favTech = ALL_TECHNICALS.filter((id) => favs.includes(`tech:${id}`) && (!q || labelOf(id).toLowerCase().includes(q)));
  const favPine = scripts.filter((s) => favs.includes(`pine:${s.id}`) && (!q || s.name.toLowerCase().includes(q)));
  const favOscript = scripts.filter((s) => favs.includes(`oscript:${s.id}`) && (!q || s.name.toLowerCase().includes(q)));

  const sel = get(selected);
  const selLines = linesFor(sel, lineCount(selected), fallbackPeriod(selected));
  const anyOn = selLines.some((l) => l.enabled);

  const smallBtn: React.CSSProperties = {
    padding: '8px 0', borderRadius: 6, border: 'none', cursor: 'pointer',
    fontWeight: 700, fontSize: 13, flex: 1,
  };
  const rowStyle: React.CSSProperties = {
    display: 'flex', alignItems: 'center', gap: 8, padding: '8px 10px',
    borderRadius: 6, cursor: 'pointer', fontSize: 13,
  };
  const starBtn = (active: boolean): React.CSSProperties => ({
    background: 'none', border: 'none', cursor: 'pointer', fontSize: 15,
    color: active ? 'var(--primary, #fcd535)' : 'var(--text-muted, #707a8a)', padding: '0 2px',
  });
  const noteStyle: React.CSSProperties = { fontSize: 12, color: 'var(--text-muted, #707a8a)', padding: '16px 4px' };

  const renderTechRow = (id: IndicatorId) => {
    const on = (get(id)?.lines ?? []).some((l) => l.enabled);
    const fav = favs.includes(`tech:${id}`);
    return (
      <div key={id} onClick={() => setSelected(id)} style={{ ...rowStyle, backgroundColor: selected === id && section === 'technicals' ? 'rgba(252,213,53,0.12)' : 'transparent' }}>
        <button onClick={(e) => { e.stopPropagation(); flipFav(`tech:${id}`); }} style={starBtn(fav)} title="Ghim vào Favorites">{fav ? '★' : '☆'}</button>
        <input type="checkbox" checked={on} onChange={(e) => toggleAll(id, e.target.checked)} onClick={(e) => e.stopPropagation()} />
        <span style={{ fontWeight: 600 }}>{labelOf(id)}</span>
        <span style={{ marginLeft: 'auto', color: 'var(--text-muted, #707a8a)' }}>›</span>
      </div>
    );
  };

  const renderSidebarItem = (it: { id: Section; label: string }) => {
    const Icon = SECTION_ICON[it.id];
    return (
      <div
        key={it.id}
        onClick={() => setSection(it.id)}
        style={{ ...rowStyle, backgroundColor: section === it.id ? 'rgba(252,213,53,0.12)' : 'transparent', fontWeight: section === it.id ? 700 : 400 }}
      >
        <Icon size={15} color="var(--text-muted, #707a8a)" />
        {it.label}
      </div>
    );
  };

  // 07-44-FIX12: chooser chọn loại script dùng chung (empty-state + trên list).
  // Chỉ Pine/Openscript (user bỏ 3 mục GATED 2026-10-12).
  const renderChooser = () => (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8, maxWidth: 360, margin: '0 auto', textAlign: 'left' }}>
      <button onClick={() => onCreateSplit?.('pine')} style={{ fontSize: 12, cursor: 'pointer', padding: '8px 12px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'transparent', color: 'inherit', textAlign: 'left' }}>
        PineScript (Indicator) — Vela
      </button>
      <button onClick={() => onCreateSplit?.('oscript')} style={{ fontSize: 12, cursor: 'pointer', padding: '8px 12px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'transparent', color: 'inherit', textAlign: 'left' }}>
        Openscript (Indicator) — OpenAlgo
      </button>
    </div>
  );

  // 07-44-FIX3: row gọn (tên + loại), hover hiện code + xóa.
  const renderScriptRow = (s: SavedScript) => {
    const isPine = s.lang === 'pine';
    const favKey = isPine ? `pine:${s.id}` : `oscript:${s.id}`;
    const fav = favs.includes(favKey);
    const hovered = hoverId === s.id;
    return (
      <div
        key={s.id}
        onMouseEnter={() => setHoverId(s.id)}
        onMouseLeave={() => setHoverId((cur) => (cur === s.id ? null : cur))}
        onClick={() => onApplyScript?.(s)}
        style={{ ...rowStyle, cursor: 'pointer' }}
      >
        <button onClick={(e) => { e.stopPropagation(); flipFav(favKey); }} style={starBtn(fav)} title="Ghim vào Favorites">{fav ? '★' : '☆'}</button>
        <span style={{ fontWeight: 600 }}>{s.name}</span>
        <span style={{ color: 'var(--text-muted, #707a8a)', fontSize: 11, border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 4, padding: '0 6px' }}>
          {isPine ? 'Pine' : 'Openscript'}
        </span>
        {hovered && (
          <span style={{ marginLeft: 'auto', display: 'flex', gap: 4 }}>
            <button
              onClick={(e) => { e.stopPropagation(); onOpenCode?.(s); }}
              title="Mở editor cạnh chart (fullscreen)"
              style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-muted, #707a8a)', padding: '0 4px', display: 'flex' }}
            >
              <Code2 size={15} />
            </button>
            <button
              onClick={(e) => { e.stopPropagation(); delScript(s.id); }}
              title="Xóa script"
              style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-muted, #707a8a)', padding: '0 4px', display: 'flex' }}
            >
              <Trash2 size={15} />
            </button>
          </span>
        )}
      </div>
    );
  };

  return (
    <div
      onClick={onClose}
      style={{
        position: 'fixed', inset: 0, zIndex: 50, backgroundColor: 'rgba(0,0,0,0.6)',
        display: 'flex', alignItems: 'center', justifyContent: 'center',
      }}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        style={{
          width: 880, maxWidth: '96vw', maxHeight: '88vh', display: 'flex', flexDirection: 'column',
          backgroundColor: 'var(--surface-card-dark, #1e2329)', borderRadius: 12, overflow: 'hidden',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
        }}
      >
        {/* Title + search + close */}
        <div style={{ padding: '14px 16px 0' }}>
          <div style={{ display: 'flex', alignItems: 'center', marginBottom: 10 }}>
            <span style={{ fontSize: 16, fontWeight: 700 }}>Indicators, metrics, and strategies</span>
            <button onClick={onClose} style={{ marginLeft: 'auto', background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-muted, #707a8a)', fontSize: 18 }}>✕</button>
          </div>
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search"
            style={{ width: '100%', boxSizing: 'border-box', padding: '8px 12px', borderRadius: 8, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)', color: 'inherit', fontSize: 13 }}
          />
        </div>

        <div style={{ display: 'flex', flex: 1, minHeight: 0, marginTop: 10 }}>
          {/* Sidebar */}
          <div style={{ width: 190, minWidth: 190, borderRight: '1px solid var(--hairline-on-dark, #2b3139)', overflowY: 'auto', padding: '4px 8px 12px' }}>
            {SIDEBAR.map((g) => (
              <div key={g.group}>
                <div style={{ fontSize: 10, fontWeight: 700, letterSpacing: 1, color: 'var(--text-muted, #707a8a)', padding: '10px 10px 4px', textTransform: 'uppercase' }}>{g.group}</div>
                {g.items.map((it) => renderSidebarItem(it))}
              </div>
            ))}
          </div>

          {/* Panel phải */}
          <div style={{ flex: 1, minWidth: 0, display: 'flex', minHeight: 0 }}>
            {section === 'technicals' ? (
              <>
                {/* List giữa */}
                <div style={{ width: 240, minWidth: 240, borderRight: '1px solid var(--hairline-on-dark, #2b3139)', overflowY: 'auto', padding: 8 }}>
                  <div style={{ display: 'flex', gap: 6, padding: '0 2px 8px', flexWrap: 'wrap' }}>
                    {TOP_TABS.map((t) => (
                      <button
                        key={t.id}
                        onClick={() => setTopTab(t.id)}
                        style={{
                          border: '1px solid var(--hairline-on-dark, #2b3139)', cursor: 'pointer', fontSize: 12, fontWeight: 600,
                          borderRadius: 12, padding: '4px 10px',
                          backgroundColor: topTab === t.id ? 'var(--hairline-on-dark, #2b3139)' : 'transparent',
                          color: topTab === t.id ? '#fff' : 'var(--text-muted, #707a8a)',
                        }}
                      >
                        {t.label}
                      </button>
                    ))}
                  </div>
                  {topTab === 'indicators' ? (
                    techList.length > 0 ? techList.map(renderTechRow) : <p style={noteStyle}>Không tìm thấy chỉ báo nào.</p>
                  ) : topTab === 'strategies' ? (
                    <p style={noteStyle}>{GATE_NOTE.pineStrategy}</p>
                  ) : topTab === 'profiles' ? (
                    <p style={noteStyle}>Profiles: chua co nguon du lieu.</p>
                  ) : topTab === 'patterns' ? (
                    <p style={noteStyle}>{GATE_NOTE.builtinPack}</p>
                  ) : (
                    <p style={noteStyle}>{GATE_NOTE.builtinPack}</p>
                  )}
                </div>
                {/* Chi tiết phải (transplant editor cũ) */}
                <div style={{ flex: 1, overflowY: 'auto', padding: 16, display: 'flex', flexDirection: 'column', gap: 12 }}>
                  <div style={{ fontSize: 14, fontWeight: 700 }}>
                    {labelOf(selected)} — {selected === 'sma' ? 'Đường trung bình động' : selected === 'rsi' ? 'Sức mạnh tương đối' : selected === 'macd' ? 'Hội tụ/phân kỳ' : selected === 'bollinger' ? 'Dải biên động' : selected === 'vwap' ? 'Giá bình quân khối lượng' : selected === 'ema' ? 'Trung bình hàm mũ' : 'Trung bình có trọng số'}
                  </div>
                  {selLines.map((line, i) => (
                    <div key={i} style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
                      <input type="checkbox" checked={line.enabled} onChange={(e) => patchLine(selected, i, { enabled: e.target.checked })} />
                      <span style={{ fontSize: 12, width: 44 }}>{labelOf(selected)}{selLines.length > 1 ? i + 1 : ''}</span>
                      {selected !== 'vwap' && selected !== 'macd' && (
                        <input
                          value={String(line.period)}
                          onChange={(e) => {
                            const n = parseInt(e.target.value.replace(/\D/g, ''), 10);
                            if (!Number.isNaN(n) && n > 0 && n <= 500) patchLine(selected, i, { period: n });
                          }}
                          inputMode="numeric"
                          style={{ width: 64, padding: '6px 8px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)', color: 'inherit', fontSize: 12 }}
                        />
                      )}
                      <select
                        value={line.source}
                        onChange={(e) => patchLine(selected, i, { source: e.target.value as IndicatorSource })}
                        style={{ padding: '6px 8px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)', color: 'inherit', fontSize: 12 }}
                      >
                        {(Object.keys(SOURCE_LABELS) as IndicatorSource[]).map((s) => (
                          <option key={s} value={s}>{SOURCE_LABELS[s]}</option>
                        ))}
                      </select>
                      <div style={{ display: 'flex', gap: 4 }}>
                        {LINE_COLORS.map((c) => (
                          <button
                            key={c}
                            onClick={() => patchLine(selected, i, { color: c })}
                            title={c}
                            style={{
                              width: 20, height: 20, borderRadius: 4, backgroundColor: c, cursor: 'pointer',
                              border: line.color === c ? '2px solid #fff' : '2px solid transparent',
                            }}
                          />
                        ))}
                      </div>
                    </div>
                  ))}
                  {selected === 'bollinger' && (
                    <label style={{ fontSize: 12, display: 'flex', gap: 8, alignItems: 'center' }}>
                      Độ lệch chuẩn
                      <input
                        value={String(sel?.stdDev ?? 2)}
                        onChange={(e) => {
                          const n = parseFloat(e.target.value);
                          if (!Number.isNaN(n) && n > 0 && n <= 5) {
                            const cur = get('bollinger');
                            const lines = linesFor(cur, 1, 20);
                            setDraft((prev) => [...prev.filter((s) => s.id !== 'bollinger'), { id: 'bollinger' as IndicatorId, lines, stdDev: n }]);
                          }
                        }}
                        inputMode="decimal"
                        style={{ width: 64, padding: '6px 8px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)', color: 'inherit', fontSize: 12 }}
                      />
                    </label>
                  )}
                  {!anyOn && <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>Chưa bật dòng nào — tick checkbox để hiện lên chart.</p>}
                </div>
              </>
            ) : (
              <div style={{ flex: 1, overflowY: 'auto', padding: 8 }}>
{section === 'favorites' && (
                    (favTech.length + favPine.length + favOscript.length) > 0 ? (
                      <>
                        {favTech.map(renderTechRow)}
                        {favPine.map((s) => renderScriptRow(s))}
                        {favOscript.map((s) => renderScriptRow(s))}
                      </>
                    ) : <p style={noteStyle}>{EMPTY_NOTE.favorites}</p>
                  )}
                  {section === 'myscripts' && (
                    <div style={{ padding: 8 }}>
                      {/* Toolbar: filters + settings */}
                      <div style={{ display: 'flex', gap: 8, marginBottom: 8, flexWrap: 'wrap', alignItems: 'center' }}>
                        <div style={{ display: 'flex', gap: 4 }}>
                          <button onClick={() => setKindFilter('all')} style={{ fontSize: 11, padding: '2px 8px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)', background: kindFilter === 'all' ? 'var(--primary, #fcd535)' : 'transparent', color: kindFilter === 'all' ? '#0b0e11' : 'inherit', cursor: 'pointer' }}>Tất cả</button>
                          <button onClick={() => setKindFilter('indicator')} style={{ fontSize: 11, padding: '2px 8px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)', background: kindFilter === 'indicator' ? 'var(--primary, #fcd535)' : 'transparent', color: kindFilter === 'indicator' ? '#0b0e11' : 'inherit', cursor: 'pointer' }}>Indicator</button>
                          <button onClick={() => setKindFilter('strategy')} style={{ fontSize: 11, padding: '2px 8px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)', background: kindFilter === 'strategy' ? 'var(--primary, #fcd535)' : 'transparent', color: kindFilter === 'strategy' ? '#0b0e11' : 'inherit', cursor: 'pointer' }}>Strategy</button>
                          <button onClick={() => setKindFilter('library')} style={{ fontSize: 11, padding: '2px 8px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)', background: kindFilter === 'library' ? 'var(--primary, #fcd535)' : 'transparent', color: kindFilter === 'library' ? '#0b0e11' : 'inherit', cursor: 'pointer' }}>Library</button>
                        </div>
                        <div style={{ display: 'flex', gap: 4, marginLeft: 8 }}>
                          <button onClick={() => setEngineFilter('all')} style={{ fontSize: 11, padding: '2px 8px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)', background: engineFilter === 'all' ? 'var(--primary, #fcd535)' : 'transparent', color: engineFilter === 'all' ? '#0b0e11' : 'inherit', cursor: 'pointer' }}>Tất cả</button>
                          <button onClick={() => setEngineFilter('vela')} style={{ fontSize: 11, padding: '2px 8px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)', background: engineFilter === 'vela' ? 'var(--primary, #fcd535)' : 'transparent', color: engineFilter === 'vela' ? '#0b0e11' : 'inherit', cursor: 'pointer' }}>Vela</button>
                          <button onClick={() => setEngineFilter('openalgo')} style={{ fontSize: 11, padding: '2px 8px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)', background: engineFilter === 'openalgo' ? 'var(--primary, #fcd535)' : 'transparent', color: engineFilter === 'openalgo' ? '#0b0e11' : 'inherit', cursor: 'pointer' }}>OpenAlgo</button>
                        </div>
                        {/* Create dropdown 2 lựa chọn (Pine/Openscript). */}
                        <div style={{ position: 'relative', marginLeft: 'auto' }}>
                            <button onClick={() => setCreateOpen((o) => !o)} style={{ fontSize: 11, fontWeight: 700, padding: '2px 8px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--primary, #fcd535)', color: '#0b0e11', cursor: 'pointer' }}>+ Create script {createOpen ? '▴' : '▾'}</button>
                            {createOpen && (
                              <>
                                <div onClick={() => setCreateOpen(false)} style={{ position: 'fixed', inset: 0, zIndex: 60, background: 'transparent' }} />
                                <div style={{ position: 'absolute', top: 'calc(100% + 4px)', right: 0, zIndex: 70, minWidth: 250, background: 'var(--surface-card-dark, #1e2329)', border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 8, padding: 4, boxShadow: '0 8px 24px rgba(0,0,0,0.5)' }}>
                                  {renderChooser()}
                                </div>
                              </>
                            )}
                          </div>
                      </div>
                      {/* List or empty-state */}
                      {filteredScripts.length > 0 ? (
                        <>
                          {!isVela && <p style={noteStyle}>Chuyển engine sang Vela để chạy Pine; OpenAlgo để chạy Openscript.</p>}
                          {/* 07-44-FIX12: chooser dùng chung khi list đã có script. */}
                          {showChooser && (
                            <div style={{ marginBottom: 12 }}>{renderChooser()}</div>
                          )}
                          {filteredScripts.map((s) => renderScriptRow(s))}
                        </>
                      ) : (
                        <div style={{ textAlign: 'center', padding: '32px 16px' }}>
                          <div style={{ fontSize: 48, marginBottom: 12 }}>📝</div>
                          <div style={{ fontSize: 14, fontWeight: 600, marginBottom: 4 }}>No personal scripts, yet</div>
                          <div style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 16 }}>Start creating your own indicators...</div>
                          {!showChooser ? (
                            <button onClick={() => { setShowChooser(true); }} style={{ fontSize: 12, fontWeight: 700, cursor: 'pointer', padding: '8px 16px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--primary, #fcd535)', color: '#0b0e11' }}>
                              Create script
                            </button>
                          ) : renderChooser()}
                        </div>
                      )}
                    </div>
                  )}
                {(section === 'invite' || section === 'purchased' || section === 'fundamentals'
                  || section === 'editors' || section === 'top' || section === 'trending' || section === 'marketplace') && (
                  <p style={noteStyle}>{EMPTY_NOTE[section]}</p>
                )}
              </div>
            )}
          </div>
        </div>

        {/* Footer */}
        <div style={{ display: 'flex', gap: 12, padding: 16, borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
          <button onClick={() => setDraft(defaultSpecs())} style={{ ...smallBtn, backgroundColor: 'var(--hairline-on-dark, #2b3139)', color: '#fff' }}>Đặt lại</button>
          <button onClick={() => onSave(draft)} style={{ ...smallBtn, backgroundColor: 'var(--primary, #fcd535)', color: '#0b0e11' }}>Lưu lại</button>
        </div>

      </div>
    </div>
  );
};
