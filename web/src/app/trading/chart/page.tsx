'use client';

import React from 'react';
import { useTradingState } from '@/hooks/useTradingState';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { MarketWatch } from '@/components/market/MarketWatch';
import { TradingChart } from '@/components/chart/TradingChart';
import { LineChart } from 'lucide-react';

/**
 * Đồ thị kỹ thuật (07-10-FIX F4 — UAT-011, AC-F4 "có mục Đồ thị kỹ thuật riêng").
 *
 * Thin page giống `trading/depth`: chỉ compose component sẵn có qua
 * `useTradingState`. Không component mới, không fetch mới, không dependency mới.
 *
 * Vì sao cần route riêng: trước F4 chỉ có chart nằm trong workspace `/`, nên
 * menu không thể có mục "Đồ thị kỹ thuật" mà không trỏ nhầm. `/trading/depth`
 * là DOM + bảng giá, KHÔNG có chart — không dùng làm đích của mục này.
 */
export default function TradingChartPage() {
  const {
    contracts,
    selectedContract,
    selectedSymbol,
    candles,
    activeTimeframe,
    setActiveTimeframe,
    candlesStatus,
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
            <LineChart style={{ width: 28, height: 28, color: 'var(--primary, #fcd535)' }} />
            <div>
              <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Đồ Thị Kỹ Thuật (Technical Chart)</h1>
              <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                Nến n, giá hiện tại và tick realtime của hợp đồng đang chọn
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
          <section className="panel-card" style={{ position: 'relative', minHeight: 480 }}>
            {/* 07-13 AC-3: nến VẪN là dữ liệu mô phỏng (chưa có candle store) —
                nhãn này cấm gỡ cho tới khi nến đọc từ API thật. */}
            <span
              title="Nến hiển thị được sinh bằng dữ liệu mô phỏng trong trình duyệt, không phải giá sàn. Giá hiện tại (tick) đã đọc thật."
              style={{
                position: 'absolute', top: 8, right: 8, zIndex: 5,
                fontSize: '10px', fontWeight: 700, padding: '2px 8px',
                borderRadius: '4px', backgroundColor: 'var(--trading-down)', color: '#ffffff',
              }}
            >
              MÔ PHỎNG
            </span>
            <TradingChart
              contract={selectedContract}
              candles={candles}
              activeTimeframe={activeTimeframe}
              onTimeframeChange={setActiveTimeframe}
              candlesStatus={candlesStatus}
            />
          </section>
        </div>
      </main>
    </div>
  );
}