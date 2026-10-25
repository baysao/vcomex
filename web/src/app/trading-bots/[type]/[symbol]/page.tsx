/**
 * 16-19 — Detail /trading-bots/<slug>/<SYMBOL>: center ticker/chart theo mã URL
 * (chọn contract qua handleSelectContract) + right sidebar theo loại.
 */
'use client';

import React, { useEffect } from 'react';
import { notFound } from 'next/navigation';
import { useTradingState } from '@/hooks/useTradingState';
import { MarketTickerBar } from '@/components/trading/MarketTickerBar';
import { TradingChart } from '@/components/chart/TradingChart';
import { FuturesGridSidebar } from '@/components/trading-bots/FuturesGridSidebar';
import { SnowballSidebar } from '@/components/trading-bots/SnowballSidebar';
import { DcaSidebar } from '@/components/trading-bots/DcaSidebar';
import { ArbitrageSidebar } from '@/components/trading-bots/ArbitrageSidebar';
import { TwapSidebar } from '@/components/trading-bots/TwapSidebar';
import { TYPE_SLUG_MAP, DEFAULT_BOT_SYMBOL, type BotDetailSlug } from '@/lib/tradingBots';

export default function BotDetailPage({ params }: { params: Promise<{ type: string; symbol: string }> }) {
  const { type, symbol } = React.use(params);
  const slug = type as BotDetailSlug;
  const internal = TYPE_SLUG_MAP[slug];
  if (!internal) notFound();

  const { contracts, selectedContract, candles, candlesStatus, handleSelectContract } = useTradingState();
  const wanted = (symbol ?? DEFAULT_BOT_SYMBOL).toUpperCase();

  useEffect(() => {
    const match = contracts.find((c) => c.symbol.toUpperCase() === wanted);
    if (match && selectedContract?.symbol !== match.symbol) handleSelectContract(match);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [contracts, wanted]);

  if (!selectedContract) return <p>Đang tải…</p>;

  return (
    <div style={{ display: 'flex', gap: 12, alignItems: 'flex-start' }}>
      <div style={{ flex: 1, minWidth: 0, display: 'flex', flexDirection: 'column', gap: 0 }}>
        <MarketTickerBar contract={selectedContract} />
        <div style={{ height: 520 }}>
          <TradingChart contract={selectedContract} candles={candles} candlesStatus={candlesStatus} />
        </div>
      </div>
      <aside style={{ width: 320, flexShrink: 0, background: 'var(--surface-card-dark, #1e2329)', borderRadius: 12, padding: 16 }}>
        {internal === 'futures-grid' ? (
          <FuturesGridSidebar lastPrice={selectedContract.lastPrice} symbol={selectedContract.symbol} />
        ) : internal === 'snowball' ? (
          <SnowballSidebar symbol={selectedContract.symbol} />
        ) : internal === 'dca-futures' ? (
          <DcaSidebar symbol={selectedContract.symbol} />
        ) : internal === 'arbitrage' ? (
          <ArbitrageSidebar symbol={selectedContract.symbol} />
        ) : internal === 'twap-futures' ? (
          <TwapSidebar symbol={selectedContract.symbol} />
        ) : (
          <p style={{ fontSize: 13, color: 'var(--text-muted, #707a8a)', textAlign: 'center', padding: '48px 8px' }}>
            Sắp có — chờ spec.
          </p>
        )}
      </aside>
    </div>
  );
}
