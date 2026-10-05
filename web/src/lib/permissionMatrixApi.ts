/**
 * 09-21 - Client REST cho ma trận quyền (EPC-06, HDSD 2.9.4).
 *
 * Đọc ma trận theo user hoặc theo nhóm mà không phải đi qua `/users/{id}`.
 * Route cũ `GET /users/{id}/matrix` vẫn còn nguyên cho client cũ.
 *
 * Quyết định 09-21 (option-a): API trả MÃ enum thô (`CUSTOMER_MGMT`, `VIEW`) và
 * nhãn tiếng Việt do `PermissionMatrix` ánh xạ. Lý do: 09-16 đã ghi trực tiếp
 * nhãn tiếng Việt vào DB nên không tra cứu được; đổi sang mã thô làm dữ liệu
 * đọc được ở mọi client. Plan này KHÔNG hoàn thiện việc chuyển dữ liệu cũ -
 * không đổi nhãn trong DB.
 */

import { usersFetch } from './usersApi';

export const MATRIX_API = '/api/v1/backoffice/permissions';

/** Cấu trúc ô khớp `MatrixCellData` của `components/backoffice/PermissionMatrix`. */
export interface PermissionMatrixCell {
  function_code: string;
  action: string;
  allowed: boolean;
  source: string;
  group_id?: string;
}

export interface PermissionMatrixRow {
  function_code: string;
  actions: Record<string, PermissionMatrixCell>;
}

export interface PermissionMatrix {
  target_type: 'USER' | 'GROUP';
  target_id: string;
  rows: Record<string, PermissionMatrixRow>;
}

/**
 * `rows` trả về dùng thẳng làm prop `rows` của `<PermissionMatrix>`: cùng
 * shape `{ [function_code]: { function_code, actions: { [action]: cell } } }`.
 */
export async function getPermissionMatrix(
  target: { userId?: string; groupId?: string },
  actingUserId?: string,
): Promise<PermissionMatrix> {
  const qs = new URLSearchParams();
  if (target.userId) qs.set('user_id', target.userId);
  if (target.groupId) qs.set('group_id', target.groupId);
  if (!qs.toString()) throw new Error('Cần user_id hoặc group_id');
  const { data } = await usersFetch<PermissionMatrix>(`/matrix?${qs.toString()}`, {
    userId: actingUserId,
    base: MATRIX_API,
  });
  return data;
}