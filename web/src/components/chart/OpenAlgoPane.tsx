'use client';

import React, { useEffect, useRef } from 'react';
import { createChart, darkTheme, lightTheme, type Chart, type SeriesApi, type IndicatorApi } from 'openalgo-charts';
import { compileOscript, applyOscriptStudy } from '@/lib/oscriptRunner';
// Tier indicators: phải import trước `addIndicator` (descriptors lazy theo docs).
import 'openalgo-charts/indicators';
import { EngineCandle, IndicatorSpec, IndicatorId } from '@/lib/chartEngine';
import type { ChartKind } from './ChartTypeMenu';

interface OpenAlgoPaneProps {
  candles: EngineCandle[];
  indicators: IndicatorSpec[];
  height?: number | string;
  /** 07-37 Task 5: toggle volume (mặc định hiện). */
  showVolume?: boolean;
  /** 07-40 Task 1: kiểu nến (thử swap addSeries — lib ghi nhận đủ 4 type). */
  chartType?: ChartKind;
  /** 07-38 dùng để gắn openscript study lên cùng chart (type-only, không runtime). */
  onChartReady?: (chart: Chart) => void;
  /** 07-44: Openscript source để compile và apply study. */
  oscriptSource?: string | null;
  /** 07-44: Nonce để trigger re-apply khi source thay đổi. */
  oscriptNonce?: number;
  /** 07-44: Callback khi có lỗi compile/apply. */
  onOscriptResult?: (error: string | null) => void;
}

// IndicatorSpec.id → id của lib (đã verify có trong catalogue 2.6.0:
// sma/ema/rsi/macd/bollinger đều là built-ins).
const LIB_ID: Record<IndicatorId, string> = {
  sma: 'sma',
  ema: 'ema',
  wma: 'wma',
  rsi: 'rsi',
  macd: 'macd',
  bollinger: 'bollinger',
  vwap: 'vwap',
};

// Theme đi theo global setting (`data-theme="light"` ⇔ sáng, vắng ⇔ tối — đúng
// quy ước `theme.ts` + `TradingChart.getChartTheme`). Canvas bỏ qua CSS vars nên
// phải đẩy palette qua API, như TradingChart.applyChartTheme.
function isLightTheme(): boolean {
  if (typeof document === 'undefined') return false;
  return document.documentElement.getAttribute('data-theme') === 'light';
}

export const OpenAlgoPane: React.FC<OpenAlgoPaneProps> = ({ candles, indicators, height = 480, showVolume = true, chartType = 'candle', onChartReady, oscriptSource, oscriptNonce, onOscriptResult }) => {
  const containerRef = useRef<HTMLDivElement>(null);
  const chartRef = useRef<Chart | null>(null);
  const seriesRef = useRef<SeriesApi | null>(null);
  const volRef = useRef<SeriesApi | null>(null);
  const handlesRef = useRef<Map<string, IndicatorApi>>(new Map());
  const readyRef = useRef(onChartReady);
  const oscriptRef = useRef(oscriptSource);
  const oscriptNonceRef = useRef(oscriptNonce);
  const registeredIdRef = useRef<string | null>(null);
  readyRef.current = onChartReady;
  oscriptRef.current = oscriptSource;
  oscriptNonceRef.current = oscriptNonce;

  // Tạo chart 1 lần + destroy cleanup (StrictMode double-mount an toàn).
  // Theme khởi tạo theo global setting; MutationObserver đổi theme runtime
  // (pattern TradingChart: observer [data-theme,class]).
  useEffect(() => {
    if (!containerRef.current) return;
    const chart = createChart(containerRef.current, { theme: isLightTheme() ? lightTheme : darkTheme });
    chartRef.current = chart;
    seriesRef.current = chart.addSeries('candlestick');
    volRef.current = chart.addSeries('histogram', { priceScaleId: '' });
    readyRef.current?.(chart);
    const obs = new MutationObserver(() => {
      chartRef.current?.applyOptions({ theme: isLightTheme() ? lightTheme : darkTheme });
    });
    obs.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
    return () => {
      obs.disconnect();
      handlesRef.current.clear();
      seriesRef.current = null;
      volRef.current = null;
      chart.destroy();
      chartRef.current = null;
    };
  }, []);

  // 07-40 Task 1: swap series theo chartType (gỡ + thêm + nạp lại, giữ indicators).
  useEffect(() => {
    const chart = chartRef.current;
    if (!chart) return;
    const type = chartType === 'candle' ? 'candlestick' : chartType === 'bars' ? 'bar' : chartType;
    try {
      seriesRef.current?.remove();
    } catch {
      /* đã gỡ */
    }
    try {
      const s = chart.addSeries(type, {});
      seriesRef.current = s;
      if (chartType === 'line' || chartType === 'area') {
        s.setData(candles.map((c) => ({ time: c.time, value: c.close })));
      } else {
        s.setData(candles.map((c) => ({ time: c.time, open: c.open, high: c.high, low: c.low, close: c.close, volume: c.volume })));
      }
    } catch {
      /* type không tương thích — giữ series cũ */
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [chartType]);

  // Đẩy bars (Bar.time = UTCSeconds = unix giây của SACT, volume optional).
  // Map theo kiểu hiện tại (line/area chỉ cần value).
  useEffect(() => {
    if (chartType === 'line' || chartType === 'area') {
      seriesRef.current?.setData(candles.map((c) => ({ time: c.time, value: c.close })));
    } else {
      seriesRef.current?.setData(
        candles.map((c) => ({ time: c.time, open: c.open, high: c.high, low: c.low, close: c.close, volume: c.volume })),
      );
    }
    volRef.current?.setData(candles.map((c) => ({ time: c.time, value: c.volume })));
  }, [candles, chartType]);

  // Toggle volume (applyOptions visible — API chuẩn của SeriesApi).
  useEffect(() => {
    volRef.current?.applyOptions({ visible: showVolume });
  }, [showVolume]);

  // Diff indicators: key = `${id}:${lineIdx}` (multi-line MA1/MA2…).
  // Settings key verify runtime 2.6.0 (node, 2026-10-10):
  // sma/ema/wma {length,source,color} · bollinger {length,stdDev,source} ·
  // vwap defaults (anchored) · rsi {length,source} · macd defaults.
  useEffect(() => {
    const chart = chartRef.current;
    if (!chart) return;
    const want = new Map<string, { id: IndicatorId; settings: Record<string, unknown> }>();
    for (const spec of indicators) {
      spec.lines.forEach((ln, i) => {
        if (!ln.enabled) return;
        const key = `${spec.id}:${i}`;
        switch (spec.id) {
          case 'sma':
          case 'ema':
          case 'wma':
            want.set(key, { id: spec.id, settings: { length: ln.period, source: ln.source, color: ln.color } });
            break;
          case 'bollinger':
            want.set(key, { id: spec.id, settings: { length: ln.period, stdDev: spec.stdDev ?? 2, source: ln.source } });
            break;
          case 'vwap':
            want.set(key, { id: spec.id, settings: {} });
            break;
          case 'rsi':
            want.set(key, { id: spec.id, settings: { length: ln.period, source: ln.source, color: ln.color } });
            break;
          case 'macd':
            want.set(key, { id: spec.id, settings: {} });
            break;
        }
      });
    }
    const gone: string[] = [];
    handlesRef.current.forEach((handle, key) => {
      if (!want.has(key)) {
        try {
          handle.remove();
        } catch {
          /* đã gỡ */
        }
        gone.push(key);
      }
    });
    for (const key of gone) handlesRef.current.delete(key);
    want.forEach((w, key) => {
      if (handlesRef.current.has(key)) return;
      try {
        handlesRef.current.set(key, chart.addIndicator(LIB_ID[w.id], w.settings));
      } catch {
        /* id/settings lạ — bỏ qua, chart còn nguyên */
      }
    });
  }, [candles, indicators]);

  // 07-44: Compile và apply openscript study khi oscriptNonce thay đổi (qua oscriptRunner).
  useEffect(() => {
    if (!chartRef.current || !oscriptRef.current) return;
    const chart = chartRef.current;
    const source = oscriptRef.current;
    let cancelled = false;

    try {
      const { diagnostics, descriptor, id } = compileOscript(source);
      if (diagnostics || !descriptor || !id) {
        if (!cancelled) onOscriptResult?.(diagnostics ?? 'Không sinh được chương trình');
        return;
      }
      applyOscriptStudy(chart, descriptor, id);
      registeredIdRef.current = id;
      if (!cancelled) onOscriptResult?.(null);
    } catch (err: unknown) {
      if (!cancelled) onOscriptResult?.(`Lỗi compile: ${err instanceof Error ? err.message : String(err)}`);
    }

    return () => {
      cancelled = true;
    };
  }, [oscriptNonce, onOscriptResult]);

  // 07-42-FIX: lib tự ResizeObserver container (fullscreen lan xuống, không cần gọi tay).

  return <div ref={containerRef} style={{ width: '100%', height }} />;
};