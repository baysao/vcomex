'use client';

import React, { useState } from 'react';
import { Order, Contract } from '@/types/trading';
import { Edit3, AlertCircle, X, ChevronUp, ChevronDown } from 'lucide-react';

interface OrderModifyModalProps {
  order: Order;
  contract?: Contract;
  onClose: () => void;
  onConfirm: (orderId: string, newPrice: number, newQuantity: number) => void;
}

const stepBtn: React.CSSProperties = {
  padding: '8px 12px', background: 'var(--surface-elevated-dark, #2b3139)',
  color: 'var(--text-on-dark, #ffffff)', fontWeight: 700,
  borderRadius: 'var(--radius-md, 6px)', fontSize: 14,
};

const numInput: React.CSSProperties = {
  flex: 1, padding: '8px 12px', fontSize: 13, textAlign: 'center',
  color: 'var(--text-on-dark, #ffffff)',
  background: 'var(--canvas-dark, #0b0e11)',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-md, 6px)',
  fontFamily: 'var(--font-mono)', fontWeight: 700,
};

export default function OrderModifyModal({
  order,
  contract,
  onClose,
  onConfirm,
}: OrderModifyModalProps) {
  const tickSize = contract?.tickSize || 0.25;
  const initialMarginVND = contract?.initialMarginVND || 35000000;

  const [newPrice, setNewPrice] = useState<number>(order.price);
  const [newQuantity, setNewQuantity] = useState<number>(order.quantity);

  // Calculate IM Diff
  const currentIM = initialMarginVND * order.quantity;
  const newIM = initialMarginVND * newQuantity;
  const imDiff = newIM - currentIM;

  const handlePriceStep = (dir: 1 | -1) => {
    setNewPrice((prev) => +(prev + dir * tickSize).toFixed(2));
  };

  const handleQtyStep = (dir: 1 | -1) => {
    setNewQuantity((prev) => Math.max(1, prev + dir));
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onConfirm(order.orderId, newPrice, newQuantity);
    onClose();
  };

  const isBuy = order.side === 'BUY';

  return (
    <div className="modal-overlay">
      <div className="modal-card" style={{ color: 'var(--text-on-dark, #ffffff)' }}>
        <div style={{
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
          paddingBottom: 12, marginBottom: 16,
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, color: 'var(--primary, #fcd535)' }}>
            <Edit3 style={{ width: 20, height: 20 }} />
            <h3 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Sửa Lệnh Chờ (Order Amendment)</h3>
          </div>
          <button onClick={onClose} style={{ background: 'transparent', border: 'none', color: 'var(--text-muted, #707a8a)', cursor: 'pointer' }} aria-label="Đóng">
            <X style={{ width: 16, height: 16 }} />
          </button>
        </div>

        {/* Order Details Header */}
        <div style={{
          padding: 12, background: 'var(--canvas-dark, #0b0e11)',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
          borderRadius: 'var(--radius-md, 6px)', marginBottom: 16, fontSize: 12,
          display: 'flex', flexDirection: 'column', gap: 4,
        }}>
          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
            <span style={{ color: 'var(--text-muted-strong, #929aa5)' }}>Mã Lệnh / Hợp Đồng:</span>
            <span style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{order.orderId} ({order.symbol})</span>
          </div>
          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
            <span style={{ color: 'var(--text-muted-strong, #929aa5)' }}>Chiều &amp; Loại Lệnh:</span>
            <span style={{
              fontWeight: 700,
              color: isBuy ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)',
            }}>
              {order.side} - {order.orderType}
            </span>
          </div>
        </div>

        <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 16, fontSize: 12 }}>
          {/* Price Adjustment */}
          <div>
            <label style={{ display: 'block', color: 'var(--text-body, #eaecef)', marginBottom: 4, fontWeight: 500 }}>Giá Đặt Mới (Price)</label>
            <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
              <button type="button" onClick={() => handlePriceStep(-1)} style={stepBtn} aria-label="Giảm giá">
                -
              </button>
              <input
                type="number"
                step={tickSize}
                value={newPrice}
                onChange={(e) => setNewPrice(parseFloat(e.target.value) || 0)}
                style={numInput}
                className="tabular-nums"
              />
              <button type="button" onClick={() => handlePriceStep(1)} style={stepBtn} aria-label="Tăng giá">
                +
              </button>
            </div>
            <div className="tabular-nums" style={{ fontSize: 10, color: 'var(--text-muted, #707a8a)', marginTop: 4 }}>Giá cũ: {order.price} | Bước giá: {tickSize}</div>
          </div>

          {/* Quantity Adjustment */}
          <div>
            <label style={{ display: 'block', color: 'var(--text-body, #eaecef)', marginBottom: 4, fontWeight: 500 }}>Khối Lượng Mới (Lot)</label>
            <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
              <button type="button" onClick={() => handleQtyStep(-1)} style={stepBtn} aria-label="Giảm khối lượng">
                -
              </button>
              <input
                type="number"
                min={1}
                value={newQuantity}
                onChange={(e) => setNewQuantity(parseInt(e.target.value) || 1)}
                style={numInput}
                className="tabular-nums"
              />
              <button type="button" onClick={() => handleQtyStep(1)} style={stepBtn} aria-label="Tăng khối lượng">
                +
              </button>
            </div>
            <div style={{ fontSize: 10, color: 'var(--text-muted, #707a8a)', marginTop: 4 }}>Khối lượng cũ: {order.quantity} lot</div>
          </div>

          {/* Margin impact notice */}
          {imDiff !== 0 && (
            <div style={{
              padding: 12, background: 'rgba(252,213,53,0.1)',
              border: '1px solid var(--primary, #fcd535)',
              borderRadius: 'var(--radius-md, 6px)',
              color: 'var(--primary, #fcd535)', fontSize: 11,
              display: 'flex', alignItems: 'flex-start', gap: 8,
            }}>
              <AlertCircle style={{ width: 16, height: 16, flexShrink: 0, marginTop: 2 }} />
              <div>
                <span style={{ fontWeight: 700 }}>Thay đổi ký quỹ yêu cầu:</span>{' '}
                <span className="tabular-nums">
                  {imDiff > 0 ? `+${imDiff.toLocaleString('vi-VN')} VND (Tăng ký quỹ)` : `${imDiff.toLocaleString('vi-VN')} VND (Giảm ký quỹ)`}
                </span>
              </div>
            </div>
          )}

          <div style={{ display: 'flex', gap: 12, paddingTop: 8 }}>
            <button
              type="button"
              onClick={onClose}
              style={{
                width: '33%', background: 'var(--surface-elevated-dark, #2b3139)',
                color: 'var(--text-on-dark, #ffffff)', fontWeight: 500,
                padding: '8px 0', borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
              }}
            >
              Hủy bỏ
            </button>
            <button
              type="submit"
              style={{
                flex: 1, background: 'var(--primary, #fcd535)',
                color: 'var(--on-primary, #181a20)', fontWeight: 700,
                padding: '8px 0', borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
              }}
            >
              Xác Nhận Sửa Lệnh
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
