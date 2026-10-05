/**
 * 07-13 — Client REST giá thị trường phía nhà đầu tư.
 *
 * Tái dùng `AuthEnvelope`/`AuthApiError` của `./authApi` (cùng envelope §1.3)
 * và Bearer token của phiên investor (`getStoredTradingToken` từ
 * `./tradingAuth` — KHÔNG dùng token Backoffice). Không viết fetch/envelope mới.
 *
 * Endpoint thuộc 07-13: GET `/api/v1/trading/market/quotes[/{code}]`
 * → 200 `data` là DTO giá với mọi trường tiền/giá ở dạng **chuỗi decimal**.
 * KHÔNG `Number()` ở đây — để component quyết định hiển thị (tránh tái tạo
 * lỗi float của 09-24-FIX: số JSON thô vào ô tiền).
 */

import { AuthEnvelope, AuthApiError } from './authApi';
import { getStoredTradingToken } from './tradingAuth';

export const MARKET_API = '/api/v1/trading/market';

/** MarketQuote khớp `marketQuoteDTO` (`internal/delivery/http/market_handler.go`).
 *  Mọi trường giá là chuỗi decimal — client hiển thị trực tiếp, không parse. */
export interface MarketQuote {
  contract_code: string;
  last_price: string;
  bid_price: string;
  ask_price: string;
  volume: string;
  ceiling_price: string;
  floor_price: string;
  reference_price: string;
  settlement_price: string;
  updated_at: string;
}

function authHeaders(): Record<string, string> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  const token = getStoredTradingToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  return headers;
}

async function marketFetch<T>(path: string): Promise<T> {
  let response: Response;
  try {
    response = await fetch(`${MARKET_API}${path}`, {
      headers: authHeaders(),
      cache: 'no-store',
    });
  } catch {
    throw new AuthApiError('NETWORK', 'Không kết nối được máy chủ API (dev: backend có chạy ở :8080 chưa?)', 0, '');
  }

  let env: AuthEnvelope<T>;
  try {
    env = (await response.json()) as AuthEnvelope<T>;
  } catch {
    throw new AuthApiError('MALFORMED', 'Phản hồi không phải JSON hợp lệ', response.status, '');
  }

  if (!response.ok || env.code !== 'SUCCESS') {
    throw new AuthApiError(env.code || 'UNKNOWN', env.message || 'Không rõ nguyên do', response.status, env.trace_id);
  }
  return env.data;
}

/** Giá mọi hợp đồng đang có dòng giá (mảng, có thể rỗng — không bao giờ null). */
export function listQuotes(): Promise<MarketQuote[]> {
  return marketFetch<MarketQuote[]>('/quotes');
}

/** Giá một hợp đồng. Mã chưa có dòng giá ⇒ server 404 ⇒ throw (không trả giá 0). */
export function getQuote(code: string): Promise<MarketQuote> {
  return marketFetch<MarketQuote>(`/quotes/${encodeURIComponent(code)}`);
}
