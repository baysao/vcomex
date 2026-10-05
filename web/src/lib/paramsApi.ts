/**
 * 09-25 Task 4 — Client REST cho nhóm Tham số cấu hình (params, EPC-06, HDSD 2.2).
 *
 * Tái dùng `usersFetch`/`UsersApiError`/`ApiMeta` của `usersApi.ts` và
 * `fmtMoney`/`TABULAR`/`errText` của `cashApi.ts` — KHÔNG viết fetch/envelope/
 * format tiền mới.
 *
 * PHẠM VI CỐ Ý HẠP CHẾ — KHÔNG có client cho `commodities`, `contracts`,
 * `account_types`:
 * 3 aggregate đó bị chặn bởi schema drift (`09_09` bị `CREATE TABLE IF NOT
 * EXISTS` bỏ qua âm thầm — xem 09-27-PLAN.md) và adapter trả `errSchemaDrift`
 * (HTTP 501, code `ERR_PARAMS_004`). Hai màn `params/commodities` +
 * `params/account-types` vì vậy **giữ nguyên dữ liệu mô phỏng** cho tới khi
 * blocker được gỡ — không dựng client giả, cũng không giả vờ đã nối API.
 *
 * Không có `commoditiesApi`/`accountTypesApi` ở đây là CỐ Ý, không phải sót.
 *
 * Ghi tham số BẮT BUỘC gửi `version_id` — server trả 400 nếu thiếu (khóa lạc
 * quan trên dữ liệu tài chính). Đọc bản ghi trước, rồi gửi kèm version của nó.
 */

import { usersFetch, UsersApiError, type ApiMeta } from './usersApi';
import { fmtMoney, toMoney4, TABULAR, errText } from './cashApi';

export const PARAMS_API = '/api/v1/backoffice/params';

export { UsersApiError };
export { UsersApiError as ParamsApiError };
export { fmtMoney, toMoney4, TABULAR, errText };
export type { ApiMeta };

// ── DTO ──────────────────────────────────────────────────────────────────────

/** Mọi trường tiền/tỷ lệ là **string**. Xem Rule #1 ở header. */
export interface SystemParameter {
  param_key: string;
  param_value: string;
  description: string;
  data_type: 'STRING' | 'NUMBER' | 'PERCENT' | 'BOOLEAN' | 'ENUM';
  category: string;
  maker_id: string;
  checker_id: string;
  updated_at: string;
  version_id: string;
}

export interface CurrencyExchangeRate {
  currency_code: string;
  exchange_rate: string;
  buy_rate: string;
  sell_rate: string;
  effective_date: string;
  status: string;
  maker_id: string;
  checker_id: string;
  updated_at: string;
  version_id: string;
}

export interface TradingMember {
  id: string;
  member_code: string;
  member_type: string;
  company_name: string;
  address: string;
  phone: string;
  website: string;
  status: string;
  maker_id: string;
  checker_id: string;
  approved_at?: string;
  created_at: string;
  updated_at: string;
  version_id: string;
}

export interface MarginRatioBasketItem {
  id: string;
  basket_id: string;
  contract_code: string;
  individual_margin_ratio_pct: string;
  corporate_margin_ratio_pct: string;
}

export interface MarginRatioBasket {
  id: string;
  basket_code: string;
  basket_name: string;
  nature: string;
  effective_date: string;
  expiry_date?: string;
  status: string;
  approval_status: string;
  items: MarginRatioBasketItem[];
  maker_id: string;
  checker_id: string;
  version_id: string;
}

export interface PositionLimitBasketItem {
  id: string;
  basket_id: string;
  ref_type: 'COMMODITY' | 'CONTRACT';
  ref_code: string;
  individual_limit: number;
  corporate_limit: number;
}

export interface PositionLimitBasket {
  id: string;
  basket_code: string;
  basket_name: string;
  nature: string;
  effective_date: string;
  expiry_date?: string;
  status: string;
  approval_status: string;
  items: PositionLimitBasketItem[];
  maker_id: string;
  checker_id: string;
  version_id: string;
}

export interface FeeScheduleItem {
  id: string;
  fee_schedule_id: string;
  ref_type: 'COMMODITY' | 'CONTRACT';
  ref_code: string;
  fee_value: string;
}

export interface FeeSchedule {
  id: string;
  fee_code: string;
  fee_name: string;
  fee_type: string;
  nature: string;
  scope: string;
  min_fee: string;
  max_fee: string;
  calc_type: string;
  calc_basis: string;
  fee_value: string;
  status: string;
  effective_date: string;
  expiry_date?: string;
  channel: string;
  order_side: string;
  details: FeeScheduleItem[];
  maker_id: string;
  checker_id: string;
  version_id: string;
}

export interface ApprovalTransaction {
  id: string;
  trans_code: string;
  entity_type: string;
  entity_id: string;
  old_data?: string;
  new_data: string;
  status: string;
  maker_id: string;
  checker_id?: string;
  reject_reason?: string;
  created_at: string;
  approved_at?: string;
}

// ── System parameters ────────────────────────────────────────────────────────

export async function listSystemParams(userId?: string): Promise<SystemParameter[]> {
  const { data } = await usersFetch<SystemParameter[]>('/system', { userId, base: PARAMS_API });
  return data ?? [];
}

export async function getSystemParam(key: string, userId?: string): Promise<SystemParameter> {
  const { data } = await usersFetch<SystemParameter>(`/system/${encodeURIComponent(key)}`, {
    userId,
    base: PARAMS_API,
  });
  return data;
}

export interface SaveSystemParamInput {
  param_value: string;
  description?: string;
  data_type?: string;
  category?: string;
  maker_id?: string;
  /** BẮT BUỘC — lấy từ bản ghi vừa đọc. Server trả 400 nếu thiếu. */
  version_id: string;
}

export async function saveSystemParam(
  key: string,
  input: SaveSystemParamInput,
  userId?: string,
): Promise<SystemParameter> {
  const { data } = await usersFetch<SystemParameter>(`/system/${encodeURIComponent(key)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: PARAMS_API,
  });
  return data;
}

// ── FX rates ─────────────────────────────────────────────────────────────────

export async function listFXRates(userId?: string): Promise<CurrencyExchangeRate[]> {
  const { data } = await usersFetch<CurrencyExchangeRate[]>('/currency', { userId, base: PARAMS_API });
  return data ?? [];
}

export async function getFXRate(code: string, userId?: string): Promise<CurrencyExchangeRate> {
  const { data } = await usersFetch<CurrencyExchangeRate>(`/currency/${encodeURIComponent(code)}`, {
    userId,
    base: PARAMS_API,
  });
  return data;
}

export interface SaveFXRateInput {
  exchange_rate: string;
  buy_rate: string;
  sell_rate: string;
  status?: string;
  maker_id?: string;
  /** BẮT BUỘC — xem `SaveSystemParamInput`. */
  version_id: string;
}

export async function saveFXRate(
  code: string,
  input: SaveFXRateInput,
  userId?: string,
): Promise<CurrencyExchangeRate> {
  const { data } = await usersFetch<CurrencyExchangeRate>(`/currency/${encodeURIComponent(code)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: PARAMS_API,
  });
  return data;
}

// ── Trading members ──────────────────────────────────────────────────────────

export async function listTradingMembers(userId?: string): Promise<TradingMember[]> {
  const { data } = await usersFetch<TradingMember[]>('/members', { userId, base: PARAMS_API });
  return data ?? [];
}

export async function getTradingMember(id: string, userId?: string): Promise<TradingMember> {
  const { data } = await usersFetch<TradingMember>(`/members/${encodeURIComponent(id)}`, {
    userId,
    base: PARAMS_API,
  });
  return data;
}

export interface SaveTradingMemberInput {
  member_code?: string;
  member_type?: string;
  company_name?: string;
  address?: string;
  phone?: string;
  website?: string;
  status?: string;
  maker_id?: string;
  version_id: string;
}

export async function saveTradingMember(
  id: string,
  input: SaveTradingMemberInput,
  userId?: string,
): Promise<TradingMember> {
  const { data } = await usersFetch<TradingMember>(`/members/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: PARAMS_API,
  });
  return data;
}

// ── Margin ratio baskets ─────────────────────────────────────────────────────

export async function listMarginBaskets(userId?: string): Promise<MarginRatioBasket[]> {
  const { data } = await usersFetch<MarginRatioBasket[]>('/margin-baskets', { userId, base: PARAMS_API });
  return data ?? [];
}

export async function getMarginBasket(id: string, userId?: string): Promise<MarginRatioBasket> {
  const { data } = await usersFetch<MarginRatioBasket>(`/margin-baskets/${encodeURIComponent(id)}`, {
    userId,
    base: PARAMS_API,
  });
  return data;
}

export interface SaveMarginBasketInput {
  basket_code?: string;
  basket_name?: string;
  nature?: string;
  status?: string;
  approval_status?: string;
  maker_id?: string;
  version_id: string;
}

export async function saveMarginBasket(
  id: string,
  input: SaveMarginBasketInput,
  userId?: string,
): Promise<MarginRatioBasket> {
  const { data } = await usersFetch<MarginRatioBasket>(`/margin-baskets/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: PARAMS_API,
  });
  return data;
}

// ── Position limit baskets ──────────────────────────────────────────────────

export async function listLimitBaskets(userId?: string): Promise<PositionLimitBasket[]> {
  const { data } = await usersFetch<PositionLimitBasket[]>('/limit-baskets', { userId, base: PARAMS_API });
  return data ?? [];
}

export async function getLimitBasket(id: string, userId?: string): Promise<PositionLimitBasket> {
  const { data } = await usersFetch<PositionLimitBasket>(`/limit-baskets/${encodeURIComponent(id)}`, {
    userId,
    base: PARAMS_API,
  });
  return data;
}

export interface SaveLimitBasketInput {
  basket_code?: string;
  basket_name?: string;
  nature?: string;
  status?: string;
  approval_status?: string;
  maker_id?: string;
  version_id: string;
}

export async function saveLimitBasket(
  id: string,
  input: SaveLimitBasketInput,
  userId?: string,
): Promise<PositionLimitBasket> {
  const { data } = await usersFetch<PositionLimitBasket>(`/limit-baskets/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: PARAMS_API,
  });
  return data;
}

// ── Fee schedules ────────────────────────────────────────────────────────────

export async function listFeeSchedules(userId?: string): Promise<FeeSchedule[]> {
  const { data } = await usersFetch<FeeSchedule[]>('/fees', { userId, base: PARAMS_API });
  return data ?? [];
}

export async function getFeeSchedule(id: string, userId?: string): Promise<FeeSchedule> {
  const { data } = await usersFetch<FeeSchedule>(`/fees/${encodeURIComponent(id)}`, {
    userId,
    base: PARAMS_API,
  });
  return data;
}

export interface FeeDetailInput {
  id?: string;
  ref_type: 'COMMODITY' | 'CONTRACT';
  ref_code: string;
  /** Chuỗi decimal — KHÔNG gửi số JSON thô. */
  fee_value: string;
}

export interface SaveFeeScheduleInput {
  fee_code?: string;
  fee_name?: string;
  fee_type?: string;
  nature?: string;
  scope?: string;
  calc_type?: string;
  calc_basis?: string;
  channel?: string;
  order_side?: string;
  status?: string;
  maker_id?: string;
  min_fee?: string;
  max_fee?: string;
  fee_value?: string;
  /** `undefined` = giữ nguyên danh sách chi tiết; `[]` = xoá hết. */
  details?: FeeDetailInput[];
  version_id: string;
}

export async function saveFeeSchedule(
  id: string,
  input: SaveFeeScheduleInput,
  userId?: string,
): Promise<FeeSchedule> {
  const { data } = await usersFetch<FeeSchedule>(`/fees/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: PARAMS_API,
  });
  return data;
}

// ── Approval queue ───────────────────────────────────────────────────────────

export async function listPendingApprovals(userId?: string): Promise<ApprovalTransaction[]> {
  const { data } = await usersFetch<ApprovalTransaction[]>('/approvals', { userId, base: PARAMS_API });
  return data ?? [];
}