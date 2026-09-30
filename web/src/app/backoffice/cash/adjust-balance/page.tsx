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
    <div className="bo-page bo-narrow-lg">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/cash/management" className="bo-crumb">
              Quản trị tiền
            </Link>
            <span>/</span>
            <span className="bo-sub-sm">Giao dịch DC04</span>
          </div>
          <h1 className="bo-title">DC04 - Điều Chỉnh Số Dư Tài Sản Trực Tiếp</h1>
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
          <h3 className="bo-h4">Điều Chỉnh DC04 Thành Công</h3>
          <p className="bo-sub-sm bo-center-text">
            Số dư tài sản của tiểu khoản #{formData.sub_account_no} đã được điều chỉnh trực tiếp thành TVKD: {Number(formData.tvkd_balance).toLocaleString()} VND, MXV: {Number(formData.mxv_balance).toLocaleString()} VND.
          </p>
          <div className="bo-row">
            <Link
              href="/backoffice/cash/management"
              className="bo-btn is-purple"
            >
              Về danh sách số dư
            </Link>
          </div>
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="bo-card bo-stack-sm">
          <div>
            <label className="bo-label">Số Tài Khoản:</label>
            <input
              type="text"
              required
              defaultValue="045C000123"
              className="bo-field"
            />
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
              <label className="bo-label">Số Dư TVKD Mới (VND):</label>
              <input
                type="number"
                required
                value={formData.tvkd_balance}
                onChange={(e) => setFormData({ ...formData, tvkd_balance: e.target.value })}
                className="bo-field"
              />
            </div>
            <div>
              <label className="bo-label">Số Dư MXV Mới (VND):</label>
              <input
                type="number"
                required
                value={formData.mxv_balance}
                onChange={(e) => setFormData({ ...formData, mxv_balance: e.target.value })}
                className="bo-field"
              />
            </div>
          </div>

          <div>
            <label className="bo-label">Lý Do Điều Chỉnh (Diễn giải):</label>
            <textarea
              rows={3}
              required
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              className="bo-field"
            />
          </div>

          <div className="bo-between">
            <button
              type="submit"
              className="bo-btn is-purple"
            >
              Cập Nhật Số Dư (DC04)
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
