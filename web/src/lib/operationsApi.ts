/**
 * 09-24 Task 4 — Client REST cho miền Vận hành/EOD/Đối chiếu (EPC-06, HDSD 2.6).
 *
 * Tái dùng `usersFetch`/`UsersApiError`/`ApiMeta` của `usersApi.ts` (truyền
 * `base`) — KHÔNG viết fetch/envelope mới (giống `cashApi.ts`, `ordersApi.ts`).
 *
 * Kỷ luật tiền (Rule #1): mọi trường tiền (`quantity_amount`, `fcom_value`,
 * `mxv_value`, `difference`, `price`) là **string** từ server và giữ nguyên
 * chuỗi. Hiển thị qua `fmtMoney`.
 */

import { usersFetch, UsersApiError, type ApiMeta } from './usersApi';

import type { CSSProperties } from 'react';

export const OPERATIONS_API = '/api/v1/backoffice/operations';

// Re-export để các màn bắt lỗi bằng một class duy nhất, nhất quán với cash/orders.
export { UsersApiError };
export { UsersApiError as OperationsApiError };
export type { ApiMeta };

// ── DTO (khớp route contract 09-24 Task 3, envelope §1.3) ─────────────────────

export type SystemState = 'OPEN' | 'CLOSED';
export type EODStatus = 'PENDING' | 'RUNNING' | 'COMPLETED' | 'FAILED';
export type ReconType = 'CASH' | 'POSITION' | 'ORDER';
export type ReconStatus = 'BALANCED' | 'UNBALANCED';

export interface SystemStatus {
  id: string;
  status: SystemState;
  closed_at?: string;
  closed_by?: string;
  opened_at?: string;
  opened_by?: string;
  eod_date: string;
  eod_status: EODStatus;
  eod_started_at?: string;
  eod_completed_at?: string;
  eod_duration_seconds: number;
  version_id: number;
  updated_at: string;
}

export interface AfterHoursOrder {
  id: number;
  original_order_id: string;
  sub_account_no: string;
  contract_code: string;
  side: 'BUY' | 'SELL';
  quantity: number;
  price: string;
  order_type: string;
  status: string; // QUEUED / PROCESSED / FAILED
  queued_at: string;
  processed_at?: string;
}

export interface EODBatchLog {
  id: number;
  batch_date: string;
  step_name: string;
  status: string; // STARTED / COMPLETED / FAILED
  started_at: string;
  completed_at?: string;
  records_processed: number;
  error_message?: string;
}

export interface MXVQueryLog {
  id: number;
  query_type: string;
  requested_by: string;
  requested_at: string;
  status: string;
  response_time_ms: number;
  records_received: number;
}

export interface MXVRequest {
  id: number;
  request_code: string;
  generated_transaction?: string;
  sub_account_no: string;
  account_number: string;
  quantity_amount: string;
  description: string;
  status: string; // PENDING / PENDING_MXV / COMPLETED / REJECTED
  mxv_reject_reason?: string;
  created_at: string;
  created_by: string;
  completed_at?: string;
}

export interface ReconciliationResult {
  id: number;
  batch_date: string;
  reconciliation_type: ReconType;
  sub_account_no: string;
  fcom_value: string;
  mxv_value: string;
  difference: string;
  status: ReconStatus;
  checked_at: string;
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

// ── API funcs (12 route 09-24 Task 3) ─────────────────────────────────────────

/** GET hệ thống — đọc trạng thái sống từ PG (sống sót restart, AC-2). */
export async function getSystemStatus(userId?: string): Promise<SystemStatus> {
  const { data } = await usersFetch<SystemStatus>('/system-status', { userId, base: OPERATIONS_API });
  return data;
}

/** PUT hệ thống — CLOSE/OPEN qua entity guard; `admin_id` bắt buộc. */
export async function updateSystemStatus(
  input: { action: 'CLOSE' | 'OPEN'; admin_id: string },
  userId?: string,
): Promise<SystemStatus> {
  const { data } = await usersFetch<SystemStatus>('/system-status', {
    method: 'PUT',
    body: input,
    userId,
    base: OPERATIONS_API,
  });
  return data;
}

export async function listAfterHoursOrders(status?: string, userId?: string): Promise<AfterHoursOrder[]> {
  const suffix = status ? `/after-hours?status=${encodeURIComponent(status)}` : '/after-hours';
  const { data } = await usersFetch<AfterHoursOrder[]>(suffix, { userId, base: OPERATIONS_API });
  // Server gửi `data: null` khi danh sách rỗng (nil slice) — luôn trả mảng.
  return data ?? [];
}

export interface CreateAfterHoursOrderInput {
  original_order_id: string;
  sub_account_no: string;
  contract_code: string;
  side: 'BUY' | 'SELL';
  quantity: number;
  price: string;
  order_type: string;
}

export async function createAfterHoursOrder(
  input: CreateAfterHoursOrderInput,
  userId?: string,
): Promise<AfterHoursOrder> {
  const { data } = await usersFetch<AfterHoursOrder>('/after-hours', {
    method: 'POST',
    body: input,
    userId,
    base: OPERATIONS_API,
  });
  return data;
}

export async function listEODBatchLogs(batchDate?: string, userId?: string): Promise<EODBatchLog[]> {
  const suffix = batchDate ? `/eod/batches?batch_date=${encodeURIComponent(batchDate)}` : '/eod/batches';
  const { data } = await usersFetch<EODBatchLog[]>(suffix, { userId, base: OPERATIONS_API });
  // Server gửi `data: null` khi danh sách rỗng (nil slice) — luôn trả mảng.
  return data ?? [];
}

export async function createEODBatchLog(
  input: { batch_date: string; step_name: string },
  userId?: string,
): Promise<EODBatchLog> {
  const { data } = await usersFetch<EODBatchLog>('/eod/batches', {
    method: 'POST',
    body: input,
    userId,
    base: OPERATIONS_API,
  });
  return data;
}

export async function updateEODBatchLog(
  batchId: number,
  input: { status: 'COMPLETED' | 'FAILED'; records_processed?: number; error_message?: string },
  userId?: string,
): Promise<EODBatchLog> {
  const { data } = await usersFetch<EODBatchLog>(`/eod/batches/${batchId}`, {
    method: 'PUT',
    body: input,
    userId,
    base: OPERATIONS_API,
  });
  return data;
}

export interface CreateMXVQueryLogInput {
  query_type: string;
  requested_by: string;
  status?: string;
  response_time_ms?: number;
  records_received?: number;
}

/** POST log truy vấn MXV (13-catalog) — ghi lại mỗi lần màn hình bấm Truy vấn. */
export async function createMXVQueryLog(
  input: CreateMXVQueryLogInput,
  userId?: string,
): Promise<MXVQueryLog> {
  const { data } = await usersFetch<MXVQueryLog>('/mxv/queries', {
    method: 'POST',
    body: input,
    userId,
    base: OPERATIONS_API,
  });
  return data;
}

export async function listMXVRequests(subAccountNo?: string, userId?: string): Promise<MXVRequest[]> {
  const suffix = subAccountNo ? `/mxv/requests?sub_account_no=${encodeURIComponent(subAccountNo)}` : '/mxv/requests';
  const { data } = await usersFetch<MXVRequest[]>(suffix, { userId, base: OPERATIONS_API });
  // Server gửi `data: null` khi danh sách rỗng (nil slice) — luôn trả mảng.
  return data ?? [];
}

export interface CreateMXVRequestInput {
  request_code: string;
  sub_account_no: string;
  account_number?: string;
  quantity_amount: string;
  description?: string;
  created_by?: string;
}

export async function createMXVRequest(input: CreateMXVRequestInput, userId?: string): Promise<MXVRequest> {
  const { data } = await usersFetch<MXVRequest>('/mxv/requests', {
    method: 'POST',
    body: input,
    userId,
    base: OPERATIONS_API,
  });
  return data;
}

export async function listReconciliationResults(
  params: { recon_type?: ReconType; sub_account_no?: string } = {},
  userId?: string,
): Promise<ReconciliationResult[]> {
  const qs = new URLSearchParams();
  if (params.recon_type) qs.set('recon_type', params.recon_type);
  if (params.sub_account_no) qs.set('sub_account_no', params.sub_account_no);
  const suffix = qs.toString() ? `/reconciliation?${qs.toString()}` : '/reconciliation';
  const { data } = await usersFetch<ReconciliationResult[]>(suffix, { userId, base: OPERATIONS_API });
  // Server gửi `data: null` khi danh sách rỗng (nil slice) — luôn trả mảng.
  return data ?? [];
}

export interface SaveReconciliationResultInput {
  batch_date: string; // YYYY-MM-DD
  recon_type: ReconType;
  sub_account_no?: string;
  fcom_value: string;
  mxv_value: string;
  difference: string;
  status: ReconStatus;
}

export async function saveReconciliationResult(
  input: SaveReconciliationResultInput,
  userId?: string,
): Promise<ReconciliationResult> {
  const { data } = await usersFetch<ReconciliationResult>('/reconciliation', {
    method: 'POST',
    body: input,
    userId,
    base: OPERATIONS_API,
  });
  return data;
}

