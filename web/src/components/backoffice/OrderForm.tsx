'use client';

import React, { useState } from 'react';

interface OrderFormProps {
  onSubmit: (formData: any) => void;
  isLoading?: boolean;
}

export default function OrderForm({ onSubmit, isLoading }: OrderFormProps) {
  const [formData, setFormData] = useState({
    sub_account_no: '045C000123-1',
    side: 'BUY',
    order_type: 'LO',
    contract_code: 'ZCEU26',
    quantity: 1,
    price: 650.25,
    stop_price: 0,
    time_in_force: 'DAY',
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onSubmit(formData);
  };

  return (
    <form onSubmit={handleSubmit} className="bg-slate-900 border border-slate-800 rounded-lg p-6 space-y-4">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label className="block text-xs text-slate-400 mb-1">Số Tiểu Khoản</label>
          <input
            type="text"
            value={formData.sub_account_no}
            onChange={(e) => setFormData({ ...formData, sub_account_no: e.target.value })}
            className="w-full bg-slate-800 border border-slate-700 rounded px-3 py-2 text-sm text-white focus:outline-none focus:border-amber-500 font-mono"
            required
          />
        </div>

        <div>
          <label className="block text-xs text-slate-400 mb-1">Chiều Giao Dịch</label>
          <select
            value={formData.side}
            onChange={(e) => setFormData({ ...formData, side: e.target.value })}
            className="w-full bg-slate-800 border border-slate-700 rounded px-3 py-2 text-sm text-white focus:outline-none focus:border-amber-500"
          >
            <option value="BUY">MUA (BUY)</option>
            <option value="SELL">BÁN (SELL)</option>
          </select>
        </div>

        <div>
          <label className="block text-xs text-slate-400 mb-1">Loại Lệnh</label>
          <select
            value={formData.order_type}
            onChange={(e) => setFormData({ ...formData, order_type: e.target.value })}
            className="w-full bg-slate-800 border border-slate-700 rounded px-3 py-2 text-sm text-white focus:outline-none focus:border-amber-500"
          >
            <option value="LO">LO - Giới Hạn (Limit)</option>
            <option value="MKT">MKT - Thị Trường (Market)</option>
            <option value="STP">STP - Dừng (Stop)</option>
            <option value="STL">STL - Dừng Giới Hạn (Stop Limit)</option>
          </select>
        </div>

        <div>
          <label className="block text-xs text-slate-400 mb-1">Mã Hợp Đồng</label>
          <input
            type="text"
            value={formData.contract_code}
            onChange={(e) => setFormData({ ...formData, contract_code: e.target.value.toUpperCase() })}
            className="w-full bg-slate-800 border border-slate-700 rounded px-3 py-2 text-sm text-white focus:outline-none focus:border-amber-500 font-mono"
            placeholder="VD: ZCEU26"
            required
          />
        </div>

        <div>
          <label className="block text-xs text-slate-400 mb-1">Khối Lượng (Lô)</label>
          <input
            type="number"
            min="1"
            value={formData.quantity}
            onChange={(e) => setFormData({ ...formData, quantity: parseInt(e.target.value) || 1 })}
            className="w-full bg-slate-800 border border-slate-700 rounded px-3 py-2 text-sm text-white focus:outline-none focus:border-amber-500 font-mono tabular-nums"
            required
          />
        </div>

        {formData.order_type !== 'MKT' && (
          <div>
            <label className="block text-xs text-slate-400 mb-1">Giá Đặt</label>
            <input
              type="number"
              step="0.25"
              value={formData.price}
              onChange={(e) => setFormData({ ...formData, price: parseFloat(e.target.value) || 0 })}
              className="w-full bg-slate-800 border border-slate-700 rounded px-3 py-2 text-sm text-white focus:outline-none focus:border-amber-500 font-mono tabular-nums"
              required={formData.order_type === 'LO' || formData.order_type === 'STL'}
            />
          </div>
        )}

        {(formData.order_type === 'STP' || formData.order_type === 'STL') && (
          <div>
            <label className="block text-xs text-slate-400 mb-1">Giá Dừng (Stop Price)</label>
            <input
              type="number"
              step="0.25"
              value={formData.stop_price}
              onChange={(e) => setFormData({ ...formData, stop_price: parseFloat(e.target.value) || 0 })}
              className="w-full bg-slate-800 border border-slate-700 rounded px-3 py-2 text-sm text-white focus:outline-none focus:border-amber-500 font-mono tabular-nums"
              required
            />
          </div>
        )}
      </div>

      <div className="pt-4 flex justify-end">
        <button
          type="submit"
          disabled={isLoading}
          className={`px-6 py-2 rounded font-medium text-sm transition-all ${
            formData.side === 'BUY'
              ? 'bg-emerald-600 hover:bg-emerald-500 text-white'
              : 'bg-rose-600 hover:bg-rose-500 text-white'
          }`}
        >
          {isLoading ? 'Đang Xử Lý...' : `Tạo Lệnh Môi Giới ${formData.side === 'BUY' ? 'MUA' : 'BÁN'}`}
        </button>
      </div>
    </form>
  );
}
