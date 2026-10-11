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

/** Mã lỗi client cho history vắng (server 404): caller fallback mock, KHÔNG
 *  coi là lỗi auth hay lỗi mạng. */
export const HISTORY_UNAVAILABLE = 'HISTORY_UNAVAILABLE';

/** Nến endpoint `GET /market/history` (07-24): time số nguyên giây, giá/volume
 *  chuỗi decimal ở wire — `Number()` tại BIÊN này (hiển thị chart, không vào
 *  money path nào của server). */
export interface MarketCandleDTO {
  time: number;
  open: string;
  high: string;
  low: string;
  close: string;
  volume: string;
}

export interface HistoryCandle {
  time: number;
  open: number;
  high: number;
  low: number;
  close: number;
  volume: number;
}

/** Nến lịch sử một mã theo resolution. Server 404 (pg không nến) ⇒ throw
 *  HISTORY_UNAVAILABLE để caller fallback mock; 401 ⇒ throw auth (login lại,
 *  không giấu bằng mock); lỗi khác ⇒ throw nguyên.
 *  07-34: `opts.to` (unix giây) neo cửa sổ kết thúc — client phân trang
 *  lịch sử bằng to-cursor (SACT lờ `from`, không gửi). */
export async function getHistory(
  symbol: string,
  resolution: string,
  limit?: number,
  opts?: { to?: number }
): Promise<HistoryCandle[]> {
  const params = new URLSearchParams({ symbol, resolution });
  if (limit !== undefined) params.set('limit', String(limit));
  if (opts?.to !== undefined) params.set('to', String(opts.to));
  let dtos: MarketCandleDTO[];
  try {
    dtos = await marketFetch<MarketCandleDTO[]>(`/history?${params.toString()}`);
  } catch (e) {
    if (e instanceof AuthApiError && e.httpStatus === 404) {
      throw new AuthApiError(HISTORY_UNAVAILABLE, 'Nguồn này không có nến lịch sử', 404, '');
    }
    throw e;
  }
  return dtos.map((d) => ({
    time: d.time,
    open: Number(d.open),
    high: Number(d.high),
    low: Number(d.low),
    close: Number(d.close),
    volume: Number(d.volume),
  }));
}

/** Mã lỗi client cho depth vắng (server 404: chưa có WS data cho mã — plan
 *  07-27 AC-2): caller fallback quote/mock, KHÔNG coi là lỗi auth hay mạng. */
export const DEPTH_UNAVAILABLE = 'DEPTH_UNAVAILABLE';

/** Một mức depth ở wire: chuỗi decimal (không số JSON thô). */
export interface DepthLevelDTO {
  price: string;
  size: string;
}

/** DTO của `GET /market/depth` (07-27) — khớp marketDepthDTO. */
export interface MarketDepthDTO {
  symbol: string;
  bids: DepthLevelDTO[];
  asks: DepthLevelDTO[];
  spread?: string;
  mid?: string;
}

/** Depth đã ở biên client (Number() tại biên, như HistoryCandle). */
export interface DepthSideLevel {
  price: number;
  size: number;
}

export interface DepthBookView {
  symbol: string;
  bids: DepthSideLevel[];
  asks: DepthSideLevel[];
  spread?: number;
  mid?: number;
}

/** Sổ depth đa-level một mã. Server 404 (chưa có WS data) ⇒ throw
 *  DEPTH_UNAVAILABLE để caller fallback; 401 ⇒ throw nguyên (không giấu sai
 *  auth); lỗi khác ⇒ throw nguyên. */
export async function getDepth(symbol: string, levels?: number): Promise<DepthBookView> {
  const params = new URLSearchParams({ symbol });
  if (levels !== undefined) params.set('levels', String(levels));
  let dto: MarketDepthDTO;
  try {
    dto = await marketFetch<MarketDepthDTO>(`/depth?${params.toString()}`);
  } catch (e) {
    if (e instanceof AuthApiError && e.httpStatus === 404) {
      throw new AuthApiError(DEPTH_UNAVAILABLE, 'Mã này chưa có dữ liệu depth', 404, '');
    }
    throw e;
  }
  const side = (rows: DepthLevelDTO[]): DepthSideLevel[] =>
    rows.map((r) => ({ price: Number(r.price), size: Number(r.size) }));
  return {
    symbol: dto.symbol,
    bids: side(dto.bids),
    asks: side(dto.asks),
    spread: dto.spread !== undefined ? Number(dto.spread) : undefined,
    mid: dto.mid !== undefined ? Number(dto.mid) : undefined,
  };
}

/** Mã lỗi client cho tape vắng (server 404: mã lạ hoặc chưa có tick — plan
 *  07-28 AC-1): caller hiện tape rỗng, KHÔNG coi là lỗi auth hay mạng. */
export const TAPE_UNAVAILABLE = 'TAPE_UNAVAILABLE';

/** Một dòng tape ở wire: khớp marketTradeTickDTO (tiền chuỗi decimal). */
export interface TradeTickDTO {
  time: number;
  price: string;
  change: string;
  size: string;
  side: 'up' | 'down' | 'flat';
}

/** Tick tape đã ở biên client (Number() tại biên, như HistoryCandle). */
export interface TradeTickView {
  time: number;
  price: number;
  change: number;
  size: number;
  side: 'up' | 'down' | 'flat';
}

/** Tape khớp lệnh một mã, mới nhất trước. Server 404 ⇒ throw
 *  TAPE_UNAVAILABLE để caller hiện rỗng; 401 ⇒ throw nguyên (không giấu sai
 *  auth); lỗi khác ⇒ throw nguyên. */
export async function getTranslog(code: string, limit?: number): Promise<TradeTickView[]> {
  const params = new URLSearchParams({ code });
  if (limit !== undefined) params.set('limit', String(limit));
  let dtos: TradeTickDTO[];
  try {
    dtos = await marketFetch<TradeTickDTO[]>(`/translog?${params.toString()}`);
  } catch (e) {
    if (e instanceof AuthApiError && e.httpStatus === 404) {
      throw new AuthApiError(TAPE_UNAVAILABLE, 'Mã này chưa có dữ liệu tape', 404, '');
    }
    throw e;
  }
  return dtos.map((d) => ({
    time: d.time,
    price: Number(d.price),
    change: Number(d.change),
    size: Number(d.size),
    side: d.side,
  }));
}
