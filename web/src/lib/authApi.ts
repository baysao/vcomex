/**
 * 09-19 — Client REST đăng nhập Backoffice (EPC-06).
 *
 * Cùng kiến trúc `usersApi.ts`/`loanApi.ts`: MỘT client duy nhất bóc envelope
 * §1.3 (`code/message/data/meta/timestamp/trace_id`), để một lần đổi tên
 * khoá chỉ sửa một chỗ.
 *
 * Endpoint thuộc 09-18: POST `/api/v1/backoffice/auth/login`
 * → 200 `data: {user, token, expires_at}`.
 *
 * KHÔNG `Number()`/`parseFloat()` lên field nào của API. KHÔNG lưu password
 * ở bất kỳ đâu ngoài ô input của form login.
 */

export const AUTH_API = '/api/v1/backoffice/auth';

// ── Envelope (fcom-api-endpoints-v2.md §1.3) ──────────────────────────────────

export interface AuthMeta {
  page: number;
  limit: number;
  total_records: number;
  total_pages: number;
}

export interface AuthEnvelope<T> {
  code: string;
  message: string;
  data: T;
  meta?: AuthMeta;
  timestamp: string;
  trace_id: string;
}

/** AuthApiError giữ cả mã lỗi và thông điệp server để màn hình hiện đúng
 *  nguyên lý do (Rule #5) thay vì một thông báo chung chung. */
export class AuthApiError extends Error {
  readonly code: string;
  readonly httpStatus: number;
  readonly traceId: string;

  constructor(code: string, message: string, httpStatus: number, traceId: string) {
    super(message);
    this.name = 'AuthApiError';
    this.code = code;
    this.httpStatus = httpStatus;
    this.traceId = traceId;
  }
}

// ── DTO (khớp `internal/delivery/http/auth_handler.go`) ───────────────────────

export interface AuthUser {
  id: string;
  username: string;
  full_name: string;
  email: string;
  phone: string;
  role: string;
  status: string;
  staff_code?: string;
  account_code?: string;
  department?: string;
  cccd?: string;
  last_login_at?: string;
  failed_login_count: number;
  creator_id: string;
  created_at: string;
  updated_at: string;
}

export interface LoginResult {
  user: AuthUser;
  token: string;
  expires_at: string;
}

// ── Session storage ───────────────────────────────────────────────────────────

const SESSION_KEY = 'fcom_backoffice_session';

export interface BackofficeSession {
  user: AuthUser;
  token: string;
  expiresAt: string;
}

/** Đọc session đã lưu. Hết hạn theo `expires_at` ⇒ coi như chưa đăng nhập.
 *  Bọc try/catch vì SSR và storage có thể không khả dụng. */
export function getStoredSession(): BackofficeSession | null {
  try {
    const raw = localStorage.getItem(SESSION_KEY);
    if (!raw) return null;
    const session = JSON.parse(raw) as BackofficeSession;
    if (!session?.token || !session?.user?.id) return null;
    if (session.expiresAt && Number.isNaN(Date.parse(session.expiresAt))) return null;
    if (session.expiresAt && Date.parse(session.expiresAt) <= Date.now()) return null;
    return session;
  } catch {
    return null;
  }
}

/** Đọc token cho API client (`usersApi`/`groupsApi`). Hết hạn ⇒ null để
 *  caller rớt về 401 tự nhiên thay vì gửi token chết. */
export function getStoredToken(): string | null {
  return getStoredSession()?.token ?? null;
}

export function storeSession(session: BackofficeSession): void {
  try {
    localStorage.setItem(SESSION_KEY, JSON.stringify(session));
  } catch {
    /* storage đầy/khóa — session vẫn sống trong memory của provider */
  }
}

export function clearSession(): void {
  try {
    localStorage.removeItem(SESSION_KEY);
  } catch {
    /* bỏ qua */
  }
}

// ── API funcs ─────────────────────────────────────────────────────────────────

export async function login(username: string, password: string): Promise<LoginResult> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };

  let response: Response;
  try {
    response = await fetch(`${AUTH_API}/login`, {
      method: 'POST',
      headers,
      body: JSON.stringify({ username, password }),
      cache: 'no-store',
    });
  } catch {
    throw new AuthApiError('NETWORK', 'Không kết nối được máy chủ API (dev: có chạy `go run ./cmd/server` chưa?)', 0, '');
  }

  let env: AuthEnvelope<LoginResult>;
  try {
    env = (await response.json()) as AuthEnvelope<LoginResult>;
  } catch {
    throw new AuthApiError('MALFORMED', 'Phản hồi không phải JSON hợp lệ', response.status, '');
  }

  if (!response.ok || env.code !== 'SUCCESS') {
    throw new AuthApiError(env.code || 'UNKNOWN', env.message || 'Không rõ nguyên do', response.status, env.trace_id);
  }
  return env.data;
}

/** Logout: thu hồi token phía server TRƯỚC, rồi xóa session local.
 *  Lỗi mạng/server không chặn logout client — phiên local luôn được xóa
 *  (ghi warning để debug), vì giữ user kẹt ở trạng thái đăng nhập tệ hơn
 *  một token đã revoke sót lại tới hết hạn. 09-20. */
export async function logout(): Promise<void> {
  const token = getStoredToken();
  if (token) {
    try {
      const response = await fetch(`${AUTH_API}/logout`, {
        method: 'POST',
        headers: { 'Authorization': `Bearer ${token}` },
        cache: 'no-store',
      });
      if (!response.ok) {
        // eslint-disable-next-line no-console
        console.warn(`[authApi] server logout failed: HTTP ${response.status} — clearing local session anyway`);
      }
    } catch {
      // eslint-disable-next-line no-console
      console.warn('[authApi] server logout unreachable — clearing local session anyway');
    }
  }
  clearSession();
}
