/**
 * 16-08 — Trang quản lý sao chép của follower (mẫu Binance copy-management).
 *
 * Đọc GET /subscriptions?follower_sub_no= thật. Thẻ số từ totals backend
 * (string, không cộng ở client). KHÔNG thẻ PNL/số dư ví — chưa nguồn.
 */
'use client';

import React, { useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import { useAuth } from '@/context/AuthContext';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import { mySubscriptions, CopySubRow, CopyTotals } from '@/lib/copyApi';
import { AuthApiError } from '@/lib/authApi';
import { LayoutDashboard } from 'lucide-react';

type LoadStatus = 'idle' | 'loading' | 'error';
type Tab = 'active' | 'paused';

const EMPTY_TOTALS: CopyTotals = { active: 0, paused: 0, equity_total: '0.0000', amount_total: '0.0000' };

export default function CopyManagementPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const { activeSubAccount } = useAuth();
  const subNo = activeSubAccount?.subAccountNo ?? '';

  const [subs, setSubs] = useState<CopySubRow[]>([]);
  const [totals, setTotals] = useState<CopyTotals>(EMPTY_TOTALS);
  const [status, setStatus] = useState<LoadStatus>('idle');
  const [error, setError] = useState('');
  const [tab, setTab] = useState<Tab>('active');

  const load = useCallback(async () => {
    if (subNo === '') {
      setError('Chưa có tiểu khoản hoạt động — hãy đăng nhập và chọn tiểu khoản.');
      setStatus('error');
      return;
    }
    setStatus('loading');
    setError('');
    try {
      const res = await mySubscriptions(subNo);
      setSubs(res.subs);
      setTotals(res.totals);
      setStatus('idle');
    } catch (e) {
      setError(e instanceof AuthApiError ? e.message : 'Không rõ nguyên do');
      setStatus('error');
    }
  }, [subNo]);

  useEffect(() => {
    load();
  }, [load]);

  const visible = subs.filter((s) => (tab === 'paused' ? s.paused : !s.paused));

  const card = (label: string, value: string | number) => (
    <div className="panel-card" style={{ padding: 12, flex: 1, minWidth: 140 }}>
      <p style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>{label}</p>
      <p style={{ fontSize: 18, fontWeight: 700, fontVariantNumeric: 'tabular-nums' }}>{value}</p>
    </div>
  );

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
        <div style={{
          display: 'flex', alignItems: 'center', gap: 12,
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 16,
        }}>
          <LayoutDashboard style={{ width: 28, height: 28, color: 'var(--primary, #fcd535)' }} />
          <div style={{ flex: 1 }}>
            <h1 style={{ fontSize: 20, fontWeight: 700 }}>Sao Chép Của Tôi</h1>
            <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
              Tiểu khoản {subNo || '—'} — paper-only
            </p>
          </div>
          <Link href="/copy-trading" style={{ fontSize: 13, color: 'var(--primary, #fcd535)', whiteSpace: 'nowrap' }}>Tìm master</Link>
        </div>

        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
          {card('Đang sao chép', totals.active)}
          {card('Đã dừng', totals.paused)}
          {card('Equity đã cam kết', totals.equity_total)}
          {card('Amount đã cam kết', totals.amount_total)}
        </div>

        <section className="panel-card" style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 12 }}>
          <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
            {(['active', 'paused'] as const).map((t) => (
              <button key={t} onClick={() => setTab(t)}
                style={{
                  padding: '6px 12px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)',
                  cursor: 'pointer', fontSize: 12, fontWeight: tab === t ? 700 : 400,
                  backgroundColor: tab === t ? 'var(--primary, #fcd535)' : 'transparent',
                  color: tab === t ? '#181a20' : 'inherit',
                }}>
                {t === 'active' ? `Đang sao chép (${totals.active})` : `Đã dừng (${totals.paused})`}
              </button>
            ))}
            <button
              onClick={load}
              style={{ background: 'transparent', border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 6, padding: '6px 10px', color: 'inherit', fontSize: 12, cursor: 'pointer' }}
            >
              Tải lại
            </button>
          </div>

          {status === 'loading' && <p style={{ fontSize: 13 }}>Đang tải sao chép…</p>}
          {status === 'error' && (
            <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
              <p style={{ fontSize: 13, color: 'var(--trading-down, #f6465d)' }}>{error}</p>
              <button
                onClick={load}
                style={{ background: 'var(--primary, #fcd535)', color: '#181a20', border: 'none', borderRadius: 6, padding: '6px 12px', fontSize: 12, fontWeight: 700, cursor: 'pointer' }}
              >
                Thử lại
              </button>
            </div>
          )}
          {status === 'idle' && subs.length === 0 && (
            <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
              <p style={{ fontSize: 13, color: 'var(--text-muted, #707a8a)' }}>Không có dữ liệu</p>
              <Link href="/copy-trading" style={{ fontSize: 13, color: 'var(--primary, #fcd535)' }}>Xem danh sách master</Link>
            </div>
          )}
          {status === 'idle' && subs.length > 0 && visible.length === 0 && (
            <p style={{ fontSize: 13, color: 'var(--text-muted, #707a8a)' }}>Không có bản sao nào ở trạng thái này.</p>
          )}
          {status === 'idle' && visible.length > 0 && (
            <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, fontVariantNumeric: 'tabular-nums' }}>
              <thead>
                <tr style={{ textAlign: 'left', color: 'var(--text-muted, #707a8a)', fontSize: 12 }}>
                  <th style={{ padding: '8px 4px' }}>Master</th>
                  <th style={{ padding: '8px 4px' }}>Mode</th>
                  <th style={{ padding: '8px 4px' }}>Amount</th>
                  <th style={{ padding: '8px 4px' }}>Equity</th>
                  <th style={{ padding: '8px 4px' }}>Slip (bps)</th>
                  <th style={{ padding: '8px 4px' }}>CSL %</th>
                  <th style={{ padding: '8px 4px' }}>Skips</th>
                </tr>
              </thead>
              <tbody>
                {visible.map((s) => (
                  <tr key={s.sub_id} style={{ borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                    <td style={{ padding: '8px 4px', fontWeight: 700 }}>{s.master_id}</td>
                    <td style={{ padding: '8px 4px' }}>{s.mode}</td>
                    <td style={{ padding: '8px 4px' }}>{s.amount}</td>
                    <td style={{ padding: '8px 4px' }}>{s.equity}</td>
                    <td style={{ padding: '8px 4px' }}>{s.max_slippage_bps}</td>
                    <td style={{ padding: '8px 4px' }}>{s.csl_pct}</td>
                    <td style={{ padding: '8px 4px' }}>{s.consecutive_skips}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </section>
      </main>
    </div>
  );
}
