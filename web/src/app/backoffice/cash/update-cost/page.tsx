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
    <div className="bo-page bo-narrow-lg">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/cash/management" className="bo-crumb">
              Quản trị tiền
            </Link>
            <span>/</span>
            <span className="bo-sub-sm">Giao dịch DC05</span>
          </div>
          <h1 className="bo-title">DC05 - Cập Nhật Giá Vốn Vị Thế Mở</h1>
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
          <h3 className="bo-h4">Cập Nhật Giá Vốn DC05 Thành Công</h3>
          <p className="bo-sub-sm bo-center-text">
            Giá vốn vị thế mở hợp đồng {formData.contract_code} của tiểu khoản #{formData.sub_account_no} đã được cập nhật: Long {formData.long_qty} lot @ {formData.avg_long_cost}.
          </p>
          <div className="bo-row">
            <Link
              href="/backoffice/cash/management"
              className="bo-btn is-info"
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

          <div className="bo-grid2">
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
            <div>
              <label className="bo-label">Mã Hợp Đồng (Contract Code):</label>
              <input
                type="text"
                required
                value={formData.contract_code}
                onChange={(e) => setFormData({ ...formData, contract_code: e.target.value })}
                className="bo-field"
              />
            </div>
          </div>

          <div className="bo-well bo-stack-xs">
            <h4 className="bo-h3">Vị Thế Mua (LONG)</h4>
            <div className="bo-grid2">
              <div>
                <label className="bo-label">Khối Lượng Long (Lot):</label>
                <input
                  type="number"
                  value={formData.long_qty}
                  onChange={(e) => setFormData({ ...formData, long_qty: e.target.value })}
                  className="bo-field"
                />
              </div>
              <div>
                <label className="bo-label">Giá Vốn Bình Quân Long:</label>
                <input
                  type="number"
                  step="0.01"
                  value={formData.avg_long_cost}
                  onChange={(e) => setFormData({ ...formData, avg_long_cost: e.target.value })}
                  className="bo-field"
                />
              </div>
            </div>
          </div>

          <div className="bo-well bo-stack-xs">
            <h4 className="bo-h3">Vị Thế Bán (SHORT)</h4>
            <div className="bo-grid2">
              <div>
                <label className="bo-label">Khối Lượng Short (Lot):</label>
                <input
                  type="number"
                  value={formData.short_qty}
                  onChange={(e) => setFormData({ ...formData, short_qty: e.target.value })}
                  className="bo-field"
                />
              </div>
              <div>
                <label className="bo-label">Giá Vốn Bình Quân Short:</label>
                <input
                  type="number"
                  step="0.01"
                  value={formData.avg_short_cost}
                  onChange={(e) => setFormData({ ...formData, avg_short_cost: e.target.value })}
                  className="bo-field"
                />
              </div>
            </div>
          </div>

          <div>
            <label className="bo-label">Ghi Chú / Diễn Giải:</label>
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
              className="bo-btn is-info"
            >
              Cập Nhật Giá Vốn (DC05)
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
