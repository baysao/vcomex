'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';

interface FeeSchedule {
  fee_code: string;
  fee_name: string;
  fee_type: string;
  calc_type: string;
  fee_value: number;
  currency: string;
  status: string;
}

const INITIAL_FEES: FeeSchedule[] = [
  { fee_code: 'FEE_STD_TRADING', fee_name: 'Biểu Phí Giao Dịch Tiêu Chuẩn MXV + TVKD', fee_type: 'TRADING_FEE', calc_type: 'FIXED', fee_value: 350000, currency: 'VND', status: 'ACTIVE' },
  { fee_code: 'FEE_VIP_TRADING', fee_name: 'Biểu Phí Ưu Đãi Khách Hàng VIP', fee_type: 'TRADING_FEE', calc_type: 'FIXED', fee_value: 280000, currency: 'VND', status: 'ACTIVE' },
  { fee_code: 'INTEREST_CASH_VND', fee_name: 'Lãi Suất Tiền Gửi Chờ Giao Dịch VND', fee_type: 'CASH_INTEREST', calc_type: 'PERCENTAGE', fee_value: 2.5, currency: 'VND', status: 'ACTIVE' },
];

export default function FeeSchedulesPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [fees, setFees] = useState<FeeSchedule[]>(INITIAL_FEES);
  const [showAddModal, setShowAddModal] = useState(false);
  const [code, setCode] = useState('');
  const [name, setName] = useState('');
  const [type, setType] = useState('TRADING_FEE');
  const [val, setVal] = useState(300000);
  const [message, setMessage] = useState('');
  const [pendingTx, setPendingTx] = useState<{ id: string; fee: FeeSchedule; makerId: string } | null>(null);

  const handleSubmitAdd = (e: React.FormEvent) => {
    e.preventDefault();
    const newF: FeeSchedule = {
      fee_code: code,
      fee_name: name,
      fee_type: type,
      calc_type: type === 'TRADING_FEE' ? 'FIXED' : 'PERCENTAGE',
      fee_value: val,
      currency: 'VND',
      status: 'ACTIVE',
    };
    setPendingTx({
      id: `GD-9999-FEE-${Date.now().toString().slice(-4)}`,
      fee: newF,
      makerId: currentUserId,
    });
    setMessage(`[GD 9999] Đã tạo yêu cầu khai báo Biểu phí ${code}. Đang chờ Checker duyệt!`);
    setShowAddModal(false);
  };

  const handleApproveTx = () => {
    if (!pendingTx) return;

    if (pendingTx.makerId === currentUserId) {
      setMessage(`❌ [SOD BREACH SEV-1]: Checker (${currentUserId}) trùng với Maker (${pendingTx.makerId})!`);
      return;
    }

    setFees(prev => [...prev, pendingTx.fee]);
    setMessage(`✅ [GD 9999 APPROVED]: Đã duyệt thành công Biểu phí ${pendingTx.fee.fee_code}!`);
    setPendingTx(null);
  };

  return (
    <div style={{ padding: 24, background: '#0b0e11', color: '#eaecef', minHeight: '100vh', fontFamily: "'Inter', sans-serif" }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <div>
          <div className="bo-crumb">
            <span>Tham số hệ thống</span>
            <span>/</span>
            <span className="bo-sub-sm">Biểu Phí & Lãi Suất (2.2.11)</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', margin: 0 }}>💳 HDSD 2.2.11 - Biểu Phí Giao Dịch & Lãi Suất</h1>
          <p style={{ fontSize: 13, color: '#848e9c', margin: '4px 0 0' }}>Cấu hình gói phí giao dịch phái sinh, phí quản lý ký quỹ và lãi suất tiền gửi</p>
        </div>
        <button onClick={() => setShowAddModal(true)} style={{
          background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer'
        }}>+ Khai Báo Biểu Phí (GD 9999)</button>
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

      {pendingTx && (
        <div style={{ background: '#1e2329', border: '1px dashed #fcd535', borderRadius: 8, padding: 16, marginBottom: 20 }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <div>
              <span style={{ background: '#fcd535', color: '#0b0e11', padding: '2px 8px', borderRadius: 4, fontWeight: 700, fontSize: 11 }}>GD 9999 PENDING</span>
              <h3 style={{ margin: '8px 0 4px', fontSize: 14 }}>Chờ duyệt Biểu phí: <code>{pendingTx.fee.fee_code}</code></h3>
              <p style={{ margin: 0, fontSize: 12, color: '#848e9c' }}>Tên: <b>{pendingTx.fee.fee_name}</b> | Giá trị: <b>{pendingTx.fee.fee_value.toLocaleString()} {pendingTx.fee.calc_type === 'PERCENTAGE' ? '%' : 'VND/Lot'}</b> | Maker: <code>{pendingTx.makerId}</code></p>
            </div>
            <div style={{ display: 'flex', gap: 10 }}>
              <button onClick={handleApproveTx} style={{ background: '#0ecb81', color: '#fff', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' }}>Duyệt Biểu Phí</button>
              <button onClick={() => { setPendingTx(null); setMessage('Đã hủy giao dịch pending'); }} style={{ background: '#2b3139', color: '#848e9c', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Từ chối</button>
            </div>
          </div>
        </div>
      )}

      <div style={{ background: '#1e2329', borderRadius: 8, border: '1px solid #2b3139', overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'left', fontSize: 13 }}>
          <thead>
            <tr style={{ background: '#181a20', borderBottom: '1px solid #2b3139', color: '#848e9c' }}>
              <th style={{ padding: 12 }}>Mã Biểu Phí</th>
              <th style={{ padding: 12 }}>Tên Biểu Phí</th>
              <th style={{ padding: 12 }}>Phân Loại</th>
              <th style={{ padding: 12 }}>Hình Thức Mức Phí</th>
              <th style={{ padding: 12 }}>Giá Trị Áp Dụng</th>
              <th style={{ padding: 12 }}>Trạng Thái</th>
            </tr>
          </thead>
          <tbody>
            {fees.map((f) => (
              <tr key={f.fee_code} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: 12, fontWeight: 700, color: '#fcd535' }}>{f.fee_code}</td>
                <td style={{ padding: 12, fontWeight: 500 }}>{f.fee_name}</td>
                <td style={{ padding: 12 }}><span style={{ background: '#2b3139', padding: '2px 8px', borderRadius: 4, fontSize: 11 }}>{f.fee_type}</span></td>
                <td style={{ padding: 12, color: '#848e9c' }}>{f.calc_type}</td>
                <td style={{ padding: 12, fontVariantNumeric: 'tabular-nums', fontWeight: 600, color: '#0ecb81' }}>
                  {f.fee_value.toLocaleString('vi-VN')} {f.calc_type === 'PERCENTAGE' ? '%' : 'VND/Lot'}
                </td>
                <td style={{ padding: 12 }}>
                  <span style={{ background: 'rgba(14,203,129,0.15)', color: '#0ecb81', padding: '2px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600 }}>{f.status}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {showAddModal && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <form onSubmit={handleSubmitAdd} style={{ background: '#1e2329', padding: 24, borderRadius: 8, width: 440, border: '1px solid #2b3139' }}>
            <h3 style={{ margin: '0 0 16px', color: '#fcd535' }}>GD 9999 - Khai Báo Biểu Phí Mới</h3>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Mã Biểu Phí</label>
              <input type="text" value={code} onChange={(e) => setCode(e.target.value)} required placeholder="FEE_SPECIAL_250" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tên Biểu Phí</label>
              <input type="text" value={name} onChange={(e) => setName(e.target.value)} required placeholder="Biểu Phí Môi Giới Đặc Thù 250k" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 16 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Loại Biểu Phí</label>
                <select value={type} onChange={(e) => setType(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="TRADING_FEE">Giao Dịch (TRADING_FEE)</option>
                  <option value="CASH_INTEREST">Lãi Tiền Gửi (CASH_INTEREST)</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Mức Phí (VND hoặc %)</label>
                <input type="number" value={val} onChange={(e) => setVal(parseFloat(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" onClick={() => setShowAddModal(false)} style={{ background: '#2b3139', color: '#eaecef', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Hủy</button>
              <button type="submit" style={{ background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' }}>Gửi Trình Duyệt GD 9999</button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
