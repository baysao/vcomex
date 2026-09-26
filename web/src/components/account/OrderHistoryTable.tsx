'use client';

import React, { useState } from 'react';
import { OrderAuditRecord } from '@/types/report';
import { ListFilter, ChevronDown, ChevronRight, Clock } from 'lucide-react';

interface OrderHistoryTableProps {
  orders: OrderAuditRecord[];
}

export default function OrderHistoryTable({ orders }: OrderHistoryTableProps) {
  const [statusFilter, setStatusFilter] = useState<string>('ALL');
  const [expandedOrderId, setExpandedOrderId] = useState<string | null>(null);

  const filtered = orders.filter((ord) => {
    if (statusFilter === 'ALL') return true;
    return ord.status === statusFilter;
  });

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'FILLED':
        return <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-[rgba(14,203,129,0.15)] text-[#0ecb81]">Đã Khớp</span>;
      case 'PARTIAL':
        return <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-[rgba(252,213,53,0.15)] text-[#fcd535]">Khớp Part</span>;
      case 'CANCELLED':
        return <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-[#2b3139] text-[#707a8a]">Đã Hủy</span>;
      case 'REJECTED':
        return <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-[rgba(246,70,93,0.15)] text-[#f6465d]">Từ Chối</span>;
      default:
        return <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-[#2b3139] text-[#707a8a]">{status}</span>;
    }
  };

  const toggleExpand = (id: string) => {
    setExpandedOrderId((prev) => (prev === id ? null : id));
  };

  return (
    <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl space-y-4">
      <div className="flex items-center justify-between border-b border-[#2b3139] pb-3">
        <div className="flex items-center space-x-2">
          <ListFilter className="w-5 h-5 text-[#fcd535]" />
          <h2 className="text-sm font-bold text-white uppercase tracking-wider">
            Lịch Sử Đặt Lệnh Chi Tiết (Order Audit History - HDSD 3.5.3)
          </h2>
        </div>

        <div>
          <select
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
            className="bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-1.5 text-xs text-white outline-none focus:border-[#fcd535]"
          >
            <option value="ALL">Tất cả Trạng Thái Lệnh</option>
            <option value="FILLED">Đã Khớp Toàn Bộ</option>
            <option value="PARTIAL">Khớp Một Phần</option>
            <option value="CANCELLED">Đã Hủy</option>
            <option value="REJECTED">Từ Chối</option>
          </select>
        </div>
      </div>

      <div className="overflow-x-auto">
        <table className="w-full text-left text-xs border-collapse">
          <thead>
            <tr className="bg-[#0b0e11] text-[#707a8a] border-b border-[#2b3139]">
              <th className="p-2.5 w-8"></th>
              <th className="p-2.5">MÃ LỆNH</th>
              <th className="p-2.5">THỜI GIAN</th>
              <th className="p-2.5">HỢP ĐỒNG</th>
              <th className="p-2.5">CHIỀU</th>
              <th className="p-2.5">LOẠI LỆNH</th>
              <th className="p-2.5 text-right">GIÁ ĐẶT</th>
              <th className="p-2.5 text-right">SL ĐẶT</th>
              <th className="p-2.5 text-center">TRẠNG THÁI</th>
            </tr>
          </thead>
          <tbody>
            {filtered.length === 0 ? (
              <tr>
                <td colSpan={9} className="p-8 text-center text-[#707a8a]">
                  Không tìm thấy lịch sử đặt lệnh nào.
                </td>
              </tr>
            ) : (
              filtered.map((item) => {
                const isExpanded = expandedOrderId === item.orderId;
                return (
                  <React.Fragment key={item.orderId}>
                    <tr
                      onClick={() => toggleExpand(item.orderId)}
                      className="border-b border-[#2b3139] hover:bg-[#2b3139] cursor-pointer transition-colors tabular-nums"
                    >
                      <td className="p-2.5 text-center">
                        {isExpanded ? (
                          <ChevronDown className="w-4 h-4 text-[#fcd535]" />
                        ) : (
                          <ChevronRight className="w-4 h-4 text-[#707a8a]" />
                        )}
                      </td>
                      <td className="p-2.5 font-mono font-bold text-white">{item.orderId}</td>
                      <td className="p-2.5 text-[#707a8a] text-[11px]">{item.time}</td>
                      <td className="p-2.5 font-bold text-white">{item.contractCode}</td>
                      <td className="p-2.5 font-bold">
                        <span className={item.side === 'BUY' ? 'text-[#0ecb81]' : 'text-[#f6465d]'}>
                          {item.side}
                        </span>
                      </td>
                      <td className="p-2.5 font-semibold text-[#fcd535]">{item.orderType}</td>
                      <td className="p-2.5 text-right font-mono font-bold text-white">
                        {item.price.toFixed(1)}
                      </td>
                      <td className="p-2.5 text-right font-mono text-white">{item.quantity}</td>
                      <td className="p-2.5 text-center">{getStatusBadge(item.status)}</td>
                    </tr>

                    {/* Timeline Audit Detail Row */}
                    {isExpanded && (
                      <tr className="bg-[#0b0e11] border-b border-[#2b3139]">
                        <td colSpan={9} className="p-4 pl-12 space-y-2">
                          <div className="text-xs font-bold text-[#fcd535] flex items-center mb-2">
                            <Clock className="w-3.5 h-3.5 mr-1" /> Audit Trail Lịch Sử Lệnh: {item.orderId}
                          </div>
                          <div className="space-y-1.5 border-l-2 border-[#2b3139] pl-3">
                            {item.timeline.map((tl, idx) => (
                              <div key={idx} className="flex items-center space-x-3 text-[11px]">
                                <span className="font-mono text-[#707a8a]">{tl.time}</span>
                                <span className="px-1.5 py-0.5 rounded bg-[#2b3139] font-bold text-white">
                                  {tl.status}
                                </span>
                                <span className="text-[#eaecef]">{tl.note}</span>
                              </div>
                            ))}
                          </div>
                        </td>
                      </tr>
                    )}
                  </React.Fragment>
                );
              })
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
