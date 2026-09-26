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
    <div className="space-y-6">
      {/* Top Navigation & Action Buttons */}
      <div className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-800 pb-4">
        <div>
          <h1 className="text-xl font-bold text-slate-100">Quản Trị Tiền & Ký Quỹ Tài Khoản</h1>
          <p className="text-xs text-slate-400 mt-1">
            Theo dõi số dư TVKD, số dư ký quỹ Sở MXV và thực hiện các giao dịch tiền (HDSD 2.4)
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Link
            href="/backoffice/cash/deposit-tvkd"
            className="px-3 py-1.5 text-xs font-semibold bg-emerald-600 hover:bg-emerald-500 text-white rounded-md shadow"
          >
            + Nộp tiền TVKD (DT01)
          </Link>
          <Link
            href="/backoffice/cash/deposit-mxv"
            className="px-3 py-1.5 text-xs font-semibold bg-blue-600 hover:bg-blue-500 text-white rounded-md shadow"
          >
            + Nộp tiền MXV (DT02)
          </Link>
          <Link
            href="/backoffice/cash/withdraw-tvkd"
            className="px-3 py-1.5 text-xs font-semibold bg-yellow-600 hover:bg-yellow-500 text-white rounded-md shadow"
          >
            - Rút tiền TKNH (DT60)
          </Link>
          <Link
            href="/backoffice/cash/withdraw-mxv"
            className="px-3 py-1.5 text-xs font-semibold bg-indigo-600 hover:bg-indigo-500 text-white rounded-md shadow"
          >
            - Rút tiền MXV (DT31)
          </Link>
        </div>
      </div>

      {/* Quick Search & Summary Cards */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <div className="p-4 bg-slate-900 border border-slate-800 rounded-xl">
          <span className="text-xs text-slate-400 block">Tổng Số Dư Khả Dùng TVKD</span>
          <span className="text-lg font-bold font-mono text-emerald-400 tabular-nums">
            650,000,000 VND
          </span>
        </div>
        <div className="p-4 bg-slate-900 border border-slate-800 rounded-xl">
          <span className="text-xs text-slate-400 block">Tổng Ký Quỹ MXV</span>
          <span className="text-lg font-bold font-mono text-blue-400 tabular-nums">
            1,500,000,000 VND
          </span>
        </div>
        <div className="p-4 bg-slate-900 border border-slate-800 rounded-xl">
          <span className="text-xs text-slate-400 block">Tiền Chờ Nộp / Chờ Rút</span>
          <span className="text-lg font-bold font-mono text-yellow-500 tabular-nums">
            100M / 50M VND
          </span>
        </div>
        <div className="p-4 bg-slate-900 border border-slate-800 rounded-xl">
          <span className="text-xs text-slate-400 block">Tự Động Cân Bằng Hằng Ngày</span>
          <span className="text-xs font-semibold text-slate-300 block mt-1">EOD Auto-Reconcile: ON</span>
        </div>
      </div>

      {/* Filter Bar */}
      <div className="p-4 bg-slate-900 border border-slate-800 rounded-xl flex items-center justify-between gap-4">
        <input
          type="text"
          placeholder="Tìm theo Tên KH, Số TK, Tiểu khoản..."
          value={searchTerm}
          onChange={(e) => setSearchTerm(e.target.value)}
          className="w-full max-w-md px-3 py-1.5 text-xs bg-slate-950 border border-slate-800 rounded-lg text-slate-100 focus:outline-none focus:border-yellow-500"
        />
        <div className="flex gap-2">
          <Link
            href="/backoffice/cash/adjust-balance"
            className="px-3 py-1.5 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-md border border-slate-700"
          >
            Adjust DC04
          </Link>
          <Link
            href="/backoffice/cash/update-cost"
            className="px-3 py-1.5 text-xs font-semibold bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-md border border-slate-700"
          >
            Cost DC05
          </Link>
        </div>
      </div>

      {/* Account Balance Table */}
      <div className="bg-slate-900 border border-slate-800 rounded-xl overflow-x-auto">
        <table className="w-full text-left border-collapse text-xs">
          <thead>
            <tr className="border-b border-slate-800 bg-slate-950/50 text-slate-400 font-semibold">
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
          <tbody className="divide-y divide-slate-800 text-slate-200">
            {filteredAccounts.map((acc, idx) => (
              <tr key={idx} className="hover:bg-slate-800/30">
                <td className="py-3 px-4">
                  <div className="font-mono font-bold text-slate-100">{acc.sub_account_no}</div>
                  <div className="text-[10px] text-slate-500">TK: {acc.account_no}</div>
                </td>
                <td className="py-3 px-4 font-semibold">{acc.customer_name}</td>
                <td className="py-3 px-4 text-right font-mono tabular-nums font-semibold text-emerald-400">
                  {acc.tvkd_balance.toLocaleString()} VND
                </td>
                <td className="py-3 px-4 text-right font-mono tabular-nums font-semibold text-blue-400">
                  {acc.mxv_balance.toLocaleString()} VND
                </td>
                <td className="py-3 px-4 text-right font-mono tabular-nums text-slate-400">
                  {acc.initial_margin.toLocaleString()} VND
                </td>
                <td className="py-3 px-4 text-right font-mono tabular-nums text-yellow-500 font-semibold">
                  {acc.usable_mxv.toLocaleString()} VND
                </td>
                <td className="py-3 px-4 text-right font-mono tabular-nums">
                  <div className={acc.pnl_usd >= 0 ? 'text-emerald-400' : 'text-red-400'}>
                    ${acc.pnl_usd.toFixed(2)}
                  </div>
                  <div className="text-[10px] text-slate-400">
                    {acc.pnl_vnd.toLocaleString()} VND
                  </div>
                </td>
                <td className="py-3 px-4 text-center">
                  <div className="flex items-center justify-center gap-2">
                    <Link
                      href={`/backoffice/cash/deposit-tvkd?account=${acc.sub_account_no}`}
                      className="px-2 py-1 bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 rounded hover:bg-emerald-500/20"
                    >
                      Nộp TVKD
                    </Link>
                    <Link
                      href={`/backoffice/cash/withdraw-tvkd?account=${acc.sub_account_no}`}
                      className="px-2 py-1 bg-yellow-500/10 text-yellow-400 border border-yellow-500/20 rounded hover:bg-yellow-500/20"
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
