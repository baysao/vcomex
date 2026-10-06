/**
 * 07-18 — client API ĐỌC cho nhà đầu tư: sao kê tiền, ngân hàng đã đăng ký, lịch
 * sử đặt lệnh, lịch sử khớp lệnh.
 *
 * Tái dùng `AuthEnvelope`/`AuthApiError` của `./authApi` — cùng envelope §1.3, cùng
 * cách bóc lỗi server. Dùng lại `marketApi.ts` làm mẫu: 07-13 đã chứng minh được
 * đường "HTTP thật → merge vào state" với guard Bearer.
 *
 * ⚠ VỀ TIỀN: server trả **decimal string** (Rule #1 — không bao giờ gửi số JSON thô,
 * vì `500000000.0000` sẽ thành `500000000` và client tưởng là số nguyên). File này
 * là **chỗ duy nhất** được phép parse ra `number`. Kiểm tra khi sửa: không được có
 * `Number()`/`parseFloat()` ở component nào khác.
 *
 * Chưa có: API lệnh chưa nhận đặt lệnh (checkpoint 07-17 option-b) và chưa có API
 * "lệnh chưa xác nhận" — `broker_orders`/`order_matches` không có cột nào ghi khách
 * đã ký. Đừng thêm nguồn giả cho hai thứ đó.
 */

import { AuthEnvelope, AuthApiError } from './authApi';
import { getStoredTradingToken } from './tradingAuth';

const REPORTS_BASE = '/api/v1/trading/reports';

// --- Kiểu THÔ (đúng những gì server gửi): tiền là string ---------------------

export interface CashStatementRow {
  transaction_id: string;
  occurred_at: string;
  transaction_type: string;
  description?: string;
  amount_vnd: string;
  fee_vnd: string;
  running_balance_vnd: string;
  reference_no?: string;
}

export interface BankAccountRow {
  account_number: string;
  account_holder: string;
  bank_code: string;
  bank_name: string;
  is_default: boolean;
}

export interface OrderHistoryRow {
  order_id: string;
  placed_at: string;
  contract_code: string;
  side: string;
  order_type: string;
  price: string;
  quantity: number;
  status: string;
  time_in_force: string;
  reject_reason?: string;
}

export interface TradeHistoryRow {
  match_id: string;
  order_id: string;
  matched_at: string;
  contract_code: string;
  side: string;
  price: string;
  quantity: number;
  fee_vnd: string;
  net_value_usd: string;
}

export interface ReportPage {
  total: number;
  limit: number;
  offset: number;
}

interface ReportEnvelope<T> {
  items: T[];
  page: ReportPage;
}

// --- Kiểu VIEW (đã parse ở đây, component dùng thẳng) -----------------------

export interface CashStatement {
  transactionId: string;
  occurredAt: string;
  transactionType: string;
  description: string;
  amountVND: number;
  feeVND: number;
  runningBalanceVND: number;
  referenceNo?: string;
}

export interface BankAccount {
  accountNumber: string;
  accountHolder: string;
  bankCode: string;
  bankName: string;
  isDefault: boolean;
}

/** 07-18: đúng bộ giá trị của CHECK `broker_orders_status_check` (09_24). Server
 * đọc thẳng cột đã qua CHECK nên cast ở đây là bất biến, không phải đoán. */
export type OrderStatus =
  | 'PENDING'
  | 'APPROVED'
  | 'SENT'
  | 'PARTIAL_FILLED'
  | 'FILLED'
  | 'CANCELED'
  | 'REJECTED'
  | 'EXPIRED';

export interface OrderHistoryEntry {
  orderId: string;
  placedAt: string;
  contractCode: string;
  side: string;
  orderType: string;
  price: number;
  quantity: number;
  status: OrderStatus;
  timeInForce: string;
  rejectReason?: string;
}

export interface TradeHistoryEntry {
  matchId: string;
  orderId: string;
  matchedAt: string;
  contractCode: string;
  side: string;
  matchPrice: number;
  matchQty: number;
  feeVND: number;
  /** price × quantity, tính bằng decimal ở server rồi mới gửi (07-18). */
  netValueUSD: number;
}

/** Dải số an toàn: server gửi string, parse thất bại thì trả 0 chứ đừng `NaN` lọt vào
 *  bảng tiền — `NaN.toFixed()` ra chuỗi rỗng và ô số trống mà không có cảnh báo. */
const toNum = (raw: string): number => {
  const n = Number(raw);
  return Number.isFinite(n) ? n : 0;
};

async function fetchReport<T>(
  path: string,
  params: Record<string, string | number | undefined>
): Promise<ReportEnvelope<T>> {
  const token = getStoredTradingToken();
  if (!token) {
    throw new AuthApiError('UNAUTHORIZED', 'Chưa đăng nhập hoặc phiên đã hết hạn', 401, '');
  }

  const qs = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== '') qs.set(k, String(v));
  }
  const url = `${REPORTS_BASE}${path}?${qs.toString()}`;

  let response: Response;
  try {
    response = await fetch(url, {
      headers: { Authorization: `Bearer ${token}` },
      cache: 'no-store',
    });
  } catch {
    throw new AuthApiError('NETWORK', 'Không kết nối được máy chủ API (dev: backend có chạy ở :8080 chưa?)', 0, '');
  }

  let env: AuthEnvelope<ReportEnvelope<T>>;
  try {
    env = (await response.json()) as AuthEnvelope<ReportEnvelope<T>>;
  } catch {
    throw new AuthApiError('MALFORMED', 'Phản hồi không phải JSON hợp lệ', response.status, '');
  }

  if (!response.ok || env.code !== 'SUCCESS') {
    throw new AuthApiError(env.code || 'UNKNOWN', env.message || 'Không rõ nguyên do', response.status, env.trace_id);
  }
  // Server luôn trả `items: []` chứ không phải `null`; phòng khi bản cũ quên:
  return { items: env.data?.items ?? [], page: env.data?.page ?? { total: 0, limit: 0, offset: 0 } };
}

export async function fetchCashStatements(
  subAccountNo: string,
  limit?: number,
  offset?: number
): Promise<{ items: CashStatement[]; page: ReportPage }> {
  const raw = await fetchReport<CashStatementRow>('/cash-statement', {
    sub_account_no: subAccountNo,
    limit,
    offset,
  });
  return {
    items: raw.items.map((r) => ({
      transactionId: r.transaction_id,
      occurredAt: r.occurred_at,
      transactionType: r.transaction_type,
      description: r.description ?? '',
      amountVND: toNum(r.amount_vnd),
      feeVND: toNum(r.fee_vnd),
      runningBalanceVND: toNum(r.running_balance_vnd),
      referenceNo: r.reference_no,
    })),
    page: raw.page,
  };
}

export interface PositionRow {
  contract_code: string;
  side: string;
  quantity: number;
  avg_cost_price: string;
  total_fee_vnd: string;
}

/** 07-19: vị thế đang mở, suy ra từ `order_matches`.
 *
 *  ⚠ KHÔNG có trường P&L — và đây là cố ý, không phải thiếu sót. Công thức P&L của
 *  `entity.Position` nhân với `Multiplier`, mà `commodities.contract_size` hiện rỗng
 *  nên không có hệ số nhân. Trả 0 ở đây sẽ là khẳng định sai cho nhà đầu tư (một lỗi
 *  đã bắt được ở `07-18` khi status `SENT` bị hiện thành "Đã Khớp"). Thêm P&L sau khi
 *  có nguồn hệ số nhân, đừng thêm trường rỗng để "có chỗ điền". */
export interface OpenPosition {
  contractCode: string;
  side: 'BUY' | 'SELL';
  quantity: number;
  avgCostPrice: number;
  totalFeeVND: number;
}

export async function fetchPositions(
  subAccountNo: string
): Promise<{ items: OpenPosition[]; page: ReportPage }> {
  const raw = await fetchReport<PositionRow>('/positions', { sub_account_no: subAccountNo });
  return {
    items: raw.items.map((r) => ({
      contractCode: r.contract_code,
      side: r.side === 'SELL' ? 'SELL' : 'BUY',
      quantity: r.quantity,
      // Parse ở đây — `reportApi.ts` là chỗ DUY NHẤT được phép (07-18 AC-5).
      avgCostPrice: toNum(r.avg_cost_price),
      totalFeeVND: toNum(r.total_fee_vnd),
    })),
    page: raw.page,
  };
}

export async function fetchBankAccounts(
  subAccountNo: string
): Promise<{ items: BankAccount[]; page: ReportPage }> {
  const raw = await fetchReport<BankAccountRow>('/bank-accounts', { sub_account_no: subAccountNo });
  return {
    items: raw.items.map((r) => ({
      accountNumber: r.account_number,
      accountHolder: r.account_holder,
      bankCode: r.bank_code,
      bankName: r.bank_name,
      isDefault: r.is_default,
    })),
    page: raw.page,
  };
}

export async function fetchOrderHistory(
  subAccountNo: string,
  status?: string,
  limit?: number,
  offset?: number
): Promise<{ items: OrderHistoryEntry[]; page: ReportPage }> {
  const raw = await fetchReport<OrderHistoryRow>('/orders', {
    sub_account_no: subAccountNo,
    status,
    limit,
    offset,
  });
  return {
    items: raw.items.map((r) => ({
      orderId: r.order_id,
      placedAt: r.placed_at,
      contractCode: r.contract_code,
      side: r.side,
      orderType: r.order_type,
      price: toNum(r.price),
      quantity: r.quantity,
      status: r.status as OrderStatus,
      timeInForce: r.time_in_force,
      rejectReason: r.reject_reason,
    })),
    page: raw.page,
  };
}

export async function fetchTradeHistory(
  subAccountNo: string,
  limit?: number
): Promise<{ items: TradeHistoryEntry[]; page: ReportPage }> {
  const raw = await fetchReport<TradeHistoryRow>('/trades', { sub_account_no: subAccountNo, limit });
  return {
    items: raw.items.map((r) => ({
      matchId: r.match_id,
      orderId: r.order_id,
      matchedAt: r.matched_at,
      contractCode: r.contract_code,
      side: r.side,
      matchPrice: toNum(r.price),
      matchQty: r.quantity,
      feeVND: toNum(r.fee_vnd),
      netValueUSD: toNum(r.net_value_usd),
    })),
    page: raw.page,
  };
}