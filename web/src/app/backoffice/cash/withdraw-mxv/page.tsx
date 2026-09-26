'use client';

import React, { useState } from 'react';
import Link from 'next/link';

export default function WithdrawMXVPage() {
  const [formData, setFormData] = useState({
    sub_account_no: '045C000123-1',
    customer_name: 'Nguyễn Văn An',
    usable_mxv: 80000000,
    amount: '30000000',
    description: 'Rút tiền ký quỹ khả dụng từ Sở MXV về tài khoản TVKD',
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
            <span className="text-indigo-400 font-medium">Giao dịch DT31</span>
          </div>
          <h1 className="text-xl font-bold text-slate-100">DT31 - Lập Yêu Cầu Rút Tiền Từ MXV</h1>
        </div>
        <Link
          href="/backoffice/cash/management"
          className="px-3 py-1.5 text-xs bg-slate-800 hover:bg-slate-700 text-slate-300 rounded border border-slate-700"
        >
          Hủy / Quay lại
        </Link>
      </div>

      {submitted ? (
        <div className="p-6 bg-slate-900 border border-indigo-500/30 rounded-xl text-center space-y-4">
          <div className="w-12 h-12 rounded-full bg-indigo-500/20 text-indigo-400 flex items-center justify-center mx-auto text-xl font-bold">
            ✓
          </div>
          <h3 className="text-lg font-bold text-slate-100">Lập Yêu Cầu DT31 Thành Công</h3>
          <p className="text-xs text-slate-400 max-w-md mx-auto">
            Yêu cầu rút tiền ký quỹ MXV đã được tạo thành công ở trạng thái PENDING. Tiền chờ rút MXV đã ghi nhận {Number(formData.amount).toLocaleString()} VND và chờ Checker duyệt (DT33).
          </p>
          <div className="pt-2 flex justify-center gap-3 text-xs">
            <button
              onClick={() => setSubmitted(false)}
              className="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded font-semibold"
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
              className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 font-mono focus:border-indigo-500 focus:outline-none"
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
              <label className="block text-slate-400 mb-1">Sức Rút Khả Dùng MXV:</label>
              <input
                type="text"
                readOnly
                value={`${formData.usable_mxv.toLocaleString()} VND`}
                className="w-full px-3 py-2 bg-slate-950/50 border border-slate-800/50 rounded text-indigo-400 font-mono font-semibold cursor-not-allowed tabular-nums"
              />
            </div>
          </div>

          <div>
            <label className="block text-slate-400 mb-1">Số Tiền Rút MXV (VND):</label>
            <input
              type="number"
              required
              min="1000"
              max={formData.usable_mxv}
              value={formData.amount}
              onChange={(e) => setFormData({ ...formData, amount: e.target.value })}
              className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 font-mono font-bold text-sm text-indigo-400 focus:border-indigo-500 focus:outline-none tabular-nums"
            />
          </div>

          <div>
            <label className="block text-slate-400 mb-1">Diễn Giải Giao Dịch:</label>
            <textarea
              rows={3}
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 focus:border-indigo-500 focus:outline-none"
            />
          </div>

          <div className="pt-4 border-t border-slate-800 flex justify-end gap-3">
            <button
              type="submit"
              className="px-5 py-2 bg-indigo-600 hover:bg-indigo-500 text-white font-semibold rounded shadow"
            >
              Gửi Yêu Cầu Rút Tiền MXV (DT31)
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
