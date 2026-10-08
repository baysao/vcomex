'use client';

import React, { useEffect, useRef, useState } from 'react';
// 07-21 — nâng lightweight-charts 4.2.3 → 5.2.1.
// V5 bỏ `addCandlestickSeries` / `addHistogramSeries`, thay bằng MỘT hàm `addSeries` nhận
// **definition** của series. Truyền chuỗi `'Candlestick'` sẽ không đúng kiểu vì generic `T`
// suy từ `SeriesDefinition<T>` — nên phải truyền hằng `CandlestickSeries`.
// Còn lại giữ nguyên: `createChart`, `ISeriesApi<'Candlestick'>`, `ColorType`,
// `priceScale()`, `subscribeCrosshairMove` — xem `07-21-PLAN.md` Facts 4-5.
import {
  createChart,
  IChartApi,
  ISeriesApi,
  ColorType,
  CandlestickSeries,
  HistogramSeries,
} from 'lightweight-charts';
import { Contract, CandleData } from '@/types/trading';

interface TradingChartProps {
  contract: Contract;
  candles: CandleData[];
  // 07-25: timeframe nâng lên hook (nguồn refetch). Optional để tương thích —
  // không truyền thì chart giữ state local như cũ (nút chết như trước).
  activeTimeframe?: string;
  onTimeframeChange?: (tf: string) => void;
  // Trạng thái nguồn nến: loading/live/fallback. Không truyền ⇒ không overlay.
  candlesStatus?: 'loading' | 'live' | 'fallback';
}

const TIMEFRAME_GROUPS = [
  { label: 'PHÚT', items: ['1m', '3m', '5m', '15m', '30m', '45m'] },
  { label: 'GIỜ', items: ['1h', '2h', '3h', '4h'] },
  { label: 'NGÀY', items: ['1D', '1W', '1M'] },
] as const;

const TIMEFRAME_LABELS: Record<string, string> = {
  '1m': '1 phút', '3m': '3 phút', '5m': '5 phút', '15m': '15 phút',
  '30m': '30 phút', '45m': '45 phút',
  '1h': '1 giờ', '2h': '2 giờ', '3h': '3 giờ', '4h': '4 giờ',
  '1D': '1 ngày', '1W': '1 tuần', '1M': '1 tháng',
};

type ChartColorTheme = 'dark' | 'light';

// Canvas ignores CSS vars — theme must be pushed via chart API (UAT-001).
// Candle/volume colors stay IDENTICAL in both themes (trading semantics, FDS §1.1).
const CHART_COLORS = {
  dark: {
    bg: '#1e2329',
    text: '#929aa5',
    grid: 'rgba(43, 49, 57, 0.4)',
    labelBg: '#2b3139',
    border: '#2b3139',
  },
  light: {
    bg: '#ffffff',
    text: '#707a8a',
    grid: 'rgba(234, 236, 239, 0.9)',
    labelBg: '#eaecef',
    border: '#eaecef',
  },
} as const;

function getChartTheme(): ChartColorTheme {
  if (typeof document === 'undefined') return 'dark';
  return document.documentElement.getAttribute('data-theme') === 'light' ? 'light' : 'dark';
}

function applyChartTheme(chart: IChartApi, theme: ChartColorTheme): void {
  const c = CHART_COLORS[theme];
  chart.applyOptions({
    layout: {
      background: { type: ColorType.Solid, color: c.bg },
      textColor: c.text,
    },
    grid: {
      vertLines: { color: c.grid },
      horzLines: { color: c.grid },
    },
    crosshair: {
      vertLine: { labelBackgroundColor: c.labelBg },
      horzLine: { labelBackgroundColor: c.labelBg },
    },
    rightPriceScale: { borderColor: c.border },
    timeScale: { borderColor: c.border },
  });
}

export const TradingChart: React.FC<TradingChartProps> = ({
  contract,
  candles,
  activeTimeframe: activeTimeframeProp,
  onTimeframeChange,
  candlesStatus,
}) => {
  const chartContainerRef = useRef<HTMLDivElement>(null);
  const chartRef = useRef<IChartApi | null>(null);
  const candleSeriesRef = useRef<ISeriesApi<'Candlestick'> | null>(null);
  const volumeSeriesRef = useRef<ISeriesApi<'Histogram'> | null>(null);

  // 07-25: controlled khi consumer truyền timeframe (refetch ở hook),
  // uncontrolled như cũ khi không truyền.
  const [internalTimeframe, setInternalTimeframe] = useState<string>('15m');
  const [tfMenuOpen, setTfMenuOpen] = useState(false);
  const activeTimeframe = activeTimeframeProp ?? internalTimeframe;
  const changeTimeframe = onTimeframeChange ?? setInternalTimeframe;
  const [hoveredCandle, setHoveredCandle] = useState<CandleData | null>(null);

  useEffect(() => {
    if (!chartContainerRef.current) return;

    // Create chart
    const chart = createChart(chartContainerRef.current, {
      layout: {
        background: { type: ColorType.Solid, color: '#1e2329' },
        textColor: '#929aa5',
        fontSize: 11,
      },
      grid: {
        vertLines: { color: 'rgba(43, 49, 57, 0.4)' },
        horzLines: { color: 'rgba(43, 49, 57, 0.4)' },
      },
      crosshair: {
        vertLine: {
          color: '#fcd535',
          width: 1,
          style: 3, // dashed
          labelBackgroundColor: '#2b3139',
        },
        horzLine: {
          color: '#fcd535',
          width: 1,
          style: 3,
          labelBackgroundColor: '#2b3139',
        },
      },
      rightPriceScale: {
        borderColor: '#2b3139',
        scaleMargins: {
          top: 0.1,
          bottom: 0.22,
        },
      },
      timeScale: {
        borderColor: '#2b3139',
        timeVisible: true,
        secondsVisible: false,
      },
    });

    chartRef.current = chart;

    // Add Candlestick Series
    const candleSeries = chart.addSeries(CandlestickSeries, {
      upColor: '#0ecb81',
      downColor: '#f6465d',
      borderVisible: true,
      borderUpColor: '#0ecb81',
      borderDownColor: '#f6465d',
      wickUpColor: '#0ecb81',
      wickDownColor: '#f6465d',
    });
    candleSeriesRef.current = candleSeries;

    // Add Volume Series
    // `priceScaleId: ''` là **overlay price scale** (cùng pane, scale ẩn). Đã xác minh v5 vẫn
    // giữ cơ chế này: `priceScaleId?: string` còn trong option của series và chart có
    // `overlayPriceScales`. Nếu `tsc` hoặc AC-4 (browser) báo hỏng thì chuyển sang pane
    // riêng: `addSeries(HistogramSeries, opts, 1)`.
    const volumeSeries = chart.addSeries(HistogramSeries, {
      priceFormat: {
        type: 'volume',
      },
      priceScaleId: '', // Overlay on bottom
    });
    volumeSeries.priceScale().applyOptions({
      scaleMargins: {
        top: 0.8,
        bottom: 0,
      },
    });
    volumeSeriesRef.current = volumeSeries;

    // Format candle and volume data
    const formattedCandles = candles.map((c) => ({
      time: c.time as any,
      open: c.open,
      high: c.high,
      low: c.low,
      close: c.close,
    }));

    const formattedVolume = candles.map((c) => ({
      time: c.time as any,
      value: c.volume,
      color: c.close >= c.open ? 'rgba(14, 203, 129, 0.35)' : 'rgba(246, 70, 93, 0.35)',
    }));

    candleSeries.setData(formattedCandles);
    volumeSeries.setData(formattedVolume);

    // Crosshair move subscription for Legend
    chart.subscribeCrosshairMove((param) => {
      if (
        param.point === undefined ||
        !param.time ||
        param.point.x < 0 ||
        param.point.x > chartContainerRef.current!.clientWidth ||
        param.point.y < 0 ||
        param.point.y > chartContainerRef.current!.clientHeight
      ) {
        setHoveredCandle(null);
      } else {
        const candle = candles.find((c) => c.time === param.time);
        if (candle) {
          setHoveredCandle(candle);
        }
      }
    });

    // Resize Observer
    const resizeObserver = new ResizeObserver((entries) => {
      if (entries.length === 0 || !entries[0].contentRect) return;
      const { width, height } = entries[0].contentRect;
      chart.applyOptions({ width, height });
    });

    resizeObserver.observe(chartContainerRef.current);

    // Theme switch: re-apply palette live without recreating the chart
    // (preserves data + crosshair state). Observes lib/theme.ts data-theme attr.
    applyChartTheme(chart, getChartTheme());
    const themeObserver = new MutationObserver(() => {
      applyChartTheme(chart, getChartTheme());
    });
    themeObserver.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['data-theme', 'class'],
    });

    return () => {
      resizeObserver.disconnect();
      themeObserver.disconnect();
      chart.remove();
      chartRef.current = null;
    };
  }, [candles]);

  // Update latest price when contract tick updates
  useEffect(() => {
    if (!candleSeriesRef.current || candles.length === 0) return;
    const lastCandle = candles[candles.length - 1];
    if (lastCandle) {
      candleSeriesRef.current.update({
        time: lastCandle.time as any,
        open: lastCandle.open,
        high: Math.max(lastCandle.high, contract.lastPrice),
        low: Math.min(lastCandle.low, contract.lastPrice),
        close: contract.lastPrice,
      });
    }
  }, [contract.lastPrice, candles]);

  const activeCandle = hoveredCandle || candles[candles.length - 1];
  const isUp = contract.change >= 0;
  const priceColor = isUp ? 'var(--trading-up)' : 'var(--trading-down)';

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', width: '100%', position: 'relative' }}>
      {/* Chart Top Bar */}
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          padding: '6px 12px',
          borderBottom: '1px solid var(--hairline-on-dark)',
          backgroundColor: 'var(--surface-card-dark)',
          flexWrap: 'wrap',
          gap: '8px',
        }}
      >
        {/* Symbol & Ticker metrics */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '14px' }}>
          <div>
            <span style={{ fontSize: '15px', fontWeight: 700, color: 'var(--text-on-dark)' }}>
              {contract.symbol}
            </span>
            <span style={{ fontSize: '11px', color: 'var(--text-muted)', marginLeft: '6px' }}>
              {contract.name} ({contract.exchange})
            </span>
          </div>

          <div style={{ display: 'flex', alignItems: 'baseline', gap: '8px' }}>
            <span style={{ fontSize: '18px', fontWeight: 700, color: priceColor }} className="tabular-nums">
              {contract.lastPrice.toFixed(2)}
            </span>
            <span style={{ fontSize: '12px', fontWeight: 600, color: priceColor }} className="tabular-nums">
              {isUp ? `+${contract.changePercent.toFixed(2)}%` : `${contract.changePercent.toFixed(2)}%`}
            </span>
          </div>

          <div style={{ display: 'flex', gap: '12px', fontSize: '11px', color: 'var(--text-muted)' }}>
            <div>
              24h High: <span style={{ color: 'var(--text-body)', fontWeight: 500 }} className="tabular-nums">{contract.high.toFixed(2)}</span>
            </div>
            <div>
              24h Low: <span style={{ color: 'var(--text-body)', fontWeight: 500 }} className="tabular-nums">{contract.low.toFixed(2)}</span>
            </div>
            <div>
              24h Vol: <span style={{ color: 'var(--text-body)', fontWeight: 500 }} className="tabular-nums">{contract.volume.toLocaleString('vi-VN')}</span>
            </div>
          </div>
        </div>

        {/* Timeframe selector: nút hiện tại + menu nhóm (đóng khi chọn ngoài) */}
        <div style={{ position: 'relative' }}>
          <button
            onClick={() => setTfMenuOpen((v) => !v)}
            style={{
              padding: '2px 8px',
              fontSize: '11px',
              fontWeight: 600,
              color: 'var(--primary)',
              backgroundColor: 'var(--canvas-dark)',
              borderRadius: 'var(--radius-sm)',
              border: 'none',
              cursor: 'pointer',
            }}
          >
            {TIMEFRAME_LABELS[activeTimeframe] ?? activeTimeframe} ▾
          </button>
          {tfMenuOpen && (
            <>
              <div
                onClick={() => setTfMenuOpen(false)}
                style={{ position: 'fixed', inset: 0, zIndex: 19 }}
              />
              <div
                style={{
                  position: 'absolute', right: 0, top: '100%', zIndex: 20,
                  backgroundColor: 'var(--surface-elevated-dark)',
                  borderRadius: 'var(--radius-sm)', padding: '4px', minWidth: '128px',
                }}
              >
                {TIMEFRAME_GROUPS.map((g) => (
                  <div key={g.label}>
                    <div style={{ fontSize: '10px', color: 'var(--text-muted)', padding: '4px 8px 2px' }}>
                      {g.label}
                    </div>
                    {g.items.map((tf) => (
                      <div
                        key={tf}
                        onClick={() => { changeTimeframe(tf); setTfMenuOpen(false); }}
                        style={{
                          padding: '3px 8px', fontSize: '11px', cursor: 'pointer',
                          fontWeight: activeTimeframe === tf ? 600 : 400,
                          color: activeTimeframe === tf ? 'var(--primary)' : 'var(--text-body)',
                          borderRadius: 'var(--radius-xs)',
                          backgroundColor: activeTimeframe === tf ? 'var(--canvas-dark)' : 'transparent',
                        }}
                      >
                        {TIMEFRAME_LABELS[tf] ?? tf}
                      </div>
                    ))}
                  </div>
                ))}
              </div>
            </>
          )}
        </div>
      </div>

      {/* OHLC Bar Overlay Legend */}
      {activeCandle && (
        <div
          style={{
            position: 'absolute',
            top: '44px',
            left: '12px',
            zIndex: 10,
            display: 'flex',
            gap: '12px',
            fontSize: '11px',
            color: 'var(--text-muted)',
            pointerEvents: 'none',
          }}
          className="tabular-nums"
        >
          <span>
            Time:{' '}
            <strong style={{ color: 'var(--text-body)' }}>
              {new Date(activeCandle.time * 1000).toLocaleTimeString([], {
                hour: '2-digit',
                minute: '2-digit',
                hour12: false,
              })}
            </strong>
          </span>
          <span>O: <strong style={{ color: 'var(--text-body)' }}>{activeCandle.open.toFixed(2)}</strong></span>
          <span>H: <strong style={{ color: 'var(--trading-up)' }}>{activeCandle.high.toFixed(2)}</strong></span>
          <span>L: <strong style={{ color: 'var(--trading-down)' }}>{activeCandle.low.toFixed(2)}</strong></span>
          <span>C: <strong style={{ color: activeCandle.close >= activeCandle.open ? 'var(--trading-up)' : 'var(--trading-down)' }}>{activeCandle.close.toFixed(2)}</strong></span>
          <span>Vol: <strong style={{ color: 'var(--text-body)' }}>{activeCandle.volume}</strong></span>
        </div>
      )}

      {/* Chart Canvas Area */}
      <div ref={chartContainerRef} style={{ flex: 1, width: '100%', minHeight: '260px', position: 'relative' }}>
        {/* 07-25: overlay tối thiểu — loading khi fetch, empty khi không nến.
            Tái dùng màu chữ sẵn có, không design system mới. */}
        {candles.length === 0 && (
          <div
            style={{
              position: 'absolute', inset: 0, zIndex: 5, display: 'flex',
              alignItems: 'center', justifyContent: 'center', fontSize: '12px',
              color: 'var(--text-muted)', pointerEvents: 'none',
            }}
          >
            {candlesStatus === 'loading' ? 'Đang tải nến…' : 'Chưa có dữ liệu nến'}
          </div>
        )}
      </div>
    </div>
  );
};
