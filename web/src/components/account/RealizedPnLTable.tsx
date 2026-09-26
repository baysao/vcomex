'use client';

import React from 'react';
import { RealizedPnLEntry } from '@/types/report';
import { TrendingUp, DollarSign } from 'lucide-react';

interface RealizedPnLTableProps {
  pnls: RealizedPnLEntry[];
}

export default function RealizedPnLTable({ pnls }: RealizedPnLTableProps) {
  const totalNetPnLVND = pnls.reduce((sum, item) => sum + item.netPnLVND, 0);
  const totalGrossPnLUSD = pnls.reduce((sum, item) => sum + item.grossPnLUSD, 0);
  const totalFeesVND = pnls.reduce((sum, item) => sum + item.totalFeeVND, 0);

  return (
    <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl space-y-4">
      <div className="flex flex-col md:flex-row justify-between items-start md:items-center gap-3 border-b border-[#2b3139] pb-3">
        <div className="flex items-center space-x-2">
          <TrendingUp className="w-5 h-5 text-[#fcd535]" />
          <h2 className="text-sm font-bold text-white uppercase tracking-wider">
            Báo Cáo Lãi / Lỗ Đã Thực Hiện (Realized PnL Report - HDSD 3.5.5)
          </h2>
        </div>

        {/* Total Summary */}
        <div className="flex items-center space-x-4 text-xs">
          <div>
            <span className="text-[#707a8a] block">Tổng Lãi/Lỗ Thô:</span>
            <span
              className={`font-mono font-bold text-sm ${
                totalGrossPnLUSD >= 0 ? 'text-[#0ecb81]' : 'text-[#f6465d]'
              }`}
            >
              {totalGrossPnLUSD >= 0 ? '+' : ''}${totalGrossPnLUSD.toLocaleString()} USD
            </span>
          </div>
          <div>
            <span className="text-[#707a8a] block">Lãi / Lỗ Ròng (Net PnL):</span>
            <span
              className={`font-mono font-bold text-sm ${
                totalNetPnLVND >= 0 ? 'text-[#0ecb81]' : 'text-[#f6465d]'
              }`}
            >
              {totalNetPnLVND >= 0 ? '+' : ''}
              {totalNetPnLVND.toLocaleString()} VND
            </span>
          </div>
        </div>
      </div>

      <div className="overflow-x-auto">
        <table className="w-full text-left text-xs border-collapse">
          <thead>
            <tr className="bg-[#0b0e11] text-[#707a8a] border-b border-[#2b3139]">
              <th className="p-2.5">MÃ HỢP ĐỒNG</th>
              <th className="p-2.5 text-right">KL ĐÃ ĐÓNG</th>
              <th className="p-2.5 text-right">GIÁ MỞ TB</th>
              <th className="p-2.5 text-right">GIÁ ĐÓNG TB</th>
              <th className="p-2.5 text-right">LÃI / LỖ THÔ (USD)</th>
              <th className="p-2.5 text-right">LÃI / LỖ THÔ (VND)</th>
              <th className="p-2.5 text-right">TỔNG PHÍ &amp; THUẾ (VND)</th>
              <th className="p-2.5 text-right">LÃI / LỖ RÒNG (VND)</th>
            </tr>
          </thead>
          <tbody>
            {pnls.length === 0 ? (
              <tr>
                <td colSpan={8} className="p-8 text-center text-[#707a8a]">
                  Chưa có vị thế nào được đóng trong kỳ báo cáo.
                </td>
              </tr>
            ) : (
              pnls.map((item) => (
                <tr
                  key={item.contractCode}
                  className="border-b border-[#2b3139] hover:bg-[#2b3139] transition-colors tabular-nums"
                >
                  <td className="p-2.5 font-bold text-white">{item.contractCode}</td>
                  <td className="p-2.5 text-right font-mono text-white">{item.totalClosedQty} Lô</td>
                  <td className="p-2.5 text-right font-mono text-[#eaecef]">
                    {item.avgOpenPrice.toFixed(1)}
                  </td>
                  <td className="p-2.5 text-right font-mono text-[#eaecef]">
                    {item.avgClosePrice.toFixed(1)}
                  </td>
                  <td
                    className={`p-2.5 text-right font-mono font-bold ${
                      item.grossPnLUSD >= 0 ? 'text-[#0ecb81]' : 'text-[#f6465d]'
                    }`}
                  >
                    {item.grossPnLUSD >= 0 ? '+' : ''}${item.grossPnLUSD.toLocaleString()}
                  </td>
                  <td
                    className={`p-2.5 text-right font-mono font-bold ${
                      item.grossPnLVND >= 0 ? 'text-[#0ecb81]' : 'text-[#f6465d]'
                    }`}
                  >
                    {item.grossPnLVND >= 0 ? '+' : ''}
                    {item.grossPnLVND.toLocaleString()}
                  </td>
                  <td className="p-2.5 text-right font-mono text-[#707a8a]">
                    {item.totalFeeVND.toLocaleString()}
                  </td>
                  <td
                    className={`p-2.5 text-right font-mono font-bold text-sm ${
                      item.netPnLVND >= 0 ? 'text-[#0ecb81]' : 'text-[#f6465d]'
                    }`}
                  >
                    {item.netPnLVND >= 0 ? '+' : ''}
                    {item.netPnLVND.toLocaleString()}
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
