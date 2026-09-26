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
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-bold text-white tracking-tight">Hủy / Sửa & Duyệt Lệnh (Cancel / Modify Orders)</h1>
          <p className="text-xs text-slate-400 mt-1">HDSD Section 2.5.2 - Duyệt lệnh SoD và Quản lý Lệnh Chờ Khớp</p>
        </div>
        <div className="flex space-x-2">
          <Link
            href="/backoffice/orders/place"
            className="px-3 py-1.5 rounded bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-medium"
          >
            + Đặt Lệnh Mới
          </Link>
        </div>
      </div>

      {successMsg && (
        <div className="p-4 rounded-lg bg-emerald-500/10 border border-emerald-500/30 text-emerald-400 text-sm font-medium">
          ✓ {successMsg}
        </div>
      )}

      {errorMsg && (
        <div className="p-4 rounded-lg bg-rose-500/10 border border-rose-500/30 text-rose-400 text-sm font-medium">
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
