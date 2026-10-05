/**
 * 09-28 Task 2 — Client REST cho màn RBAC & Audit Trail (security).
 *
 * Tái dùng `usersFetch`/`UsersApiError`/`errText` của `usersApi.ts` và
 * `TABULAR` của `cashApi.ts` — KHÔNG viết fetch/envelope mới, đúng như
 * `adminApi.ts` (09-25) và `riskApi.ts` (09-26).
 *
 * KHÔNG có trường tiền nào ở endpoint này ⇒ không cần `fmtMoney`.
 */

import { usersFetch, UsersApiError } from './usersApi';
import { TABULAR, errText } from './cashApi';

export const SECURITY_API = '/api/v1/backoffice/security';

export { UsersApiError };
export { UsersApiError as SecurityApiError };
export { TABULAR, errText };

/** Một dòng audit — khớp `auditEntry` của `security_handler.go`. */
export interface AuditEntry {
  log_id: number;
  audit_uuid: string;
  /** Tên đăng nhập, hoặc chính id người dùng khi không đọc được (SoD). */
  actor: string;
  role: string;
  client_ip: string;
  operation: string;
  resource: string;
  resource_id: string;
  /** `YYYY-MM-DD HH:mm:ss` UTC — chuỗi, không phải Date. */
  timestamp: string;
  /** Suy ra từ `before_state.severity`; bản ghi thường là `INFO`. */
  severity: string;
  current_hash: string;
  prev_hash: string;
  worm_status: string;
}

/**
 * Kết quả xác thực chuỗi băm.
 *
 * `verified` là kết quả TÍNH ở server từ `HashChainService.VerifyFullChain` trên
 * dữ liệu đọc từ PostgreSQL — không phải nhãn dán. Trước 09-28 màn hình hiện
 * huy hiệu xanh cứng bất kể dữ liệu là gì.
 */
export interface AuditChainStatus {
  verified: boolean;
  length: number;
  /** Chỉ số bản ghi hỏng, -1 nếu không hỏng. */
  broken_at: number;
  /** Hash đỉnh chuỗi, dùng đối chiếu với bản sao lưu. */
  head: string;
  reason?: string;
}

export interface AuditTrail {
  entries: AuditEntry[];
  chain: AuditChainStatus;
}

export async function listAuditTrail(limit?: number, userId?: string): Promise<AuditTrail> {
  const qs = limit ? `?limit=${encodeURIComponent(String(limit))}` : '';
  const { data } = await usersFetch<AuditTrail>(`/audit${qs}`, {
    userId,
    base: SECURITY_API,
  });
  // `entries` server luôn gửi `[]` (không null) — `?? []` chỉ để chịu được
  // server cũ hoặc proxy cắt bỏ field, không để thay thế việc sửa server.
  const t = data;
  return { entries: t?.entries ?? [], chain: t?.chain ?? { verified: false, length: 0, broken_at: -1, head: '' } };
}