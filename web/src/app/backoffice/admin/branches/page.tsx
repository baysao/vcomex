'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';
import { BranchForm, BranchData } from '@/components/backoffice/BranchForm';

interface BranchItem extends BranchData {
  id: string;
  status: 'ACTIVE' | 'PENDING_APPROVAL' | 'REJECTED';
  makerId: string;
  checkerId?: string;
  createdAt: string;
}

const INITIAL_BRANCHES: BranchItem[] = [
  {
    id: 'br-01',
    branchCode: 'HO',
    branchName: 'Hội Sở Chính TP.HCM',
    address: 'Số 100 Nguyễn Huệ, Phường Bến Nghé, Quận 1, TP.HCM',
    phone: '028.3822.1122',
    email: 'ho@fcom.com.vn',
    status: 'ACTIVE',
    makerId: 'ADMIN01',
    checkerId: 'ADMIN_SUPER',
    createdAt: '2026-01-01',
  },
  {
    id: 'br-02',
    branchCode: 'HNI',
    branchName: 'Chi Nhánh Hà Nội',
    address: 'Số 25 Lý Thường Kiệt, Hoàn Kiếm, Hà Nội',
    phone: '024.3933.4455',
    email: 'hanoi@fcom.com.vn',
    status: 'ACTIVE',
    makerId: 'ADMIN01',
    checkerId: 'ADMIN_SUPER',
    createdAt: '2026-02-15',
  },
  {
    id: 'br-03',
    branchCode: 'DNG',
    branchName: 'Chi Nhánh Đà Nẵng',
    address: 'Số 123 Nguyễn Văn Linh, Q. Thanh Khê, Đà Nẵng',
    phone: '0236.3888.999',
    email: 'danang@fcom.com.vn',
    status: 'PENDING_APPROVAL',
    makerId: 'ADMIN01',
    createdAt: '2026-09-25',
  },
];

export default function BranchesPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [branches, setBranches] = useState<BranchItem[]>(INITIAL_BRANCHES);
  const [isFormOpen, setIsFormOpen] = useState(false);
  const [editingBranch, setEditingBranch] = useState<BranchItem | null>(null);

  const handleCreateBranch = (data: BranchData) => {
    if (currentRole !== 'ROLE_ADMIN') {
      alert('Chỉ Admin mới có quyền tạo Chi Nhánh!');
      return;
    }

    const newBr: BranchItem = {
      ...data,
      id: `br-0${branches.length + 1}`,
      status: 'PENDING_APPROVAL',
      makerId: currentUserId,
      createdAt: new Date().toISOString().split('T')[0],
    };
    setBranches([newBr, ...branches]);
    setIsFormOpen(false);
    alert('Đã tạo chi nhánh mới thành công! Đang chờ Checker duyệt.');
  };

  const handleApprove = (id: string) => {
    if (currentRole !== 'ROLE_ADMIN') {
      alert('Chỉ Admin mới có quyền duyệt!');
      return;
    }

    const target = branches.find((b) => b.id === id);
    if (target && target.makerId === currentUserId) {
      alert('⚠️ Quyết định SoD (Maker-Checker): Người tạo chi nhánh KHÔNG ĐƯỢC TỰ DUYỆT!');
      return;
    }

    setBranches((prev) => prev.map((b) => b.id === id ? { ...b, status: 'ACTIVE', checkerId: currentUserId } : b));
    alert('✅ Đã duyệt kích hoạt Chi Nhánh thành công!');
  };

  const handleReject = (id: string) => {
    if (currentRole !== 'ROLE_ADMIN') {
      alert('Chỉ Admin mới có quyền từ chối!');
      return;
    }
    setBranches((prev) => prev.map((b) => b.id === id ? { ...b, status: 'REJECTED', checkerId: currentUserId } : b));
    alert('❌ Đã từ chối tạo Chi Nhánh.');
  };

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Quản trị hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Quản Lý Chi Nhánh</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>QUẢN LÝ CHI NHÁNH & MAKER-CHECKER (HDSD 2.7.1)</h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Quản lý cơ cấu tổ chức chi nhánh, địa điểm và quy trình duyệt 2 tầng (GD 9999/9998/9997)
        </p>
      </div>

      <div style={{
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-md, 8px)',
        padding: 20,
      }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <div style={{ fontSize: 14, fontWeight: 600 }}>DANH SÁCH CHI NHÁNH HỆ THỐNG</div>
          <button
            onClick={() => { setEditingBranch(null); setIsFormOpen(true); }}
            style={{
              padding: '8px 16px', fontSize: 13, fontWeight: 600, borderRadius: 4, border: 'none',
              background: 'var(--primary, #fcd535)', color: '#000000', cursor: 'pointer',
            }}
          >+ Thêm Chi Nhánh Mới</button>
        </div>

        {isFormOpen ? (
          <div style={{ background: 'var(--canvas-dark, #0b0e11)', padding: 20, borderRadius: 6, marginBottom: 20 }}>
            <BranchForm
              initialData={editingBranch || undefined}
              isEditing={!!editingBranch}
              onSubmit={handleCreateBranch}
              onCancel={() => setIsFormOpen(false)}
            />
          </div>
        ) : null}

        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, textAlign: 'left' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>
              <th style={{ padding: 10 }}>MÃ CN</th>
              <th style={{ padding: 10 }}>TÊN CHI NHÁNH</th>
              <th style={{ padding: 10 }}>ĐỊA CHỈ TRỤ SỞ</th>
              <th style={{ padding: 10 }}>ĐIỆN THOẠI / EMAIL</th>
              <th style={{ padding: 10 }}>TRẠNG THÁI</th>
              <th style={{ padding: 10 }}>MAKER / CHECKER</th>
              <th style={{ padding: 10, textAlign: 'center' }}>THAO TÁC</th>
            </tr>
          </thead>
          <tbody>
            {branches.map((b) => (
              <tr key={b.id} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                <td style={{ padding: 10, fontWeight: 700, fontFamily: 'monospace', color: 'var(--primary, #fcd535)' }}>{b.branchCode}</td>
                <td style={{ padding: 10, fontWeight: 600 }}>{b.branchName}</td>
                <td style={{ padding: 10, fontSize: 12 }}>{b.address}</td>
                <td style={{ padding: 10, fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
                  {b.phone}<br />{b.email}
                </td>
                <td style={{ padding: 10 }}>
                  <span style={{
                    padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
                    background: b.status === 'ACTIVE' ? 'rgba(14,203,129,0.15)' :
                      b.status === 'REJECTED' ? 'rgba(246,70,93,0.15)' : 'rgba(252,213,53,0.15)',
                    color: b.status === 'ACTIVE' ? '#0ecb81' :
                      b.status === 'REJECTED' ? '#f6465d' : 'var(--primary, #fcd535)',
                  }}>{b.status}</span>
                </td>
                <td style={{ padding: 10, fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
                  Maker: <b>{b.makerId}</b><br />
                  Checker: <b>{b.checkerId || '-'}</b>
                </td>
                <td style={{ padding: 10, textAlign: 'center' }}>
                  {b.status === 'PENDING_APPROVAL' ? (
                    <div style={{ display: 'flex', gap: 6, justifyContent: 'center' }}>
                      <button
                        onClick={() => handleApprove(b.id)}
                        style={{
                          padding: '4px 8px', fontSize: 11, borderRadius: 4, border: 'none',
                          background: '#0ecb81', color: '#ffffff', fontWeight: 600, cursor: 'pointer',
                        }}
                      >Duyệt</button>
                      <button
                        onClick={() => handleReject(b.id)}
                        style={{
                          padding: '4px 8px', fontSize: 11, borderRadius: 4, border: 'none',
                          background: '#f6465d', color: '#ffffff', fontWeight: 600, cursor: 'pointer',
                        }}
                      >Từ Chối</button>
                    </div>
                  ) : (
                    <span style={{ color: 'var(--text-tertiary, #5e6673)', fontSize: 12 }}>N/A</span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
