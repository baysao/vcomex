'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import OrderForm from '@/components/backoffice/OrderForm';

export default function BrokerOrderPlacePage() {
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

  const handleCreateOrder = (formData: any) => {
    setIsLoading(true);
    setSuccessMsg('');
    setErrorMsg('');

    setTimeout(() => {
      setIsLoading(false);
      setSuccessMsg(`Đã khởi tạo lệnh Môi Giới MUA ${formData.quantity} lô ${formData.contract_code} (GD 9999). Chờ duyệt SoD.`);
    }, 600);
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-bold text-white tracking-tight">Đặt Lệnh Môi Giới (Broker Order Entry)</h1>
          <p className="text-xs text-slate-400 mt-1">HDSD Section 2.5.1 - Nhập lệnh môi giới thay mặt khách hàng</p>
        </div>
        <div className="flex space-x-2">
          <Link
            href="/backoffice/orders/cancel-modify"
            className="px-3 py-1.5 rounded bg-slate-800 hover:bg-slate-700 text-slate-300 text-xs font-medium border border-slate-700"
          >
            Quản Lý Lệnh Chờ Duyệt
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

      {/* Thông tin tài khoản khách hàng */}
      <div className="bg-slate-900 border border-slate-800 rounded-lg p-5">
        <h2 className="text-xs font-semibold text-slate-400 uppercase tracking-wider mb-3">Thông Tin Tài Khoản Khách Hàng</h2>
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-xs">
          <div className="bg-slate-950 p-3 rounded border border-slate-800">
            <div className="text-slate-500">Tiểu khoản</div>
            <div className="text-amber-400 font-mono font-bold mt-1">{accountInfo.sub_account_no}</div>
          </div>
          <div className="bg-slate-950 p-3 rounded border border-slate-800">
            <div className="text-slate-500">Tên khách hàng</div>
            <div className="text-white font-semibold mt-1">{accountInfo.customer_name}</div>
          </div>
          <div className="bg-slate-950 p-3 rounded border border-slate-800">
            <div className="text-slate-500">Số dư tiền mặt</div>
            <div className="text-white font-mono font-semibold tabular-nums mt-1">{accountInfo.cash_balance.toLocaleString()} VND</div>
          </div>
          <div className="bg-slate-950 p-3 rounded border border-slate-800">
            <div className="text-slate-500">Ký quỹ khả dụng</div>
            <div className="text-emerald-400 font-mono font-semibold tabular-nums mt-1">{accountInfo.usable_margin.toLocaleString()} VND</div>
          </div>
        </div>
      </div>

      {/* Form đặt lệnh */}
      <OrderForm onSubmit={handleCreateOrder} isLoading={isLoading} />
    </div>
  );
}
