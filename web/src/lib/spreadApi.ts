/**
 * 15-04 — client API spread (EPC-11).
 *
 * Tái dùng AuthEnvelope/AuthApiError của ./authApi + Bearer investor của
 * getStoredTradingToken (mẫu copyApi.ts 16-06). Tiền/ratio giữ string —
 * KHÔNG Number()/parseFloat (Rule #1).
 */

import { AuthEnvelope, AuthApiError } from './authApi';
import { getStoredTradingToken } from './tradingAuth';

const SPREAD_BASE = '/api/v1/trading/spread';

export interface SpreadPair {
  pair_id: string;
  leg_a_contract: string;
  leg_b_contract: string;
  correlation_ratio: string;
  offset_method: string;
  status: string;
  maker_id: string;
  checker_id: string;
  version_id: number;
}

async function spreadFetch<T>(path: string, init?: { method?: string; body?: unknown }): Promise<T> {
  const token = getStoredTradingToken();
  if (!token) {
    throw new AuthApiError('UNAUTHORIZED', 'Chưa đăng nhập hoặc phiên đã hết hạn', 401, '');
  }
  let response: Response;
  try {
    response = await fetch(`${SPREAD_BASE}${path}`, {
      method: init?.method ?? 'GET',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: init?.body !== undefined ? JSON.stringify(init.body) : undefined,
      cache: 'no-store',
    });
  } catch {
    throw new AuthApiError('NETWORK', 'Không kết nối được máy chủ API (dev: backend :8080?)', 0, '');
  }
  let env: AuthEnvelope<T>;
  try {
    env = (await response.json()) as AuthEnvelope<T>;
  } catch {
    throw new AuthApiError('MALFORMED', 'Phản hồi không phải JSON hợp lệ', response.status, '');
  }
  if (!response.ok || env.code !== 'SUCCESS') {
    throw new AuthApiError(env.code || 'UNKNOWN', env.message || 'Không rõ nguyên nhân', response.status, env.trace_id);
  }
  return env.data;
}

export async function listPairs(): Promise<SpreadPair[]> {
  const data = await spreadFetch<{ pairs: SpreadPair[] }>('/pairs');
  return data?.pairs ?? [];
}

export async function offsetPreview(pairId: string, imA: string, imB: string): Promise<{ required_margin: string }> {
  return spreadFetch<{ required_margin: string }>('/offset', {
    method: 'POST',
    body: { pair_id: pairId, im_a: imA, im_b: imB },
  });
}

export async function submitPair(input: {
  pair_id: string; leg_a_contract: string; leg_b_contract: string;
  correlation_ratio: string; offset_method: string; sub_account_no: string;
}): Promise<SpreadPair> {
  return spreadFetch<SpreadPair>('/pairs', { method: 'POST', body: input });
}

export async function approvePair(pairId: string, subAccountNo: string): Promise<SpreadPair> {
  return spreadFetch<SpreadPair>('/pairs/approve', { method: 'POST', body: { pair_id: pairId, sub_account_no: subAccountNo } });
}

export interface SpreadOrderResult { group_id: string; status: string; leg_a_order_id: number; leg_b_order_id: number; }

export async function placeSpread(input: {
  pair_id: string; sub_account_no: string;
  leg_a: { contract_code: string; side: string; price: string; quantity: number };
  leg_b: { contract_code: string; side: string; price: string; quantity: number };
}): Promise<SpreadOrderResult> {
  return spreadFetch<SpreadOrderResult>('/orders', { method: 'POST', body: input });
}
