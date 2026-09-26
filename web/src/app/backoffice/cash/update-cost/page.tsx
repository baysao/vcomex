'use client';

import React, { useState } from 'react';
import Link from 'next/link';

export default function UpdateCostDC05Page() {
  const [formData, setFormData] = useState({
    sub_account_no: '045C000123-1',
    contract_code: 'ZCEU26',
    long_qty: '5',
    avg_long_cost: '650.25',
    short_qty: '0',
    avg_short_cost: '0',
    description: 'Cập nhật giá vốn vị thế mở sau điều chỉnh khớp lệnh đối soát',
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
            <span className="text-cyan-400 font-medium">Giao dịch DC05</span>
          </div>
          <h1 className="text-xl font-bold text-slate-100">DC05 - Cập Nhật Giá Vốn Vị Thế Mở</h1>
        </div>
        <Link
          href="/backoffice/cash/management"
          className="px-3 py-1.5 text-xs bg-slate-800 hover:bg-slate-700 text-slate-300 rounded border border-slate-700"
        >
          Hủy / Quay lại
        </Link>
      </div>

      {submitted ? (
        <div className="p-6 bg-slate-900 border border-cyan-500/30 rounded-xl text-center space-y-4">
          <div className="w-12 h-12 rounded-full bg-cyan-500/20 text-cyan-400 flex items-center justify-center mx-auto text-xl font-bold">
            ✓
          </div>
          <h3 className="text-lg font-bold text-slate-100">Cập Nhật Giá Vốn DC05 Thành Công</h3>
          <p className="text-xs text-slate-400 max-w-md mx-auto">
            Giá vốn vị thế mở hợp đồng {formData.contract_code} của tiểu khoản #{formData.sub_account_no} đã được cập nhật: Long {formData.long_qty} lot @ {formData.avg_long_cost}.
          </p>
          <div className="pt-2 flex justify-center gap-3 text-xs">
            <Link
              href="/backoffice/cash/management"
              className="px-4 py-2 bg-cyan-600 hover:bg-cyan-500 text-white rounded font-semibold"
            >
              Về danh sách số dư
            </Link>
          </div>
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="p-6 bg-slate-900 border border-slate-800 rounded-xl space-y-4 text-xs">
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-slate-400 mb-1">Số Tiểu Khoản (Sub-Account):</label>
              <input
                type="text"
                required
                value={formData.sub_account_no}
                onChange={(e) => setFormData({ ...formData, sub_account_no: e.target.value })}
                className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 font-mono focus:border-cyan-500 focus:outline-none"
              />
            </div>
            <div>
              <label className="block text-slate-400 mb-1">Mã Hợp Đồng (Contract Code):</label>
              <input
                type="text"
                required
                value={formData.contract_code}
                onChange={(e) => setFormData({ ...formData, contract_code: e.target.value })}
                className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 font-mono focus:border-cyan-500 focus:outline-none"
              />
            </div>
          </div>

          <div className="p-3 bg-slate-950 border border-slate-800 rounded-lg space-y-3">
            <h4 className="font-bold text-emerald-400 border-b border-slate-800 pb-1">Vị Thế Mua (LONG)</h4>
            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-slate-400 mb-1">Khối Lượng Long (Lot):</label>
                <input
                  type="number"
                  value={formData.long_qty}
                  onChange={(e) => setFormData({ ...formData, long_qty: e.target.value })}
                  className="w-full px-2.5 py-1.5 bg-slate-900 border border-slate-800 rounded text-slate-100 font-mono focus:border-cyan-500"
                />
              </div>
              <div>
                <label className="block text-slate-400 mb-1">Giá Vốn Bình Quân Long:</label>
                <input
                  type="number"
                  step="0.01"
                  value={formData.avg_long_cost}
                  onChange={(e) => setFormData({ ...formData, avg_long_cost: e.target.value })}
                  className="w-full px-2.5 py-1.5 bg-slate-900 border border-slate-800 rounded text-emerald-400 font-mono font-bold focus:border-cyan-500 tabular-nums"
                />
              </div>
            </div>
          </div>

          <div className="p-3 bg-slate-950 border border-slate-800 rounded-lg space-y-3">
            <h4 className="font-bold text-red-400 border-b border-slate-800 pb-1">Vị Thế Bán (SHORT)</h4>
            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-slate-400 mb-1">Khối Lượng Short (Lot):</label>
                <input
                  type="number"
                  value={formData.short_qty}
                  onChange={(e) => setFormData({ ...formData, short_qty: e.target.value })}
                  className="w-full px-2.5 py-1.5 bg-slate-900 border border-slate-800 rounded text-slate-100 font-mono focus:border-cyan-500"
                />
              </div>
              <div>
                <label className="block text-slate-400 mb-1">Giá Vốn Bình Quân Short:</label>
                <input
                  type="number"
                  step="0.01"
                  value={formData.avg_short_cost}
                  onChange={(e) => setFormData({ ...formData, avg_short_cost: e.target.value })}
                  className="w-full px-2.5 py-1.5 bg-slate-900 border border-slate-800 rounded text-red-400 font-mono font-bold focus:border-cyan-500 tabular-nums"
                />
              </div>
            </div>
          </div>

          <div>
            <label className="block text-slate-400 mb-1">Ghi Chú / Diễn Giải:</label>
            <textarea
              rows={2}
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 focus:border-cyan-500"
            />
          </div>

          <div className="pt-4 border-t border-slate-800 flex justify-end gap-3">
            <button
              type="submit"
              className="px-5 py-2 bg-cyan-600 hover:bg-cyan-500 text-white font-semibold rounded shadow"
            >
              Cập Nhật Giá Vốn (DC05)
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
