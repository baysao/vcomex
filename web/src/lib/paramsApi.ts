/**
 * 09-25 Task 4 — Client REST cho nhóm Tham số cấu hình (params, EPC-06, HDSD 2.2).
 *
 * Tái dùng `usersFetch`/`UsersApiError`/`ApiMeta` của `usersApi.ts` và
 * `fmtMoney`/`TABULAR`/`errText` của `cashApi.ts` — KHÔNG viết fetch/envelope/
 * format tiền mới.
 *
 * 09-27: da go blocker cho `commodities`/`contracts`/`account_types` bang migration
 * `09_27_product_config_additive_columns` (chi THEM cot bo `09_09`, khong doi ten
 * cot nao cua bo `000002`/`000001`). Ba aggregate nay co client that o cuoi file.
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

// -- Commodities / Contracts / Account types (09-27) ------------------
//
// Moi so deu la **string decimal** (Rule #1). Ba nguong ky quy da la
// `decimal.Decimal` o server nen JSON ra chuoi -- KHONG `Number(...)`.
//
// `version_id` bat buoc khi sua dong da co (server tra 409 neu lech, 400 neu
// thieu). Doc ban ghi truoc roi gui kem version cua no.

export interface CommodityConfig {
  id: string;
  commodity_code: string;
  commodity_name: string;
  commodity_group: string;
  exchange: string;
  country_code: string;
  min_tick_step: string;
  contract_size: string;
  contract_unit: string;
  lot: number;
  min_qty: number;
  price_quote_desc: string;
  price_quote_unit: string;
  expiration_months: string;
  margin_original_currency: string;
  margin_vnd: string;
  currency_code: string;
  commodity_fee: string;
  status: string;
  price_limit_type: string;
  price_limit_value: string;
  trading_hours: string;
  notes: string;
  maker_id: string;
  checker_id: string;
  version_id: string;
}

export interface ContractConfig {
  id: string;
  commodity_code: string;
  contract_code: string;
  contract_name: string;
  last_trading_day: string | null;
  first_notice_day: string | null;
  expiry_month: number;
  expiry_year: number;
  floor_price: string;
  ceiling_price: string;
  reference_price: string;
  settlement_price: string;
  status: string;
  maker_id: string;
  checker_id: string;
  version_id: string;
}

export interface AccountTypeConfig {
  id: string;
  account_type_code: string;
  account_type_name: string;
  account_category: string;
  nature: string;
  margin_basket_id: string;
  limit_basket_id: string;
  /** Nguong ky quy -- CHUOI decimal. Khong parse sang number. */
  maintenance_margin_pct: string;
  call_margin_pct: string;
  force_close_pct: string;
  applicable_subtype: string;
  status: string;
  maker_id: string;
  checker_id: string;
  version_id: string;
}

export async function listCommodities(userId?: string): Promise<CommodityConfig[]> {
  const { data } = await usersFetch<CommodityConfig[]>('/commodities', { userId, base: PARAMS_API });
  return data ?? [];
}

export async function getCommodity(code: string, userId?: string): Promise<CommodityConfig> {
  const { data } = await usersFetch<CommodityConfig>(
    `/commodities/${encodeURIComponent(code)}`,
    { userId, base: PARAMS_API },
  );
  return data;
}

export interface SaveCommodityInput {
  commodity_name?: string;
  commodity_group?: string;
  exchange?: string;
  country_code?: string;
  min_tick_step?: string;
  contract_size?: string;
  contract_unit?: string;
  lot?: number;
  min_qty?: number;
  price_quote_desc?: string;
  price_quote_unit?: string;
  expiration_months?: string;
  margin_original_currency?: string;
  margin_vnd?: string;
  currency_code?: string;
  commodity_fee?: string;
  status?: string;
  price_limit_type?: string;
  price_limit_value?: string;
  trading_hours?: string;
  notes?: string;
  maker_id?: string;
  version_id?: string;
}

/** `PUT` vua tao moi (201) vua sua (200) -- tra ve ban ghi sau khi ghi. */
export async function saveCommodity(
  code: string,
  input: SaveCommodityInput,
  userId?: string,
): Promise<CommodityConfig> {
  const { data } = await usersFetch<CommodityConfig>(
    `/commodities/${encodeURIComponent(code)}`,
    { method: 'PUT', body: input, userId, base: PARAMS_API },
  );
  return data;
}

export async function listContracts(
  commodityCode?: string,
  userId?: string,
): Promise<ContractConfig[]> {
  const qs = commodityCode ? `?commodity_code=${encodeURIComponent(commodityCode)}` : '';
  const { data } = await usersFetch<ContractConfig[]>(`/contracts${qs}`, { userId, base: PARAMS_API });
  return data ?? [];
}

export async function getContract(code: string, userId?: string): Promise<ContractConfig> {
  const { data } = await usersFetch<ContractConfig>(
    `/contracts/${encodeURIComponent(code)}`,
    { userId, base: PARAMS_API },
  );
  return data;
}

export interface SaveContractInput {
  commodity_code?: string;
  contract_name?: string;
  /** ISO `YYYY-MM-DD`. Bat buoc khi tao moi (`last_trading_day`). */
  last_trading_day?: string;
  first_notice_day?: string;
  expiry_month?: number;
  expiry_year?: number;
  floor_price?: string;
  ceiling_price?: string;
  reference_price?: string;
  settlement_price?: string;
  status?: string;
  maker_id?: string;
  version_id?: string;
}

export async function saveContract(
  code: string,
  input: SaveContractInput,
  userId?: string,
): Promise<ContractConfig> {
  const { data } = await usersFetch<ContractConfig>(
    `/contracts/${encodeURIComponent(code)}`,
    { method: 'PUT', body: input, userId, base: PARAMS_API },
  );
  return data;
}

export async function listAccountTypes(userId?: string): Promise<AccountTypeConfig[]> {
  const { data } = await usersFetch<AccountTypeConfig[]>('/account-types', { userId, base: PARAMS_API });
  return data ?? [];
}

export async function getAccountType(code: string, userId?: string): Promise<AccountTypeConfig> {
  const { data } = await usersFetch<AccountTypeConfig>(
    `/account-types/${encodeURIComponent(code)}`,
    { userId, base: PARAMS_API },
  );
  return data;
}

export interface SaveAccountTypeInput {
  account_type_name?: string;
  account_category?: string;
  nature?: string;
  margin_basket_id?: string;
  limit_basket_id?: string;
  /** Ba nguong la CHUOI decimal -- Rule #1. */
  maintenance_margin_pct?: string;
  call_margin_pct?: string;
  force_close_pct?: string;
  applicable_subtype?: string;
  status?: string;
  maker_id?: string;
  version_id?: string;
}

export async function saveAccountType(
  code: string,
  input: SaveAccountTypeInput,
  userId?: string,
): Promise<AccountTypeConfig> {
  const { data } = await usersFetch<AccountTypeConfig>(
    `/account-types/${encodeURIComponent(code)}`,
    { method: 'PUT', body: input, userId, base: PARAMS_API },
  );
  return data;
}