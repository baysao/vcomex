'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import OrderList from '@/components/backoffice/OrderList';
import PositionCloseForm from '@/components/backoffice/PositionCloseForm';

export default function CancelModifyOrdersPage() {
  const [currentUserId] = useState('1002'); // Current backoffice user (Checker)
  const [successMsg, setSuccessMsg] = useState('');
  const [errorMsg, setErrorMsg] = useState('');

  const [orders, setOrders] = useState([
    {
      order_id: 'ORD-1001',
      sub_account_no: '045C000123-1',
      contract_code: 'ZCEU26',
      side: 'BUY',
      order_type: 'LO',
      quantity: 5,
      price: 650.25,
      status: 'PENDING',
      maker_id: '1001',
    },
    {
      order_id: 'ORD-1002',
      sub_account_no: '045C000123-1',
      contract_code: 'ZLEK26',
      side: 'SELL',
      order_type: 'LO',
      quantity: 2,
      price: 62.5,
      status: 'SENT',
      maker_id: '1001',
    },
    {
      order_id: 'ORD-1003',
      sub_account_no: '045C000456-1',
      contract_code: 'ZCEU26',
      side: 'BUY',
      order_type: 'MKT',
      quantity: 10,
      price: 0,
      status: 'PENDING',
      maker_id: '1002', // Self-created
    },
  ]);

  const mockPosition = {
    sub_account_no: '045C000123-1',
    contract_code: 'ZCEU26',
    long_qty: 5,
    short_qty: 0,
  };

  const handleApprove = (orderId: string) => {
    setSuccessMsg('');
    setErrorMsg('');
    setOrders((prev) =>
      prev.map((o) => (o.order_id === orderId ? { ...o, status: 'SENT' } : o))
    );
    setSuccessMsg(`Đã duyệt lệnh ${orderId} và gửi Order Engine thành công.`);
  };

  const handleReject = (orderId: string) => {
    setSuccessMsg('');
    setErrorMsg('');
    setOrders((prev) =>
      prev.map((o) => (o.order_id === orderId ? { ...o, status: 'REJECTED' } : o))
    );
    setSuccessMsg(`Đã từ chối lệnh ${orderId}.`);
  };

  const handleCancel = (orderId: string) => {
    setSuccessMsg('');
    setErrorMsg('');
    setOrders((prev) =>
      prev.map((o) => (o.order_id === orderId ? { ...o, status: 'CANCELLED' } : o))
    );
    setSuccessMsg(`Đã gửi yêu cầu hủy lệnh ${orderId} lên Sở MXV.`);
  };

  const handleClosePos = (pos: any) => {
    setSuccessMsg(`Đã phát sinh lệnh tất toán vị thế ${pos.long_qty} lô ${pos.contract_code} cho tiểu khoản ${pos.sub_account_no}.`);
  };

  const handleReversePos = (pos: any) => {
    setSuccessMsg(`Đã phát sinh lệnh đảo chiều vị thế ${pos.contract_code} cho tiểu khoản ${pos.sub_account_no}.`);
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <div>
          <div className="bo-crumb">
            <span>Lệnh</span>
            <span>/</span>
            <span className="bo-sub-sm">Đẩy Lệnh Hủy/Sửa</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', letterSpacing: '-0.3px' }}>Hủy / Sửa & Duyệt Lệnh (Cancel / Modify Orders)</h1>
          <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', marginTop: 4 }}>HDSD Section 2.5.2 - Duyệt lệnh SoD và Quản lý Lệnh Chờ Khớp</p>
        </div>
        <div style={{ display: 'flex', gap: 8 }}>
          <Link
            href="/backoffice/orders/place"
            style={{
              padding: '6px 12px', borderRadius: 'var(--radius-md, 6px)',
              background: 'var(--trading-up, #0ecb81)', color: '#ffffff',
              fontSize: 12, fontWeight: 500, textDecoration: 'none',
            }}
          >
            + Đặt Lệnh Mới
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

      {/* Danh sách lệnh */}
      <OrderList
        orders={orders}
        onApprove={handleApprove}
        onReject={handleReject}
        onCancel={handleCancel}
        currentUserId={currentUserId}
      />

      {/* Xử lý vị thế mở */}
      <PositionCloseForm
        position={mockPosition}
        onClosePosition={handleClosePos}
        onReversePosition={handleReversePos}
      />
    </div>
  );
}
