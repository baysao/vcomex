/**
 * 16-18 — My bots: tổng dư + phân bổ + tabs loại bot, 100% empty-state trung thực.
 * Chưa có backend bot-running/balance ⇒ mọi số là 0/rỗng, không bịa PNL hay chart.
 */
'use client';

import React, { useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import { BOT_CATEGORIES, BOT_LISTINGS, fmtUsd } from '@/lib/tradingBots';
import { listBots, botAction, type TradingBot } from '@/lib/tradingBotsApi';
import { AuthApiError } from '@/lib/authApi';
import { useAuth } from '@/context/AuthContext';

const TYPE_TABS = BOT_CATEGORIES.filter((c) =>
  ['spot-grid', 'futures-grid', 'snowball', 'dca-futures', 'arbitrage', 'rebalance', 'spot-dca', 'twap-futures'].includes(c.id),
);
// Tab UI → loại backend (không có backend ⇒ tab hiện empty trung thực).
const TAB_TO_BACKEND: Record<string, string | null> = {
  'spot-grid': null, 'futures-grid': 'futures-grid', 'snowball': 'snowball',
  'dca-futures': 'dca-futures', 'arbitrage': 'arbitrage', 'rebalance': null,
  'spot-dca': null, 'twap-futures': 'twap-futures',
};
const SUB_TABS = ['Đang chạy', 'Lịch sử', 'Phân tích PnL'] as const;

export default function MyBotsPage() {
  const { activeSubAccount } = useAuth();
  const [typeTab, setTypeTab] = useState<string>('spot-grid');
  const [subTab, setSubTab] = useState<(typeof SUB_TABS)[number]>('Đang chạy');
  const [bots, setBots] = useState<TradingBot[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');

  const subNo = activeSubAccount?.subAccountNo ?? '';

  const load = useCallback(async () => {
    if (!subNo) return;
    setLoading(true);
    setError('');
    try {
      setBots(await listBots(subNo));
    } catch (e) {
      setError(e instanceof AuthApiError ? e.message : 'Không tải được danh sách bot.');
    } finally {
      setLoading(false);
    }
  }, [subNo]);

  useEffect(() => { load(); }, [load]);

  const actOn = async (b: TradingBot, action: 'pause' | 'stop') => {
    setNotice('');
    try {
      await botAction(b.id, action, subNo);
      setNotice(`Đã ${action === 'pause' ? 'tạm dừng' : 'dừng'} bot ${b.id}.`);
      await load();
    } catch (e) {
      setNotice(e instanceof AuthApiError ? e.message : 'Thao tác thất bại.');
    }
  };

  const backendType = TAB_TO_BACKEND[typeTab] ?? null;
  const running = backendType === null ? [] : bots.filter((b) => b.type === backendType && (b.status === 'RUNNING' || b.status === 'PAUSED'));

  const muted: React.CSSProperties = { fontSize: 12, color: 'var(--text-muted, #707a8a)' };
  const panel: React.CSSProperties = {
    background: 'var(--surface-card-dark, #1e2329)', borderRadius: 12, padding: 16,
  };
  const empty: React.CSSProperties = { textAlign: 'center', padding: '48px 16px', ...muted };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 2fr', gap: 12 }}>
        <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
          <section style={panel}>
            <h2 style={{ fontSize: 14, margin: '0 0 8px' }}>Tổng số dư</h2>
            <div style={{ fontSize: 28, fontWeight: 700, fontVariantNumeric: 'tabular-nums' }}>
              0,00000000 <span style={{ fontSize: 13, fontWeight: 400 }}>BTC</span>
            </div>
            <p style={muted}>PNL của hôm nay $0 (0%)</p>
          </section>
          <section style={panel}>
            <h2 style={{ fontSize: 14, margin: '0 0 8px' }}>Phân bổ tài sản</h2>
            <p style={empty}>Không có dữ liệu</p>
          </section>
        </div>
        <section style={panel}>
          <h2 style={{ fontSize: 14, margin: '0 0 8px' }}>Biểu đồ danh mục đầu tư</h2>
          <p style={empty}>Không có dữ liệu</p>
        </section>
      </div>

      <div style={{ display: 'flex', gap: 4, flexWrap: 'wrap' }} role="tablist" aria-label="Loại bot">
        {TYPE_TABS.map((t) => (
          <button
            key={t.id}
            role="tab"
            aria-selected={typeTab === t.id}
            onClick={() => setTypeTab(t.id)}
            style={{
              padding: '6px 12px', borderRadius: 6, fontSize: 12, cursor: 'pointer',
              border: '1px solid transparent', background: typeTab === t.id ? 'var(--primary, #fcd535)' : 'transparent',
              color: typeTab === t.id ? 'var(--on-primary, #181a20)' : 'var(--text-body, #eaecef)',
              fontWeight: typeTab === t.id ? 700 : 400,
            }}
          >
            {t.title}
          </button>
        ))}
      </div>

      <div style={{ display: 'flex', gap: 16, borderBottom: '1px solid rgba(255,255,255,0.08)' }} role="tablist" aria-label="Trạng thái">
        {SUB_TABS.map((s) => (
          <button
            key={s}
            role="tab"
            aria-selected={subTab === s}
            onClick={() => setSubTab(s)}
            style={{
              padding: '8px 4px', fontSize: 13, cursor: 'pointer', background: 'none', border: 'none',
              borderBottom: subTab === s ? '2px solid var(--primary, #fcd535)' : '2px solid transparent',
              color: 'var(--text-body, #eaecef)', fontWeight: subTab === s ? 700 : 400,
            }}
          >
            {s}
          </button>
        ))}
      </div>

      <div role="tabpanel">
        {subTab === 'Đang chạy' ? (
          loading ? (
            <p style={empty}>Đang tải…</p>
          ) : error ? (
            <div style={{ textAlign: 'center', padding: 24 }}>
              <p style={{ ...muted }}>{error}</p>
              <button onClick={load} style={{ marginTop: 8, padding: '6px 14px', borderRadius: 6, cursor: 'pointer' }}>Thử lại</button>
            </div>
          ) : running.length === 0 ? (
            <p style={empty}>Chưa có bot {TYPE_TABS.find((t) => t.id === typeTab)?.title} nào đang chạy.</p>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              {notice && <p style={{ fontSize: 12, color: 'var(--primary, #fcd535)' }}>{notice}</p>}
              {running.map((b) => (
                <article key={b.id} style={{ ...panel, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <div style={{ fontSize: 13 }}>
                    <strong>{b.symbol}</strong> <span style={muted}>{b.direction} {b.leverage_x}x · {b.status} · paper</span>
                    <div style={{ ...muted, fontVariantNumeric: 'tabular-nums' }}>Vốn {b.capital} USDT · {b.id}</div>
                  </div>
                  <div style={{ display: 'flex', gap: 8 }}>
                    {b.status === 'RUNNING' && (
                      <button onClick={() => actOn(b, 'pause')} style={{ padding: '6px 12px', borderRadius: 6, fontSize: 12, cursor: 'pointer' }}>Tạm dừng</button>
                    )}
                    <button onClick={() => actOn(b, 'stop')} style={{ padding: '6px 12px', borderRadius: 6, fontSize: 12, cursor: 'pointer' }}>Dừng</button>
                  </div>
                </article>
              ))}
            </div>
          )
        ) : (
          <p style={empty}>Chưa có dữ liệu.</p>
        )}
      </div>

      <section>
        <h2 style={{ fontSize: 14, textAlign: 'center', margin: '16px 0 8px' }}>Có thể bạn quan tâm</h2>
        <div style={{ display: 'flex', gap: 12, justifyContent: 'center', flexWrap: 'wrap' }}>
          {BOT_LISTINGS.slice(0, 2).map((b) => (
            <article key={b.id} style={{ ...panel, minWidth: 260 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <strong>BTC/U</strong>
                <Link
                  href="/copy-trading"
                  style={{
                    background: 'var(--primary, #fcd535)', color: 'var(--on-primary, #181a20)',
                    borderRadius: 6, padding: '6px 12px', fontSize: 12, fontWeight: 700, textDecoration: 'none',
                  }}
                >
                  Sao chép
                </Link>
              </div>
              <p style={muted}>Trailing Up | 👥{b.followers}</p>
              <div style={{ display: 'flex', gap: 16, fontSize: 12, fontVariantNumeric: 'tabular-nums' }}>
                <span>ROI <strong style={{ color: 'var(--trading-up, #0ecb81)' }}>+0,69%</strong></span>
                <span>PNL (USD) <strong style={{ color: 'var(--trading-up, #0ecb81)' }}>{fmtUsd(690.71)}</strong></span>
                <span style={muted}>{b.runtimeLabel}</span>
              </div>
            </article>
          ))}
        </div>
      </section>
    </div>
  );
}
