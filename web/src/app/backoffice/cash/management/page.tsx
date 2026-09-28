'use client';

import React, { useState } from 'react';
import Link from 'next/link';

export default function MoneyManagementPage() {
  const [searchTerm, setSearchTerm] = useState('');

  const accounts = [
    {
      account_no: '045C000123',
      sub_account_no: '045C000123-1',
      customer_name: 'Nguyễn Văn An',
      tvkd_balance: 150000000,
      mxv_balance: 300000000,
      initial_margin: 220000000,
      usable_tvkd: 150000000,
      usable_mxv: 80000000,
      pnl_usd: 1250.5,
      pnl_vnd: 31887750,
      pending_deposit: 0,
      pending_withdraw: 0,
    },
    {
      account_no: '045C000124',
      sub_account_no: '045C000124-1',
      customer_name: 'Công ty CP Nông Sản Việt',
      tvkd_balance: 500000000,
      mxv_balance: 1200000000,
      initial_margin: 850000000,
      usable_tvkd: 500000000,
      usable_mxv: 350000000,
      pnl_usd: -3400.0,
      pnl_vnd: -86700000,
      pending_deposit: 100000000,
      pending_withdraw: 50000000,
    },
  ];

  const filteredAccounts = accounts.filter(
    (a) =>
      a.customer_name.toLowerCase().includes(searchTerm.toLowerCase()) ||
      a.account_no.includes(searchTerm) ||
      a.sub_account_no.includes(searchTerm)
  );

  return (
    <div className="bo-page">
      {/* Top Navigation & Action Buttons */}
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
          <Link
            href="/backoffice/cash/deposit-tvkd"
            className="bo-btn is-sm is-ok"
          >
            + Nộp tiền TVKD (DT01)
          </Link>
          <Link
            href="/backoffice/cash/deposit-mxv"
            className="bo-btn is-sm is-info"
          >
            + Nộp tiền MXV (DT02)
          </Link>
          <Link
            href="/backoffice/cash/withdraw-tvkd"
            className="bo-btn is-sm is-primary"
          >
            - Rút tiền TKNH (DT60)
          </Link>
          <Link
            href="/backoffice/cash/withdraw-mxv"
            className="bo-btn is-sm is-info"
          >
            - Rút tiền MXV (DT31)
          </Link>
        </div>
      </div>

      {/* Quick Search & Summary Cards */}
      <div className="bo-grid4">
        <div className="bo-card bo-stack-xs">
          <div className="bo-sub-sm">Tổng Số Dư Khả Dùng TVKD</div>
          <div className="bo-h4 tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            650,000,000 VND
          </div>
        </div>
        <div className="bo-card bo-stack-xs">
          <div className="bo-sub-sm">Tổng Ký Quỹ MXV</div>
          <div className="bo-h4 tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            1,500,000,000 VND
          </div>
        </div>
        <div className="bo-card bo-stack-xs">
          <div className="bo-sub-sm">Tiền Chờ Nộp / Chờ Rút</div>
          <div className="bo-h4 tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            100M / 50M VND
          </div>
        </div>
        <div className="bo-card bo-stack-xs">
          <div className="bo-sub-sm">Tự Động Cân Bằng Hằng Ngày</div>
          <div className="bo-sub-sm">EOD Auto-Reconcile: ON</div>
        </div>
      </div>

      {/* Filter Bar */}
      <div className="bo-card bo-between">
        <input
          type="text"
          placeholder="Tìm theo Tên KH, Số TK, Tiểu khoản..."
          value={searchTerm}
          onChange={(e) => setSearchTerm(e.target.value)}
          className="bo-field"
        />
        <div className="bo-row">
          <Link
            href="/backoffice/cash/adjust-balance"
            className="bo-btn is-sm is-ghost"
          >
            Adjust DC04
          </Link>
          <Link
            href="/backoffice/cash/update-cost"
            className="bo-btn is-sm is-ghost"
          >
            Cost DC05
          </Link>
        </div>
      </div>

      {/* Account Balance Table */}
      <div className="bo-table-wrap">
        <table className="bo-table">
          <thead>
            <tr className="bo-table">
              <th className="py-3 px-4">Tài Khoản / Tiểu Khoản</th>
              <th className="py-3 px-4">Tên Khách Hàng</th>
              <th className="py-3 px-4 text-right">Số Dư TVKD</th>
              <th className="py-3 px-4 text-right">Ký Quỹ MXV</th>
              <th className="py-3 px-4 text-right">KQ Yêu Cầu</th>
              <th className="py-3 px-4 text-right">Dư Rút MXV</th>
              <th className="py-3 px-4 text-right">Lãi Lỗ USD / VND</th>
              <th className="py-3 px-4 text-center">Thao Tác</th>
            </tr>
          </thead>
          <tbody className="bo-tbody">
            {filteredAccounts.map((acc, idx) => (
              <tr key={idx} className="">
                <td className="py-3 px-4">
                  <div className="bo-mono-strong">{acc.sub_account_no}</div>
                  <div className="bo-micro">TK: {acc.account_no}</div>
                </td>
                <td className="py-3 px-4 font-semibold">{acc.customer_name}</td>
                <td className="num up">
                  {acc.tvkd_balance.toLocaleString()} VND
                </td>
                <td className="num info">
                  {acc.mxv_balance.toLocaleString()} VND
                </td>
                <td className="num muted">
                  {acc.initial_margin.toLocaleString()} VND
                </td>
                <td className="num primary">
                  {acc.usable_mxv.toLocaleString()} VND
                </td>
                <td className="py-3 px-4 text-right font-mono tabular-nums">
                  <div className={acc.pnl_usd >= 0 ? 'text-emerald-400' : 'text-red-400'}>
                    ${acc.pnl_usd.toFixed(2)}
                  </div>
                  <div className="bo-micro">
                    {acc.pnl_vnd.toLocaleString()} VND
                  </div>
                </td>
                <td className="py-3 px-4 text-center">
                  <div className="bo-row">
                    <Link
                      href={`/backoffice/cash/deposit-tvkd?account=${acc.sub_account_no}`}
                      className="bo-pill is-ok"
                    >
                      Nộp TVKD
                    </Link>
                    <Link
                      href={`/backoffice/cash/withdraw-tvkd?account=${acc.sub_account_no}`}
                      className="bo-pill is-warn"
                    >
                      Rút TKNH
                    </Link>
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
