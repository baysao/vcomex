'use client';

import React, { useState } from 'react';
import { FundTransferRequest, FundTransferType, FundTransferStatus } from '@/types/fund';
import { History, Search, Filter } from 'lucide-react';

interface FundHistoryTableProps {
  history: FundTransferRequest[];
}

export default function FundHistoryTable({ history }: FundHistoryTableProps) {
  const [typeFilter, setTypeFilter] = useState<string>('ALL');
  const [statusFilter, setStatusFilter] = useState<string>('ALL');
  const [searchTerm, setSearchTerm] = useState<string>('');

  const filtered = history.filter((item) => {
    const matchesType = typeFilter === 'ALL' || item.transferType === typeFilter;
    const matchesStatus = statusFilter === 'ALL' || item.status === statusFilter;
    const matchesSearch =
      searchTerm === '' ||
      item.requestId.toLowerCase().includes(searchTerm.toLowerCase()) ||
      item.targetAccount.toLowerCase().includes(searchTerm.toLowerCase()) ||
      item.note.toLowerCase().includes(searchTerm.toLowerCase());

    return matchesType && matchesStatus && matchesSearch;
  });

  const getTypeLabel = (type: FundTransferType) => {
    switch (type) {
      case 'BANK_WITHDRAW':
        return { label: 'Rút Ngân Hàng', color: '#f6465d' };
      case 'MXV_DEPOSIT':
        return { label: 'Nộp MXV', color: '#0ecb81' };
      case 'MXV_WITHDRAW':
        return { label: 'Rút MXV', color: '#fcd535' };
      case 'INTERNAL':
        return { label: 'Chuyển Nội Bộ', color: '#3b82f6' };
      default:
        return { label: type, color: '#929aa5' };
    }
  };

  const getStatusBadge = (status: FundTransferStatus) => {
    switch (status) {
      case 'SUCCESS':
        return <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-[rgba(14,203,129,0.15)] text-[#0ecb81]">Thành Công</span>;
      case 'PENDING':
        return <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-[rgba(252,213,53,0.15)] text-[#fcd535]">Chờ Duyệt</span>;
      case 'REJECTED':
        return <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-[rgba(246,70,93,0.15)] text-[#f6465d]">Từ Chối</span>;
      default:
        return <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-[#2b3139] text-[#707a8a]">{status}</span>;
    }
  };

  return (
    <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl">
      <div className="flex items-center justify-between border-b border-[#2b3139] pb-3 mb-4">
        <div className="flex items-center space-x-2">
          <History className="w-5 h-5 text-[#fcd535]" />
          <h2 className="text-sm font-bold text-white uppercase tracking-wider">
            Nhật Ký &amp; Sao Kê Giao Dịch Tiền
          </h2>
        </div>
      </div>

      {/* Filter Toolbar */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-3 mb-4 text-xs">
        {/* Search */}
        <div className="relative">
          <Search className="w-4 h-4 absolute left-3 top-2.5 text-[#707a8a]" />
          <input
            type="text"
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            placeholder="Tìm theo Mã GD, STK, nội dung..."
            className="w-full bg-[#0b0e11] border border-[#2b3139] rounded pl-9 pr-3 py-2 text-white outline-none focus:border-[#fcd535]"
          />
        </div>

        {/* Type Filter */}
        <div>
          <select
            value={typeFilter}
            onChange={(e) => setTypeFilter(e.target.value)}
            className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white outline-none focus:border-[#fcd535]"
          >
            <option value="ALL">Tất cả Loại Giao Dịch</option>
            <option value="BANK_WITHDRAW">Rút Tiền Ra Ngân Hàng</option>
            <option value="MXV_DEPOSIT">Nộp Tiền Sang MXV</option>
            <option value="MXV_WITHDRAW">Rút Tiền Từ MXV</option>
            <option value="INTERNAL">Chuyển Tiền Nội Bộ</option>
          </select>
        </div>

        {/* Status Filter */}
        <div>
          <select
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
            className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white outline-none focus:border-[#fcd535]"
          >
            <option value="ALL">Tất cả Trạng Thái</option>
            <option value="SUCCESS">Thành Công</option>
            <option value="PENDING">Chờ Duyệt</option>
            <option value="REJECTED">Từ Chối</option>
          </select>
        </div>
      </div>

      {/* Table */}
      <div className="overflow-x-auto">
        <table className="w-full text-left text-xs border-collapse">
          <thead>
            <tr className="bg-[#0b0e11] text-[#707a8a] border-b border-[#2b3139]">
              <th className="p-2.5">MÃ GD</th>
              <th className="p-2.5">THỜI GIAN</th>
              <th className="p-2.5">LOẠI GD</th>
              <th className="p-2.5">TK NGUỒN</th>
              <th className="p-2.5">TK ĐÍCH / THỤ HƯỞNG</th>
              <th className="p-2.5 text-right">SỐ TIỀN (VND)</th>
              <th className="p-2.5 text-right">PHÍ (VND)</th>
              <th className="p-2.5 text-center">TRẠNG THÁI</th>
            </tr>
          </thead>
          <tbody>
            {filtered.length === 0 ? (
              <tr>
                <td colSpan={8} className="p-8 text-center text-[#707a8a]">
                  Không có dữ liệu giao dịch tiền nào khớp với bộ lọc.
                </td>
              </tr>
            ) : (
              filtered.map((item) => {
                const typeInfo = getTypeLabel(item.transferType);
                return (
                  <tr
                    key={item.requestId}
                    className="border-b border-[#2b3139] hover:bg-[#2b3139] transition-colors tabular-nums"
                  >
                    <td className="p-2.5 font-mono font-bold text-white">{item.requestId}</td>
                    <td className="p-2.5 text-[#707a8a] text-[11px]">{item.transactionTime}</td>
                    <td className="p-2.5 font-bold" style={{ color: typeInfo.color }}>
                      {typeInfo.label}
                    </td>
                    <td className="p-2.5 font-mono text-[#eaecef]">{item.sourceAccount}</td>
                    <td className="p-2.5 text-[#eaecef]">
                      {item.targetBankName ? `${item.targetBankName} - ` : ''}
                      <span className="font-mono">{item.targetAccount}</span>
                    </td>
                    <td className="p-2.5 text-right font-mono font-bold text-white text-sm">
                      {item.amountVND.toLocaleString()}
                    </td>
                    <td className="p-2.5 text-right font-mono text-[#707a8a]">
                      {item.feeVND.toLocaleString()}
                    </td>
                    <td className="p-2.5 text-center">{getStatusBadge(item.status)}</td>
                  </tr>
                );
              })
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
