'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { CustomerStatus } from '@/types/customer';

export default function CustomerDetailPage({ params }: { params: { id: string } }) {
  const customerId = params.id;

  const [customer, setCustomer] = useState({
    customer_id: customerId,
    customer_code: '045C000123',
    full_name: 'Nguyễn Văn An',
    customer_type: 'INDIVIDUAL',
    resident_status: 'DOMESTIC',
    id_type: 'CCCD',
    id_number: '012345678901',
    id_issue_date: '2021-05-10',
    id_issue_place: 'Cục CSQLHC về TTXH',
    dob: '1990-05-15',
    gender: 'MALE',
    email: 'nguyenvanan@gmail.com',
    phone_number: '0903123456',
    address: '123 Đường Lê Lợi, Phường Bến Nghé, Quận 1, TP.HCM',
    mailing_address: '123 Đường Lê Lợi, Phường Bến Nghé, Quận 1, TP.HCM',
    nationality: 'Việt Nam',
    marital_status: 'Đã kết hôn',
    status: 'ACTIVE' as CustomerStatus,
    is_online_trading: true,
    is_call_trading: true,
    maker_id: 1001,
    checker_id: 1002,
    approved_at: '2026-09-20 10:30:00',
    created_at: '2026-09-20 09:15:00',
    version_id: 2,
  });

  const documents = [
    { doc_type: 'CCCD Mặt trước', doc_number: '012345678901', verified: true },
    { doc_type: 'CCCD Mặt sau', doc_number: '012345678901', verified: true },
  ];

  const bankAccounts = [
    { bank_name: 'Techcombank', bank_code: 'TCB', account_number: '1903123456789', account_holder: 'NGUYEN VAN AN', is_default: true },
  ];

  return (
    <div className="space-y-6 max-w-5xl mx-auto">
      {/* Top Header */}
      <div className="flex items-center justify-between border-b border-slate-800 pb-4">
        <div>
          <div className="flex items-center gap-2 text-xs text-slate-400 mb-1">
            <Link href="/backoffice/customers" className="hover:text-slate-200">
              Quản lý Khách hàng
            </Link>
            <span>/</span>
            <span className="text-yellow-500 font-medium">Hồ sơ #{customer.customer_code}</span>
          </div>
          <h1 className="text-2xl font-bold text-slate-100">{customer.full_name}</h1>
        </div>
        <Link
          href="/backoffice/customers"
          className="px-4 py-2 text-sm font-semibold bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-lg border border-slate-700"
        >
          Quay lại danh sách
        </Link>
      </div>

      {/* Main Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Left 2 Cols: Details */}
        <div className="lg:col-span-2 space-y-6">
          {/* Status Banner */}
          <div className="p-4 bg-slate-900 border border-slate-800 rounded-xl flex items-center justify-between">
            <div>
              <span className="text-xs text-slate-400 block">Trạng thái Hồ sơ</span>
              <span className="text-sm font-bold text-emerald-400">ĐÃ KÍCH HOẠT (ACTIVE)</span>
            </div>
            <div className="text-right">
              <span className="text-xs text-slate-400 block">Mã Lưu Ký TVKD</span>
              <span className="text-sm font-mono font-bold text-yellow-500">{customer.customer_code}</span>
            </div>
          </div>

          {/* Info Card */}
          <div className="p-6 bg-slate-900 border border-slate-800 rounded-xl space-y-4">
            <h3 className="text-sm font-bold text-slate-200 border-b border-slate-800 pb-2">Thông Tin Định Danh Khách Hàng</h3>
            <div className="grid grid-cols-2 gap-4 text-xs">
              <div>
                <span className="text-slate-400 block">Họ và tên:</span>
                <span className="font-semibold text-slate-100">{customer.full_name}</span>
              </div>
              <div>
                <span className="text-slate-400 block">Loại khách hàng:</span>
                <span className="font-semibold text-slate-100">{customer.customer_type}</span>
              </div>
              <div>
                <span className="text-slate-400 block">Số CCCD/CMND:</span>
                <span className="font-mono font-semibold text-slate-100">{customer.id_number}</span>
              </div>
              <div>
                <span className="text-slate-400 block">Ngày cấp / Nơi cấp:</span>
                <span className="text-slate-200">{customer.id_issue_date} - {customer.id_issue_place}</span>
              </div>
              <div>
                <span className="text-slate-400 block">Email:</span>
                <span className="text-slate-200">{customer.email}</span>
              </div>
              <div>
                <span className="text-slate-400 block">Số điện thoại:</span>
                <span className="text-slate-200">{customer.phone_number}</span>
              </div>
              <div className="col-span-2">
                <span className="text-slate-400 block">Địa chỉ đăng ký:</span>
                <span className="text-slate-200">{customer.address}</span>
              </div>
            </div>
          </div>

          {/* KYC Documents */}
          <div className="p-6 bg-slate-900 border border-slate-800 rounded-xl space-y-4">
            <h3 className="text-sm font-bold text-slate-200 border-b border-slate-800 pb-2">Giấy Tờ Định Danh (KYC Documents)</h3>
            <div className="space-y-3">
              {documents.map((d, idx) => (
                <div key={idx} className="p-3 bg-slate-950 border border-slate-800 rounded-lg flex items-center justify-between text-xs">
                  <div>
                    <div className="font-semibold text-slate-200">{d.doc_type}</div>
                    <div className="text-slate-400 font-mono">Số: {d.doc_number}</div>
                  </div>
                  <span className="px-2 py-0.5 rounded bg-emerald-500/20 text-emerald-400 font-semibold border border-emerald-500/30">
                    Đã xác minh (KYC Passed)
                  </span>
                </div>
              ))}
            </div>
          </div>

          {/* Bank Accounts */}
          <div className="p-6 bg-slate-900 border border-slate-800 rounded-xl space-y-4">
            <h3 className="text-sm font-bold text-slate-200 border-b border-slate-800 pb-2">Tài Khoản Ngân Hàng Thụ Hưởng</h3>
            <div className="space-y-3">
              {bankAccounts.map((b, idx) => (
                <div key={idx} className="p-3 bg-slate-950 border border-slate-800 rounded-lg flex items-center justify-between text-xs">
                  <div>
                    <div className="font-semibold text-slate-200">{b.bank_name} ({b.bank_code})</div>
                    <div className="text-slate-400 font-mono">STK: {b.account_number} - Chủ TK: {b.account_holder}</div>
                  </div>
                  {b.is_default && (
                    <span className="px-2 py-0.5 rounded bg-yellow-500/20 text-yellow-400 font-semibold border border-yellow-500/30">
                      Mặc định
                    </span>
                  )}
                </div>
              ))}
            </div>
          </div>
        </div>

        {/* Right 1 Col: Audit Log & Maker-Checker Timeline */}
        <div className="space-y-6">
          <div className="p-6 bg-slate-900 border border-slate-800 rounded-xl space-y-4">
            <h3 className="text-sm font-bold text-slate-200 border-b border-slate-800 pb-2">Lịch Sử Duyệt (Maker-Checker Audit)</h3>
            <div className="space-y-4 text-xs">
              <div className="relative pl-6 border-l-2 border-slate-700 space-y-1">
                <div className="absolute -left-[9px] top-0 w-4 h-4 rounded-full bg-emerald-500 border-2 border-slate-900" />
                <div className="font-bold text-slate-100">Đã Phê Duyệt Hồ Sơ</div>
                <div className="text-slate-400">Checker ID: #{customer.checker_id}</div>
                <div className="text-slate-500">{customer.approved_at}</div>
              </div>

              <div className="relative pl-6 border-l-2 border-slate-700 space-y-1">
                <div className="absolute -left-[9px] top-0 w-4 h-4 rounded-full bg-yellow-500 border-2 border-slate-900" />
                <div className="font-bold text-slate-100">Tạo Mới Hồ Sơ</div>
                <div className="text-slate-400">Maker ID: #{customer.maker_id}</div>
                <div className="text-slate-500">{customer.created_at}</div>
              </div>
            </div>
          </div>

          <div className="p-6 bg-slate-900 border border-slate-800 rounded-xl space-y-3 text-xs">
            <h3 className="text-sm font-bold text-slate-200 border-b border-slate-800 pb-2">Kiểm Soát An Toàn (SoD Guard)</h3>
            <p className="text-slate-400 leading-relaxed">
              Hệ thống áp dụng WORM Audit Trail & Nguyên tắc Bất kiêm nhiệm. Người tạo hồ sơ (Maker) bị cấm tự phê duyệt (Checker) trên cùng một tài khoản.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
