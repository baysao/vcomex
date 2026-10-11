/**
 * 07-14 — Client REST đăng nhập nhà đầu tư (khách hàng).
 *
 * Tái dùng `AuthEnvelope`/`AuthApiError` của `./authApi` — cùng envelope §1.3,
 * cùng cách bóc lỗi server. Không viết fetch/envelope mới.
 *
 * Endpoint thuộc 07-14: POST `/api/v1/trading/auth/login`
 * → 200 `data: {user, token, expires_at}`.
 *
 * Phiên investor lưu RIÊNG khoá với Backoffice (`fcom_backoffice_session`):
 * hai quần thể khác nhau, không được đọc lẫn token của nhau.
 *
 * KHÔNG `Number()`/`parseFloat()` lên field nào của API. KHÔNG lưu password
 * ở bất kỳ đâu ngoài ô input của form login.
 *
 * Giới hạn nói rõ: investor CHƯA có endpoint logout phía server (không có
 * bảng `revoked_tokens` cho token "INVESTOR"), nên `logout()` chỉ xoá phiên
 * local. Token investor hết hiệu lực theo `expires_at`, không thu hồi sớm được.
 */

import { AuthEnvelope, AuthApiError } from './authApi';

export const TRADING_AUTH_API = '/api/v1/trading/auth';

/** InvestorUser khớp `entity.User` (`internal/domain/entity/user.go`).
 *  `password_hash` và `two_factor_secret` có `json:"-"` ở server nên
 *  KHÔNG BAO GIỜ xuất hiện ở đây — test server đã khẳng định. */
export interface InvestorUser {
  user_id: number;
  username: string;
  email: string;
  phone_number: string;
  status: string;
  failed_login_count: number;
  is_two_factor_enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface InvestorLoginResult {
  user: InvestorUser;
  token: string;
  expires_at: string;
}

// ── Session storage ───────────────────────────────────────────────────────────

const SESSION_KEY = 'fcom_trading_session';

export interface TradingSession {
  user: InvestorUser;
  token: string;
  expiresAt: string;
}

/** Đọc session đã lưu. Hết hạn theo `expires_at` ⇒ coi như chưa đăng nhập.
 *  Bọc try/catch vì SSR và storage có thể không khả dụng. */
export function getStoredTradingSession(): TradingSession | null {
  try {
    const raw = localStorage.getItem(SESSION_KEY);
    if (!raw) return null;
    const session = JSON.parse(raw) as TradingSession;
    if (!session?.token || !session?.user?.username) return null;
    if (session.expiresAt && Number.isNaN(Date.parse(session.expiresAt))) return null;
    if (session.expiresAt && Date.parse(session.expiresAt) <= Date.now()) return null;
    return session;
  } catch {
    return null;
  }
}

/** Đọc token cho API client sau này (07-15/07-16). Hết hạn ⇒ null. */
export function getStoredTradingToken(): string | null {
  return getStoredTradingSession()?.token ?? null;
}

export function storeTradingSession(session: TradingSession): void {
  try {
    localStorage.setItem(SESSION_KEY, JSON.stringify(session));
  } catch {
    /* storage đầy/khóa — session vẫn sống trong memory của provider */
  }
}

export function clearTradingSession(): void {
  try {
    localStorage.removeItem(SESSION_KEY);
  } catch {
    /* bỏ qua */
  }
}

// ── API funcs ─────────────────────────────────────────────────────────────────

export async function investorLogin(username: string, password: string): Promise<InvestorLoginResult> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };

  let response: Response;
  try {
    response = await fetch(`${TRADING_AUTH_API}/login`, {
      method: 'POST',
      headers,
      body: JSON.stringify({ username, password }),
      cache: 'no-store',
    });
  } catch {
    throw new AuthApiError('NETWORK', 'Không kết nối được máy chủ API (dev: backend có chạy ở :8080 chưa?)', 0, '');
  }

  let env: AuthEnvelope<InvestorLoginResult>;
  try {
    env = (await response.json()) as AuthEnvelope<InvestorLoginResult>;
  } catch {
    throw new AuthApiError('MALFORMED', 'Phản hồi không phải JSON hợp lệ', response.status, '');
  }

  if (!response.ok || env.code !== 'SUCCESS') {
    throw new AuthApiError(env.code || 'UNKNOWN', env.message || 'Không rõ nguyên do', response.status, env.trace_id);
  }
  return env.data;
}

/** Logout investor: CHỈ xoá phiên local — không có endpoint thu hồi token phía
 *  server cho token "INVESTOR" (xem ghi chú đầu file). Token tự hết hạn theo
 *  `expires_at`. */
export async function investorLogout(): Promise<void> {
  clearTradingSession();
}

/** 07-36 — Đặt lệnh thật qua SACT Gateway (LIMIT/MARKET, DAY).
 *  POST `/api/v1/trading/sact/orders` → 200 `data: {order_id, status, ...}`.
 *  Dùng token INVESTOR đã lưu (từ login FCom hoặc login-sact) — KHÔNG kho mới.
 *  Giá là chuỗi decimal (limit_price), KHÔNG `Number()` ở lib. */
export interface SACTOrderRequest {
  sub_account_no: string;
  symbol: string;
  side: 'BUY' | 'SELL';
  type: 'LIMIT' | 'MARKET';
  qty: number;
  limit_price?: string;
  time_in_force?: string;
}

export interface SACTOrderResult {
  order_id: string;
  status: string;
  side: string;
  quantity: number;
  price: string;
}

export async function placeSactOrder(req: SACTOrderRequest): Promise<SACTOrderResult> {
  const token = getStoredTradingToken();
  if (!token) {
    throw new AuthApiError('NO_SESSION', 'Chưa đăng nhập — hãy đăng nhập (FCom hoặc SACT) trước khi đặt lệnh', 401, '');
  }
  let response: Response;
  try {
    response = await fetch('/api/v1/trading/sact/orders', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ time_in_force: 'DAY', ...req }),
      cache: 'no-store',
    });
  } catch {
    throw new AuthApiError('NETWORK', 'Không kết nối được máy chủ API (dev: backend có chạy ở :8080 chưa?)', 0, '');
  }

  let env: AuthEnvelope<SACTOrderResult>;
  try {
    env = (await response.json()) as AuthEnvelope<SACTOrderResult>;
  } catch {
    throw new AuthApiError('MALFORMED', 'Phản hồi không phải JSON hợp lệ', response.status, '');
  }

  if (!response.ok || env.code !== 'SUCCESS') {
    throw new AuthApiError(env.code || 'UNKNOWN', env.message || 'Không rõ nguyên do', response.status, env.trace_id);
  }
  return env.data;
}
/** 07-35 — "Login as SACT": verify credential SACT live ở server rồi nhận
 *  phiên INVESTOR như login FCom (cùng envelope, cùng kho session — downstream
 *  không phân biệt hai mode). Password SACT chỉ đi một chiều trong body POST,
 *  không lưu ở đâu. */
export async function sactLogin(username: string, password: string): Promise<InvestorLoginResult> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };

  let response: Response;
  try {
    response = await fetch(`${TRADING_AUTH_API}/login-sact`, {
      method: 'POST',
      headers,
      body: JSON.stringify({ username, password }),
      cache: 'no-store',
    });
  } catch {
    throw new AuthApiError('NETWORK', 'Không kết nối được máy chủ API (dev: backend có chạy ở :8080 chưa?)', 0, '');
  }

  let env: AuthEnvelope<InvestorLoginResult>;
  try {
    env = (await response.json()) as AuthEnvelope<InvestorLoginResult>;
  } catch {
    throw new AuthApiError('MALFORMED', 'Phản hồi không phải JSON hợp lệ', response.status, '');
  }

  if (!response.ok || env.code !== 'SUCCESS') {
    throw new AuthApiError(env.code || 'UNKNOWN', env.message || 'Không rõ nguyên do', response.status, env.trace_id);
  }
  return env.data;
}
