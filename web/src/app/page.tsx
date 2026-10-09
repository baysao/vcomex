'use client';

import React, { useState } from 'react';
import { useTradingState } from '@/hooks/useTradingState';
import { useKeyboardShortcuts } from '@/hooks/useKeyboardShortcuts';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { MarketWatch } from '@/components/market/MarketWatch';
import { TradingChart } from '@/components/chart/TradingChart';
import { OrderBookDOM } from '@/components/dom/OrderBookDOM';
import { OrderEntry } from '@/components/order/OrderEntry';
import LandingPage from '@/components/landing/LandingPage';
import { useAuth } from '@/context/AuthContext';
import { PortfolioTabs } from '@/components/portfolio/PortfolioTabs';
import { OrderSide } from '@/types/trading';
import { Keyboard, X } from 'lucide-react';

export default function TradingPlatformPage() {
  const {
    contracts,
    selectedContract,
    selectedSymbol,
    candles,
    activeTimeframe,
    setActiveTimeframe,
    candlesStatus,
    depthStatus,
    orderBook,
    priceFlashMap,
    account,
    positions,
    closedPositions,
    orders,
    executions,
    wsLatencyMs,
    wsConnected,
    handleSelectContract,
    handleOrderSubmit,
    handleModifyOrder,
    handleCancelOrder,
    handleCancelAllOrders,
    handleSetTPSL,
    handleClosePosition,
    handleReversePosition,
  } = useTradingState();

  const [activeSide, setActiveSide] = useState<OrderSide>('BUY');
  const [selectedDOMPrice, setSelectedDOMPrice] = useState<number | undefined>(undefined);
  const [showHotkeysModal, setShowHotkeysModal] = useState<boolean>(false);
  const { isAuthenticated, sessionReady } = useAuth();

  // Keyboard shortcuts engine
  useKeyboardShortcuts({
    onSelectSide: (side) => setActiveSide(side),
    onCancelAllOrders: () => handleCancelAllOrders(),
    onCloseAllPositions: () => {
      positions.forEach((p) => handleClosePosition(p.positionId));
    },
    onEscape: () => {
      setShowHotkeysModal(false);
    },
  });

  // 07-02-FIX UAT-001: khách chưa đăng nhập thấy landing page, không vào thẳng cockpit.
  if (!sessionReady) {
    return null;
  }
  if (!isAuthenticated) {
    return <LandingPage />;
  }

  return (
    <div className="workstation-container">
      {/* Top Header Bar */}
      <AccountHeader
        account={account}
        wsLatencyMs={wsLatencyMs}
        wsConnected={wsConnected}
        onOpenHotkeysModal={() => setShowHotkeysModal(true)}
      />

      {/* Main Workstation 3-Column Dockable Layout */}
      <main className="workstation-body">
        {/* Left Column: 320px - Market Watch */}
        <section style={{ height: '100%', overflow: 'hidden' }}>
          <MarketWatch
            contracts={contracts}
            selectedSymbol={selectedSymbol}
            onSelectContract={handleSelectContract}
            priceFlashMap={priceFlashMap}
          />
        </section>

        {/* Center Column: Flex 1 - TradingView Candlestick & Portfolio Tabs */}
        <section
          style={{
            display: 'grid',
            gridTemplateRows: '1fr 240px',
            height: '100%',
            overflow: 'hidden',
            gap: '1px',
            backgroundColor: 'var(--hairline-on-dark)',
          }}
        >
          {/* Top Center: TradingView Candlestick Chart */}
          <div className="panel-card" style={{ position: 'relative' }}>
            {/* Nến live từ API thì ẩn nhãn; fallback/loading (mock) thì hiện —
                điều kiện cấm-gỡ của 07-13 đã tới: nến đọc từ API thật khi live. */}
            {candlesStatus !== 'live' && (
            <span
              title="Nến hiển thị được sinh bằng dữ liệu mô phỏng trong trình duyệt, không phải giá sàn. Giá hiện tại (tick) đã đọc thật."
              style={{
                position: 'absolute',
                top: 8,
                right: 8,
                zIndex: 5,
                fontSize: '10px',
                fontWeight: 700,
                padding: '2px 8px',
                borderRadius: '4px',
                backgroundColor: 'var(--trading-down)',
                color: '#ffffff',
              }}
            >
              MÔ PHỎNG
            </span>
            )}
            <TradingChart
              contract={selectedContract}
              candles={candles}
              activeTimeframe={activeTimeframe}
              onTimeframeChange={setActiveTimeframe}
              candlesStatus={candlesStatus}
            />
          </div>

          {/* Bottom Center: Portfolio Tabs (Positions & Orders) */}
          <div className="panel-card">
            <PortfolioTabs
              positions={positions}
              closedPositions={closedPositions}
              orders={orders}
              executions={executions}
              contracts={contracts}
              onClosePosition={handleClosePosition}
              onReversePosition={handleReversePosition}
              onSetTPSL={handleSetTPSL}
              onModifyOrder={handleModifyOrder}
              onCancelOrder={handleCancelOrder}
              onCancelAllOrders={handleCancelAllOrders}
            />
          </div>
        </section>

        {/* Right Column: 340px - DOM L2 Order Book & Pro Order Entry */}
        <section
          style={{
            display: 'grid',
            gridTemplateRows: '1fr 1fr',
            height: '100%',
            overflow: 'hidden',
            gap: '1px',
            backgroundColor: 'var(--hairline-on-dark)',
          }}
        >
          {/* Top Right: DOM L2 Order Book */}
          <div className="panel-card" style={{ position: 'relative' }}>
            {/* 07-27: depth endpoint live (đa-level hoặc fallback 1-level) thì
                ẩn nhãn; mock mới hiện — điều kiện cấm-gỡ 07-13 đã tới hạn. */}
            {depthStatus !== 'live' && (
            <span
              title="Sổ lệnh độ sâu được sinh bằng dữ liệu mô phỏng trong trình duyệt, không phải sổ thật của sàn."
              style={{
                position: 'absolute',
                top: 8,
                right: 8,
                zIndex: 5,
                fontSize: '10px',
                fontWeight: 700,
                padding: '2px 8px',
                borderRadius: '4px',
                backgroundColor: 'var(--trading-down)',
                color: '#ffffff',
              }}
            >
              MÔ PHỎNG
            </span>
            )}
            <OrderBookDOM
              orderBook={orderBook}
              onSelectPrice={(p) => setSelectedDOMPrice(p)}
            />
          </div>

          {/* Bottom Right: Pro Order Entry Panel */}
          <div className="panel-card">
            <OrderEntry
              contract={selectedContract}
              account={account}
              selectedPrice={selectedDOMPrice}
              onSubmitOrder={handleOrderSubmit}
              activeSide={activeSide}
              onChangeSide={(s) => setActiveSide(s)}
            />
          </div>
        </section>
      </main>

      {/* Hotkeys Cheatsheet Modal */}
      {showHotkeysModal && (
        <div
          style={{
            position: 'fixed',
            inset: 0,
            backgroundColor: 'rgba(0, 0, 0, 0.75)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            zIndex: 1000,
          }}
        >
          <div
            style={{
              width: '420px',
              backgroundColor: 'var(--surface-card-dark)',
              border: '1px solid var(--border-strong)',
              borderRadius: 'var(--radius-lg)',
              padding: '20px',
              boxShadow: '0 16px 40px rgba(0, 0, 0, 0.6)',
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '16px' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                <Keyboard size={18} color="var(--primary)" />
                <h3 style={{ fontSize: '15px', fontWeight: 700, color: 'var(--text-on-dark)' }}>
                  Phím Tắt Giao Dịch Chuyên Nghiệp
                </h3>
              </div>
              <button
                type="button"
                onClick={() => setShowHotkeysModal(false)}
                style={{ backgroundColor: 'transparent', color: 'var(--text-muted)' }}
              >
                <X size={16} />
              </button>
            </div>

            <div style={{ display: 'flex', flexDirection: 'column', gap: '10px', fontSize: '12px' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '6px 0', borderBottom: '1px solid var(--hairline-on-dark)' }}>
                <span style={{ color: 'var(--text-body)' }}>Chuyển sang Mua / Long:</span>
                <kbd style={{ padding: '3px 8px', backgroundColor: 'var(--canvas-dark)', border: '1px solid var(--hairline-on-dark)', borderRadius: 'var(--radius-xs)', color: 'var(--trading-up)', fontWeight: 700 }}>
                  B
                </kbd>
              </div>

              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '6px 0', borderBottom: '1px solid var(--hairline-on-dark)' }}>
                <span style={{ color: 'var(--text-body)' }}>Chuyển sang Bán / Short:</span>
                <kbd style={{ padding: '3px 8px', backgroundColor: 'var(--canvas-dark)', border: '1px solid var(--hairline-on-dark)', borderRadius: 'var(--radius-xs)', color: 'var(--trading-down)', fontWeight: 700 }}>
                  S
                </kbd>
              </div>

              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '6px 0', borderBottom: '1px solid var(--hairline-on-dark)' }}>
                <span style={{ color: 'var(--text-body)' }}>Hủy toàn bộ lệnh chờ:</span>
                <kbd style={{ padding: '3px 8px', backgroundColor: 'var(--canvas-dark)', border: '1px solid var(--hairline-on-dark)', borderRadius: 'var(--radius-xs)', color: 'var(--primary)', fontWeight: 700 }}>
                  Shift + C
                </kbd>
              </div>

              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '6px 0', borderBottom: '1px solid var(--hairline-on-dark)' }}>
                <span style={{ color: 'var(--text-body)' }}>Đóng tất cả vị thế mở:</span>
                <kbd style={{ padding: '3px 8px', backgroundColor: 'var(--canvas-dark)', border: '1px solid var(--hairline-on-dark)', borderRadius: 'var(--radius-xs)', color: 'var(--primary)', fontWeight: 700 }}>
                  Shift + X
                </kbd>
              </div>

              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '6px 0' }}>
                <span style={{ color: 'var(--text-body)' }}>Đóng cửa sổ / Bỏ chọn:</span>
                <kbd style={{ padding: '3px 8px', backgroundColor: 'var(--canvas-dark)', border: '1px solid var(--hairline-on-dark)', borderRadius: 'var(--radius-xs)', color: 'var(--text-muted-strong)', fontWeight: 700 }}>
                  Esc
                </kbd>
              </div>
            </div>

            <div style={{ marginTop: '18px', textAlign: 'right' }}>
              <button
                type="button"
                onClick={() => setShowHotkeysModal(false)}
                style={{
                  padding: '6px 16px',
                  backgroundColor: 'var(--primary)',
                  color: 'var(--on-primary)',
                  fontWeight: 600,
                  borderRadius: 'var(--radius-sm)',
                  fontSize: '12px',
                }}
              >
                Đã hiểu (Esc)
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
