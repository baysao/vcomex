'use client';

import React, { useState } from 'react';

export interface TimeTarget {
  single?: number; // unix giây — cuộn tới nến gần nhất
  from?: number; // unix giây — đầu khoảng
  to?: number; // unix giây — cuối khoảng
}

/** Tùy chọn ghim mốc xem (tab Neo). Persist localStorage, time chốt lúc Xác nhận. */
export interface AnchorPrefs {
  enabled: boolean;
  point: 'day' | 'hour' | 'minute';
  showLine: boolean;
  keepRange: boolean;
}

export const ANCHOR_POINT_LABELS: Record<AnchorPrefs['point'], string> = {
  day: 'Ngày',
  hour: 'Giờ',
  minute: 'Phút',
};

interface TimeToolsPopupProps {
  open: boolean;
  initialAnchor: AnchorPrefs;
  onApply: (t: TimeTarget, anchor?: AnchorPrefs) => void;
  onClose: () => void;
}

function toUnixSeconds(v: string): number | null {
  if (!v) return null;
  const ms = Date.parse(v);
  return Number.isNaN(ms) ? null : Math.floor(ms / 1000);
}

/**
 * 07-39 Task 1 — Popup công cụ thời gian (ảnh mẫu user):
 * tabs "Chuyển đến Ngày" / "Khoảng thời gian", datetime-local + Xác nhận/Đóng.
 * KHÔNG tab Neo (không rõ nghĩa), KHÔNG lưu mẫu.
 */
export const TimeToolsPopup: React.FC<TimeToolsPopupProps> = ({ open, initialAnchor, onApply, onClose }) => {
  const [tab, setTab] = useState<'single' | 'range' | 'anchor'>('single');
  const [single, setSingle] = useState('');
  const [from, setFrom] = useState('');
  const [to, setTo] = useState('');
  const [anchor, setAnchor] = useState<AnchorPrefs>(initialAnchor);
  const [error, setError] = useState<string | null>(null);

  if (!open) return null;

  const inputStyle: React.CSSProperties = {
    width: '100%', padding: '8px 10px', borderRadius: 6,
    border: '1px solid var(--hairline-on-dark, #2b3139)',
    background: 'var(--canvas-dark, #0b0e11)', color: 'inherit', fontSize: 13,
    colorScheme: 'dark',
  };

  const apply = () => {
    setError(null);
    if (tab === 'anchor') {
      onApply({}, anchor);
      onClose();
      return;
    }
    if (tab === 'single') {
      const t = toUnixSeconds(single);
      if (t === null) {
        setError('Chọn ngày giờ hợp lệ.');
        return;
      }
      onApply({ single: t });
      onClose();
      return;
    }
    const f = toUnixSeconds(from);
    const t = toUnixSeconds(to);
    if (f === null || t === null) {
      setError('Nhập đủ Từ và Đến.');
      return;
    }
    if (f >= t) {
      setError('“Từ” phải trước “Đến”.');
      return;
    }
    onApply({ from: f, to: t });
    onClose();
  };

  return (
    <div
      onClick={onClose}
      style={{ position: 'fixed', inset: 0, zIndex: 50, backgroundColor: 'rgba(0,0,0,0.6)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        style={{ width: 420, maxWidth: '94vw', backgroundColor: 'var(--surface-card-dark, #1e2329)', borderRadius: 12, border: '1px solid var(--hairline-on-dark, #2b3139)', overflow: 'hidden' }}
      >
        <div style={{ display: 'flex', alignItems: 'center', padding: '12px 16px', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
          {(['single', 'range', 'anchor'] as const).map((t) => (
            <button
              key={t}
              onClick={() => { setTab(t); setError(null); if (t === 'anchor') setAnchor({ ...initialAnchor }); }}
              style={{
                background: 'none', border: 'none', cursor: 'pointer', fontSize: 14, fontWeight: 700,
                color: tab === t ? 'var(--text-on-dark, #fff)' : 'var(--text-muted, #707a8a)',
                borderBottom: tab === t ? '2px solid var(--primary, #fcd535)' : '2px solid transparent',
                padding: '4px 12px',
              }}
            >
              {t === 'single' ? 'Chuyển đến Ngày' : t === 'range' ? 'Khoảng thời gian' : 'Neo thời gian'}
            </button>
          ))}
          <button onClick={onClose} style={{ marginLeft: 'auto', background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-muted, #707a8a)', fontSize: 18 }}>✕</button>
        </div>
        <div style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 12 }}>
          {tab === 'single' ? (
            <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 6 }}>
              Ngày giờ (giờ địa phương)
              <input type="datetime-local" value={single} onChange={(e) => setSingle(e.target.value)} style={inputStyle} />
            </label>
          ) : tab === 'range' ? (
            <>
              <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 6 }}>
                Từ
                <input type="datetime-local" value={from} onChange={(e) => setFrom(e.target.value)} style={inputStyle} />
              </label>
              <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 6 }}>
                Đến
                <input type="datetime-local" value={to} onChange={(e) => setTo(e.target.value)} style={inputStyle} />
              </label>
            </>
          ) : (
            <>
              <label style={{ fontSize: 13, fontWeight: 700, display: 'flex', alignItems: 'center', gap: 8 }}>
                Neo thời gian
                <input
                  type="checkbox"
                  checked={anchor.enabled}
                  onChange={(e) => setAnchor({ ...anchor, enabled: e.target.checked })}
                  style={{ marginLeft: 'auto', width: 36, height: 20, accentColor: 'var(--primary, #fcd535)' }}
                />
              </label>
              <p style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)', margin: 0 }}>
                Neo vào thời gian trên biểu đồ khi chuyển đổi giữa các khoảng thời gian
              </p>
              <label style={{ fontSize: 12, display: 'flex', alignItems: 'center', gap: 8 }}>
                Điểm neo
                <select
                  value={anchor.point}
                  onChange={(e) => setAnchor({ ...anchor, point: e.target.value as AnchorPrefs['point'] })}
                  style={{ ...inputStyle, width: 'auto', marginLeft: 'auto' }}
                >
                  {(Object.keys(ANCHOR_POINT_LABELS) as AnchorPrefs['point'][]).map((p) => (
                    <option key={p} value={p}>{ANCHOR_POINT_LABELS[p]}</option>
                  ))}
                </select>
              </label>
              <label style={{ fontSize: 13, fontWeight: 700, display: 'flex', alignItems: 'center', gap: 8 }}>
                Dây neo
                <input
                  type="checkbox"
                  checked={anchor.showLine}
                  onChange={(e) => setAnchor({ ...anchor, showLine: e.target.checked })}
                  style={{ marginLeft: 'auto', width: 36, height: 20, accentColor: 'var(--primary, #fcd535)' }}
                />
              </label>
              <p style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)', margin: 0 }}>
                Đánh dấu thời gian neo trên biểu đồ bằng một đường thẳng đứng
              </p>
              <label style={{ fontSize: 13, fontWeight: 700, display: 'flex', alignItems: 'center', gap: 8 }}>
                Trong các token
                <input
                  type="checkbox"
                  checked={anchor.keepRange}
                  onChange={(e) => setAnchor({ ...anchor, keepRange: e.target.checked })}
                  style={{ marginLeft: 'auto', width: 36, height: 20, accentColor: 'var(--primary, #fcd535)' }}
                />
              </label>
              <p style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)', margin: 0 }}>
                Giữ nguyên phạm vi biểu đồ trên màn hình khi chuyển đổi giữa các ký hiệu
              </p>
            </>
          )}
          {error && <p style={{ fontSize: 12, color: 'var(--trading-down, #f6465d)', margin: 0 }}>{error}</p>}
          <div style={{ display: 'flex', gap: 12 }}>
            <button
              onClick={onClose}
              style={{ flex: 1, padding: '10px 0', borderRadius: 6, border: 'none', cursor: 'pointer', fontWeight: 700, fontSize: 14, backgroundColor: 'var(--hairline-on-dark, #2b3139)', color: '#fff' }}
            >
              Đóng
            </button>
            <button
              onClick={apply}
              style={{ flex: 1, padding: '10px 0', borderRadius: 6, border: 'none', cursor: 'pointer', fontWeight: 700, fontSize: 14, backgroundColor: 'var(--primary, #fcd535)', color: '#0b0e11' }}
            >
              Xác nhận
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};
