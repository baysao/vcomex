'use client';

import React from 'react';
import { useTradingState } from '@/hooks/useTradingState';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { MarketWatch } from '@/components/market/MarketWatch';
import { OrderBookDOM } from '@/components/dom/OrderBookDOM';
import { BarChart2 } from 'lucide-react';

/**
 * Bảng Giá & Độ Sâu Thị Trường (07-06-FIX — UAT-001).
 * Thin page: chỉ compose MarketWatch + OrderBookDOM sẵn có qua useTradingState.
 * Không component mới, không logic mới, không fetch mới.
 */
export default function TradingDepthPage() {
  const {
    contracts,
    selectedSymbol,
    orderBook,
    priceFlashMap,
    account,
    wsLatencyMs,
    wsConnected,
    handleSelectContract,
  } = useTradingState();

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
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 16,
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <BarChart2 style={{ width: 28, height: 28, color: 'var(--primary, #fcd535)' }} />
            <div>
              <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Bảng Giá &amp; Độ Sâu Thị Trường (Price Board &amp; DOM)</h1>
              <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                Giá realtime toàn thị trường &amp; sổ lệnh độ sâu L2 theo hợp đồng đang chọn
              </p>
            </div>
          </div>
        </div>

        <div style={{ display: 'grid', gridTemplateColumns: '320px 1fr', gap: 1, backgroundColor: 'var(--hairline-on-dark, #2b3139)', border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 'var(--radius-lg, 8px)', overflow: 'hidden' }}>
          <section style={{ backgroundColor: 'var(--surface-card-dark, #1e2329)', minHeight: 480 }}>
            <MarketWatch
              contracts={contracts}
              selectedSymbol={selectedSymbol}
              onSelectContract={handleSelectContract}
              priceFlashMap={priceFlashMap}
            />
          </section>
          <section style={{ backgroundColor: 'var(--surface-card-dark, #1e2329)', minHeight: 480 }}>
            <OrderBookDOM
              orderBook={orderBook}
              onSelectPrice={() => {}}
            />
          </section>
        </div>
      </main>
    </div>
  );
}
