'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import {
  getBalance, createTransaction, fmtMoney, toMoney4, TABULAR, errText,
} from '@/lib/cashApi';

export default function CreateTxnForm({
  title, codeLabel, transCode, submitLabel, successTitle, successHint, balanceField,
}: {
  title: string;
  codeLabel: string;
  transCode: string;
  submitLabel: string;
  successTitle: string;
  successHint: string;
  balanceField: 'tvkd' | 'mxv';
}) {
  const [formData, setFormData] = useState({ sub_account_no: '', amount: '', description: '' });
  const [balanceText, setBalanceText] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [submitted, setSubmitted] = useState(false);
  const [today, setToday] = useState('');
  useEffect(() => {
    setToday(new Date().toLocaleDateString('vi-VN'));
  }, []);

  const lookupBalance = async () => {
    if (!formData.sub_account_no.trim()) return;
    const session = getStoredSession();
    setLoading(true);
    try {
      const b = await getBalance(formData.sub_account_no.trim(), session?.user.id);
      setBalanceText(balanceField === 'tvkd' ? b.usable_balance_tvkd : b.usable_balance_mxv);
      setError(null);
    } catch (e) {
      setBalanceText(null);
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
          trans_code: transCode,
          amount: toMoney4(formData.amount),
          description: formData.description || undefined,
        },
        session?.user.id,
      );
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
            <span className="bo-sub-sm">{codeLabel}</span>
          </div>
          <h1 className="bo-title">{title}</h1>
        </div>
        <Link href="/backoffice/cash/management" className="bo-btn is-sm is-ghost">Hủy / Quay lại</Link>
      </div>

      {error && <div className="bo-card bo-stack-xs"><div className="bo-pill is-err">Lỗi</div><div className="bo-sub-sm">{error}</div></div>}

      {submitted ? (
        <div className="bo-card bo-stack-sm bo-center-text">
          <div className="bo-avatar">✓</div>
          <h3 className="bo-h4">{successTitle}</h3>
          <p className="bo-sub-sm bo-center-text">
            {successHint} Số tiền <span style={TABULAR}>{fmtMoney(safeMoney(formData.amount))}</span> VND
            cho tiểu khoản #{formData.sub_account_no}.
          </p>
          <div className="bo-row">
            <button onClick={() => setSubmitted(false)} className="bo-btn is-ok">+ Tạo giao dịch mới</button>
            <Link href="/backoffice/cash/management" className="bo-btn is-ghost">Về danh sách số dư</Link>
          </div>
        </div>
      ) : (
        <form onSubmit={(e) => void handleSubmit(e)} className="bo-card bo-stack-sm">
          <div className="bo-grid3">
            <div>
              <label className="bo-label">Mã giao dịch:</label>
              <input type="text" readOnly value={transCode} className="bo-field" />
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
            <input type="text" required value={formData.sub_account_no} onChange={(e) => setFormData({ ...formData, sub_account_no: e.target.value })} onBlur={() => void lookupBalance()} className="bo-field" />
          </div>

          {balanceText !== null && (
            <div className="bo-well bo-stack-xs">
              <div className="bo-sub-sm">Số dư khả dùng {balanceField === 'tvkd' ? 'TVKD' : 'MXV'}: <span style={TABULAR}>{fmtMoney(balanceText)}</span> VND</div>
            </div>
          )}

          <div>
            <label className="bo-label">Số Tiền (VND):</label>
            <input type="text" inputMode="decimal" required value={formData.amount} onChange={(e) => setFormData({ ...formData, amount: e.target.value })} className="bo-field" />
          </div>

          <div>
            <label className="bo-label">Diễn Giải Giao Dịch:</label>
            <textarea rows={3} value={formData.description} onChange={(e) => setFormData({ ...formData, description: e.target.value })} className="bo-field" />
          </div>

          <div className="bo-between">
            <button type="submit" disabled={loading} className="bo-btn is-ok">
              {loading ? 'Đang tạo…' : submitLabel}
            </button>
          </div>
        </form>
      )}
    </div>
  );
}

function safeMoney(input: string): string {
  try {
    return toMoney4(input);
  } catch {
    return '';
  }
}
