/**
 * 16-09 — Trang cài đặt sao chép theo master (mẫu Binance copy-setting).
 *
 * Full-page của flow modal 16-06: panel master + form đầy đủ + giải thích guard.
 * Param: `?masterId=` chính, `?portfolioId=` (Binance) map về cùng. Master resolve
 * bằng leaderboard lọc client (backend chưa có GET-by-id — xem comment dưới).
 */
'use client';

import React, { Suspense, useEffect, useState } from 'react';
import Link from 'next/link';
import { useSearchParams } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import { fetchLeaderboard, subscribeCopy, CopyMaster, CopySubMode } from '@/lib/copyApi';
import { AuthApiError } from '@/lib/authApi';

type PageStatus = 'loading' | 'ready' | 'error';

function CopySettingInner() {
  const params = useSearchParams();
  // 16-09: `portfolioId` là key của Binance (?portfolioId=5224...); FCom key là
  // master_id. Nhận cả hai, cùng map về master cần copy.
  const masterId = params.get('masterId') ?? params.get('portfolioId') ?? '';
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const { activeSubAccount } = useAuth();
  const followerSubNo = activeSubAccount?.subAccountNo ?? '';

  const [status, setStatus] = useState<PageStatus>('loading');
  const [error, setError] = useState('');
  const [master, setMaster] = useState<CopyMaster | null>(null);

  const [mode, setMode] = useState<CopySubMode>('RATIO');
  const [amount, setAmount] = useState('0.01');
  const [equity, setEquity] = useState('');
  const [slippage, setSlippage] = useState('50');
  const [csl, setCsl] = useState('');
  const [pin, setPin] = useState('');
  const [sending, setSending] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);
  const [doneSubId, setDoneSubId] = useState<string | null>(null);

  useEffect(() => {
    if (masterId.trim() === '') {
      setError('Thiếu mã master — quay lại discovery để chọn.');
      setStatus('error');
      return;
    }
    (async () => {
      try {
        const rows = await fetchLeaderboard();
        const found = rows.find((m) => m.master_id === masterId.trim()) ?? null;
        if (!found) {
          setError(`Không tìm thấy master "${masterId.trim()}" trong danh sách được duyệt.`);
          setStatus('error');
          return;
        }
        setMaster(found);
        setStatus('ready');
      } catch (e) {
        setError(e instanceof AuthApiError ? e.message : 'Không rõ nguyên do');
        setStatus('error');
      }
    })();
  }, [masterId]);

  const canSubmit =
    status === 'ready' && master !== null &&
    followerSubNo !== '' && amount.trim() !== '' && pin.trim() !== '' && !sending;

  const submit = async () => {
    if (!master) return;
    setSending(true);
    setFormError(null);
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
      setDoneSubId(res.sub_id);
    } catch (e) {
      setFormError(e instanceof AuthApiError ? e.message : 'Không rõ nguyên do');
    } finally {
      setSending(false);
    }
  };

  const inputStyle: React.CSSProperties = {
    width: '100%', padding: '8px 10px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)',
    backgroundColor: 'var(--canvas-dark, #0b0e11)', color: 'var(--text-on-dark, #ffffff)', fontSize: 13,
    fontVariantNumeric: 'tabular-nums',
  };

  return (
    <div style={{
      minHeight: '100vh', background: 'var(--canvas-dark, #0b0e11)',
      color: 'var(--text-on-dark, #ffffff)', display: 'flex', flexDirection: 'column',
      fontFamily: 'var(--font-text)',
    }}>
      <AccountHeader
        account={account}
        wsLatencyMs={wsLatencyMs}
        wsConnected={wsConnected}
        onOpenHotkeysModal={() => {}}
      />

      <main style={{ flex: 1, padding: 24, paddingBottom: 76, maxWidth: 1280, width: '100%', margin: '0 auto', display: 'flex', flexDirection: 'column', gap: 24 }}>
        <div style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 16 }}>
          <h1 style={{ fontSize: 20, fontWeight: 700 }}>Cài Đặt Sao Chép</h1>
          <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
            Paper-only — lệnh follower nở từ master qua fan-out idempotent, không lệnh thật
          </p>
        </div>

        {status === 'loading' && <p style={{ fontSize: 13 }}>Đang tải thông tin master…</p>}
        {status === 'error' && (
          <div className="panel-card" style={{ padding: 16, display: 'flex', gap: 8, alignItems: 'center' }}>
            <p style={{ fontSize: 13, color: 'var(--trading-down, #f6465d)' }}>{error}</p>
            <Link href="/copy-trading" style={{ fontSize: 13, color: 'var(--primary, #fcd535)' }}>Về discovery</Link>
          </div>
        )}

        {status === 'ready' && master && (
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 2fr', gap: 1, backgroundColor: 'var(--hairline-on-dark, #2b3139)', border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 8, overflow: 'hidden' }}>
            <section className="panel-card" style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 8 }}>
              <h2 style={{ fontSize: 15, fontWeight: 700 }}>{master.master_id}</h2>
              <p style={{ fontSize: 12 }}>Symbol: {master.symbol}</p>
              <p style={{ fontSize: 12 }}>Strategy: {master.strategy_id || '—'}</p>
              <p style={{ fontSize: 12, fontVariantNumeric: 'tabular-nums' }}>Score: {master.score ?? '—'}</p>
              <p style={{ fontSize: 12 }}>Trạng thái: {master.status}</p>
              <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                PNL/ROI/MDD/AUM theo mẫu Binance — chưa có nguồn (cần aggregate lịch sử fill, backlog) nên không hiện số.
              </p>
            </section>

            <section className="panel-card" style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 12 }}>
              {doneSubId ? (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                  <p style={{ fontSize: 13, color: 'var(--trading-up, #0ecb81)' }}>
                    Đã đăng ký sao chép {master.master_id} — mã {doneSubId} (paper-only).
                  </p>
                  <div style={{ display: 'flex', gap: 12 }}>
                    <Link href="/copy-trading" style={{ fontSize: 13, color: 'var(--primary, #fcd535)' }}>Tìm master khác</Link>
                  </div>
                </div>
              ) : (
                <>
                  <div style={{ display: 'flex', gap: 8 }}>
                    {(['RATIO', 'FIXED'] as const).map((m) => (
                      <button key={m} onClick={() => setMode(m)}
                        style={{
                          flex: 1, padding: '8px 0', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)',
                          cursor: 'pointer', fontWeight: 700, fontSize: 13,
                          backgroundColor: mode === m ? 'var(--primary, #fcd535)' : 'transparent',
                          color: mode === m ? '#181a20' : 'inherit',
                        }}>
                        {m === 'RATIO' ? 'Tỷ lệ cố định' : 'Số tiền cố định'}
                      </button>
                    ))}
                  </div>
                  <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                    Tỉ lệ tính theo equity master; số tiền cố định tính theo mỗi lệnh master.
                  </p>
                  <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
                    {mode === 'RATIO' ? 'Tỉ lệ (ví dụ 0.01 = 1%)' : 'Số tiền mỗi lệnh (decimal)'}
                    <input value={amount} onChange={(e) => setAmount(e.target.value)} inputMode="decimal" style={inputStyle} />
                  </label>
                  {mode === 'FIXED' && (
                    <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
                      Equity của bạn (decimal)
                      <input value={equity} onChange={(e) => setEquity(e.target.value)} inputMode="decimal" placeholder="vd 1000.0000" style={inputStyle} />
                    </label>
                  )}
                  <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
                    Trượt giá tối đa (bps, mặc định 50)
                    <input value={slippage} onChange={(e) => setSlippage(e.target.value)} inputMode="decimal" style={inputStyle} />
                  </label>
                  <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
                    Copy Stop-Loss % (tùy chọn)
                    <input value={csl} onChange={(e) => setCsl(e.target.value)} inputMode="decimal" placeholder="vd 10" style={inputStyle} />
                  </label>
                  <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                    Guard paper: giá trượt quá ngưỡng thì skip (không đuổi); skip 3 lần liên tiếp tự pause + báo; CSL flatten toàn bộ legs và detach.
                  </p>
                  <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
                    Call PIN tiểu khoản {followerSubNo || '—'}
                    <input type="password" value={pin} onChange={(e) => setPin(e.target.value)} style={inputStyle} />
                  </label>
                  {followerSubNo === '' && (
                    <p style={{ fontSize: 12, color: 'var(--trading-down, #f6465d)' }}>
                      Chưa có tiểu khoản hoạt động — hãy đăng nhập và chọn tiểu khoản trước.
                    </p>
                  )}
                  {formError && <p style={{ fontSize: 12, color: 'var(--trading-down, #f6465d)' }}>{formError}</p>}
                  <button onClick={submit} disabled={!canSubmit}
                    style={{
                      padding: '10px 0', borderRadius: 6, border: 'none', fontWeight: 700, fontSize: 14,
                      cursor: canSubmit ? 'pointer' : 'not-allowed', color: '#181a20',
                      backgroundColor: canSubmit ? 'var(--primary, #fcd535)' : 'var(--hairline-on-dark, #2b3139)',
                    }}>
                    {sending ? 'Đang gửi…' : 'Sao chép (paper)'}
                  </button>
                </>
              )}
            </section>
          </div>
        )}
      </main>
    </div>
  );
}

export default function CopySettingPage() {
  return (
    <Suspense fallback={<p style={{ padding: 24, fontSize: 13 }}>Đang tải…</p>}>
      <CopySettingInner />
    </Suspense>
  );
}
