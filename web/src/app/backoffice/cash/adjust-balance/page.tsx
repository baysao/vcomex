'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import {
  getBalance, createTransaction, fmtMoney, toMoney4, TABULAR, errText, type CashBalance,
} from '@/lib/cashApi';

export default function AdjustBalanceDC04Page() {
  const [formData, setFormData] = useState({
    sub_account_no: '',
    trans_code: 'DT01',
    amount: '',
    description: '',
  });
  const [balance, setBalance] = useState<CashBalance | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [submitted, setSubmitted] = useState(false);

  const lookup = async () => {
    if (!formData.sub_account_no.trim()) {
      setError('Nhập tiểu khoản để tra cứu số dư hiện tại.');
      return;
    }
    const session = getStoredSession();
    setLoading(true);
    try {
      setBalance(await getBalance(formData.sub_account_no.trim(), session?.user.id));
      setError(null);
    } catch (e) {
      setBalance(null);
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
      await createTransaction(
        {
          sub_account_no: formData.sub_account_no.trim(),
          trans_code: formData.trans_code.trim(),
          amount: toMoney4(formData.amount),
          description: formData.description || undefined,
        },
        session?.user.id,
      );
      setBalance(await getBalance(formData.sub_account_no.trim(), session?.user.id));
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
            <span className="bo-sub-sm">Giao dịch DC04</span>
          </div>
          <h1 className="bo-title">DC04 - Điều Chỉnh Số Dư Tài Sản Trực Tiếp</h1>
        </div>
        <Link href="/backoffice/cash/management" className="bo-btn is-sm is-ghost">Hủy / Quay lại</Link>
      </div>

      {error && <div className="bo-card bo-stack-xs"><div className="bo-pill is-err">Lỗi</div><div className="bo-sub-sm">{error}</div></div>}

      {submitted ? (
        <div className="bo-card bo-stack-sm bo-center-text">
          <div className="bo-avatar">✓</div>
          <h3 className="bo-h4">Điều Chỉnh DC04 Thành Công</h3>
          <p className="bo-sub-sm bo-center-text">
            Giao dịch điều chỉnh {formData.trans_code} số tiền <span style={TABULAR}>{fmtMoney(toMoney4Safe(formData.amount))}</span> VND
            cho tiểu khoản #{formData.sub_account_no} đã được tạo.
          </p>
          {balance && (
            <p className="bo-sub-sm bo-center-text">
              Số dư hiện tại — TVKD: <span style={TABULAR}>{fmtMoney(balance.tvkd_balance)}</span> VND,
              MXV: <span style={TABULAR}>{fmtMoney(balance.mxv_balance)}</span> VND.
            </p>
          )}
          <div className="bo-row">
            <button onClick={() => setSubmitted(false)} className="bo-btn is-purple">Điều chỉnh tiếp</button>
            <Link href="/backoffice/cash/management" className="bo-btn is-ghost">Về danh sách số dư</Link>
          </div>
        </div>
      ) : (
        <form onSubmit={(e) => void handleSubmit(e)} className="bo-card bo-stack-sm">
          <div>
            <label className="bo-label">Số Tiểu Khoản (Sub-Account):</label>
            <input type="text" required value={formData.sub_account_no} onChange={(e) => setFormData({ ...formData, sub_account_no: e.target.value })} className="bo-field" />
          </div>
          <div className="bo-between">
            <button type="button" onClick={() => void lookup()} disabled={loading} className="bo-btn is-sm is-ghost">
              {loading ? 'Đang tra…' : 'Tra cứu số dư hiện tại'}
            </button>
          </div>
          {balance && (
            <div className="bo-well bo-stack-xs">
              <div className="bo-sub-sm">TVKD: <span style={TABULAR}>{fmtMoney(balance.tvkd_balance)}</span> VND · MXV: <span style={TABULAR}>{fmtMoney(balance.mxv_balance)}</span> VND</div>
              <div className="bo-sub-sm">Khả dùng TVKD: <span style={TABULAR}>{fmtMoney(balance.usable_balance_tvkd)}</span> VND · Khả dùng MXV: <span style={TABULAR}>{fmtMoney(balance.usable_balance_mxv)}</span> VND</div>
            </div>
          )}

          <div className="bo-grid2">
            <div>
              <label className="bo-label">Mã Giao Dịch:</label>
              <input type="text" required value={formData.trans_code} onChange={(e) => setFormData({ ...formData, trans_code: e.target.value })} className="bo-field" />
            </div>
            <div>
              <label className="bo-label">Số Tiền Điều Chỉnh (VND):</label>
              <input type="text" inputMode="decimal" required value={formData.amount} onChange={(e) => setFormData({ ...formData, amount: e.target.value })} className="bo-field" />
            </div>
          </div>

          <div>
            <label className="bo-label">Lý Do Điều Chỉnh (Diễn giải):</label>
            <textarea rows={3} value={formData.description} onChange={(e) => setFormData({ ...formData, description: e.target.value })} className="bo-field" />
          </div>

          <div className="bo-between">
            <button type="submit" disabled={loading} className="bo-btn is-purple">
              {loading ? 'Đang tạo…' : 'Tạo Giao Dịch Điều Chỉnh (DC04)'}
            </button>
          </div>
        </form>
      )}
    </div>
  );
}

function toMoney4Safe(input: string): string {
  try {
    return toMoney4(input);
  } catch {
    return '';
  }
}
