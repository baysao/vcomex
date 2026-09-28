'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';
import { GroupForm, GroupFormData } from '@/components/backoffice/GroupForm';

interface CarebyGroupItem {
  id: string;
  group_code: string;
  group_name: string;
  description: string;
  status: 'ACTIVE' | 'INACTIVE';
  maker_id: string;
  user_count: number;
}

const INITIAL_CAREBY_GROUPS: CarebyGroupItem[] = [
  {
    id: 'cg_01',
    group_code: 'CB_HN_VIP',
    group_name: 'Nhóm Careby VIP Hà Nội',
    description: 'Chăm sóc tệp khách hàng VIP giao dịch lớn khu vực Miền Bắc',
    status: 'ACTIVE',
    maker_id: 'admin',
    user_count: 4,
  },
  {
    id: 'cg_02',
    group_code: 'CB_HCM_INSTITUTIONAL',
    group_name: 'Nhóm Careby Định Chế HCM',
    description: 'Quản lý tài khoản doanh nghiệp & định chế tài chính Miền Nam',
    status: 'ACTIVE',
    maker_id: 'admin',
    user_count: 2,
  },
];

export default function CarebyGroupsPage() {
  const { currentUserId } = useBackoffice();
  const [groups, setGroups] = useState<CarebyGroupItem[]>(INITIAL_CAREBY_GROUPS);
  const [showCreateForm, setShowCreateForm] = useState(false);
  const [selectedGroupUsers, setSelectedGroupUsers] = useState<CarebyGroupItem | null>(null);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  const handleCreateGroup = (data: GroupFormData) => {
    const newGroup: CarebyGroupItem = {
      id: `cg_${Date.now()}`,
      group_code: data.groupCode,
      group_name: data.groupName,
      description: data.description,
      status: 'ACTIVE',
      maker_id: currentUserId,
      user_count: 0,
    };
    setGroups([newGroup, ...groups]);
    setShowCreateForm(false);
    setMessage({ text: `Đã khởi tạo Nhóm Careby ${data.groupCode}`, type: 'success' });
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
          background: 'rgba(14,203,129,0.15)',
          border: '1px solid #0ecb81',
          color: '#0ecb81',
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
            {groups.map((g) => (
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
                    onClick={() => setMessage({ text: `Đang mở quản lý danh sách cán bộ nhóm ${g.group_code}`, type: 'success' })}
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
