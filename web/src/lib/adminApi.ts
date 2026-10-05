/**
 * 09-25 Task 4 — Client REST cho nhóm Quản trị hệ thống (admin, EPC-06, HDSD 2.7).
 *
 * Tái dùng `usersFetch`/`UsersApiError`/`ApiMeta` của `usersApi.ts` và
 * `fmtMoney`/`TABULAR`/`errText` của `cashApi.ts` (truyền `base`) — KHÔNG viết
 * fetch/envelope/format tiền mới. Một pattern duy nhất cho phân hệ backoffice
 * (giống `customersApi.ts`, `groupsApi.ts`, `ordersApi.ts`).
 *
 * Kỷ luật tiền (Rule #1, PROJECT.md):
 * - Mọi trường tiền là **string** 4 chữ số thập phân, giữ nguyên chuỗi.
 * - KHÔNG `Number(...)`, KHÔNG `parseFloat(...)` lên trường tiền.
 * - Hiển thị qua `fmtMoney` (chuỗi → chuỗi) + `TABULAR`.
 */

import { usersFetch, UsersApiError, type ApiMeta } from './usersApi';
import { fmtMoney, toMoney4, TABULAR, errText } from './cashApi';

import type { CSSProperties } from 'react';

export const ADMIN_API = '/api/v1/backoffice/admin';

export { UsersApiError };
export { UsersApiError as AdminApiError };
export { fmtMoney, toMoney4, TABULAR, errText };
export type { ApiMeta };

// ── DTO (khớp route contract 09-25 Task 4, envelope §1.3) ─────────────────────

export type BranchStatus = 'ACTIVE' | 'PENDING_APPROVAL' | 'REJECTED' | 'INACTIVE';
export type SessionStatus = 'ACTIVE' | 'EXPIRED' | 'KILLED';

export interface Branch {
  id: string;
  branch_code: string;
  branch_name: string;
  address: string;
  phone: string;
  email: string;
  status: BranchStatus;
  maker_id: string;
  checker_id?: string;
  approved_at?: string;
  rejected_at?: string;
  created_at: string;
  updated_at: string;
  version_id: string;
}

export interface MarketHours {
  exchange_code: string;
  open_time: string;
  close_time: string;
  is_open: boolean;
}

export interface TradingCalendar {
  id: string;
  calendar_date: string;
  is_holiday: boolean;
  holiday_name: string;
  market_hours: MarketHours[];
  maker_id: string;
  checker_id?: string;
}

export interface MessageTemplate {
  id: string;
  template_code: string;
  template_name: string;
  channel: 'SMS' | 'EMAIL';
  subject: string;
  content: string;
  variables: TemplateVariable[];
  status: string;
  maker_id: string;
  checker_id?: string;
}

export interface TemplateVariable {
  name: string;
  description: string;
  example: string;
}

export interface SystemSession {
  id: string;
  session_id: string;
  user_id: string;
  user_role: string;
  ip_address: string;
  user_agent: string;
  login_at: string;
  last_activity_at: string;
  status: SessionStatus;
  killed_by?: string;
  killed_at?: string;
}

/** Số phiên bị kết thúc KHÔNG có trong response — port chỉ trả `error`.
 *  Đếm phải suy ra từ danh sách trước đó. Xem ghi chú AC-5 của 09-25. */
export interface KillResult {
  status: string;
}

// ── Branches ─────────────────────────────────────────────────────────────────

/**
 * Chuyển DTO (snake_case, khớp JSON server) sang shape mà `BranchForm` dùng
 * (camelCase). Bản dịch đặt ở đây, một chỗ, thay vì rải `b.branch_code` ở JSX.
 */
export interface BranchFormData {
  branchCode: string;
  branchName: string;
  address: string;
  phone: string;
  email: string;
}

export function toBranchFormData(b: Branch): BranchFormData {
  return {
    branchCode: b.branch_code,
    branchName: b.branch_name,
    address: b.address ?? '',
    phone: b.phone ?? '',
    email: b.email ?? '',
  };
}

export async function listBranches(userId?: string): Promise<Branch[]> {
  const { data } = await usersFetch<Branch[]>('/branches', { userId, base: ADMIN_API });
  return data ?? [];
}

export interface CreateBranchInput {
  branch_code: string;
  branch_name: string;
  address?: string;
  phone?: string;
  email?: string;
}

export async function createBranch(input: CreateBranchInput, userId?: string): Promise<Branch> {
  const { data } = await usersFetch<Branch>('/branches', {
    method: 'POST',
    body: input,
    userId,
    base: ADMIN_API,
  });
  return data;
}

/** Duyệt — service chặn 403 nếu người duyệt **là** người tạo (SoD). */
export async function approveBranch(id: string, userId?: string): Promise<void> {
  await usersFetch(`/branches/${encodeURIComponent(id)}/approve`, { method: 'POST', userId, base: ADMIN_API });
}

export async function rejectBranch(id: string, userId?: string): Promise<void> {
  await usersFetch(`/branches/${encodeURIComponent(id)}/reject`, { method: 'POST', userId, base: ADMIN_API });
}

// ── Calendar ─────────────────────────────────────────────────────────────────

/**
 * `CalendarForm` dùng 3 chuỗi cố định (CBOT/CME/ICE) trong khi server lưu
 * `market_hours` dạng mảng. Bản dịch đặt ở đây để JSX không phải biết cả hai
 * hình. Mã sàn ICE dùng `ICE_EU` (có trong danh mục exchange của migration
 * `09_09`) — đổi sang `ICE_US` là quyết địch nghiệp vụ, không tự đoán.
 */
const CAL_EXCHANGES = ['CBOT', 'CME', 'ICE_EU'] as const;
export const CLOSED_LABEL = 'Đóng cửa';

export interface CalendarFormData {
  calendarDate: string;
  isHoliday: boolean;
  holidayName: string;
  cbotHours: string;
  cmeHours: string;
  iceHours: string;
}

function hoursLabel(h?: MarketHours): string {
  if (!h || !h.is_open) return CLOSED_LABEL;
  return `${h.open_time} - ${h.close_time}`;
}

export function toCalendarFormData(c: TradingCalendar): CalendarFormData {
  const byCode = new Map<string, MarketHours>();
  for (const h of c.market_hours ?? []) byCode.set(h.exchange_code, h);
  return {
    calendarDate: c.calendar_date,
    isHoliday: c.is_holiday,
    holidayName: c.holiday_name ?? '',
    cbotHours: hoursLabel(byCode.get('CBOT')),
    cmeHours: hoursLabel(byCode.get('CME')),
    iceHours: hoursLabel(byCode.get('ICE_EU')),
  };
}

/** Ngược lại: 3 chuỗi giờ → `market_hours[]`. Chuỗi rỗng hoặc "Đóng cửa" ⇒ đóng. */
export function marketHoursFromForm(form: {
  cbotHours: string;
  cmeHours: string;
  iceHours: string;
}): MarketHours[] {
  const parse = (label: string): MarketHours => {
    const s = label.trim();
    if (s === '' || s === CLOSED_LABEL) {
      return { exchange_code: '', open_time: '', close_time: '', is_open: false };
    }
    const m = /^(\d{1,2}:\d{2})\s*-\s*(\d{1,2}:\d{2})$/.exec(s);
    if (!m) {
      return { exchange_code: '', open_time: '', close_time: '', is_open: false };
    }
    return { exchange_code: '', open_time: m[1], close_time: m[2], is_open: true };
  };
  return CAL_EXCHANGES.map((code, i) => {
    const labels = [form.cbotHours, form.cmeHours, form.iceHours];
    const parsed = parse(labels[i] ?? '');
    return { ...parsed, exchange_code: code };
  });
}

export async function listCalendar(
  startDate?: string,
  endDate?: string,
  userId?: string,
): Promise<TradingCalendar[]> {
  const qs = new URLSearchParams();
  if (startDate) qs.set('start_date', startDate);
  if (endDate) qs.set('end_date', endDate);
  const suffix = qs.toString() ? `?${qs.toString()}` : '';
  const { data } = await usersFetch<TradingCalendar[]>(`/calendar${suffix}`, { userId, base: ADMIN_API });
  return data ?? [];
}

export interface SaveCalendarInput {
  is_holiday: boolean;
  holiday_name?: string;
  market_hours?: MarketHours[];
}

export async function saveCalendarDate(
  date: string,
  input: SaveCalendarInput,
  userId?: string,
): Promise<TradingCalendar> {
  const { data } = await usersFetch<TradingCalendar>(`/calendar/${encodeURIComponent(date)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: ADMIN_API,
  });
  return data;
}

// ── Templates ────────────────────────────────────────────────────────────────

export async function listTemplates(userId?: string): Promise<MessageTemplate[]> {
  const { data } = await usersFetch<MessageTemplate[]>('/templates', { userId, base: ADMIN_API });
  return data ?? [];
}

export interface SaveTemplateInput {
  template_code: string;
  template_name?: string;
  channel: 'SMS' | 'EMAIL';
  subject?: string;
  content: string;
  variables?: TemplateVariable[];
  status?: string;
}

export async function saveTemplate(input: SaveTemplateInput, userId?: string): Promise<MessageTemplate> {
  const { data } = await usersFetch<MessageTemplate>('/templates', {
    method: 'POST',
    body: input,
    userId,
    base: ADMIN_API,
  });
  return data;
}

// ── Sessions ─────────────────────────────────────────────────────────────────

export async function listSessions(status: string | undefined, userId?: string): Promise<SystemSession[]> {
  const qs = status ? `?status=${encodeURIComponent(status)}` : '';
  const { data } = await usersFetch<SystemSession[]>(`/sessions${qs}`, { userId, base: ADMIN_API });
  return data ?? [];
}

export async function killSession(sessionId: string, userId?: string): Promise<KillResult> {
  const { data } = await usersFetch<KillResult>(
    `/sessions/${encodeURIComponent(sessionId)}/kill`,
    { method: 'POST', userId, base: ADMIN_API },
  );
  return data;
}

/**
 * Kết thúc mọi phiên ACTIVE của một người dùng.
 *
 * GHI CHÚ: response **không** có số phiên bị kết thúc — `port.SystemAdminRepository
 * .KillUserSessions` chỉ trả `error` (PLAN Fact 8 đã đính chính). Muốn hiển thị
 * "đã kết thúc N phiên" thì phải đếm từ `listSessions` TRƯỚC khi gọi, hoặc mở
 * một quyết định đổi contract port riêng. Không bịa thêm trường `count`.
 */
export async function killUserSessions(userId_: string, actorId?: string): Promise<KillResult> {
  const { data } = await usersFetch<KillResult>(
    `/sessions/user/${encodeURIComponent(userId_)}/kill`,
    { method: 'POST', userId: actorId, base: ADMIN_API },
  );
  return data;
}

export type { CSSProperties };