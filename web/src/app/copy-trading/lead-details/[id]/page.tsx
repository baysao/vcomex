/**
 * 16-15 — Trang chi tiết master (mẫu ảnh Binance lead-details).
 *
 * Số 100% từ leaderboard 16-13 (meta + 8 metric keys). KHÔNG tabs Vị thế/
 * Lịch sử/Copy-Trader (không vị thế master mở nào được track), KHÔNG donut
 * (master 1 symbol), KHÔNG min-copy/margin (không nguồn).
 */
'use client';

import React, { Suspense, useEffect, useState } from 'react';
import Link from 'next/link';
import { useParams, useSearchParams } from 'next/navigation';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import { fetchLeaderboard, parseSpark, CopyMaster } from '@/lib/copyApi';
import { AuthApiError } from '@/lib/authApi';

type PageStatus = 'loading' | 'ready' | 'error';

// Equity line lớn hơn Sparkline 16-14: min/max labels, KHÔNG day-labels
// (spark[] không kèm day — vẽ ngày là bịa).
function EquityChart({ values }: { values: number[] }) {
  const w = 560;
  const h = 160;
  if (values.length === 0) {
    return <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>Chưa đủ lịch sử (curve từ lúc deploy, không backfill).</p>;
  }
  if (values.length === 1) {
    return (
      <svg width="100%" height={h} viewBox={`0 0 ${w} ${h}`} preserveAspectRatio="none" aria-hidden>
        <line x1={0} y1={h / 2} x2={w} y2={h / 2} stroke="var(--trading-up, #0ecb81)" strokeWidth={1.5} />
        <text x={4} y={14} fontSize={10} fill="var(--text-muted, #707a8a)">{values[0]}</text>
      </svg>
    );
  }
  const min = Math.min(...values);
  const max = Math.max(...values);
  const span = max - min || 1;
  const pts = values.map((v, i) =>
    `${((i / (values.length - 1)) * w).toFixed(1)},${(h - 12 - ((v - min) / span) * (h - 24)).toFixed(1)}`,
  ).join(' ');
  const up = values[values.length - 1] >= values[0];
  const color = up ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)';
  return (
    <svg width="100%" height={h} viewBox={`0 0 ${w} ${h}`} preserveAspectRatio="none" aria-hidden>
      <polyline points={pts} fill="none" stroke={color} strokeWidth={1.5} />
      <text x={4} y={14} fontSize={10} fill="var(--text-muted, #707a8a)">{max}</text>
      <text x={4} y={h - 4} fontSize={10} fill="var(--text-muted, #707a8a)">{min}</text>
    </svg>
  );
}

function LeadDetailInner() {
  const routeParams = useParams<{ id: string }>();
  const query = useSearchParams();
  // 16-15: id là master_id FCom (ảnh mẫu dùng portfolioId số của Binance —
  // so khớp string thuần, không validate dạng).
  const id = Array.isArray(routeParams.id) ? routeParams.id[0] : routeParams.id;
  const timeRange = query.get('timeRange') ?? '30D';
  const supported = timeRange === '30D';

  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const [status, setStatus] = useState<PageStatus>('loading');
  const [error, setError] = useState('');
  const [master, setMaster] = useState<CopyMaster | null>(null);

  useEffect(() => {
    (async () => {
      try {
        const rows = await fetchLeaderboard();
        const found = rows.find((m) => m.master_id === id) ?? null;
        if (!found) {
          setError(`Không tìm thấy master "${id}" trong danh sách được duyệt.`);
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
  }, [id]);

  const name = master ? master.nickname || master.master_id : '';

  const stat = (label: string, value: string) => (
    <div className="panel-card" style={{ padding: 12, flex: '1 1 140px' }}>
      <p style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>{label}</p>
      <p style={{ fontSize: 16, fontWeight: 700, fontVariantNumeric: 'tabular-nums' }}>{value}</p>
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
        <div style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
          <Link href="/copy-trading" style={{ color: 'var(--primary, #fcd535)' }}>Danh sách master</Link>
          {' / '}Chi tiết
        </div>

        {status === 'loading' && <p style={{ fontSize: 13 }}>Đang tải master…</p>}
        {status === 'error' && (
          <div className="panel-card" style={{ padding: 16, display: 'flex', gap: 8, alignItems: 'center' }}>
            <p style={{ fontSize: 13, color: 'var(--trading-down, #f6465d)' }}>{error}</p>
            <Link href="/copy-trading" style={{ fontSize: 13, color: 'var(--primary, #fcd535)' }}>Về discovery</Link>
          </div>
        )}

        {status === 'ready' && master && (
          <>
            <div className="panel-card" style={{ padding: 16, display: 'flex', gap: 16, alignItems: 'center', flexWrap: 'wrap' }}>
              <span style={{
                width: 48, height: 48, borderRadius: '50%', flexShrink: 0,
                background: 'var(--hairline-on-dark, #2b3139)', color: 'var(--primary, #fcd535)',
                display: 'flex', alignItems: 'center', justifyContent: 'center', fontWeight: 700, fontSize: 20,
              }}>
                {(name.trim()[0] || '?').toUpperCase()}
              </span>
              <div style={{ flex: 1, minWidth: 200 }}>
                <h1 style={{ fontSize: 20, fontWeight: 700 }}>{name}</h1>
                <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                  {master.symbol} · {master.strategy_id || '—'} · {master.status}
                </p>
                {master.intro && <p style={{ fontSize: 12 }}>{master.intro}</p>}
              </div>
              <div style={{ display: 'flex', gap: 8 }}>
                <Link
                  href={`/copy-trading/copy-setting?masterId=${encodeURIComponent(master.master_id)}`}
                  style={{ background: 'var(--primary, #fcd535)', color: '#181a20', borderRadius: 6, padding: '8px 16px', fontSize: 13, fontWeight: 700, textDecoration: 'none' }}
                >
                  Sao chép
                </Link>
                <button
                  disabled
                  title="So sánh 2 master — backlog (chưa có UI so sánh)"
                  style={{ background: 'transparent', border: '1px solid var(--hairline-on-dark, #2b3139)', color: 'var(--text-muted, #707a8a)', borderRadius: 6, padding: '8px 16px', fontSize: 13, cursor: 'not-allowed' }}
                >
                  So sánh
                </button>
              </div>
            </div>

            {!supported && (
              <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                Chỉ có cửa sổ 30D (backend chưa tổng hợp nhiều kỳ) — đang hiện data 30D.
              </p>
            )}

            <section style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              <h2 style={{ fontSize: 15, fontWeight: 700 }}>Hiệu suất 30 ngày</h2>
              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                {stat('Điểm realized', master.realized_points_30d ?? '—')}
                {stat('Win-rate', `${master.win_rate_30d ?? '—'}%`)}
                {stat('MDD (điểm)', master.mdd_points_30d ?? '—')}
                {stat('Followers', String(master.followers ?? 0))}
                {stat('AUM', master.aum ?? '—')}
                {stat('Legs', String(master.legs_30d ?? 0))}
                {stat('Ngày active', String(master.active_days_30d ?? 0))}
              </div>
            </section>

            <section className="panel-card" style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 8 }}>
              <h2 style={{ fontSize: 15, fontWeight: 700 }}>Equity (điểm, cộng dồn từ fills)</h2>
              <EquityChart values={parseSpark(master.spark)} />
            </section>

            <section className="panel-card" style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 8 }}>
              <h2 style={{ fontSize: 15, fontWeight: 700 }}>Tổng quan về master</h2>
              <div style={{ fontSize: 13, display: 'flex', flexDirection: 'column', gap: 4, fontVariantNumeric: 'tabular-nums' }}>
                <p>AUM: <strong>{master.aum ?? '—'}</strong></p>
                <p>Followers: <strong>{master.followers ?? 0}</strong></p>
                <p>Score risk-adjusted: <strong>{master.score ?? '—'}</strong></p>
                <p>Chia lợi nhuận: <strong>10% HWM hệ thống</strong> (không cấu hình theo master)</p>
              </div>
              <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                Không có bảng vị thế mở (không vị thế master mở nào được track) và không min-copy/margin (không nguồn).
              </p>
            </section>
          </>
        )}
      </main>
    </div>
  );
}

export default function LeadDetailPage() {
  return (
    <Suspense fallback={<p style={{ padding: 24, fontSize: 13 }}>Đang tải…</p>}>
      <LeadDetailInner />
    </Suspense>
  );
}
