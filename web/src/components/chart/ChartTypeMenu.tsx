'use client';

import React from 'react';

export type ChartKind = 'candle' | 'line' | 'bars' | 'area';

interface ChartTypeMenuProps {
  open: boolean;
  value: ChartKind;
  onPick: (k: ChartKind) => void;
  onClose: () => void;
}

const ITEMS: { id: ChartKind; label: string }[] = [
  { id: 'candle', label: 'Nến' },
  { id: 'line', label: 'Đường' },
  { id: 'bars', label: 'Thanh' },
  { id: 'area', label: 'Vùng' },
];

/**
 * 07-40 Task 1 — Dropdown kiểu nến (ảnh mẫu user): Nến/Đường/Thanh/Vùng + checkmark.
 * Text-only (không icon font lạ) — checkmark dòng active.
 */
export const ChartTypeMenu: React.FC<ChartTypeMenuProps> = ({ open, value, onPick, onClose }) => {
  if (!open) return null;
  return (
    <>
      <div onClick={onClose} style={{ position: 'fixed', inset: 0, zIndex: 40 }} />
      <div style={{
        position: 'absolute', top: '100%', left: 0, zIndex: 41, minWidth: 150,
        backgroundColor: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 10,
        padding: 6, display: 'flex', flexDirection: 'column', gap: 2,
        boxShadow: '0 8px 24px rgba(0,0,0,0.5)',
      }}>
        {ITEMS.map((it) => (
          <button
            key={it.id}
            onClick={() => { onPick(it.id); onClose(); }}
            style={{
              display: 'flex', alignItems: 'center', gap: 8, padding: '8px 10px', borderRadius: 6,
              border: 'none', cursor: 'pointer', fontSize: 13,
              background: value === it.id ? 'rgba(252,213,53,0.12)' : 'transparent',
              color: 'var(--text-on-dark, #fff)', fontWeight: value === it.id ? 700 : 400,
            }}
          >
            <span style={{ flex: 1, textAlign: 'left' }}>{it.label}</span>
            {value === it.id && <span style={{ color: 'var(--primary, #fcd535)' }}>✓</span>}
          </button>
        ))}
      </div>
    </>
  );
};
