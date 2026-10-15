/**
 * 16-18 — Trading Bots marketplace: catalog tĩnh + filter ?cat= + cards PNL/ROI/spark.
 * Nút "Sao chép" dẫn sang /copy-trading (flow subscribe thật) — không mở modal
 * với master_id giả, không POST backend.
 */
'use client';

import React, { Suspense, useMemo, useState } from 'react';
import Link from 'next/link';
import { useSearchParams } from 'next/navigation';
import { BOT_LISTINGS, BotCategory, filterByCategory, fmtUsd } from '@/lib/tradingBots';

function Sparkline({ values }: { values: number[] }) {
  const w = 100;
  const h = 28;
  if (values.length < 2) return null;
  const min = Math.min(...values);
  const max = Math.max(...values);
  const span = max - min || 1;
  const pts = values
    .map((v, i) => `${((i / (values.length - 1)) * w).toFixed(1)},${(h - 2 - ((v - min) / span) * (h - 4)).toFixed(1)}`)
    .join(' ');
  const up = values[values.length - 1] >= values[0];
  return (
    <svg width={w} height={h} aria-hidden>
      <polyline
        points={pts}
        fill="none"
        stroke={up ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)'}
        strokeWidth={1.5}
      />
    </svg>
  );
}

type MarketFilter = 'all' | 'spot' | 'futures';
type DirFilter = 'all' | 'Long' | 'Short' | 'Trung lập';

function MarketplaceInner() {
  const params = useSearchParams();
  const rawCat = params.get('cat') ?? 'all';
  const cat = (['all', 'spot', 'futures', 'spot-grid', 'futures-grid', 'snowball', 'dca-futures', 'arbitrage', 'rebalance', 'spot-dca', 'twap-spot', 'twap-futures'] as const).includes(
    rawCat as BotCategory,
  )
    ? (rawCat as BotCategory | 'all' | 'spot' | 'futures')
    : 'all';
  const [market, setMarket] = useState<MarketFilter>('all');
  const [dir, setDir] = useState<DirFilter>('all');

  const rows = useMemo(() => {
    let out = filterByCategory(BOT_LISTINGS, cat);
    if (market !== 'all') out = out.filter((b) => b.market === market);
    if (dir !== 'all') out = out.filter((b) => b.directionLabel === dir);
    return out;
  }, [cat, market, dir]);

  const card: React.CSSProperties = {
    background: 'var(--surface-card-dark, #1e2329)', borderRadius: 12,
    padding: 16, display: 'flex', flexDirection: 'column', gap: 8,
  };
  const muted: React.CSSProperties = { fontSize: 11, color: 'var(--text-muted, #707a8a)' };
  const num: React.CSSProperties = { fontSize: 12, fontVariantNumeric: 'tabular-nums' };

  return (
    <div>
      <h1 style={{ fontSize: 20, fontWeight: 700, margin: '0 0 4px' }}>Bot giao dịch</h1>
      <p style={{ fontSize: 13, color: 'var(--text-muted, #707a8a)', margin: '0 0 16px' }}>
        Giao dịch thông minh hơn với các chiến lược tự động đa dạng – dễ dàng, nhanh chóng và đáng tin cậy
      </p>

      <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', marginBottom: 16 }}>
        <label style={muted}>
          Thị trường:{' '}
          <select value={market} onChange={(e) => setMarket(e.target.value as MarketFilter)} aria-label="Thị trường">
            <option value="all">Tất cả</option>
            <option value="spot">Giao ngay</option>
            <option value="futures">Hợp đồng Tương lai</option>
          </select>
        </label>
        <label style={muted}>
          Phương hướng:{' '}
          <select value={dir} onChange={(e) => setDir(e.target.value as DirFilter)} aria-label="Phương hướng">
            <option value="all">Tất cả</option>
            <option value="Long">Long</option>
            <option value="Short">Short</option>
            <option value="Trung lập">Trung lập</option>
          </select>
        </label>
        <span style={muted} title="Chưa có dữ liệu xếp hạng — hiển thị vô hiệu">ROI (sắp có)</span>
        <span style={muted} title="Chưa có dữ liệu đòn bẩy — hiển thị vô hiệu">Đòn bẩy (sắp có)</span>
        <span style={muted} title="Chưa có dữ liệu MDD — hiển thị vô hiệu">MDD 7 ngày (sắp có)</span>
      </div>

      {rows.length === 0 ? (
        <p style={muted}>Không có bot nào trong nhóm này.</p>
      ) : (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(260px, 1fr))', gap: 12 }}>
          {rows.map((b) => (
            <article key={b.id} style={card}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div>
                  <div style={{ fontWeight: 700 }}>{b.symbol}</div>
                  <div style={muted}>
                    {b.directionLabel} {b.leverageLabel} | 👥{b.followers}
                  </div>
                </div>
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
              <div style={muted}>PNL (USD)</div>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <strong style={{ fontSize: 20, color: b.pnlUsd >= 0 ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)', fontVariantNumeric: 'tabular-nums' }}>
                  {fmtUsd(b.pnlUsd)}
                </strong>
                <Sparkline values={b.spark} />
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between', ...num }}>
                <span>ROI {b.roiPct >= 0 ? '+' : ''}{b.roiPct.toLocaleString('vi-VN')}%</span>
                <span>{b.runtimeLabel}</span>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between', ...num }}>
                <span style={muted}>Tối thiểu {b.minInvestUsdt.toLocaleString('vi-VN')} USDT</span>
                <span style={muted}>Thắng {b.winTradesLabel}</span>
                <span style={muted}>MDD {b.mdd7dPct.toLocaleString('vi-VN')}%</span>
              </div>
            </article>
          ))}
        </div>
      )}
    </div>
  );
}

export default function MarketplacePage() {
  return (
    <Suspense fallback={<p>Đang tải…</p>}>
      <MarketplaceInner />
    </Suspense>
  );
}
