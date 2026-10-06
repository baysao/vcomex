import type { OrderStatus } from '@/lib/reportApi';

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
  // 07-18: dùng chung `OrderStatus` với `reportApi.ts` (một nguồn sự thật).
  // Trước đây union cũ thiếu PENDING/APPROVED/SENT và dùng chính tả khác
  // ('PARTIAL'/'CANCELLED') nên phải ép status, dẫn tới hiển thị sai
  // (SENT -> "Đã Khớp").
  status: OrderStatus;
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
  /**
   * 07-18: MỘT cột phí, không tách MXV / môi giới.
   *
   * Trước đây có `mxvFeeVND` + `brokerFeeVND` lấy từ `MOCK_EXECUTIONS`. Bảng
   * `order_matches` chỉ có MỘT cột `fee` — tách hai phí đó là **bịa số tài chính**.
   * Đã bỏ và gộp lại thành `feeVND`. Khi nào sàn/phí tách bạch thật thì thêm lại.
   */
  feeVND: number;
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
