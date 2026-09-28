'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';

interface SystemParam {
  param_key: string;
  param_value: string;
  description: string;
  data_type: string;
  category: string;
  version_id: number;
}

const INITIAL_PARAMS: SystemParam[] = [
  { param_key: 'HOSTATUS', param_value: 'OPEN', description: 'Trạng thái phiên giao dịch hệ thống', data_type: 'ENUM', category: 'SYSTEM', version_id: 1 },
  { param_key: 'MAX_ORDER_QTY', param_value: '500', description: 'Khối lượng tối đa cho 1 lệnh giao dịch', data_type: 'NUMBER', category: 'SYSTEM', version_id: 1 },
  { param_key: 'TAX_RATE_PCT', param_value: '0.1', description: 'Tỷ lệ thuế thu nhập giao dịch phái sinh (%)', data_type: 'PERCENT', category: 'TAX', version_id: 1 },
  { param_key: 'IM_MIN_VND', param_value: '10000000', description: 'Số dư tối thiểu mở tài khoản giao dịch (VND)', data_type: 'NUMBER', category: 'ACCOUNT_DEFAULT', version_id: 1 },
];

export default function SystemParamsPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [params, setParams] = useState<SystemParam[]>(INITIAL_PARAMS);
  const [selectedParam, setSelectedParam] = useState<SystemParam | null>(null);
  const [newValue, setNewValue] = useState('');
  const [message, setMessage] = useState('');
  const [pendingTx, setPendingTx] = useState<{ id: string; key: string; oldValue: string; newValue: string; makerId: string } | null>(null);

  const handleOpenEdit = (p: SystemParam) => {
    setSelectedParam(p);
    setNewValue(p.param_value);
    setMessage('');
  };

  const handleSubmitEdit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedParam) return;

    // Maker creates GD 9998 approval request
    setPendingTx({
      id: `GD-9998-${Date.now().toString().slice(-4)}`,
      key: selectedParam.param_key,
      oldValue: selectedParam.param_value,
      newValue: newValue,
      makerId: currentUserId,
    });
    setMessage(`[GD 9998] Đã tạo yêu cầu chỉnh sửa tham số ${selectedParam.param_key}. Đang chờ Checker phê duyệt!`);
    setSelectedParam(null);
  };

  const handleApproveTx = () => {
    if (!pendingTx) return;

    // SoD Enforcement Check
    if (pendingTx.makerId === currentUserId) {
      setMessage(`❌ [SOD BREACH SEV-1]: Kiểm soát viên (${currentUserId}) không được trùng với Người tạo yêu cầu Maker (${pendingTx.makerId})!`);
      return;
    }

    setParams(prev => prev.map(p => p.param_key === pendingTx.key ? { ...p, param_value: pendingTx.newValue, version_id: p.version_id + 1 } : p));
    setMessage(`✅ [GD 9998 APPROVED]: Đã duyệt thành công thay đổi tham số ${pendingTx.key} = ${pendingTx.newValue}`);
    setPendingTx(null);
  };

  return (
    <div style={{ padding: 24, background: '#0b0e11', color: '#eaecef', minHeight: '100vh', fontFamily: "'Inter', sans-serif" }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <div>
          <div className="bo-crumb">
            <span>Tham số hệ thống</span>
            <span>/</span>
            <span className="bo-sub-sm">Tham Số Hệ Thống (2.2.5)</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', margin: 0 }}>⚙️ HDSD 2.2.5 - Tham Số Hệ Thống</h1>
          <p style={{ fontSize: 13, color: '#848e9c', margin: '4px 0 0' }}>Khai báo và quản lý tham số vận hành toàn hệ thống SACT Backoffice</p>
        </div>
        <div style={{ background: '#1e2329', padding: '6px 14px', borderRadius: 4, border: '1px solid #2b3139', fontSize: 12 }}>
          Quyền hiện tại: <span style={{ color: '#fcd535', fontWeight: 600 }}>{currentRole}</span> ({currentUserId})
        </div>
      </div>

      {message && (
        <div style={{
          padding: 12, borderRadius: 6, marginBottom: 16, fontSize: 13, fontWeight: 500,
          background: message.includes('❌') ? 'rgba(246,70,93,0.15)' : 'rgba(14,203,129,0.15)',
          color: message.includes('❌') ? '#f6465d' : '#0ecb81',
          border: `1px solid ${message.includes('❌') ? '#f6465d' : '#0ecb81'}`,
        }}>
          {message}
        </div>
      )}

      {/* Pending Approval Transaction Widget */}
      {pendingTx && (
        <div style={{ background: '#1e2329', border: '1px dashed #fcd535', borderRadius: 8, padding: 16, marginBottom: 20 }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <div>
              <span style={{ background: '#fcd535', color: '#0b0e11', padding: '2px 8px', borderRadius: 4, fontWeight: 700, fontSize: 11 }}>GD 9998 PENDING</span>
              <h3 style={{ margin: '8px 0 4px', fontSize: 14 }}>Chờ duyệt thay đổi: <code>{pendingTx.key}</code></h3>
              <p style={{ margin: 0, fontSize: 12, color: '#848e9c' }}>
                Giá trị cũ: <b style={{ color: '#f6465d' }}>{pendingTx.oldValue}</b> ➔ Giá trị mới: <b style={{ color: '#0ecb81' }}>{pendingTx.newValue}</b> | Người tạo (Maker): <code>{pendingTx.makerId}</code>
              </p>
            </div>
            <div style={{ display: 'flex', gap: 10 }}>
              <button onClick={handleApproveTx} style={{
                background: '#0ecb81', color: '#fff', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer'
              }}>Duyệt (Checker Approve)</button>
              <button onClick={() => { setPendingTx(null); setMessage('Đã hủy giao dịch pending'); }} style={{
                background: '#2b3139', color: '#848e9c', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer'
              }}>Từ chối</button>
            </div>
          </div>
        </div>
      )}

      {/* Parameters Table */}
      <div style={{ background: '#1e2329', borderRadius: 8, border: '1px solid #2b3139', overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'left', fontSize: 13 }}>
          <thead>
            <tr style={{ background: '#181a20', borderBottom: '1px solid #2b3139', color: '#848e9c' }}>
              <th style={{ padding: 12 }}>Mã Tham Số</th>
              <th style={{ padding: 12 }}>Giá Trị Hiện Tại</th>
              <th style={{ padding: 12 }}>Mô Tả</th>
              <th style={{ padding: 12 }}>Kiểu Dữ Liệu</th>
              <th style={{ padding: 12 }}>Phân Loại</th>
              <th style={{ padding: 12 }}>Version ID</th>
              <th style={{ padding: 12, textAlign: 'right' }}>Thao Tác</th>
            </tr>
          </thead>
          <tbody>
            {params.map((p) => (
              <tr key={p.param_key} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: 12, fontWeight: 600, color: '#fcd535' }}>{p.param_key}</td>
                <td style={{ padding: 12, fontFamily: 'monospace', fontVariantNumeric: 'tabular-nums', color: '#0ecb81' }}>{p.param_value}</td>
                <td style={{ padding: 12, color: '#eaecef' }}>{p.description}</td>
                <td style={{ padding: 12, color: '#848e9c' }}>{p.data_type}</td>
                <td style={{ padding: 12 }}><span style={{ background: '#2b3139', padding: '2px 8px', borderRadius: 4, fontSize: 11 }}>{p.category}</span></td>
                <td style={{ padding: 12, fontVariantNumeric: 'tabular-nums' }}>v{p.version_id}</td>
                <td style={{ padding: 12, textAlign: 'right' }}>
                  <button onClick={() => handleOpenEdit(p)} style={{
                    background: 'rgba(252,213,53,0.1)', color: '#fcd535', border: '1px solid #fcd535',
                    padding: '4px 10px', borderRadius: 4, cursor: 'pointer', fontSize: 12, fontWeight: 500
                  }}>Chỉnh Sửa (GD 9998)</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* Edit Modal */}
      {selectedParam && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <form onSubmit={handleSubmitEdit} style={{ background: '#1e2329', padding: 24, borderRadius: 8, width: 440, border: '1px solid #2b3139' }}>
            <h3 style={{ margin: '0 0 16px', color: '#fcd535' }}>Tạo Yêu Cầu GD 9998 - {selectedParam.param_key}</h3>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Mô tả</label>
              <div style={{ fontSize: 13, color: '#eaecef' }}>{selectedParam.description}</div>
            </div>
            <div style={{ marginBottom: 16 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Giá trị mới</label>
              <input
                type="text"
                value={newValue}
                onChange={(e) => setNewValue(e.target.value)}
                required
                style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}
              />
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" onClick={() => setSelectedParam(null)} style={{ background: '#2b3139', color: '#eaecef', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Hủy</button>
              <button type="submit" style={{ background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' }}>Gửi Trình Duyệt (GD 9998)</button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
