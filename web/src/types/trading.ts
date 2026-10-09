export type CommodityGroup = 'ALL' | 'AGRI' | 'METAL' | 'ENERGY' | 'RAW';

export type OrderSide = 'BUY' | 'SELL';

export type OrderType = 'LO' | 'MKT' | 'STP' | 'STL';

// 07-17: thêm GTC (Good Till Cancel) và GTD (Good Till Date). Trước đó thiếu cả hai
// ⇒ không diễn đạt được đúng 5 giá trị mà `entity.TimeInForce` và FIX tag 59 dùng.
export type TimeInForce = 'DAY' | 'GTC' | 'GTD' | 'IOC' | 'FOK';

export type OrderStatus =
  | 'PENDING_NEW'
  | 'NEW'
  | 'PARTIALLY_FILLED'
  | 'FILLED'
  | 'CANCELLED'
  | 'REJECTED'
  | 'EXPIRED';

export type MarginStatus = 'SAFE' | 'WARNING' | 'CALL_MARGIN' | 'FORCE_CLOSE';

export interface Contract {
  symbol: string;
  name: string;
  group: Exclude<CommodityGroup, 'ALL'>;
  exchange: string;
  currency: 'USD' | 'VND';
  multiplier: number;
  tickSize: number;
  initialMarginVND: number;
  lastPrice: number;
  previousClose: number;
  change: number;
  changePercent: number;
  bidPrice: number;
  bidQty: number;
  askPrice: number;
  askQty: number;
  high: number;
  low: number;
  volume: number;
  lastUpdate: number;
  // 07-13: giá tham chiếu từ API (`GET /api/v1/trading/market/quotes/{code}`).
  // Optional vì dữ liệu cũ/simulator không có 3 field này — component nào dùng
  // phải kiểm `undefined` và ẨN thay vì hiện 0 (xem OrderEntry).
  ceilingPrice?: number;
  floorPrice?: number;
  referencePrice?: number;
}

export interface OrderBookLevel {
  price: number;
  quantity: number;
  accumulatedQuantity: number;
  percentage: number;
}

export interface OrderBookData {
  symbol: string;
  timestamp: number;
  bids: OrderBookLevel[];
  asks: OrderBookLevel[];
  spread: number;
  // Giá giữa (chỉ có khi book live 1-level từ quote thật).
  midPrice?: number;
}

export interface Order {
  orderId: string;
  clientOrderId: string;
  subAccountNo: string;
  symbol: string;
  side: OrderSide;
  orderType: OrderType;
  timeInForce: TimeInForce;
  price: number;
  quantity: number;
  filledQuantity: number;
  leavesQuantity: number;
  avgPrice: number;
  status: OrderStatus;
  createTime: string;
  updateTime: string;
}

export interface Position {
  positionId: string;
  subAccountNo: string;
  symbol: string;
  side: 'LONG' | 'SHORT';
  quantity: number;
  avgCostPrice: number;
  marketPrice: number;
  multiplier: number;
  unrealizedPnLUSD: number;
  unrealizedPnLVND: number;
  realizedPnLVND: number;
  takeProfitPrice?: number;
  stopLossPrice?: number;
}

export interface ClosedPosition {
  closedId: string;
  subAccountNo: string;
  symbol: string;
  side: 'LONG' | 'SHORT';
  quantity: number;
  avgOpenPrice: number;
  avgClosePrice: number;
  multiplier: number;
  feeUSD: number;
  taxVND: number;
  realizedPnLUSD: number;
  realizedPnLVND: number;
  closeTime: string;
}

export interface AccountSummary {
  subAccountNo: string;
  accountName: string;
  cashTVKD: number; // Tiền mặt TVKD
  cashMXV: number;  // Tiền mặt ký quỹ MXV
  totalEquityVND: number; // NAV
  initialMarginRequiredVND: number;
  maintenanceMarginRequiredVND: number;
  usableMarginVND: number;
  marginRatio: number; // e.g. 109% (Equity / IM)
  marginStatus: MarginStatus;
}

export interface ExecutionReport {
  execId: string;
  orderId: string;
  symbol: string;
  side: OrderSide;
  execPrice: number;
  execQty: number;
  execTime: string;
  feeUSD: number;
}

export interface CandleData {
  time: number;
  open: number;
  high: number;
  low: number;
  close: number;
  volume: number;
}
