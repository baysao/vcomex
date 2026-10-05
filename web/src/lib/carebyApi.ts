/**
 * 09-21 - Client REST cho Nhóm Careby (EPC-06, HDSD 2.9.2).
 *
 * Dùng lại `usersFetch`/`UsersApiError` của `usersApi.ts` (truyền `base`) -
 * KHÔNG viết fetch/envelope mới, nên Bearer token của phiên Backoffice đi kèm
 * giống các domain khác.
 *
 * Khác `groupsApi.ts` ở chỗ prefix là `/careby-groups` và KHÔNG có
 * approve/reject: bảng `careby_groups` không có `approved_at`/`rejected_at`
 * nên không ghi được maker-checker giống nhóm chức năng. Đừng thêm route
 * approve/reject cho careby nếu chưa đổi schema.
 */

import { usersFetch } from './usersApi';

export const CAREBY_API = '/api/v1/backoffice/careby-groups';

/** CarebyGroup khớp `internal/delivery/http/groups_handler.go` (CreateCarebyGroup). */
export interface CarebyGroup {
  id: string;
  group_code: string;
  group_name: string;
  description: string;
  status: 'PENDING' | 'ACTIVE' | 'REJECTED' | 'INACTIVE';
  maker_id: string;
  checker_id?: string;
  created_at: string;
  updated_at: string;
}

/** Giữ nguyên shape mà careby-groups/page.tsx đang render. */
export interface CarebyGroupItem {
  id: string;
  group_code: string;
  group_name: string;
  description: string;
  status: 'ACTIVE' | 'INACTIVE';
  maker_id: string;
  user_count: number;
}

export function toCarebyGroupItem(g: CarebyGroup, userCount: number): CarebyGroupItem {
  return {
    id: g.id,
    group_code: g.group_code,
    group_name: g.group_name,
    description: g.description ?? '',
    status: g.status === 'ACTIVE' ? 'ACTIVE' : 'INACTIVE',
    maker_id: g.maker_id,
    user_count: userCount,
  };
}

// ── API funcs ────────────────────────────────────────────────────────────────

export async function listCarebyGroups(
  params: { status?: string } = {},
  userId?: string,
): Promise<CarebyGroup[]> {
  const qs = new URLSearchParams();
  if (params.status) qs.set('status', params.status);
  const suffix = qs.toString() ? `?${qs.toString()}` : '';
  const { data } = await usersFetch<CarebyGroup[]>(suffix, { userId, base: CAREBY_API });
  return data;
}

export interface CreateCarebyGroupInput {
  group_code: string;
  group_name: string;
  description?: string;
}

export async function createCarebyGroup(
  input: CreateCarebyGroupInput,
  userId?: string,
): Promise<CarebyGroup> {
  const { data } = await usersFetch<CarebyGroup>('', {
    method: 'POST',
    body: input,
    userId,
    base: CAREBY_API,
  });
  return data;
}

export async function getCarebyGroup(id: string, userId?: string): Promise<CarebyGroup> {
  const { data } = await usersFetch<CarebyGroup>(`/${encodeURIComponent(id)}`, { userId, base: CAREBY_API });
  return data;
}

export interface UpdateCarebyGroupInput {
  group_name?: string;
  description?: string;
}

export async function updateCarebyGroup(
  id: string,
  input: UpdateCarebyGroupInput,
  userId?: string,
): Promise<CarebyGroup> {
  const { data } = await usersFetch<CarebyGroup>(`/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: CAREBY_API,
  });
  return data;
}

export async function deleteCarebyGroup(id: string, userId?: string): Promise<void> {
  await usersFetch<null>(`/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    userId,
    base: CAREBY_API,
  });
}

export async function getCarebyGroupUserIds(id: string, userId?: string): Promise<string[]> {
  const { data } = await usersFetch<string[]>(`/${encodeURIComponent(id)}/users`, {
    userId,
    base: CAREBY_API,
  });
  return data;
}

export async function assignCarebyGroupUsers(
  id: string,
  userIds: string[],
  userId?: string,
): Promise<string[]> {
  const { data } = await usersFetch<string[]>(`/${encodeURIComponent(id)}/users`, {
    method: 'POST',
    body: { user_ids: userIds },
    userId,
    base: CAREBY_API,
  });
  return data;
}