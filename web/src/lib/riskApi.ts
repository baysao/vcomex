/**
 * 09-26 Task 2 — Client REST cho nhóm Ký quy (risk, EPC-06, HDSD 2.8).
 *
 * Tái dùng `usersFetch`/`UsersApiError` của `usersApi.ts` và `fmtMoney`/`TABULAR`
 * của `cashApi.ts` — KHÔNG viết fetch/envelope/format tiền mới, đúng như
 * `adminApi.ts` (09-25).
 *
 * Kỷ luật tiền (Rule #1, PROJECT.md):
 * - `af_ratio`, `tvkd_balance`, `mxv_balance`, `total_equity`, `required_margin`,
 *   `maintenance_margin` đều là **string** — giữ nguyên chuỗi.
 * - KHÔNG `Number(...)`, KHÔNG `parseFloat(...)` lên các trường này.
 * - Hiển thị qua `fmtMoney` + `TABULAR`.
 */

import { usersFetch, UsersApiError } from './usersApi';
import { fmtMoney, toMoney4, TABULAR, errText } from './cashApi';

export const RISK_API = '/api/v1/backoffice/risk';

export { UsersApiError };
export { UsersApiError as RiskApiError };
export { fmtMoney, toMoney4, TABULAR, errText };

// ── DTO (khớp entity `internal/domain/entity/risk.go` + route 09-26) ─────────

/** entity.AccountRiskLevel — khớp CHECK của `account_risk_status.status`. */
export type RiskLevel = 'SAFE' | 'WARNING' | 'CALL_MARGIN' | 'FORCE_CLOSE';

/** entity.ViolationType — khớp CHECK của `margin_violations.violation_type`. */
export type ViolationType =
  | 'MXV_CALL_MARGIN'
  | 'TVKD_CALL_MARGIN'
  | 'MXV_FORCE_CLOSE'
  | 'TVKD_FORCE_CLOSE';

/** entity.ViolationStatus — khớp CHECK của `margin_violations.status`. */
export type ViolationStatus = 'PENDING' | 'ACTION_TAKEN' | 'RESOLVED';

export interface AccountRiskStatus {
  id: string;
  sub_account_id: string;
  customer_id: string;
  /** Không có cột trong bảng — adapter JOIN `customers.full_name`. Có thể rỗng. */
  customer_name?: string;
  tvkd_balance: string;
  mxv_balance: string;
  total_equity: string;
  required_margin: string;
  maintenance_margin: string;
  /** Tỷ lệ AF, chuỗi 2 chữ số thập phân. TUYỆT ĐỐI không parse sang number. */
  af_ratio: string;
  status: RiskLevel;
  updated_at: string;
}

export interface MarginViolation {
  id: string;
  sub_account_id: string;
  customer_name?: string;
  violation_type: ViolationType;
  af_ratio_at_violation: string;
  status: ViolationStatus;
  action_taken?: string | null;
  action_by?: string | null;
  action_at?: string | null;
  detected_at: string;
}

export interface PendingOrderCancel {
  id: string;
  violation_id: string;
  order_id: string;
  contract_code: string;
  side: string;
  remaining_qty: string;
  status: string;
}

export interface PositionForceClose {
  id: string;
  violation_id: string;
  sub_account_id: string;
  contract_code: string;
  long_qty: string;
  short_qty: string;
  avg_cost: string;
  status: string;
}

// ── API ──────────────────────────────────────────────────────────────────────

export async function listAccountRiskStatus(
  riskLevel: string | undefined,
  userId?: string,
): Promise<AccountRiskStatus[]> {
  const qs = riskLevel ? `?risk_level=${encodeURIComponent(riskLevel)}` : '';
  const { data } = await usersFetch<AccountRiskStatus[]>(`/account-status${qs}`, {
    userId,
    base: RISK_API,
  });
  return data ?? [];
}

export async function getAccountRiskStatus(
  subAccountId: string,
  userId?: string,
): Promise<AccountRiskStatus> {
  const { data } = await usersFetch<AccountRiskStatus>(
    `/account-status/${encodeURIComponent(subAccountId)}`,
    { userId, base: RISK_API },
  );
  return data;
}

export async function listMarginViolations(
  filters: { violation_type?: string; status?: string } = {},
  userId?: string,
): Promise<MarginViolation[]> {
  const parts: string[] = [];
  if (filters.violation_type) parts.push(`violation_type=${encodeURIComponent(filters.violation_type)}`);
  if (filters.status) parts.push(`status=${encodeURIComponent(filters.status)}`);
  const qs = parts.length ? `?${parts.join('&')}` : '';
  const { data } = await usersFetch<MarginViolation[]>(`/margin-violations${qs}`, {
    userId,
    base: RISK_API,
  });
  return data ?? [];
}

export async function getMarginViolation(id: string, userId?: string): Promise<MarginViolation> {
  const { data } = await usersFetch<MarginViolation>(
    `/margin-violations/${encodeURIComponent(id)}`,
    { userId, base: RISK_API },
  );
  return data;
}

export interface CreateViolationInput {
  sub_account_id: string;
  violation_type: ViolationType;
  /** Chuỗi decimal — Rule #1. */
  af_ratio_at_violation: string;
}

export async function createMarginViolation(
  input: CreateViolationInput,
  userId?: string,
): Promise<MarginViolation> {
  const { data } = await usersFetch<MarginViolation>('/margin-violations', {
    method: 'POST',
    body: input,
    userId,
    base: RISK_API,
  });
  return data;
}

export async function listPendingCancels(
  violationId: string,
  userId?: string,
): Promise<PendingOrderCancel[]> {
  const { data } = await usersFetch<PendingOrderCancel[]>(
    `/violations/${encodeURIComponent(violationId)}/pending-cancels`,
    { userId, base: RISK_API },
  );
  return data ?? [];
}

export async function updateCancelStatus(
  violationId: string,
  cancelId: string,
  status: string,
  userId?: string,
): Promise<void> {
  await usersFetch(
    `/violations/${encodeURIComponent(violationId)}/pending-cancels/${encodeURIComponent(cancelId)}/status`,
    { method: 'PUT', body: { status }, userId, base: RISK_API },
  );
}

export async function listForceClosures(
  violationId: string,
  userId?: string,
): Promise<PositionForceClose[]> {
  const { data } = await usersFetch<PositionForceClose[]>(
    `/violations/${encodeURIComponent(violationId)}/force-closures`,
    { userId, base: RISK_API },
  );
  return data ?? [];
}

export async function updateClosureStatus(
  violationId: string,
  closureId: string,
  status: string,
  userId?: string,
): Promise<void> {
  await usersFetch(
    `/violations/${encodeURIComponent(violationId)}/force-closures/${encodeURIComponent(closureId)}/status`,
    { method: 'PUT', body: { status }, userId, base: RISK_API },
  );
}

/**
 * Hủy toàn bộ lệnh chờ của một vi phạm Call Margin.
 *
 * 09-26: đây là endpoint **ghi thật** — trước đây nút "Hủy lệnh chờ" chỉ cập
 * nhật state trong React, không gọi API, nên UI báo "đã thực thi" dù không có gì
 * được lưu. `order_ids` rỗng ⇒ service tự lấy lệnh chờ PENDING của vi phạm.
 */
export async function cancelPendingOrders(violationId: string, orderIds?: string[]): Promise<void> {
  await usersFetch(`/violations/${encodeURIComponent(violationId)}/cancel-orders`, {
    method: 'POST',
    body: { order_ids: orderIds ?? [] },
    base: RISK_API,
  });
}

/** Ép đóng vị thế của vi phạm Force Close. `reason` ghi vào vết kiểm toán. */
export async function forceClosePositions(violationId: string, reason: string): Promise<void> {
  await usersFetch(`/violations/${encodeURIComponent(violationId)}/force-close`, {
    method: 'POST',
    body: { reason },
    base: RISK_API,
  });
}

// ── Nhãn hiển thị ─────────────────────────────────────────────────────────────

export const RISK_LEVEL_LABEL: Record<RiskLevel, string> = {
  SAFE: 'An toàn',
  WARNING: 'Cảnh báo',
  CALL_MARGIN: 'Gọi ký quỹ',
  FORCE_CLOSE: 'Buộc đóng',
};

export const VIOLATION_TYPE_LABEL: Record<ViolationType, string> = {
  MXV_CALL_MARGIN: 'Gọi ký quỹ MXV',
  TVKD_CALL_MARGIN: 'Gọi ký quỹ TVKD',
  MXV_FORCE_CLOSE: 'Buộc đóng MXV',
  TVKD_FORCE_CLOSE: 'Buộc đóng TVKD',
};

export const VIOLATION_STATUS_LABEL: Record<ViolationStatus, string> = {
  PENDING: 'Chờ xử lý',
  ACTION_TAKEN: 'Đã xử lý',
  RESOLVED: 'Đã đóng',
};

/** Màu badge theo mức rủi ro — dùng chung bảng màu của phân hệ. */
export function riskBadgeColor(level: RiskLevel): string {
  switch (level) {
    case 'SAFE':
      return '#16a34a';
    case 'WARNING':
      return '#d97706';
    case 'CALL_MARGIN':
      return '#dc2626';
    default:
      return '#7f1d1d';
  }
}