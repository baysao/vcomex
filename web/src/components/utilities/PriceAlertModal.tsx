'use client';

import React, { useState } from 'react';
import { Bell, Volume2, Plus, Trash2, CheckCircle2, AlertCircle } from 'lucide-react';

export interface PriceAlert {
  id: string;
  contractCode: string;
  condition: 'ABOVE' | 'BELOW';
  targetPrice: number;
  note: string;
  active: boolean;
  createdAt: string;
}

const cardStyle: React.CSSProperties = {
  background: 'var(--surface-card-dark, #1e2329)',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-lg, 8px)', padding: 20,
  color: 'var(--text-on-dark, #ffffff)',
  display: 'flex', flexDirection: 'column', gap: 20,
};

const fieldLabel: React.CSSProperties = {
  display: 'block', color: 'var(--text-body, #eaecef)',
  marginBottom: 4, fontWeight: 500, fontSize: 12,
};

const darkInput: React.CSSProperties = {
  width: '100%', padding: '8px 12px', fontSize: 13,
  color: 'var(--text-on-dark, #ffffff)',
  background: 'var(--surface-elevated-dark, #2b3139)',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-md, 6px)',
};

export default function PriceAlertModal() {
  const [alerts, setAlerts] = useState<PriceAlert[]>([
    {
      id: 'ALT-01',
      contractCode: 'ZWEU24',
      condition: 'ABOVE',
      targetPrice: 600.0,
      note: 'Vọt đỉnh cản tâm lý',
      active: true,
      createdAt: '2026-09-25 09:30',
    },
    {
      id: 'ALT-02',
      contractCode: 'CLEV24',
      condition: 'BELOW',
      targetPrice: 70.0,
      note: 'Cắt lỗ vị thế Dầu thô',
      active: true,
      createdAt: '2026-09-24 14:15',
    },
  ]);

  const [contractCode, setContractCode] = useState<string>('ZWEU24');
  const [condition, setCondition] = useState<'ABOVE' | 'BELOW'>('ABOVE');
  const [targetPriceStr, setTargetPriceStr] = useState<string>('');
  const [note, setNote] = useState<string>('');
  const [soundEnabled, setSoundEnabled] = useState<boolean>(true);
  const [successMsg, setSuccessMsg] = useState<string>('');

  const playTestAudio = () => {
    try {
      const audioCtx = new (window.AudioContext || (window as any).webkitAudioContext)();
      const osc = audioCtx.createOscillator();
      const gain = audioCtx.createGain();
      osc.type = 'sine';
      osc.frequency.setValueAtTime(880, audioCtx.currentTime); // 880Hz pitch
      gain.gain.setValueAtTime(0.1, audioCtx.currentTime);
      osc.connect(gain);
      gain.connect(audioCtx.destination);
      osc.start();
      osc.stop(audioCtx.currentTime + 0.3); // 300ms sound beep
    } catch (e) {
      console.error('AudioContext error:', e);
    }
  };

  const handleAddAlert = (e: React.FormEvent) => {
    e.preventDefault();
    const targetPrice = parseFloat(targetPriceStr);
    if (isNaN(targetPrice) || targetPrice <= 0) return;

    const newAlert: PriceAlert = {
      id: `ALT-${Math.floor(10 + Math.random() * 90)}`,
      contractCode,
      condition,
      targetPrice,
      note: note || `Cảnh báo giá ${condition === 'ABOVE' ? '>' : '<'} ${targetPrice}`,
      active: true,
      createdAt: new Date().toISOString().substring(0, 16).replace('T', ' '),
    };

    setAlerts((prev) => [newAlert, ...prev]);
    setSuccessMsg(`Đã tạo cảnh báo giá cho ${contractCode} thành công!`);
    setTargetPriceStr('');
    setNote('');
  };

  const toggleActive = (id: string) => {
    setAlerts((prev) =>
      prev.map((a) => (a.id === id ? { ...a, active: !a.active } : a))
    );
  };

  const deleteAlert = (id: string) => {
    setAlerts((prev) => prev.filter((a) => a.id !== id));
  };

  return (
    <div style={cardStyle}>
      <div style={{
        display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <Bell style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
          <h2 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
            Cài Đặt Cảnh Báo Giá Chủ Động (Price Alerts - HDSD 3.4.2)
          </h2>
        </div>

        <button
          type="button"
          onClick={playTestAudio}
          style={{
            padding: '4px 12px', background: 'var(--surface-elevated-dark, #2b3139)',
            color: 'var(--text-on-dark, #ffffff)', fontSize: 12, fontWeight: 600,
            borderRadius: 'var(--radius-md, 6px)',
            display: 'flex', alignItems: 'center', gap: 4,
          }}
        >
          <Volume2 style={{ width: 16, height: 16, color: 'var(--trading-up, #0ecb81)' }} />
          <span>Thử Chuông Cảnh Báo</span>
        </button>
      </div>

      {successMsg && (
        <div style={{
          padding: 12, background: 'var(--trading-up-bg, rgba(14,203,129,0.12))',
          border: '1px solid var(--trading-up, #0ecb81)',
          borderRadius: 'var(--radius-md, 6px)',
          color: 'var(--trading-up, #0ecb81)', fontSize: 12,
          display: 'flex', alignItems: 'center', gap: 8,
        }}>
          <CheckCircle2 style={{ width: 16, height: 16, flexShrink: 0 }} />
          <span>{successMsg}</span>
        </div>
      )}

      {/* New Alert Form */}
      <form onSubmit={handleAddAlert} style={{
        padding: 16, background: 'var(--canvas-dark, #0b0e11)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-md, 6px)',
        display: 'flex', flexDirection: 'column', gap: 12, fontSize: 12,
      }}>
        <div style={{ fontWeight: 700, color: 'var(--primary, #fcd535)', display: 'flex', alignItems: 'center' }}>
          <Plus style={{ width: 16, height: 16, marginRight: 4 }} /> Thêm Cảnh Báo Giá Mới
        </div>

        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: 12 }}>
          <div>
            <label style={fieldLabel}>Hợp Đồng Phái Sinh</label>
            <select value={contractCode} onChange={(e) => setContractCode(e.target.value)} style={{ ...darkInput, fontWeight: 700 }}>
              <option value="ZWEU24">ZWEU24 (Lúa mì)</option>
              <option value="CLEV24">CLEV24 (Dầu thô WTI)</option>
              <option value="ZCEU24">ZCEU24 (Ngô)</option>
              <option value="ZSEU24">ZSEU24 (Đậu tương)</option>
            </select>
          </div>

          <div>
            <label style={fieldLabel}>Điều Kiện Cảnh Báo</label>
            <select
              value={condition}
              onChange={(e) => setCondition(e.target.value as 'ABOVE' | 'BELOW')}
              style={{ ...darkInput, fontWeight: 700 }}
            >
              <option value="ABOVE">Giá chạm hoặc vượt lên (≥)</option>
              <option value="BELOW">Giá chạm hoặc giảm xuống (≤)</option>
            </select>
          </div>

          <div>
            <label style={fieldLabel}>Giá Mục Tiêu</label>
            <input
              type="number"
              step="0.01"
              value={targetPriceStr}
              onChange={(e) => setTargetPriceStr(e.target.value)}
              placeholder="580.0"
              className="tabular-nums"
              style={{ ...darkInput, fontFamily: 'var(--font-mono)', fontWeight: 700 }}
            />
          </div>

          <div>
            <label style={fieldLabel}>Ghi Chú Nhắc Nhở</label>
            <input
              type="text"
              value={note}
              onChange={(e) => setNote(e.target.value)}
              placeholder="VD: Cắt lỗ / Chốt lời..."
              style={darkInput}
            />
          </div>
        </div>

        <div style={{ display: 'flex', justifyContent: 'flex-end', paddingTop: 4 }}>
          <button
            type="submit"
            style={{
              padding: '8px 16px', background: 'var(--primary, #fcd535)',
              color: 'var(--on-primary, #181a20)', fontWeight: 700,
              borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
            }}
          >
            Tạo Cảnh Báo
          </button>
        </div>
      </form>

      {/* Alert List */}
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <h3 style={{ fontSize: 12, fontWeight: 700, color: 'var(--text-muted, #707a8a)', textTransform: 'uppercase' }}>Danh Sách Cảnh Báo Đang Hoạt Động</h3>
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
          {alerts.map((alt) => (
            <div
              key={alt.id}
              style={{
                padding: 12, borderRadius: 'var(--radius-md, 6px)',
                display: 'flex', alignItems: 'center', justifyContent: 'space-between',
                fontSize: 12,
                background: 'var(--canvas-dark, #0b0e11)',
                border: '1px solid var(--hairline-on-dark, #2b3139)',
                opacity: alt.active ? 1 : 0.5,
              }}
            >
              <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                <Bell style={{
                  width: 16, height: 16,
                  color: alt.active ? 'var(--primary, #fcd535)' : 'var(--text-muted, #707a8a)',
                }} />
                <div>
                  <div style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', display: 'flex', alignItems: 'center', gap: 8 }}>
                    <span>{alt.contractCode}</span>
                    <span className="tabular-nums" style={{ color: 'var(--primary, #fcd535)', fontFamily: 'var(--font-mono)' }}>
                      {alt.condition === 'ABOVE' ? '≥' : '≤'} {alt.targetPrice.toFixed(1)}
                    </span>
                  </div>
                  <div style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>{alt.note}</div>
                </div>
              </div>

              <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                <button
                  type="button"
                  onClick={() => toggleActive(alt.id)}
                  style={{
                    padding: '2px 8px', borderRadius: 'var(--radius-sm, 4px)',
                    fontSize: 10, fontWeight: 700,
                    background: alt.active
                      ? 'var(--trading-up-bg, rgba(14,203,129,0.12))'
                      : 'var(--surface-elevated-dark, #2b3139)',
                    color: alt.active ? 'var(--trading-up, #0ecb81)' : 'var(--text-muted, #707a8a)',
                  }}
                >
                  {alt.active ? 'Đang Bật' : 'Đã Tắt'}
                </button>
                <button
                  type="button"
                  onClick={() => deleteAlert(alt.id)}
                  style={{ background: 'transparent', border: 'none', color: 'var(--trading-down, #f6465d)', cursor: 'pointer' }}
                  aria-label="Xóa cảnh báo"
                >
                  <Trash2 style={{ width: 16, height: 16 }} />
                </button>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
