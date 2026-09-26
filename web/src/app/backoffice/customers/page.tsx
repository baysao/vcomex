'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { Customer, CustomerStatus, CustomerType } from '@/types/customer';

// Mock initial data per HDSD 2.3
const initialCustomers: Customer[] = [
  {
    customer_id: 'CUST-001',
    customer_code: '045C000123',
    full_name: 'Nguyễn Văn An',
    customer_type: 'INDIVIDUAL',
    resident_status: 'DOMESTIC',
    id_type: 'CCCD',
    id_number: '012345678901',
    dob: '1990-05-15',
    gender: 'MALE',
    email: 'nguyenvanan@gmail.com',
    phone_number: '0903123456',
    address: '123 Đường Lê Lợi, Phường Bến Nghé, Quận 1, TP.HCM',
    status: 'ACTIVE',
    is_online_trading: true,
    is_call_trading: true,
    maker_id: 1001,
    checker_id: 1002,
    approved_at: '2026-09-20 10:30:00',
    created_at: '2026-09-20 09:15:00',
    updated_at: '2026-09-20 10:30:00',
    version_id: 2,
  },
  {
    customer_id: 'CUST-002',
    customer_code: '045C000124',
    full_name: 'Công ty Cổ phần Nông sản Nông Việt',
    customer_type: 'CORPORATE',
    resident_status: 'DOMESTIC',
    id_type: 'TAX_CODE',
    id_number: '0101234567',
    tax_code: '0101234567',
    email: 'contact@nongviet.com.vn',
    phone_number: '02438889999',
    address: 'Tầng 8, Tòa nhà Agritower, Cầu Giấy, Hà Nội',
    status: 'PENDING_KYC',
    is_online_trading: true,
    is_call_trading: false,
    maker_id: 1001,
    created_at: '2026-09-25 08:00:00',
    updated_at: '2026-09-25 08:00:00',
    version_id: 1,
  },
  {
    customer_id: 'CUST-003',
    customer_code: '045C000125',
    full_name: 'Trần Thị Bình',
    customer_type: 'INDIVIDUAL',
    resident_status: 'DOMESTIC',
    id_type: 'CCCD',
    id_number: '036198001122',
    dob: '1995-11-20',
    gender: 'FEMALE',
    email: 'binhtran95@gmail.com',
    phone_number: '0988777666',
    address: '45 Nguyễn Huệ, Quận 1, TP.HCM',
    status: 'REJECTED',
    is_online_trading: false,
    is_call_trading: false,
    maker_id: 1003,
    checker_id: 1002,
    rejected_at: '2026-09-24 16:20:00',
    reject_reason: 'Ảnh mặt sau CCCD bị mờ, không khớp thông tin định danh',
    created_at: '2026-09-24 14:00:00',
    updated_at: '2026-09-24 16:20:00',
    version_id: 2,
  },
];

export default function BackofficeCustomersPage() {
  const [customers, setCustomers] = useState<Customer[]>(initialCustomers);
  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('ALL');
  const [typeFilter, setTypeFilter] = useState<string>('ALL');

  // Modal State for Approve/Reject (Checker Action)
  const [selectedCust, setSelectedCust] = useState<Customer | null>(null);
  const [actionType, setActionType] = useState<'APPROVE' | 'REJECT' | null>(null);
  const [currentActorID, setCurrentActorID] = useState<string>('1002'); // Default Checker ID
  const [rejectReason, setRejectReason] = useState('');
  const [errorMessage, setErrorMessage] = useState('');

  const filteredCustomers = customers.filter((c) => {
    const matchSearch =
      c.customer_code.toLowerCase().includes(searchQuery.toLowerCase()) ||
      c.full_name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      c.id_number.toLowerCase().includes(searchQuery.toLowerCase()) ||
      c.email.toLowerCase().includes(searchQuery.toLowerCase());
    const matchStatus = statusFilter === 'ALL' || c.status === statusFilter;
    const matchType = typeFilter === 'ALL' || c.customer_type === typeFilter;
    return matchSearch && matchStatus && matchType;
  });

  const handleOpenActionModal = (cust: Customer, type: 'APPROVE' | 'REJECT') => {
    setSelectedCust(cust);
    setActionType(type);
    setRejectReason('');
    setErrorMessage('');
  };

  const handleConfirmAction = () => {
    if (!selectedCust || !actionType) return;

    // Simulate SoD Check: CheckerID != MakerID
    if (String(selectedCust.maker_id) === currentActorID) {
      setErrorMessage(
        `[SOD BREACH SEV-1]: Người duyệt (ID: ${currentActorID}) trùng với Người tạo (Maker ID: ${selectedCust.maker_id}). Vi phạm nguyên tắc Bất kiêm nhiệm!`
      );
      return;
    }

    if (actionType === 'REJECT' && !rejectReason.trim()) {
      setErrorMessage('Vui lòng nhập lý do từ chối hồ sơ khách hàng.');
      return;
    }

    const updated = customers.map((c) => {
      if (c.customer_id === selectedCust.customer_id) {
        if (actionType === 'APPROVE') {
          return {
            ...c,
            status: 'ACTIVE' as CustomerStatus,
            checker_id: Number(currentActorID),
            approved_at: new Date().toISOString().replace('T', ' ').substring(0, 19),
            version_id: c.version_id + 1,
          };
        } else {
          return {
            ...c,
            status: 'REJECTED' as CustomerStatus,
            checker_id: Number(currentActorID),
            rejected_at: new Date().toISOString().replace('T', ' ').substring(0, 19),
            reject_reason: rejectReason,
            version_id: c.version_id + 1,
          };
        }
      }
      return c;
    });

    setCustomers(updated);
    setSelectedCust(null);
    setActionType(null);
  };

  const getStatusBadge = (status: CustomerStatus) => {
    switch (status) {
      case 'ACTIVE':
        return <span className="px-2.5 py-1 text-xs font-semibold rounded bg-emerald-500/20 text-emerald-400 border border-emerald-500/30">ĐÃ KÍCH HOẠT</span>;
      case 'PENDING_KYC':
      case 'PENDING':
        return <span className="px-2.5 py-1 text-xs font-semibold rounded bg-amber-500/20 text-amber-400 border border-amber-500/30">CHỜ DUYỆT KYC</span>;
      case 'REJECTED':
        return <span className="px-2.5 py-1 text-xs font-semibold rounded bg-rose-500/20 text-rose-400 border border-rose-500/30">BỊ TỪ CHỐI</span>;
      case 'CLOSED':
        return <span className="px-2.5 py-1 text-xs font-semibold rounded bg-slate-500/20 text-slate-400 border border-slate-500/30">ĐÃ ĐÓNG</span>;
    }
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-slate-100">Quản lý Khách hàng & Hồ sơ KYC</h1>
          <p className="text-sm text-slate-400">
            HDSD Mục 2.3 - Mở hồ sơ khách hàng, kiểm soát Maker-Checker, phân quyền SoD & đăng ký dịch vụ giao dịch MXV
          </p>
        </div>
        <Link
          href="/backoffice/customers/create"
          className="inline-flex items-center justify-center gap-2 px-4 py-2.5 bg-yellow-500 hover:bg-yellow-400 text-slate-950 font-bold text-sm rounded-lg transition-colors shadow-lg shadow-yellow-500/10"
        >
          <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
          </svg>
          Mở hồ sơ Khách hàng mới
        </Link>
      </div>

      {/* Summary Stats Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="p-4 rounded-xl bg-slate-900 border border-slate-800">
          <div className="text-xs font-medium text-slate-400">TỔNG KHÁCH HÀNG</div>
          <div className="text-2xl font-bold text-slate-100 tabular-nums mt-1">{customers.length}</div>
        </div>
        <div className="p-4 rounded-xl bg-slate-900 border border-amber-500/30">
          <div className="text-xs font-medium text-amber-400">HỒ SƠ CHỜ DUYỆT (MAKER-CHECKER)</div>
          <div className="text-2xl font-bold text-amber-400 tabular-nums mt-1">
            {customers.filter((c) => c.status === 'PENDING_KYC' || c.status === 'PENDING').length}
          </div>
        </div>
        <div className="p-4 rounded-xl bg-slate-900 border border-emerald-500/30">
          <div className="text-xs font-medium text-emerald-400">ĐÃ HOÀN TẤT KÍCH HOẠT</div>
          <div className="text-2xl font-bold text-emerald-400 tabular-nums mt-1">
            {customers.filter((c) => c.status === 'ACTIVE').length}
          </div>
        </div>
        <div className="p-4 rounded-xl bg-slate-900 border border-rose-500/30">
          <div className="text-xs font-medium text-rose-400">TỪ CHỐI / HUỶ HỒ SƠ</div>
          <div className="text-2xl font-bold text-rose-400 tabular-nums mt-1">
            {customers.filter((c) => c.status === 'REJECTED' || c.status === 'CLOSED').length}
          </div>
        </div>
      </div>

      {/* Filter Bar */}
      <div className="p-4 rounded-xl bg-slate-900 border border-slate-800 flex flex-col md:flex-row gap-4 justify-between items-center">
        <div className="w-full md:w-96 relative">
          <input
            type="text"
            placeholder="Tìm theo Mã TK, Họ tên, CCCD/MST, Email..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="w-full px-4 py-2 bg-slate-950 border border-slate-700 rounded-lg text-sm text-slate-100 placeholder-slate-500 focus:outline-none focus:border-yellow-500"
          />
        </div>
        <div className="flex flex-wrap items-center gap-3 w-full md:w-auto">
          <div>
            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              className="px-3 py-2 bg-slate-950 border border-slate-700 rounded-lg text-sm text-slate-200 focus:outline-none focus:border-yellow-500"
            >
              <option value="ALL">Tất cả Trạng thái</option>
              <option value="PENDING_KYC">Chờ duyệt KYC</option>
              <option value="ACTIVE">Đã kích hoạt</option>
              <option value="REJECTED">Bị từ chối</option>
            </select>
          </div>
          <div>
            <select
              value={typeFilter}
              onChange={(e) => setTypeFilter(e.target.value)}
              className="px-3 py-2 bg-slate-950 border border-slate-700 rounded-lg text-sm text-slate-200 focus:outline-none focus:border-yellow-500"
            >
              <option value="ALL">Tất cả Loại KH</option>
              <option value="INDIVIDUAL">Cá nhân</option>
              <option value="CORPORATE">Doanh nghiệp</option>
            </select>
          </div>
        </div>
      </div>

      {/* Table */}
      <div className="rounded-xl bg-slate-900 border border-slate-800 overflow-x-auto">
        <table className="w-full text-left text-sm text-slate-300">
          <thead className="bg-slate-950 text-xs text-slate-400 uppercase tracking-wider border-b border-slate-800">
            <tr>
              <th className="px-4 py-3.5">Mã Khách Hàng</th>
              <th className="px-4 py-3.5">Tên Khách Hàng</th>
              <th className="px-4 py-3.5">Loại KH</th>
              <th className="px-4 py-3.5">Số Giấy Tờ / MST</th>
              <th className="px-4 py-3.5">Liên hệ</th>
              <th className="px-4 py-3.5">Trạng thái</th>
              <th className="px-4 py-3.5">Maker / Checker</th>
              <th className="px-4 py-3.5 text-right">Thao tác</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-800/60">
            {filteredCustomers.length === 0 ? (
              <tr>
                <td colSpan={8} className="text-center py-8 text-slate-500">
                  Không tìm thấy hồ sơ khách hàng thỏa mãn điều kiện lọc.
                </td>
              </tr>
            ) : (
              filteredCustomers.map((c) => (
                <tr key={c.customer_id} className="hover:bg-slate-800/40 transition-colors">
                  <td className="px-4 py-3.5 font-mono font-bold text-yellow-500">{c.customer_code}</td>
                  <td className="px-4 py-3.5 font-medium text-slate-100">{c.full_name}</td>
                  <td className="px-4 py-3.5 text-xs">
                    {c.customer_type === 'INDIVIDUAL' ? (
                      <span className="px-2 py-0.5 rounded bg-blue-500/20 text-blue-400 border border-blue-500/30">Cá nhân</span>
                    ) : (
                      <span className="px-2 py-0.5 rounded bg-purple-500/20 text-purple-400 border border-purple-500/30">Doanh nghiệp</span>
                    )}
                  </td>
                  <td className="px-4 py-3.5 font-mono text-slate-300">{c.id_number}</td>
                  <td className="px-4 py-3.5 text-xs">
                    <div>{c.phone_number}</div>
                    <div className="text-slate-500">{c.email}</div>
                  </td>
                  <td className="px-4 py-3.5">{getStatusBadge(c.status)}</td>
                  <td className="px-4 py-3.5 text-xs text-slate-400">
                    <div>Maker: #{c.maker_id || 'N/A'}</div>
                    <div>Checker: #{c.checker_id || 'Chưa duyệt'}</div>
                  </td>
                  <td className="px-4 py-3.5 text-right space-x-2">
                    <Link
                      href={`/backoffice/customers/${c.customer_id}`}
                      className="px-2.5 py-1 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-200 rounded border border-slate-700 transition-colors"
                    >
                      Chi tiết
                    </Link>
                    {(c.status === 'PENDING_KYC' || c.status === 'PENDING') && (
                      <>
                        <button
                          onClick={() => handleOpenActionModal(c, 'APPROVE')}
                          className="px-2.5 py-1 text-xs font-semibold bg-emerald-600 hover:bg-emerald-500 text-white rounded transition-colors"
                        >
                          Duyệt
                        </button>
                        <button
                          onClick={() => handleOpenActionModal(c, 'REJECT')}
                          className="px-2.5 py-1 text-xs font-semibold bg-rose-600 hover:bg-rose-500 text-white rounded transition-colors"
                        >
                          Từ chối
                        </button>
                      </>
                    )}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {/* Maker-Checker & SoD Action Modal */}
      {selectedCust && actionType && (
        <div className="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="bg-slate-900 border border-slate-800 rounded-2xl w-full max-w-lg overflow-hidden shadow-2xl">
            <div className="p-6 border-b border-slate-800 flex justify-between items-center">
              <h3 className="text-lg font-bold text-slate-100">
                {actionType === 'APPROVE' ? 'Duyệt Hồ Sơ Khách Hàng (Checker Approval)' : 'Từ Chối Hồ Sơ Khách Hàng'}
              </h3>
              <button onClick={() => setSelectedCust(null)} className="text-slate-400 hover:text-slate-200">
                ✕
              </button>
            </div>

            <div className="p-6 space-y-4">
              <div className="p-3 bg-slate-950 border border-slate-800 rounded-lg text-xs space-y-1">
                <div>
                  <span className="text-slate-400">Khách hàng:</span> <strong className="text-slate-100">{selectedCust.full_name}</strong>
                </div>
                <div>
                  <span className="text-slate-400">Mã lưu ký:</span> <strong className="text-yellow-500">{selectedCust.customer_code}</strong>
                </div>
                <div>
                  <span className="text-slate-400">Maker tạo hồ sơ:</span> <strong className="text-slate-200">User #{selectedCust.maker_id}</strong>
                </div>
              </div>

              {/* Simulated Checker Actor Selection to test SoD */}
              <div>
                <label className="block text-xs font-medium text-slate-400 mb-1">Thực hiện bởi Checker (User ID):</label>
                <select
                  value={currentActorID}
                  onChange={(e) => {
                    setCurrentActorID(e.target.value);
                    setErrorMessage('');
                  }}
                  className="w-full px-3 py-2 bg-slate-950 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-yellow-500"
                >
                  <option value="1002">User #1002 (Kiểm soát viên hợp lệ)</option>
                  <option value="1001">User #1001 (Kiểm soát viên trùng Maker #1001 - Thử nghiệm SoD Error)</option>
                  <option value="1005">User #1005 (Kiểm soát viên phụ trách)</option>
                </select>
              </div>

              {actionType === 'REJECT' && (
                <div>
                  <label className="block text-xs font-medium text-slate-400 mb-1">Lý do từ chối hồ sơ (*):</label>
                  <textarea
                    rows={3}
                    placeholder="Nhập lý do cụ thể (vd: Ảnh giấy tờ bị mờ, Sai số CCCD...)"
                    value={rejectReason}
                    onChange={(e) => setRejectReason(e.target.value)}
                    className="w-full px-3 py-2 bg-slate-950 border border-slate-700 rounded-lg text-sm text-slate-100 focus:outline-none focus:border-yellow-500"
                  />
                </div>
              )}

              {errorMessage && (
                <div className="p-3 bg-rose-500/10 border border-rose-500/30 rounded-lg text-xs font-medium text-rose-400">
                  {errorMessage}
                </div>
              )}
            </div>

            <div className="p-4 bg-slate-950 border-t border-slate-800 flex justify-end gap-3">
              <button
                onClick={() => setSelectedCust(null)}
                className="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-300 text-sm font-semibold rounded-lg"
              >
                Hủy
              </button>
              <button
                onClick={handleConfirmAction}
                className={`px-4 py-2 text-sm font-semibold text-white rounded-lg transition-colors ${
                  actionType === 'APPROVE' ? 'bg-emerald-600 hover:bg-emerald-500' : 'bg-rose-600 hover:bg-rose-500'
                }`}
              >
                {actionType === 'APPROVE' ? 'Xác Nhận Duyệt' : 'Xác Nhận Từ Chối'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
