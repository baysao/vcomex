'use client';

import React, { useState } from 'react';

export interface BranchData {
  branchCode: string;
  branchName: string;
  address: string;
  phone: string;
  email: string;
}

interface BranchFormProps {
  initialData?: BranchData;
  onSubmit: (data: BranchData) => void;
  onCancel: () => void;
  isEditing?: boolean;
}

export const BranchForm: React.FC<BranchFormProps> = ({
  initialData,
  onSubmit,
  onCancel,
  isEditing,
}) => {
  const [branchCode, setBranchCode] = useState(initialData?.branchCode || '');
  const [branchName, setBranchName] = useState(initialData?.branchName || '');
  const [address, setAddress] = useState(initialData?.address || '');
  const [phone, setPhone] = useState(initialData?.phone || '');
  const [email, setEmail] = useState(initialData?.email || '');

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!branchCode || !branchName) {
      alert('Vui lòng nhập Mã và Tên Chi Nhánh!');
      return;
    }
    onSubmit({ branchCode, branchName, address, phone, email });
  };

  return (
    <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
      <h3 style={{ margin: '0 0 12px', fontSize: 16 }}>
        {isEditing ? 'HỢU CHỈNH CHI NHÁNH' : 'THÊM MỚI CHI NHÁNH'}
      </h3>

      <div>
        <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Mã chi nhánh *</label>
        <input
          type="text"
          value={branchCode}
          onChange={(e) => setBranchCode(e.target.value.toUpperCase())}
          disabled={isEditing}
          placeholder="VD: HO, DNG, HNI..."
          style={{
            width: '100%', padding: '8px 12px', marginTop: 4, borderRadius: 4,
            border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
            color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
          }}
        />
      </div>

      <div>
        <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Tên chi nhánh *</label>
        <input
          type="text"
          value={branchName}
          onChange={(e) => setBranchName(e.target.value)}
          placeholder="VD: Chi Nhánh Đà Nẵng..."
          style={{
            width: '100%', padding: '8px 12px', marginTop: 4, borderRadius: 4,
            border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
            color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
          }}
        />
      </div>

      <div>
        <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Địa chỉ trụ sở</label>
        <input
          type="text"
          value={address}
          onChange={(e) => setAddress(e.target.value)}
          placeholder="Địa chỉ..."
          style={{
            width: '100%', padding: '8px 12px', marginTop: 4, borderRadius: 4,
            border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
            color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
          }}
        />
      </div>

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
        <div>
          <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Số điện thoại</label>
          <input
            type="text"
            value={phone}
            onChange={(e) => setPhone(e.target.value)}
            style={{
              width: '100%', padding: '8px 12px', marginTop: 4, borderRadius: 4,
              border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
              color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
            }}
          />
        </div>
        <div>
          <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Email liên hệ</label>
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            style={{
              width: '100%', padding: '8px 12px', marginTop: 4, borderRadius: 4,
              border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
              color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
            }}
          />
        </div>
      </div>

      <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10, marginTop: 12 }}>
        <button
          type="button"
          onClick={onCancel}
          style={{
            padding: '8px 16px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)',
            background: 'transparent', color: 'var(--text-secondary, #848e9c)', cursor: 'pointer', fontSize: 13,
          }}
        >Hủy</button>
        <button
          type="submit"
          style={{
            padding: '8px 16px', borderRadius: 4, border: 'none',
            background: 'var(--primary, #fcd535)', color: '#000000', cursor: 'pointer', fontSize: 13, fontWeight: 600,
          }}
        >{isEditing ? 'Cập Nhật' : 'Lưu Chi Nhánh (Chờ Duyệt)'}</button>
      </div>
    </form>
  );
};
