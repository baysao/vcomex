'use client';

import React, { useState, useEffect } from 'react';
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
  // Ngày tự động qua mount-effect (KHÔNG new Date() trong render — UAT-006).
  const [today, setToday] = useState('');
  useEffect(() => {
    setToday(new Date().toLocaleDateString('vi-VN'));
  }, []);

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
            <span className="text-indigo-400 font-medium">Giao dịch DT31</span>
          </div>
          <h1 className="bo-title">DT31 - Lập Yêu Cầu Rút Tiền Từ MXV</h1>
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
          <h3 className="bo-h4">Lập Yêu Cầu DT31 Thành Công</h3>
          <p className="bo-sub-sm bo-center-text">
            Yêu cầu rút tiền ký quỹ MXV đã được tạo thành công ở trạng thái PENDING. Tiền chờ rút MXV đã ghi nhận {Number(formData.amount).toLocaleString()} VND và chờ Checker duyệt (DT33).
          </p>
          <div className="bo-row">
            <button
              onClick={() => setSubmitted(false)}
              className="bo-btn is-info"
            >
              + Lập yêu cầu mới
            </button>
            <Link
              href="/backoffice/cash/management"
              className="bo-btn is-ghost"
            >
              Về danh sách số dư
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
              <label className="bo-label">Sức Rút Khả Dùng MXV:</label>
              <input
                type="text"
                readOnly
                value={`${formData.usable_mxv.toLocaleString()} VND`}
                className="bo-field"
              />
            </div>
          </div>

          <div>
            <label className="bo-label">Số Tiền Rút MXV (VND):</label>
            <input
              type="number"
              required
              min="1000"
              max={formData.usable_mxv}
              value={formData.amount}
              onChange={(e) => setFormData({ ...formData, amount: e.target.value })}
              className="bo-field"
            />
          </div>

          <div>
            <label className="bo-label">Diễn Giải Giao Dịch:</label>
            <textarea
              rows={3}
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              className="bo-field"
            />
          </div>

          <div className="bo-between">
            <button
              type="submit"
              className="bo-btn is-info"
            >
              Gửi Yêu Cầu Rút Tiền MXV (DT31)
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
