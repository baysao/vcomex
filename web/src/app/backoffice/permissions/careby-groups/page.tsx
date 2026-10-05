'use client';

import React, { useCallback, useEffect, useState } from 'react';
import { useBackoffice } from '../../context';
import { GroupForm, GroupFormData } from '@/components/backoffice/GroupForm';
import {
  assignCarebyGroupUsers,
  createCarebyGroup,
  getCarebyGroupUserIds,
  listCarebyGroups,
  toCarebyGroupItem,
  type CarebyGroupItem,
} from '@/lib/carebyApi';
import { listUsers, type BackofficeUser } from '@/lib/usersApi';

export default function CarebyGroupsPage() {
  const { currentUserId } = useBackoffice();
  const [groups, setGroups] = useState<CarebyGroupItem[]>([]);
  const [showCreateForm, setShowCreateForm] = useState(false);
  const [selectedGroupUsers, setSelectedGroupUsers] = useState<CarebyGroupItem | null>(null);
  const [allUsers, setAllUsers] = useState<BackofficeUser[]>([]);
  const [pickedUserIds, setPickedUserIds] = useState<string[]>([]);
  const [savingMembers, setSavingMembers] = useState(false);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);
  const [loading, setLoading] = useState(true);

  // 09-21: đọc từ API thật. user_count cần gọi thêm endpoint users của từng
  // nhóm, nên tải danh sách trước rồi đếm — nhóm careby là danh mục nhỏ.
  const loadGroups = useCallback(async () => {
    setLoading(true);
    try {
      const list = await listCarebyGroups({}, currentUserId);
      const items = await Promise.all(
        list.map(async (g) => {
          const ids = await getCarebyGroupUserIds(g.id, currentUserId);
          return toCarebyGroupItem(g, ids.length);
        }),
      );
      setGroups(items);
      setMessage(null);
    } catch (err) {
      setMessage({ text: err instanceof Error ? err.message : 'Lỗi tải danh sách nhóm Careby', type: 'error' });
    } finally {
      setLoading(false);
    }
  }, [currentUserId]);

  useEffect(() => {
    void loadGroups();
  }, [loadGroups]);

  const handleOpenMembers = async (group: CarebyGroupItem) => {
    try {
      // Tải cả danh sách cán bộ trong nhóm và danh sách user để chọn.
      const [memberIds, users] = await Promise.all([
        getCarebyGroupUserIds(group.id, currentUserId),
        listUsers({ limit: 200 }, currentUserId),
      ]);
      setPickedUserIds(memberIds);
      setAllUsers(users.users);
      setSelectedGroupUsers({ ...group, user_count: memberIds.length });
    } catch (err) {
      setMessage({
        text: err instanceof Error ? err.message : 'Lỗi tải danh sách cán bộ',
        type: 'error',
      });
    }
  };

  const handleSaveMembers = async () => {
    if (!selectedGroupUsers) return;
    setSavingMembers(true);
    try {
      await assignCarebyGroupUsers(selectedGroupUsers.id, pickedUserIds, currentUserId);
      setSelectedGroupUsers(null);
      setMessage({
        text: `Đã cập nhật ${pickedUserIds.length} cán bộ cho nhóm ${selectedGroupUsers.group_code}`,
        type: 'success',
      });
      await loadGroups();
    } catch (err) {
      setMessage({
        text: err instanceof Error ? err.message : 'Lỗi gán cán bộ',
        type: 'error',
      });
    } finally {
      setSavingMembers(false);
    }
  };

  const handleCreateGroup = async (data: GroupFormData) => {
    try {
      const created = await createCarebyGroup(
        {
          group_code: data.groupCode,
          group_name: data.groupName,
          description: data.description,
        },
        currentUserId,
      );
      setShowCreateForm(false);
      setMessage({ text: `Đã khởi tạo Nhóm Careby ${created.group_code}`, type: 'success' });
      await loadGroups();
    } catch (err) {
      setMessage({ text: err instanceof Error ? err.message : 'Lỗi tạo nhóm Careby', type: 'error' });
    }
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div>
          <div className="bo-crumb">
            <span>Phân quyền</span>
            <span>/</span>
            <span className="bo-sub-sm">Nhóm Careby</span>
          </div>
          <h2 style={{ margin: 0, fontSize: 18, color: '#fcd535' }}>Quản Lý Nhóm Khách Hàng Careby</h2>
          <p style={{ margin: '4px 0 0', fontSize: 12, color: '#848e9c' }}>
            Phân nhóm môi giới / giao dịch viên quản lý danh mục tài khoản khách hàng (HDSD Section 2.9.2)
          </p>
        </div>
        <button
          onClick={() => setShowCreateForm(true)}
          style={{
            padding: '8px 16px',
            background: '#fcd535',
            border: 'none',
            borderRadius: 4,
            color: '#0b0e11',
            fontWeight: 600,
            cursor: 'pointer',
            fontSize: 13,
          }}
        >
          + Tạo Nhóm Careby Mới
        </button>
      </div>

      {message && (
        <div style={{
          padding: '10px 14px',
          borderRadius: 4,
          background: message.type === 'error' ? 'rgba(240,80,80,0.15)' : 'rgba(14,203,129,0.15)',
          border: `1px solid ${message.type === 'error' ? '#f05050' : '#0ecb81'}`,
          color: message.type === 'error' ? '#f05050' : '#0ecb81',
          fontSize: 13,
        }}>
          {message.text}
        </div>
      )}

      {/* Modal Create Form */}
      {showCreateForm && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <GroupForm
            title="Tạo Nhóm Careby Khách Hàng Mới"
            typeLabel="Nhóm Careby"
            onSubmit={handleCreateGroup}
            onCancel={() => setShowCreateForm(false)}
          />
        </div>
      )}

      {/* Modal gán cán bộ vào nhóm careby */}
      {selectedGroupUsers && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <div style={{ background: '#1e2329', border: '1px solid #2b3139', borderRadius: 8, padding: 20, width: 520, maxWidth: '90vw' }}>
            <h3 style={{ margin: '0 0 4px', fontSize: 15, color: '#fcd535' }}>
              Gán cán bộ — {selectedGroupUsers.group_code}
            </h3>
            <p style={{ margin: '0 0 14px', fontSize: 12, color: '#848e9c' }}>
              Đã chọn {pickedUserIds.length}/{allUsers.length} cán bộ. Bấm “Lưu” để gán danh sách này.
            </p>
            <div style={{ maxHeight: 300, overflowY: 'auto', border: '1px solid #2b3139', borderRadius: 4 }}>
              {allUsers.length === 0 && (
                <div style={{ padding: 16, textAlign: 'center', color: '#848e9c', fontSize: 12 }}>
                  Chưa có cán bộ nào trong danh sách người dùng.
                </div>
              )}
              {allUsers.map((u) => {
                const checked = pickedUserIds.includes(u.id);
                return (
                  <label
                    key={u.id}
                    style={{
                      display: 'flex', alignItems: 'center', gap: 10, padding: '9px 12px',
                      borderBottom: '1px solid #2b3139', cursor: 'pointer', fontSize: 13,
                    }}
                  >
                    <input
                      type="checkbox"
                      checked={checked}
                      onChange={(e) =>
                        setPickedUserIds((prev) =>
                          e.target.checked ? [...prev, u.id] : prev.filter((id) => id !== u.id),
                        )
                      }
                    />
                    <span style={{ color: '#eaecef', fontWeight: 600 }}>{u.username}</span>
                    <span style={{ color: '#848e9c', fontSize: 12 }}>{u.full_name}</span>
                    <span style={{ marginLeft: 'auto', color: '#848e9c', fontSize: 11 }}>{u.role}</span>
                  </label>
                );
              })}
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10, marginTop: 16 }}>
              <button
                onClick={() => setSelectedGroupUsers(null)}
                style={{ padding: '7px 14px', background: 'transparent', border: '1px solid #2b3139', color: '#848e9c', borderRadius: 4, cursor: 'pointer', fontSize: 12 }}
              >
                Huỷ
              </button>
              <button
                onClick={() => void handleSaveMembers()}
                disabled={savingMembers}
                style={{
                  padding: '7px 14px', background: '#fcd535', border: 'none', borderRadius: 4,
                  color: '#0b0e11', fontWeight: 600, cursor: savingMembers ? 'wait' : 'pointer',
                  fontSize: 12, opacity: savingMembers ? 0.6 : 1,
                }}
              >
                {savingMembers ? 'Đang lưu…' : 'Lưu'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Table List */}
      <div style={{ background: '#1e2329', border: '1px solid #2b3139', borderRadius: 8, overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, fontVariantNumeric: 'tabular-nums' }}>
          <thead>
            <tr style={{ background: '#14181d', borderBottom: '1px solid #2b3139', color: '#848e9c', textAlign: 'left' }}>
              <th style={{ padding: '12px' }}>Mã Nhóm Careby</th>
              <th style={{ padding: '12px' }}>Tên Nhóm</th>
              <th style={{ padding: '12px' }}>Mô Tả</th>
              <th style={{ padding: '12px' }}>Số Người Sử Dụng</th>
              <th style={{ padding: '12px' }}>Trạng Thái</th>
              <th style={{ padding: '12px' }}>Người Tạo</th>
              <th style={{ padding: '12px', textAlign: 'right' }}>Thao Tác</th>
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Đang tải nhóm Careby…
                </td>
              </tr>
            )}
            {!loading && groups.length === 0 && (
              <tr>
                <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Chưa có nhóm Careby nào. Bấm “+ Tạo Nhóm Careby Mới” để tạo nhóm đầu tiên.
                </td>
              </tr>
            )}
            {!loading && groups.map((g) => (
              <tr key={g.id} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: '12px', fontWeight: 600, color: '#fcd535' }}>{g.group_code}</td>
                <td style={{ padding: '12px', color: '#eaecef' }}>{g.group_name}</td>
                <td style={{ padding: '12px', color: '#848e9c', fontSize: 12 }}>{g.description}</td>
                <td style={{ padding: '12px', color: '#eaecef' }}>{g.user_count} cán bộ</td>
                <td style={{ padding: '12px' }}>
                  <span style={{
                    padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                    background: 'rgba(14,203,129,0.15)', color: '#0ecb81',
                  }}>
                    {g.status}
                  </span>
                </td>
                <td style={{ padding: '12px', fontSize: 12, color: '#848e9c' }}>{g.maker_id}</td>
                <td style={{ padding: '12px', textAlign: 'right' }}>
                  <button
                    onClick={() => void handleOpenMembers(g)}
                    style={{ padding: '4px 10px', background: 'rgba(252,213,53,0.1)', border: '1px solid #fcd535', color: '#fcd535', borderRadius: 4, fontSize: 11, cursor: 'pointer' }}
                  >
                    Gán Cán Bộ
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
