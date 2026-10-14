/**
 * 16-06 — client API copy-trade cho follower (EPC-12).
 *
 * Tái dùng `AuthEnvelope`/`AuthApiError` của `./authApi` + Bearer investor của
 * `getStoredTradingToken` (mẫu `reportApi.ts` 07-18). Tiền/score là **string**
 * từ server — KHÔNG `Number()`, KHÔNG parse ở đây (copy chưa có màn nào cần số
 * học; score hiển thị nguyên chuỗi 4 decimals).
 *
 * Backend shapes (đọc `copy_handler.go` 2026-10-13, không đoán):
 * - GET /masters → `{masters: [{master_id, symbol, strategy_id, status}]}` (chỉ APPROVED)
 * - GET /leaderboard → thêm `score` string risk-adjusted ("0" khi chưa có fill)
 * - POST /subscriptions ← `{master_id, follower_sub_no, mode RATIO|FIXED,
 *   amount, equity?, max_slippage_bps?, csl_pct?, call_pin}` decimal-strings
 */

import { AuthEnvelope, AuthApiError } from './authApi';
import { getStoredTradingToken } from './tradingAuth';

const COPY_BASE = '/api/v1/trading/copy';

export interface CopyMaster {
  master_id: string;
  symbol: string;
  strategy_id: string;
  status: string;
  /** Chỉ có ở /leaderboard; /masters không trả trường này. */
  score?: string;
  /** 16-12: hồ sơ be-leader (16-11). Vắng = master cũ. */
  nickname?: string;
  intro?: string;
  visibility?: string;
  /** 16-14: metric thật (16-13). PNL = ĐIỂM, không phải tiền. */
  realized_points_30d?: string;
  legs_30d?: number;
  volume_lots_30d?: number;
  active_days_30d?: number;
  win_rate_30d?: string;
  mdd_points_30d?: string;
  followers?: number;
  aum?: string;
  spark?: string[];
}

export type CopySubMode = 'RATIO' | 'FIXED';

export interface SubscribeInput {
  master_id: string;
  follower_sub_no: string;
  mode: CopySubMode;
  amount: string;
  equity?: string;
  max_slippage_bps?: string;
  csl_pct?: string;
  call_pin: string;
}

async function copyFetch<T>(path: string, init?: { method?: string; body?: unknown }): Promise<T> {
  const token = getStoredTradingToken();
  if (!token) {
    throw new AuthApiError('UNAUTHORIZED', 'Chưa đăng nhập hoặc phiên đã hết hạn', 401, '');
  }
  let response: Response;
  try {
    response = await fetch(`${COPY_BASE}${path}`, {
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
  if (!response.ok || env.code !== 'SUCCESS') {
    throw new AuthApiError(env.code || 'UNKNOWN', env.message || 'Không rõ nguyên do', response.status, env.trace_id);
  }
  return env.data;
}

export async function listMasters(): Promise<CopyMaster[]> {
  const data = await copyFetch<{ masters: CopyMaster[] }>('/masters');
  return data?.masters ?? [];
}

export async function fetchLeaderboard(): Promise<CopyMaster[]> {
  const data = await copyFetch<{ masters: CopyMaster[] }>('/leaderboard');
  return data?.masters ?? [];
}

export async function subscribeCopy(input: SubscribeInput): Promise<{ sub_id: string; master_id: string }> {  const body: Record<string, string> = {
    master_id: input.master_id,
    follower_sub_no: input.follower_sub_no,
    mode: input.mode,
    amount: input.amount,
    call_pin: input.call_pin,
  };
  if (input.equity !== undefined && input.equity !== '') body.equity = input.equity;
  if (input.max_slippage_bps !== undefined && input.max_slippage_bps !== '') {
    body.max_slippage_bps = input.max_slippage_bps;
  }
  if (input.csl_pct !== undefined && input.csl_pct !== '') body.csl_pct = input.csl_pct;
  return copyFetch<{ sub_id: string; master_id: string }>('/subscriptions', { method: 'POST', body });
}

// 16-07 — đăng ký làm master. Backend (`copy_handler.go` SubmitMaster):
// {master_id, owner_sub_no, strategy_id, symbol, call_pin} → {master_id, status}
// (PENDING; trùng master_id → 409). Không field tiền/nickname/terms nào khác.
export interface SubmitMasterInput {
  master_id: string;
  owner_sub_no: string;
  strategy_id: string;
  symbol: string;
  call_pin: string;
  nickname?: string;
  intro?: string;
  visibility?: string;
}

export async function submitMaster(input: SubmitMasterInput): Promise<{ master_id: string; status: string }> {
  const body: Record<string, string> = {
    master_id: input.master_id,
    owner_sub_no: input.owner_sub_no,
    strategy_id: input.strategy_id,
    symbol: input.symbol,
    call_pin: input.call_pin,
  };
  if (input.nickname !== undefined && input.nickname !== '') body.nickname = input.nickname;
  if (input.intro !== undefined && input.intro !== '') body.intro = input.intro;
  if (input.visibility !== undefined && input.visibility !== '') body.visibility = input.visibility;
  return copyFetch<{ master_id: string; status: string }>('/masters', { method: 'POST', body });
}

// 16-08 — subs của follower + totals (GET /subscriptions?follower_sub_no=).
// Tiền giữ string (Rule #1) — page hiển thị nguyên, không cộng ở client.
export interface CopySubRow {
  sub_id: string;
  master_id: string;
  mode: string;
  amount: string;
  equity: string;
  max_slippage_bps: string;
  csl_pct: string;
  paused: boolean;
  detached: boolean;
  consecutive_skips: number;
}

export interface CopyTotals {
  active: number;
  paused: number;
  equity_total: string;
  amount_total: string;
}

export async function mySubscriptions(followerSubNo: string): Promise<{ subs: CopySubRow[]; totals: CopyTotals }> {
  const data = await copyFetch<{ subs: CopySubRow[]; totals: CopyTotals }>(
    `/subscriptions?follower_sub_no=${encodeURIComponent(followerSubNo)}`,
  );
  return {
    subs: data?.subs ?? [],
    totals: data?.totals ?? { active: 0, paused: 0, equity_total: '0.0000', amount_total: '0.0000' },
  };
}

// 16-12 — masters của owner (kể PENDING) cho mục "Đơn của tôi".
export async function myMasters(ownerSubNo: string): Promise<CopyMaster[]> {
  const data = await copyFetch<{ masters: CopyMaster[] }>(
    `/masters/mine?owner_sub_no=${encodeURIComponent(ownerSubNo)}`,
  );
  return data?.masters ?? [];
}

// 16-14 — parse spark points-string sang số cho HÌNH HỌC SVG.
// CHỖ DUY NHẤT được Number() cho points (nếp reportApi): component cấm parse.
// Điểm invalid bị bỏ (không 0 giả); đây là tọa độ vẽ, không phải tính tiền.
export function parseSpark(spark: string[] | undefined): number[] {
  if (!spark) return [];
  const out: number[] = [];
  for (const s of spark) {
    const n = Number(s);
    if (Number.isFinite(n)) out.push(n);
  }
  return out;
}

// 16-14 — số compare cho RANKING sections (không phải tiền: followers/legs/
// active-days là số nguyên JSON; realized/aum/win-rate parse để sort hiển thị,
// KHÔNG tính toán tài chính trên kết quả).
export function numOf(s: string | number | undefined): number {
  if (typeof s === 'number') return Number.isFinite(s) ? s : 0;
  if (!s) return 0;
  const n = Number(s);
  return Number.isFinite(n) ? n : 0;
}
