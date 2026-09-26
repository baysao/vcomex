'use client';

import React, { useState } from 'react';
import { CashLedgerEntry } from '@/types/report';
import { FileText, Download, Calendar, Search } from 'lucide-react';

interface CashStatementTableProps {
  entries: CashLedgerEntry[];
}

export default function CashStatementTable({ entries }: CashStatementTableProps) {
  const [dateRange, setDateRange] = useState<string>('30_DAYS');
  const [searchTerm, setSearchTerm] = useState<string>('');

  const filtered = entries.filter((entry) => {
    const matchesSearch =
      searchTerm === '' ||
      entry.transactionId.toLowerCase().includes(searchTerm.toLowerCase()) ||
      entry.description.toLowerCase().includes(searchTerm.toLowerCase()) ||
      (entry.referenceNo && entry.referenceNo.toLowerCase().includes(searchTerm.toLowerCase()));
    return matchesSearch;
  });

  const handleExportCSV = () => {
    const headers = 'Ma GD,Thoi Gian,Loai GD,Dien Giai,So Tien (VND),So Du Cuoi (VND)\n';
    const rows = filtered
      .map(
        (e) =>
          `"${e.transactionId}","${e.timestamp}","${e.transactionType}","${e.description}",${e.amountVND},${e.runningBalanceVND}`
      )
      .join('\n');

    const blob = new Blob([headers + rows], { type: 'text/csv;charset=utf-8;' });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.setAttribute('download', `Sao_Ke_Tien_${new Date().toISOString().substring(0, 10)}.csv`);
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
  };

  return (
    <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl space-y-4">
      <div className="flex flex-col md:flex-row justify-between items-start md:items-center gap-3 border-b border-[#2b3139] pb-3">
        <div className="flex items-center space-x-2">
          <FileText className="w-5 h-5 text-[#fcd535]" />
          <h2 className="text-sm font-bold text-white uppercase tracking-wider">
            Sao Kê Biến Động Số Dư Tiền (Cash Ledger Audit Trail - HDSD 3.5.2)
          </h2>
        </div>

        <button
          type="button"
          onClick={handleExportCSV}
          className="px-3 py-1.5 bg-[#2b3139] hover:bg-[#363e47] text-white text-xs font-bold rounded flex items-center space-x-1.5 transition-colors"
        >
          <Download className="w-4 h-4 text-[#fcd535]" />
          <span>Xuất Báo Cáo CSV</span>
        </button>
      </div>

      {/* Filters */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs">
        <div className="relative">
          <Search className="w-4 h-4 absolute left-3 top-2.5 text-[#707a8a]" />
          <input
            type="text"
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            placeholder="Tìm theo Mã GD, diễn giải..."
            className="w-full bg-[#0b0e11] border border-[#2b3139] rounded pl-9 pr-3 py-2 text-white outline-none focus:border-[#fcd535]"
          />
        </div>

        <div>
          <select
            value={dateRange}
            onChange={(e) => setDateRange(e.target.value)}
            className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white outline-none focus:border-[#fcd535]"
          >
            <option value="TODAY">Hôm Nay</option>
            <option value="7_DAYS">7 Ngày Gần Nhất</option>
            <option value="30_DAYS">30 Ngày Gần Nhất</option>
            <option value="THIS_MONTH">Tháng Này</option>
          </select>
        </div>
      </div>

      {/* Ledger Table */}
      <div className="overflow-x-auto">
        <table className="w-full text-left text-xs border-collapse">
          <thead>
            <tr className="bg-[#0b0e11] text-[#707a8a] border-b border-[#2b3139]">
              <th className="p-2.5">MÃ GD</th>
              <th className="p-2.5">THỜI GIAN</th>
              <th className="p-2.5">LOẠI GD</th>
              <th className="p-2.5">DIỄN GIẢI / NỘI DUNG</th>
              <th className="p-2.5 text-right">PHÁT SINH (VND)</th>
              <th className="p-2.5 text-right">SỐ DƯ CUỐI (VND)</th>
            </tr>
          </thead>
          <tbody>
            {filtered.length === 0 ? (
              <tr>
                <td colSpan={6} className="p-8 text-center text-[#707a8a]">
                  Không tìm thấy dữ liệu sao kê tiền nào.
                </td>
              </tr>
            ) : (
              filtered.map((item) => (
                <tr
                  key={item.transactionId}
                  className="border-b border-[#2b3139] hover:bg-[#2b3139] transition-colors tabular-nums"
                >
                  <td className="p-2.5 font-mono font-bold text-white">{item.transactionId}</td>
                  <td className="p-2.5 text-[#707a8a] text-[11px]">{item.timestamp}</td>
                  <td className="p-2.5 font-semibold text-[#fcd535]">{item.transactionType}</td>
                  <td className="p-2.5 text-[#eaecef]">{item.description}</td>
                  <td
                    className={`p-2.5 text-right font-mono font-bold ${
                      item.amountVND >= 0 ? 'text-[#0ecb81]' : 'text-[#f6465d]'
                    }`}
                  >
                    {item.amountVND >= 0 ? '+' : ''}
                    {item.amountVND.toLocaleString()}
                  </td>
                  <td className="p-2.5 text-right font-mono font-bold text-white">
                    {item.runningBalanceVND.toLocaleString()}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
