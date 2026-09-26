'use client';

import React, { useState } from 'react';
import Link from 'next/link';

export default function AdjustBalanceDC04Page() {
  const [formData, setFormData] = useState({
    sub_account_no: '045C000123-1',
    customer_name: 'Nguyễn Văn An',
    tvkd_balance: '150000000',
    mxv_balance: '300000000',
    description: 'Điều chỉnh số dư tài sản định kỳ theo đối soát kiểm kê',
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
            <span className="text-purple-400 font-medium">Giao dịch DC04</span>
          </div>
          <h1 className="text-xl font-bold text-slate-100">DC04 - Điều Chỉnh Số Dư Tài Sản Trực Tiếp</h1>
        </div>
        <Link
          href="/backoffice/cash/management"
          className="px-3 py-1.5 text-xs bg-slate-800 hover:bg-slate-700 text-slate-300 rounded border border-slate-700"
        >
          Hủy / Quay lại
        </Link>
      </div>

      {submitted ? (
        <div className="p-6 bg-slate-900 border border-purple-500/30 rounded-xl text-center space-y-4">
          <div className="w-12 h-12 rounded-full bg-purple-500/20 text-purple-400 flex items-center justify-center mx-auto text-xl font-bold">
            ✓
          </div>
          <h3 className="text-lg font-bold text-slate-100">Điều Chỉnh DC04 Thành Công</h3>
          <p className="text-xs text-slate-400 max-w-md mx-auto">
            Số dư tài sản của tiểu khoản #{formData.sub_account_no} đã được điều chỉnh trực tiếp thành TVKD: {Number(formData.tvkd_balance).toLocaleString()} VND, MXV: {Number(formData.mxv_balance).toLocaleString()} VND.
          </p>
          <div className="pt-2 flex justify-center gap-3 text-xs">
            <Link
              href="/backoffice/cash/management"
              className="px-4 py-2 bg-purple-600 hover:bg-purple-500 text-white rounded font-semibold"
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
              className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 font-mono focus:border-purple-500 focus:outline-none"
            />
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-slate-400 mb-1">Số Dư TVKD Mới (VND):</label>
              <input
                type="number"
                required
                value={formData.tvkd_balance}
                onChange={(e) => setFormData({ ...formData, tvkd_balance: e.target.value })}
                className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-emerald-400 font-mono font-bold text-sm focus:border-purple-500 focus:outline-none tabular-nums"
              />
            </div>
            <div>
              <label className="block text-slate-400 mb-1">Số Dư MXV Mới (VND):</label>
              <input
                type="number"
                required
                value={formData.mxv_balance}
                onChange={(e) => setFormData({ ...formData, mxv_balance: e.target.value })}
                className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-blue-400 font-mono font-bold text-sm focus:border-purple-500 focus:outline-none tabular-nums"
              />
            </div>
          </div>

          <div>
            <label className="block text-slate-400 mb-1">Lý Do Điều Chỉnh (Diễn giải):</label>
            <textarea
              rows={3}
              required
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 focus:border-purple-500 focus:outline-none"
            />
          </div>

          <div className="pt-4 border-t border-slate-800 flex justify-end gap-3">
            <button
              type="submit"
              className="px-5 py-2 bg-purple-600 hover:bg-purple-500 text-white font-semibold rounded shadow"
            >
              Cập Nhật Số Dư (DC04)
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
