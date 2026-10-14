/**
 * 16-06 — modal cấu hình subscribe copy-trade.
 *
 * Gửi đúng decimal-strings backend yêu cầu (`copy_handler.go` Subscribe).
 * CallPIN là password input, không log, không persist.
 */
'use client';

import React, { useState } from 'react';
import { subscribeCopy, CopyMaster, CopySubMode } from '@/lib/copyApi';
import { AuthApiError } from '@/lib/authApi';

interface Props {
  master: CopyMaster;
  followerSubNo: string;
  onClose: () => void;
  onDone: (subId: string) => void;
}

export function CopySetupModal({ master, followerSubNo, onClose, onDone }: Props) {
  const [mode, setMode] = useState<CopySubMode>('RATIO');
  const [amount, setAmount] = useState('0.01');
  const [equity, setEquity] = useState('');
  const [slippage, setSlippage] = useState('50');
  const [csl, setCsl] = useState('');
  const [pin, setPin] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const canSubmit =
    followerSubNo !== '' && amount.trim() !== '' && pin.trim() !== '' && !loading;

  const submit = async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await subscribeCopy({
        master_id: master.master_id,
        follower_sub_no: followerSubNo,
        mode,
        amount: amount.trim(),
        equity: equity.trim(),
        max_slippage_bps: slippage.trim(),
        csl_pct: csl.trim(),
        call_pin: pin,
      });
      onDone(res.sub_id);
    } catch (e) {
      setError(e instanceof AuthApiError ? e.message : 'Không rõ nguyên do');
    } finally {
      setLoading(false);
    }
  };

  const inputStyle: React.CSSProperties = {
    width: '100%', padding: '8px 10px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)',
    backgroundColor: 'var(--canvas-dark, #0b0e11)', color: 'var(--text-on-dark, #ffffff)', fontSize: 13,
    fontVariantNumeric: 'tabular-nums',
  };

  return (
    <div style={{
      position: 'fixed', inset: 0, backgroundColor: 'rgba(0,0,0,0.75)',
      display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 1000,
    }}>
      <div style={{
        width: 420, maxWidth: '92vw', backgroundColor: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 12, padding: 20,
        display: 'flex', flexDirection: 'column', gap: 12, color: 'var(--text-on-dark, #ffffff)',
      }}>
        <h3 style={{ fontSize: 15, fontWeight: 700 }}>Sao chép {master.master_id}</h3>
        {followerSubNo === '' && (
          <p style={{ fontSize: 12, color: 'var(--trading-down, #f6465d)' }}>
            Chưa có tiểu khoản hoạt động — hãy đăng nhập và chọn tiểu khoản trước.
          </p>
        )}
        <div style={{ display: 'flex', gap: 8 }}>
          {(['RATIO', 'FIXED'] as const).map((m) => (
            <button key={m} onClick={() => setMode(m)}
              style={{
                flex: 1, padding: '8px 0', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)',
                cursor: 'pointer', fontWeight: 700, fontSize: 13,
                backgroundColor: mode === m ? 'var(--primary, #fcd535)' : 'transparent',
                color: mode === m ? '#181a20' : 'inherit',
              }}>
              {m === 'RATIO' ? 'Theo tỉ lệ' : 'Cố định'}
            </button>
          ))}
        </div>
        <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
          {mode === 'RATIO' ? 'Tỉ lệ (ví dụ 0.01 = 1% equity master)' : 'Số tiền cố định mỗi lệnh (decimal)'}
          <input value={amount} onChange={(e) => setAmount(e.target.value)} inputMode="decimal" style={inputStyle} />
        </label>
        {mode === 'FIXED' && (
          <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
            Equity của bạn (decimal, để tính sức chịu)
            <input value={equity} onChange={(e) => setEquity(e.target.value)} inputMode="decimal" placeholder="vd 1000.0000" style={inputStyle} />
          </label>
        )}
        <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
          Trượt giá tối đa (bps, mặc định 50 — quá ngưỡng thì skip, 3 lần thì pause)
          <input value={slippage} onChange={(e) => setSlippage(e.target.value)} inputMode="decimal" style={inputStyle} />
        </label>
        <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
          Copy Stop-Loss % (tùy chọn)
          <input value={csl} onChange={(e) => setCsl(e.target.value)} inputMode="decimal" placeholder="vd 10" style={inputStyle} />
        </label>
        <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
          Call PIN tiểu khoản {followerSubNo || '—'}
          <input type="password" value={pin} onChange={(e) => setPin(e.target.value)} style={inputStyle} />
        </label>
        {error && <p style={{ fontSize: 12, color: 'var(--trading-down, #f6465d)' }}>{error}</p>}
        <div style={{ display: 'flex', gap: 8 }}>
          <button onClick={onClose} disabled={loading}
            style={{ flex: 1, padding: '10px 0', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'transparent', color: 'inherit', fontSize: 13, cursor: 'pointer' }}>
            Hủy
          </button>
          <button onClick={submit} disabled={!canSubmit}
            style={{
              flex: 2, padding: '10px 0', borderRadius: 6, border: 'none', fontWeight: 700, fontSize: 14,
              cursor: canSubmit ? 'pointer' : 'not-allowed', color: '#181a20',
              backgroundColor: canSubmit ? 'var(--primary, #fcd535)' : 'var(--hairline-on-dark, #2b3139)',
            }}>
            {loading ? 'Đang gửi…' : 'Xác nhận sao chép (paper)'}
          </button>
        </div>
      </div>
    </div>
  );
}
