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

interface IndicatorPopupProps {
  open: boolean;
  specs: IndicatorSpec[];
  onSave: (specs: IndicatorSpec[]) => void;
  onClose: () => void;
}

const SOURCE_LABELS: Record<IndicatorSource, string> = {
  close: 'Đóng',
  open: 'Mở',
  high: 'Cao',
  low: 'Thấp',
};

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

/**
 * 07-37 Task 4 — Popup chọn chỉ báo kiểu Binance (ảnh mẫu user 2026-10-10):
 * tabs Chính/Phụ, list trái, chi tiết phải (checkbox + period + nguồn + màu),
 * Đặt lại / Lưu lại. Draft local — chỉ apply khi Lưu.
 */
export const IndicatorPopup: React.FC<IndicatorPopupProps> = ({ open, specs, onSave, onClose }) => {
  const [tab, setTab] = useState<'main' | 'sub'>('main');
  const [selected, setSelected] = useState<IndicatorId>('sma');
  const [draft, setDraft] = useState<IndicatorSpec[]>(specs);

  useEffect(() => {
    if (open) {
      setDraft(specs.map((s) => ({ ...s, lines: s.lines.map((l) => ({ ...l })) })));
      setTab('main');
      setSelected('sma');
    }
  }, [open]); // eslint-disable-line react-hooks/exhaustive-deps

  if (!open) return null;

  const list = tab === 'main' ? MAIN_INDICATORS : SUB_INDICATORS;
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

  const sel = get(selected);
  const selLines = linesFor(sel, lineCount(selected), fallbackPeriod(selected));
  const anyOn = selLines.some((l) => l.enabled);

  const smallBtn: React.CSSProperties = {
    padding: '8px 0', borderRadius: 6, border: 'none', cursor: 'pointer',
    fontWeight: 700, fontSize: 13, flex: 1,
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
          width: 640, maxWidth: '94vw', maxHeight: '86vh', display: 'flex', flexDirection: 'column',
          backgroundColor: 'var(--surface-card-dark, #1e2329)', borderRadius: 12, overflow: 'hidden',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
        }}
      >
        {/* Header tabs + close */}
        <div style={{ display: 'flex', alignItems: 'center', padding: '12px 16px', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
          {(['main', 'sub'] as const).map((t) => (
            <button
              key={t}
              onClick={() => { setTab(t); setSelected(t === 'main' ? 'sma' : 'rsi'); }}
              style={{
                background: 'none', border: 'none', cursor: 'pointer', fontSize: 14, fontWeight: 700,
                color: tab === t ? 'var(--text-on-dark, #fff)' : 'var(--text-muted, #707a8a)',
                borderBottom: tab === t ? '2px solid var(--primary, #fcd535)' : '2px solid transparent',
                padding: '4px 12px',
              }}
            >
              {t === 'main' ? 'Chỉ báo chính' : 'Chỉ báo phụ'}
            </button>
          ))}
          <button onClick={onClose} style={{ marginLeft: 'auto', background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-muted, #707a8a)', fontSize: 18 }}>✕</button>
        </div>

        <div style={{ display: 'flex', flex: 1, minHeight: 0 }}>
          {/* List trái */}
          <div style={{ width: 150, borderRight: '1px solid var(--hairline-on-dark, #2b3139)', overflowY: 'auto', padding: 8 }}>
            {list.map((id) => {
              const on = (get(id)?.lines ?? []).some((l) => l.enabled);
              return (
                <div
                  key={id}
                  onClick={() => setSelected(id)}
                  style={{
                    display: 'flex', alignItems: 'center', gap: 8, padding: '8px 10px', borderRadius: 6,
                    cursor: 'pointer', backgroundColor: selected === id ? 'rgba(252,213,53,0.12)' : 'transparent',
                  }}
                >
                  <input
                    type="checkbox"
                    checked={on}
                    onChange={(e) => toggleAll(id, e.target.checked)}
                    onClick={(e) => e.stopPropagation()}
                  />
                  <span style={{ fontSize: 13, fontWeight: 600 }}>{labelOf(id)}</span>
                  <span style={{ marginLeft: 'auto', color: 'var(--text-muted, #707a8a)' }}>›</span>
                </div>
              );
            })}
          </div>

          {/* Chi tiết phải */}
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
