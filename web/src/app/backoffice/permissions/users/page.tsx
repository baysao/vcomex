'use client';

import React, { useEffect, useState } from 'react';
import { useBackoffice } from '../../context';
import { UserForm, UserFormData } from '@/components/backoffice/UserForm';
import {
  UsersApiError,
  assignGroups,
  createUser,
  deleteUser,
  getUser,
  listGroups,
  listUsers,
  toListItem,
  updateUser,
  type FunctionalGroupRef,
  type UserListItem,
} from '@/lib/usersApi';

function errText(err: unknown): string {
  if (err instanceof UsersApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}

export default function UserManagementPage() {
  const { currentUserId } = useBackoffice();
  // 09-14: nguồn thật từ API thay cho INITIAL_USERS mock (đã xóa).
  const [users, setUsers] = useState<UserListItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [groupsDir, setGroupsDir] = useState<FunctionalGroupRef[]>([]);
  const [showCreateForm, setShowCreateForm] = useState(false);
  const [editingUser, setEditingUser] = useState<UserListItem | null>(null);
  const [deletingUser, setDeletingUser] = useState<UserListItem | null>(null);
  const [assigningUser, setAssigningUser] = useState<UserListItem | null>(null);
  const [assignGroupsDraft, setAssignGroupsDraft] = useState<string[]>([]);
  const [assignDropOpen, setAssignDropOpen] = useState(false);
  const [colFilter, setColFilter] = useState({ status: '', code: '', name: '', username: '', dept: '', cccd: '', phone: '', email: '' });
  const [page, setPage] = useState(1);
  const PAGE_SIZE = 10;
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  const refresh = async () => {
    try {
      const [dir, { users: list }] = await Promise.all([
        listGroups(currentUserId),
        listUsers({ limit: 200 }, currentUserId),
      ]);
      setGroupsDir(dir);
      // Nhóm của từng user lấy ở modal Gán (getUser) để tránh N+1 lúc load bảng.
      setUsers(list.map((u) => toListItem(u)));
      setLoadError(null);
    } catch (err) {
      setLoadError(errText(err));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void refresh();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const handleCreateUser = async (data: UserFormData) => {
    try {
      await createUser(
        {
          username: data.username,
          full_name: data.fullName,
          email: data.email,
          phone: data.phone,
          role: data.role,
          status: data.status,
          account_code: data.accountCode,
          department: data.department,
          cccd: data.cccd,
        },
        currentUserId,
      );
      setShowCreateForm(false);
      setMessage({ text: `Đã khởi tạo tài khoản người dùng ${data.username}`, type: 'success' });
      await refresh();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  const handleUpdateUser = async (data: UserFormData) => {
    if (!editingUser) return;
    try {
      await updateUser(
        editingUser.id,
        {
          full_name: data.fullName,
          email: data.email,
          phone: data.phone,
          role: data.role,
          status: data.status,
          account_code: data.accountCode,
          department: data.department,
          cccd: data.cccd,
        },
        currentUserId,
      );
      setEditingUser(null);
      setMessage({ text: `Đã cập nhật người dùng ${data.username}`, type: 'success' });
      await refresh();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  const handleDeleteUser = async () => {
    if (!deletingUser) return;
    try {
      await deleteUser(deletingUser.id, currentUserId);
      setMessage({ text: `Đã xóa người dùng ${deletingUser.username}`, type: 'success' });
      setDeletingUser(null);
      await refresh();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  const openAssignGroups = async (u: UserListItem) => {
    // Nạp nhóm thật từ server để draft khớp backend (tránh mock cũ).
    try {
      const detail = await getUser(u.id, currentUserId);
      setAssigningUser(toListItem(detail.user, detail.groups));
      setAssignGroupsDraft(detail.groups.map((g) => g.group_code));
    } catch {
      setAssigningUser(u);
      setAssignGroupsDraft([...u.func_groups]);
    }
    setAssignDropOpen(false);
  };

  const saveAssignGroups = async () => {
    if (!assigningUser) return;
    try {
      const codeToId = new Map(groupsDir.map((g) => [g.group_code, g.id]));
      const ids = assignGroupsDraft
        .map((code) => codeToId.get(code))
        .filter((id): id is string => !!id);
      await assignGroups(assigningUser.id, ids, currentUserId);
      setMessage({ text: `Đã gán ${assignGroupsDraft.length} nhóm quyền cho ${assigningUser.username}`, type: 'success' });
      setAssigningUser(null);
      await refresh();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  const FUNC_GROUP_CODES = groupsDir.map((g) => g.group_code);

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div>
          <div className="bo-crumb">
            <span>Phân quyền</span>
            <span>/</span>
            <span className="bo-sub-sm">Quản Lý Người Sử Dụng</span>
          </div>
          <h2 style={{ margin: 0, fontSize: 18, color: '#fcd535' }}>Quản Lý Người Sử Dụng (Users)</h2>
          <p style={{ margin: '4px 0 0', fontSize: 12, color: '#848e9c' }}>
            Quản lý tài khoản đăng nhập, gán vai trò RBAC, nhóm quyền chức năng và nhóm Careby (HDSD Section 2.9.3)
          </p>
        </div>
        <button
          onClick={() => setShowCreateForm(true)}
          disabled={loading}
          style={{
            padding: '8px 16px',
            background: '#fcd535',
            border: 'none',
            borderRadius: 4,
            color: '#0b0e11',
            fontWeight: 600,
            cursor: loading ? 'not-allowed' : 'pointer',
            opacity: loading ? 0.5 : 1,
            fontSize: 13,
          }}
        >
          + Tạo Người Dùng Mới
        </button>
      </div>

      {message && (
        <div style={{
          padding: '10px 14px',
          borderRadius: 4,
          background: message.type === 'success' ? 'rgba(14,203,129,0.15)' : 'rgba(246,70,93,0.15)',
          border: message.type === 'success' ? '1px solid #0ecb81' : '1px solid #f6465d',
          color: message.type === 'success' ? '#0ecb81' : '#f6465d',
          fontSize: 13,
        }}>
          {message.text}
        </div>
      )}

      {loading && (
        <div style={{ padding: '24px', textAlign: 'center', fontSize: 13, color: '#848e9c' }}>
          Đang tải danh sách người dùng…
        </div>
      )}

      {loadError && !loading && (
        <div style={{
          padding: '10px 14px',
          borderRadius: 4,
          background: 'rgba(246,70,93,0.15)',
          border: '1px solid #f6465d',
          color: '#f6465d',
          fontSize: 13,
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
        }}>
          <span>{loadError}</span>
          <button
            onClick={() => { setLoading(true); void refresh(); }}
            style={{ padding: '4px 12px', background: 'transparent', border: '1px solid #f6465d', color: '#f6465d', borderRadius: 4, fontSize: 12, cursor: 'pointer' }}
          >
            Thử lại
          </button>
        </div>
      )}

      {/* Modal Create User Form */}
      {showCreateForm && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <UserForm
            title="Tạo Người Sử Dụng Mới"
            onSubmit={handleCreateUser}
            onCancel={() => setShowCreateForm(false)}
          />
        </div>
      )}

      {/* Modal Edit User */}
      {editingUser && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <UserForm
            title={`Sửa Người Sử Dụng ${editingUser.username}`}
            initialData={{
              username: editingUser.username,
              fullName: editingUser.full_name,
              email: editingUser.email,
              phone: editingUser.phone,
              role: editingUser.role,
              status: editingUser.status,
            }}
            onSubmit={handleUpdateUser}
            onCancel={() => setEditingUser(null)}
          />
        </div>
      )}

      {/* Modal Delete Confirm */}
      {deletingUser && (
        <div className="modal-overlay" onClick={() => setDeletingUser(null)}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <h3 className="bo-title">Xác nhận Xóa Người Sử Dụng</h3>
            <div className="bo-micro" style={{ marginBottom: 16 }}>
              Xóa tài khoản <strong className="bo-strong">{deletingUser.username}</strong> — {deletingUser.full_name}?
            </div>
            <div className="bo-row">
              <button onClick={() => setDeletingUser(null)} className="bo-btn is-sm is-ghost">Đóng</button>
              <button onClick={handleDeleteUser} className="bo-btn is-sm is-danger">Chấp nhận xóa</button>
            </div>
          </div>
        </div>
      )}

      {/* Modal Assign Groups (chip multi-select) */}
      {assigningUser && (() => {
        const allOn = FUNC_GROUP_CODES.every((g) => assignGroupsDraft.includes(g));
        const toggleAll = () => {
          setAssignGroupsDraft(allOn ? [] : [...FUNC_GROUP_CODES]);
        };
        const toggleOne = (g: string) => {
          setAssignGroupsDraft(
            assignGroupsDraft.includes(g)
              ? assignGroupsDraft.filter((x) => x !== g)
              : [...assignGroupsDraft, g]
          );
        };
        return (
          <div className="modal-overlay" onClick={() => { setAssigningUser(null); setAssignDropOpen(false); }}>
            <div className="modal-card" onClick={(e) => e.stopPropagation()}>
              <h3 className="bo-title">Gán nhóm cho user</h3>
              <div style={{ marginBottom: 8 }}>
                <label className="bo-label">Nhóm quyền *</label>
                <div
                  onClick={() => setAssignDropOpen(!assignDropOpen)}
                  style={{
                    display: 'flex', flexWrap: 'wrap', gap: 6, alignItems: 'center',
                    padding: '8px 12px', background: '#0b0e11',
                    border: '1px solid #2b3139', borderRadius: 4, cursor: 'pointer',
                    minHeight: 38,
                  }}
                >
                  {assignGroupsDraft.length === 0 && (
                    <span className="bo-sub-sm">Chọn nhóm quyền...</span>
                  )}
                  {assignGroupsDraft.map((g) => (
                    <span
                      key={g}
                      style={{
                        padding: '3px 8px', fontSize: 12, fontWeight: 600,
                        background: '#000000', color: '#ffffff',
                        border: '1px solid #2b3139', borderRadius: 4,
                      }}
                    >
                      {g}
                    </span>
                  ))}
                  <span style={{ marginLeft: 'auto', color: '#848e9c', fontSize: 12 }}>▾</span>
                </div>
              </div>
              {assignDropOpen && (
                <div className="bo-well bo-stack-2xs" style={{ marginBottom: 8 }}>
                  <label className="bo-row">
                    <input
                      type="checkbox"
                      checked={allOn}
                      onChange={toggleAll}
                      className="bo-check"
                    />
                    <span className="bo-sub-sm">Chọn tất cả</span>
                  </label>
                  {FUNC_GROUP_CODES.map((g) => (
                    <div
                      key={g}
                      onClick={() => toggleOne(g)}
                      className="bo-row"
                      style={{ cursor: 'pointer', justifyContent: 'space-between' }}
                    >
                      <span className="bo-sub-sm">{g}</span>
                      {assignGroupsDraft.includes(g) && (
                        <span style={{ color: '#3b82f6', fontWeight: 700 }}>✓</span>
                      )}
                    </div>
                  ))}
                </div>
              )}
              <div className="bo-row">
                <button onClick={() => { setAssigningUser(null); setAssignDropOpen(false); }} className="bo-btn is-sm is-ghost">Đóng</button>
                <button onClick={() => { saveAssignGroups(); setAssignDropOpen(false); }} className="bo-btn is-sm is-ok">Chấp nhận</button>
              </div>
            </div>
          </div>
        );
      })()}

      {/* Users Table List */}
      <div style={{ background: '#1e2329', border: '1px solid #2b3139', borderRadius: 8, overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, fontVariantNumeric: 'tabular-nums' }}>
          <thead>
            <tr style={{ background: '#14181d', borderBottom: '1px solid #2b3139', color: '#848e9c', textAlign: 'left' }}>
              <th style={{ padding: '12px' }}>Thao tác</th>
              <th style={{ padding: '12px' }}>Trạng thái</th>
              <th style={{ padding: '12px' }}>Mã tài khoản</th>
              <th style={{ padding: '12px' }}>Họ tên</th>
              <th style={{ padding: '12px' }}>Tên đăng nhập</th>
              <th style={{ padding: '12px' }}>Phòng ban</th>
              <th style={{ padding: '12px' }}>Số CCCD</th>
              <th style={{ padding: '12px' }}>Số điện thoại</th>
              <th style={{ padding: '12px' }}>Email</th>
            </tr>
            <tr style={{ borderBottom: '1px solid #2b3139' }}>
              <th style={{ padding: '6px 12px' }} />
              {(
                [
                  ['status', colFilter.status],
                  ['code', colFilter.code],
                  ['name', colFilter.name],
                  ['username', colFilter.username],
                  ['dept', colFilter.dept],
                  ['cccd', colFilter.cccd],
                  ['phone', colFilter.phone],
                  ['email', colFilter.email],
                ] as [string, string][]
              ).map(([key, val], i) => (
                <th key={i} style={{ padding: '6px 12px' }}>
                  <input
                    type="text"
                    value={val}
                    onChange={(e) => {
                      setColFilter({ ...colFilter, [key]: e.target.value });
                      setPage(1);
                    }}
                    placeholder="🔍"
                    style={{
                      width: '100%', padding: '4px 8px', fontSize: 12,
                      background: '#0b0e11', border: '1px solid #2b3139',
                      borderRadius: 4, color: '#eaecef',
                    }}
                  />
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {(() => {
              const rows = users.filter((u) => {
                const q = (s: string) => s.toLowerCase();
                return (
                  (!colFilter.status || q(u.status).includes(q(colFilter.status))) &&
                  (!colFilter.code || q(u.account_code).includes(q(colFilter.code))) &&
                  (!colFilter.name || q(u.full_name).includes(q(colFilter.name))) &&
                  (!colFilter.username || q(u.username).includes(q(colFilter.username))) &&
                  (!colFilter.dept || q(u.department).includes(q(colFilter.dept))) &&
                  (!colFilter.cccd || q(u.cccd).includes(q(colFilter.cccd))) &&
                  (!colFilter.phone || q(u.phone).includes(q(colFilter.phone))) &&
                  (!colFilter.email || q(u.email).includes(q(colFilter.email)))
                );
              });
              const totalPages = Math.max(1, Math.ceil(rows.length / PAGE_SIZE));
              const cur = Math.min(page, totalPages);
              const pageRows = rows.slice((cur - 1) * PAGE_SIZE, cur * PAGE_SIZE);
              return (
                <>
                  {pageRows.map((u) => (
                    <tr key={u.id} style={{ borderBottom: '1px solid #2b3139' }}>
                      <td style={{ padding: '12px' }}>
                        <div style={{ display: 'flex', gap: 6 }}>
                          <button
                            onClick={() => openAssignGroups(u)}
                            title="Nhóm"
                            style={{ padding: '4px 8px', background: 'rgba(14,203,129,0.15)', border: 'none', color: '#0ecb81', borderRadius: 4, fontSize: 11, fontWeight: 700, cursor: 'pointer' }}
                          >
                            Nhóm
                          </button>
                          <button
                            onClick={() => setEditingUser(u)}
                            title="Sửa"
                            style={{ padding: '4px 8px', background: 'transparent', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4, fontSize: 11, cursor: 'pointer' }}
                          >
                            ✎
                          </button>
                          <button
                            onClick={() => setDeletingUser(u)}
                            title="Xóa"
                            style={{ padding: '4px 8px', background: 'rgba(246,70,93,0.15)', border: 'none', color: '#f6465d', borderRadius: 4, fontSize: 11, cursor: 'pointer' }}
                          >
                            🗑
                          </button>
                        </div>
                      </td>
                      <td style={{ padding: '12px' }}>
                        <span style={{
                          padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                          background: 'rgba(14,203,129,0.15)', color: '#0ecb81',
                        }}>
                          {u.status === 'ACTIVE' ? 'Hoàn tất' : u.status}
                        </span>
                      </td>
                      <td style={{ padding: '12px', fontWeight: 600 }}>{u.account_code}</td>
                      <td style={{ padding: '12px', color: '#eaecef' }}>{u.full_name}</td>
                      <td style={{ padding: '12px', fontWeight: 600, color: '#fcd535' }}>{u.username}</td>
                      <td style={{ padding: '12px', color: '#848e9c' }}>{u.department || '–'}</td>
                      <td style={{ padding: '12px' }}>{u.cccd || '–'}</td>
                      <td style={{ padding: '12px' }}>{u.phone}</td>
                      <td style={{ padding: '12px', color: '#848e9c', fontSize: 12 }}>{u.email}</td>
                    </tr>
                  ))}
                  <tr>
                    <td colSpan={9} style={{ padding: '10px 12px', textAlign: 'right', fontSize: 12, color: '#848e9c' }}>
                      Trang {cur} / {totalPages} (Tổng: {rows.length})
                      {' '}
                      <button disabled={cur <= 1} onClick={() => setPage(cur - 1)} style={{ marginLeft: 8, background: 'transparent', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4, cursor: cur <= 1 ? 'not-allowed' : 'pointer', opacity: cur <= 1 ? 0.4 : 1 }}>‹</button>
                      {' '}
                      <button disabled={cur >= totalPages} onClick={() => setPage(cur + 1)} style={{ background: 'transparent', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4, cursor: cur >= totalPages ? 'not-allowed' : 'pointer', opacity: cur >= totalPages ? 0.4 : 1 }}>›</button>
                    </td>
                  </tr>
                </>
              );
            })()}
          </tbody>
        </table>
      </div>
    </div>
  );
}
