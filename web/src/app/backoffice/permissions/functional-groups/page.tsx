'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';
import { GroupForm, GroupFormData } from '@/components/backoffice/GroupForm';
import { PermissionMatrix } from '@/components/backoffice/PermissionMatrix';

interface FuncGroupItem {
  id: string;
  group_code: string;
  group_name: string;
  description: string;
  status: 'PENDING' | 'ACTIVE' | 'REJECTED' | 'INACTIVE';
  maker_id: string;
  checker_id?: string;
  user_count: number;
}

const INITIAL_GROUPS: FuncGroupItem[] = [
  {
    id: 'fg_01',
    group_code: 'GRP_TRADING_OPS',
    group_name: 'Nhóm Vận Hành Giao Dịch',
    description: 'Có quyền xem sổ lệnh và đặt lệnh môi giới',
    status: 'ACTIVE',
    maker_id: 'maker_01',
    checker_id: 'checker_01',
    user_count: 5,
  },
  {
    id: 'fg_02',
    group_code: 'GRP_CASH_OPS',
    group_name: 'Nhóm Kế Toán Nộp Rút Tiền',
    description: 'Có quyền lập lệnh nộp/rút tiền và kiểm soát dòng tiền',
    status: 'PENDING',
    maker_id: 'maker_02',
    user_count: 2,
  },
  {
    id: 'fg_03',
    group_code: 'GRP_RISK_MGT',
    group_name: 'Nhóm Quản Trị Rủi Ro',
    description: 'Quyền xem trạng thái ký quỹ & kích hoạt cưỡng chế',
    status: 'ACTIVE',
    maker_id: 'maker_01',
    checker_id: 'checker_01',
    user_count: 3,
  },
];

const MOCK_USERS = [
  { id: 'usr_01', username: 'gdv_an', name: 'Nguyễn Văn An' },
  { id: 'usr_02', username: 'ksv_binh', name: 'Trần Văn Bình' },
  { id: 'usr_03', username: 'risk_cuong', name: 'Lê Văn Cường' },
];

export default function FunctionalGroupsPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [groups, setGroups] = useState<FuncGroupItem[]>(INITIAL_GROUPS);
  const [showCreateForm, setShowCreateForm] = useState(false);
  const [selectedGroupPerms, setSelectedGroupPerms] = useState<FuncGroupItem | null>(null);
  const [selectedGroupUsers, setSelectedGroupUsers] = useState<FuncGroupItem | null>(null);
  const [assignedUsers, setAssignedUsers] = useState<string[]>(['usr_01']);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  // Initial Matrix State for Group Perms
  const [matrixState, setMatrixState] = useState<Record<string, any>>({
    CUSTOMER_MGMT: { function_code: 'CUSTOMER_MGMT', actions: { VIEW: { allowed: true }, CREATE: { allowed: true } } },
    ORDER_MGMT: { function_code: 'ORDER_MGMT', actions: { VIEW: { allowed: true }, CREATE: { allowed: true }, APPROVE: { allowed: true } } },
    CASH_MGMT: { function_code: 'CASH_MGMT', actions: { VIEW: { allowed: true } } },
  });

  const handleCreateGroup = (data: GroupFormData) => {
    const newGroup: FuncGroupItem = {
      id: `fg_${Date.now()}`,
      group_code: data.groupCode,
      group_name: data.groupName,
      description: data.description,
      status: 'PENDING',
      maker_id: currentUserId,
      user_count: 0,
    };
    setGroups([newGroup, ...groups]);
    setShowCreateForm(false);
    setMessage({ text: `Đã tạo nhóm ${data.groupCode} ở trạng thái Chờ Duyệt (Maker: ${currentUserId})`, type: 'success' });
  };

  const handleApprove = (id: string) => {
    const group = groups.find((g) => g.id === id);
    if (!group) return;

    if (group.maker_id === currentUserId) {
      setMessage({ text: `Vi phạm Bất Kiêm Nhiệm (SoD): Checker ${currentUserId} không được duyệt nhóm do chính mình tạo (Maker: ${group.maker_id})`, type: 'error' });
      return;
    }

    setGroups(groups.map((g) => (g.id === id ? { ...g, status: 'ACTIVE', checker_id: currentUserId } : g)));
    setMessage({ text: `Đã duyệt thành công nhóm ${group.group_code}`, type: 'success' });
  };

  const handleReject = (id: string) => {
    const group = groups.find((g) => g.id === id);
    if (!group) return;

    if (group.maker_id === currentUserId) {
      setMessage({ text: `Vi phạm Bất Kiêm Nhiệm (SoD): Checker ${currentUserId} không được từ chối nhóm do chính mình tạo`, type: 'error' });
      return;
    }

    setGroups(groups.map((g) => (g.id === id ? { ...g, status: 'REJECTED', checker_id: currentUserId } : g)));
    setMessage({ text: `Đã từ chối nhóm ${group.group_code}`, type: 'success' });
  };

  const handleToggleCell = (funcCode: string, action: string, allowed: boolean) => {
    setMatrixState((prev) => {
      const row = prev[funcCode] || { function_code: funcCode, actions: {} };
      return {
        ...prev,
        [funcCode]: {
          ...row,
          actions: {
            ...row.actions,
            [action]: { function_code: funcCode, action, allowed },
          },
        },
      };
    });
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div>
          <div className="bo-crumb">
            <span>Phân quyền</span>
            <span>/</span>
            <span className="bo-sub-sm">Nhóm Quyền Chức Năng</span>
          </div>
          <h2 style={{ margin: 0, fontSize: 18, color: '#fcd535' }}>Quản Lý Nhóm Quyền Chức Năng</h2>
          <p style={{ margin: '4px 0 0', fontSize: 12, color: '#848e9c' }}>
            Thiết lập danh mục nhóm quyền chức năng và phân quyền chi tiết (Maker-Checker quy trình GD 9999)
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
          + Tạo Nhóm Quyền Mới
        </button>
      </div>

      {message && (
        <div style={{
          padding: '10px 14px',
          borderRadius: 4,
          background: message.type === 'success' ? 'rgba(14,203,129,0.15)' : 'rgba(246,70,93,0.15)',
          border: `1px solid ${message.type === 'success' ? '#0ecb81' : '#f6465d'}`,
          color: message.type === 'success' ? '#0ecb81' : '#f6465d',
          fontSize: 13,
        }}>
          {message.text}
        </div>
      )}

      {/* Modal Create Form */}
      {showCreateForm && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <GroupForm
            title="Tạo Nhóm Quyền Chức Năng Mới"
            onSubmit={handleCreateGroup}
            onCancel={() => setShowCreateForm(false)}
          />
        </div>
      )}

      {/* Modal Matrix Config */}
      {selectedGroupPerms && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100, padding: 20 }}>
          <div style={{ background: '#1e2329', padding: 20, borderRadius: 8, maxWidth: 900, width: '100%', maxHeight: '90vh', overflowY: 'auto' }}>
            <h3 style={{ margin: '0 0 16px', color: '#fcd535' }}>Cấu Hình Quyền: {selectedGroupPerms.group_name} ({selectedGroupPerms.group_code})</h3>
            <PermissionMatrix
              rows={matrixState}
              editable={true}
              onToggleCell={handleToggleCell}
            />
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10, marginTop: 16 }}>
              <button
                onClick={() => setSelectedGroupPerms(null)}
                style={{ padding: '8px 16px', background: 'transparent', border: '1px solid #2b3139', color: '#848e9c', borderRadius: 4, cursor: 'pointer' }}
              >
                Đóng
              </button>
              <button
                onClick={() => {
                  setSelectedGroupPerms(null);
                  setMessage({ text: `Đã lưu ma trận phân quyền cho nhóm ${selectedGroupPerms.group_code}`, type: 'success' });
                }}
                style={{ padding: '8px 20px', background: '#fcd535', border: 'none', color: '#0b0e11', fontWeight: 600, borderRadius: 4, cursor: 'pointer' }}
              >
                Lưu Cấu Hình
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
              <th style={{ padding: '12px' }}>Mã Nhóm</th>
              <th style={{ padding: '12px' }}>Tên Nhóm</th>
              <th style={{ padding: '12px' }}>Mô Tả</th>
              <th style={{ padding: '12px' }}>Số User</th>
              <th style={{ padding: '12px' }}>Trạng Thái</th>
              <th style={{ padding: '12px' }}>Maker / Checker</th>
              <th style={{ padding: '12px', textAlign: 'right' }}>Thao Tác</th>
            </tr>
          </thead>
          <tbody>
            {groups.map((g) => (
              <tr key={g.id} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: '12px', fontWeight: 600, color: '#fcd535' }}>{g.group_code}</td>
                <td style={{ padding: '12px', color: '#eaecef' }}>{g.group_name}</td>
                <td style={{ padding: '12px', color: '#848e9c', fontSize: 12 }}>{g.description}</td>
                <td style={{ padding: '12px', color: '#eaecef' }}>{g.user_count} users</td>
                <td style={{ padding: '12px' }}>
                  <span style={{
                    padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                    background: g.status === 'ACTIVE' ? 'rgba(14,203,129,0.15)' : g.status === 'PENDING' ? 'rgba(252,213,53,0.15)' : 'rgba(246,70,93,0.15)',
                    color: g.status === 'ACTIVE' ? '#0ecb81' : g.status === 'PENDING' ? '#fcd535' : '#f6465d',
                  }}>
                    {g.status}
                  </span>
                </td>
                <td style={{ padding: '12px', fontSize: 11, color: '#848e9c' }}>
                  <div>Maker: {g.maker_id}</div>
                  <div>Checker: {g.checker_id || '-'}</div>
                </td>
                <td style={{ padding: '12px', textAlign: 'right' }}>
                  <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 6 }}>
                    <button
                      onClick={() => setSelectedGroupPerms(g)}
                      style={{ padding: '4px 8px', background: 'rgba(252,213,53,0.1)', border: '1px solid #fcd535', color: '#fcd535', borderRadius: 4, fontSize: 11, cursor: 'pointer' }}
                    >
                      Phân Quyền
                    </button>
                    {g.status === 'PENDING' && (
                      <>
                        <button
                          onClick={() => handleApprove(g.id)}
                          style={{ padding: '4px 8px', background: 'rgba(14,203,129,0.2)', border: '1px solid #0ecb81', color: '#0ecb81', borderRadius: 4, fontSize: 11, cursor: 'pointer' }}
                        >
                          Duyệt
                        </button>
                        <button
                          onClick={() => handleReject(g.id)}
                          style={{ padding: '4px 8px', background: 'rgba(246,70,93,0.2)', border: '1px solid #f6465d', color: '#f6465d', borderRadius: 4, fontSize: 11, cursor: 'pointer' }}
                        >
                          Từ Chối
                        </button>
                      </>
                    )}
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
