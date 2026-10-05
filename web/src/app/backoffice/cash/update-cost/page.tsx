'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import {
  getPositionCost, updatePositionCost, fmtMoney, TABULAR, errText, type PositionCost,
} from '@/lib/cashApi';

export default function UpdateCostDC05Page() {
  const [formData, setFormData] = useState({
    sub_account_no: '',
    contract_code: '',
    long_qty: '',
    avg_long_cost: '',
    short_qty: '',
    avg_short_cost: '',
    description: '',
  });
  const [current, setCurrent] = useState<PositionCost | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [submitted, setSubmitted] = useState(false);

  const lookup = async () => {
    if (!formData.sub_account_no.trim() || !formData.contract_code.trim()) {
      setError('Nhập tiểu khoản và mã hợp đồng để tra cứu giá vốn hiện tại.');
      return;
    }
    const session = getStoredSession();
    setLoading(true);
    try {
      const c = await getPositionCost(formData.sub_account_no.trim(), formData.contract_code.trim(), session?.user.id);
      setCurrent(c);
      setFormData((p) => ({ ...p, long_qty: c.long_qty, avg_long_cost: c.avg_long_cost, short_qty: c.short_qty, avg_short_cost: c.avg_short_cost }));
      setError(null);
    } catch (e) {
      setCurrent(null);
      setError(errText(e));
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const session = getStoredSession();
    setLoading(true);
    try {
      const updated = await updatePositionCost(
        formData.sub_account_no.trim(),
        formData.contract_code.trim(),
        {
          long_qty: formData.long_qty || undefined,
          avg_long_cost: formData.avg_long_cost || undefined,
          short_qty: formData.short_qty || undefined,
          avg_short_cost: formData.avg_short_cost || undefined,
        },
        session?.user.id,
      );
      setCurrent(updated);
      setSubmitted(true);
      setError(null);
    } catch (err) {
      setError(errText(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="bo-page bo-narrow-lg">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/cash/management" className="bo-crumb">Quản trị tiền</Link>
            <span>/</span>
            <span className="bo-sub-sm">Giao dịch DC05</span>
          </div>
          <h1 className="bo-title">DC05 - Cập Nhật Giá Vốn Vị Thế Mở</h1>
        </div>
        <Link href="/backoffice/cash/management" className="bo-btn is-sm is-ghost">Hủy / Quay lại</Link>
      </div>

      {error && <div className="bo-card bo-stack-xs"><div className="bo-pill is-err">Lỗi</div><div className="bo-sub-sm">{error}</div></div>}

      {submitted ? (
        <div className="bo-card bo-stack-sm bo-center-text">
          <div className="bo-avatar">✓</div>
          <h3 className="bo-h4">Cập Nhật Giá Vốn DC05 Thành Công</h3>
          <p className="bo-sub-sm bo-center-text">
            Giá vốn vị thế mở hợp đồng {formData.contract_code} của tiểu khoản #{formData.sub_account_no} đã được cập nhật:
            Long <span style={TABULAR}>{formData.long_qty}</span> lot @ <span style={TABULAR}>{fmtMoney(formData.avg_long_cost)}</span>.
          </p>
          <div className="bo-row">
            <button onClick={() => setSubmitted(false)} className="bo-btn is-info">Cập nhật tiếp</button>
            <Link href="/backoffice/cash/management" className="bo-btn is-ghost">Về danh sách số dư</Link>
          </div>
        </div>
      ) : (
        <form onSubmit={(e) => void handleSubmit(e)} className="bo-card bo-stack-sm">
          <div className="bo-grid2">
            <div>
              <label className="bo-label">Số Tiểu Khoản (Sub-Account):</label>
              <input type="text" required value={formData.sub_account_no} onChange={(e) => setFormData({ ...formData, sub_account_no: e.target.value })} className="bo-field" />
            </div>
            <div>
              <label className="bo-label">Mã Hợp Đồng (Contract Code):</label>
              <input type="text" required value={formData.contract_code} onChange={(e) => setFormData({ ...formData, contract_code: e.target.value })} className="bo-field" />
            </div>
          </div>
          <div className="bo-between">
            <button type="button" onClick={() => void lookup()} disabled={loading} className="bo-btn is-sm is-ghost">
              {loading ? 'Đang tra…' : 'Tra cứu giá vốn hiện tại'}
            </button>
          </div>
          {current && (
            <div className="bo-well bo-stack-xs">
              <div className="bo-sub-sm">Giá vốn hiện tại: Long <span style={TABULAR}>{current.long_qty}</span> lot @ <span style={TABULAR}>{fmtMoney(current.avg_long_cost)}</span> · Short <span style={TABULAR}>{current.short_qty}</span> lot @ <span style={TABULAR}>{fmtMoney(current.avg_short_cost)}</span></div>
            </div>
          )}

          <div className="bo-well bo-stack-xs">
            <h4 className="bo-h3">Vị Thế Mua (LONG)</h4>
            <div className="bo-grid2">
              <div>
                <label className="bo-label">Khối Lượng Long (Lot):</label>
                <input type="text" inputMode="decimal" value={formData.long_qty} onChange={(e) => setFormData({ ...formData, long_qty: e.target.value })} className="bo-field" />
              </div>
              <div>
                <label className="bo-label">Giá Vốn Bình Quân Long:</label>
                <input type="text" inputMode="decimal" value={formData.avg_long_cost} onChange={(e) => setFormData({ ...formData, avg_long_cost: e.target.value })} className="bo-field" />
              </div>
            </div>
          </div>

          <div className="bo-well bo-stack-xs">
            <h4 className="bo-h3">Vị Thế Bán (SHORT)</h4>
            <div className="bo-grid2">
              <div>
                <label className="bo-label">Khối Lượng Short (Lot):</label>
                <input type="text" inputMode="decimal" value={formData.short_qty} onChange={(e) => setFormData({ ...formData, short_qty: e.target.value })} className="bo-field" />
              </div>
              <div>
                <label className="bo-label">Giá Vốn Bình Quân Short:</label>
                <input type="text" inputMode="decimal" value={formData.avg_short_cost} onChange={(e) => setFormData({ ...formData, avg_short_cost: e.target.value })} className="bo-field" />
              </div>
            </div>
          </div>

          <div>
            <label className="bo-label">Ghi Chú / Diễn Giải:</label>
            <textarea rows={2} value={formData.description} onChange={(e) => setFormData({ ...formData, description: e.target.value })} className="bo-field" />
          </div>

          <div className="bo-between">
            <button type="submit" disabled={loading} className="bo-btn is-info">
              {loading ? 'Đang cập nhật…' : 'Cập Nhật Giá Vốn (DC05)'}
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
