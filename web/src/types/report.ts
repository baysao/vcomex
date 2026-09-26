export type MarginStatusLevel = 'SAFE' | 'WARNING' | 'CALL_MARGIN' | 'FORCE_CLOSE';

export interface AssetSummaryDetail {
  subAccountNo: string;
  totalEquityVND: number;
  cashTVKDVND: number;
  cashMXVVND: number;
  openPnLUSD: number;
  openPnLVND: number;
  initialMarginVND: number;
  maintenanceMarginVND: number;
  usableMarginVND: number;
  marginRatio: number; // e.g., 42.5%
  statusLevel: MarginStatusLevel;
}

export interface CashLedgerEntry {
  transactionId: string;
  timestamp: string;
  transactionType: string;
  description: string;
  amountVND: number;
  runningBalanceVND: number;
  referenceNo?: string;
}

export interface OrderAuditRecord {
  orderId: string;
  time: string;
  contractCode: string;
  side: 'BUY' | 'SELL';
  orderType: 'LO' | 'MTL' | 'MKT' | 'STP' | 'STP-L';
  price: number;
  quantity: number;
  status: 'FILLED' | 'PARTIAL' | 'CANCELLED' | 'REJECTED' | 'EXPIRED';
  reason?: string;
  timeline: { time: string; status: string; note: string }[];
}

export interface ExecutionRecord {
  executionId: string;
  orderId: string;
  matchTime: string;
  contractCode: string;
  side: 'BUY' | 'SELL';
  matchPrice: number;
  matchQty: number;
  mxvFeeVND: number;
  brokerFeeVND: number;
  netValueUSD: number;
}

export interface RealizedPnLEntry {
  contractCode: string;
  totalClosedQty: number;
  avgOpenPrice: number;
  avgClosePrice: number;
  grossPnLUSD: number;
  grossPnLVND: number;
  totalFeeVND: number;
  netPnLVND: number;
}
