/**
 * 16-19 — Right sidebar loại twap-futures: ticket TWAP theo ảnh.
 * Mua/Long + Bán/Short validate + toast, không POST backend. Nút phụ toast "sắp có".
 */
'use client';

import React, { useState } from 'react';
import { createBot, botAction } from '@/lib/tradingBotsApi';
import { AuthApiError } from '@/lib/authApi';
import { useAuth } from '@/context/AuthContext';

export function TwapSidebar({ symbol }: { symbol: string }) {
  const { activeSubAccount } = useAuth();

const PRESETS: { label: string; h: number; m: number }[] = [
  { label: '30ph', h: 0, m: 30 },
  { label: '1giờ', h: 1, m: 0 },
  { label: '6giờ', h: 6, m: 0 },
  { label: '12giờ', h: 12, m: 0 },
];

  const [hours, setHours] = useState('0');
  const [minutes, setMinutes] = useState('0');
  const [reduceOnly, setReduceOnly] = useState(false);
  const [toast, setToast] = useState('');

  const muted: React.CSSProperties = { fontSize: 11, color: 'var(--text-muted, #707a8a)' };
  const input: React.CSSProperties = {
    width: '100%', padding: '8px 10px', borderRadius: 8, fontSize: 13,
    border: '1px solid rgba(255,255,255,0.15)', background: 'transparent', color: 'inherit',
    fontVariantNumeric: 'tabular-nums', boxSizing: 'border-box',
  };
  const soon = () => setToast('Chức năng này sắp có.');

  const submit = (side: 'long' | 'short') => {
    const h = parseInt(hours, 10);
    const m = parseInt(minutes, 10);
    if (!((h > 0 || m > 0) && h >= 0 && m >= 0 && m < 60)) {
      setToast('Tổng thời gian phải > 0 (phút < 60).');
      return;
    }
    const subNo = activeSubAccount?.subAccountNo ?? '';
    if (!subNo) { setToast('Chưa chọn tiểu khoản giao dịch.'); return; }
    setToast('Đang tạo bot paper…');
    // TWAP không có vốn nhập — capital 0 (backend chỉ cấm âm, min nằm ở params).
    createBot({
      sub_account_no: subNo, type: 'twap-futures', symbol,
      direction: side === 'long' ? 'LONG' : 'SHORT',
      leverage_x: 20,
      params: { hours: h, minutes: m, reduceOnly },
      capital: '0.00', call_pin: '',
    }).then((b) => botAction(b.id, 'start', subNo)
    ).then((b) => {
      setToast(`Đã tạo bot ${b.id} (paper) — xem ở Bot của tôi.`);
    }).catch((e) => {
      setToast(e instanceof AuthApiError ? e.message : 'Không tạo được bot.');
    });
  };

  return (
    <div style={{ fontSize: 13, display: 'flex', flexDirection: 'column', gap: 10 }}>
      <div style={{ display: 'flex', gap: 8 }}>
        {['Cross', '20x', 'S'].map((p) => (
          <span key={p} style={{ background: 'rgba(255,255,255,0.08)', borderRadius: 6, padding: '4px 10px', fontSize: 12, fontWeight: 700 }}>{p}</span>
        ))}
      </div>

      <div style={{ display: 'flex', gap: 12, alignItems: 'center' }}>
        <span style={muted}>Giới hạn</span>
        <span style={muted}>Thị trường</span>
        <strong style={{ borderBottom: '2px solid var(--primary, #fcd535)', paddingBottom: 2 }}>TWAP</strong>
        <span style={{ ...muted, marginLeft: 'auto' }}>ⓘ ⋯</span>
      </div>

      <div style={{ display: 'flex', justifyContent: 'space-between' }}>
        <span style={muted}>Số dư khả dụng <strong style={{ color: 'var(--primary, #fcd535)' }}>0,00 USDC</strong> 🔄</span>
        <span style={muted}>✂</span>
      </div>

      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <strong>Tổng quy mô</strong>
        <span style={{ color: 'var(--primary, #fcd535)', fontWeight: 700 }}>PHÚT BTC ▾</span>
      </div>

      <strong>Tổng thời gian</strong>
      <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
        <input aria-label="Giờ" value={hours} onChange={(e) => setHours(e.target.value)} style={input} inputMode="numeric" />
        <span style={muted}>giờ</span>
        <input aria-label="Phút" value={minutes} onChange={(e) => setMinutes(e.target.value)} style={input} inputMode="numeric" />
        <span style={muted}>phút</span>
      </div>
      <div style={{ display: 'flex', gap: 8 }}>
        {PRESETS.map((p) => (
          <button key={p.label} onClick={() => { setHours(String(p.h)); setMinutes(String(p.m)); setToast(''); }}
            style={{ flex: 1, background: 'rgba(255,255,255,0.06)', border: 'none', color: 'inherit', borderRadius: 6, padding: 6, fontSize: 12, cursor: 'pointer' }}>
            {p.label}
          </button>
        ))}
      </div>

      <label style={{ display: 'flex', gap: 8, alignItems: 'center', cursor: 'pointer' }}>
        <input type="checkbox" checked={reduceOnly} onChange={(e) => setReduceOnly(e.target.checked)} />
        Lệnh chỉ giảm
      </label>

      <div style={{ display: 'flex', gap: 8 }}>
        <button onClick={() => submit('long')} style={{ flex: 1, background: 'var(--trading-up, #0ecb81)', color: '#fff', border: 'none', borderRadius: 8, padding: 10, fontWeight: 700, cursor: 'pointer' }}>
          Mua/Long
        </button>
        <button onClick={() => submit('short')} style={{ flex: 1, background: 'var(--trading-down, #f6465d)', color: '#fff', border: 'none', borderRadius: 8, padding: 10, fontWeight: 700, cursor: 'pointer' }}>
          Bán/Short
        </button>
      </div>
      <div style={{ display: 'flex', justifyContent: 'space-between', ...muted }}>
        <span>Chi phí <strong style={{ color: 'var(--text-body, #eaecef)' }}>0,00 USDC</strong><br />Tối đa <strong style={{ color: 'var(--text-body, #eaecef)' }}>0,000 BTC</strong></span>
        <span style={{ textAlign: 'right' }}>Chi phí <strong style={{ color: 'var(--text-body, #eaecef)' }}>0,00 USDC</strong><br />Tối đa <strong style={{ color: 'var(--text-body, #eaecef)' }}>0,000 BTC</strong></span>
      </div>

      <span style={muted}>📖 Hướng dẫn về TWAP</span>
      <div style={{ background: 'rgba(255,255,255,0.04)', borderRadius: 8, padding: 10, display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div style={{ display: 'flex', gap: 8 }}><span>🪙</span><span style={{ fontSize: 12 }}>Giao dịch Hợp đồng Tương lai với tài sản linh hoạt USDC <span style={{ float: 'right', cursor: 'pointer' }} onClick={soon}>✕</span></span></div>
        <div style={{ display: 'flex', gap: 8 }}><span>🪙</span><span style={{ fontSize: 12 }}>Hợp đồng USDC-M không mất phí maker <span style={{ float: 'right', cursor: 'pointer' }} onClick={soon}>✕</span></span></div>
      </div>

      <div style={{ background: 'rgba(255,255,255,0.04)', borderRadius: 8, padding: 10, fontSize: 12 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between' }}><span>Tỉ số margin<br />Tỉ số margin<br />Margin duy trì<br />Số dư margin</span>
          <span style={{ textAlign: 'right', fontVariantNumeric: 'tabular-nums' }}><br />0,00% 🟢📖 <span style={{ color: 'var(--trading-up, #0ecb81)' }}>0.00%</span><br />0,0000 USDC<br />0,0000 USDC</span></div>
        <p style={{ textAlign: 'center', color: 'var(--primary, #fcd535)', margin: '8px 0 0' }}>Chế độ một tài sản</p>
      </div>

      {toast && <p style={{ color: 'var(--primary, #fcd535)', fontSize: 12 }}>{toast}</p>}
      <p style={{ background: 'rgba(252,213,53,0.08)', borderRadius: 8, padding: 10, fontSize: 12, margin: 0 }}>
        ⓘ Để bắt đầu giao dịch, vui lòng chuyển tài sản vào tài khoản Futures của bạn.
      </p>
      <div style={{ display: 'flex', gap: 8 }}>
        {['Chuyển tiền', 'Mua tiền mã hoá', 'Swap'].map((b) => (
          <button key={b} onClick={soon} style={{ flex: 1, background: 'rgba(255,255,255,0.08)', border: 'none', color: 'inherit', borderRadius: 6, padding: 8, fontSize: 12, cursor: 'pointer' }}>
            {b}
          </button>
        ))}
      </div>
    </div>
  );
}
