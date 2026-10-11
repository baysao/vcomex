'use client';

import React, { useEffect, useState } from 'react';
import { LineStyle } from 'lightweight-charts';
import type { ChartKind } from './ChartTypeMenu';

export interface ChartStyle {
  bg: string;
  gridV: boolean;
  gridH: boolean;
  gridVC: string;
  gridHC: string;
  gridVS: LineStyle;
  gridHS: LineStyle;
}

export const DEFAULT_CHART_STYLE: ChartStyle = {
  bg: '#1e2329',
  gridV: true,
  gridH: true,
  gridVC: 'rgba(43, 49, 57, 0.4)',
  gridHC: 'rgba(43, 49, 57, 0.4)',
  gridVS: LineStyle.Solid,
  gridHS: LineStyle.Solid,
};

/** 07-40 follow-up (user 2026-10-11): tab Mã — màu nến/viền/râu + kiểu markers.
 *  `borderStyle` "Rỗng" ≈ `borderVisible: false` (lib không có nến rỗng thật). */
export interface CandleStyle {
  bodyUp: string;
  bodyDown: string;
  borderUp: string;
  borderDown: string;
  wickUp: string;
  wickDown: string;
  borderStyle: 'solid' | 'hollow';
  markerStyle: 'buySell' | 'arrows';
}

export const DEFAULT_CANDLE_STYLE: CandleStyle = {
  bodyUp: '#0ecb81',
  bodyDown: '#f6465d',
  borderUp: '#0ecb81',
  borderDown: '#f6465d',
  wickUp: '#0ecb81',
  wickDown: '#f6465d',
  borderStyle: 'solid',
  markerStyle: 'arrows',
};

const BG_SWATCHES = ['#1e2329', '#ffffff', '#0b0e11', '#181a20'];
const GRID_SWATCHES = [
  'rgba(43, 49, 57, 0.4)',
  'rgba(234, 236, 239, 0.9)',
  'rgba(252, 213, 53, 0.25)',
  'rgba(132, 142, 156, 0.35)',
];
const CANDLE_SWATCHES = ['#0ecb81', '#f6465d', '#fcd535', '#ffffff', '#2962ff'];
const STYLE_OPTS: { v: LineStyle; label: string }[] = [
  { v: LineStyle.Solid, label: 'Liền' },
  { v: LineStyle.Dashed, label: 'Đứt' },
  { v: LineStyle.Dotted, label: 'Chấm' },
  { v: LineStyle.LargeDashed, label: 'Đứt dài' },
  { v: LineStyle.SparseDotted, label: 'Chấm thưa' },
];

interface ChartStylePopupProps {
  open: boolean;
  value: ChartStyle;
  onSave: (s: ChartStyle) => void;
  onClose: () => void;
  candle: CandleStyle;
  onSaveCandle: (c: CandleStyle) => void;
  /** Kiểu nến chung state với toolbar — đổi là apply ngay, không qua draft. */
  chartType: ChartKind;
  onChartTypeChange: (k: ChartKind) => void;
}

/**
 * 07-40 Task 2 — Popup Kiểu biểu đồ (ảnh mẫu user 2026-10-11): tabs Mã |
 * Phông nền. Tab Mã: kiểu biểu đồ (chung state với toolbar, apply ngay) +
 * màu thân/viền/râu nến tăng-giảm + kiểu markers Mua-Bán/Mũi tên (draft,
 * Lưu mới apply). Tab Phông nền: như cũ. KHÔNG tab Neo (ngoài spike).
 */
export const ChartStylePopup: React.FC<ChartStylePopupProps> = ({
  open, value, onSave, onClose, candle, onSaveCandle, chartType, onChartTypeChange,
}) => {
  const [tab, setTab] = useState<'ma' | 'bg'>('ma');
  const [draft, setDraft] = useState<ChartStyle>(value);
  const [candleDraft, setCandleDraft] = useState<CandleStyle>(candle);

  useEffect(() => {
    if (open) {
      setDraft({ ...value });
      setCandleDraft({ ...candle });
      setTab('ma');
    }
  }, [open]); // eslint-disable-line react-hooks/exhaustive-deps

  if (!open) return null;

  const sw = (active: boolean): React.CSSProperties => ({
    width: 22, height: 22, borderRadius: 5, cursor: 'pointer',
    border: active ? '2px solid #fff' : '2px solid transparent',
  });
  const sel: React.CSSProperties = {
    padding: '6px 8px', borderRadius: 6, fontSize: 12,
    border: '1px solid var(--hairline-on-dark, #2b3139)',
    background: 'var(--canvas-dark, #0b0e11)', color: 'inherit',
  };
  const rowLabel: React.CSSProperties = { fontSize: 13, width: 150, flexShrink: 0 };

  const colorPair = (
    label: string, up: string, down: string,
    set: (patch: Partial<CandleStyle>) => void,
    upKey: keyof CandleStyle, downKey: keyof CandleStyle,
  ) => (
    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
      <span style={rowLabel}>{label}</span>
      <div style={{ display: 'flex', gap: 4, alignItems: 'center' }}>
        {CANDLE_SWATCHES.map((c) => (
          <button
            key={`u${c}`}
            onClick={() => set({ [upKey]: c } as Partial<CandleStyle>)}
            title={c}
            style={{ ...sw(up === c), backgroundColor: c }}
          />
        ))}
      </div>
      <div style={{ display: 'flex', gap: 4, alignItems: 'center' }}>
        {CANDLE_SWATCHES.map((c) => (
          <button
            key={`d${c}`}
            onClick={() => set({ [downKey]: c } as Partial<CandleStyle>)}
            title={c}
            style={{ ...sw(down === c), backgroundColor: c }}
          />
        ))}
      </div>
    </div>
  );

  const gridRow = (
    label: string, vis: boolean, setVis: (b: boolean) => void,
    color: string, setColor: (c: string) => void,
    st: LineStyle, setSt: (s: LineStyle) => void,
  ) => (
    <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
      <input type="checkbox" checked={vis} onChange={(e) => setVis(e.target.checked)} />
      <span style={{ fontSize: 12, width: 88 }}>{label}</span>
      <select value={st} onChange={(e) => setSt(Number(e.target.value) as LineStyle)} style={sel}>
        {STYLE_OPTS.map((o) => (
          <option key={o.v} value={o.v}>{o.label}</option>
        ))}
      </select>
      <div style={{ display: 'flex', gap: 4 }}>
        {GRID_SWATCHES.map((c) => (
          <button
            key={c}
            onClick={() => setColor(c)}
            title={c}
            style={{ ...sw(color === c), backgroundColor: c }}
          />
        ))}
      </div>
    </div>
  );

  const patchCandle = (p: Partial<CandleStyle>) =>
    setCandleDraft((d) => ({ ...d, ...p }));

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
        <div style={{ display: 'flex', alignItems: 'center', padding: '12px 16px', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
          <span style={{ fontSize: 14, fontWeight: 700 }}>Kiểu biểu đồ</span>
          <button onClick={onClose} style={{ marginLeft: 'auto', background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-muted, #707a8a)', fontSize: 18 }}>✕</button>
        </div>

        <div style={{ display: 'flex', flex: 1, minHeight: 0 }}>
          {/* Tabs trái */}
          <div style={{ width: 130, borderRight: '1px solid var(--hairline-on-dark, #2b3139)', padding: 8, display: 'flex', flexDirection: 'column', gap: 2 }}>
            {(['ma', 'bg'] as const).map((t) => (
              <button
                key={t}
                onClick={() => setTab(t)}
                style={{
                  padding: '8px 10px', borderRadius: 6, border: 'none', cursor: 'pointer',
                  fontSize: 13, textAlign: 'left',
                  fontWeight: tab === t ? 700 : 400,
                  backgroundColor: tab === t ? 'rgba(252,213,53,0.12)' : 'transparent',
                  color: 'var(--text-on-dark, #fff)',
                }}
              >
                {t === 'ma' ? 'Mã' : 'Phông nền'}
              </button>
            ))}
          </div>

          {/* Panel phải */}
          <div style={{ flex: 1, overflowY: 'auto', padding: 16, display: 'flex', flexDirection: 'column', gap: 14 }}>
            {tab === 'ma' ? (
              <>
                <div style={{ fontSize: 14, fontWeight: 700 }}>Mã</div>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                  <span style={rowLabel}>Biểu đồ</span>
                  <select
                    value={chartType}
                    onChange={(e) => onChartTypeChange(e.target.value as ChartKind)}
                    style={{ ...sel, marginLeft: 'auto' }}
                  >
                    <option value="candle">Nến</option>
                    <option value="line">Line</option>
                    <option value="bars">Thanh</option>
                    <option value="area">Vùng</option>
                  </select>
                </div>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                  <span style={rowLabel}>Đường nến tăng</span>
                  <select
                    value={candleDraft.borderStyle}
                    onChange={(e) => patchCandle({ borderStyle: e.target.value as CandleStyle['borderStyle'] })}
                    style={{ ...sel, marginLeft: 'auto' }}
                  >
                    <option value="solid">Đường nét liền</option>
                    <option value="hollow">Rỗng</option>
                  </select>
                </div>
                {colorPair('Đường nến', candleDraft.bodyUp, candleDraft.bodyDown, patchCandle, 'bodyUp', 'bodyDown')}
                {colorPair('Đường viền', candleDraft.borderUp, candleDraft.borderDown, patchCandle, 'borderUp', 'borderDown')}
                {colorPair('Râu nến', candleDraft.wickUp, candleDraft.wickDown, patchCandle, 'wickUp', 'wickDown')}
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                  <span style={rowLabel}>Điểm đánh dấu giao dịch</span>
                  <select
                    value={candleDraft.markerStyle}
                    onChange={(e) => patchCandle({ markerStyle: e.target.value as CandleStyle['markerStyle'] })}
                    style={{ ...sel, marginLeft: 'auto' }}
                  >
                    <option value="buySell">🅱️🅂️ Mua/Bán</option>
                    <option value="arrows">↑↓ Mũi tên</option>
                  </select>
                </div>
                <p style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)', margin: 0 }}>
                  * Kiểu biểu đồ được ưu tiên áp dụng thay vì Cài đặt bố cục và chế độ Sáng/Tối.
                </p>
              </>
            ) : (
              <>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                  <span style={{ fontSize: 12, width: 88 }}>Phông nền</span>
                  <div style={{ display: 'flex', gap: 4 }}>
                    {BG_SWATCHES.map((c) => (
                      <button
                        key={c}
                        onClick={() => setDraft((d) => ({ ...d, bg: c }))}
                        title={c}
                        style={{ ...sw(draft.bg === c), backgroundColor: c }}
                      />
                    ))}
                  </div>
                </div>
                {gridRow('Lưới dọc', draft.gridV, (b) => setDraft((d) => ({ ...d, gridV: b })),
                  draft.gridVC, (c) => setDraft((d) => ({ ...d, gridVC: c })),
                  draft.gridVS, (s) => setDraft((d) => ({ ...d, gridVS: s })))}
                {gridRow('Lưới ngang', draft.gridH, (b) => setDraft((d) => ({ ...d, gridH: b })),
                  draft.gridHC, (c) => setDraft((d) => ({ ...d, gridHC: c })),
                  draft.gridHS, (s) => setDraft((d) => ({ ...d, gridHS: s })))}
              </>
            )}
          </div>
        </div>

        <div style={{ display: 'flex', gap: 12, padding: 16, borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
          <button
            onClick={() => { setDraft(DEFAULT_CHART_STYLE); setCandleDraft(DEFAULT_CANDLE_STYLE); }}
            style={{ padding: '8px 0', borderRadius: 6, border: 'none', cursor: 'pointer', fontWeight: 700, fontSize: 13, flex: 1, backgroundColor: 'var(--hairline-on-dark, #2b3139)', color: '#fff' }}
          >
            Đặt lại
          </button>
          <button
            onClick={() => { onSave(draft); onSaveCandle(candleDraft); }}
            style={{ padding: '8px 0', borderRadius: 6, border: 'none', cursor: 'pointer', fontWeight: 700, fontSize: 13, flex: 1, backgroundColor: 'var(--primary, #fcd535)', color: '#0b0e11' }}
          >
            Lưu lại
          </button>
        </div>
      </div>
    </div>
  );
};
