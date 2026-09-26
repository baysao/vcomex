'use client';

import React, { useState } from 'react';
import Link from 'next/link';

export default function DepositMXVPage() {
  const [formData, setFormData] = useState({
    sub_account_no: '045C000123-1',
    customer_name: 'Nguyễn Văn An',
    usable_tvkd: 150000000,
    amount: '40000000',
    description: 'Chuyển tiền ký quỹ lên Sở Giao dịch Hàng hóa MXV',
  });
  const [submitted, setSubmitted] = useState(false);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitted(true);
  };

  return (
    <div className="max-w-2xl mx-auto space-y-6">
      <div className="flex items-center justify-between border-b border-slate-800 pb-4">
        <div>
          <div className="flex items-center gap-2 text-xs text-slate-400 mb-1">
            <Link href="/backoffice/cash/management" className="hover:text-slate-200">
              Quản trị tiền
            </Link>
            <span>/</span>
            <span className="text-blue-400 font-medium">Giao dịch DT02</span>
          </div>
          <h1 className="text-xl font-bold text-slate-100">DT02 - Lập Yêu Cầu Nộp Tiền Lên MXV</h1>
        </div>
        <Link
          href="/backoffice/cash/management"
          className="px-3 py-1.5 text-xs bg-slate-800 hover:bg-slate-700 text-slate-300 rounded border border-slate-700"
        >
          Hủy / Quay lại
        </Link>
      </div>

      {submitted ? (
        <div className="p-6 bg-slate-900 border border-blue-500/30 rounded-xl text-center space-y-4">
          <div className="w-12 h-12 rounded-full bg-blue-500/20 text-blue-400 flex items-center justify-center mx-auto text-xl font-bold">
            ✓
          </div>
          <h3 className="text-lg font-bold text-slate-100">Lập Yêu Cầu DT02 Thành Công</h3>
          <p className="text-xs text-slate-400 max-w-md mx-auto">
            Yêu cầu nộp tiền MXV đã được ghi nhận ở trạng thái PENDING. Tiền chờ nộp ký quỹ đã tăng lên thêm {Number(formData.amount).toLocaleString()} VND và chờ Checker duyệt (DT04).
          </p>
          <div className="pt-2 flex justify-center gap-3 text-xs">
            <button
              onClick={() => setSubmitted(false)}
              className="px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white rounded font-semibold"
            >
              + Lập yêu cầu mới
            </button>
            <Link
              href="/backoffice/cash/management"
              className="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-200 rounded border border-slate-700 font-semibold"
            >
              Về danh sách số dư
            </Link>
          </div>
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="p-6 bg-slate-900 border border-slate-800 rounded-xl space-y-4 text-xs">
          <div>
            <label className="block text-slate-400 mb-1">Số Tiểu Khoản (Sub-Account):</label>
            <input
              type="text"
              required
              value={formData.sub_account_no}
              onChange={(e) => setFormData({ ...formData, sub_account_no: e.target.value })}
              className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 font-mono focus:border-blue-500 focus:outline-none"
            />
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-slate-400 mb-1">Tên Khách Hàng:</label>
              <input
                type="text"
                readOnly
                value={formData.customer_name}
                className="w-full px-3 py-2 bg-slate-950/50 border border-slate-800/50 rounded text-slate-400 font-semibold cursor-not-allowed"
              />
            </div>
            <div>
              <label className="block text-slate-400 mb-1">Số Dư Khả Dùng TVKD:</label>
              <input
                type="text"
                readOnly
                value={`${formData.usable_tvkd.toLocaleString()} VND`}
                className="w-full px-3 py-2 bg-slate-950/50 border border-slate-800/50 rounded text-emerald-400 font-mono font-semibold cursor-not-allowed tabular-nums"
              />
            </div>
          </div>

          <div>
            <label className="block text-slate-400 mb-1">Số Tiền Nộp MXV (VND):</label>
            <input
              type="number"
              required
              min="1000"
              max={formData.usable_tvkd}
              value={formData.amount}
              onChange={(e) => setFormData({ ...formData, amount: e.target.value })}
              className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 font-mono font-bold text-sm text-blue-400 focus:border-blue-500 focus:outline-none tabular-nums"
            />
          </div>

          <div>
            <label className="block text-slate-400 mb-1">Diễn Giải Giao Dịch:</label>
            <textarea
              rows={3}
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 focus:border-blue-500 focus:outline-none"
            />
          </div>

          <div className="pt-4 border-t border-slate-800 flex justify-end gap-3">
            <button
              type="submit"
              className="px-5 py-2 bg-blue-600 hover:bg-blue-500 text-white font-semibold rounded shadow"
            >
              Gửi Yêu Cầu Nộp Tiền MXV (DT02)
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
