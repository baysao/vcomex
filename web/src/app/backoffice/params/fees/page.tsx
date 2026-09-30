'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';

interface FeeSchedule {
  fee_code: string;
  fee_name: string;
  fee_type: string;
  fee_nature: string;
  fee_scope: string;
  min_value: number;
  max_value: number;
  fee_category: string;
  calc_type: string;
  fee_value: number;
  currency: string;
  status: string;
  effective_date: string;
  expiry_date: string;
  channel: string;
  order_side: string;
  calc_base: string;
}

const INITIAL_FEES: FeeSchedule[] = [
  { fee_code: 'FEE_STD_TRADING', fee_name: 'Biểu Phí Giao Dịch Tiêu Chuẩn MXV + TVKD', fee_type: 'TRADING_FEE', fee_nature: 'SYSTEM', fee_scope: 'ALL', min_value: 0, max_value: 1000000, fee_category: 'FIXED', calc_type: 'FIXED', fee_value: 350000, currency: 'VND', status: 'ACTIVE', effective_date: '2026-01-01', expiry_date: '2126-01-01', channel: 'ALL', order_side: 'ALL', calc_base: 'QUANTITY' },
  { fee_code: 'FEE_VIP_TRADING', fee_name: 'Biểu Phí Ưu Đãi Khách Hàng VIP', fee_type: 'TRADING_FEE', fee_nature: 'CUSTOMER', fee_scope: 'ALL', min_value: 0, max_value: 500000, fee_category: 'FIXED', calc_type: 'FIXED', fee_value: 280000, currency: 'VND', status: 'ACTIVE', effective_date: '2026-01-01', expiry_date: '2126-01-01', channel: 'ONLINE', order_side: 'ALL', calc_base: 'QUANTITY' },
  { fee_code: 'INTEREST_CASH_VND', fee_name: 'Lãi Suất Tiền Gửi Chờ Giao Dịch VND', fee_type: 'CASH_INTEREST', fee_nature: 'SYSTEM', fee_scope: 'ALL', min_value: 0, max_value: 100, fee_category: 'FIXED', calc_type: 'PERCENTAGE', fee_value: 2.5, currency: 'VND', status: 'ACTIVE', effective_date: '2026-01-01', expiry_date: '2126-01-01', channel: 'ALL', order_side: 'ALL', calc_base: 'VALUE' },
];

export default function FeeSchedulesPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [fees, setFees] = useState<FeeSchedule[]>(INITIAL_FEES);
  const [showAddModal, setShowAddModal] = useState(false);
  const [code, setCode] = useState('');
  const [name, setName] = useState('');
  const [type, setType] = useState('TRADING_FEE');
  const [nature, setNature] = useState('SYSTEM');
  const [scope, setScope] = useState('ALL');
  const [minVal, setMinVal] = useState(0);
  const [maxVal, setMaxVal] = useState(0);
  const [category, setCategory] = useState('FIXED');
  const [calcType, setCalcType] = useState('FIXED');
  const [val, setVal] = useState(300000);
  const [status, setStatus] = useState('ACTIVE');
  const [effDate, setEffDate] = useState('2026-09-28');
  const [expDate, setExpDate] = useState('2126-09-28');
  const [channel, setChannel] = useState('ALL');
  const [side, setSide] = useState('ALL');
  const [calcBase, setCalcBase] = useState('QUANTITY');
  const [message, setMessage] = useState('');
  const [pendingTx, setPendingTx] = useState<{ id: string; fee: FeeSchedule; makerId: string } | null>(null);

  const handleSubmitAdd = (e: React.FormEvent) => {
    e.preventDefault();
    const newF: FeeSchedule = {
      fee_code: code,
      fee_name: name,
      fee_type: type,
      fee_nature: nature,
      fee_scope: scope,
      min_value: minVal,
      max_value: maxVal,
      fee_category: category,
      calc_type: calcType,
      fee_value: val,
      currency: 'VND',
      status: status,
      effective_date: effDate,
      expiry_date: expDate,
      channel: channel,
      order_side: side,
      calc_base: calcBase,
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
            <span className="bo-sub-sm">Quản Lý Biểu Phí Giao Dịch</span>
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
          <form onSubmit={handleSubmitAdd} style={{ background: '#1e2329', padding: 24, borderRadius: 8, width: 640, maxHeight: '90vh', overflowY: 'auto', border: '1px solid #2b3139' }}>
            <h3 style={{ margin: '0 0 16px', color: '#fcd535' }}>GD 9999 - Khai Báo Biểu Phí Mới</h3>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Biểu phí *</label>
              <input type="text" value={code} onChange={(e) => setCode(e.target.value)} required placeholder="FEE_SPECIAL_250" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tên biểu phí *</label>
              <input type="text" value={name} onChange={(e) => setName(e.target.value)} required placeholder="Biểu Phí Môi Giới Đặc Thù 250k" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Loại biểu phí *</label>
                <select value={type} onChange={(e) => setType(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="TRADING_FEE">Phí giao dịch</option>
                  <option value="CASH_INTEREST">Lãi tiền gửi (Cash on hand)</option>
                  <option value="IM_INTEREST">Lãi tiền gửi (IM)</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tính chất biểu phí *</label>
                <select value={nature} onChange={(e) => setNature(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="SYSTEM">Hệ thống (tất cả loại hình)</option>
                  <option value="PRODUCT">Sản phẩm (gán loại hình TKGD)</option>
                  <option value="CUSTOMER">Khách hàng (gán trực tiếp)</option>
                </select>
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Phạm vi áp dụng *</label>
                <select value={scope} onChange={(e) => setScope(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="ALL">Toàn bộ</option>
                  <option value="COMMODITY">Theo mã hàng hóa</option>
                  <option value="CONTRACT">Theo mã hợp đồng</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Giá trị tối thiểu</label>
                <input type="number" value={minVal} onChange={(e) => setMinVal(parseFloat(e.target.value))} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Giá trị tối đa</label>
                <input type="number" value={maxVal} onChange={(e) => setMaxVal(parseFloat(e.target.value))} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Loại *</label>
                <select value={category} onChange={(e) => setCategory(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="FIXED">Cố định</option>
                  <option value="TIERED" disabled>Lũy tiến (chưa sử dụng)</option>
                  <option value="MONTHLY_TIER" disabled>Bậc tháng (chưa sử dụng)</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Cách tính *</label>
                <select value={calcType} onChange={(e) => setCalcType(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="FIXED">Giá trị cố định</option>
                  <option value="PERCENTAGE">Tỷ lệ phần trăm</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Giá trị quy định *</label>
                <input type="number" value={val} onChange={(e) => setVal(parseFloat(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Trạng thái *</label>
                <select value={status} onChange={(e) => setStatus(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="ACTIVE">Hoạt động</option>
                  <option value="INACTIVE">Không hoạt động</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Ngày hiệu lực *</label>
                <input type="date" value={effDate} onChange={(e) => setEffDate(e.target.value)} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Ngày hết hạn *</label>
                <input type="date" value={expDate} onChange={(e) => setExpDate(e.target.value)} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 10, marginBottom: 16 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Kênh giao dịch *</label>
                <select value={channel} onChange={(e) => setChannel(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  {['ALL', 'ONLINE', 'FLOOR', 'CALL_CENTER', 'MOBILE', 'OPEN_API'].map((c) => (
                    <option key={c} value={c}>{c === 'ALL' ? 'ALL (tất cả kênh)' : c}</option>
                  ))}
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Loại lệnh *</label>
                <select value={side} onChange={(e) => setSide(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="ALL">ALL (mua và bán)</option>
                  <option value="BUY">Mua</option>
                  <option value="SELL">Bán</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tính theo *</label>
                <select value={calcBase} onChange={(e) => setCalcBase(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="VALUE">Giá trị giao dịch</option>
                  <option value="QUANTITY">Số lượng giao dịch</option>
                </select>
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
