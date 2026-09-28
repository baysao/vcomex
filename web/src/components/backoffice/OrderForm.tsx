'use client';

import React, { useState } from 'react';

interface OrderFormProps {
  onSubmit: (formData: any) => void;
  isLoading?: boolean;
}

const labelStyle: React.CSSProperties = {
  display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4,
};

const inputStyle: React.CSSProperties = {
  width: '100%', padding: '8px 12px', fontSize: 13,
  color: 'var(--text-on-dark, #ffffff)',
};

const inputMonoStyle: React.CSSProperties = {
  ...inputStyle, fontFamily: 'var(--font-mono)',
};

export default function OrderForm({ onSubmit, isLoading }: OrderFormProps) {
  const [formData, setFormData] = useState({
    sub_account_no: '045C000123-1',
    side: 'BUY',
    order_type: 'LO',
    contract_code: 'ZCEU26',
    quantity: 1,
    price: 650.25,
    stop_price: 0,
    time_in_force: 'DAY',
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onSubmit(formData);
  };

  const isBuy = formData.side === 'BUY';

  return (
    <form onSubmit={handleSubmit} style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-lg, 8px)', padding: 24,
      display: 'flex', flexDirection: 'column', gap: 16,
    }}>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', gap: 16 }}>
        <div>
          <label style={labelStyle}>Số Tiểu Khoản</label>
          <input
            type="text"
            value={formData.sub_account_no}
            onChange={(e) => setFormData({ ...formData, sub_account_no: e.target.value })}
            style={inputMonoStyle}
            required
          />
        </div>

        <div>
          <label style={labelStyle}>Chiều Giao Dịch</label>
          <select
            value={formData.side}
            onChange={(e) => setFormData({ ...formData, side: e.target.value })}
            style={inputStyle}
          >
            <option value="BUY">MUA (BUY)</option>
            <option value="SELL">BÁN (SELL)</option>
          </select>
        </div>

        <div>
          <label style={labelStyle}>Loại Lệnh</label>
          <select
            value={formData.order_type}
            onChange={(e) => setFormData({ ...formData, order_type: e.target.value })}
            style={inputStyle}
          >
            <option value="LO">LO - Giới Hạn (Limit)</option>
            <option value="MKT">MKT - Thị Trường (Market)</option>
            <option value="STP">STP - Dừng (Stop)</option>
            <option value="STL">STL - Dừng Giới Hạn (Stop Limit)</option>
          </select>
        </div>

        <div>
          <label style={labelStyle}>Mã Hợp Đồng</label>
          <input
            type="text"
            value={formData.contract_code}
            onChange={(e) => setFormData({ ...formData, contract_code: e.target.value.toUpperCase() })}
            style={inputMonoStyle}
            placeholder="VD: ZCEU26"
            required
          />
        </div>

        <div>
          <label style={labelStyle}>Khối Lượng (Lô)</label>
          <input
            type="number"
            min="1"
            value={formData.quantity}
            onChange={(e) => setFormData({ ...formData, quantity: parseInt(e.target.value) || 1 })}
            style={inputMonoStyle}
            className="tabular-nums"
            required
          />
        </div>

        {formData.order_type !== 'MKT' && (
          <div>
            <label style={labelStyle}>Giá Đặt</label>
            <input
              type="number"
              step="0.25"
              value={formData.price}
              onChange={(e) => setFormData({ ...formData, price: parseFloat(e.target.value) || 0 })}
              style={inputMonoStyle}
              className="tabular-nums"
              required={formData.order_type === 'LO' || formData.order_type === 'STL'}
            />
          </div>
        )}

        {(formData.order_type === 'STP' || formData.order_type === 'STL') && (
          <div>
            <label style={labelStyle}>Giá Dừng (Stop Price)</label>
            <input
              type="number"
              step="0.25"
              value={formData.stop_price}
              onChange={(e) => setFormData({ ...formData, stop_price: parseFloat(e.target.value) || 0 })}
              style={inputMonoStyle}
              className="tabular-nums"
              required
            />
          </div>
        )}
      </div>

      <div style={{ paddingTop: 16, display: 'flex', justifyContent: 'flex-end' }}>
        <button
          type="submit"
          disabled={isLoading}
          style={{
            padding: '8px 24px', borderRadius: 'var(--radius-md, 6px)',
            fontSize: 14, fontWeight: 600, color: '#ffffff',
            background: isLoading
              ? 'var(--text-muted, #707a8a)'
              : isBuy
                ? 'var(--trading-up, #0ecb81)'
                : 'var(--trading-down, #f6465d)',
            cursor: isLoading ? 'not-allowed' : 'pointer',
          }}
        >
          {isLoading ? 'Đang Xử Lý...' : `Tạo Lệnh Môi Giới ${isBuy ? 'MUA' : 'BÁN'}`}
        </button>
      </div>
    </form>
  );
}
