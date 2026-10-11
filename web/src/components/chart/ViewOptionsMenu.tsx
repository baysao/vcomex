'use client';

import React, { useState } from 'react';

export interface ViewLayers {
  quickOrder: boolean;
  pending: boolean;
  history: boolean;
  avgPrice: boolean;
  alerts: boolean;
  priceLine: boolean;
  scale: boolean;
  focus: boolean;
  preview: boolean;
}

export const DEFAULT_LAYERS: ViewLayers = {
  quickOrder: true,
  pending: true,
  history: false,
  avgPrice: true,
  alerts: true,
  priceLine: true,
  scale: true,
  focus: true,
  preview: true,
};

export interface PriceAlert {
  id: string;
  price: number;
}

const ITEMS: { id: keyof ViewLayers; label: string }[] = [
  { id: 'quickOrder', label: 'Lệnh nhanh' },
  { id: 'pending', label: 'Lệnh chờ' },
  { id: 'history', label: 'Lịch sử khớp' },
  { id: 'avgPrice', label: 'Giá trung bình' },
  { id: 'alerts', label: 'Cảnh báo giá' },
  { id: 'priceLine', label: 'Đường giá' },
  { id: 'scale', label: 'Thang đo' },
  { id: 'focus', label: 'Tiêu điểm' },
  { id: 'preview', label: 'Dòng preview' },
];

interface ViewOptionsMenuProps {
  open: boolean;
  layers: ViewLayers;
  onToggle: (k: keyof ViewLayers) => void;
  alerts: PriceAlert[];
  onAddAlert: () => void;
  onRemoveAlert: (id: string) => void;
  onClose: () => void;
}

/**
 * 07-40 Task 3 — Menu bánh răng 9 tùy chọn hiển thị + panel con Cảnh báo giá
 * (list + thêm tại giá hiện tại + xóa). Dropdown checklist, text-only.
 */
export const ViewOptionsMenu: React.FC<ViewOptionsMenuProps> = ({
  open, layers, onToggle, alerts, onAddAlert, onRemoveAlert, onClose,
}) => {
  const [showAlerts, setShowAlerts] = useState(false);

  if (!open) return null;

  return (
    <>
      <div onClick={onClose} style={{ position: 'fixed', inset: 0, zIndex: 40 }} />
      <div style={{
        position: 'absolute', top: '100%', right: 0, zIndex: 41, width: 250,
        backgroundColor: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 10,
        padding: 6, display: 'flex', flexDirection: 'column', gap: 2,
        boxShadow: '0 8px 24px rgba(0,0,0,0.5)',
      }}>
        {ITEMS.map((it) => (
          <div key={it.id}>
            <button
              onClick={() => {
                if (it.id === 'alerts') setShowAlerts((v) => !v);
                else onToggle(it.id);
              }}
              style={{
                display: 'flex', alignItems: 'center', gap: 8, padding: '8px 10px', borderRadius: 6,
                border: 'none', cursor: 'pointer', fontSize: 13, width: '100%',
                background: 'transparent', color: 'var(--text-on-dark, #fff)',
              }}
            >
              <input
                type="checkbox"
                checked={layers[it.id]}
                onChange={() => onToggle(it.id)}
                onClick={(e) => e.stopPropagation()}
              />
              <span style={{ flex: 1, textAlign: 'left' }}>{it.label}</span>
              {it.id === 'alerts' && <span style={{ color: 'var(--text-muted, #707a8a)' }}>{showAlerts ? '▾' : '›'}</span>}
            </button>
            {it.id === 'alerts' && showAlerts && (
              <div style={{ padding: '4px 10px 8px 30px', display: 'flex', flexDirection: 'column', gap: 6 }}>
                {alerts.length === 0 && (
                  <span style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>Chưa có cảnh báo nào.</span>
                )}
                {alerts.map((a) => (
                  <div key={a.id} style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12 }} className="tabular-nums">
                    <span style={{ flex: 1 }}>{a.price}</span>
                    <button
                      onClick={() => onRemoveAlert(a.id)}
                      style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-muted, #707a8a)', fontSize: 14 }}
                      title="Xóa cảnh báo"
                    >
                      ✕
                    </button>
                  </div>
                ))}
                <button
                  onClick={onAddAlert}
                  style={{
                    padding: '6px 0', borderRadius: 6, border: '1px dashed var(--hairline-on-dark, #2b3139)',
                    background: 'none', cursor: 'pointer', fontSize: 12, fontWeight: 700,
                    color: 'var(--primary, #fcd535)',
                  }}
                >
                  + Thêm tại giá hiện tại
                </button>
              </div>
            )}
          </div>
        ))}
      </div>
    </>
  );
};
