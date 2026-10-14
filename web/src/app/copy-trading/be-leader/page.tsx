/**
 * 16-07 — Trang đăng ký làm master (mẫu Binance be-leader).
 *
 * Chỉ field backend có: master_id + symbol + strategy_id + CallPIN.
 * KHÔNG nickname/intro/public-private/vốn/forced-sync/terms (không backend —
 * xem 16-07-PLAN boundaries). Submit → PENDING (checker ≠ maker duyệt sau).
 */
'use client';

import React, { useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import { useAuth } from '@/context/AuthContext';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import { submitMaster, myMasters, CopyMaster } from '@/lib/copyApi';
import { AuthApiError } from '@/lib/authApi';

export default function BeLeaderPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const { activeSubAccount } = useAuth();
  // 07-18: sub từ PHIÊN ĐĂNG NHẬP, readonly — không cho sửa để khỏi 403 guard.
  const ownerSubNo = activeSubAccount?.subAccountNo ?? '';

  const [masterId, setMasterId] = useState('');
  const [symbol, setSymbol] = useState('');
  const [strategyId, setStrategyId] = useState('');
  const [nickname, setNickname] = useState('');
  const [intro, setIntro] = useState('');
  const [visibility, setVisibility] = useState<'PUBLIC' | 'PRIVATE'>('PUBLIC');
  const [pin, setPin] = useState('');
  const [sending, setSending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<{ master_id: string; status: string } | null>(null);

  const [mine, setMine] = useState<CopyMaster[]>([]);
  const [mineStatus, setMineStatus] = useState<'idle' | 'loading' | 'error'>('idle');
  const [mineError, setMineError] = useState('');

  const loadMine = useCallback(async () => {
    if (ownerSubNo === '') return;
    setMineStatus('loading');
    try {
      setMine(await myMasters(ownerSubNo));
      setMineStatus('idle');
    } catch (e) {
      setMineError(e instanceof AuthApiError ? e.message : 'Không rõ nguyên do');
      setMineStatus('error');
    }
  }, [ownerSubNo]);

  useEffect(() => {
    loadMine();
  }, [loadMine]);

  const canSubmit =
    ownerSubNo !== '' && masterId.trim() !== '' && symbol.trim() !== '' && pin.trim() !== '' && !sending;

  const submit = async () => {
    setSending(true);
    setError(null);
    try {
      const res = await submitMaster({
        master_id: masterId.trim(),
        owner_sub_no: ownerSubNo,
        strategy_id: strategyId.trim(),
        symbol: symbol.trim(),
        nickname: nickname.trim(),
        intro: intro.trim(),
        visibility,
        call_pin: pin,
      });
      setResult(res);
      loadMine();
    } catch (e) {
      setError(e instanceof AuthApiError ? e.message : 'Không rõ nguyên do');
    } finally {
      setSending(false);
    }
  };

  const inputStyle: React.CSSProperties = {
    width: '100%', padding: '8px 10px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)',
    backgroundColor: 'var(--canvas-dark, #0b0e11)', color: 'var(--text-on-dark, #ffffff)', fontSize: 13,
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
          <h1 style={{ fontSize: 20, fontWeight: 700 }}>Trở Thành Lead Trader</h1>
          <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
            Mở danh mục master — paper-only. Đơn qua kiểm duyệt maker-checker (checker phải khác bạn).
          </p>
        </div>

        <section className="panel-card" style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 12, maxWidth: 520 }}>
          {result ? (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              <p style={{ fontSize: 13, color: 'var(--trading-up, #0ecb81)' }}>
                Đã nhận đơn {result.master_id} — trạng thái {result.status} (chờ checker duyệt, bạn không được tự duyệt).
              </p>
              <Link href="/copy-trading" style={{ fontSize: 13, color: 'var(--primary, #fcd535)' }}>Xem discovery</Link>
            </div>
          ) : (
            <>
              <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                Tiểu khoản sở hữu (từ phiên đăng nhập): <strong>{ownerSubNo || '—'}</strong>
              </p>
              {ownerSubNo === '' && (
                <p style={{ fontSize: 12, color: 'var(--trading-down, #f6465d)' }}>
                  Chưa có tiểu khoản hoạt động — hãy đăng nhập và chọn tiểu khoản trước.
                </p>
              )}
              <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
                Mã master (duy nhất)
                <input value={masterId} onChange={(e) => setMasterId(e.target.value)} placeholder="vd MST-1607-T1" style={inputStyle} />
              </label>
              <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
                Symbol giao dịch
                <input value={symbol} onChange={(e) => setSymbol(e.target.value)} placeholder="vd SI5COF27" style={inputStyle} />
              </label>
              <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
                Mã chiến lược (tùy chọn)
                <input value={strategyId} onChange={(e) => setStrategyId(e.target.value)} placeholder="vd STRAT-1607" style={inputStyle} />
              </label>
              <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
                Tên hiển thị (tùy chọn, 2–32 ký tự — trống thì hiện mã master)
                <input value={nickname} onChange={(e) => setNickname(e.target.value)} placeholder="vd ProTrader" style={inputStyle} />
              </label>
              <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
                Giới thiệu (tùy chọn, tối đa 500 ký tự)
                <input value={intro} onChange={(e) => setIntro(e.target.value)} maxLength={500} placeholder="vd day-trading SI" style={inputStyle} />
              </label>
              <div style={{ display: 'flex', gap: 8 }}>
                {(['PUBLIC', 'PRIVATE'] as const).map((v) => (
                  <button key={v} onClick={() => setVisibility(v)}
                    style={{
                      flex: 1, padding: '8px 0', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)',
                      cursor: 'pointer', fontWeight: 700, fontSize: 13,
                      backgroundColor: visibility === v ? 'var(--primary, #fcd535)' : 'transparent',
                      color: visibility === v ? '#181a20' : 'inherit',
                    }}>
                    {v === 'PUBLIC' ? 'Công khai' : 'Riêng tư'}
                  </button>
                ))}
              </div>
              {visibility === 'PRIVATE' && (
                <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                  Riêng tư: giấu khỏi discovery — follower bám trực tiếp bằng mã master của bạn.
                </p>
              )}
              <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
                Call PIN tiểu khoản
                <input type="password" value={pin} onChange={(e) => setPin(e.target.value)} style={inputStyle} />
              </label>
              {error && <p style={{ fontSize: 12, color: 'var(--trading-down, #f6465d)' }}>{error}</p>}
              <button onClick={submit} disabled={!canSubmit}
                style={{
                  padding: '10px 0', borderRadius: 6, border: 'none', fontWeight: 700, fontSize: 14,
                  cursor: canSubmit ? 'pointer' : 'not-allowed', color: '#181a20',
                  backgroundColor: canSubmit ? 'var(--primary, #fcd535)' : 'var(--hairline-on-dark, #2b3139)',
                }}>
                {sending ? 'Đang gửi…' : 'Xác nhận (paper)'}
              </button>
            </>
          )}
        </section>

        <section className="panel-card" style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 8, maxWidth: 520 }}>
          <h2 style={{ fontSize: 14, fontWeight: 700 }}>Đơn của tôi</h2>
          {mineStatus === 'loading' && <p style={{ fontSize: 12 }}>Đang tải…</p>}
          {mineStatus === 'error' && (
            <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
              <p style={{ fontSize: 12, color: 'var(--trading-down, #f6465d)' }}>{mineError}</p>
              <button onClick={loadMine} style={{ background: 'transparent', border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 6, padding: '4px 10px', color: 'inherit', fontSize: 12, cursor: 'pointer' }}>Thử lại</button>
            </div>
          )}
          {mineStatus === 'idle' && mine.length === 0 && (
            <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>Chưa có đơn nào cho tiểu khoản này.</p>
          )}
          {mineStatus === 'idle' && mine.map((m) => (
            <p key={m.master_id} style={{ fontSize: 12, fontVariantNumeric: 'tabular-nums' }}>
              <strong>{m.nickname || m.master_id}</strong> · {m.symbol} · {m.status}{m.visibility === 'PRIVATE' ? ' · Riêng tư' : ''}
            </p>
          ))}
        </section>
      </main>
    </div>
  );
}
