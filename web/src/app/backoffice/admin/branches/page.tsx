'use client';

import React, { useCallback, useEffect, useState } from 'react';
import { useBackoffice } from '../../context';
import { BranchForm, BranchData } from '@/components/backoffice/BranchForm';
import {
  approveBranch,
  createBranch,
  listBranches,
  rejectBranch,
  errText,
  toBranchFormData,
  type Branch,
} from '@/lib/adminApi';

export default function BranchesPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [branches, setBranches] = useState<Branch[]>([]);
  const [isFormOpen, setIsFormOpen] = useState(false);
  const [editingBranch, setEditingBranch] = useState<Branch | null>(null);
  const [loading, setLoading] = useState(true);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  // 09-25 Task 4: đọc từ API thật, không còn mảng `INITIAL_BRANCHES` trong bộ nhớ.
  const load = useCallback(async () => {
    setLoading(true);
    try {
      setBranches(await listBranches(currentUserId));
      setMessage(null);
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setLoading(false);
    }
  }, [currentUserId]);

  useEffect(() => {
    void load();
  }, [load]);

  const handleCreateBranch = async (data: BranchData) => {
    if (currentRole !== 'ROLE_ADMIN') {
      setMessage({ text: 'Chỉ Admin mới có quyền tạo Chi Nhánh!', type: 'error' });
      return;
    }
    try {
      await createBranch(
        {
          branch_code: data.branchCode,
          branch_name: data.branchName,
          address: data.address,
          phone: data.phone,
          email: data.email,
        },
        currentUserId,
      );
      setIsFormOpen(false);
      setEditingBranch(null);
      setMessage({ text: 'Đã tạo chi nhánh mới. Đang chờ Checker duyệt.', type: 'success' });
      await load();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  // SoD ở đây chỉ là CHẶN SỚM cho UX. Luật thật do server kiểm (403) — nếu chỉ
  // chặn ở UI thì gọi thẳng API vẫn lọt, nên không được coi đây là bảo đảm.
  const isMaker = (b: Branch) => b.maker_id === currentUserId;

  const handleApprove = async (b: Branch) => {
    if (currentRole !== 'ROLE_ADMIN') {
      setMessage({ text: 'Chỉ Admin mới có quyền duyệt!', type: 'error' });
      return;
    }
    if (isMaker(b)) {
      setMessage({
        text: 'SoD (Maker-Checker): người tạo KHÔNG ĐƯỢC tự duyệt chi nhánh của mình.',
        type: 'error',
      });
      return;
    }
    setBusyId(b.id);
    try {
      await approveBranch(b.id, currentUserId);
      setMessage({ text: 'Đã duyệt kích hoạt Chi Nhánh.', type: 'success' });
      await load();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setBusyId(null);
    }
  };

  const handleReject = async (b: Branch) => {
    if (currentRole !== 'ROLE_ADMIN') {
      setMessage({ text: 'Chỉ Admin mới có quyền từ chối!', type: 'error' });
      return;
    }
    setBusyId(b.id);
    try {
      await rejectBranch(b.id, currentUserId);
      setMessage({ text: 'Đã từ chối tạo Chi Nhánh.', type: 'success' });
      await load();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setBusyId(null);
    }
  };

  const statusChip = (status: string) => (
    <span
      style={{
        padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
        background: status === 'ACTIVE' ? 'rgba(14,203,129,0.15)'
          : status === 'REJECTED' ? 'rgba(246,70,93,0.15)' : 'rgba(252,213,53,0.15)',
        color: status === 'ACTIVE' ? '#0ecb81' : status === 'REJECTED' ? '#f6465d' : '#fcd535',
      }}
    >
      {status}
    </span>
  );

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Quản trị hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Quản Lý Chi Nhánh</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>
          QUẢN LÝ CHI NHÁNH &amp; MAKER-CHECKER (HDSD 2.7.1)
        </h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Quản lý cơ cấu tổ chức chi nhánh, địa điểm và quy trình duyệt 2 tầng (GD 9999/9998/9997)
        </p>
      </div>

      {message && (
        <div
          role="alert"
          style={{
            marginBottom: 12, padding: '8px 12px', borderRadius: 4, fontSize: 13,
            background: message.type === 'error' ? 'rgba(246,70,93,0.12)' : 'rgba(14,203,129,0.12)',
            color: message.type === 'error' ? '#f6465d' : '#0ecb81',
          }}
        >
          {message.text}
        </div>
      )}

      <div
        style={{
          background: 'var(--surface-card-dark, #1e2329)',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
          borderRadius: 'var(--radius-md, 8px)',
          padding: 20,
        }}
      >
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <div style={{ fontSize: 14, fontWeight: 600 }}>DANH SÁCH CHI NHÁNH HỆ THỐNG</div>
          <div style={{ display: 'flex', gap: 8 }}>
            <button
              onClick={() => void load()}
              disabled={loading}
              style={{
                padding: '8px 12px', fontSize: 13, borderRadius: 4, cursor: 'pointer',
                background: 'transparent', color: '#eaecef', border: '1px solid #2b3139',
              }}
            >
              {loading ? 'Đang tải…' : 'Tải lại'}
            </button>
            <button
              onClick={() => { setEditingBranch(null); setIsFormOpen(true); }}
              style={{
                padding: '8px 16px', fontSize: 13, fontWeight: 600, borderRadius: 4, border: 'none',
                background: 'var(--primary, #fcd535)', color: '#000000', cursor: 'pointer',
              }}
            >
              + Thêm Chi Nhánh Mới
            </button>
          </div>
        </div>

        {isFormOpen ? (
          <div style={{ background: 'var(--canvas-dark, #0b0e11)', padding: 20, borderRadius: 6, marginBottom: 20 }}>
            <BranchForm
              initialData={editingBranch ? toBranchFormData(editingBranch) : undefined}
              isEditing={!!editingBranch}
              onSubmit={(d) => void handleCreateBranch(d)}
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
            {loading && (
              <tr>
                <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Đang tải dữ liệu từ máy chủ…
                </td>
              </tr>
            )}
            {!loading && branches.length === 0 && (
              <tr>
                <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Chưa có chi nhánh nào trong hệ thống. Bấm &quot;+ Thêm Chi Nhánh Mới&quot; để tạo.
                </td>
              </tr>
            )}
            {!loading &&
              branches.map((b) => (
                <tr key={b.id} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td style={{ padding: 10, fontWeight: 700, fontFamily: 'monospace', color: 'var(--primary, #fcd535)' }}>
                    {b.branch_code}
                  </td>
                  <td style={{ padding: 10, fontWeight: 600 }}>{b.branch_name}</td>
                  <td style={{ padding: 10, fontSize: 12 }}>{b.address || '—'}</td>
                  <td style={{ padding: 10, fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
                    {b.phone || '—'}
                    <br />
                    {b.email || '—'}
                  </td>
                  <td style={{ padding: 10 }}>{statusChip(b.status)}</td>
                  <td style={{ padding: 10, fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
                    Maker: <b>{b.maker_id}</b>
                    <br />
                    Checker: <b>{b.checker_id || '—'}</b>
                  </td>
                  <td style={{ padding: 10, textAlign: 'center' }}>
                    {b.status === 'PENDING_APPROVAL' ? (
                      <div style={{ display: 'flex', gap: 6, justifyContent: 'center' }}>
                        <button
                          onClick={() => void handleApprove(b)}
                          disabled={busyId === b.id || isMaker(b)}
                          title={isMaker(b) ? 'SoD: không được tự duyệt hồ sơ của mình' : undefined}
                          style={{
                            padding: '4px 8px', fontSize: 11, borderRadius: 4, border: 'none',
                            background: '#0ecb81', color: '#ffffff', fontWeight: 600,
                            cursor: busyId === b.id || isMaker(b) ? 'not-allowed' : 'pointer',
                            opacity: busyId === b.id || isMaker(b) ? 0.5 : 1,
                          }}
                        >
                          Duyệt
                        </button>
                        <button
                          onClick={() => void handleReject(b)}
                          disabled={busyId === b.id}
                          style={{
                            padding: '4px 8px', fontSize: 11, borderRadius: 4, border: 'none',
                            background: '#f6465d', color: '#ffffff', fontWeight: 600,
                            cursor: busyId === b.id ? 'not-allowed' : 'pointer',
                            opacity: busyId === b.id ? 0.5 : 1,
                          }}
                        >
                          Từ Chối
                        </button>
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