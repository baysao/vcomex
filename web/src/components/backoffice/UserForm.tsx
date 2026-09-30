'use client';

import React, { useState } from 'react';

export interface UserFormData {
  username: string;
  fullName: string;
  email: string;
  phone: string;
  role: string;
  status: string;
  customerType?: string;
  cccd?: string;
  password?: string;
  accountCode?: string;
  department?: string;
}

export interface UserFormProps {
  initialData?: UserFormData;
  onSubmit: (data: UserFormData) => void;
  onCancel: () => void;
  title: string;
}

export const UserForm: React.FC<UserFormProps> = ({
  initialData,
  onSubmit,
  onCancel,
  title,
}) => {
  const [username, setUsername] = useState(initialData?.username || '');
  const [fullName, setFullName] = useState(initialData?.fullName || '');
  const [email, setEmail] = useState(initialData?.email || '');
  const [phone, setPhone] = useState(initialData?.phone || '');
  const [role, setRole] = useState(initialData?.role || 'MAKER');
  const [status, setStatus] = useState(initialData?.status || 'ACTIVE');
  const [customerType, setCustomerType] = useState(initialData?.customerType || 'INDIVIDUAL');
  const [cccd, setCccd] = useState(initialData?.cccd || '');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [accountCode, setAccountCode] = useState(initialData?.accountCode || '');
  const [department, setDepartment] = useState(initialData?.department || '');
  const isEdit = !!initialData;

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!username || !fullName || !email) return;
    if (!isEdit && !password) return;
    onSubmit({ username, fullName, email, phone, role, status, customerType, cccd, password, accountCode, department });
  };

  return (
    <div style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-md, 8px)',
      padding: 20,
      maxWidth: 550,
    }}>
      <h3 style={{ margin: '0 0 16px 0', fontSize: 16, color: '#fcd535' }}>{title}</h3>
      <form onSubmit={handleSubmit} style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 14 }}>
        <div style={{ gridColumn: 'span 1' }}>
          <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Loại khách hàng *</label>
          <select
            value={customerType}
            onChange={(e) => setCustomerType(e.target.value)}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: '#0b0e11',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#eaecef',
              fontSize: 13,
            }}
          >
            <option value="INDIVIDUAL">Cá nhân</option>
            <option value="CORPORATE">Tổ chức</option>
          </select>
        </div>

        <div style={{ gridColumn: 'span 1' }}>
          <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tên Đăng Nhập (Username) *</label>
          <input
            type="text"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            placeholder="VD: trader_01"
            required
            disabled={isEdit}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: '#0b0e11',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#eaecef',
              fontSize: 13,
            }}
          />
        </div>

        <div style={{ gridColumn: 'span 1' }}>
          <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tên đầy đủ *</label>
          <input
            type="text"
            value={fullName}
            onChange={(e) => setFullName(e.target.value)}
            placeholder="VD: Nguyễn Văn A"
            required
            style={{
              width: '100%',
              padding: '8px 12px',
              background: '#0b0e11',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#eaecef',
              fontSize: 13,
            }}
          />
        </div>

        <div style={{ gridColumn: 'span 1' }}>
          <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Số CCCD *</label>
          <input
            type="text"
            value={cccd}
            onChange={(e) => setCccd(e.target.value)}
            placeholder="VD: 012345678901"
            required
            style={{
              width: '100%',
              padding: '8px 12px',
              background: '#0b0e11',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#eaecef',
              fontSize: 13,
            }}
          />
        </div>

        <div style={{ gridColumn: 'span 1' }}>
          <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Email *</label>
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            placeholder="nva@fcom.vn"
            required
            style={{
              width: '100%',
              padding: '8px 12px',
              background: '#0b0e11',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#eaecef',
              fontSize: 13,
            }}
          />
        </div>

        <div style={{ gridColumn: 'span 1' }}>
          <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Số Điện Thoại</label>
          <input
            type="text"
            value={phone}
            onChange={(e) => setPhone(e.target.value)}
            placeholder="0912345678"
            style={{
              width: '100%',
              padding: '8px 12px',
              background: '#0b0e11',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#eaecef',
              fontSize: 13,
            }}
          />
        </div>

        {!isEdit && (
          <div style={{ gridColumn: 'span 1' }}>
            <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Mật khẩu *</label>
            <div style={{ position: 'relative' }}>
              <input
                type={showPassword ? 'text' : 'password'}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                style={{
                  width: '100%',
                  padding: '8px 36px 8px 12px',
                  background: '#0b0e11',
                  border: '1px solid #2b3139',
                  borderRadius: 4,
                  color: '#eaecef',
                  fontSize: 13,
                }}
              />
              <button
                type="button"
                onClick={() => setShowPassword(!showPassword)}
                aria-label={showPassword ? 'Ẩn mật khẩu' : 'Hiện mật khẩu'}
                style={{
                  position: 'absolute', right: 4, top: '50%', transform: 'translateY(-50%)',
                  background: 'transparent', border: 'none', cursor: 'pointer', fontSize: 14,
                }}
              >
                {showPassword ? '👁' : '👁‍🗨'}
              </button>
            </div>
          </div>
        )}

        <div style={{ gridColumn: 'span 1' }}>
          <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Vai Trò (Role) *</label>
          <select
            value={role}
            onChange={(e) => setRole(e.target.value)}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: '#0b0e11',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#eaecef',
              fontSize: 13,
            }}
          >
            <option value="MAKER">Maker (Giao dịch viên)</option>
            <option value="CHECKER">Checker (Kiểm soát viên)</option>
            <option value="ADMIN">Admin (Quản trị hệ thống)</option>
            <option value="RISK_MANAGER">Risk Manager (Quản trị rủi ro)</option>
          </select>
        </div>

        <div style={{ gridColumn: 'span 1' }}>
          <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Trạng Thái *</label>
          <select
            value={status}
            onChange={(e) => setStatus(e.target.value)}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: '#0b0e11',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#eaecef',
              fontSize: 13,
            }}
          >
            <option value="ACTIVE">Hoạt động (Active)</option>
            <option value="INACTIVE">Ngừng hoạt động (Inactive)</option>
            <option value="LOCKED">Khóa (Locked)</option>
          </select>
        </div>

        <div style={{ gridColumn: 'span 2', display: 'flex', justifyContent: 'flex-end', gap: 10, marginTop: 8 }}>
          <button
            type="button"
            onClick={onCancel}
            style={{
              padding: '8px 16px',
              background: 'transparent',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#848e9c',
              cursor: 'pointer',
              fontSize: 13,
            }}
          >
            Hủy
          </button>
          <button
            type="submit"
            style={{
              padding: '8px 20px',
              background: '#fcd535',
              border: 'none',
              borderRadius: 4,
              color: '#0b0e11',
              fontWeight: 600,
              cursor: 'pointer',
              fontSize: 13,
            }}
          >
            Lưu Người Dùng
          </button>
        </div>
      </form>
    </div>
  );
};
