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

// Bảng tham chiếu thị trường tĩnh (HDSD 2.5.1: hiện sàn/trần/TC/sàn khi chọn mã).
// Nguồn thật sẽ thay bằng params/contracts khi có backend.
const MARKET_REF: Record<string, { exchange: string; ceiling: number; ref: number; floor: number; tick: number }> = {
  ZCEU26: { exchange: 'CBOT', ceiling: 700.0, ref: 650.25, floor: 600.0, tick: 0.25 },
  ZLEU26: { exchange: 'CBOT', ceiling: 60.0, ref: 55.4, floor: 50.0, tick: 0.01 },
  SILU26: { exchange: 'COMEX', ceiling: 32.0, ref: 30.5, floor: 29.0, tick: 0.001 },
  CLEU26: { exchange: 'NYMEX', ceiling: 85.0, ref: 78.3, floor: 70.0, tick: 0.01 },
};

const stepBtn: React.CSSProperties = {
  padding: '8px 12px', fontSize: 14, fontWeight: 700,
  background: 'var(--surface-elevated-dark, #2b3139)',
  color: 'var(--text-body, #eaecef)',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-sm, 4px)', cursor: 'pointer',
};

export default function OrderForm({ onSubmit, isLoading }: OrderFormProps) {
  const [formData, setFormData] = useState({
    account_no: '045C000123',
    sub_account_no: '045C000123-1',
    side: 'BUY',
    order_type: 'LO',
    contract_code: 'ZCEU26',
    quantity: 1,
    price: 650.25,
    stop_price: 0,
    time_in_force: 'DAY',
  });
  const [rangeError, setRangeError] = useState('');

  const market = MARKET_REF[formData.contract_code.toUpperCase()];
  const tick = market?.tick ?? 0.25;

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    // HDSD 2.5.1: giá LO phải nằm trong khoảng trần-sàn.
    if (formData.order_type === 'LO' && market) {
      if (formData.price < market.floor || formData.price > market.ceiling) {
        setRangeError(`Giá LO phải nằm trong khoảng sàn ${market.floor} – trần ${market.ceiling} (${formData.contract_code}).`);
        return;
      }
    }
    setRangeError('');
    onSubmit(formData);
  };

  const bumpQty = (d: number) => {
    setFormData({ ...formData, quantity: Math.max(1, formData.quantity + d) });
  };

  const bumpPrice = (d: number) => {
    const next = Math.round((formData.price + d * tick) / tick) * tick;
    setFormData({ ...formData, price: Number(next.toFixed(5)) });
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
          <label style={labelStyle}>Số Tài Khoản</label>
          <input
            type="text"
            value={formData.account_no}
            onChange={(e) => setFormData({ ...formData, account_no: e.target.value })}
            style={inputMonoStyle}
            required
          />
        </div>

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
            list="order-contract-codes"
            value={formData.contract_code}
            onChange={(e) => setFormData({ ...formData, contract_code: e.target.value.toUpperCase() })}
            style={inputMonoStyle}
            placeholder="VD: ZCEU26"
            required
          />
          <datalist id="order-contract-codes">
            {Object.keys(MARKET_REF).map((c) => (
              <option key={c} value={c} />
            ))}
          </datalist>
        </div>

        <div>
          <label style={labelStyle}>Khối Lượng (Lô)</label>
          <div style={{ display: 'flex', gap: 6, alignItems: 'stretch' }}>
            <button type="button" onClick={() => bumpQty(-1)} style={stepBtn} aria-label="Giảm khối lượng">−</button>
            <input
              type="number"
              min="1"
              value={formData.quantity}
              onChange={(e) => setFormData({ ...formData, quantity: parseInt(e.target.value) || 1 })}
              style={{ ...inputMonoStyle, textAlign: 'center' }}
              className="tabular-nums"
              required
            />
            <button type="button" onClick={() => bumpQty(1)} style={stepBtn} aria-label="Tăng khối lượng">+</button>
          </div>
        </div>

        {formData.order_type !== 'MKT' && (
          <div>
            <label style={labelStyle}>Giá Đặt</label>
            <div style={{ display: 'flex', gap: 6, alignItems: 'stretch' }}>
              <button type="button" onClick={() => bumpPrice(-1)} style={stepBtn} aria-label="Giảm giá">−</button>
              <input
                type="number"
                step={tick}
                value={formData.price}
                onChange={(e) => setFormData({ ...formData, price: parseFloat(e.target.value) || 0 })}
                style={{ ...inputMonoStyle, textAlign: 'center' }}
                className="tabular-nums"
                required={formData.order_type === 'LO' || formData.order_type === 'STL'}
              />
              <button type="button" onClick={() => bumpPrice(1)} style={stepBtn} aria-label="Tăng giá">+</button>
            </div>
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

      {market ? (
        <div style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
          {formData.contract_code.toUpperCase()} thuộc sàn <strong style={{ color: 'var(--text-body, #eaecef)' }}>{market.exchange}</strong>
          {' '}· Giá trần <strong className="tabular-nums">{market.ceiling}</strong>
          {' '}· Tham chiếu <strong className="tabular-nums">{market.ref}</strong>
          {' '}· Giá sàn <strong className="tabular-nums">{market.floor}</strong>
          {' '}· Bước giá <strong className="tabular-nums">{market.tick}</strong>
        </div>
      ) : (
        <div style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
          Mã hợp đồng chưa có trong bảng tham chiếu — kiểm tra lại mã trước khi đặt.
        </div>
      )}

      {rangeError && (
        <div style={{
          padding: 12, borderRadius: 6, fontSize: 13, fontWeight: 500,
          background: 'rgba(246,70,93,0.15)', color: '#f6465d',
          border: '1px solid #f6465d',
        }}>
          {rangeError}
        </div>
      )}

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
