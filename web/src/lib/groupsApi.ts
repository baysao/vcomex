/**
 * 09-16 — Client REST cho Nhóm Quyền Chức Năng (EPC-06, HDSD 2.9.1).
 *
 * Tái dùng `usersFetch`/`UsersApiError` của `usersApi.ts` (truyền `base`) —
 * KHÔNG viết fetch/envelope mới. Một pattern duy nhất cho cả phân hệ.
 */

import { usersFetch, type BackofficeUser } from './usersApi';

export const GROUPS_API = '/api/v1/backoffice/permission-groups';

// ── DTO (khớp `internal/delivery/http/groups_handler.go`) ─────────────────────

export interface FunctionalGroup {
  id: string;
  group_code: string;
  group_name: string;
  description: string;
  status: 'PENDING' | 'ACTIVE' | 'REJECTED' | 'INACTIVE';
  maker_id: string;
  checker_id?: string;
  version_id: number;
  created_at: string;
  updated_at: string;
}

export interface GroupPermission {
  group_id: string;
  function_code: string;
  action: string;
  allowed: boolean;
  created_at: string;
}

/** FuncGroupItem giữ nguyên shape mà functional-groups/page.tsx đang render. */
export interface FuncGroupItem {
  id: string;
  group_code: string;
  group_name: string;
  description: string;
  status: 'PENDING' | 'ACTIVE' | 'REJECTED' | 'INACTIVE';
  maker_id: string;
  checker_id?: string;
  user_count: number;
}

export function toGroupItem(g: FunctionalGroup, userCount: number): FuncGroupItem {
  return {
    id: g.id,
    group_code: g.group_code,
    group_name: g.group_name,
    description: g.description ?? '',
    status: g.status,
    maker_id: g.maker_id,
    checker_id: g.checker_id,
    user_count: userCount,
  };
}

// ── API funcs ─────────────────────────────────────────────────────────────────

export async function listGroups(params: { status?: string } = {}, userId?: string): Promise<FunctionalGroup[]> {
  const qs = new URLSearchParams();
  if (params.status) qs.set('status', params.status);
  const suffix = qs.toString() ? `?${qs.toString()}` : '';
  const { data } = await usersFetch<FunctionalGroup[]>(suffix, { userId, base: GROUPS_API });
  return data;
}

export interface CreateGroupInput {
  group_code: string;
  group_name: string;
  description?: string;
}

export async function createGroup(input: CreateGroupInput, userId?: string): Promise<FunctionalGroup> {
  const { data } = await usersFetch<FunctionalGroup>('', { method: 'POST', body: input, userId, base: GROUPS_API });
  return data;
}

export async function getGroup(id: string, userId?: string): Promise<FunctionalGroup> {
  const { data } = await usersFetch<FunctionalGroup>(`/${encodeURIComponent(id)}`, { userId, base: GROUPS_API });
  return data;
}

export interface UpdateGroupInput {
  group_name?: string;
  description?: string;
}

export async function updateGroup(id: string, input: UpdateGroupInput, userId?: string): Promise<FunctionalGroup> {
  const { data } = await usersFetch<FunctionalGroup>(`/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: GROUPS_API,
  });
  return data;
}

export async function deleteGroup(id: string, userId?: string): Promise<{ deleted_id: string }> {
  const { data } = await usersFetch<{ deleted_id: string }>(`/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    userId,
    base: GROUPS_API,
  });
  return data;
}

export async function approveGroup(id: string, userId?: string): Promise<FunctionalGroup> {
  const { data } = await usersFetch<FunctionalGroup>(`/${encodeURIComponent(id)}/approve`, {
    method: 'POST',
    userId,
    base: GROUPS_API,
  });
  return data;
}

export async function rejectGroup(id: string, userId?: string): Promise<FunctionalGroup> {
  const { data } = await usersFetch<FunctionalGroup>(`/${encodeURIComponent(id)}/reject`, {
    method: 'POST',
    userId,
    base: GROUPS_API,
  });
  return data;
}

export async function getGroupPermissions(id: string, userId?: string): Promise<GroupPermission[]> {
  const { data } = await usersFetch<GroupPermission[]>(`/${encodeURIComponent(id)}/permissions`, {
    userId,
    base: GROUPS_API,
  });
  return data;
}

export async function getGroupUserIds(id: string, userId?: string): Promise<string[]> {
  const { data } = await usersFetch<string[]>(`/${encodeURIComponent(id)}/users`, {
    userId,
    base: GROUPS_API,
  });
  return data;
}

export async function assignGroupUsers(id: string, userIds: string[], userId?: string): Promise<string[]> {
  const { data } = await usersFetch<string[]>(`/${encodeURIComponent(id)}/users`, {
    method: 'POST',
    body: { user_ids: userIds },
    userId,
    base: GROUPS_API,
  });
  return data;
}

export type { BackofficeUser };
