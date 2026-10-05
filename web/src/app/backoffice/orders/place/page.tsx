'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import OrderForm from '@/components/backoffice/OrderForm';
import { useBackoffice } from '../../context';
import { createOrder, errText } from '@/lib/ordersApi';

export default function BrokerOrderPlacePage() {
  const { currentUserId } = useBackoffice();
  const [successMsg, setSuccessMsg] = useState('');
  const [errorMsg, setErrorMsg] = useState('');
  const [isLoading, setIsLoading] = useState(false);

  // Account details simulation
  const accountInfo = {
    sub_account_no: '045C000123-1',
    customer_name: 'Nguyễn Văn An',
    cash_balance: 500000000,
    usable_margin: 350000000,
  };

  const handleCreateOrder = async (formData: any) => {
    setIsLoading(true);
    setSuccessMsg('');
    setErrorMsg('');
    try {
      // Tiền là string 4 chữ số thập phân (Rule #1) — `toFixed` chỉ định dạng
      // ô input number của form (KHÔNG phải tiền đang lưu trong state số).
      const created = await createOrder(
        {
          sub_account_no: formData.sub_account_no,
          customer_id: formData.account_no,
          side: formData.side,
          order_type: formData.order_type,
          contract_code: String(formData.contract_code).toUpperCase(),
          quantity: formData.quantity,
          price: formData.order_type === 'MKT' ? '0.0000' : Number(formData.price).toFixed(4),
          stop_price: Number(formData.stop_price) > 0 ? Number(formData.stop_price).toFixed(4) : '0.0000',
          time_in_force: formData.time_in_force,
          maker_id: currentUserId,
        },
        currentUserId,
      );
      setSuccessMsg(
        `Đã khởi tạo lệnh ${created.order_id}: ${formData.side} ${formData.quantity} lô ${created.contract_code} (giá ${created.price}). Chờ duyệt SoD.`,
      );
    } catch (err) {
      setErrorMsg(errText(err));
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <div>
          <div className="bo-crumb">
            <span>Lệnh</span>
            <span>/</span>
            <span className="bo-sub-sm">Đặt Lệnh Môi Giới</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', letterSpacing: '-0.3px' }}>Đặt Lệnh Môi Giới (Broker Order Entry)</h1>
          <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', marginTop: 4 }}>HDSD Section 2.5.1 - Nhập lệnh môi giới thay mặt khách hàng</p>
        </div>
        <div style={{ display: 'flex', gap: 8 }}>
          <Link
            href="/backoffice/orders/cancel-modify"
            style={{
              padding: '6px 12px', borderRadius: 'var(--radius-md, 6px)',
              background: 'var(--surface-elevated-dark, #2b3139)', color: 'var(--text-muted-strong, #929aa5)',
              fontSize: 13, fontWeight: 500, border: '1px solid var(--hairline-on-dark, #2b3139)',
              textDecoration: 'none',
            }}
          >
            Quản Lý Lệnh Chờ Duyệt
          </Link>
        </div>
      </div>

      {successMsg && (
        <div style={{
          padding: 16, borderRadius: 'var(--radius-lg, 8px)',
          background: 'var(--trading-up-bg, rgba(14,203,129,0.12))',
          border: '1px solid rgba(14,203,129,0.3)',
          color: 'var(--trading-up, #0ecb81)', fontSize: 14, fontWeight: 500,
        }}>
          ✓ {successMsg}
        </div>
      )}

      {errorMsg && (
        <div style={{
          padding: 16, borderRadius: 'var(--radius-lg, 8px)',
          background: 'var(--trading-down-bg, rgba(246,70,93,0.12))',
          border: '1px solid rgba(246,70,93,0.3)',
          color: 'var(--trading-down, #f6465d)', fontSize: 14, fontWeight: 500,
        }}>
          ✕ {errorMsg}
        </div>
      )}

      {/* Thông tin tài khoản khách hàng */}
      <div style={{
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-lg, 8px)', padding: 20,
      }}>
        <h2 style={{
          fontSize: 12, fontWeight: 600, color: 'var(--text-muted-strong, #929aa5)',
          textTransform: 'uppercase', letterSpacing: '0.5px', marginBottom: 12,
        }}>Thông Tin Tài Khoản Khách Hàng</h2>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: 16, fontSize: 12 }}>
          <div style={{ background: 'var(--canvas-dark, #0b0e11)', padding: 12, borderRadius: 'var(--radius-md, 6px)', border: '1px solid var(--hairline-on-dark, #2b3139)' }}>
            <div style={{ color: 'var(--text-muted, #707a8a)' }}>Tiểu khoản</div>
            <div style={{ color: 'var(--primary, #fcd535)', fontFamily: 'var(--font-mono)', fontWeight: 700, marginTop: 4 }}>{accountInfo.sub_account_no}</div>
          </div>
          <div style={{ background: 'var(--canvas-dark, #0b0e11)', padding: 12, borderRadius: 'var(--radius-md, 6px)', border: '1px solid var(--hairline-on-dark, #2b3139)' }}>
            <div style={{ color: 'var(--text-muted, #707a8a)' }}>Tên khách hàng</div>
            <div style={{ color: 'var(--text-on-dark, #ffffff)', fontWeight: 600, marginTop: 4 }}>{accountInfo.customer_name}</div>
          </div>
          <div style={{ background: 'var(--canvas-dark, #0b0e11)', padding: 12, borderRadius: 'var(--radius-md, 6px)', border: '1px solid var(--hairline-on-dark, #2b3139)' }}>
            <div style={{ color: 'var(--text-muted, #707a8a)' }}>Số dư tiền mặt</div>
            <div className="tabular-nums" style={{ color: 'var(--text-on-dark, #ffffff)', fontFamily: 'var(--font-mono)', fontWeight: 600, marginTop: 4 }}>{accountInfo.cash_balance.toLocaleString('vi-VN')} VND</div>
          </div>
          <div style={{ background: 'var(--canvas-dark, #0b0e11)', padding: 12, borderRadius: 'var(--radius-md, 6px)', border: '1px solid var(--hairline-on-dark, #2b3139)' }}>
            <div style={{ color: 'var(--text-muted, #707a8a)' }}>Ký quỹ khả dụng</div>
            <div className="tabular-nums" style={{ color: 'var(--trading-up, #0ecb81)', fontFamily: 'var(--font-mono)', fontWeight: 600, marginTop: 4 }}>{accountInfo.usable_margin.toLocaleString('vi-VN')} VND</div>
          </div>
        </div>
      </div>

      {/* Form đặt lệnh */}
      <OrderForm onSubmit={handleCreateOrder} isLoading={isLoading} />
    </div>
  );
}
