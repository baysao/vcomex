'use client';

import React, { useState } from 'react';
import { Contract, CommodityGroup } from '@/types/trading';
import { GROUPS } from '@/components/market/MarketWatch';

export type CompareMode = 'percent' | 'price' | 'pane';

interface ComparePopupProps {
  open: boolean;
  contracts: Contract[];
  activeSymbol: string | null;
  activeMode: CompareMode | null;
  currentSymbol: string;
  error: string | null;
  onPick: (symbol: string, mode: CompareMode) => void;
  onClear: () => void;
  onClose: () => void;
}

const MODE_LABELS: Record<CompareMode, string> = {
  percent: 'Cùng thang %',
  price: 'Thang giá',
  pane: 'Khung mới',
};

/**
 * 07-39 Task 5 — Popup so sánh ký hiệu (ảnh mẫu user):
 * tabs group (Tất cả + nhóm hàng hóa CÓ THẬT trong contracts — KHÔNG tabs Spot/Futures
 * vì universe không có spot) + search; mỗi dòng 3 nút mode.
 * - Cùng thang % (mặc định): pane riêng, chuẩn hóa % từ close đầu — luôn nhìn thấy.
 * - Thang giá: overlay giá tuyệt đối trên pane nến.
 * - Khung mới: pane riêng giá tuyệt đối.
 */
export const ComparePopup: React.FC<ComparePopupProps> = ({
  open,
  contracts,
  activeSymbol,
  activeMode,
  currentSymbol,
  error,
  onPick,
  onClear,
  onClose,
}) => {
  const [q, setQ] = useState('');
  const [tab, setTab] = useState<CommodityGroup>('ALL');

  if (!open) return null;

  const present = new Set(contracts.map((c) => c.group));
  const tabs = GROUPS.filter((g) => g.key === 'ALL' || present.has(g.key));

  const query = q.trim().toLowerCase();
  const list = contracts.filter(
    (c) =>
      c.symbol !== currentSymbol &&
      (tab === 'ALL' || c.group === tab) &&
      (query === '' ||
        c.symbol.toLowerCase().includes(query) ||
        c.name.toLowerCase().includes(query)),
  );

  const modeBtn = (active: boolean): React.CSSProperties => ({
    padding: '3px 8px',
    borderRadius: 5,
    border: 'none',
    cursor: 'pointer',
    fontSize: 11,
    fontWeight: 700,
    backgroundColor: active ? 'var(--primary, #fcd535)' : 'var(--hairline-on-dark, #2b3139)',
    color: active ? '#0b0e11' : '#fff',
    whiteSpace: 'nowrap',
  });

  return (
    <div
      onClick={onClose}
      style={{ position: 'fixed', inset: 0, zIndex: 50, backgroundColor: 'rgba(0,0,0,0.6)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        style={{ width: 480, maxWidth: '94vw', maxHeight: '80vh', display: 'flex', flexDirection: 'column', backgroundColor: 'var(--surface-card-dark, #1e2329)', borderRadius: 12, border: '1px solid var(--hairline-on-dark, #2b3139)', overflow: 'hidden' }}
      >
        <div style={{ display: 'flex', alignItems: 'center', padding: '12px 16px', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
          <span style={{ fontSize: 15, fontWeight: 700 }}>So sánh ký hiệu</span>
          <button onClick={onClose} style={{ marginLeft: 'auto', background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-muted, #707a8a)', fontSize: 18 }}>✕</button>
        </div>
        <div style={{ padding: '12px 12px 0' }}>
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Tìm kiếm"
            style={{ width: '100%', padding: '8px 12px', borderRadius: 8, border: '1px solid var(--primary, #fcd535)', background: 'var(--canvas-dark, #0b0e11)', color: 'inherit', fontSize: 13, boxSizing: 'border-box' }}
          />
        </div>
        <div style={{ display: 'flex', gap: 12, padding: '10px 16px 0', fontSize: 13, fontWeight: 700 }}>
          {tabs.map((g) => (
            <button
              key={g.key}
              onClick={() => setTab(g.key)}
              style={{
                background: 'none', border: 'none', cursor: 'pointer',
                color: tab === g.key ? 'var(--text-on-dark, #fff)' : 'var(--text-muted, #707a8a)',
                borderBottom: tab === g.key ? '2px solid var(--primary, #fcd535)' : '2px solid transparent',
                padding: '4px 2px',
              }}
            >
              {g.label}
            </button>
          ))}
        </div>
        <div style={{ overflowY: 'auto', padding: 12, display: 'flex', flexDirection: 'column', gap: 6 }}>
          {activeSymbol && (
            <button
              onClick={() => { onClear(); onClose(); }}
              style={{ textAlign: 'left', padding: '8px 10px', borderRadius: 6, border: '1px solid var(--trading-down, #f6465d)', background: 'transparent', color: 'var(--trading-down, #f6465d)', cursor: 'pointer', fontSize: 13, fontWeight: 700 }}
            >
              Gỡ so sánh ({activeSymbol})
            </button>
          )}
          {error && (
            <p style={{ fontSize: 12, color: 'var(--trading-down, #f6465d)', margin: 0 }}>
              Không tải được nến {error} — thử mã hoặc khung khác.
            </p>
          )}
          {list.map((c) => {
            const isActive = c.symbol === activeSymbol;
            return (
              <div
                key={c.symbol}
                style={{
                  padding: '8px 10px', borderRadius: 6,
                  background: isActive ? 'rgba(252,213,53,0.12)' : 'transparent',
                }}
              >
                <div style={{ fontSize: 13, fontWeight: 700 }}>{c.symbol}</div>
                <div style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)', marginBottom: 6 }}>{c.name}</div>
                <div style={{ display: 'flex', gap: 6 }}>
                  {(Object.keys(MODE_LABELS) as CompareMode[]).map((m) => (
                    <button
                      key={m}
                      onClick={() => { onPick(c.symbol, m); onClose(); }}
                      style={modeBtn(isActive && activeMode === m)}
                    >
                      {MODE_LABELS[m]}
                    </button>
                  ))}
                </div>
              </div>
            );
          })}
          {list.length === 0 && (
            <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>Không tìm thấy mã nào.</p>
          )}
        </div>
      </div>
    </div>
  );
};
