/**
 * 16-19 — Right sidebar loại snowball: form thủ công theo ảnh.
 * Nút "Ký Điều khoản" validate + toast, không POST backend.
 */
'use client';

import React, { useState } from 'react';
import { createBot, botAction } from '@/lib/tradingBotsApi';
import { AuthApiError } from '@/lib/authApi';
import { useAuth } from '@/context/AuthContext';

export function SnowballSidebar({ symbol }: { symbol: string }) {
  const { activeSubAccount } = useAuth();
  const [side, setSide] = useState<'buy' | 'sell'>('buy');
  const [ratio, setRatio] = useState('20');
  const [leverage, setLeverage] = useState('5x');
  const [amount, setAmount] = useState('');
  const [autoClose, setAutoClose] = useState(true);
  const [advanced, setAdvanced] = useState(false);
  const [errors, setErrors] = useState<string[]>([]);
  const [toast, setToast] = useState('');

  const muted: React.CSSProperties = { fontSize: 11, color: 'var(--text-muted, #707a8a)' };
  const input: React.CSSProperties = {
    width: '100%', padding: '8px 10px', borderRadius: 8, fontSize: 13,
    border: '1px solid rgba(252,213,53,0.6)', background: 'transparent', color: 'inherit',
    fontVariantNumeric: 'tabular-nums', boxSizing: 'border-box',
  };

  const submit = () => {
    const errs: string[] = [];
    const r = parseFloat(ratio.replace(',', '.'));
    const amt = parseFloat(amount.replace(',', '.'));
    if (!(r > 0)) errs.push('Tỷ lệ phần trăm phải > 0.');
    if (!(amt >= 108.12)) errs.push('Số tiền tối thiểu 108,12 USDT.');
    setErrors(errs);
    if (errs.length > 0) { setToast(''); return; }
    const subNo = activeSubAccount?.subAccountNo ?? '';
    if (!subNo) { setErrors(['Chưa chọn tiểu khoản giao dịch.']); return; }
    const norm = (s: string) => s.replace(',', '.').trim();
    setToast('Đang tạo bot paper…');
    createBot({
      sub_account_no: subNo, type: 'snowball', symbol,
      direction: side === 'buy' ? 'BUY' : 'SELL',
      leverage_x: parseInt(leverage, 10) || 5,
      params: {
        side: side === 'buy' ? 'BUY' : 'SELL', ratioPct: norm(ratio),
        leverageX: parseInt(leverage, 10) || 5, amount: norm(amount), autoClose,
      },
      capital: norm(amount), call_pin: '',
    }).then((b) => botAction(b.id, 'start', subNo)
    ).then((b) => {
      setToast(`Đã tạo bot ${b.id} (paper) — xem ở Bot của tôi.`);
    }).catch((e) => {
      setToast('');
      setErrors([e instanceof AuthApiError ? e.message : 'Không tạo được bot.']);
    });
  };

  return (
    <div style={{ fontSize: 13, display: 'flex', flexDirection: 'column', gap: 10 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <strong style={{ fontSize: 14 }}>Vị thế Snowball</strong>
        <span style={muted}>📖 ⋯</span>
      </div>

      <div style={{ display: 'flex', borderRadius: 8, overflow: 'hidden', border: '1px solid rgba(255,255,255,0.15)' }}>
        {(['buy', 'sell'] as const).map((s) => (
          <button
            key={s}
            onClick={() => setSide(s)}
            style={{
              flex: 1, padding: 10, border: 'none', cursor: 'pointer', fontWeight: 700, fontSize: 13,
              background: side === s
                ? s === 'buy' ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)'
                : 'transparent',
              color: side === s ? '#fff' : 'var(--text-muted, #707a8a)',
            }}
          >
            {s === 'buy' ? 'Mua' : 'Bán'}
          </button>
        ))}
      </div>

      <strong>Thêm lệnh khi giá tăng</strong>
      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
        <input aria-label="Tỷ lệ phần trăm" value={ratio} onChange={(e) => setRatio(e.target.value)} style={{ ...input, borderColor: 'rgba(252,213,53,0.6)' }} inputMode="decimal" />
        <span style={{ fontWeight: 700 }}>20 %</span>
      </div>

      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <strong>Số tiền đầu tư</strong>
        <select aria-label="Đòn bẩy" value={leverage} onChange={(e) => setLeverage(e.target.value)} style={{ background: 'transparent', color: 'inherit', border: 'none', fontSize: 13, cursor: 'pointer' }}>
          <option>1x</option><option>3x</option><option>5x</option><option>10x</option>
        </select>
      </div>
      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
        <input aria-label="Số tiền" placeholder="Số tiền" value={amount} onChange={(e) => setAmount(e.target.value)} style={input} inputMode="decimal" />
        <span style={{ ...muted, whiteSpace: 'nowrap' }}>≥ 108,12 USDT</span>
      </div>

      <div style={{ display: 'flex', justifyContent: 'space-between' }}>
        <span>Đầu tư với đòn bẩy<br /><span style={muted}>Khả dụng</span></span>
        <span style={{ textAlign: 'right' }}>--<br /><span style={muted}>0,00 USDT 🔄</span></span>
      </div>

      <label style={{ display: 'flex', gap: 8, alignItems: 'flex-start', cursor: 'pointer' }}>
        <input type="checkbox" checked={autoClose} onChange={(e) => setAutoClose(e.target.checked)} />
        Tự động đóng khi đạt khung đòn bẩy
      </label>

      <button onClick={() => setAdvanced((a) => !a)} style={{ background: 'none', border: 'none', color: 'inherit', cursor: 'pointer', fontSize: 13, fontWeight: 700, textAlign: 'left', padding: 0 }}>
        Nâng cao (tùy chọn) {advanced ? '▴' : '▾'}
      </button>
      {advanced && <p style={muted}>Chưa có tùy chọn nâng cao.</p>}

      {errors.length > 0 && (
        <ul style={{ color: 'var(--trading-down, #f6465d)', fontSize: 12, margin: 0, paddingLeft: 16 }}>
          {errors.map((e) => <li key={e}>{e}</li>)}
        </ul>
      )}
      {toast && <p style={{ color: 'var(--primary, #fcd535)', fontSize: 12 }}>{toast}</p>}
      <button onClick={submit} style={{ background: 'var(--primary, #fcd535)', color: 'var(--on-primary, #181a20)', border: 'none', borderRadius: 8, padding: 12, fontWeight: 700, cursor: 'pointer', fontSize: 14 }}>
        Ký Điều khoản
      </button>
    </div>
  );
}
