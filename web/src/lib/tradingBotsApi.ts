/**
 * 16-21 — client API trading-bots paper.
 *
 * Tái dùng `AuthEnvelope`/`AuthApiError` + Bearer investor của `getStoredTradingToken`
 * (mẫu `copyApi.ts`). Tiền là **string** từ server — không Number(), không parse.
 *
 * Backend shapes (đọc `trading_bot_handler.go`, không đoán):
 * - POST /bots ← {sub_account_no, type, symbol, direction, leverage_x, params, capital, call_pin} → 201
 * - GET /bots?sub_account_no= → [bot]
 * - GET /bots/{id}?sub_account_no= → bot
 * - POST /bots/{id}/start ← {sub_account_no, call_pin, entry_price?}
 * - POST /bots/{id}/pause|resume|stop ← {sub_account_no, call_pin}
 * - GET /bots/{id}/fills?sub_account_no= → [fill]
 * - POST /bots/{id}/fills ← {sub_account_no, call_pin, side, code, price, qty}
 */

import { AuthEnvelope, AuthApiError } from './authApi';
import { getStoredTradingToken } from './tradingAuth';

const BOTS_BASE = '/api/v1/trading/trading-bots';

export interface TradingBot {
  id: string;
  owner_sub_no: string;
  type: string;
  symbol: string;
  direction: string;
  leverage_x: number;
  params: unknown;
  capital: string;
  status: 'DRAFT' | 'RUNNING' | 'PAUSED' | 'STOPPED';
  paper: boolean;
  version: number;
}

export interface TradingBotFill {
  id: number;
  instance_id: string;
  code: string;
  side: string;
  price: string;
  qty: string;
  fee: string;
  simulated: boolean;
}

export interface CreateBotInput {
  sub_account_no: string;
  type: string;
  symbol: string;
  direction: string;
  leverage_x: number;
  params: unknown;
  capital: string;
  call_pin: string;
}

async function botsFetch<T>(path: string, init?: { method?: string; body?: unknown }): Promise<T> {
  const token = getStoredTradingToken();
  if (!token) {
    throw new AuthApiError('UNAUTHORIZED', 'Chưa đăng nhập hoặc phiên đã hết hạn', 401, '');
  }
  let response: Response;
  try {
    response = await fetch(`${BOTS_BASE}${path}`, {
      method: init?.method ?? 'GET',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`,
      },
      body: init?.body !== undefined ? JSON.stringify(init.body) : undefined,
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
  if (!response.ok) {
    throw new AuthApiError(env.code ?? 'UNKNOWN', env.message ?? `Lỗi ${response.status}`, response.status, '');
  }
  return env.data as T;
}

export async function createBot(input: CreateBotInput): Promise<TradingBot> {
  return botsFetch<TradingBot>('', { method: 'POST', body: input });
}

export async function listBots(subNo: string): Promise<TradingBot[]> {
  return botsFetch<TradingBot[]>(`?sub_account_no=${encodeURIComponent(subNo)}`);
}

export async function botAction(id: string, action: 'start' | 'pause' | 'resume' | 'stop', subNo: string, entryPrice?: string): Promise<TradingBot> {
  return botsFetch<TradingBot>(`/${encodeURIComponent(id)}/${action}`, {
    method: 'POST',
    body: { sub_account_no: subNo, entry_price: entryPrice ?? '' },
  });
}

export async function listBotFills(id: string, subNo: string): Promise<TradingBotFill[]> {
  return botsFetch<TradingBotFill[]>(`/${encodeURIComponent(id)}/fills?sub_account_no=${encodeURIComponent(subNo)}`);
}
