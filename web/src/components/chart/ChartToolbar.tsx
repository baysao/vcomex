'use client';

import React, { useEffect, useState } from 'react';
import { BarChart3, Calendar, CandlestickChart, Palette, Plus, Settings } from 'lucide-react';
import { ChartEngineKind } from '@/lib/chartEngine';
import { ChartTypeMenu, ChartKind } from './ChartTypeMenu';
import { ViewLayers, ViewOptionsMenu, PriceAlert } from './ViewOptionsMenu';

interface ChartToolbarProps {
  activeTimeframe: string;
  onTimeframeChange: (tf: string) => void;
  engine: ChartEngineKind;
  onEngineChange: (e: ChartEngineKind) => void;
  chartType: ChartKind;
  onChartTypeChange: (k: ChartKind) => void;
  onOpenTimeTools: () => void;
  onOpenCompare: () => void;
  onOpenIndicators: () => void;
  onOpenStyle: () => void;
  /** 07-40 Task 3: menu bánh răng (dropdown neo tại nút, state mở ở toolbar như ChartTypeMenu). */
  viewOpen: boolean;
  onOpenView: () => void;
  onCloseView: () => void;
  layers: ViewLayers;
  onToggleLayer: (k: keyof ViewLayers) => void;
  alerts: PriceAlert[];
  onAddAlert: () => void;
  onRemoveAlert: (id: string) => void;
  /** Hiện badge MÔ PHỎNG khi nến không live (giữ cảnh báo sau khi xóa legend). */
  showMockBadge: boolean;
  /** 07-44-FIX5: nút zoom duy nhất nằm trong TradingChart — toolbar không render nút zoom. */
}

// Nhãn VI cho 13 TF backend hỗ trợ. KHÔNG có 1s (min 1m).
const TF_LABELS: Record<string, string> = {
  '1m': '1ph', '3m': '3ph', '5m': '5ph', '15m': '15ph', '30m': '30ph', '45m': '45ph',
  '1h': '1h', '2h': '2h', '3h': '3h', '4h': '4h',
  '1D': '1ng', '1W': '1 tuần', '1M': '1 tháng',
};
const ALL_TFS = Object.keys(TF_LABELS);
const DEFAULT_PINNED = ['15m', '1h', '4h', '1D', '1W'];
const PIN_KEY = 'fcom_chart_pinned_tfs';

function loadPinned(): string[] {
  try {
    const raw = localStorage.getItem(PIN_KEY);
    if (!raw) return DEFAULT_PINNED;
    const arr = JSON.parse(raw) as unknown;
    if (!Array.isArray(arr)) return DEFAULT_PINNED;
    const clean = arr.filter((x): x is string => typeof x === 'string' && ALL_TFS.includes(x));
    return clean.length > 0 ? clean : DEFAULT_PINNED;
  } catch {
    return DEFAULT_PINNED;
  }
}

/**
 * 07-39 Task 3 — Toolbar một hàng: nút TF (popup Ghim/Khả dụng) + 3 icon sống
 * (công cụ thời gian, so sánh, chỉ báo) + Gốc|OpenAlgo. Slot 4/5/6 (nến/style/
 * bánh răng) thuộc 07-40 — KHÔNG render nút chết. Dòng legend/Chi tiết/volume/
 * lưới rời đã xóa (AC-1); badge MÔ PHỎNG giữ ở cuối hàng.
 *
 * 07-40: đủ 6 nút — thêm dropdown kiểu nến (Task 1), popup Kiểu biểu đồ (Task 2,
 * modal do page giữ), menu bánh răng 9 layers (Task 3, dropdown neo tại nút).
 */
export const ChartToolbar: React.FC<ChartToolbarProps> = ({
  activeTimeframe,
  onTimeframeChange,
  engine,
  onEngineChange,
  chartType,
  onChartTypeChange,
  onOpenTimeTools,
  onOpenCompare,
  onOpenIndicators,
  onOpenStyle,
  viewOpen,
  onOpenView,
  onCloseView,
  layers,
  onToggleLayer,
  alerts,
  onAddAlert,
  onRemoveAlert,
  showMockBadge,
}) => {
  const [tfOpen, setTfOpen] = useState(false);
  const [editing, setEditing] = useState(false);
  const [pinned, setPinned] = useState<string[]>(DEFAULT_PINNED);
  const [typeOpen, setTypeOpen] = useState(false);

  useEffect(() => {
    setPinned(loadPinned());
  }, []);

  const savePinned = (next: string[]) => {
    setPinned(next);
    try {
      localStorage.setItem(PIN_KEY, JSON.stringify(next));
    } catch {
      /* storage khóa — giữ state memory */
    }
  };

  const available = ALL_TFS.filter((tf) => !pinned.includes(tf));

  const pick = (tf: string) => {
    if (editing) {
      if (pinned.includes(tf)) {
        if (pinned.length > 1) savePinned(pinned.filter((x) => x !== tf));
      } else {
        savePinned([...pinned, tf]);
      }
      return;
    }
    onTimeframeChange(tf);
    setTfOpen(false);
  };

  const iconBtn: React.CSSProperties = {
    background: 'none',
    border: '1px solid var(--hairline-on-dark, #2b3139)',
    borderRadius: 6,
    cursor: 'pointer',
    padding: '4px 7px',
    color: 'var(--text-muted, #707a8a)',
    display: 'inline-flex',
    alignItems: 'center',
  };

  const tfBtn: React.CSSProperties = {
    padding: '6px 0',
    borderRadius: 6,
    border: 'none',
    cursor: 'pointer',
    fontSize: 12,
    fontWeight: 700,
    backgroundColor: 'var(--hairline-on-dark, #2b3139)',
    color: '#fff',
  };
  const tfBtnActive: React.CSSProperties = { ...tfBtn, backgroundColor: 'var(--primary, #fcd535)', color: '#0b0e11' };

  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 8, padding: '8px 10px', flexWrap: 'wrap', fontSize: 12, borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
      <span style={{ color: 'var(--text-muted, #707a8a)', fontWeight: 600 }}>Thời gian</span>

      <div style={{ position: 'relative' }}>
        <button
          onClick={() => { setTfOpen((v) => !v); setEditing(false); }}
          style={{
            background: 'none', border: 'none', cursor: 'pointer', fontSize: 12, fontWeight: 700,
            color: 'var(--primary, #fcd535)',
          }}
        >
          {TF_LABELS[activeTimeframe] ?? activeTimeframe} ▾
        </button>
        {tfOpen && (
          <>
            <div onClick={() => setTfOpen(false)} style={{ position: 'fixed', inset: 0, zIndex: 40 }} />
            <div style={{
              position: 'absolute', top: '100%', left: 0, zIndex: 41, width: 340,
              backgroundColor: 'var(--surface-card-dark, #1e2329)',
              border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 10,
              padding: 12, display: 'flex', flexDirection: 'column', gap: 10,
              boxShadow: '0 8px 24px rgba(0,0,0,0.5)',
            }}>
              <div style={{ display: 'flex', alignItems: 'center' }}>
                <span style={{ fontSize: 12, fontWeight: 700 }}>Đã ghim</span>
                <button
                  onClick={() => setEditing((e) => !e)}
                  style={{ marginLeft: 'auto', background: 'none', border: 'none', cursor: 'pointer', fontSize: 12, fontWeight: 700, color: editing ? 'var(--primary, #fcd535)' : 'var(--text-muted, #707a8a)' }}
                >
                  {editing ? 'Xong' : 'Sửa'}
                </button>
              </div>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 8 }}>
                {pinned.map((tf) => (
                  <button key={tf} onClick={() => pick(tf)} style={activeTimeframe === tf && !editing ? tfBtnActive : tfBtn}>
                    {TF_LABELS[tf]}{editing && ' ✕'}
                  </button>
                ))}
              </div>
              <span style={{ fontSize: 12, fontWeight: 700 }}>Khả dụng</span>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 8 }}>
                {available.map((tf) => (
                  <button key={tf} onClick={() => pick(tf)} style={activeTimeframe === tf && !editing ? tfBtnActive : tfBtn}>
                    {TF_LABELS[tf]}{editing && ' ＋'}
                  </button>
                ))}
              </div>
              {editing && (
                <p style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)', margin: 0 }}>
                  Bấm để ghim/bỏ ghim khung. Lưu trên trình duyệt này.
                </p>
              )}
            </div>
          </>
        )}
      </div>

      <span style={{ width: 1, height: 18, backgroundColor: 'var(--hairline-on-dark, #2b3139)' }} />

      <button onClick={onOpenTimeTools} title="Công cụ thời gian" style={iconBtn}>
        <Calendar style={{ width: 15, height: 15 }} />
      </button>
      <button onClick={onOpenCompare} title="So sánh ký hiệu" style={iconBtn}>
        <Plus style={{ width: 15, height: 15 }} />
      </button>
      <button onClick={onOpenIndicators} title="Chỉ báo kĩ thuật" style={iconBtn}>
        <BarChart3 style={{ width: 15, height: 15 }} />
      </button>
      <div style={{ position: 'relative' }}>
        <button onClick={() => setTypeOpen((v) => !v)} title="Kiểu nến" style={iconBtn}>
          <CandlestickChart style={{ width: 15, height: 15 }} />
        </button>
        <ChartTypeMenu open={typeOpen} value={chartType} onPick={onChartTypeChange} onClose={() => setTypeOpen(false)} />
      </div>
      <button onClick={onOpenStyle} title="Kiểu biểu đồ" style={iconBtn}>
        <Palette style={{ width: 15, height: 15 }} />
      </button>
      <div style={{ position: 'relative' }}>
        <button onClick={() => (viewOpen ? onCloseView() : onOpenView())} title="Tùy chọn hiển thị" style={iconBtn}>
          <Settings style={{ width: 15, height: 15 }} />
        </button>
        <ViewOptionsMenu
          open={viewOpen}
          layers={layers}
          onToggle={onToggleLayer}
          alerts={alerts}
          onAddAlert={onAddAlert}
          onRemoveAlert={onRemoveAlert}
          onClose={onCloseView}
        />
      </div>

      <div style={{ marginLeft: 'auto', display: 'flex', gap: 10, alignItems: 'center' }}>
        {showMockBadge && (
          <span
            title="Nến hiển thị được sinh bằng dữ liệu mô phỏng trong trình duyệt, không phải giá sàn."
            style={{ fontSize: '10px', fontWeight: 700, padding: '2px 8px', borderRadius: '4px', backgroundColor: 'var(--trading-down)', color: '#ffffff' }}
          >
            MÔ PHỎNG
          </span>
        )}
        <div style={{ display: 'flex', gap: 10, alignItems: 'center', fontWeight: 700 }}>
          <button
            onClick={() => onEngineChange('lightweight')}
            style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: 12, fontWeight: 700, color: engine === 'lightweight' ? 'var(--primary, #fcd535)' : 'var(--text-muted, #707a8a)' }}
          >
            Gốc
          </button>
          <button
            onClick={() => onEngineChange('openalgo')}
            style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: 12, fontWeight: 700, color: engine === 'openalgo' ? 'var(--primary, #fcd535)' : 'var(--text-muted, #707a8a)' }}
          >
            OpenAlgo
          </button>
          <button
            onClick={() => onEngineChange('vela')}
            style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: 12, fontWeight: 700, color: engine === 'vela' ? 'var(--primary, #fcd535)' : 'var(--text-muted, #707a8a)' }}
          >
            Vela
          </button>
          {/* 07-44-FIX5: không nút zoom ở toolbar (nút duy nhất trong TradingChart). */}
        </div>
      </div>
    </div>
  );
};
