'use client';

import { useState, useEffect, useCallback, useMemo, useRef } from 'react';
import {
  Contract,
  OrderBookData,
  OrderBookLevel,
  Order,
  Position,
  ClosedPosition,
  AccountSummary,
  ExecutionReport,
  CandleData,
  OrderSide,
  OrderType,
} from '@/types/trading';
import { useMarketStream } from './useMarketStream';
import { listQuotes, getHistory, getDepth, getTranslog, type MarketQuote, type DepthBookView, type TradeTickView } from '@/lib/marketApi';
import { AuthApiError } from '@/lib/authApi';
import { useAuth } from '@/context/AuthContext';

const USD_TO_VND = 25400;

// 07-13: nguồn nào trong hook này VẪN là mô phỏng (chưa có backend).
// UI phải đánh dấu 2 nguồn này để không thể nhầm thành dữ liệu thật (AC-3).
// 07-25: nến ưu tiên endpoint `/market/history`; mock chỉ còn là fallback khi
// endpoint 404 (pg không nến) hoặc lỗi mạng — order-book L2 thật vẫn thuộc
// plan sau.
export const SIMULATED_SOURCES = ['candles', 'dom'] as const;

// 07-34: gộp nến tăng dần theo time, khử trùng giữ bản sau (chunk cũ + cửa sổ mới).
function mergeAscDedupe<T extends { time: number }>(a: T[], b: T[]): T[] {
  const merged = [...a, ...b].sort((x, y) => x.time - y.time);
  const out: T[] = [];
  for (const c of merged) {
    if (out.length > 0 && out[out.length - 1].time === c.time) out[out.length - 1] = c;
    else out.push(c);
  }
  return out;
}

// 07-13: giá trị hiển thị mặc định cho dòng LIVE thêm từ backend.
// `Contract` bắt buộc đủ field nên phải điền gì đó — TẤT CẢ các số dưới là
// placeholder cho dev, KHÔNG phải tham số thật (sàn/margin/nhân đều là giá trị
// giữ chỗ). Khi quote endpoint trả kèm metadata hợp đồng (07-16) thì thay bằng
// dữ liệu thật và xoá hằng này. Hệ quả phải nói rõ: ký quỹ tính trên dòng live
// chỉ mang tính minh hoạ cho tới lúc đó — không dùng để kết luận đủ/không đủ
// ký quỹ thật.
const LIVE_DEV_DEFAULTS = {
  group: 'AGRI',
  exchange: 'DEV',
  currency: 'USD',
  multiplier: 1,
  tickSize: 0.01,
} as const;

const INITIAL_CONTRACTS: Contract[] = [
  // 07-26: mã SACT thật (station sfvn-symbols.data.ts — Bạc Nano ACM).
  // Giá khởi tạo = giá seed MockSource để first paint khớp live merge.
  {
    symbol: 'SI5COF27',
    name: 'Bạc Nano ACM 1/2027',
    group: 'METAL',
    exchange: 'ACM',
    currency: 'USD',
    multiplier: 1000,
    tickSize: 0.01,
    initialMarginVND: 120000000,
    lastPrice: 60.34,
    previousClose: 60.34,
    change: 0,
    changePercent: 0,
    bidPrice: 60.33,
    bidQty: 8,
    askPrice: 60.35,
    askQty: 12,
    high: 60.34,
    low: 60.34,
    volume: 0,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'SI5COH27',
    name: 'Bạc Nano ACM 3/2027',
    group: 'METAL',
    exchange: 'ACM',
    currency: 'USD',
    multiplier: 1000,
    tickSize: 0.01,
    initialMarginVND: 120000000,
    lastPrice: 60.745,
    previousClose: 60.745,
    change: 0,
    changePercent: 0,
    bidPrice: 60.735,
    bidQty: 8,
    askPrice: 60.755,
    askQty: 12,
    high: 60.745,
    low: 60.745,
    volume: 0,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'SI5COK27',
    name: 'Bạc Nano ACM 5/2027',
    group: 'METAL',
    exchange: 'ACM',
    currency: 'USD',
    multiplier: 1000,
    tickSize: 0.01,
    initialMarginVND: 120000000,
    lastPrice: 61.24,
    previousClose: 61.24,
    change: 0,
    changePercent: 0,
    bidPrice: 61.23,
    bidQty: 8,
    askPrice: 61.25,
    askQty: 12,
    high: 61.24,
    low: 61.24,
    volume: 0,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'SI5COZ26',
    name: 'Bạc Nano ACM 12/2026',
    group: 'METAL',
    exchange: 'ACM',
    currency: 'USD',
    multiplier: 1000,
    tickSize: 0.01,
    initialMarginVND: 120000000,
    lastPrice: 60.02,
    previousClose: 60.02,
    change: 0,
    changePercent: 0,
    bidPrice: 60.01,
    bidQty: 8,
    askPrice: 60.03,
    askQty: 12,
    high: 60.02,
    low: 60.02,
    volume: 0,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'PL1NYF27',
    name: 'Bạch kim Nano ACM 1/2027',
    group: 'METAL',
    exchange: 'ACM',
    currency: 'USD',
    multiplier: 10,
    tickSize: 0.1,
    initialMarginVND: 65000000,
    lastPrice: 1640.9,
    previousClose: 1640.9,
    change: 0,
    changePercent: 0,
    bidPrice: 1640.8,
    bidQty: 6,
    askPrice: 1641.0,
    askQty: 9,
    high: 1640.9,
    low: 1640.9,
    volume: 0,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'PL1NYJ27',
    name: 'Bạch kim Nano ACM 4/2027',
    group: 'METAL',
    exchange: 'ACM',
    currency: 'USD',
    multiplier: 10,
    tickSize: 0.1,
    initialMarginVND: 65000000,
    lastPrice: 1661.5,
    previousClose: 1661.5,
    change: 0,
    changePercent: 0,
    bidPrice: 1661.4,
    bidQty: 6,
    askPrice: 1661.6,
    askQty: 9,
    high: 1661.5,
    low: 1661.5,
    volume: 0,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'PL1NYN27',
    name: 'Bạch kim Nano ACM 7/2027',
    group: 'METAL',
    exchange: 'ACM',
    currency: 'USD',
    multiplier: 10,
    tickSize: 0.1,
    initialMarginVND: 65000000,
    lastPrice: 1681.3,
    previousClose: 1681.3,
    change: 0,
    changePercent: 0,
    bidPrice: 1681.2,
    bidQty: 6,
    askPrice: 1681.4,
    askQty: 9,
    high: 1681.3,
    low: 1681.3,
    volume: 0,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'PL1NYV27',
    name: 'Bạch kim Nano ACM 10/2027',
    group: 'METAL',
    exchange: 'ACM',
    currency: 'USD',
    multiplier: 10,
    tickSize: 0.1,
    initialMarginVND: 65000000,
    lastPrice: 1707.9,
    previousClose: 1707.9,
    change: 0,
    changePercent: 0,
    bidPrice: 1707.8,
    bidQty: 6,
    askPrice: 1708.0,
    askQty: 9,
    high: 1707.9,
    low: 1707.9,
    volume: 0,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'CP2COF27',
    name: 'Đồng Nano ACM 1/2027',
    group: 'METAL',
    exchange: 'ACM',
    currency: 'USD',
    multiplier: 2500,
    tickSize: 0.001,
    initialMarginVND: 95000000,
    lastPrice: 6.675,
    previousClose: 6.675,
    change: 0,
    changePercent: 0,
    bidPrice: 6.674,
    bidQty: 16,
    askPrice: 6.676,
    askQty: 11,
    high: 6.675,
    low: 6.675,
    volume: 0,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'CP2COG27',
    name: 'Đồng Nano ACM 02/2027',
    group: 'METAL',
    exchange: 'ACM',
    currency: 'USD',
    multiplier: 2500,
    tickSize: 0.001,
    initialMarginVND: 95000000,
    lastPrice: 6.7205,
    previousClose: 6.7205,
    change: 0,
    changePercent: 0,
    bidPrice: 6.7195,
    bidQty: 16,
    askPrice: 6.7215,
    askQty: 11,
    high: 6.7205,
    low: 6.7205,
    volume: 0,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'CP2COX26',
    name: 'Đồng Nano ACM 11/2026',
    group: 'METAL',
    exchange: 'ACM',
    currency: 'USD',
    multiplier: 2500,
    tickSize: 0.001,
    initialMarginVND: 95000000,
    lastPrice: 6.6045,
    previousClose: 6.6045,
    change: 0,
    changePercent: 0,
    bidPrice: 6.6035,
    bidQty: 16,
    askPrice: 6.6055,
    askQty: 11,
    high: 6.6045,
    low: 6.6045,
    volume: 0,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'CP2COZ26',
    name: 'Đồng Nano ACM 12/2026',
    group: 'METAL',
    exchange: 'ACM',
    currency: 'USD',
    multiplier: 2500,
    tickSize: 0.001,
    initialMarginVND: 95000000,
    lastPrice: 6.6355,
    previousClose: 6.6355,
    change: 0,
    changePercent: 0,
    bidPrice: 6.6345,
    bidQty: 16,
    askPrice: 6.6365,
    askQty: 11,
    high: 6.6355,
    low: 6.6355,
    volume: 0,
    lastUpdate: Date.now(),
  },
];

// Seeded PRNG (UAT-005): render-path generators phải deterministic để SSR HTML
// === first client render. Tick engine live (useEffect) giữ Math.random() vì
// post-hydration nên vô hại.
const HYDRATION_SEED = 20260927;

function mulberry32(seed: number): () => number {
  let a = seed >>> 0;
  return () => {
    a |= 0;
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

function generateCandles(basePrice: number, tickSize: number, count = 50): CandleData[] {
  const candles: CandleData[] = [];
  let currentPrice = basePrice;
  const now = Math.floor(Date.now() / 1000);
  const alignedNow = now - (now % 900);
  // Seeded PRNG (UAT-005): render-path phải deterministic để SSR HTML ===
  // first client render. KHÔNG dùng Math.random() ở đây.
  const rand = mulberry32(HYDRATION_SEED);

  for (let i = count; i >= 0; i--) {
    const time = alignedNow - i * 900;
    const variation = (rand() - 0.49) * tickSize * 8;
    const open = currentPrice;
    const close = +(open + variation).toFixed(2);
    const high = +(Math.max(open, close) + rand() * tickSize * 4).toFixed(2);
    const low = +(Math.min(open, close) - rand() * tickSize * 4).toFixed(2);
    const volume = Math.floor(rand() * 500) + 50;

    candles.push({ time, open, high, low, close, volume });
    currentPrice = close;
  }
  return candles;
}

function generateOrderBook(lastPrice: number, tickSize: number): OrderBookData {
  const bids: OrderBookLevel[] = [];
  const asks: OrderBookLevel[] = [];
  let accBid = 0;
  let accAsk = 0;
  // Seeded PRNG (UAT-005): xem chú thích ở generateCandles. Seed khác để
  // 2 dãy không tương quan.
  const rand = mulberry32(HYDRATION_SEED ^ 0x9e37);
  // Làm tròn theo tickSize thay vì toFixed(2) cứng — tick 0.001 (đồng) mà cắt
  // 2 chữ số thì 6 mức sập còn 2-3 giá trị, vừa sai hiển thị vừa trùng key DOM.
  const tickDecimals = Math.max(0, -Math.floor(Math.log10(tickSize) + 1e-9));
  const roundTick = (v: number) =>
    Number((Math.round(v / tickSize) * tickSize).toFixed(tickDecimals));

  for (let i = 1; i <= 6; i++) {
    const bidPrice = roundTick(lastPrice - i * tickSize);
    const bidQty = Math.floor(rand() * 20) + 3;
    accBid += bidQty;
    bids.push({
      price: bidPrice,
      quantity: bidQty,
      accumulatedQuantity: accBid,
      percentage: Math.min(100, (accBid / 80) * 100),
    });

    const askPrice = roundTick(lastPrice + i * tickSize);
    const askQty = Math.floor(rand() * 20) + 3;
    accAsk += askQty;
    asks.push({
      price: askPrice,
      quantity: askQty,
      accumulatedQuantity: accAsk,
      percentage: Math.min(100, (accAsk / 80) * 100),
    });
  }

  return {
    symbol: '',
    timestamp: Date.now(),
    bids,
    asks,
    spread: roundTick(tickSize * 2),
  };
}

// 07-27: depth endpoint → OrderBookData. Bids/asks đã sort sẵn từ server
// (bids desc, asks asc). Percentage = size/size lớn nhất (P90-normalization
// tối giản: outlier 500-lot chỉ nuốt bar của chính nó, cap 100) — bar_width
// theo plan Task 2; cột Tổng tích lũy là cumulative thật.
function orderBookFromDepth(book: DepthBookView): OrderBookData {
  const maxSize = Math.max(1, ...book.bids.map((l) => l.size), ...book.asks.map((l) => l.size));
  const mapSide = (levels: { price: number; size: number }[]): OrderBookLevel[] => {
    let acc = 0;
    return levels.map((l) => {
      acc += l.size;
      return {
        price: l.price,
        quantity: l.size,
        accumulatedQuantity: acc,
        percentage: Math.min(100, (l.size / maxSize) * 100),
      };
    });
  };
  const bids = mapSide(book.bids);
  const asks = mapSide(book.asks);
  const bestBid = bids[0]?.price;
  const bestAsk = asks[0]?.price;
  const spread =
    book.spread ?? (bestBid !== undefined && bestAsk !== undefined ? bestAsk - bestBid : 0);
  const mid =
    book.mid ?? (bestBid !== undefined && bestAsk !== undefined ? (bestBid + bestAsk) / 2 : bestBid);
  return {
    symbol: book.symbol,
    timestamp: Date.now(),
    bids,
    asks,
    spread,
    midPrice: mid,
  };
}

// toLiveContract dựng 1 dòng watchlist từ báo giá backend (07-13).
//
// Metadata hiển thị (tên/sàn/nhóm) lấy đúng những gì quote có: mã + 3 giá.
// Mọi field còn lại là `LIVE_DEV_DEFAULTS` (placeholder, xem hằng trên) vì
// quote endpoint hiện chưa trả metadata hợp đồng — 07-16 sẽ thay bằng dữ liệu
// thật từ `GET /params/contracts/{code}`. Dòng này KHÔNG lẫn vào 12 dòng mock:
// caller theo dõi qua `liveSymbols`.
function toLiveContract(q: MarketQuote): Contract {
  const last = Number(q.last_price);
  return {
    symbol: q.contract_code,
    name: q.contract_code,
    group: LIVE_DEV_DEFAULTS.group,
    exchange: LIVE_DEV_DEFAULTS.exchange,
    currency: LIVE_DEV_DEFAULTS.currency,
    multiplier: LIVE_DEV_DEFAULTS.multiplier,
    tickSize: LIVE_DEV_DEFAULTS.tickSize,
    initialMarginVND: 0,
    lastPrice: last,
    previousClose: Number(q.reference_price),
    change: 0,
    changePercent: 0,
    bidPrice: Number(q.bid_price),
    bidQty: 0,
    askPrice: Number(q.ask_price),
    askQty: 0,
    high: last,
    low: last,
    volume: Number(q.volume),
    lastUpdate: Date.now(),
    ceilingPrice: Number(q.ceiling_price),
    floorPrice: Number(q.floor_price),
    referencePrice: Number(q.reference_price),
  };
}

// mergeLiveQuotes trộn báo giá backend vào danh sách hợp đồng (07-13):
// mã nào UI đã có (khớp `contract_code === symbol`) thì cập nhật giá + 3 giá
// tham chiếu; mã backend có mà UI chưa có thì thêm dòng live. Không xoá dòng
// nào — 12 dòng mock ở lại cho tới khi có nguồn thật thay thế (07-15/07-16).
function mergeLiveQuotes(prev: Contract[], quotes: MarketQuote[]): Contract[] {
  const bySymbol = new Map<string, Contract>();
  for (const c of prev) bySymbol.set(c.symbol, c);
  for (const q of quotes) {
    const cur = bySymbol.get(q.contract_code);
    if (cur) {
      bySymbol.set(q.contract_code, {
        ...cur,
        lastPrice: Number(q.last_price),
        bidPrice: Number(q.bid_price),
        askPrice: Number(q.ask_price),
        volume: Number(q.volume),
        lastUpdate: Date.now(),
        ceilingPrice: Number(q.ceiling_price),
        floorPrice: Number(q.floor_price),
        referencePrice: Number(q.reference_price),
      });
    } else {
      bySymbol.set(q.contract_code, toLiveContract(q));
    }
  }
  return Array.from(bySymbol.values());
}

export function useTradingState() {
  const [contracts, setContracts] = useState<Contract[]>(INITIAL_CONTRACTS);
  const [selectedSymbol, setSelectedSymbol] = useState<string>('SI5COF27');
  const [candles, setCandles] = useState<CandleData[]>(() =>
    generateCandles(60.34, 0.01)
  );
  // 07-25: timeframe + cache nến theo (symbol, timeframe). Nút timeframe ở chart
  // trước đây chỉ setState local (chết) — nay là nguồn refetch ở hook này.
  const [activeTimeframe, setActiveTimeframe] = useState<string>('1h');
  // Cache nến theo key để bấm qua lại không fetch lại. Ref (không phải
  // state) để đọc trong effect mà không đưa vào deps (tránh refetch loop);
  // setCandles đã đủ trigger render.
  const candlesCacheRef = useRef<Record<string, CandleData[]>>({});
  // 07-34: phân trang lịch sử theo key — oldest/exhausted/loadingOlder trong ref
  // (đọc trong callback mà không đưa vào deps, như candlesCacheRef).
  const olderPageRef = useRef<Record<string, { oldest: number; exhausted: boolean; loadingOlder: boolean }>>({});
  const [candlesStatus, setCandlesStatus] = useState<'loading' | 'live' | 'fallback'>('loading');
  const candlesReqRef = useRef(0);
  const [orderBook, setOrderBook] = useState<OrderBookData>(() =>
    generateOrderBook(60.34, 0.01)
  );

  const [priceFlashMap, setPriceFlashMap] = useState<Record<string, 'up' | 'down'>>({});

  const [account, setAccount] = useState<AccountSummary>({
    subAccountNo: '045C000123-1',
    accountName: 'Nhà Đầu Tư VIP MXV',
    cashTVKD: 25000000,
    cashMXV: 100000000,
    totalEquityVND: 125000000,
    initialMarginRequiredVND: 35000000,
    maintenanceMarginRequiredVND: 28000000,
    usableMarginVND: 90000000,
    marginRatio: 357.1,
    marginStatus: 'SAFE',
  });

  const [positions, setPositions] = useState<Position[]>([
    {
      positionId: 'POS-1001',
      subAccountNo: '045C000123-1',
      symbol: 'ZCEH26',
      side: 'LONG',
      quantity: 1,
      avgCostPrice: 430.0,
      marketPrice: 432.5,
      multiplier: 50,
      unrealizedPnLUSD: 125.0,
      unrealizedPnLVND: 3175000,
      realizedPnLVND: 0,
    },
  ]);

  const [orders, setOrders] = useState<Order[]>([
    {
      orderId: 'ORD-8001',
      clientOrderId: 'CLI-8001',
      subAccountNo: '045C000123-1',
      symbol: 'ZCEH26',
      side: 'BUY',
      orderType: 'LO',
      timeInForce: 'DAY',
      price: 431.5,
      quantity: 2,
      filledQuantity: 0,
      leavesQuantity: 2,
      avgPrice: 0,
      status: 'NEW',
      createTime: '2026-09-24 16:15:20',
      updateTime: '2026-09-24 16:15:20',
    },
  ]);

  const [executions, setExecutions] = useState<ExecutionReport[]>([
    {
      execId: 'EX-9001',
      orderId: 'ORD-7990',
      symbol: 'ZCEH26',
      side: 'BUY',
      execPrice: 430.0,
      execQty: 1,
      execTime: '2026-09-24 15:45:10',
      feeUSD: 2.5,
    },
  ]);

  // Độ trễ + trạng thái kết nối lấy từ stream thật (07-13), không còn hằng bịa
  // `22`/`true`. Chưa đăng nhập thì stream tắt ⇒ latency 0, connected false.
  // Khai báo SAU `stream` (block dưới) — thứ tự này bắt buộc vì JS/TS không cho
  // dùng biến trước khi khai báo (đã dính TS2448/TS2454 một lần).
  // (Xem gán `wsLatencyMs`/`wsConnected` ngay sau `useMarketStream` bên dưới.)

  // --- Giá thật (07-13): thay engine mô phỏng Math.random() ---
  // Danh tính cho WS lấy từ phiên investor; chưa đăng nhập thì stream tắt và
  // mọi giá giữ nguyên simulator (đúng hành vi "mở lên chưa đăng nhập").
  const { user, activeSubAccount, isAuthenticated } = useAuth();
  // Mã nào đang có giá thật từ backend (để UI phân biệt với mô phỏng nếu cần).
  const [liveSymbols, setLiveSymbols] = useState<string[]>([]);
  const stream = useMarketStream({
    sub: activeSubAccount?.subAccountNo ?? '',
    symbol: selectedSymbol,
    userId: user?.userId ?? '',
    enabled: isAuthenticated,
  });
  const wsLatencyMs = stream.latencyMs ?? 0;
  const wsConnected = stream.connected;
  const prevTickRef = useRef<number | null>(null);

  // Nạp giá thật 1 lần khi đăng nhập: khớp mã thì cập nhật, mã backend có mà UI
  // chưa có thì thêm dòng live (xem `mergeLiveQuotes`). API lỗi thì giữ nguyên
  // simulator — không vỡ màn hình vì thiếu mạng.
  useEffect(() => {
    if (!isAuthenticated) return;
    let dead = false;
    listQuotes()
      .then((quotes) => {
        if (dead) return;
        setLiveSymbols(quotes.map((q) => q.contract_code));
        setContracts((prev) => mergeLiveQuotes(prev, quotes));
      })
      .catch(() => {
        /* giữ simulator */
      });
    return () => {
      dead = true;
    };
  }, [isAuthenticated]);

  // 07-25: nến từ endpoint `/market/history` theo (symbol, timeframe).
  // - Chưa đăng nhập ⇒ mock như cũ (đúng hành vi "mở lên chưa đăng nhập").
  // - Cache theo key trong session: bấm qua lại không fetch lại.
  // - HISTORY_UNAVAILABLE (404 pg) / lỗi mạng ⇒ fallback mock, chart không trắng.
  // - 401 ⇒ giữ nến hiện tại (không giấu sai auth bằng mock mới).
  // - Request id tăng dần: đổi nhanh symbol/timeframe chỉ nhận response mới nhất.
  // - Refetch định kỳ theo resolution + khi window focus (học station
  //   useSfvnChartQuery): nến đã đóng và nến mới không thể chỉ nhờ WS tick.
  //   Refetch nền KHÔNG set loading (tránh flicker), tab ẩn thì bỏ qua.
  const REFETCH_BY_TIMEFRAME: Record<string, number> = {
    '1m': 30000,
    '3m': 60000,
    '5m': 60000,
    '15m': 120000,
    '30m': 180000,
    '45m': 180000,
    '1h': 300000,
    '2h': 300000,
    '3h': 300000,
    '4h': 600000,
    '1D': 600000,
    '1W': 600000,
    '1M': 600000,
  };
  useEffect(() => {
    const contract = contracts.find((c) => c.symbol === selectedSymbol);
    const fallback = () => {
      setCandles(generateCandles(contract?.lastPrice ?? 60.34, contract?.tickSize ?? 0.01));
      setCandlesStatus('fallback');
    };
    if (!isAuthenticated) {
      fallback();
      return;
    }
    const key = `${selectedSymbol}:${activeTimeframe}`;
    const cached = candlesCacheRef.current[key];
    let dead = false;
    const load = (quiet: boolean) => {
      const myReq = ++candlesReqRef.current;
      if (!quiet) setCandlesStatus('loading');
      getHistory(selectedSymbol, activeTimeframe)
        .then((fresh) => {
          if (dead || candlesReqRef.current !== myReq) return;
          if (fresh.length === 0) {
            if (!quiet) fallback();
            return;
          }
          // 07-34: refetch (timer/focus) MERGE cửa sổ mới vào cache thay vì thay
          // thế — nếu không chunk cũ cuộn được sẽ bị xóa mỗi 5 phút.
          const prev = candlesCacheRef.current[key] ?? [];
          const merged = mergeAscDedupe(prev, fresh);
          const st = olderPageRef.current[key];
          candlesCacheRef.current[key] = merged;
          olderPageRef.current[key] = {
            oldest: Math.min(st?.oldest ?? fresh[0].time, fresh[0].time),
            exhausted: st?.exhausted ?? false,
            loadingOlder: false,
          };
          setCandles(merged);
          setCandlesStatus('live');
        })
        .catch((e: unknown) => {
          if (dead || candlesReqRef.current !== myReq) return;
          if (e instanceof AuthApiError && e.httpStatus === 401) return; // giữ nến hiện tại
          if (!quiet) fallback();
        });
    };
    // Key đã cache: hiện ngay, bỏ qua load đầu nhưng VẪN dựng timer/focus
    // bên dưới để nến không đứng yên.
    if (cached) {
      setCandles(cached);
      setCandlesStatus('live');
      // 07-34: key đã có chunk cũ nhưng mất page-state (mount lại) ⇒ dựng lại.
      if (!olderPageRef.current[key] && cached.length > 0) {
        olderPageRef.current[key] = { oldest: cached[0].time, exhausted: false, loadingOlder: false };
      }
    } else {
      load(false);
    }
    const intervalMs = REFETCH_BY_TIMEFRAME[activeTimeframe] ?? 60000;
    const timer = setInterval(() => {
      if (document.hidden) return;
      load(true);
    }, intervalMs);
    const onFocus = () => load(true);
    window.addEventListener('focus', onFocus);
    return () => {
      dead = true;
      clearInterval(timer);
      window.removeEventListener('focus', onFocus);
    };
    // contracts cố ý vắng: chỉ giá seed cho fallback lúc chưa có gì; nến theo
    // endpoint + WS tick, không bám contracts để tránh refetch loop.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selectedSymbol, activeTimeframe, isAuthenticated]);

  // Tick WS vào đúng mã đang chọn. Giá thiếu (`stale`) thì giữ giá cũ, không bịa.
  useEffect(() => {
    if (stream.price === null || stream.stale) {
      if (stream.price === null) prevTickRef.current = null;
      return;
    }
    const px = stream.price;
    const prev = prevTickRef.current;
    prevTickRef.current = px;
    if (prev !== null && px !== prev) {
      setPriceFlashMap((m) => ({ ...m, [selectedSymbol]: px > prev ? 'up' : 'down' }));
      setTimeout(() => {
        setPriceFlashMap((m) => {
          const copy = { ...m };
          delete copy[selectedSymbol];
          return copy;
        });
      }, 300);
    }
    setContracts((prevContracts) =>
      prevContracts.map((c) =>
        c.symbol === selectedSymbol
          ? {
              ...c,
              lastPrice: px,
              bidPrice: +(px - c.tickSize).toFixed(2),
              askPrice: +(px + c.tickSize).toFixed(2),
              change: +(px - c.previousClose).toFixed(2),
              changePercent: +(((px - c.previousClose) / c.previousClose) * 100).toFixed(2),
              high: Math.max(c.high, px),
              low: Math.min(c.low, px),
              lastUpdate: Date.now(),
            }
          : c
      )
    );
  }, [stream.price, stream.stale, selectedSymbol]);

  // 07-41: watch stream đa mã trên 1 conn. Set mã ổn định (chỉ reconnect khi
  // universe đổi, không phải mỗi tick — contracts identity đổi liên tục).
  const watchSymKey = contracts.map((c) => c.symbol).join(',');
  const watchSymbols = useMemo(() => watchSymKey.split(','), [watchSymKey]);
  const watch = useMarketStream({
    sub: activeSubAccount?.subAccountNo ?? '',
    symbol: '',
    userId: user?.userId ?? '',
    enabled: isAuthenticated,
    symbols: watchSymbols,
  });
  const watchPrevRef = useRef<Record<string, number>>({});
  // Tick đa mã vào mọi hợp đồng trong watch (cùng công thức tick mã chọn).
  // Tách effect riêng để đường selected-tick giữ nguyên hành vi.
  useEffect(() => {
    const entries = Object.entries(watch.all);
    if (entries.length === 0) return;
    const prevMap = watchPrevRef.current;
    const flashes: Record<string, 'up' | 'down'> = {};
    for (const [sym, t] of entries) {
      const prev = prevMap[sym];
      prevMap[sym] = t.price;
      if (prev !== undefined && t.price !== prev) flashes[sym] = t.price > prev ? 'up' : 'down';
    }
    setContracts((prevContracts) =>
      prevContracts.map((c) => {
        const t = watch.all[c.symbol];
        if (!t) return c;
        const px = t.price;
        return {
          ...c,
          lastPrice: px,
          bidPrice: +(px - c.tickSize).toFixed(2),
          askPrice: +(px + c.tickSize).toFixed(2),
          change: +(px - c.previousClose).toFixed(2),
          changePercent: +(((px - c.previousClose) / c.previousClose) * 100).toFixed(2),
          high: Math.max(c.high, px),
          low: Math.min(c.low, px),
          lastUpdate: Date.now(),
        };
      })
    );
    const keys = Object.keys(flashes);
    if (keys.length > 0) {
      setPriceFlashMap((m) => ({ ...m, ...flashes }));
      setTimeout(() => {
        setPriceFlashMap((m) => {
          const copy = { ...m };
          for (const k of keys) delete copy[k];
          return copy;
        });
      }, 300);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [watch.all]);

  const selectedContract =
    contracts.find((c) => c.symbol === selectedSymbol) || contracts[0];

  // 07-27 Phase 1: book live 1-level từ quote thật khi có (bid/ask dương),
  // mock 6-level khi chưa. Quantity live = 0 (không có size từng mức —
  // renderer hiện "—"). Spread ĐO thật (ask-bid), không còn hằng 2 ticks.
  // 07-27 Phase 2 (Task 2): depth endpoint đa-level NUÔI book trước; fallback
  // 1-level/mock ở đây chỉ chạy khi depth chưa có data (depthLiveRef = false).
  const [depthStatus, setDepthStatus] = useState<'live' | 'mock'>('mock');
  const depthStatusRef = useRef<'live' | 'mock'>('mock');
  const depthLiveRef = useRef(false);
  const depthReqRef = useRef(0);
  const applyFallbackBook = useCallback(() => {
    const c = contracts.find((x) => x.symbol === selectedSymbol);
    if (
      isAuthenticated &&
      c &&
      liveSymbols.includes(selectedSymbol) &&
      c.bidPrice > 0 &&
      c.askPrice > 0 &&
      c.askPrice >= c.bidPrice
    ) {
      const mid = (c.bidPrice + c.askPrice) / 2;
      setOrderBook({
        symbol: selectedSymbol,
        timestamp: Date.now(),
        bids: [{ price: c.bidPrice, quantity: 0, accumulatedQuantity: 0, percentage: 0 }],
        asks: [{ price: c.askPrice, quantity: 0, accumulatedQuantity: 0, percentage: 0 }],
        spread: c.askPrice - c.bidPrice,
        midPrice: mid,
      });
      setDepthStatus('live');
      depthStatusRef.current = 'live';
      return;
    }
    // Chưa đủ dữ liệu live: về mock MỘT lần (ref guard để WS tick không regen
    // liên tục — generateOrderBook deterministic nên regen cũng vô hại nhưng phí render).
    if (depthStatusRef.current !== 'mock') {
      depthStatusRef.current = 'mock';
      setDepthStatus('mock');
      setOrderBook(generateOrderBook(c?.lastPrice ?? 60.34, c?.tickSize ?? 0.01));
    }
  }, [contracts, selectedSymbol, liveSymbols, isAuthenticated]);
  // Latest-ref để nhánh catch của depth effect gọi đúng bản mới nhất mà không
  // phải đưa applyFallbackBook vào deps (vì contracts đổi theo tick).
  const applyFallbackBookRef = useRef(applyFallbackBook);
  applyFallbackBookRef.current = applyFallbackBook;
  useEffect(() => {
    // Depth đa-level đang nuôi book → đừng đè bằng fallback.
    if (depthLiveRef.current) return;
    applyFallbackBook();
    // applyFallbackBook bao trọn contracts/selectedSymbol/liveSymbols/isAuthenticated.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [applyFallbackBook]);

  // 07-27 Task 2: depth ĐA-LEVEL từ `GET /market/depth` — refetch 5s như poll
  // authority + khi đổi symbol. Req-guard tăng dần như candles (đổi nhanh symbol
  // chỉ nhận response mới nhất). 404 (chưa có WS data) / lỗi nguồn ⇒ fallback
  // quote/mock; 401 ⇒ GIỮ book (không giấu sai auth). KHÔNG đưa applyFallbackBook
  // vào deps (contracts đổi theo tick sẽ biến effect này thành fetch mỗi tick).
  useEffect(() => {
    if (!isAuthenticated) {
      depthLiveRef.current = false;
      return;
    }
    let dead = false;
    const load = () => {
      const myReq = ++depthReqRef.current;
      getDepth(selectedSymbol, 10)
        .then((book) => {
          if (dead || depthReqRef.current !== myReq) return;
          if (book.bids.length === 0 && book.asks.length === 0) return; // không bịa sổ rỗng
          depthLiveRef.current = true;
          setOrderBook(orderBookFromDepth(book));
          setDepthStatus('live');
          depthStatusRef.current = 'live';
        })
        .catch((e: unknown) => {
          if (dead || depthReqRef.current !== myReq) return;
          if (e instanceof AuthApiError && e.httpStatus === 401) return;
          // DEPTH_UNAVAILABLE (404, chưa có WS data) / lỗi nguồn / lỗi mạng ⇒
          // về fallback quote/mock ngay; 5s sau load() tự thử lại.
          depthLiveRef.current = false;
          applyFallbackBookRef.current();
        });
    };
    depthLiveRef.current = false; // đổi symbol → depth cũ không còn đúng mã
    load();
    const timer = setInterval(() => {
      if (!document.hidden) load();
    }, 5000);
    return () => {
      dead = true;
      depthReqRef.current++;
      clearInterval(timer);
    };
    // applyFallbackBookRef cố ý vắng: chỉ dùng ở nhánh catch.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selectedSymbol, isAuthenticated]);

  // 07-28 Task 2: tape khớp lệnh từ `GET /market/translog` — poll 5s như depth
  // + khi đổi symbol, req-guard như depth. 404 (mã lạ/chưa tick) ⇒ tape rỗng
  // (không phải lỗi); 401 ⇒ GIỮ tape cũ (không giấu sai auth); lỗi khác ⇒ giữ
  // cũ (không có nguồn fallback cho tape — xóa trắng khi mạng chập chờn là
  // nói dối "chưa khớp lệnh nào"). KHÔNG prepend từ WS quote tick: tick chỉ có
  // giá khớp mà không có size/change từng lệnh — bịa size là khẳng định sai.
  const [tape, setTape] = useState<TradeTickView[]>([]);
  const tapeReqRef = useRef(0);
  useEffect(() => {
    if (!isAuthenticated) {
      setTape([]);
      return;
    }
    let dead = false;
    const load = () => {
      const myReq = ++tapeReqRef.current;
      getTranslog(selectedSymbol, 30)
        .then((ticks) => {
          if (dead || tapeReqRef.current !== myReq) return;
          setTape(ticks);
        })
        .catch(() => {
          if (dead || tapeReqRef.current !== myReq) return;
          // Giữ tape cũ mọi lỗi (404 đã map rỗng ở marketApi? không — 404 throw
          // TAPE_UNAVAILABLE, cũng giữ cũ để poll sau tự đầy; đổi symbol đã
          // xóa dưới nên không kẹt tape mã khác).
        });
    };
    setTape([]); // đổi symbol → tape cũ không còn đúng mã
    load();
    const timer = setInterval(() => {
      if (!document.hidden) load();
    }, 5000);
    return () => {
      dead = true;
      tapeReqRef.current++;
      clearInterval(timer);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selectedSymbol, isAuthenticated]);
  const handleSelectContract = useCallback(
    (contract: Contract) => {
      setSelectedSymbol(contract.symbol);
      setOrderBook(generateOrderBook(contract.lastPrice, contract.tickSize));
    },
    []
  );

  // Recalculate Account NAV & Margin Ratio
  const recalculateAccount = useCallback(
    (currentPositions: Position[]) => {
      setAccount((prev) => {
        let totalUnrealizedVND = 0;
        let totalIMRequired = 0;

        currentPositions.forEach((pos) => {
          totalUnrealizedVND += pos.unrealizedPnLVND;
          const contract = contracts.find((c) => c.symbol === pos.symbol);
          if (contract) {
            totalIMRequired += contract.initialMarginVND * pos.quantity;
          }
        });

        const totalEquityVND = prev.cashTVKD + prev.cashMXV + totalUnrealizedVND;
        const usableMarginVND = totalEquityVND - totalIMRequired;

        const marginRatio =
          totalIMRequired > 0 ? (totalEquityVND / totalIMRequired) * 100 : 999;

        let marginStatus: AccountSummary['marginStatus'] = 'SAFE';
        if (marginRatio < 70) {
          marginStatus = 'FORCE_CLOSE';
        } else if (marginRatio < 80) {
          marginStatus = 'CALL_MARGIN';
        } else if (marginRatio < 100) {
          marginStatus = 'WARNING';
        }

        return {
          ...prev,
          totalEquityVND,
          initialMarginRequiredVND: totalIMRequired,
          usableMarginVND,
          marginRatio,
          marginStatus,
        };
      });
    },
    [contracts]
  );


  // Update positions & orderbook when selected contract price ticks
  useEffect(() => {
    if (!selectedContract) return;

    setPositions((prevPositions) => {
      const updated = prevPositions.map((pos) => {
        if (pos.symbol === selectedContract.symbol) {
          const priceDiff =
            pos.side === 'LONG'
              ? selectedContract.lastPrice - pos.avgCostPrice
              : pos.avgCostPrice - selectedContract.lastPrice;

          const pnlUSD = +(priceDiff * pos.multiplier * pos.quantity).toFixed(2);
          const pnlVND = Math.round(pnlUSD * USD_TO_VND);

          return {
            ...pos,
            marketPrice: selectedContract.lastPrice,
            unrealizedPnLUSD: pnlUSD,
            unrealizedPnLVND: pnlVND,
          };
        }
        return pos;
      });
      recalculateAccount(updated);
      return updated;
    });
  }, [selectedContract.lastPrice, selectedContract.symbol, recalculateAccount]);

  // Submit Order Handler
  const handleOrderSubmit = useCallback(
    (newOrderData: {
      symbol: string;
      side: OrderSide;
      orderType: OrderType;
      price: number;
      quantity: number;
    }) => {
      const targetContract = contracts.find((c) => c.symbol === newOrderData.symbol);
      if (!targetContract) return;

      const orderId = `ORD-${Date.now().toString().slice(-4)}`;
      const nowStr = new Date().toISOString().replace('T', ' ').substring(0, 19);

      // Auto-fill logic for Market order or aggressive Limit order
      const isAggressive =
        newOrderData.orderType === 'MKT' ||
        (newOrderData.side === 'BUY' && newOrderData.price >= targetContract.lastPrice) ||
        (newOrderData.side === 'SELL' && newOrderData.price <= targetContract.lastPrice);

      if (isAggressive) {
        // Immediate Execution
        const execPrice = targetContract.lastPrice;
        const newExec: ExecutionReport = {
          execId: `EX-${Date.now().toString().slice(-5)}`,
          orderId,
          symbol: newOrderData.symbol,
          side: newOrderData.side,
          execPrice,
          execQty: newOrderData.quantity,
          execTime: nowStr,
          feeUSD: +(newOrderData.quantity * 2.5).toFixed(2),
        };
        setExecutions((prev) => [newExec, ...prev]);

        // Update / create position
        setPositions((prev) => {
          const existingPosIndex = prev.findIndex(
            (p) => p.symbol === newOrderData.symbol && p.side === (newOrderData.side === 'BUY' ? 'LONG' : 'SHORT')
          );

          let nextPositions = [...prev];
          if (existingPosIndex >= 0) {
            const current = nextPositions[existingPosIndex];
            const newQty = current.quantity + newOrderData.quantity;
            const newAvgPrice = +(
              (current.avgCostPrice * current.quantity + execPrice * newOrderData.quantity) /
              newQty
            ).toFixed(2);

            nextPositions[existingPosIndex] = {
              ...current,
              quantity: newQty,
              avgCostPrice: newAvgPrice,
            };
          } else {
            const newPos: Position = {
              positionId: `POS-${Date.now().toString().slice(-4)}`,
              subAccountNo: account.subAccountNo,
              symbol: newOrderData.symbol,
              side: newOrderData.side === 'BUY' ? 'LONG' : 'SHORT',
              quantity: newOrderData.quantity,
              avgCostPrice: execPrice,
              marketPrice: execPrice,
              multiplier: targetContract.multiplier,
              unrealizedPnLUSD: 0,
              unrealizedPnLVND: 0,
              realizedPnLVND: 0,
            };
            nextPositions.push(newPos);
          }
          recalculateAccount(nextPositions);
          return nextPositions;
        });

        // Add completed order
        const completedOrder: Order = {
          orderId,
          clientOrderId: `CLI-${Date.now().toString().slice(-4)}`,
          subAccountNo: account.subAccountNo,
          symbol: newOrderData.symbol,
          side: newOrderData.side,
          orderType: newOrderData.orderType,
          timeInForce: 'DAY',
          price: newOrderData.price,
          quantity: newOrderData.quantity,
          filledQuantity: newOrderData.quantity,
          leavesQuantity: 0,
          avgPrice: execPrice,
          status: 'FILLED',
          createTime: nowStr,
          updateTime: nowStr,
        };
        setOrders((prev) => [completedOrder, ...prev]);
      } else {
        // Pending working order
        const pendingOrder: Order = {
          orderId,
          clientOrderId: `CLI-${Date.now().toString().slice(-4)}`,
          subAccountNo: account.subAccountNo,
          symbol: newOrderData.symbol,
          side: newOrderData.side,
          orderType: newOrderData.orderType,
          timeInForce: 'DAY',
          price: newOrderData.price,
          quantity: newOrderData.quantity,
          filledQuantity: 0,
          leavesQuantity: newOrderData.quantity,
          avgPrice: 0,
          status: 'NEW',
          createTime: nowStr,
          updateTime: nowStr,
        };
        setOrders((prev) => [pendingOrder, ...prev]);
      }
    },
    [contracts, account.subAccountNo, recalculateAccount]
  );

  const [closedPositions, setClosedPositions] = useState<ClosedPosition[]>([
    {
      closedId: 'CLS-7001',
      subAccountNo: '045C000123-1',
      symbol: 'SIH26',
      side: 'LONG',
      quantity: 1,
      avgOpenPrice: 31.20,
      avgClosePrice: 31.80,
      multiplier: 5000,
      feeUSD: 5.0,
      taxVND: 150000,
      realizedPnLUSD: 3000.0,
      realizedPnLVND: 76200000,
      closeTime: '2026-09-24 14:20:15',
    },
  ]);

  // Modify Order Handler
  const handleModifyOrder = useCallback(
    (orderId: string, newPrice: number, newQuantity: number) => {
      const nowStr = new Date().toISOString().replace('T', ' ').substring(0, 19);
      setOrders((prev) =>
        prev.map((o) =>
          o.orderId === orderId
            ? {
                ...o,
                price: newPrice,
                quantity: newQuantity,
                leavesQuantity: newQuantity - o.filledQuantity,
                updateTime: nowStr,
              }
            : o
        )
      );
    },
    []
  );

  // Cancel Order Handler
  const handleCancelOrder = useCallback((orderId: string) => {
    setOrders((prev) =>
      prev.map((o) => (o.orderId === orderId ? { ...o, status: 'CANCELLED' } : o))
    );
  }, []);

  // Cancel All Working Orders (with optional side filter)
  const handleCancelAllOrders = useCallback((sideFilter?: 'BUY' | 'SELL') => {
    setOrders((prev) =>
      prev.map((o) => {
        const isWorking = o.status === 'NEW' || o.status === 'PARTIALLY_FILLED';
        if (isWorking && (!sideFilter || o.side === sideFilter)) {
          return { ...o, status: 'CANCELLED' };
        }
        return o;
      })
    );
  }, []);

  // Set Position TP/SL Handler
  const handleSetTPSL = useCallback(
    (positionId: string, tpPrice?: number, slPrice?: number) => {
      setPositions((prev) =>
        prev.map((p) =>
          p.positionId === positionId
            ? { ...p, takeProfitPrice: tpPrice, stopLossPrice: slPrice }
            : p
        )
      );
    },
    []
  );

  // Full or Partial Close Position Handler
  const handleClosePosition = useCallback(
    (positionId: string, closeQty?: number) => {
      setPositions((prev) => {
        const target = prev.find((p) => p.positionId === positionId);
        if (!target) return prev;

        const qtyToClose = closeQty && closeQty > 0 ? Math.min(closeQty, target.quantity) : target.quantity;
        const nowStr = new Date().toISOString().replace('T', ' ').substring(0, 19);
        const closeSide: OrderSide = target.side === 'LONG' ? 'SELL' : 'BUY';

        // PnL Calculation
        const priceDiff =
          target.side === 'LONG'
            ? target.marketPrice - target.avgCostPrice
            : target.avgCostPrice - target.marketPrice;
        const pnlUSD = +(priceDiff * target.multiplier * qtyToClose).toFixed(2);
        const pnlVND = Math.round(pnlUSD * USD_TO_VND);

        // Record Closed Position
        const newClosed: ClosedPosition = {
          closedId: `CLS-${Date.now().toString().slice(-4)}`,
          subAccountNo: target.subAccountNo,
          symbol: target.symbol,
          side: target.side,
          quantity: qtyToClose,
          avgOpenPrice: target.avgCostPrice,
          avgClosePrice: target.marketPrice,
          multiplier: target.multiplier,
          feeUSD: +(qtyToClose * 2.5).toFixed(2),
          taxVND: Math.max(0, Math.round(pnlVND * 0.001)),
          realizedPnLUSD: pnlUSD,
          realizedPnLVND: pnlVND,
          closeTime: nowStr,
        };
        setClosedPositions((cp) => [newClosed, ...cp]);

        // Record execution report
        const execReport: ExecutionReport = {
          execId: `EX-${Date.now().toString().slice(-5)}`,
          orderId: `ORD-CLOSE-${positionId}`,
          symbol: target.symbol,
          side: closeSide,
          execPrice: target.marketPrice,
          execQty: qtyToClose,
          execTime: nowStr,
          feeUSD: +(qtyToClose * 2.5).toFixed(2),
        };
        setExecutions((e) => [execReport, ...e]);

        let nextPositions: Position[];
        if (qtyToClose >= target.quantity) {
          nextPositions = prev.filter((p) => p.positionId !== positionId);
        } else {
          nextPositions = prev.map((p) =>
            p.positionId === positionId
              ? { ...p, quantity: p.quantity - qtyToClose }
              : p
          );
        }

        recalculateAccount(nextPositions);
        return nextPositions;
      });
    },
    [recalculateAccount]
  );

  // Reverse Position Handler
  const handleReversePosition = useCallback(
    (positionId: string) => {
      const target = positions.find((p) => p.positionId === positionId);
      if (!target) return;

      const reverseSide: OrderSide = target.side === 'LONG' ? 'SELL' : 'BUY';
      const reverseQty = target.quantity * 2; // Close existing + open opposite

      handleClosePosition(positionId);
      handleOrderSubmit({
        symbol: target.symbol,
        side: reverseSide,
        orderType: 'MKT',
        price: target.marketPrice,
        quantity: target.quantity,
      });
    },
    [positions, handleClosePosition, handleOrderSubmit]
  );

  // 07-34: chart gọi khi cuộn sát lề trái — fetch chunk cũ hơn (to = oldest − 1)
  // rồi prepend + dedupe. Hết nguồn ⇒ exhausted, giữ nến đã có, dừng gọi.
  const loadOlderCandles = () => {
    if (!isAuthenticated || candlesStatus !== 'live') return;
    const key = `${selectedSymbol}:${activeTimeframe}`;
    const st = olderPageRef.current[key];
    if (!st || st.exhausted || st.loadingOlder) return;
    st.loadingOlder = true;
    const myReq = ++candlesReqRef.current;
    getHistory(selectedSymbol, activeTimeframe, 400, { to: st.oldest - 1 })
      .then((chunk) => {
        st.loadingOlder = false;
        if (candlesReqRef.current !== myReq) return;
        if (chunk.length === 0 || chunk[0].time >= st.oldest) {
          st.exhausted = true;
          return;
        }
        const merged = mergeAscDedupe(chunk, candlesCacheRef.current[key] ?? []);
        candlesCacheRef.current[key] = merged;
        st.oldest = merged[0].time;
        if (chunk.length < 400) st.exhausted = true; // trang ngắn = hết nguồn
        setCandles(merged);
      })
      .catch((e: unknown) => {
        st.loadingOlder = false;
        if (candlesReqRef.current !== myReq) return;
        if (e instanceof AuthApiError && e.httpStatus === 401) return; // giữ nến hiện tại
        st.exhausted = true; // 404/502 giữa chừng: giữ nến đã có, dừng gọi
      });
  };

  return {
    contracts,
    selectedContract,
    selectedSymbol,
    candles,
    // 07-25: timeframe là nguồn refetch nến + trạng thái nguồn nến cho chart.
    activeTimeframe,
    setActiveTimeframe,
    candlesStatus,
    // 07-34: lazy-load chunk cũ khi cuộn chart về trái.
    loadOlderCandles,
    depthStatus,
    orderBook,
    // 07-28: tape khớp lệnh cho khối Lịch sử khớp lệnh (rỗng khi chưa có).
    tape,
    priceFlashMap,
    account,
    positions,
    closedPositions,
    orders,
    executions,
    wsLatencyMs,
    wsConnected,
    // 07-13: mã nào đang có giá thật từ backend (để UI phân biệt với mô phỏng).
    liveSymbols,
    handleSelectContract,
    handleOrderSubmit,
    handleModifyOrder,
    handleCancelOrder,
    handleCancelAllOrders,
    handleSetTPSL,
    handleClosePosition,
    handleReversePosition,
  };
}
