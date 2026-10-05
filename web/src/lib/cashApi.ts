/**
 * 09-23 Task 3 — Client REST cho miền Tiền mặt (cash, EPC-06, HDSD 2.4).
 *
 * Tái dùng `usersFetch`/`UsersApiError`/`ApiMeta` của `usersApi.ts` (truyền
 * `base`) — KHÔNG viết fetch/envelope mới. Một pattern duy nhất cho phân hệ
 * backoffice (giống `customersApi.ts`, `groupsApi.ts`).
 *
 * Kỷ luật tiền (Rule #1, PROJECT.md):
 * - Mọi trường tiền là **string** 4 chữ số thập phân, giữ nguyên chuỗi.
 * - KHÔNG `Number(...)`, KHÔNG `parseFloat(...)` lên trường tiền.
 * - Hiển thị qua `fmtMoney` (chuỗi → chuỗi) + `TABULAR`.
 */

import { usersFetch, UsersApiError, type ApiMeta } from './usersApi';

import type { CSSProperties } from 'react';

export const CASH_API = '/api/v1/backoffice/cash';

// Re-export để các màn bắt lỗi bằng một class duy nhất, nhất quán với users/groups.
export { UsersApiError };
export { UsersApiError as CashApiError };
export type { ApiMeta };

// ── DTO (khớp route contract 09-23 Task 2, envelope §1.3) ─────────────────────

export type CashTxnStatus = 'PENDING' | 'PENDING_APPROVAL' | 'APPROVED' | 'COMPLETED' | 'REJECTED';

export interface CashTransaction {
  trans_id: string;
  sub_account_no: string;
  trans_code: string;
  amount: string;
  status: CashTxnStatus;
  maker_id: string;
  checker_id?: string;
  reject_reason?: string;
  description?: string;
  created_at: string;
  updated_at: string;
}

export interface CashBalance {
  sub_account_no: string;
  tvkd_balance: string;
  mxv_balance: string;
  usable_balance_tvkd: string;
  usable_balance_mxv: string;
  updated_at: string;
}

export interface PositionCost {
  sub_account_no: string;
  contract_code: string;
  long_qty: string;
  avg_long_cost: string;
  short_qty: string;
  avg_short_cost: string;
  updated_at: string;
}

// ── Hiển thị tiền: chuỗi → chuỗi, KHÔNG qua number ────────────────────────────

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

/** TABULAR — mọi ô tiền phải có khoe `tabular-nums` để chữ số thẳng hàng. */
export const TABULAR: CSSProperties = { fontVariantNumeric: 'tabular-nums' };

/**
 * Chuẩn hoá chuỗi tiền người dùng nhập thành 4 chữ số thập phân, bằng thao
 * tác chuỗi. Ném `Error` khi không phải số thập phân hợp lệ. KHÔNG float.
 */
export function toMoney4(input: string): string {
  const s = input.trim().replace(/,/g, '.');
  const m = /^(\d+)(?:\.(\d{1,4}))?$/.exec(s);
  if (!m) throw new Error('Số tiền không hợp lệ (chỉ gồm chữ số, tối đa 4 chữ số thập phân)');
  const frac = (m[2] ?? '').padEnd(4, '0');
  return `${m[1]}.${frac}`;
}

export function errText(err: unknown): string {
  if (err instanceof UsersApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}

// ── API funcs (5 nhóm route 09-23 Task 2) ─────────────────────────────────────

export interface ListTxnsParams {
  sub_account_no?: string;
  trans_code?: string;
  status?: string;
  limit?: number;
  offset?: number;
}

export async function listTransactions(
  params: ListTxnsParams,
  userId?: string,
): Promise<{ transactions: CashTransaction[]; meta?: ApiMeta }> {
  const qs = new URLSearchParams();
  if (params.sub_account_no) qs.set('sub_account_no', params.sub_account_no);
  if (params.trans_code) qs.set('trans_code', params.trans_code);
  if (params.status) qs.set('status', params.status);
  qs.set('limit', String(params.limit ?? 50));
  qs.set('offset', String(params.offset ?? 0));
  const { data, meta } = await usersFetch<CashTransaction[]>(`/transactions?${qs.toString()}`, {
    userId,
    base: CASH_API,
  });
  return { transactions: data, meta };
}

export interface CreateTxnInput {
  sub_account_no: string;
  trans_code: string;
  amount: string;
  description?: string;
}

export async function createTransaction(input: CreateTxnInput, userId?: string): Promise<CashTransaction> {
  const { data } = await usersFetch<CashTransaction>('/transactions', {
    method: 'POST',
    body: input,
    userId,
    base: CASH_API,
  });
  return data;
}

export async function getTransaction(transId: string, userId?: string): Promise<CashTransaction> {
  const { data } = await usersFetch<CashTransaction>(`/transactions/${encodeURIComponent(transId)}`, {
    userId,
    base: CASH_API,
  });
  return data;
}

export interface UpdateTxnStatusInput {
  status: string;
  checker_id?: string;
  reject_reason?: string;
}

export async function updateTransactionStatus(
  transId: string,
  input: UpdateTxnStatusInput,
  userId?: string,
): Promise<CashTransaction> {
  const { data } = await usersFetch<CashTransaction>(`/transactions/${encodeURIComponent(transId)}/status`, {
    method: 'PUT',
    body: input,
    userId,
    base: CASH_API,
  });
  return data;
}

export async function getBalance(subAccountNo: string, userId?: string): Promise<CashBalance> {
  const { data } = await usersFetch<CashBalance>(`/balances/${encodeURIComponent(subAccountNo)}`, {
    userId,
    base: CASH_API,
  });
  return data;
}

export async function getPositionCost(
  subAccountNo: string,
  contractCode: string,
  userId?: string,
): Promise<PositionCost> {
  const { data } = await usersFetch<PositionCost>(
    `/position-cost/${encodeURIComponent(subAccountNo)}/${encodeURIComponent(contractCode)}`,
    { userId, base: CASH_API },
  );
  return data;
}

export interface UpdatePositionCostInput {
  long_qty?: string;
  avg_long_cost?: string;
  short_qty?: string;
  avg_short_cost?: string;
}

export async function updatePositionCost(
  subAccountNo: string,
  contractCode: string,
  input: UpdatePositionCostInput,
  userId?: string,
): Promise<PositionCost> {
  const { data } = await usersFetch<PositionCost>(
    `/position-cost/${encodeURIComponent(subAccountNo)}/${encodeURIComponent(contractCode)}`,
    { method: 'PUT', body: input, userId, base: CASH_API },
  );
  return data;
}
