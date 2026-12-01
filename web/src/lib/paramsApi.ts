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
 *
 * 09-34: tham số hệ thống KHÔNG còn maker-checker (gỡ `status` trong
 * payload, gỡ route approve). Tạo/sửa = hiệu lực ngay, xoá = xoá vật lý.
 * `exportSystemParamsCsv` tải CSV **từ server** (không ghép chuỗi ở client).
 *
 * 09-52: `commodities`/`contracts` chuyển sang luồng submit như account-types
 * (09-47) — `save*`/`delete*` trả `ApprovalTransaction` (GD 9999/9998/9997 chờ
 * CHECKER duyệt); xoá = soft-delete (duyệt ⇒ INACTIVE/EXPIRED, không xoá vật
 * lý). Dùng `listPendingApprovals` + map theo `entity_id` để hiện badge PENDING.
 */

import { usersFetch, UsersApiError, type ApiMeta } from './usersApi';
import { getStoredToken } from './authApi';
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
  /** 09-41: "diễn giải tên rổ chứng khoán" (cột mới 09_34). */
  description?: string;
  nature: string;
  /** 09-41: cột nullable + `omitempty` ⇒ có thể VẮNG. */
  effective_date?: string;
  expiry_date?: string;
  status: string;
  approval_status: string;
  /** 09-41: `omitempty` ⇒ rỗng = VẮNG ⇒ luôn đọc `b.items ?? []`. */
  items?: MarginRatioBasketItem[];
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
  /** 09-42: "diễn giải tên rổ chứng khoán" (cột mới 09_35). */
  description?: string;
  nature: string;
  /** 09-42: cột nullable + `omitempty` ⇒ có thể VẮNG. */
  effective_date?: string;
  expiry_date?: string;
  status: string;
  approval_status: string;
  /** 09-42: `omitempty` ⇒ rỗng = VẮNG ⇒ luôn đọc `b.items ?? []`. */
  items?: PositionLimitBasketItem[];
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
  /** 09-44: "cách tính" (FIXED_VALUE | PERCENT | PRESCRIBED) — cột mới 09_36. */
  calc_mode: string;
  calc_basis: string;
  fee_value: string;
  status: string;
  /** 09-44: cột nullable + `omitempty` ⇒ có thể VẮNG. */
  effective_date?: string;
  expiry_date?: string;
  channel: string;
  order_side: string;
  /** 09-44: `omitempty` ⇒ rỗng = VẮNG ⇒ luôn đọc `f.details ?? []`. */
  details?: FeeScheduleItem[];
  maker_id: string;
  checker_id: string;
  /** 09-44: server trả `int64` ⇒ SỐ (trước đây khai `string` — sai). */
  version_id: number;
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
  /** BẮT BUỘC — lấy từ bản ghi vừa đọc. Server trả 400 nếu thiếu. */
  version_id: string;
}

export async function saveSystemParam(
  key: string,
  input: SaveSystemParamInput,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/system/${encodeURIComponent(key)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: PARAMS_API,
  });
  return data;
}

export interface CreateSystemParamInput {
  param_value?: string;
  description?: string;
}

/**
 * Tạo mới tham số (09-50: submit lane tạo GD 9999 chờ duyệt). Cùng endpoint `PUT /system/{key}` nhưng **KHÔNG** gửi
 * `version_id` ⇒ server tạo GD 9999 và trả **201**. `data_type`/`category` để server mặc định (`STRING`/`SYSTEM`).
 */
export async function createSystemParam(
  key: string,
  input: CreateSystemParamInput,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/system/${encodeURIComponent(key)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: PARAMS_API,
  });
  return data;
}


/**
 * 09-50 D9 — submit GD 9997 (chờ duyệt xoá).
 * `versionId` lấy từ bản ghi vừa đọc (optimistic lock; server 400 nếu thiếu,
 * 409 nếu lệch).
 */
export async function deleteSystemParam(
  key: string,
  versionId: SystemParameter['version_id'],
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/system/${encodeURIComponent(key)}`, {
    method: 'DELETE',
    body: { version_id: versionId },
    userId,
    base: PARAMS_API,
  });
  return data;
}

/**
 * Tải CSV tham số hệ thống **từ server** (09-30). Không dùng `usersFetch`: nó luôn
 * `response.json()` nên sẽ làm hỏng body nhị phân — ở đây tự `fetch` + `Bearer` và
 * chỉ parse JSON khi lỗi để lấy message envelope.
 */
export async function exportSystemParamsCsv(userId?: string): Promise<Blob> {
  const headers: Record<string, string> = {};
  if (userId) headers['X-User-ID'] = userId;
  const token = getStoredToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  const res = await fetch(`${PARAMS_API}/system/export`, { headers, cache: 'no-store' });
  if (!res.ok) {
    let msg = 'Không kết xuất được';
    try {
      const e = (await res.json()) as { message?: string };
      msg = e.message || msg;
    } catch {
      // body không phải JSON (vd 502 từ proxy) — giữ message mặc định
    }
    throw new UsersApiError(String(res.status), msg, res.status, '');
  }
  return res.blob();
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
  /**
   * KHÔNG gửi ⇒ server coi là dòng MỚI (miễn khoá lạc quan) và trả **201**.
   * Có gửi ⇒ sửa dòng đã có, server trả 400 nếu thiếu / 409 nếu lệch.
   */
  version_id?: string;
}

export async function saveFXRate(
  code: string,
  input: SaveFXRateInput,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/currency/${encodeURIComponent(code)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: PARAMS_API,
  });
  return data;
}

/**
 * 09-50 D9 — submit GD 9997 (chờ duyệt xoá tỷ giá).
 */
export async function deleteFXRate(
  code: string,
  versionId: CurrencyExchangeRate['version_id'],
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/currency/${encodeURIComponent(code)}`, {
    method: 'DELETE',
    body: { version_id: versionId },
    userId,
    base: PARAMS_API,
  });
  return data;
}

/**
 * Tải CSV tỷ giá **từ server** (09-33). Không dùng `usersFetch`: nó luôn
 * `response.json()` nên sẽ làm hỏng body nhị phân — ở đây tự `fetch` + `Bearer`
 * và chỉ parse JSON khi lỗi để lấy message envelope.
 */
export async function exportFXRatesCsv(userId?: string): Promise<Blob> {
  const headers: Record<string, string> = {};
  if (userId) headers['X-User-ID'] = userId;
  const token = getStoredToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  const res = await fetch(`${PARAMS_API}/currency/export`, { headers, cache: 'no-store' });
  if (!res.ok) {
    let msg = 'Không kết xuất được';
    try {
      const e = (await res.json()) as { message?: string };
      msg = e.message || msg;
    } catch {
      // body không phải JSON (vd 502 từ proxy) — giữ message mặc định
    }
    throw new UsersApiError(String(res.status), msg, res.status, '');
  }
  return res.blob();
}

// ── Commodities (hàng hóa) ───────────────────────────────────────────────────

/**
 * 09-52 — submit GD xoá 9997 (không xoá vật lý; duyệt ⇒ INACTIVE). Server
 * trả 400 nếu thiếu `version_id`, 409 nếu lệch (hoặc còn GD đang chờ duyệt),
 * 404 nếu mã không có, 409 nếu là mã dev seed `ZLE`.
 */
export async function deleteCommodity(
  code: string,
  versionId: CommodityConfig['version_id'],
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/commodities/${encodeURIComponent(code)}`, {
    method: 'DELETE',
    body: { version_id: versionId },
    userId,
    base: PARAMS_API,
  });
  return data;
}

/**
 * Tải CSV hàng hóa **từ server** (09-38). KHÔNG dùng `usersFetch`: nơi này luôn
 * `response.json()` nên sẽ hỏng body — ở đây tự `fetch` + `Bearer` và chỉ parse
 * JSON khi lỗi để lấy message envelope.
 */
export async function exportCommoditiesCsv(userId?: string): Promise<Blob> {
  const headers: Record<string, string> = {};
  if (userId) headers['X-User-ID'] = userId;
  const token = getStoredToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  const res = await fetch(`${PARAMS_API}/commodities/export`, { headers, cache: 'no-store' });
  if (!res.ok) {
    let msg = 'Không kết xuất được';
    try {
      const e = (await res.json()) as { message?: string };
      msg = e.message || msg;
    } catch {
      // body không phải JSON (vd 502 từ proxy) - giữ message mặc định
    }
    throw new UsersApiError(String(res.status), msg, res.status, '');
  }
  return res.blob();
}

// ── Hợp đồng (contracts) ────────────────────────────────────────────────────

/**
 * 09-52 — submit GD xoá 9997 (không xoá vật lý; duyệt ⇒ EXPIRED). Server trả
 * 400 nếu thiếu `version_id`, 409 nếu lệch (hoặc còn GD đang chờ duyệt), 404
 * nếu mã không có, 409 nếu là mã dev seed `ZLEK26`.
 */
export async function deleteContract(
  code: string,
  versionId: ContractConfig['version_id'],
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/contracts/${encodeURIComponent(code)}`, {
    method: 'DELETE',
    body: { version_id: versionId },
    userId,
    base: PARAMS_API,
  });
  return data;
}

/**
 * Tải CSV hợp đồng **từ server** (09-39). KHÔNG dùng `usersFetch`: nơi này luôn
 * `response.json()` nên sẽ hỏng body — ở đây tự `fetch` + `Bearer` và chỉ parse
 * JSON khi lỗi để lấy message envelope.
 */
export async function exportContractsCsv(userId?: string): Promise<Blob> {
  const headers: Record<string, string> = {};
  if (userId) headers['X-User-ID'] = userId;
  const token = getStoredToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  const res = await fetch(`${PARAMS_API}/contracts/export`, { headers, cache: 'no-store' });
  if (!res.ok) {
    let msg = 'Không kết xuất được';
    try {
      const e = (await res.json()) as { message?: string };
      msg = e.message || msg;
    } catch {
      // body không phải JSON (vd 502 từ proxy) - giữ message mặc định
    }
    throw new UsersApiError(String(res.status), msg, res.status, '');
  }
  return res.blob();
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
  /**
   * KHÔNG gửi ⇒ server coi là dòng MỚI (mình khoá lạc quan) và trả **201**.
   * Có gửi ⇒ sửa dòng đã đọc, server trả 400 nếu thiếu / 409 nếu lệch.
   */
  version_id?: string;
}

/**
 * Tạo/sửa thành viên (09-36). `code` là **Mã thành viên** (`member_code`) — khoá
 * tự nhiên, cũng là khoá trên URL. KHÔNG gửi `version_id` khi tạo mới ⇒
 * server coi là dòng mới ⇒ 201.
 */
export async function saveTradingMember(
  code: string,
  input: SaveTradingMemberInput,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/members/${encodeURIComponent(code)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: PARAMS_API,
  });
  return data;
}

/**
 * 09-50 D9 — submit GD 9997 (chờ duyệt xoá thành viên).
 */
export async function deleteTradingMember(
  code: string,
  versionId: TradingMember['version_id'],
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/members/${encodeURIComponent(code)}`, {
    method: 'DELETE',
    body: { version_id: versionId },
    userId,
    base: PARAMS_API,
  });
  return data;
}

/**
 * Tải CSV thành viên **từ server** (09-36). KHÔNG dùng `usersFetch`: nơi này luôn
 * `response.json()` nên sẽ hỏng body — ở đây tự `fetch` + `Bearer` và chỉ parse
 * JSON khi lỗi để lấy message envelope.
 */
export async function exportTradingMembersCsv(userId?: string): Promise<Blob> {
  const headers: Record<string, string> = {};
  if (userId) headers['X-User-ID'] = userId;
  const token = getStoredToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  const res = await fetch(`${PARAMS_API}/members/export`, { headers, cache: 'no-store' });
  if (!res.ok) {
    let msg = 'Không kết xuất được';
    try {
      const e = (await res.json()) as { message?: string };
      msg = e.message || msg;
    } catch {
      // body không phải JSON (vd 502 từ proxy) - giữ message mặc định
    }
    throw new UsersApiError(String(res.status), msg, res.status, '');
  }
  return res.blob();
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
  /** 09-41: "diễn giải tên rổ chứng khoán". */
  description?: string;
  nature?: string;
  /** Ngày ISO `YYYY-MM-DD` (UI hiển thị DD/MM/YYYY). */
  effective_date?: string;
  expiry_date?: string;
  status?: string;
  /**
   * 09-41: dòng "Hợp đồng ký quỹ" ghi **qua PUT của rổ** (D6).
   * Gửi mảng = **thay toàn bộ** items của rổ; KHÔNG gửi key này = giữ nguyên.
   */
  items?: {
    contract_code: string;
    individual_margin_ratio_pct: string;
    corporate_margin_ratio_pct: string;
  }[];
  version_id?: string;
}

export async function saveMarginBasket(
  id: string,
  input: SaveMarginBasketInput,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/margin-baskets/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: PARAMS_API,
  });
  return data;
}

/**
 * Xoá rổ hệ số ký quỹ (09-41, 09-51) — chuyển sang submit approval.
 */
export async function deleteMarginBasket(
  id: string,
  versionId: string,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/margin-baskets/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    body: { version_id: versionId },
    userId,
    base: PARAMS_API,
  });
  return data;
}

/**
 * Sinh mã rổ 4 chữ số **không trùng** (09-41) — server đảm bảo "không trùng
 * trong hệ thống" (client tự chọn thì race).
 */
export async function nextMarginBasketCode(userId?: string): Promise<string> {
  const { data } = await usersFetch<{ code: string }>('/margin-baskets/next-code', {
    userId,
    base: PARAMS_API,
  });
  return data.code;
}

/**
 * Tải CSV rổ hệ số ký quỹ **từ server** (09-41). KHÔNG dùng `usersFetch`: nơi
 * này luôn `response.json()` nên sẽ hỏng body — ở đây tự `fetch` + `Bearer` và
 * chỉ parse JSON khi lỗi để lấy message envelope.
 */
export async function exportMarginBasketsCsv(userId?: string): Promise<Blob> {
  return fetchParamsCsv('/margin-baskets/export', userId);
}

/** Tải CSV danh sách hợp đồng ký quỹ (09-41). */
export async function exportMarginBasketItemsCsv(userId?: string): Promise<Blob> {
  return fetchParamsCsv('/margin-basket-items/export', userId);
}

/** fetch CSV dùng chung cho các nút "Kết xuất" (09-41). */
async function fetchParamsCsv(path: string, userId?: string): Promise<Blob> {
  const headers: Record<string, string> = {};
  if (userId) headers['X-User-ID'] = userId;
  const token = getStoredToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  const res = await fetch(`${PARAMS_API}${path}`, { headers, cache: 'no-store' });
  if (!res.ok) {
    let msg = 'Không kết xuất được';
    try {
      const e = (await res.json()) as { message?: string };
      msg = e.message || msg;
    } catch {
      // body không phải JSON (vd 502 từ proxy) - giữ message mặc định
    }
    throw new UsersApiError(String(res.status), msg, res.status, '');
  }
  return res.blob();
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
  /** 09-42: "diễn giải tên rổ chứng khoán". */
  description?: string;
  nature?: string;
  /** Ngày ISO `YYYY-MM-DD` (UI hiển thị DD/MM/YYYY). */
  effective_date?: string;
  expiry_date?: string;
  status?: string;
  /**
   * 09-42: dòng "Hợp đồng hạn mức" ghi **qua PUT của rổ**.
   * Gửi mảng = **thay toàn bộ** items của rổ; KHÔNG gửi key này = giữ nguyên.
   * `individual_limit`/`corporate_limit` gửi **chuỗi** (số nguyên) — server parse.
   */
  items?: {
    ref_type: 'COMMODITY' | 'CONTRACT';
    ref_code: string;
    individual_limit: string;
    corporate_limit: string;
  }[];
  version_id?: string;
}

export async function saveLimitBasket(
  id: string,
  input: SaveLimitBasketInput,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/limit-baskets/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: PARAMS_API,
  });
  return data;
}

/**
 * Xoá rổ hạn mức (09-42, 09-51) — chuyển sang submit approval.
 */
export async function deleteLimitBasket(
  id: string,
  versionId: string,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/limit-baskets/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    body: { version_id: versionId },
    userId,
    base: PARAMS_API,
  });
  return data;
}

/**
 * Sinh mã rổ 4 chữ số **không trùng** (09-42) — server đảm bảo "không trùng
 * trong hệ thống" (client tự chọn thì race).
 */
export async function nextLimitBasketCode(userId?: string): Promise<string> {
  const { data } = await usersFetch<{ code: string }>('/limit-baskets/next-code', {
    userId,
    base: PARAMS_API,
  });
  return data.code;
}

/** Tải CSV rổ hạn mức **từ server** (09-42). */
export async function exportLimitBasketsCsv(userId?: string): Promise<Blob> {
  return fetchParamsCsv('/limit-baskets/export', userId);
}

/** Tải CSV danh sách hợp đồng hạn mức (09-42). */
export async function exportLimitBasketItemsCsv(userId?: string): Promise<Blob> {
  return fetchParamsCsv('/limit-basket-items/export', userId);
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
  /** 09-44: `id` do SERVER sinh ⇒ client KHÔNG gửi. */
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
  /** 09-44: "cách tính". */
  calc_mode?: string;
  calc_basis?: string;
  channel?: string;
  order_side?: string;
  status?: string;
  min_fee?: string;
  max_fee?: string;
  fee_value?: string;
  /** Ngày ISO `YYYY-MM-DD` (UI hiển thị DD/MM/YYYY). */
  effective_date?: string;
  expiry_date?: string;
  /** `undefined` = giữ nguyên danh sách chi tiết; `[]` = xoá hết. */
  details?: FeeDetailInput[];
  version_id?: number;
}

export async function saveFeeSchedule(
  id: string,
  input: SaveFeeScheduleInput,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/fees/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: PARAMS_API,
  });
  return data;
}

/**
 * Xoá biểu phí (09-44, 09-51) — chuyển sang submit approval.
 */
export async function deleteFeeSchedule(
  id: string,
  versionId: number,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/fees/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    body: { version_id: versionId },
    userId,
    base: PARAMS_API,
  });
  return data;
}

/**
 * Sinh mã biểu phí 4 chữ số **không trùng** (09-44) — server đảm bảo "không
 * trùng trong hệ thống" (client tự chọn thì race).
 */
export async function nextFeeCode(userId?: string): Promise<string> {
  const { data } = await usersFetch<{ code: string }>('/fees/next-code', {
    userId,
    base: PARAMS_API,
  });
  return data.code;
}

/** Tải CSV biểu phí **từ server** (09-44). */
export async function exportFeeSchedulesCsv(userId?: string): Promise<Blob> {
  return fetchParamsCsv('/fees/export', userId);
}

/** Tải CSV chi tiết biểu phí (09-44). */
export async function exportFeeDetailsCsv(userId?: string): Promise<Blob> {
  return fetchParamsCsv('/fee-details/export', userId);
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
  /** 09-47: server trả `int64` ⇒ SỐ (chuỗi decimal chỉ dành cho 3 ngưỡng %). */
  version_id: number;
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
  version_id?: string;
}

/**
 * 09-52 — submit lane: `PUT` KHÔNG ghi `commodities` mà tạo GD 9999/9998 chờ
 * CHECKER duyệt ⇒ server trả về `ApprovalTransaction`.
 */
export async function saveCommodity(
  code: string,
  input: SaveCommodityInput,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(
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
  version_id?: string;
}

/**
 * 09-52 — submit lane: `PUT` KHÔNG ghi `contracts` mà tạo GD 9999/9998 chờ
 * CHECKER duyệt ⇒ server trả về `ApprovalTransaction`.
 */
export async function saveContract(
  code: string,
  input: SaveContractInput,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(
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
  version_id?: number;
}

/**
 * 09-47 — submit lane: `PUT` KHÔNG ghi `account_types` mà tạo GD 9999/9998
 * chờ CHECKER duyệt ⇒ server trả về `ApprovalTransaction`.
 */
export async function saveAccountType(
  code: string,
  input: SaveAccountTypeInput,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(
    `/account-types/${encodeURIComponent(code)}`,
    { method: 'PUT', body: input, userId, base: PARAMS_API },
  );
  return data;
}

/** 09-47 D9 — submit GD 9997 (không xóa vật lý; duyệt ⇒ INACTIVE). */
export async function deleteAccountType(
  code: string,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(
    `/account-types/${encodeURIComponent(code)}`,
    { method: 'DELETE', userId, base: PARAMS_API },
  );
  return data;
}

/** 09-47 — sinh mã tài khoản 4 chữ số không trùng (khuôn `nextFeeCode`). */
export async function nextAccountTypeCode(userId?: string): Promise<string> {
  const { data } = await usersFetch<{ code: string }>('/account-types/next-code', {
    userId,
    base: PARAMS_API,
  });
  return data.code;
}

/** 09-47 — CHECKER duyệt GD 9999/9998/9997 (SoD: Maker ≠ Checker). */
export async function approveTransaction(
  id: string,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(
    `/approvals/${encodeURIComponent(id)}/approve`,
    { method: 'POST', userId, base: PARAMS_API },
  );
  return data;
}

/** 09-47 — CHECKER từ chối GD (`reason` bắt buộc). */
export async function rejectTransaction(
  id: string,
  reason: string,
  userId?: string,
): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(
    `/approvals/${encodeURIComponent(id)}/reject`,
    { method: 'POST', body: { reason }, userId, base: PARAMS_API },
  );
  return data;
}