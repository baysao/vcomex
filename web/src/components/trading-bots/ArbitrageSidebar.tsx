/**
 * 16-19 — Right sidebar loại arbitrage: danh mục + APR/funding + form đầu tư.
 * Nút "Tạo" validate + toast, không POST backend.
 */
'use client';

import React, { useState } from 'react';
import { createBot, botAction } from '@/lib/tradingBotsApi';
import { AuthApiError } from '@/lib/authApi';
import { useAuth } from '@/context/AuthContext';

export function ArbitrageSidebar({ symbol }: { symbol: string }) {
  const { activeSubAccount } = useAuth();
  const [amount, setAmount] = useState('');
  const [entrySpread, setEntrySpread] = useState('-0,1');
  const [useSpread, setUseSpread] = useState(true);
  const [errors, setErrors] = useState<string[]>([]);
  const [toast, setToast] = useState('');

  const muted: React.CSSProperties = { fontSize: 11, color: 'var(--text-muted, #707a8a)' };
  const input: React.CSSProperties = {
    width: '100%', padding: '8px 10px', borderRadius: 8, fontSize: 13,
    border: '1px solid rgba(255,255,255,0.15)', background: 'transparent', color: 'inherit',
    fontVariantNumeric: 'tabular-nums', boxSizing: 'border-box',
  };
  const green: React.CSSProperties = { color: 'var(--trading-up, #0ecb81)', fontWeight: 700, fontVariantNumeric: 'tabular-nums' };

  const submit = () => {
    const errs: string[] = [];
    const amt = parseFloat(amount.replace(',', '.'));
    if (!(amt >= 202.5)) errs.push('Đầu tư tối thiểu 202,50 USDT.');
    if (useSpread) {
      const sp = parseFloat(entrySpread.replace(',', '.'));
      if (!(sp < 0)) errs.push('Chênh lệch vào lệnh phải âm (mua thấp hơn).');
    }
    setErrors(errs);
    if (errs.length > 0) { setToast(''); return; }
    const subNo = activeSubAccount?.subAccountNo ?? '';
    if (!subNo) { setErrors(['Chưa chọn tiểu khoản giao dịch.']); return; }
    const norm = (s: string) => s.replace(',', '.').trim();
    setToast('Đang tạo bot paper…');
    createBot({
      sub_account_no: subNo, type: 'arbitrage', symbol,
      direction: 'Neutral', leverage_x: 2,
      params: { amount: norm(amount), useEntrySpread: useSpread, entrySpreadPct: norm(entrySpread) },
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
        <strong style={{ fontSize: 14 }}>Bot KD chênh lệch giá</strong>
        <span style={muted}>🎧 📖 ⋯</span>
      </div>

      <div style={{ background: 'rgba(255,255,255,0.04)', borderRadius: 10, padding: 12 }}>
        <strong>1. Danh mục đầu tư ⓘ</strong>
        <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: 8, fontVariantNumeric: 'tabular-nums' }}>
          <span><span style={{ color: 'var(--trading-down, #f6465d)', fontWeight: 700 }}>S</span> BTCUSDT <span style={muted}>Vĩnh cửu</span> <span style={{ background: 'rgba(255,255,255,0.1)', borderRadius: 4, padding: '1px 5px', fontSize: 11 }}>2x 🔒</span></span>
          <span style={green}>81.000,0</span>
        </div>
        <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: 4, fontVariantNumeric: 'tabular-nums' }}>
          <span><span style={green}>B</span> BTC/USDT</span>
          <span style={green}>81.043,87</span>
        </div>
        <div style={{ display: 'flex', marginTop: 10, textAlign: 'center' }}>
          {[['APR 3 ngày', '2,63%'], ['APR 7 ngày', '2,01%'], ['APR 30 ngày', '3,73%']].map(([l, v]) => (
            <div key={l} style={{ flex: 1 }}>
              <div style={muted}>{l}</div>
              <div style={green}>{v}</div>
            </div>
          ))}
        </div>
        <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: 8 }}>
          <span>Funding Rate tiếp theo<br /><span style={muted}>Khoảng thời gian tối thiểu được đề xuất</span></span>
          <span style={{ textAlign: 'right', fontVariantNumeric: 'tabular-nums' }}>0,00145%<br /><span style={muted}>49 ngày ›</span></span>
        </div>
      </div>

      <strong>2. Đầu tư ⓘ</strong>
      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
        <input aria-label="Số tiền đầu tư" placeholder="≥202,50" value={amount} onChange={(e) => setAmount(e.target.value)} style={input} inputMode="decimal" />
        <span style={{ fontWeight: 700 }}>USDT</span>
      </div>
      <div style={{ display: 'flex', justifyContent: 'space-between' }}>
        <span style={muted}>Khả dụng ▾</span><span style={muted}>0,00 USDT 🪙</span>
      </div>
      <div style={{ display: 'flex', justifyContent: 'space-between' }}>
        <span>Quy mô vị thế ước tính<br /><span style={{ color: 'var(--primary, #fcd535)' }}>Mức phí</span></span>
        <span>--</span>
      </div>

      <label style={{ display: 'flex', gap: 8, alignItems: 'center', cursor: 'pointer', fontWeight: 700 }}>
        <input type="checkbox" checked={useSpread} onChange={(e) => setUseSpread(e.target.checked)} />
        Chênh lệch vào lệnh
      </label>
      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
        <input aria-label="Chênh lệch vào lệnh" value={entrySpread} onChange={(e) => setEntrySpread(e.target.value)} style={input} inputMode="decimal" disabled={!useSpread} />
        <span style={{ fontWeight: 700 }}>%</span>
      </div>
      <p style={{ ...muted, margin: 0 }}>Mức chênh lệch vào lệnh hiện tại <strong style={{ color: 'var(--text-body, #eaecef)' }}>-0,05%</strong></p>
      <p style={{ background: 'rgba(255,255,255,0.05)', borderRadius: 8, padding: 10, fontSize: 12, color: 'var(--text-muted, #707a8a)', margin: 0 }}>
        ⓘ Mức chênh lệch vào lệnh mà bạn đặt thấp hơn mức chênh lệch hiện tại. Vị thế sẽ mở ngay sau khi đặt lệnh.
      </p>

      {errors.length > 0 && (
        <ul style={{ color: 'var(--trading-down, #f6465d)', fontSize: 12, margin: 0, paddingLeft: 16 }}>
          {errors.map((e) => <li key={e}>{e}</li>)}
        </ul>
      )}
      {toast && <p style={{ color: 'var(--primary, #fcd535)', fontSize: 12 }}>{toast}</p>}
      <button onClick={submit} style={{ background: 'var(--primary, #fcd535)', color: 'var(--on-primary, #181a20)', border: 'none', borderRadius: 8, padding: 12, fontWeight: 700, cursor: 'pointer', fontSize: 14 }}>
        Tạo
      </button>
    </div>
  );
}
