'use client';

import React, { useState, useEffect } from 'react';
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
  // Ngày tự động qua mount-effect (KHÔNG new Date() trong render — UAT-006).
  const [today, setToday] = useState('');
  useEffect(() => {
    setToday(new Date().toLocaleDateString('vi-VN'));
  }, []);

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
    <div className="bo-page bo-narrow-lg">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/cash/management" className="bo-crumb">
              Quản trị tiền
            </Link>
            <span>/</span>
            <span className="bo-sub-sm">Giao dịch DT60</span>
          </div>
          <h1 className="bo-title">DT60 - Lập Yêu Cầu Rút Tiền Về TKNH</h1>
        </div>
        <Link
          href="/backoffice/cash/management"
          className="bo-btn is-sm is-ghost"
        >
          Hủy / Quay lại
        </Link>
      </div>

      {submitted ? (
        <div className="bo-card bo-stack-sm bo-center-text">
          <div className="bo-avatar">
            ✓
          </div>
          <h3 className="bo-h4">Lập Yêu Cầu DT60 Thành Công</h3>
          <p className="bo-sub-sm bo-center-text">
            Yêu cầu rút tiền về ngân hàng đã được chuyển sang danh sách Chuyển tiền NH (DT60/DT62) ở trạng thái PENDING_APPROVAL.
          </p>
          <div className="bo-row">
            <button
              onClick={() => setSubmitted(false)}
              className="bo-btn is-primary"
            >
              + Lập yêu cầu mới
            </button>
            <Link
              href="/backoffice/cash/transfer-nh"
              className="bo-btn is-ghost"
            >
              Xem danh sách chuyển tiền NH
            </Link>
          </div>
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="bo-card bo-stack-sm">
          <div className="bo-grid3">
            <div>
              <label className="bo-label">Số Tài Khoản:</label>
              <input type="text" required defaultValue="045C000123" className="bo-field" />
            </div>
            <div>
              <label className="bo-label">Ngày giao dịch (tự động):</label>
              <input type="text" readOnly value={today} placeholder="..." className="bo-field" />
            </div>
            <div>
              <label className="bo-label">Ngày hạch toán (tự động):</label>
              <input type="text" readOnly value={today} placeholder="..." className="bo-field" />
            </div>
          </div>

          <div>
            <label className="bo-label">Số Tiểu Khoản (Sub-Account):</label>
            <input
              type="text"
              required
              value={formData.sub_account_no}
              onChange={(e) => setFormData({ ...formData, sub_account_no: e.target.value })}
              className="bo-field"
            />
          </div>

          <div className="bo-grid2">
            <div>
              <label className="bo-label">Tên Khách Hàng:</label>
              <input
                type="text"
                readOnly
                value={formData.customer_name}
                className="bo-field"
              />
            </div>
            <div>
              <label className="bo-label">Sức Rút Khả Dùng TVKD:</label>
              <input
                type="text"
                readOnly
                value={`${formData.usable_tvkd.toLocaleString()} VND`}
                className="bo-field"
              />
            </div>
          </div>

          {/* Bank Info */}
          <div className="bo-well bo-stack-xs">
            <h4 className="bo-h3">Thông Tin Ngân Hàng Thụ Hưởng</h4>
            <div className="bo-grid2">
              <div>
                <label className="bo-label">Ngân Hàng:</label>
                <input
                  type="text"
                  required
                  value={formData.beneficiary_bank}
                  onChange={(e) => setFormData({ ...formData, beneficiary_bank: e.target.value })}
                  className="bo-field"
                />
              </div>
              <div>
                <label className="bo-label">Số Tài Khoản NH:</label>
                <input
                  type="text"
                  required
                  value={formData.beneficiary_account}
                  onChange={(e) => setFormData({ ...formData, beneficiary_account: e.target.value })}
                  className="bo-field"
                />
              </div>
            </div>
            <div>
              <label className="bo-label">Chủ Tài Khoản Thụ Hưởng:</label>
              <input
                type="text"
                required
                value={formData.beneficiary_name}
                onChange={(e) => setFormData({ ...formData, beneficiary_name: e.target.value })}
                className="bo-field"
              />
            </div>
          </div>

          {/* Amount & Fee */}
          <div className="bo-grid3">
            <div>
              <label className="bo-label">Số Tiền Rút (VND):</label>
              <input
                type="number"
                required
                min="1000"
                value={formData.amount}
                onChange={(e) => setFormData({ ...formData, amount: e.target.value })}
                className="bo-field"
              />
            </div>
            <div>
              <label className="bo-label">Phí Chuyển Tiền (VND):</label>
              <input
                type="number"
                value={formData.fee_amount}
                onChange={(e) => setFormData({ ...formData, fee_amount: e.target.value })}
                className="bo-field"
              />
            </div>
            <div>
              <label className="bo-label">Loại Phí:</label>
              <select
                value={formData.fee_type}
                onChange={(e) => setFormData({ ...formData, fee_type: e.target.value })}
                className="bo-field"
              >
                <option value="OUT">Phí Ngoài (Cắt thêm phí)</option>
                <option value="IN">Phí Trong (Khấu trừ vào số tiền)</option>
              </select>
            </div>
          </div>

          {/* Auto Calculation Preview */}
          <div className="bo-well bo-between">
            <div>
              <span className="bo-sub-sm">Số tiền thực cắt tài khoản:</span>
              <span className="bo-mono-strong">{totalDeduction.toLocaleString()} VND</span>
            </div>
            <div className="text-right">
              <span className="bo-sub-sm">Số tiền thực nhận về NH:</span>
              <span className="bo-mono-strong">{actualReceived.toLocaleString()} VND</span>
            </div>
          </div>

          <div>
            <label className="bo-label">Diễn Giải Giao Dịch:</label>
            <textarea
              rows={2}
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              className="bo-field"
            />
          </div>

          <div className="bo-between">
            <button
              type="submit"
              className="bo-btn is-primary"
            >
              Gửi Yêu Cầu Rút Tiền NH (DT60)
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
