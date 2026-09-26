'use client';

import React from 'react';
import { ExecutionRecord } from '@/types/report';
import { Activity } from 'lucide-react';

interface TradeHistoryTableProps {
  executions: ExecutionRecord[];
}

export default function TradeHistoryTable({ executions }: TradeHistoryTableProps) {
  const totalVolume = executions.reduce((sum, item) => sum + item.matchQty, 0);
  const totalFees = executions.reduce(
    (sum, item) => sum + item.mxvFeeVND + item.brokerFeeVND,
    0
  );

  return (
    <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl space-y-4">
      <div className="flex flex-col md:flex-row justify-between items-start md:items-center gap-3 border-b border-[#2b3139] pb-3">
        <div className="flex items-center space-x-2">
          <Activity className="w-5 h-5 text-[#fcd535]" />
          <h2 className="text-sm font-bold text-white uppercase tracking-wider">
            Lịch Sử Khớp Lệnh (Trade Execution Fills - HDSD 3.5.4)
          </h2>
        </div>

        {/* Aggregate Stats */}
        <div className="flex items-center space-x-4 text-xs">
          <div>
            <span className="text-[#707a8a] block">Tổng Khối Lượng Khớp:</span>
            <span className="font-mono font-bold text-white text-sm">{totalVolume} Lô</span>
          </div>
          <div>
            <span className="text-[#707a8a] block">Tổng Phí Phát Sinh:</span>
            <span className="font-mono font-bold text-[#fcd535] text-sm">
              {totalFees.toLocaleString()} VND
            </span>
          </div>
        </div>
      </div>

      <div className="overflow-x-auto">
        <table className="w-full text-left text-xs border-collapse">
          <thead>
            <tr className="bg-[#0b0e11] text-[#707a8a] border-b border-[#2b3139]">
              <th className="p-2.5">MÃ KHỚP</th>
              <th className="p-2.5">MÃ LỆNH</th>
              <th className="p-2.5">THỜI GIAN (MS)</th>
              <th className="p-2.5">HỢP ĐỒNG</th>
              <th className="p-2.5">CHIỀU</th>
              <th className="p-2.5 text-right">GIÁ KHỚP</th>
              <th className="p-2.5 text-right">KL KHỚP</th>
              <th className="p-2.5 text-right">PHÍ MXV (VND)</th>
              <th className="p-2.5 text-right">PHÍ TVKD (VND)</th>
              <th className="p-2.5 text-right">GIÁ TRỊ (USD)</th>
            </tr>
          </thead>
          <tbody>
            {executions.length === 0 ? (
              <tr>
                <td colSpan={10} className="p-8 text-center text-[#707a8a]">
                  Chưa có lượt khớp lệnh nào trong khoảng thời gian chọn.
                </td>
              </tr>
            ) : (
              executions.map((item) => (
                <tr
                  key={item.executionId}
                  className="border-b border-[#2b3139] hover:bg-[#2b3139] transition-colors tabular-nums"
                >
                  <td className="p-2.5 font-mono font-bold text-white">{item.executionId}</td>
                  <td className="p-2.5 font-mono text-[#707a8a]">{item.orderId}</td>
                  <td className="p-2.5 text-[#707a8a] text-[11px] font-mono">{item.matchTime}</td>
                  <td className="p-2.5 font-bold text-white">{item.contractCode}</td>
                  <td className="p-2.5 font-bold">
                    <span className={item.side === 'BUY' ? 'text-[#0ecb81]' : 'text-[#f6465d]'}>
                      {item.side}
                    </span>
                  </td>
                  <td className="p-2.5 text-right font-mono font-bold text-white">
                    {item.matchPrice.toFixed(1)}
                  </td>
                  <td className="p-2.5 text-right font-mono text-white">{item.matchQty}</td>
                  <td className="p-2.5 text-right font-mono text-[#707a8a]">
                    {item.mxvFeeVND.toLocaleString()}
                  </td>
                  <td className="p-2.5 text-right font-mono text-[#707a8a]">
                    {item.brokerFeeVND.toLocaleString()}
                  </td>
                  <td className="p-2.5 text-right font-mono font-bold text-white">
                    ${item.netValueUSD.toLocaleString()}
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
