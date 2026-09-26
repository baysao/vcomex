'use client';

import React, { useState } from 'react';
import Link from 'next/link';

export default function WithdrawTVKDPage() {
  const [formData, setFormData] = useState({
    sub_account_no: '045C000123-1',
    customer_name: 'Nguyễn Văn An',
    usable_tvkd: 150000000,
    amount: '10000000',
    fee_amount: '11000',
    fee_type: 'OUT', // IN (Trong) hoặc OUT (Ngoài)
    beneficiary_account: '1903123456789',
    beneficiary_bank: 'Techcombank (TCB)',
    beneficiary_name: 'NGUYEN VAN AN',
    description: 'Rút tiền từ tài khoản TVKD về ngân hàng cá nhân',
  });
  const [submitted, setSubmitted] = useState(false);

  const amountNum = Number(formData.amount) || 0;
  const feeNum = Number(formData.fee_amount) || 0;

  // Tính toán phí và số tiền thực cắt
  const totalDeduction = formData.fee_type === 'OUT' ? amountNum + feeNum : amountNum;
  const actualReceived = formData.fee_type === 'IN' ? amountNum - feeNum : amountNum;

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
            <span className="text-yellow-400 font-medium">Giao dịch DT60</span>
          </div>
          <h1 className="text-xl font-bold text-slate-100">DT60 - Lập Yêu Cầu Rút Tiền Về TKNH</h1>
        </div>
        <Link
          href="/backoffice/cash/management"
          className="px-3 py-1.5 text-xs bg-slate-800 hover:bg-slate-700 text-slate-300 rounded border border-slate-700"
        >
          Hủy / Quay lại
        </Link>
      </div>

      {submitted ? (
        <div className="p-6 bg-slate-900 border border-yellow-500/30 rounded-xl text-center space-y-4">
          <div className="w-12 h-12 rounded-full bg-yellow-500/20 text-yellow-400 flex items-center justify-center mx-auto text-xl font-bold">
            ✓
          </div>
          <h3 className="text-lg font-bold text-slate-100">Lập Yêu Cầu DT60 Thành Công</h3>
          <p className="text-xs text-slate-400 max-w-md mx-auto">
            Yêu cầu rút tiền về ngân hàng đã được chuyển sang danh sách Chuyển tiền NH (DT60/DT62) ở trạng thái PENDING_APPROVAL.
          </p>
          <div className="pt-2 flex justify-center gap-3 text-xs">
            <button
              onClick={() => setSubmitted(false)}
              className="px-4 py-2 bg-yellow-600 hover:bg-yellow-500 text-white rounded font-semibold"
            >
              + Lập yêu cầu mới
            </button>
            <Link
              href="/backoffice/cash/transfer-nh"
              className="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-200 rounded border border-slate-700 font-semibold"
            >
              Xem danh sách chuyển tiền NH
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
              className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 font-mono focus:border-yellow-500 focus:outline-none"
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
              <label className="block text-slate-400 mb-1">Sức Rút Khả Dùng TVKD:</label>
              <input
                type="text"
                readOnly
                value={`${formData.usable_tvkd.toLocaleString()} VND`}
                className="w-full px-3 py-2 bg-slate-950/50 border border-slate-800/50 rounded text-emerald-400 font-mono font-semibold cursor-not-allowed tabular-nums"
              />
            </div>
          </div>

          {/* Bank Info */}
          <div className="p-3 bg-slate-950 border border-slate-800 rounded-lg space-y-3">
            <h4 className="font-bold text-slate-200 border-b border-slate-800 pb-1">Thông Tin Ngân Hàng Thụ Hưởng</h4>
            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-slate-400 mb-1">Ngân Hàng:</label>
                <input
                  type="text"
                  required
                  value={formData.beneficiary_bank}
                  onChange={(e) => setFormData({ ...formData, beneficiary_bank: e.target.value })}
                  className="w-full px-2.5 py-1.5 bg-slate-900 border border-slate-800 rounded text-slate-100 focus:border-yellow-500"
                />
              </div>
              <div>
                <label className="block text-slate-400 mb-1">Số Tài Khoản NH:</label>
                <input
                  type="text"
                  required
                  value={formData.beneficiary_account}
                  onChange={(e) => setFormData({ ...formData, beneficiary_account: e.target.value })}
                  className="w-full px-2.5 py-1.5 bg-slate-900 border border-slate-800 rounded text-slate-100 font-mono focus:border-yellow-500"
                />
              </div>
            </div>
            <div>
              <label className="block text-slate-400 mb-1">Chủ Tài Khoản Thụ Hưởng:</label>
              <input
                type="text"
                required
                value={formData.beneficiary_name}
                onChange={(e) => setFormData({ ...formData, beneficiary_name: e.target.value })}
                className="w-full px-2.5 py-1.5 bg-slate-900 border border-slate-800 rounded text-slate-100 font-semibold focus:border-yellow-500"
              />
            </div>
          </div>

          {/* Amount & Fee */}
          <div className="grid grid-cols-3 gap-3">
            <div>
              <label className="block text-slate-400 mb-1">Số Tiền Rút (VND):</label>
              <input
                type="number"
                required
                min="1000"
                value={formData.amount}
                onChange={(e) => setFormData({ ...formData, amount: e.target.value })}
                className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 font-mono font-bold text-yellow-500 focus:border-yellow-500 tabular-nums"
              />
            </div>
            <div>
              <label className="block text-slate-400 mb-1">Phí Chuyển Tiền (VND):</label>
              <input
                type="number"
                value={formData.fee_amount}
                onChange={(e) => setFormData({ ...formData, fee_amount: e.target.value })}
                className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 font-mono focus:border-yellow-500 tabular-nums"
              />
            </div>
            <div>
              <label className="block text-slate-400 mb-1">Loại Phí:</label>
              <select
                value={formData.fee_type}
                onChange={(e) => setFormData({ ...formData, fee_type: e.target.value })}
                className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 focus:border-yellow-500"
              >
                <option value="OUT">Phí Ngoài (Cắt thêm phí)</option>
                <option value="IN">Phí Trong (Khấu trừ vào số tiền)</option>
              </select>
            </div>
          </div>

          {/* Auto Calculation Preview */}
          <div className="p-3 bg-slate-950 border border-slate-800 rounded-lg flex justify-between text-xs">
            <div>
              <span className="text-slate-400 block">Số tiền thực cắt tài khoản:</span>
              <span className="font-mono font-bold text-red-400 text-sm">{totalDeduction.toLocaleString()} VND</span>
            </div>
            <div className="text-right">
              <span className="text-slate-400 block">Số tiền thực nhận về NH:</span>
              <span className="font-mono font-bold text-emerald-400 text-sm">{actualReceived.toLocaleString()} VND</span>
            </div>
          </div>

          <div>
            <label className="block text-slate-400 mb-1">Diễn Giải Giao Dịch:</label>
            <textarea
              rows={2}
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              className="w-full px-3 py-2 bg-slate-950 border border-slate-800 rounded text-slate-100 focus:border-yellow-500"
            />
          </div>

          <div className="pt-4 border-t border-slate-800 flex justify-end gap-3">
            <button
              type="submit"
              className="px-5 py-2 bg-yellow-600 hover:bg-yellow-500 text-white font-semibold rounded shadow"
            >
              Gửi Yêu Cầu Rút Tiền NH (DT60)
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
