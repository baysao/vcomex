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
  IPriceLine,
  ColorType,
  CrosshairMode,
  LineStyle,
  Time,
  createSeriesMarkers,
  ISeriesMarkersPluginApi,
  CandlestickSeries,
  HistogramSeries,
  LineSeries,
  BarSeries,
  AreaSeries,
} from 'lightweight-charts';
import { Contract, CandleData, Order, ExecutionReport, Position } from '@/types/trading';
import { ContractInfoTab } from './ContractInfoTab';
import type { ChartKind } from './ChartTypeMenu';
import type { ChartStyle, CandleStyle } from './ChartStylePopup';
import type { ViewLayers, PriceAlert } from './ViewOptionsMenu';
import {
  IndicatorSpec,
  sourceValues,
  calcSMA,
  calcEMA,
  calcWMA,
  calcVWAP,
  calcRSI,
  calcMACD,
  calcBollinger,
} from '@/lib/chartEngine';

interface TradingChartProps {
  contract: Contract;
  candles: CandleData[];
  // 07-25: timeframe nâng lên hook (nguồn refetch). Optional để tương thích —
  // không truyền thì chart giữ state local như cũ (nút chết như trước).
  activeTimeframe?: string;
  onTimeframeChange?: (tf: string) => void;
  // Trạng thái nguồn nến: loading/live/fallback. Không truyền ⇒ không overlay.
  candlesStatus?: 'loading' | 'live' | 'fallback';
  // 07-34: lazy-load lịch sử — chart gọi khi cuộn sát lề trái. Không truyền ⇒ giữ hành vi cũ.
  onNeedOlder?: () => void;
  // 07-37: specs chỉ báo từ IndicatorPopup (page sở hữu). Không truyền ⇒ chart trơn như cũ.
  indicators?: IndicatorSpec[];
  // 07-37 Task 5: toggle volume/lưới từ toolbar. Mặc định hiện (hành vi cũ).
  showVolume?: boolean;
  showGrid?: boolean;
  // 07-37 Task 6: ẩn menu timeframe riêng (dùng toolbar chung của page) +
  // slot render toolbar chung NGAY DƯỚI tab bar chính.
  hideTools?: boolean;
  toolbar?: React.ReactNode;
  // 07-39 Task 1: đích thời gian từ TimeToolsPopup (nonce để effect chạy đúng 1 lần).
  timeTarget?: { single?: number; from?: number; to?: number; nonce: number } | null;
  onTimeTargetApplied?: () => void;
  // 07-39 Task 2: overlay so sánh 1 mã (đường cam, giá tuyệt đối — không chuẩn hóa %).
  // 07-39 Task 5: 3 mode — price (overlay giá), percent (pane %, chuẩn hóa từ close đầu),
  // pane (pane riêng giá tuyệt đối). Pane riêng đếm như indicator để dọn sạch.
  compare?: { symbol: string; closes: { time: number; value: number }[]; mode: 'percent' | 'price' | 'pane' } | null;
  // 07-39 Task 4: ghim mốc xem (tab Neo). time = unix giây chốt lúc Xác nhận.
  anchor?: { enabled: boolean; point: 'day' | 'hour' | 'minute'; showLine: boolean; keepRange: boolean; time: number | null } | null;
  // 07-40 Task 1: kiểu nến (dropdown Nến/Đường/Thanh/Vùng). Mặc định nến như cũ.
  chartType?: ChartKind;
  // 07-40 Task 2: style nền/lưới từ ChartStylePopup (giá trị popup thắng theme).
  chartStyle?: ChartStyle;
  // 07-40 follow-up tab Mã: màu nến/viền/râu + kiểu markers khớp lệnh.
  candle?: CandleStyle;
  // 07-40 Task 3: 9 view layers + dữ liệu có sẵn (orders/executions/positions
  // cùng symbol, alerts local, preview từ DOM). Không truyền ⇒ chart trơn như cũ.
  layers?: ViewLayers;
  orders?: Order[];
  executions?: ExecutionReport[];
  positions?: Position[];
  alerts?: PriceAlert[];
  previewPrice?: number | null;
  // 07-44-FIX5: nút zoom nội tại gọi expand-in-page của page. Không truyền ⇒ giữ fullscreen nội như cũ.
  isExpanded?: boolean;
  onToggleExpand?: () => void;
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

// 07-40 Task 2: đẩy style custom từ ChartStylePopup — giá trị popup thắng theme.
// Không truyền style ⇒ giữ palette theme như cũ.
function applyChartStyle(chart: IChartApi, s?: ChartStyle): void {
  if (!s) return;
  chart.applyOptions({
    layout: {
      background: { type: ColorType.Solid, color: s.bg },
    },
    grid: {
      vertLines: { color: s.gridVC, visible: s.gridV, style: s.gridVS },
      horzLines: { color: s.gridHC, visible: s.gridH, style: s.gridHS },
    },
  });
}

export const TradingChart: React.FC<TradingChartProps> = ({
  contract,
  candles,
  activeTimeframe: activeTimeframeProp,
  onTimeframeChange,
  candlesStatus,
  onNeedOlder,
  indicators,
  showVolume = true,
  showGrid = true,
  hideTools = false,
  toolbar,
  timeTarget,
  onTimeTargetApplied,
  compare,
  anchor,
  chartType = 'candle',
  chartStyle,
  candle,
  layers,
  orders,
  executions,
  positions,
  alerts,
  previewPrice,
  isExpanded: isExpandedProp,
  onToggleExpand,
}) => {
  const chartContainerRef = useRef<HTMLDivElement>(null);
  const chartRef = useRef<IChartApi | null>(null);
  // 07-40 Task 1: series chính đổi dạng theo chartType — ref any có chủ đích
  // (4 definition cho 4 kiểu setData/update khác nhau; union generic rườm rà
  // mà không thêm an toàn nào ở đây vì point đã map đúng kind trước khi gọi).
  const mainSeriesRef = useRef<ISeriesApi<any> | null>(null);
  const volumeSeriesRef = useRef<ISeriesApi<'Histogram'> | null>(null);
  // 07-34: ref cho data + callback để effect tạo chart (chạy 1 lần) không stale.
  const candlesRef = useRef(candles);
  candlesRef.current = candles;
  const needOlderRef = useRef(onNeedOlder);
  needOlderRef.current = onNeedOlder;
  // 07-37: series + pane phụ của indicator (rebuild sạch khi specs đổi).
  const indSeriesRef = useRef<ISeriesApi<'Line' | 'Histogram'>[]>([]);
  const indPaneCountRef = useRef(0);
  // 07-39 Task 2: series overlay so sánh.
  const compareSeriesRef = useRef<ISeriesApi<'Line'> | null>(null);
  const comparePaneCountRef = useRef(0);
  // 07-39 Task 4: markers neo + vùng nhìn lưu khi đổi symbol.
  const anchorMarkersRef = useRef<ISeriesMarkersPluginApi<Time> | null>(null);
  const savedRangeRef = useRef<{ from: number; to: number } | null>(null);
  const prevSymbolRef = useRef(contract.symbol);
  // 07-40 Task 2/3: style ref (theme observer re-apply sau khi đẩy palette) +
  // price lines overlay (tĩnh + alerts tách riêng để tick không rebuild tất cả).
  const chartStyleRef = useRef(chartStyle);
  chartStyleRef.current = chartStyle;
  const overlayStaticRef = useRef<IPriceLine[]>([]);
  const overlayAlertRef = useRef<IPriceLine[]>([]);

  // 07-25: controlled khi consumer truyền timeframe (refetch ở hook),
  // uncontrolled như cũ khi không truyền.
  const [internalTimeframe, setInternalTimeframe] = useState<string>('1h');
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

    // Volume Series (pane chính, overlay ẩn) — tạo 1 lần, không theo chartType.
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

    // Crosshair move subscription for Legend (đọc qua ref để effect chạy 1 lần).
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
        const candle = candlesRef.current.find((c) => c.time === param.time);
        if (candle) {
          setHoveredCandle(candle);
        }
      }
    });

    // 07-34: cuộn sát lề trái ⇒ xin chunk cũ hơn (hook prepend, chart không reset).
    const onRangeChange = (range: { from: number; to: number } | null) => {
      if (range && range.from < 5) needOlderRef.current?.();
    };
    chart.timeScale().subscribeVisibleLogicalRangeChange(onRangeChange);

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
      // 07-40 Task 2: palette theme ghi đè — đẩy lại style custom (nếu có).
      applyChartStyle(chart, chartStyleRef.current);
    });
    themeObserver.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['data-theme', 'class'],
    });

    return () => {
      chart.timeScale().unsubscribeVisibleLogicalRangeChange(onRangeChange);
      resizeObserver.disconnect();
      themeObserver.disconnect();
      chart.remove();
      chartRef.current = null;
      // 07-37: reset đếm pane indicator — StrictMode remount dùng lại refs,
      // không reset là removePane(0) gỡ nhầm pane nến chính.
      indSeriesRef.current = [];
      indPaneCountRef.current = 0;
      compareSeriesRef.current = null;
      comparePaneCountRef.current = 0;
      anchorMarkersRef.current = null;
      overlayStaticRef.current = [];
      overlayAlertRef.current = [];
    };
    // 07-34: tạo chart 1 lần (deps []) — data nạp ở effect riêng để prepend
    // chunk cũ không reset vị trí cuộn. Không có prop reactive nào trong effect
    // ngoài ref (quy ước ref pattern như candlesCacheRef ở useTradingState).
  }, []);

  // 07-40 Task 1: dựng series chính theo chartType (gọi lúc mount + mỗi lần đổi kiểu).
  // Gỡ series cũ → thêm mới → nạp full data → gắn lại markers neo.
  // 07-40 follow-up tab Mã: màu nến lấy từ `candle` (mặc định giữ palette cũ).
  const buildMainSeries = (chart: IChartApi, kind: ChartKind, cs?: CandleStyle) => {
    if (mainSeriesRef.current) {
      try {
        chart.removeSeries(mainSeriesRef.current);
      } catch {
        /* đã gỡ */
      }
      mainSeriesRef.current = null;
    }
    const ohlc = candles.map((c) => ({
      time: c.time as any,
      open: c.open,
      high: c.high,
      low: c.low,
      close: c.close,
    }));
    const lineVals = candles.map((c) => ({ time: c.time as any, value: c.close }));
    switch (kind) {
      case 'line':
        mainSeriesRef.current = chart.addSeries(LineSeries, {
          color: '#2962ff', lineWidth: 2, priceLineVisible: false, lastValueVisible: true,
        });
        mainSeriesRef.current.setData(lineVals);
        break;
      case 'area':
        mainSeriesRef.current = chart.addSeries(AreaSeries, {
          lineColor: '#2962ff', topColor: 'rgba(41, 98, 255, 0.4)', bottomColor: 'rgba(41, 98, 255, 0)',
          priceLineVisible: false, lastValueVisible: true,
        });
        mainSeriesRef.current.setData(lineVals);
        break;
      case 'bars':
        mainSeriesRef.current = chart.addSeries(BarSeries, {
          upColor: '#0ecb81', downColor: '#f6465d',
        });
        mainSeriesRef.current.setData(ohlc);
        break;
      case 'candle':
      default:
        mainSeriesRef.current = chart.addSeries(CandlestickSeries, {
          upColor: cs?.bodyUp ?? '#0ecb81',
          downColor: cs?.bodyDown ?? '#f6465d',
          borderVisible: (cs?.borderStyle ?? 'solid') === 'solid',
          borderUpColor: cs?.borderUp ?? '#0ecb81',
          borderDownColor: cs?.borderDown ?? '#f6465d',
          wickUpColor: cs?.wickUp ?? '#0ecb81',
          wickDownColor: cs?.wickDown ?? '#f6465d',
        });
        mainSeriesRef.current.setData(ohlc);
        break;
    }
    anchorMarkersRef.current = mainSeriesRef.current
      ? createSeriesMarkers(mainSeriesRef.current, [])
      : null;
  };

  useEffect(() => {
    const chart = chartRef.current;
    if (!chart) return;
    buildMainSeries(chart, chartType, candle);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [chartType, candle]);

  // 07-34: nạp nến vào series có sẵn mỗi khi mảng đổi (initial, prepend older,
  // refetch mới). setData giữ nguyên vị trí cuộn hiện tại của user.
  useEffect(() => {
    if (!mainSeriesRef.current || !volumeSeriesRef.current) return;
    if (chartType === 'line' || chartType === 'area') {
      mainSeriesRef.current.setData(
        candles.map((c) => ({ time: c.time as any, value: c.close }))
      );
    } else {
      mainSeriesRef.current.setData(
        candles.map((c) => ({
          time: c.time as any,
          open: c.open,
          high: c.high,
          low: c.low,
          close: c.close,
        }))
      );
    }
    volumeSeriesRef.current.setData(
      candles.map((c) => ({
        time: c.time as any,
        value: c.volume,
        color: c.close >= c.open ? 'rgba(14, 203, 129, 0.35)' : 'rgba(246, 70, 93, 0.35)',
      }))
    );
  }, [candles, chartType]);

  // Update latest price when contract tick updates
  useEffect(() => {
    if (!mainSeriesRef.current || candles.length === 0) return;
    const lastCandle = candles[candles.length - 1];
    if (lastCandle) {
      if (chartType === 'line' || chartType === 'area') {
        mainSeriesRef.current.update({ time: lastCandle.time as any, value: contract.lastPrice });
      } else {
        mainSeriesRef.current.update({
          time: lastCandle.time as any,
          open: lastCandle.open,
          high: Math.max(lastCandle.high, contract.lastPrice),
          low: Math.min(lastCandle.low, contract.lastPrice),
          close: contract.lastPrice,
        });
      }
    }
  }, [contract.lastPrice, candles, chartType]);

  // 07-37 Task 5: toggle volume/lưới runtime (giữ màu theme, chỉ đổi visible).
  useEffect(() => {
    volumeSeriesRef.current?.applyOptions({ visible: showVolume });
  }, [showVolume]);
  useEffect(() => {
    chartRef.current?.applyOptions({
      grid: { vertLines: { visible: showGrid }, horzLines: { visible: showGrid } },
    });
  }, [showGrid]);

  // 07-40 Task 2: style custom thắng theme (effect chạy sau theme lúc mount).
  useEffect(() => {
    const chart = chartRef.current;
    if (!chart) return;
    applyChartStyle(chart, chartStyle);
  }, [chartStyle]);

  // 07-40 Task 3: Đường giá (last-value line) / Thang đo / Tiêu điểm (crosshair).
  useEffect(() => {
    const vis = layers?.priceLine ?? true;
    mainSeriesRef.current?.applyOptions({ lastValueVisible: vis, priceLineVisible: vis });
  }, [layers?.priceLine, chartType, candle]);
  useEffect(() => {
    chartRef.current?.priceScale('right').applyOptions({ visible: layers?.scale ?? true });
  }, [layers?.scale]);
  useEffect(() => {
    chartRef.current?.applyOptions({
      crosshair: { mode: (layers?.focus ?? true) ? CrosshairMode.Normal : CrosshairMode.Hidden },
    });
  }, [layers?.focus]);

  // 07-39 Task 1: nhảy tới ngày/khoảng từ TimeToolsPopup. Index suy từ mảng nến
  // (không có API time→index), kẹp vào biên khi ngoài dữ liệu. Chạy theo nonce.
  useEffect(() => {
    const chart = chartRef.current;
    if (!chart || !timeTarget || candles.length === 0) return;
    const times = candles.map((c) => c.time);
    const idxAtOrAfter = (t: number): number => {
      for (let i = 0; i < times.length; i++) {
        if (times[i] >= t) return i;
      }
      return times.length - 1;
    };
    if (timeTarget.single !== undefined) {
      chart.timeScale().scrollToPosition(idxAtOrAfter(timeTarget.single), true);
    } else if (timeTarget.from !== undefined && timeTarget.to !== undefined) {
      const a = idxAtOrAfter(timeTarget.from);
      const b = idxAtOrAfter(timeTarget.to);
      if (b > a) chart.timeScale().setVisibleLogicalRange({ from: a, to: b });
      else chart.timeScale().scrollToPosition(a, true);
    }
    onTimeTargetApplied?.();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [timeTarget?.nonce]);
  // 07-39 Task 4: ghim mốc xem. Đổi symbol + keepRange ⇒ lưu vùng nhìn;
  // candles mới về ⇒ restore. Đổi TF + enabled ⇒ cuộn tới mốc neo nếu ngoài vùng nhìn.
  // Dây neo = marker mũi tên + text (lib không có vertical-line primitive).
  useEffect(() => {
    const chart = chartRef.current;
    if (!chart) return;
    if (contract.symbol !== prevSymbolRef.current) {
      prevSymbolRef.current = contract.symbol;
      if (anchor?.keepRange) {
        const r = chart.timeScale().getVisibleLogicalRange();
        savedRangeRef.current = r ? { from: r.from, to: r.to } : null;
      } else {
        savedRangeRef.current = null;
      }
    }
  }, [contract.symbol, anchor?.keepRange]);
  // 07-40 Task 3: markers (neo + lịch sử khớp) do effect overlays vẽ chung —
  // hai effect cùng setMarkers sẽ ghi đè nhau nên ở đây chỉ cuộn.
  useEffect(() => {
    const chart = chartRef.current;
    if (!chart) return;
    if (savedRangeRef.current) {
      chart.timeScale().setVisibleLogicalRange(savedRangeRef.current);
      savedRangeRef.current = null;
      return;
    }
    if (anchor?.enabled && anchor.time !== null && anchor.time !== undefined && candles.length > 0) {
      const unit = anchor.point === 'day' ? 86400 : anchor.point === 'hour' ? 3600 : 60;
      const snapped = Math.floor(anchor.time / unit) * unit;
      const times = candles.map((c) => c.time);
      let idx = times.length - 1;
      for (let i = 0; i < times.length; i++) {
        if (times[i] >= snapped) {
          idx = i;
          break;
        }
      }
      const r = chart.timeScale().getVisibleLogicalRange();
      if (!r || idx < r.from || idx > r.to) {
        chart.timeScale().scrollToPosition(idx, true);
      }
    }
  }, [candles, anchor, chartType]);

  // 07-40 Task 3: rebuild overlays tĩnh — pending/avg/preview lines + markers
  // (neo + fills). Alerts tách effect riêng để tick không rebuild tất cả.
  useEffect(() => {
    const series = mainSeriesRef.current;
    if (!series || candles.length === 0) return;
    for (const pl of overlayStaticRef.current) {
      try {
        series.removePriceLine(pl);
      } catch {
        /* series đã tái tạo */
      }
    }
    overlayStaticRef.current = [];
    const addLine = (price: number, color: string, title: string, style: LineStyle) => {
      try {
        overlayStaticRef.current.push(
          series.createPriceLine({ price, color, lineWidth: 1, lineStyle: style, axisLabelVisible: true, title }),
        );
      } catch {
        /* giá ngoài thang — bỏ qua */
      }
    };
    const sym = contract.symbol;
    if (layers?.pending ?? true) {
      (orders ?? [])
        .filter((o) => o.symbol === sym && o.leavesQuantity > 0)
        .slice(0, 50)
        .forEach((o) => addLine(o.price, '#ff9800', `Cho ${o.side} ${o.leavesQuantity}`, LineStyle.Dashed));
    }
    if (layers?.avgPrice ?? true) {
      const mine = (positions ?? []).filter((p) => p.symbol === sym && p.quantity > 0);
      const qty = mine.reduce((s, p) => s + p.quantity, 0);
      if (qty > 0) {
        const avg = mine.reduce((s, p) => s + p.avgCostPrice * p.quantity, 0) / qty;
        addLine(avg, '#0ecb81', `TB ${avg}`, LineStyle.Solid);
      }
    }
    if ((layers?.preview ?? true) && previewPrice !== undefined && previewPrice !== null) {
      addLine(previewPrice, '#848e9c', `Xem ${previewPrice}`, LineStyle.Dotted);
    }
    // Markers: neo + fills (snap về nến gần nhất vì markers phải khớp bar có sẵn).
    // Tab Mã: Mua/Bán = chấm tròn chữ B/S, Mũi tên = arrowUp/Down như cũ.
    const markers: { time: Time; position: 'inBar' | 'aboveBar' | 'belowBar'; color: string; shape: 'arrowUp' | 'arrowDown' | 'circle'; text: string }[] = [];
    if (anchor?.enabled && anchor.showLine && anchor.time !== null && anchor.time !== undefined) {
      const unit = anchor.point === 'day' ? 86400 : anchor.point === 'hour' ? 3600 : 60;
      const snapped = Math.floor(anchor.time / unit) * unit;
      const times = candles.map((c) => c.time);
      let idx = times.length - 1;
      for (let i = 0; i < times.length; i++) {
        if (times[i] >= snapped) {
          idx = i;
          break;
        }
      }
      markers.push({ time: times[idx] as Time, position: 'inBar', color: '#fcd535', shape: 'arrowUp', text: 'Neo' });
    }
    if (layers?.history ?? false) {
      const times = candles.map((c) => c.time);
      const nearest = (t: number): Time => {
        let best = times[times.length - 1];
        let bd = Math.abs(best - t);
        for (const ct of times) {
          const d = Math.abs(ct - t);
          if (d < bd) {
            bd = d;
            best = ct;
          }
        }
        return best as Time;
      };
      (executions ?? [])
        .filter((e) => e.symbol === sym)
        .slice(-100)
        .forEach((e) => {
          const t = Math.floor(new Date(e.execTime.replace(' ', 'T')).getTime() / 1000);
          const buy = e.side === 'BUY';
          const circle = (candle?.markerStyle ?? 'arrows') === 'buySell';
          markers.push({
            time: Number.isNaN(t) ? (times[times.length - 1] as Time) : nearest(t),
            position: buy ? 'belowBar' : 'aboveBar',
            color: buy ? '#0ecb81' : '#f6465d',
            shape: circle ? 'circle' : buy ? 'arrowUp' : 'arrowDown',
            text: circle ? (buy ? 'B' : 'S') : `${e.execPrice}`,
          });
        });
    }
    try {
      anchorMarkersRef.current?.setMarkers(markers);
    } catch {
      /* plugin theo series cũ */
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [candles, anchor, chartType, candle, layers, orders, executions, positions, previewPrice, contract.symbol]);

  // 07-40 Task 3: lines cảnh báo giá — đỏ, đổi xanh khi lastPrice chạm ±tick.
  useEffect(() => {
    const series = mainSeriesRef.current;
    if (!series) return;
    for (const pl of overlayAlertRef.current) {
      try {
        series.removePriceLine(pl);
      } catch {
        /* series đã tái tạo */
      }
    }
    overlayAlertRef.current = [];
    if (!(layers?.alerts ?? true)) return;
    const tick = contract.tickSize > 0 ? contract.tickSize : contract.lastPrice * 0.0005;
    for (const a of alerts ?? []) {
      const hit = Math.abs(contract.lastPrice - a.price) <= tick;
      try {
        overlayAlertRef.current.push(
          series.createPriceLine({
            price: a.price, color: hit ? '#0ecb81' : '#f6465d', lineWidth: 1,
            lineStyle: LineStyle.Dashed, axisLabelVisible: true, title: `CB ${a.price}`,
          }),
        );
      } catch {
        /* giá ngoài thang — bỏ qua */
      }
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [layers, alerts, contract.lastPrice, contract.symbol, contract.tickSize, chartType, candles]);

  // 07-39 Task 5: overlay so sánh 3 mode — dọn series + pane riêng trước khi vẽ mới.
  useEffect(() => {
    const chart = chartRef.current;
    if (!chart) return;
    if (compareSeriesRef.current) {
      try {
        chart.removeSeries(compareSeriesRef.current);
      } catch {
        /* đã gỡ */
      }
      compareSeriesRef.current = null;
    }
    for (let i = 0; i < comparePaneCountRef.current; i++) {
      try {
        chart.removePane(chart.panes().length - 1);
      } catch {
        break;
      }
    }
    comparePaneCountRef.current = 0;
    if (!compare || compare.closes.length === 0) return;
    if (compare.mode === 'percent') {
      const base = compare.closes.find((p) => p.value > 0)?.value ?? 0;
      if (base <= 0) return;
      chart.addPane();
      comparePaneCountRef.current = 1;
      const s = chart.panes()[chart.panes().length - 1].addSeries(LineSeries, {
        color: '#ff9800',
        lineWidth: 2,
        priceLineVisible: false,
        lastValueVisible: true,
        crosshairMarkerVisible: false,
        title: `${compare.symbol} %`,
      });
      s.setData(compare.closes.map((p) => ({ time: p.time as any, value: ((p.value - base) / base) * 100 })));
      compareSeriesRef.current = s;
      return;
    }
    const mkLine = (paneIdx: number) => {
      const s = (chart.panes()[paneIdx] ?? chart.panes()[0]).addSeries(LineSeries, {
        color: '#ff9800',
        lineWidth: 2,
        priceLineVisible: false,
        lastValueVisible: true,
        crosshairMarkerVisible: false,
        title: compare.symbol,
      });
      s.setData(compare.closes.map((p) => ({ time: p.time as any, value: p.value })));
      compareSeriesRef.current = s;
    };
    if (compare.mode === 'pane') {
      chart.addPane();
      comparePaneCountRef.current = 1;
      mkLine(chart.panes().length - 1);
    } else {
      mkLine(0);
    }
  }, [compare]);

  // 07-37: vẽ chỉ báo từ specs của IndicatorPopup. Rebuild toàn phần khi specs
  // đổi (vài series, đổi theo click Lưu) — cùng cách LightweightPane spike.
  useEffect(() => {
    const chart = chartRef.current;
    if (!chart || !indicators) return;
    for (const s of indSeriesRef.current) {
      try {
        chart.removeSeries(s);
      } catch {
        /* đã gỡ cùng pane */
      }
    }
    indSeriesRef.current = [];
    for (let i = 0; i < indPaneCountRef.current; i++) {
      try {
        chart.removePane(chart.panes().length - 1);
      } catch {
        break;
      }
    }
    indPaneCountRef.current = 0;
    if (candles.length === 0) return;

    const closes = candles.map((c) => c.close);
    const times = candles.map((c) => c.time);
    const line = (paneIdx: number, color: string, width: 1 | 2 = 1): ISeriesApi<'Line'> => {
      const s = (chart.panes()[paneIdx] ?? chart.panes()[0]).addSeries(LineSeries, {
        color,
        lineWidth: width,
        priceLineVisible: false,
        lastValueVisible: true,
        crosshairMarkerVisible: true,
      });
      indSeriesRef.current.push(s);
      return s;
    };
    const values = (vals: number[]) => times.map((t, i) => ({ time: t as any, value: vals[i] }));

    for (const spec of indicators) {
      const onLines = spec.lines.filter((l) => l.enabled);
      if (onLines.length === 0) continue;
      switch (spec.id) {
        case 'sma':
        case 'ema':
        case 'wma':
          for (const ln of onLines) {
            const vals = sourceValues(candles, ln.source);
            const out = spec.id === 'sma' ? calcSMA(vals, ln.period) : spec.id === 'ema' ? calcEMA(vals, ln.period) : calcWMA(vals, ln.period);
            line(0, ln.color, 2).setData(values(out));
          }
          break;
        case 'vwap':
          line(0, onLines[0].color, 2).setData(values(calcVWAP(candles)));
          break;
        case 'bollinger': {
          const ln = onLines[0];
          const bb = calcBollinger(sourceValues(candles, ln.source), ln.period, spec.stdDev ?? 2);
          line(0, ln.color).setData(values(bb.upper));
          line(0, ln.color, 2).setData(values(bb.middle));
          line(0, ln.color).setData(values(bb.lower));
          break;
        }
        case 'rsi': {
          chart.addPane();
          indPaneCountRef.current += 1;
          const ln = onLines[0];
          const s = line(chart.panes().length - 1, ln.color, 2);
          s.setData(values(calcRSI(sourceValues(candles, ln.source), ln.period)));
          const band = { color: '#787b86', lineStyle: LineStyle.Dashed, lineWidth: 1 as const, axisLabelVisible: true, title: '' };
          s.createPriceLine({ ...band, price: 70 });
          s.createPriceLine({ ...band, price: 30 });
          break;
        }
        case 'macd': {
          chart.addPane();
          indPaneCountRef.current += 1;
          const idx = chart.panes().length - 1;
          const { macd, signal, hist } = calcMACD(closes);
          line(idx, onLines[0].color).setData(values(macd));
          line(idx, '#ef5350').setData(values(signal));
          const h = (chart.panes()[idx] ?? chart.panes()[0]).addSeries(HistogramSeries, { priceScaleId: '' });
          indSeriesRef.current.push(h);
          h.setData(
            times.map((t, i) => ({
              time: t as any,
              value: hist[i],
              color: hist[i] >= 0 ? 'rgba(38, 166, 154, 0.5)' : 'rgba(239, 83, 80, 0.5)',
            })),
          );
          break;
        }
      }
    }
  }, [candles, indicators]);

  const [chartTab, setChartTab] = useState<'chart' | 'info' | 'data' | 'analysis' | 'square'>('chart');
  const chartWrapperRef = useRef<HTMLDivElement>(null);

  const [isFullscreen, setIsFullscreen] = useState(false);
  const toggleFullscreen = () => {
    if (!chartWrapperRef.current) return;
    if (!document.fullscreenElement) {
      chartWrapperRef.current.requestFullscreen().then(() => setIsFullscreen(true)).catch(() => {});
    } else {
      document.exitFullscreen().then(() => setIsFullscreen(false)).catch(() => {});
    }
  };
  // 07-44-FIX5: page truyền expand-in-page thì nút zoom gọi nó; không thì fullscreen nội như cũ.
  const expanded = isExpandedProp ?? isFullscreen;
  const toggleZoom = onToggleExpand ?? toggleFullscreen;

  const activeCandle = hoveredCandle || candles[candles.length - 1];

  return (
    <div
      ref={chartWrapperRef}
      style={{
        display: 'flex',
        flexDirection: 'column',
        height: '100%',
        width: '100%',
        position: 'relative',
        backgroundColor: '#181a20',
      }}
    >
      {/* Binance Chart Navigation Tab Bar */}
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          height: '36px',
          padding: '0 12px',
          borderBottom: '1px solid var(--hairline-on-dark)',
          backgroundColor: '#181a20',
          gap: '8px',
          userSelect: 'none',
        }}
      >
        {/* Left Tabs: Đồ thị, Thông tin, Dữ liệu, Phân tích giao dịch, Square */}
        <div style={{ display: 'flex', alignItems: 'center', height: '100%', gap: '16px' }}>
          {[
            { id: 'chart', label: 'Đồ thị' },
            { id: 'info', label: 'Thông tin' },
            { id: 'data', label: 'Dữ liệu' },
            { id: 'analysis', label: 'Phân tích giao dịch' },
            { id: 'square', label: 'Square' },
          ].map((tab) => {
            const isActive = chartTab === tab.id;
            return (
              <button
                key={tab.id}
                onClick={() => setChartTab(tab.id as typeof chartTab)}
                style={{
                  height: '100%',
                  background: 'none',
                  border: 'none',
                  borderBottom: isActive ? '2px solid #F0B90B' : '2px solid transparent',
                  padding: '0 4px',
                  fontSize: '13px',
                  fontWeight: isActive ? 600 : 400,
                  color: isActive ? '#eaecef' : '#848e9c',
                  cursor: 'pointer',
                  display: 'flex',
                  alignItems: 'center',
                  transition: 'color 0.15s ease, border-color 0.15s ease',
                  boxSizing: 'border-box',
                }}
              >
                {tab.label}
              </button>
            );
          })}
        </div>

        {/* Right Tools: Timeframe selector (in chart mode) + AI + Noti + Fullscreen */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
          {chartTab === 'chart' && !hideTools && (
            <div style={{ position: 'relative' }}>
              <button
                onClick={() => setTfMenuOpen((v) => !v)}
                style={{
                  padding: '2px 8px',
                  fontSize: '11px',
                  fontWeight: 600,
                  color: '#F0B90B',
                  backgroundColor: '#2b313a',
                  borderRadius: '4px',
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
          )}

          {/* AI Badge icon */}
          <span
            style={{
              padding: '2px 6px',
              fontSize: '10px',
              fontWeight: 700,
              borderRadius: '4px',
              background: 'linear-gradient(135deg, #7c3aed 0%, #3b82f6 100%)',
              color: '#ffffff',
              cursor: 'pointer',
            }}
            title="Trợ lý AI Phân tích"
          >
            Ai
          </span>

          {/* Alert Bell icon */}
          <button
            style={{
              background: 'none',
              border: 'none',
              color: '#848e9c',
              fontSize: '13px',
              cursor: 'pointer',
              padding: '2px',
            }}
            title="Cảnh báo giá"
          >
            🔔
          </button>

          {/* 07-44-FIX5: nút zoom duy nhất (page điều khiển expand-in-page). */}
          <button
            onClick={toggleZoom}
            style={{
              background: 'none',
              border: 'none',
              color: '#848e9c',
              fontSize: '13px',
              cursor: 'pointer',
              padding: '2px',
            }}
            title={expanded ? 'Thu nhỏ' : 'Phóng to biểu đồ'}
          >
            {expanded ? '⤦' : '⤢'}
          </button>
        </div>
      </div>

      {/* 07-37 Task 6: toolbar chung của page (ChartToolbar) render NGAY DƯỚI tab bar chính. */}
      {toolbar}

      {/* Tab 1: Đồ thị (Candlestick Canvas) */}
      <div
        style={{
          display: chartTab === 'chart' ? 'flex' : 'none',
          flex: 1,
          flexDirection: 'column',
          minHeight: 0,
          position: 'relative',
          width: '100%',
        }}
      >
        {/* OHLC Bar Overlay Legend */}
        {activeCandle && (
          <div
            style={{
              position: 'absolute',
              top: '8px',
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
        <div ref={chartContainerRef} style={{ flex: 1, width: '100%', minHeight: 0, position: 'relative' }}>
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

      {/* Tab 2: Thông tin (SACT Contract Details) */}
      {chartTab === 'info' && (
        <div style={{ flex: 1, minHeight: 0, width: '100%' }}>
          <ContractInfoTab contract={contract} />
        </div>
      )}

      {/* Tab 3, 4, 5: Mockup Tabs */}
      {chartTab !== 'chart' && chartTab !== 'info' && (
        <div
          style={{
            flex: 1,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            color: '#848e9c',
            fontSize: '13px',
          }}
        >
          Tính năng đang được cập nhật…
        </div>
      )}
    </div>
  );
};
