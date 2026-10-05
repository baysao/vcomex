'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import { getBalance, fmtMoney, TABULAR, errText, type CashBalance } from '@/lib/cashApi';

export default function MoneyManagementPage() {
  const [searchTerm, setSearchTerm] = useState('');
  const [subInput, setSubInput] = useState('');
  const [accounts, setAccounts] = useState<CashBalance[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const lookup = async (e?: React.FormEvent) => {
    e?.preventDefault();
    const no = subInput.trim();
    if (!no) return;
    const session = getStoredSession();
    setLoading(true);
    try {
      const b = await getBalance(no, session?.user.id);
      setAccounts((prev) => {
        const rest = prev.filter((a) => a.sub_account_no !== b.sub_account_no);
        return [b, ...rest];
      });
      setError(null);
    } catch (err) {
      setError(errText(err));
    } finally {
      setLoading(false);
    }
  };

  const filteredAccounts = accounts.filter(
    (a) => a.sub_account_no.includes(searchTerm),
  );

  return (
    <div className="bo-page">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <span>Quản trị tiền</span>
            <span>/</span>
            <span className="bo-sub-sm">Thông tin quản trị tiền</span>
          </div>
          <h1 className="bo-title">Quản Trị Tiền & Ký Quỹ Tài Khoản</h1>
          <p className="bo-micro">
            Theo dõi số dư TVKD, số dư ký quỹ Sở MXV và thực hiện các giao dịch tiền (HDSD 2.4)
          </p>
        </div>
        <div className="bo-row">
          <Link href="/backoffice/cash/deposit-tvkd" className="bo-btn is-sm is-ok">+ Nộp tiền TVKD (DT01)</Link>
          <Link href="/backoffice/cash/deposit-mxv" className="bo-btn is-sm is-info">+ Nộp tiền MXV (DT02)</Link>
          <Link href="/backoffice/cash/withdraw-tvkd" className="bo-btn is-sm is-primary">- Rút tiền TKNH (DT60)</Link>
          <Link href="/backoffice/cash/withdraw-mxv" className="bo-btn is-sm is-info">- Rút tiền MXV (DT31)</Link>
        </div>
      </div>

      <div className="bo-card bo-between">
        <form onSubmit={(e) => void lookup(e)} className="bo-row">
          <input
            type="text"
            placeholder="Tra cứu số dư theo tiểu khoản, VD 045C000123-1…"
            value={subInput}
            onChange={(e) => setSubInput(e.target.value)}
            className="bo-field"
          />
          <button type="submit" disabled={loading} className="bo-btn is-sm is-ok">
            {loading ? 'Đang tra…' : 'Tra cứu số dư'}
          </button>
        </form>
      </div>

      {error && <div className="bo-card bo-stack-xs"><div className="bo-pill is-err">Lỗi</div><div className="bo-sub-sm">{error}</div></div>}

      <div className="bo-card bo-between">
        <input
          type="text"
          placeholder="Lọc trong danh sách đã tra cứu…"
          value={searchTerm}
          onChange={(e) => setSearchTerm(e.target.value)}
          className="bo-field"
        />
        <div className="bo-row">
          <Link href="/backoffice/cash/adjust-balance" className="bo-btn is-sm is-ghost">Adjust DC04</Link>
          <Link href="/backoffice/cash/update-cost" className="bo-btn is-sm is-ghost">Cost DC05</Link>
        </div>
      </div>

      <div className="bo-table-wrap">
        <table className="bo-table">
          <thead>
            <tr className="bo-table">
              <th className="py-3 px-4">Tiểu Khoản</th>
              <th className="py-3 px-4 text-right">Số Dư TVKD</th>
              <th className="py-3 px-4 text-right">Ký Quỹ MXV</th>
              <th className="py-3 px-4 text-right">Khả Dùng TVKD</th>
              <th className="py-3 px-4 text-right">Khả Dùng MXV</th>
              <th className="py-3 px-4 text-center">Thao Tác</th>
            </tr>
          </thead>
          <tbody className="bo-tbody">
            {filteredAccounts.map((acc) => (
              <tr key={acc.sub_account_no} className="">
                <td className="py-3 px-4"><div className="bo-mono-strong">{acc.sub_account_no}</div></td>
                <td className="num up" style={TABULAR}>{fmtMoney(acc.tvkd_balance)} VND</td>
                <td className="num info" style={TABULAR}>{fmtMoney(acc.mxv_balance)} VND</td>
                <td className="num muted" style={TABULAR}>{fmtMoney(acc.usable_balance_tvkd)} VND</td>
                <td className="num primary" style={TABULAR}>{fmtMoney(acc.usable_balance_mxv)} VND</td>
                <td className="py-3 px-4 text-center">
                  <div className="bo-row">
                    <Link href={`/backoffice/cash/deposit-tvkd?account=${acc.sub_account_no}`} className="bo-pill is-ok">Nộp TVKD</Link>
                    <Link href={`/backoffice/cash/withdraw-tvkd?account=${acc.sub_account_no}`} className="bo-pill is-warn">Rút TKNH</Link>
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {filteredAccounts.length === 0 && <div className="bo-sub-sm bo-center-text">Chưa có số dư nào — tra cứu tiểu khoản ở trên.</div>}
      </div>
    </div>
  );
}
