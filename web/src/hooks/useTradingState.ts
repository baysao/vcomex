'use client';

import { useState, useEffect, useCallback, useRef } from 'react';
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

const USD_TO_VND = 25400;

const INITIAL_CONTRACTS: Contract[] = [
  {
    symbol: 'ZCEH26',
    name: 'Ngô (Corn)',
    group: 'AGRI',
    exchange: 'CBOT',
    currency: 'USD',
    multiplier: 50,
    tickSize: 0.25,
    initialMarginVND: 35000000,
    lastPrice: 432.5,
    previousClose: 430.0,
    change: 2.5,
    changePercent: 0.58,
    bidPrice: 432.25,
    bidQty: 18,
    askPrice: 432.5,
    askQty: 24,
    high: 435.0,
    low: 429.5,
    volume: 12450,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'ZSEH26',
    name: 'Đậu tương (Soybeans)',
    group: 'AGRI',
    exchange: 'CBOT',
    currency: 'USD',
    multiplier: 50,
    tickSize: 0.25,
    initialMarginVND: 45000000,
    lastPrice: 1045.25,
    previousClose: 1048.5,
    change: -3.25,
    changePercent: -0.31,
    bidPrice: 1045.0,
    bidQty: 14,
    askPrice: 1045.25,
    askQty: 19,
    high: 1052.0,
    low: 1042.0,
    volume: 18920,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'ZWAH26',
    name: 'Lúa mì (Wheat)',
    group: 'AGRI',
    exchange: 'CBOT',
    currency: 'USD',
    multiplier: 50,
    tickSize: 0.25,
    initialMarginVND: 38000000,
    lastPrice: 585.75,
    previousClose: 580.0,
    change: 5.75,
    changePercent: 0.99,
    bidPrice: 585.5,
    bidQty: 22,
    askPrice: 585.75,
    askQty: 15,
    high: 588.0,
    low: 579.5,
    volume: 9840,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'ZLNH26',
    name: 'Dầu đậu tương',
    group: 'AGRI',
    exchange: 'CBOT',
    currency: 'USD',
    multiplier: 600,
    tickSize: 0.01,
    initialMarginVND: 32000000,
    lastPrice: 42.15,
    previousClose: 41.9,
    change: 0.25,
    changePercent: 0.6,
    bidPrice: 42.14,
    bidQty: 30,
    askPrice: 42.15,
    askQty: 25,
    high: 42.6,
    low: 41.8,
    volume: 8120,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'SIH26',
    name: 'Bạc (Silver)',
    group: 'METAL',
    exchange: 'COMEX',
    currency: 'USD',
    multiplier: 5000,
    tickSize: 0.005,
    initialMarginVND: 120000000,
    lastPrice: 31.85,
    previousClose: 31.42,
    change: 0.43,
    changePercent: 1.37,
    bidPrice: 31.845,
    bidQty: 8,
    askPrice: 31.85,
    askQty: 12,
    high: 32.1,
    low: 31.35,
    volume: 34210,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'HGH26',
    name: 'Đồng (Copper)',
    group: 'METAL',
    exchange: 'COMEX',
    currency: 'USD',
    multiplier: 25000,
    tickSize: 0.0005,
    initialMarginVND: 95000000,
    lastPrice: 4.425,
    previousClose: 4.455,
    change: -0.03,
    changePercent: -0.67,
    bidPrice: 4.4245,
    bidQty: 16,
    askPrice: 4.425,
    askQty: 11,
    high: 4.46,
    low: 4.41,
    volume: 15300,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'PLH26',
    name: 'Bạch kim (Platinum)',
    group: 'METAL',
    exchange: 'NYMEX',
    currency: 'USD',
    multiplier: 50,
    tickSize: 0.1,
    initialMarginVND: 65000000,
    lastPrice: 980.5,
    previousClose: 978.0,
    change: 2.5,
    changePercent: 0.26,
    bidPrice: 980.3,
    bidQty: 6,
    askPrice: 980.5,
    askQty: 9,
    high: 986.0,
    low: 975.0,
    volume: 4210,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'CLH26',
    name: 'Dầu WTI',
    group: 'ENERGY',
    exchange: 'NYMEX',
    currency: 'USD',
    multiplier: 1000,
    tickSize: 0.01,
    initialMarginVND: 85000000,
    lastPrice: 71.45,
    previousClose: 70.8,
    change: 0.65,
    changePercent: 0.92,
    bidPrice: 71.44,
    bidQty: 42,
    askPrice: 71.45,
    askQty: 38,
    high: 72.15,
    low: 70.5,
    volume: 89450,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'NGH26',
    name: 'Khí tự nhiên (Gas)',
    group: 'ENERGY',
    exchange: 'NYMEX',
    currency: 'USD',
    multiplier: 10000,
    tickSize: 0.001,
    initialMarginVND: 42000000,
    lastPrice: 2.855,
    previousClose: 2.91,
    change: -0.055,
    changePercent: -1.89,
    bidPrice: 2.854,
    bidQty: 25,
    askPrice: 2.855,
    askQty: 31,
    high: 2.92,
    low: 2.83,
    volume: 31200,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'BZH26',
    name: 'Dầu Brent',
    group: 'ENERGY',
    exchange: 'ICE',
    currency: 'USD',
    multiplier: 1000,
    tickSize: 0.01,
    initialMarginVND: 90000000,
    lastPrice: 75.2,
    previousClose: 74.65,
    change: 0.55,
    changePercent: 0.74,
    bidPrice: 75.19,
    bidQty: 28,
    askPrice: 75.2,
    askQty: 34,
    high: 75.8,
    low: 74.3,
    volume: 64100,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'RCH26',
    name: 'Cà phê Robusta',
    group: 'RAW',
    exchange: 'ICE-EU',
    currency: 'USD',
    multiplier: 10,
    tickSize: 1.0,
    initialMarginVND: 55000000,
    lastPrice: 4125.0,
    previousClose: 4080.0,
    change: 45.0,
    changePercent: 1.1,
    bidPrice: 4124.0,
    bidQty: 10,
    askPrice: 4125.0,
    askQty: 15,
    high: 4150.0,
    low: 4070.0,
    volume: 11250,
    lastUpdate: Date.now(),
  },
  {
    symbol: 'SBH26',
    name: 'Đường 11 (Sugar)',
    group: 'RAW',
    exchange: 'ICE-US',
    currency: 'USD',
    multiplier: 112000,
    tickSize: 0.01,
    initialMarginVND: 30000000,
    lastPrice: 22.4,
    previousClose: 22.65,
    change: -0.25,
    changePercent: -1.1,
    bidPrice: 22.39,
    bidQty: 35,
    askPrice: 22.4,
    askQty: 40,
    high: 22.8,
    low: 22.25,
    volume: 16700,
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

  for (let i = 1; i <= 6; i++) {
    const bidPrice = +(lastPrice - i * tickSize).toFixed(2);
    const bidQty = Math.floor(rand() * 20) + 3;
    accBid += bidQty;
    bids.push({
      price: bidPrice,
      quantity: bidQty,
      accumulatedQuantity: accBid,
      percentage: Math.min(100, (accBid / 80) * 100),
    });

    const askPrice = +(lastPrice + i * tickSize).toFixed(2);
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
    spread: +(tickSize * 2).toFixed(2),
  };
}

export function useTradingState() {
  const [contracts, setContracts] = useState<Contract[]>(INITIAL_CONTRACTS);
  const [selectedSymbol, setSelectedSymbol] = useState<string>('ZCEH26');
  const [candles, setCandles] = useState<CandleData[]>(() =>
    generateCandles(432.5, 0.25)
  );
  const [orderBook, setOrderBook] = useState<OrderBookData>(() =>
    generateOrderBook(432.5, 0.25)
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

  const [wsLatencyMs, setWsLatencyMs] = useState<number>(22);
  const [wsConnected, setWsConnected] = useState<boolean>(true);

  const selectedContract =
    contracts.find((c) => c.symbol === selectedSymbol) || contracts[0];

  // Switch contract handler
  const handleSelectContract = useCallback(
    (contract: Contract) => {
      setSelectedSymbol(contract.symbol);
      setCandles(generateCandles(contract.lastPrice, contract.tickSize));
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

  // Realtime Market Simulator Tick Engine
  useEffect(() => {
    const interval = setInterval(() => {
      setContracts((prev) => {
        const randomIndex = Math.floor(Math.random() * prev.length);
        const target = prev[randomIndex];
        if (!target) return prev;

        const direction = Math.random() > 0.48 ? 1 : -1;
        const delta = +(direction * target.tickSize).toFixed(2);
        const newPrice = +(target.lastPrice + delta).toFixed(2);
        const change = +(newPrice - target.previousClose).toFixed(2);
        const changePercent = +((change / target.previousClose) * 100).toFixed(2);

        // Record flash
        setPriceFlashMap((m) => ({
          ...m,
          [target.symbol]: direction > 0 ? 'up' : 'down',
        }));

        setTimeout(() => {
          setPriceFlashMap((m) => {
            const copy = { ...m };
            delete copy[target.symbol];
            return copy;
          });
        }, 300);

        const updatedContracts = prev.map((c, i) =>
          i === randomIndex
            ? {
                ...c,
                lastPrice: newPrice,
                change,
                changePercent,
                bidPrice: +(newPrice - target.tickSize).toFixed(2),
                askPrice: +(newPrice + target.tickSize).toFixed(2),
                high: Math.max(c.high, newPrice),
                low: Math.min(c.low, newPrice),
                volume: c.volume + Math.floor(Math.random() * 5) + 1,
                lastUpdate: Date.now(),
              }
            : c
        );

        return updatedContracts;
      });

      // Fluctuate latency slightly
      setWsLatencyMs(Math.floor(Math.random() * 15) + 18);
    }, 1500);

    return () => clearInterval(interval);
  }, []);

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

  return {
    contracts,
    selectedContract,
    selectedSymbol,
    candles,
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
  };
}
