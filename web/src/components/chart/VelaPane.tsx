'use client';

import React, { useEffect, useRef } from 'react';
import { Vela } from '@luxalgo/vela';
import type { IndicatorHandle } from '@luxalgo/vela';
// 07-42 Task 3 (option-a): Pine engine in-process (KHÔNG PineWorkerEngine ở spike).
import { PineEngine } from '@luxalgo/vela-pinets';
import { EngineCandle, IndicatorSpec, IndicatorId, IndicatorSource } from '@/lib/chartEngine';

interface VelaPaneProps {
  candles: EngineCandle[];
  indicators: IndicatorSpec[];
  height?: number | string;
  /** 07-42: toggle volume — chỉ có ở constructor (volume là layer single-instance,
   *  lib không lộ runtime toggle) nên đổi showVolume thì dựng lại chart. */
  showVolume?: boolean;
  symbol?: string;
  timeframe?: string;
  /** 07-42 Task 3: script Pine cần chạy (đổi nonce để chạy lại cùng source). */
  pineSource?: string | null;
  pineNonce?: number;
  /** Kết quả chạy Pine: null = ok, string = lỗi có cấu trúc (giữ study cũ). */
  onPineResult?: (error: string | null) => void;
}

// Nguồn popup (close/open/high/low) → tên nguồn của Vela ("Close"/... — viết hoa).
const VELA_SOURCE: Record<IndicatorSource, string> = {
  close: 'Close',
  open: 'Open',
  high: 'High',
  low: 'Low',
};

// IndicatorSpec.id → type native của Vela 0.8.3 (verify từ dist source, 2026-10-11):
// sma/ema {length,source,color} · moving-average WMA {maType,length,source,color} ·
// bollinger-bands {length,source,mult} · vwap defaults · rsi {length,source} · macd defaults.
const NATIVE_ID: Record<IndicatorId, string> = {
  sma: 'sma',
  ema: 'ema',
  wma: 'moving-average',
  rsi: 'rsi',
  macd: 'macd',
  bollinger: 'bollinger-bands',
  vwap: 'vwap',
};

function toOHLCV(candles: EngineCandle[]) {
  // OHLCV.time = Millis (ms); nến SACT unix giây ⇒ ×1000 (sai đơn vị là chart lệch).
  return candles.map((c) => ({ time: c.time * 1000, open: c.open, high: c.high, low: c.low, close: c.close, volume: c.volume }));
}

function isLightTheme(): boolean {
  if (typeof document === 'undefined') return false;
  return document.documentElement.getAttribute('data-theme') === 'light';
}

export const VelaPane: React.FC<VelaPaneProps> = ({ candles, indicators, height = 480, showVolume = true, symbol = 'FCOM', timeframe = 'D', pineSource = null, pineNonce = 0, onPineResult }) => {
  const containerRef = useRef<HTMLDivElement>(null);
  const chartRef = useRef<Vela | null>(null);
  const handlesRef = useRef<Map<string, IndicatorHandle>>(new Map());
  const pineResultRef = useRef(onPineResult);
  pineResultRef.current = onPineResult;

  // Tạo chart 1 lần + destroy cleanup (StrictMode double-mount an toàn).
  // Headless core — KHÔNG VelaWorkspace (workspace kéo topbar/persistence riêng,
  // thay toolbar Binance của mình). Attribution watermark GIỮ NGUYÊN (NOTICE license).
  useEffect(() => {
    if (!containerRef.current) return;
    const chart = new Vela(containerRef.current, {
      symbol,
      timeframe,
      // Bars tự cấp (offline) — không provider mạng, không fetch :8080.
      data: toOHLCV(candles),
      theme: isLightTheme() ? 'light' : 'dark',
      height,
      volume: showVolume,
      live: false, // tự đẩy data qua setMarket, không live qua provider
      drawings: false, // ẩn toolbar vẽ (giữ toolbar của mình)
      animations: { intro: false }, // spike: hiện nến ngay, không reveal
    });
    chartRef.current = chart;
    // 07-42 Task 3: đăng ký Pine engine MỘT lần theo vòng đời chart (in-process).
    try {
      chart.registerEngine('pine', new PineEngine());
    } catch {
      /* engine đã đăng ký — giữ nguyên */
    }
    const obs = new MutationObserver(() => {
      chartRef.current?.setTheme(isLightTheme() ? 'light' : 'dark');
    });
    obs.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
    return () => {
      obs.disconnect();
      handlesRef.current.clear();
      chart.destroy();
      chartRef.current = null;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [showVolume]);

  // Đẩy bars mới/symbol/TF: setMarket đổi tại chỗ (panes + indicators + subs giữ nguyên).
  useEffect(() => {
    const chart = chartRef.current;
    if (!chart) return;
    void chart.setMarket({ symbol, timeframe, data: toOHLCV(candles) });
  }, [candles, symbol, timeframe]);

  // Diff indicators: key = `${id}:${lineIdx}` (multi-line MA1/MA2…).
  useEffect(() => {
    const chart = chartRef.current;
    if (!chart) return;
    const want = new Map<string, { type: string; inputs: Record<string, string | number | boolean> }>();
    for (const spec of indicators) {
      spec.lines.forEach((ln, i) => {
        if (!ln.enabled) return;
        const key = `${spec.id}:${i}`;
        const source = VELA_SOURCE[ln.source];
        switch (spec.id) {
          case 'sma':
          case 'ema':
            want.set(key, { type: NATIVE_ID[spec.id], inputs: { length: ln.period, source, color: ln.color } });
            break;
          case 'wma':
            want.set(key, { type: 'moving-average', inputs: { maType: 'WMA', length: ln.period, source, color: ln.color } });
            break;
          case 'bollinger':
            want.set(key, { type: 'bollinger-bands', inputs: { length: ln.period, source, mult: spec.stdDev ?? 2 } });
            break;
          case 'vwap':
            want.set(key, { type: 'vwap', inputs: {} });
            break;
          case 'rsi':
            want.set(key, { type: 'rsi', inputs: { length: ln.period, source, color: ln.color } });
            break;
          case 'macd':
            want.set(key, { type: 'macd', inputs: { color: ln.color } });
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
        // addNativeIndicator fail-soft với type lạ (trả handle lỗi, không throw).
        handlesRef.current.set(key, chart.addNativeIndicator(w.type, { inputs: w.inputs }));
      } catch {
        /* type/settings lạ — bỏ qua, chart còn nguyên */
      }
    });
  }, [candles, indicators]);

  // 07-42 Task 3: chạy Pine qua runIndicator (lỗi có cấu trúc, không legend chết,
  // fail giữ study cũ — Apply fail không đụng handles native).
  useEffect(() => {
    const chart = chartRef.current;
    if (!chart || pineSource == null) return;
    let cancelled = false;
    chart
      .runIndicator(pineSource)
      .then((r) => {
        if (cancelled) return;
        if (r.ok) {
          pineResultRef.current?.(null);
        } else {
          const err = r.error;
          pineResultRef.current?.(typeof err === 'string' ? err : JSON.stringify(err));
        }
      })
      .catch((e: unknown) => {
        if (!cancelled) pineResultRef.current?.(e instanceof Error ? e.message : String(e));
      });
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [pineNonce]);

  // 07-42-FIX: lan resize container (fullscreen) xuống lib (dự phòng RO nội của Vela).
  useEffect(() => {
    const el = containerRef.current;
    const chart = chartRef.current;
    if (!el || !chart) return;
    const ro = new ResizeObserver(() => {
      try {
        chart.resize();
      } catch {
        /* resize giữa chừng — frame sau tự đúng */
      }
    });
    ro.observe(el);
    return () => ro.disconnect();
  }, []);

  return <div ref={containerRef} style={{ width: '100%', height }} />;
};
