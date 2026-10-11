'use client';

import React, { useMemo, useState } from 'react';
import dynamic from 'next/dynamic';
import { useTradingState } from '@/hooks/useTradingState';
import { useKeyboardShortcuts } from '@/hooks/useKeyboardShortcuts';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { MarketWatch } from '@/components/market/MarketWatch';
import { TradingChart } from '@/components/chart/TradingChart';
import { OrderBookDOM } from '@/components/dom/OrderBookDOM';
import { MatchTape } from '@/components/dom/MatchTape';
import { OrderEntry } from '@/components/order/OrderEntry';
import { IndicatorPopup } from '@/components/chart/IndicatorPopup';
import { ChartToolbar } from '@/components/chart/ChartToolbar';
import type { ChartKind } from '@/components/chart/ChartTypeMenu';
import { ChartStylePopup, DEFAULT_CHART_STYLE, DEFAULT_CANDLE_STYLE } from '@/components/chart/ChartStylePopup';
import type { ChartStyle, CandleStyle } from '@/components/chart/ChartStylePopup';
import { DEFAULT_LAYERS } from '@/components/chart/ViewOptionsMenu';
import type { ViewLayers, PriceAlert } from '@/components/chart/ViewOptionsMenu';
import { TimeToolsPopup } from '@/components/chart/TimeToolsPopup';
import type { AnchorPrefs } from '@/components/chart/TimeToolsPopup';
import { ComparePopup } from '@/components/chart/ComparePopup';
import { getHistory } from '@/lib/marketApi';

const ANCHOR_KEY = 'fcom_time_anchor_prefs';
const CHARTTYPE_KEY = 'fcom_chart_type';
const STYLE_KEY = 'fcom_chart_style';
const CANDLE_KEY = 'fcom_candle_style';
const ALERTS_KEY = 'fcom_price_alerts';

function loadChartType(): ChartKind {
  try {
    const raw = localStorage.getItem(CHARTTYPE_KEY);
    if (raw === 'candle' || raw === 'line' || raw === 'bars' || raw === 'area') return raw;
  } catch {
    /* storage khóa */
  }
  return 'candle';
}

function loadChartStyle(): ChartStyle {
  try {
    const raw = localStorage.getItem(STYLE_KEY);
    if (!raw) return DEFAULT_CHART_STYLE;
    const p = JSON.parse(raw) as Partial<ChartStyle>;
    return {
      bg: typeof p.bg === 'string' ? p.bg : DEFAULT_CHART_STYLE.bg,
      gridV: p.gridV !== false,
      gridH: p.gridH !== false,
      gridVC: typeof p.gridVC === 'string' ? p.gridVC : DEFAULT_CHART_STYLE.gridVC,
      gridHC: typeof p.gridHC === 'string' ? p.gridHC : DEFAULT_CHART_STYLE.gridHC,
      gridVS: typeof p.gridVS === 'number' ? p.gridVS : DEFAULT_CHART_STYLE.gridVS,
      gridHS: typeof p.gridHS === 'number' ? p.gridHS : DEFAULT_CHART_STYLE.gridHS,
    };
  } catch {
    return DEFAULT_CHART_STYLE;
  }
}

function loadCandleStyle(): CandleStyle {
  try {
    const raw = localStorage.getItem(CANDLE_KEY);
    if (!raw) return DEFAULT_CANDLE_STYLE;
    const p = JSON.parse(raw) as Partial<CandleStyle>;
    const hex = (v: unknown, fb: string) =>
      typeof v === 'string' && /^#[0-9a-fA-F]{6}$/.test(v) ? v : fb;
    return {
      bodyUp: hex(p.bodyUp, DEFAULT_CANDLE_STYLE.bodyUp),
      bodyDown: hex(p.bodyDown, DEFAULT_CANDLE_STYLE.bodyDown),
      borderUp: hex(p.borderUp, DEFAULT_CANDLE_STYLE.borderUp),
      borderDown: hex(p.borderDown, DEFAULT_CANDLE_STYLE.borderDown),
      wickUp: hex(p.wickUp, DEFAULT_CANDLE_STYLE.wickUp),
      wickDown: hex(p.wickDown, DEFAULT_CANDLE_STYLE.wickDown),
      borderStyle: p.borderStyle === 'hollow' ? 'hollow' : 'solid',
      markerStyle: p.markerStyle === 'buySell' ? 'buySell' : 'arrows',
    };
  } catch {
    return DEFAULT_CANDLE_STYLE;
  }
}

function loadAlerts(): PriceAlert[] {
  try {
    const raw = localStorage.getItem(ALERTS_KEY);
    if (!raw) return [];
    const arr = JSON.parse(raw) as unknown;
    if (!Array.isArray(arr)) return [];
    return arr
      .filter((a): a is PriceAlert =>
        typeof a === 'object' && a !== null &&
        typeof (a as PriceAlert).id === 'string' &&
        typeof (a as PriceAlert).price === 'number')
      .slice(0, 50);
  } catch {
    return [];
  }
}
function loadAnchorPrefs(): AnchorPrefs {
  const fallback: AnchorPrefs = { enabled: false, point: 'day', showLine: true, keepRange: false };
  try {
    const raw = localStorage.getItem(ANCHOR_KEY);
    if (!raw) return fallback;
    const p = JSON.parse(raw) as Partial<AnchorPrefs>;
    if (typeof p.enabled !== 'boolean') return fallback;
    if (p.point !== 'day' && p.point !== 'hour' && p.point !== 'minute') return fallback;
    return {
      enabled: p.enabled,
      point: p.point,
      showLine: p.showLine !== false,
      keepRange: p.keepRange === true,
    };
  } catch {
    return fallback;
  }
}
import {
  ChartEngineKind,
  IndicatorSpec,
  defaultSpecs,
} from '@/lib/chartEngine';
import LandingPage from '@/components/landing/LandingPage';
import { useAuth } from '@/context/AuthContext';
import { PortfolioTabs } from '@/components/portfolio/PortfolioTabs';
import { MarketTickerBar } from '@/components/trading/MarketTickerBar';
import { OrderSide } from '@/types/trading';
import { Keyboard, X } from 'lucide-react';

// OpenAlgo tách chunk riêng — chỉ tải khi user gạt engine (như chart-v2 spike).
const OpenAlgoPane = dynamic(
  () => import('@/components/chart/OpenAlgoPane').then((m) => m.OpenAlgoPane),
  { ssr: false, loading: () => <p style={{ padding: 16, fontSize: 12 }}>Đang tải engine OpenAlgo…</p> },
);

export default function TradingPlatformPage() {
  const {
    contracts,
    selectedContract,
    selectedSymbol,
    candles,
    activeTimeframe,
    setActiveTimeframe,
    candlesStatus,
    // 07-34: lazy-load chunk cũ khi cuộn chart về trái.
    loadOlderCandles,
    depthStatus,
    orderBook,
    // 07-28: tape khớp lệnh cho khối Lịch sử khớp lệnh dưới sổ lệnh.
    tape,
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
  // 07-37: specs chỉ báo (popup) + engine chart — mặc định Gốc như cũ.
  const [chartEngine, setChartEngine] = useState<ChartEngineKind>('lightweight');
  const [popupOpen, setPopupOpen] = useState(false);
  const [specs, setSpecs] = useState<IndicatorSpec[]>(() => defaultSpecs());
  // 07-39: popup công cụ thời gian + so sánh ký hiệu.
  const [timeToolsOpen, setTimeToolsOpen] = useState(false);
  const [timeTarget, setTimeTarget] = useState<{ single?: number; from?: number; to?: number; nonce: number } | null>(null);
  const [compareOpen, setCompareOpen] = useState(false);
  const [compare, setCompare] = useState<{ symbol: string; closes: { time: number; value: number }[]; mode: 'percent' | 'price' | 'pane' } | null>(null);
  const [compareError, setCompareError] = useState<string | null>(null);
  // 07-40 Task 1: kiểu nến (persist localStorage, validate 4 giá trị).
  const [chartType, setChartType] = useState<ChartKind>(() => loadChartType());
  const changeChartType = (k: ChartKind) => {
    setChartType(k);
    try {
      localStorage.setItem(CHARTTYPE_KEY, k);
    } catch {
      /* storage khóa */
    }
  };
  // 07-40 Task 2: style biểu đồ (persist, merge defaults khi đọc).
  const [chartStyle, setChartStyle] = useState<ChartStyle>(() => loadChartStyle());
  const [styleOpen, setStyleOpen] = useState(false);
  const saveChartStyle = (s: ChartStyle) => {
    setChartStyle(s);
    setStyleOpen(false);
    try {
      localStorage.setItem(STYLE_KEY, JSON.stringify(s));
    } catch {
      /* storage khóa */
    }
  };
  // 07-40 follow-up tab Mã: màu nến + kiểu markers (persist, validate hex).
  const [candle, setCandle] = useState<CandleStyle>(() => loadCandleStyle());
  const saveCandle = (c: CandleStyle) => {
    setCandle(c);
    try {
      localStorage.setItem(CANDLE_KEY, JSON.stringify(c));
    } catch {
      /* storage khóa */
    }
  };
  // 07-40 Task 3: 9 view layers (memory) + alerts (persist) + menu bánh răng.
  const [layers, setLayers] = useState<ViewLayers>(DEFAULT_LAYERS);
  const [alerts, setAlerts] = useState<PriceAlert[]>(() => loadAlerts());
  const [viewOpen, setViewOpen] = useState(false);
  const toggleLayer = (k: keyof ViewLayers) =>
    setLayers((prev) => ({ ...prev, [k]: !prev[k] }));
  const persistAlerts = (next: PriceAlert[]) => {
    setAlerts(next);
    try {
      localStorage.setItem(ALERTS_KEY, JSON.stringify(next));
    } catch {
      /* storage khóa */
    }
  };
  // 07-39 Task 4: prefs neo persist + mốc time chốt lúc Xác nhận (nến cuối hiện tại).
  const [anchorPrefs, setAnchorPrefs] = useState<AnchorPrefs>(() => loadAnchorPrefs());
  const [anchorTime, setAnchorTime] = useState<number | null>(null);

  // Chọn mã so sánh ⇒ fetch nến thật cùng TF rồi overlay (thất bại ⇒ báo đỏ trong popup, không im lặng).
  const pickCompare = (symbol: string, mode: 'percent' | 'price' | 'pane') => {
    getHistory(symbol, activeTimeframe, 400)
      .then((bars) => {
        setCompareError(null);
        setCompare({ symbol, closes: bars.map((b) => ({ time: b.time, value: b.close })), mode });
      })
      .catch(() => {
        setCompare(null);
        setCompareError(symbol);
      });
  };
  // 07-37 Task 5: toolbar một hàng — volume/lưới/chi tiết đều bật như cũ.
  const [showVolume, setShowVolume] = useState(true);
  const [showGrid, setShowGrid] = useState(true);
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

      {/* Main Workstation Layout (Binance 3-Column Dockable Layout)
          - Top Row: Ticker Bar (tràn sang lề trái, trên đầu cả OrderBook và Chart).
          - Left Column: 300px - DOM L2 Order Book.
          - Center Column: Chart (75%) + Dual OrderEntry (25%).
          - Right Column: 340px - Market Watch + Match Tape. */}
      <main className="workstation-body">
        {/* Top Ticker Bar: Binance — tràn sang lề trái */}
        <div style={{ gridArea: 'ticker', overflow: 'hidden' }}>
          <MarketTickerBar contract={selectedContract} />
        </div>

        {/* Left Column: 300px - DOM L2 Order Book (Binance — book sang trái). */}
        <section style={{ gridArea: 'book', height: '100%', overflow: 'hidden' }}>
          <div className="panel-card" style={{ position: 'relative', height: '100%' }}>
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
        </section>

        {/* Center Column: Binance — Chart (tối thiểu 3/4 chiều cao cột = 75%) + Dual OrderEntry (25%) */}
        <section
          style={{
            gridArea: 'center',
            display: 'grid',
            gridTemplateRows: layers.quickOrder ? 'minmax(0, 3fr) minmax(0, 1fr)' : 'minmax(0, 1fr)',
            height: '100%',
            overflow: 'hidden',
            gap: '1px',
            backgroundColor: 'var(--hairline-on-dark)',
          }}
        >
          {/* Top Center: TradingView Candlestick Chart (>= 75% chiều cao cột giữa) */}
          <div className="panel-card" style={{ position: 'relative', minHeight: 0, overflow: 'hidden' }}>
            {/* 07-37 Task 6: toolbar chung render TRONG TradingChart (dưới tab bar) hoặc trên pane OpenAlgo. */}
            {/* 07-39 AC-1: dòng legend chỉ báo đã xóa (TradingChart có legend OHLC riêng, openalgo có "Indicators N"). */}
            {chartEngine === 'lightweight' ? (
            <TradingChart
              contract={selectedContract}
              candles={candles}
              activeTimeframe={activeTimeframe}
              onTimeframeChange={setActiveTimeframe}
              candlesStatus={candlesStatus}
              onNeedOlder={loadOlderCandles}
              indicators={specs}
              showVolume={showVolume}
              showGrid={showGrid}
              hideTools
              timeTarget={timeTarget}
              onTimeTargetApplied={() => setTimeTarget(null)}
              compare={compare}
              anchor={{ ...anchorPrefs, time: anchorTime }}
              toolbar={
                <ChartToolbar
                  activeTimeframe={activeTimeframe}
                  onTimeframeChange={setActiveTimeframe}
                  engine={chartEngine}
                  onEngineChange={setChartEngine}
                  chartType={chartType}
                  onChartTypeChange={changeChartType}
                  onOpenTimeTools={() => setTimeToolsOpen(true)}
                  onOpenCompare={() => setCompareOpen(true)}
                  onOpenIndicators={() => setPopupOpen(true)}
                  onOpenStyle={() => setStyleOpen(true)}
                  viewOpen={viewOpen}
                  onOpenView={() => setViewOpen(true)}
                  onCloseView={() => setViewOpen(false)}
                  layers={layers}
                  onToggleLayer={toggleLayer}
                  alerts={alerts}
                  onAddAlert={() => persistAlerts([...alerts, { id: `al-${Date.now()}`, price: selectedContract.lastPrice }].slice(-50))}
                  onRemoveAlert={(id) => persistAlerts(alerts.filter((a) => a.id !== id))}
                  showMockBadge={candlesStatus !== 'live'}
                />
              }
              chartType={chartType}
              chartStyle={chartStyle}
              candle={candle}
              layers={layers}
              orders={orders}
              executions={executions}
              positions={positions}
              alerts={alerts}
              previewPrice={selectedDOMPrice}
            />
            ) : (
            <>
            {/* Engine OpenAlgo không có tab bar riêng — toolbar đứng trên pane. */}
            <ChartToolbar
              activeTimeframe={activeTimeframe}
              onTimeframeChange={setActiveTimeframe}
              engine={chartEngine}
              onEngineChange={setChartEngine}
              chartType={chartType}
              onChartTypeChange={changeChartType}
              onOpenTimeTools={() => setTimeToolsOpen(true)}
              onOpenCompare={() => setCompareOpen(true)}
              onOpenIndicators={() => setPopupOpen(true)}
              onOpenStyle={() => setStyleOpen(true)}
              viewOpen={viewOpen}
              onOpenView={() => setViewOpen(true)}
              onCloseView={() => setViewOpen(false)}
              layers={layers}
              onToggleLayer={toggleLayer}
              alerts={alerts}
              onAddAlert={() => persistAlerts([...alerts, { id: `al-${Date.now()}`, price: selectedContract.lastPrice }].slice(-50))}
              onRemoveAlert={(id) => persistAlerts(alerts.filter((a) => a.id !== id))}
              showMockBadge={candlesStatus !== 'live'}
            />
            <OpenAlgoPane candles={candles} indicators={specs} showVolume={showVolume} chartType={chartType} />
            </>
            )}
            <IndicatorPopup
              open={popupOpen}
              specs={specs}
              onSave={(next) => { setSpecs(next); setPopupOpen(false); }}
              onClose={() => setPopupOpen(false)}
            />
            {/* 07-40 Task 2: popup Kiểu biểu đồ (modal, draft local, Lưu mới apply). */}
            <ChartStylePopup
              open={styleOpen}
              value={chartStyle}
              onSave={saveChartStyle}
              onClose={() => setStyleOpen(false)}
              candle={candle}
              onSaveCandle={saveCandle}
              chartType={chartType}
              onChartTypeChange={changeChartType}
            />
            <TimeToolsPopup
              open={timeToolsOpen}
              initialAnchor={anchorPrefs}
              onApply={(t, anchor) => {
                if (anchor) {
                  setAnchorPrefs(anchor);
                  try {
                    localStorage.setItem(ANCHOR_KEY, JSON.stringify(anchor));
                  } catch {
                    /* storage khóa */
                  }
                  setAnchorTime(anchor.enabled && candles.length > 0 ? candles[candles.length - 1].time : null);
                } else {
                  setTimeTarget({ ...t, nonce: Date.now() });
                }
              }}
              onClose={() => setTimeToolsOpen(false)}
            />
            <ComparePopup
              open={compareOpen}
              contracts={contracts}
              activeSymbol={compare?.symbol ?? null}
              activeMode={compare?.mode ?? null}
              currentSymbol={selectedSymbol}
              error={compareError}
              onPick={pickCompare}
              onClear={() => { setCompare(null); setCompareError(null); }}
              onClose={() => { setCompareOpen(false); setCompareError(null); }}
            />
          </div>

          {/* Bottom Center: Binance Dual-Column OrderEntry (<= 25% chiều cao cột giữa, có scroll nội bộ nếu cần).
              07-40 Task 3: layer Lệnh nhanh ẩn/hiện cả panel. */}
          {layers.quickOrder && (
          <div className="panel-card" style={{ minHeight: 0, overflowY: 'auto' }}>
            <OrderEntry
              contract={selectedContract}
              account={account}
              selectedPrice={selectedDOMPrice}
              onSubmitOrder={handleOrderSubmit}
              activeSide={activeSide}
              onChangeSide={(s) => setActiveSide(s)}
            />
          </div>
          )}
        </section>

        {/* Right Column: 340px - Market Watch + Match Tape (Binance watch trên, tape dưới). */}
        <section
          style={{
            gridArea: 'right',
            display: 'grid',
            gridTemplateRows: '1fr 1fr',
            height: '100%',
            overflow: 'hidden',
            gap: '1px',
            backgroundColor: 'var(--hairline-on-dark)',
          }}
        >
          {/* Top Right: Market Watch */}
          <div className="panel-card" style={{ overflow: 'hidden' }}>
            <MarketWatch
              contracts={contracts}
              selectedSymbol={selectedSymbol}
              onSelectContract={handleSelectContract}
              priceFlashMap={priceFlashMap}
            />
          </div>

          {/* Bottom Right: Match Tape */}
          <div className="panel-card" style={{ overflow: 'hidden' }}>
            <MatchTape ticks={tape} />
          </div>
        </section>
      </main>

      {/* PortfolioTabs below the fold (scroll xuống mới thấy, không chiếm chỗ màn hình đầu) */}
      <section
        className="panel-card"
        style={{
          width: '100%',
          minHeight: '340px',
          flexShrink: 0,
          borderTop: '1px solid var(--hairline-on-dark)',
        }}
      >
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
      </section>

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
