'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';
import { UserForm, UserFormData } from '@/components/backoffice/UserForm';

interface UserListItem {
  id: string;
  username: string;
  full_name: string;
  email: string;
  phone: string;
  role: string;
  status: string;
  func_groups: string[];
  careby_groups: string[];
  last_login?: string;
}

const INITIAL_USERS: UserListItem[] = [
  {
    id: 'usr_01',
    username: 'gdv_an',
    full_name: 'Nguyễn Văn An',
    email: 'an.nguyen@fcom.vn',
    phone: '0901234567',
    role: 'MAKER',
    status: 'ACTIVE',
    func_groups: ['GRP_TRADING_OPS'],
    careby_groups: ['CB_HN_VIP'],
    last_login: '2026-09-25 14:30:00',
  },
  {
    id: 'usr_02',
    username: 'ksv_binh',
    full_name: 'Trần Văn Bình',
    email: 'binh.tran@fcom.vn',
    phone: '0907654321',
    role: 'CHECKER',
    status: 'ACTIVE',
    func_groups: ['GRP_CASH_OPS', 'GRP_TRADING_OPS'],
    careby_groups: ['CB_HCM_INSTITUTIONAL'],
    last_login: '2026-09-25 15:45:12',
  },
  {
    id: 'usr_03',
    username: 'risk_cuong',
    full_name: 'Lê Văn Cường',
    email: 'cuong.le@fcom.vn',
    phone: '0911223344',
    role: 'RISK_MANAGER',
    status: 'ACTIVE',
    func_groups: ['GRP_RISK_MGT'],
    careby_groups: [],
    last_login: '2026-09-25 10:12:05',
  },
];

export default function UserManagementPage() {
  const { currentUserId } = useBackoffice();
  const [users, setUsers] = useState<UserListItem[]>(INITIAL_USERS);
  const [showCreateForm, setShowCreateForm] = useState(false);
  const [editingUser, setEditingUser] = useState<UserListItem | null>(null);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  const handleCreateUser = (data: UserFormData) => {
    const newUser: UserListItem = {
      id: `usr_${Date.now()}`,
      username: data.username,
      full_name: data.fullName,
      email: data.email,
      phone: data.phone,
      role: data.role,
      status: data.status,
      func_groups: [],
      careby_groups: [],
    };
    setUsers([newUser, ...users]);
    setShowCreateForm(false);
    setMessage({ text: `Đã khởi tạo tài khoản người dùng ${data.username}`, type: 'success' });
  };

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
          + Tạo Người Dùng Mới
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

      {/* Users Table List */}
      <div style={{ background: '#1e2329', border: '1px solid #2b3139', borderRadius: 8, overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, fontVariantNumeric: 'tabular-nums' }}>
          <thead>
            <tr style={{ background: '#14181d', borderBottom: '1px solid #2b3139', color: '#848e9c', textAlign: 'left' }}>
              <th style={{ padding: '12px' }}>Tên Đăng Nhập</th>
              <th style={{ padding: '12px' }}>Họ Và Tên</th>
              <th style={{ padding: '12px' }}>Email & SĐT</th>
              <th style={{ padding: '12px' }}>Vai Trò (Role)</th>
              <th style={{ padding: '12px' }}>Nhóm Chức Năng</th>
              <th style={{ padding: '12px' }}>Nhóm Careby</th>
              <th style={{ padding: '12px' }}>Trạng Thái</th>
              <th style={{ padding: '12px', textAlign: 'right' }}>Thao Tác</th>
            </tr>
          </thead>
          <tbody>
            {users.map((u) => (
              <tr key={u.id} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: '12px', fontWeight: 600, color: '#fcd535' }}>{u.username}</td>
                <td style={{ padding: '12px', color: '#eaecef' }}>{u.full_name}</td>
                <td style={{ padding: '12px', color: '#848e9c', fontSize: 12 }}>
                  <div>{u.email}</div>
                  <div>{u.phone}</div>
                </td>
                <td style={{ padding: '12px' }}>
                  <span style={{
                    padding: '2px 6px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                    background: u.role === 'ADMIN' ? 'rgba(252,213,53,0.15)' : u.role === 'CHECKER' ? 'rgba(14,203,129,0.15)' : 'rgba(133,142,156,0.15)',
                    color: u.role === 'ADMIN' ? '#fcd535' : u.role === 'CHECKER' ? '#0ecb81' : '#eaecef',
                  }}>
                    {u.role}
                  </span>
                </td>
                <td style={{ padding: '12px', fontSize: 11, color: '#848e9c' }}>
                  {u.func_groups.length > 0 ? u.func_groups.join(', ') : 'Chưa gán'}
                </td>
                <td style={{ padding: '12px', fontSize: 11, color: '#848e9c' }}>
                  {u.careby_groups.length > 0 ? u.careby_groups.join(', ') : 'Chưa gán'}
                </td>
                <td style={{ padding: '12px' }}>
                  <span style={{
                    padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                    background: 'rgba(14,203,129,0.15)', color: '#0ecb81',
                  }}>
                    {u.status}
                  </span>
                </td>
                <td style={{ padding: '12px', textAlign: 'right' }}>
                  <button
                    onClick={() => setMessage({ text: `Đang cập nhật nhóm quyền cho ${u.username}`, type: 'success' })}
                    style={{ padding: '4px 8px', background: 'rgba(252,213,53,0.1)', border: '1px solid #fcd535', color: '#fcd535', borderRadius: 4, fontSize: 11, cursor: 'pointer' }}
                  >
                    Gán Nhóm / Overrides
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
