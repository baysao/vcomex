/**
 * 09-14 — Client REST cho Quản Lý Người Sử Dụng (EPC-06, HDSD 2.9.3).
 *
 * Cùng kiến trúc `loanApi.ts` (14-06): MỘT client duy nhất bóc envelope
 * §1.3 cho cả trang, để một lần đổi tên khoá chỉ sửa một chỗ.
 *
 * Không có tiền tệ ở màn này nên không cần guard decimal-string, nhưng giữ
 * kỷ luật: KHÔNG `Number()`/`parseFloat()` lên field nào của API.
 */

import { getStoredToken } from './authApi';

export const USERS_API = '/api/v1/backoffice/users';
export const GROUPS_API = '/api/v1/backoffice/permission-groups';

// ── Envelope (fcom-api-endpoints-v2.md §1.3) ──────────────────────────────────

export interface ApiMeta {
  page: number;
  limit: number;
  total_records: number;
  total_pages: number;
}

export interface Envelope<T> {
  code: string;
  message: string;
  data: T;
  meta?: ApiMeta;
  timestamp: string;
  trace_id: string;
}

/** UsersApiError giữ cả mã lỗi và thông điệp server để màn hình hiện đúng
 *  nguyên lý do (Rule #5) thay vì một thông báo chung chung. */
export class UsersApiError extends Error {
  readonly code: string;
  readonly httpStatus: number;
  readonly traceId: string;

  constructor(code: string, message: string, httpStatus: number, traceId: string) {
    super(message);
    this.name = 'UsersApiError';
    this.code = code;
    this.httpStatus = httpStatus;
    this.traceId = traceId;
  }
}

export async function usersFetch<T>(
  path: string,
  init?: { method?: string; body?: unknown; userId?: string; base?: string },
): Promise<{ data: T; meta?: ApiMeta }> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  if (init?.userId) headers['X-User-ID'] = init.userId;
  // 09-19: gửi Bearer token của phiên Backoffice (nếu có) cho middleware
  // 09-18 xác minh. Giữ X-User-ID như cũ để tương thích.
  const token = getStoredToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;

  let response: Response;
  try {
    response = await fetch(`${init?.base ?? USERS_API}${path}`, {
      method: init?.method ?? 'GET',
      headers,
      body: init?.body === undefined ? undefined : JSON.stringify(init.body),
      cache: 'no-store',
    });
  } catch {
    throw new UsersApiError('NETWORK', 'Không kết nối được máy chủ API (dev: có chạy `go run ./cmd/server` chưa?)', 0, '');
  }

  let env: Envelope<T>;
  try {
    env = (await response.json()) as Envelope<T>;
  } catch {
    throw new UsersApiError('MALFORMED', 'Phản hồi không phải JSON hợp lệ', response.status, '');
  }

  if (!response.ok || env.code !== 'SUCCESS') {
    throw new UsersApiError(env.code || 'UNKNOWN', env.message || 'Không rõ nguyên do', response.status, env.trace_id);
  }
  return { data: env.data, meta: env.meta };
}

// ── DTO (khớp `internal/delivery/http/user_handler.go`) ───────────────────────

export interface BackofficeUser {
  id: string;
  username: string;
  full_name: string;
  email: string;
  phone: string;
  role: string;
  status: string;
  staff_code?: string;
  account_code?: string;
  department?: string;
  cccd?: string;
  last_login_at?: string;
  failed_login_count: number;
  creator_id: string;
  created_at: string;
  updated_at: string;
}

export interface FunctionalGroupRef {
  id: string;
  group_code: string;
  group_name: string;
  description: string;
  status: string;
  maker_id: string;
}

export interface UserDetail {
  user: BackofficeUser;
  groups: FunctionalGroupRef[];
}

/** UserListItem giữ nguyên shape mà `users/page.tsx` đang render — adapter
 *  `toListItem` đổi từ API sang shape này nên table không phải sửa một dòng. */
export interface UserListItem {
  id: string;
  username: string;
  full_name: string;
  email: string;
  phone: string;
  role: string;
  status: string;
  account_code: string;
  department: string;
  cccd: string;
  func_groups: string[];
  careby_groups: string[];
  last_login?: string;
}

export function toListItem(u: BackofficeUser, groups: FunctionalGroupRef[] = []): UserListItem {
  return {
    id: u.id,
    username: u.username,
    full_name: u.full_name,
    email: u.email,
    phone: u.phone ?? '',
    role: u.role,
    status: u.status,
    account_code: u.account_code ?? '',
    department: u.department ?? '',
    cccd: u.cccd ?? '',
    func_groups: groups.map((g) => g.group_code),
    // Trang users không có cột/modal careby (xem page.tsx) nên luôn rỗng —
    // không mất UI nào. Gán careby nằm ở trang functional-groups/careby.
    careby_groups: [],
    last_login: u.last_login_at,
  };
}

// ── API funcs ─────────────────────────────────────────────────────────────────

export async function listUsers(
  params: { role?: string; status?: string; q?: string; page?: number; limit?: number },
  userId?: string,
): Promise<{ users: BackofficeUser[]; meta?: ApiMeta }> {
  const qs = new URLSearchParams();
  if (params.role) qs.set('role', params.role);
  if (params.status) qs.set('status', params.status);
  if (params.q) qs.set('q', params.q);
  qs.set('page', String(params.page ?? 1));
  qs.set('limit', String(params.limit ?? 200));
  const { data, meta } = await usersFetch<BackofficeUser[]>(`?${qs.toString()}`, { userId });
  return { users: data, meta };
}

export interface CreateUserInput {
  username: string;
  full_name: string;
  email: string;
  phone?: string;
  role?: string;
  status?: string;
  staff_code?: string;
  account_code?: string;
  department?: string;
  cccd?: string;
}

export async function createUser(input: CreateUserInput, userId?: string): Promise<UserDetail> {
  const { data } = await usersFetch<UserDetail>('', { method: 'POST', body: input, userId });
  return data;
}

export async function getUser(id: string, userId?: string): Promise<UserDetail> {
  const { data } = await usersFetch<UserDetail>(`/${encodeURIComponent(id)}`, { userId });
  return data;
}

export type UpdateUserInput = Partial<Omit<CreateUserInput, 'username'>>;

export async function updateUser(id: string, input: UpdateUserInput, userId?: string): Promise<UserDetail> {
  const { data } = await usersFetch<UserDetail>(`/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: input,
    userId,
  });
  return data;
}

export async function deleteUser(id: string, userId?: string): Promise<{ deleted_id: string }> {
  const { data } = await usersFetch<{ deleted_id: string }>(`/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    userId,
  });
  return data;
}

export async function assignGroups(id: string, groupIds: string[], userId?: string): Promise<UserDetail> {
  const { data } = await usersFetch<UserDetail>(`/${encodeURIComponent(id)}/groups`, {
    method: 'POST',
    body: { group_ids: groupIds },
    userId,
  });
  return data;
}

export async function listGroups(userId?: string): Promise<FunctionalGroupRef[]> {
  const { data } = await usersFetch<FunctionalGroupRef[]>('', { userId, base: GROUPS_API });
  return data;
}
