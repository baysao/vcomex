/**
 * 09-24 Task 4 — Client REST cho miền Lệnh broker (EPC-06, HDSD 2.5).
 *
 * Tái dùng `usersFetch`/`UsersApiError`/`ApiMeta` của `usersApi.ts` (truyền
 * `base`) — KHÔNG viết fetch/envelope mới. Một pattern duy nhất cho phân hệ
 * backoffice (giống `cashApi.ts`, `groupsApi.ts`).
 *
 * Kỷ luật tiền (Rule #1, PROJECT.md):
 * - Mọi trường tiền (`price`, `stop_price`, `fee`) là **string** từ server
 *   (NUMERIC(18,4) → chuỗi) và giữ nguyên chuỗi. KHÔNG `Number(...)`,
 *   KHÔNG `parseFloat(...)` lên trường tiền. Hiển thị qua `fmtMoney`.
 */

import { usersFetch, UsersApiError, type ApiMeta } from './usersApi';

import type { CSSProperties } from 'react';

export const ORDERS_API = '/api/v1/backoffice/broker-orders';

// Re-export để các màn bắt lỗi bằng một class duy nhất, nhất quán với cash/users.
export { UsersApiError };
export { UsersApiError as OrdersApiError };
export type { ApiMeta };

// ── DTO (khớp route contract 09-24 Task 3, envelope §1.3) ─────────────────────

export type OrderSide = 'BUY' | 'SELL';

export interface BrokerOrder {
  order_id: string;
  sub_account_no: string;
  customer_id: string;
  side: OrderSide;
  order_type: string; // LO / MKT / STP / STL
  contract_code: string;
  quantity: number;
  price: string;
  stop_price: string;
  status: string; // PENDING / APPROVED / SENT / PARTIAL_FILLED / FILLED / CANCELED / REJECTED / EXPIRED
  maker_id: string;
  version_id: number;
  created_at: string;
}

export interface OrderMatch {
  match_id: string;
  order_id: string;
  sub_account_no: string;
  contract_code: string;
  side: OrderSide;
  quantity: number;
  price: string;
  fee: string;
  matched_at: string;
}

export interface OrderModification {
  id: number;
  order_id: string;
  action: string; // CANCEL / MODIFY
  original_quantity: number;
  new_quantity: number;
  original_price: string;
  new_price: string;
  original_stop_price: string;
  new_stop_price: string;
  status: string; // PENDING / APPROVED / REJECTED
  maker_id: string;
  checker_id?: string;
  created_at: string;
}

export interface PositionClosure {
  id: number;
  sub_account_no: string;
  contract_code: string;
  long_qty: number;
  short_qty: number;
  close_long_qty: number;
  close_short_qty: number;
  action_type: string; // CLOSE / REVERSE
  status: string;
  maker_id: string;
  created_at: string;
}

// ── Hiển thị: chuỗi → chuỗi, KHÔNG qua number ─────────────────────────────────

/** `fmtMoney` chép khuôn `loanApi.ts` — chen dau phan cach tren CHUOI. */
export function fmtMoney(raw: string): string {
  if (raw === '' || raw === undefined || raw === null) return '—';
  const negative = raw.startsWith('-');
  const body = negative ? raw.slice(1) : raw;
  const dot = body.indexOf('.');
  const intPart = dot < 0 ? body : body.slice(0, dot);
  const fracPart = dot < 0 ? '' : body.slice(dot + 1);

  const grouped = intPart.replace(/\B(?=(\d{3})+(?!\d))/g, '.');
  const frac = fracPart === '' ? '' : `,${fracPart}`;
  return `${negative ? '-' : ''}${grouped}${frac}`;
}

/** TABULAR — mọi ô số phải có `tabular-nums` để chữ số thẳng hàng (Rule #4). */
export const TABULAR: CSSProperties = { fontVariantNumeric: 'tabular-nums' };

export function errText(err: unknown): string {
  if (err instanceof UsersApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}


// ── API funcs (8 route 09-24 Task 3) ──────────────────────────────────────────

export interface ListOrdersParams {
  sub_account_no?: string;
  contract_code?: string;
  status?: string;
  side?: string;
  limit?: number;
  offset?: number;
}

export async function listOrders(
  params: ListOrdersParams = {},
  userId?: string,
): Promise<{ orders: BrokerOrder[]; meta?: ApiMeta }> {
  const qs = new URLSearchParams();
  if (params.sub_account_no) qs.set('sub_account_no', params.sub_account_no);
  if (params.contract_code) qs.set('contract_code', params.contract_code);
  if (params.status) qs.set('status', params.status);
  if (params.side) qs.set('side', params.side);
  if (params.limit !== undefined) qs.set('limit', String(params.limit));
  if (params.offset !== undefined) qs.set('offset', String(params.offset));
  const suffix = qs.toString() ? `?${qs.toString()}` : '';
  const { data, meta } = await usersFetch<BrokerOrder[]>(suffix, { userId, base: ORDERS_API });
  // Server gửi `data: null` khi danh sách rỗng (nil slice) — luôn trả mảng.
  return { orders: data ?? [], meta };
}

export async function getOrder(orderId: string, userId?: string): Promise<BrokerOrder> {
  const { data } = await usersFetch<BrokerOrder>(`/${encodeURIComponent(orderId)}`, { userId, base: ORDERS_API });
  return data;
}

export interface CreateOrderInput {
  sub_account_no: string;
  customer_id?: string;
  side: OrderSide;
  order_type: string;
  contract_code: string;
  quantity: number;
  price: string;
  stop_price?: string;
  time_in_force?: string;
  maker_id?: string;
}

export async function createOrder(input: CreateOrderInput, userId?: string): Promise<BrokerOrder> {
  const { data } = await usersFetch<BrokerOrder>('', { method: 'POST', body: input, userId, base: ORDERS_API });
  return data;
}

export interface UpdateOrderStatusInput {
  status: 'APPROVED' | 'REJECTED' | 'CANCELED' | 'EXPIRED' | 'SENT';
  checker_id?: string;
  reject_reason?: string;
}

export async function updateOrderStatus(
  orderId: string,
  input: UpdateOrderStatusInput,
  userId?: string,
): Promise<BrokerOrder> {
  const { data } = await usersFetch<BrokerOrder>(`/${encodeURIComponent(orderId)}/status`, {
    method: 'PUT',
    body: input,
    userId,
    base: ORDERS_API,
  });
  return data;
}

export interface CreateModificationInput {
  action: 'CANCEL' | 'MODIFY';
  original_quantity: number;
  new_quantity?: number;
  original_price: string;
  new_price?: string;
  original_stop_price?: string;
  new_stop_price?: string;
  maker_id?: string;
}

export async function createModification(
  orderId: string,
  input: CreateModificationInput,
  userId?: string,
): Promise<OrderModification> {
  const { data } = await usersFetch<OrderModification>(`/${encodeURIComponent(orderId)}/modifications`, {
    method: 'POST',
    body: input,
    userId,
    base: ORDERS_API,
  });
  return data;
}

export interface CreatePositionClosureInput {
  sub_account_no: string;
  contract_code: string;
  long_qty: number;
  short_qty: number;
  close_long_qty: number;
  close_short_qty: number;
  action_type: 'CLOSE' | 'REVERSE';
  maker_id?: string;
}

export async function createPositionClosure(
  input: CreatePositionClosureInput,
  userId?: string,
): Promise<PositionClosure> {
  const { data } = await usersFetch<PositionClosure>('/position-closures', {
    method: 'POST',
    body: input,
    userId,
    base: ORDERS_API,
  });
  return data;
}

export interface RecordMatchInput {
  match_id: string;
  order_id: string;
  sub_account_no?: string;
  contract_code?: string;
  side: OrderSide;
  quantity: number;
  price: string;
  fee?: string;
}

export async function recordMatch(input: RecordMatchInput, userId?: string): Promise<OrderMatch> {
  const { data } = await usersFetch<OrderMatch>('/matches', { method: 'POST', body: input, userId, base: ORDERS_API });
  return data;
}

export async function listMatches(
  params: { sub_account_no?: string; limit?: number } = {},
  userId?: string,
): Promise<OrderMatch[]> {
  const qs = new URLSearchParams();
  if (params.sub_account_no) qs.set('sub_account_no', params.sub_account_no);
  if (params.limit !== undefined) qs.set('limit', String(params.limit));
  const suffix = qs.toString() ? `/matches/list?${qs.toString()}` : '/matches/list';
  const { data } = await usersFetch<OrderMatch[]>(suffix, { userId, base: ORDERS_API });
  // Server gửi `data: null` khi danh sách rỗng — luôn trả mảng.
  return data ?? [];
}
