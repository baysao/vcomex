'use client';

import React, { useState } from 'react';

interface AccountRiskItem {
  id: string;
  sub_account_id: string;
  customer_name: string;
  tvkd_balance: number;
  mxv_balance: number;
  total_equity: number;
  required_margin: number;
  af_ratio: number;
  status: 'SAFE' | 'WARNING' | 'CALL_MARGIN' | 'FORCE_CLOSE';
  updated_at: string;
}

const mockAccountRiskList: AccountRiskItem[] = [
  {
    id: 'ars-001',
    sub_account_id: '045C000101-1',
    customer_name: 'Nguyễn Văn An',
    tvkd_balance: 150000000,
    mxv_balance: 350000000,
    total_equity: 500000000,
    required_margin: 400000000,
    af_ratio: 125.00,
    status: 'SAFE',
    updated_at: new Date().toISOString(),
  },
  {
    id: 'ars-002',
    sub_account_id: '045C000102-1',
    customer_name: 'Trần Thị Bình',
    tvkd_balance: 50000000,
    mxv_balance: 150000000,
    total_equity: 200000000,
    required_margin: 220000000,
    af_ratio: 90.91,
    status: 'WARNING',
    updated_at: new Date().toISOString(),
  },
  {
    id: 'ars-003',
    sub_account_id: '045C000103-1',
    customer_name: 'Lê Hoàng Cường',
    tvkd_balance: 20000000,
    mxv_balance: 80000000,
    total_equity: 100000000,
    required_margin: 130000000,
    af_ratio: 76.92,
    status: 'CALL_MARGIN',
    updated_at: new Date().toISOString(),
  },
  {
    id: 'ars-004',
    sub_account_id: '045C000104-1',
    customer_name: 'Pham Minh Đức',
    tvkd_balance: 10000000,
    mxv_balance: 40000000,
    total_equity: 50000000,
    required_margin: 85000000,
    af_ratio: 58.82,
    status: 'FORCE_CLOSE',
    updated_at: new Date().toISOString(),
  },
];

export default function AccountStatusPage() {
  const [filterLevel, setFilterLevel] = useState<string>('ALL');
  const [searchQuery, setSearchQuery] = useState<string>('');

  const filteredAccounts = mockAccountRiskList.filter((acc) => {
    const matchesFilter = filterLevel === 'ALL' || acc.status === filterLevel;
    const matchesSearch =
      acc.sub_account_id.toLowerCase().includes(searchQuery.toLowerCase()) ||
      acc.customer_name.toLowerCase().includes(searchQuery.toLowerCase());
    return matchesFilter && matchesSearch;
  });

  const getRiskStatusBadge = (status: string) => {
    switch (status) {
      case 'SAFE':
        return <span className="px-2.5 py-1 rounded-full text-xs font-bold bg-emerald-900/50 text-emerald-400 border border-emerald-500/30">An toàn (SAFE)</span>;
      case 'WARNING':
        return <span className="px-2.5 py-1 rounded-full text-xs font-bold bg-yellow-900/50 text-yellow-400 border border-yellow-500/30">Cảnh báo (80-100%)</span>;
      case 'CALL_MARGIN':
        return <span className="px-2.5 py-1 rounded-full text-xs font-bold bg-amber-900/50 text-amber-400 border border-amber-500/30">Call Margin (70-80%)</span>;
      case 'FORCE_CLOSE':
        return <span className="px-2.5 py-1 rounded-full text-xs font-bold bg-red-900/60 text-red-400 border border-red-500/40 animate-pulse">Force Close (&lt;70%)</span>;
      default:
        return <span className="px-2.5 py-1 rounded-full text-xs font-bold bg-gray-800 text-gray-300">{status}</span>;
    }
  };

  return (
    <div className="p-6 space-y-6 bg-gray-950 min-h-screen text-gray-100">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white tracking-tight">Trạng Thái Rủi Ro Tài Khoản</h1>
          <p className="text-sm text-gray-400">
            Theo dõi thời gian thực tỷ lệ AF (Tài sản thực có / Ký quỹ duy trì) theo quy định HDSD Section 2.8
          </p>
        </div>
        <div className="flex space-x-2">
          <span className="px-3 py-1 bg-emerald-950/60 text-emerald-400 border border-emerald-800/40 text-xs rounded-lg font-mono">
            AF &ge; 100%: Safe
          </span>
          <span className="px-3 py-1 bg-amber-950/60 text-amber-400 border border-amber-800/40 text-xs rounded-lg font-mono">
            70% &le; AF &lt; 80%: Call Margin
          </span>
          <span className="px-3 py-1 bg-red-950/60 text-red-400 border border-red-800/40 text-xs rounded-lg font-mono">
            AF &lt; 70%: Force Close
          </span>
        </div>
      </div>

      {/* Filter Toolbar */}
      <div className="flex flex-wrap items-center justify-between gap-4 bg-gray-900 p-4 rounded-xl border border-gray-800">
        <div className="flex items-center space-x-2">
          {['ALL', 'SAFE', 'WARNING', 'CALL_MARGIN', 'FORCE_CLOSE'].map((level) => (
            <button
              key={level}
              onClick={() => setFilterLevel(level)}
              className={`px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors ${
                filterLevel === level
                  ? 'bg-blue-600 text-white'
                  : 'bg-gray-800 text-gray-400 hover:bg-gray-700 hover:text-gray-200'
              }`}
            >
              {level === 'ALL' ? 'Tất cả' : level}
            </button>
          ))}
        </div>

        <div className="w-72">
          <input
            type="text"
            placeholder="Tìm theo Mã TK / Tên khách hàng..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-1.5 text-sm text-white focus:outline-none focus:border-blue-500"
          />
        </div>
      </div>

      {/* Account Risk Directory Table */}
      <div className="overflow-x-auto rounded-xl border border-gray-800 bg-gray-900/60 shadow-xl">
        <table className="w-full text-left text-sm text-gray-300">
          <thead className="bg-gray-800/80 text-xs uppercase text-gray-400 border-b border-gray-700">
            <tr>
              <th className="px-4 py-3">Tiểu khoản</th>
              <th className="px-4 py-3">Tên khách hàng</th>
              <th className="px-4 py-3 text-right">Số dư TVKD</th>
              <th className="px-4 py-3 text-right">Số dư MXV</th>
              <th className="px-4 py-3 text-right">Tổng tài sản (NAV)</th>
              <th className="px-4 py-3 text-right">Ký quỹ duy trì</th>
              <th className="px-4 py-3 text-right">Tỷ lệ AF</th>
              <th className="px-4 py-3 text-center">Trạng thái rủi ro</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-800">
            {filteredAccounts.map((acc) => (
              <tr key={acc.id} className="hover:bg-gray-800/50 transition-colors">
                <td className="px-4 py-3 font-mono font-bold text-white">{acc.sub_account_id}</td>
                <td className="px-4 py-3 text-gray-200">{acc.customer_name}</td>
                <td className="px-4 py-3 text-right font-mono tabular-nums">
                  {acc.tvkd_balance.toLocaleString('vi-VN')} ₫
                </td>
                <td className="px-4 py-3 text-right font-mono tabular-nums">
                  {acc.mxv_balance.toLocaleString('vi-VN')} ₫
                </td>
                <td className="px-4 py-3 text-right font-mono font-bold text-white tabular-nums">
                  {acc.total_equity.toLocaleString('vi-VN')} ₫
                </td>
                <td className="px-4 py-3 text-right font-mono text-gray-400 tabular-nums">
                  {acc.required_margin.toLocaleString('vi-VN')} ₫
                </td>
                <td className="px-4 py-3 text-right font-mono font-extrabold text-base tabular-nums">
                  <span
                    className={
                      acc.af_ratio < 70
                        ? 'text-red-400'
                        : acc.af_ratio < 80
                        ? 'text-amber-400'
                        : acc.af_ratio < 100
                        ? 'text-yellow-400'
                        : 'text-emerald-400'
                    }
                  >
                    {acc.af_ratio.toFixed(2)}%
                  </span>
                </td>
                <td className="px-4 py-3 text-center">{getRiskStatusBadge(acc.status)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
