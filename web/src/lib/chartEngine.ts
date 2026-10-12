/**
 * 07-37 — ChartEngine abstraction: hợp đồng chung để đổi kiểu chart (lightweight
 * vs openalgo) chỉ bằng một switch trên page.
 *
 * File PURE (types + toán chỉ báo display-side) — KHÔNG import lib chart nào để
 * cả hai engine dùng chung mà không kéo dependency lẫn nhau.
 *
 * Quy ước tiền: nến vào đây đã là `number` (đổi ở `marketApi.getHistory`, đúng
 * "display boundary" như legend `toFixed(2)` của TradingChart). Kết quả tính
 * KHÔNG được chảy ngược vào money/order path.
 */

export type ChartEngineKind = 'lightweight' | 'openalgo' | 'vela';

export interface EngineCandle {
  time: number; // unix seconds (UTCTimestamp của lightweight)
  open: number;
  high: number;
  low: number;
  close: number;
  volume: number;
}

export type IndicatorId = 'sma' | 'ema' | 'wma' | 'bollinger' | 'vwap' | 'rsi' | 'macd';

/** Nguồn giá tính toán (select "Đóng/Mở/Cao/Thấp" trong popup). Mặc định close. */
export type IndicatorSource = 'close' | 'open' | 'high' | 'low';

export function sourceValues(candles: EngineCandle[], source: IndicatorSource): number[] {
  return candles.map((c) => c[source]);
}

/** Một dòng vẽ của chỉ báo (MA1/MA2/MA3…): bật/tắt + period + màu + nguồn riêng. */
export interface IndicatorLineSpec {
  enabled: boolean;
  period: number;
  color: string;
  source: IndicatorSource;
}

export interface IndicatorSpec {
  id: IndicatorId;
  lines: IndicatorLineSpec[];
  /** Độ lệch chuẩn Bollinger. Mặc định 2. */
  stdDev?: number;
}

export interface IndicatorDef {
  id: IndicatorId;
  label: string;
  /** 'overlay' vẽ cùng pane nến, 'pane' cần pane riêng. */
  placement: 'overlay' | 'pane';
}

export const INDICATOR_DEFS: IndicatorDef[] = [
  { id: 'sma', label: 'MA', placement: 'overlay' },
  { id: 'ema', label: 'EMA', placement: 'overlay' },
  { id: 'wma', label: 'WMA', placement: 'overlay' },
  { id: 'bollinger', label: 'BOLL', placement: 'overlay' },
  { id: 'vwap', label: 'VWAP', placement: 'overlay' },
  { id: 'rsi', label: 'RSI', placement: 'pane' },
  { id: 'macd', label: 'MACD', placement: 'pane' },
];

export const MAIN_INDICATORS: IndicatorId[] = ['sma', 'ema', 'wma', 'bollinger', 'vwap'];
export const SUB_INDICATORS: IndicatorId[] = ['rsi', 'macd'];

/** Màu mặc định từng dòng (khớp ảnh mẫu Binance: vàng/hồng/tím/đỏ/xanh lá/cam). */
export const LINE_COLORS = ['#fcd535', '#e91e63', '#9c27b0', '#f6465d', '#0ecb81', '#ff9800'];

/** Spec mặc định (popup Đặt lại + page khởi tạo dùng chung một nguồn). */
export function defaultSpecs(): IndicatorSpec[] {
  return [
    { id: 'sma', lines: [
      { enabled: true, period: 7, color: LINE_COLORS[0], source: 'close' },
      { enabled: true, period: 25, color: LINE_COLORS[1], source: 'close' },
      { enabled: false, period: 99, color: LINE_COLORS[2], source: 'close' },
    ] },
    { id: 'ema', lines: [
      { enabled: false, period: 20, color: LINE_COLORS[0], source: 'close' },
      { enabled: false, period: 50, color: LINE_COLORS[1], source: 'close' },
      { enabled: false, period: 200, color: LINE_COLORS[2], source: 'close' },
    ] },
    { id: 'wma', lines: [
      { enabled: false, period: 20, color: LINE_COLORS[0], source: 'close' },
      { enabled: false, period: 50, color: LINE_COLORS[1], source: 'close' },
      { enabled: false, period: 200, color: LINE_COLORS[2], source: 'close' },
    ] },
    { id: 'bollinger', lines: [{ enabled: false, period: 20, color: LINE_COLORS[3], source: 'close' }], stdDev: 2 },
    { id: 'vwap', lines: [{ enabled: false, period: 0, color: LINE_COLORS[4], source: 'close' }] },
    { id: 'rsi', lines: [{ enabled: false, period: 14, color: LINE_COLORS[5], source: 'close' }] },
    { id: 'macd', lines: [{ enabled: false, period: 0, color: LINE_COLORS[0], source: 'close' }] },
  ];
}

/** EngineApi là bề mặt tối thiểu page điều khiển — cả hai pane implement. */
export interface EngineApi {
  setData(candles: EngineCandle[]): void;
  updateTick(candle: EngineCandle): void;
  setIndicators(specs: IndicatorSpec[]): void;
  destroy(): void;
}

// ── Toán chỉ báo (pure, display-side) ─────────────────────────────────────────
// Mọi hàm trả mảng CÙNG độ dài input, seed tiến triển từ bar đầu (không NaN
// warmup — lightweight line series với NaN vẽ sai). Ghi rõ: giá trị các bar đầu
// kém ổn định hơn (đúng bản chất seed), đủ cho spike đánh giá hiển thị.

export function closesOf(candles: EngineCandle[]): number[] {
  return candles.map((c) => c.close);
}

export function calcSMA(values: number[], period: number): number[] {
  const out: number[] = new Array(values.length);
  let sum = 0;
  for (let i = 0; i < values.length; i++) {
    sum += values[i];
    const n = Math.min(i + 1, period);
    if (i >= period) sum -= values[i - period];
    out[i] = sum / n;
  }
  return out;
}

export function calcEMA(values: number[], period: number): number[] {
  const out: number[] = new Array(values.length);
  const k = 2 / (period + 1);
  let ema = values.length > 0 ? values[0] : 0;
  for (let i = 0; i < values.length; i++) {
    ema = i === 0 ? values[0] : values[i] * k + ema * (1 - k);
    out[i] = ema;
  }
  return out;
}

/** RSI Wilder — seed bằng trung bình đơn giản của `period` gain/loss đầu. */
export function calcRSI(closes: number[], period = 14): number[] {
  const out: number[] = new Array(closes.length).fill(50);
  if (closes.length < 2) return out;
  let gain = 0;
  let loss = 0;
  for (let i = 1; i < closes.length; i++) {
    const diff = closes[i] - closes[i - 1];
    const g = diff > 0 ? diff : 0;
    const l = diff < 0 ? -diff : 0;
    if (i <= period) {
      gain += g;
      loss += l;
      if (i === period) {
        gain /= period;
        loss /= period;
      } else {
        out[i] = 50;
        continue;
      }
    } else {
      gain = (gain * (period - 1) + g) / period;
      loss = (loss * (period - 1) + l) / period;
    }
    out[i] = loss === 0 ? 100 : 100 - 100 / (1 + gain / loss);
  }
  return out;
}

export interface MacdResult {
  macd: number[];
  signal: number[];
  hist: number[];
}

/** MACD chuẩn 12/26/9 (signal = EMA9 của macd). */
export function calcMACD(closes: number[], fast = 12, slow = 26, signalP = 9): MacdResult {
  const macd = calcEMA(closes, fast).map((v, i) => v - calcEMA(closes, slow)[i]);
  const signal = calcEMA(macd, signalP);
  return { macd, signal, hist: macd.map((v, i) => v - signal[i]) };
}

export interface BollingerResult {
  upper: number[];
  middle: number[];
  lower: number[];
}

export function calcBollinger(closes: number[], period = 20, stdDev = 2): BollingerResult {
  const middle = calcSMA(closes, period);
  const upper = new Array(closes.length);
  const lower = new Array(closes.length);
  for (let i = 0; i < closes.length; i++) {
    const from = Math.max(0, i - period + 1);
    const slice = closes.slice(from, i + 1);
    const mean = middle[i];
    const variance = slice.reduce((s, v) => s + (v - mean) * (v - mean), 0) / slice.length;
    const sd = Math.sqrt(variance);
    upper[i] = mean + stdDev * sd;
    lower[i] = mean - stdDev * sd;
  }
  return { upper, middle, lower };
}

/** WMA có trọng số tuyến tính (bar gần nhất nặng nhất), seed tiến triển. */
export function calcWMA(values: number[], period: number): number[] {
  const out: number[] = new Array(values.length);
  for (let i = 0; i < values.length; i++) {
    const from = Math.max(0, i - period + 1);
    let num = 0;
    let den = 0;
    for (let j = from; j <= i; j++) {
      const w = j - from + 1;
      num += values[j] * w;
      den += w;
    }
    out[i] = num / den;
  }
  return out;
}

/**
 * VWAP phiên: cumulative Σ(typical×vol)/Σvol, reset khi đổi ngày UTC.
 * Typical = (H+L+C)/3 từ nến (không phải giá chọn — chuẩn VWAP dùng typical).
 */
export function calcVWAP(candles: EngineCandle[]): number[] {
  const out: number[] = new Array(candles.length);
  let pv = 0;
  let v = 0;
  let day = -1;
  for (let i = 0; i < candles.length; i++) {
    const d = Math.floor(candles[i].time / 86400);
    if (d !== day) {
      day = d;
      pv = 0;
      v = 0;
    }
    const typical = (candles[i].high + candles[i].low + candles[i].close) / 3;
    pv += typical * candles[i].volume;
    v += candles[i].volume;
    out[i] = v > 0 ? pv / v : typical;
  }
  return out;
}
