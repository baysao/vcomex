'use client';

import React from 'react';
import { ClosedPosition } from '@/types/trading';

interface ClosedPositionsTabProps {
  closedPositions: ClosedPosition[];
}

export default function ClosedPositionsTab({ closedPositions }: ClosedPositionsTabProps) {
  const totalNetRealizedVND = closedPositions.reduce(
    (acc, pos) => acc + (pos.realizedPnLVND - pos.taxVND),
    0
  );

  return (
    <div className="w-full text-xs">
      {/* Header Summary */}
      <div className="p-3 bg-[#0b0e11] border-b border-[#2b3139] flex justify-between items-center text-xs">
        <span className="text-[#929aa5]">
          Tổng Vị Thế Đã Tất Toán Trong Ngày: <strong className="text-white">{closedPositions.length}</strong>
        </span>
        <div className="space-x-4">
          <span className="text-[#929aa5]">
            Tổng Lãi/Lỗ Thực Hiện Ròng (Net Realized PnL):{' '}
            <strong
              className={`font-mono text-sm ${
                totalNetRealizedVND >= 0 ? 'text-[#0ecb81]' : 'text-[#f6465d]'
              }`}
            >
              {totalNetRealizedVND >= 0 ? '+' : ''}
              {totalNetRealizedVND.toLocaleString()} VND
            </strong>
          </span>
        </div>
      </div>

      {/* Closed Positions Table */}
      <div className="overflow-x-auto">
        <table className="w-full text-left border-collapse">
          <thead>
            <tr className="bg-[#181a20] text-[#707a8a] border-b border-[#2b3139] text-[11px]">
              <th className="p-2">MÃ HĐ</th>
              <th className="p-2">CHIỀU</th>
              <th className="p-2 text-right">SL ĐÓNG</th>
              <th className="p-2 text-right">GIÁ MỞ TB</th>
              <th className="p-2 text-right">GIÁ ĐÓNG TB</th>
              <th className="p-2 text-right">PHÍ USD</th>
              <th className="p-2 text-right">THUẾ VND</th>
              <th className="p-2 text-right">LÃI/LỖ THỰC HIỆN</th>
              <th className="p-2 text-center">THỜI GIAN ĐÓNG</th>
            </tr>
          </thead>
          <tbody>
            {closedPositions.length === 0 ? (
              <tr>
                <td colSpan={9} className="p-8 text-center text-[#707a8a]">
                  Chưa có vị thế đóng trong phiên giao dịch hôm nay.
                </td>
              </tr>
            ) : (
              closedPositions.map((pos) => (
                <tr
                  key={pos.closedId}
                  className="border-b border-[#2b3139] hover:bg-[#2b3139] transition-colors tabular-nums"
                >
                  <td className="p-2 font-bold text-white">{pos.symbol}</td>
                  <td className="p-2">
                    <span
                      className={`font-bold ${
                        pos.side === 'LONG' ? 'text-[#0ecb81]' : 'text-[#f6465d]'
                      }`}
                    >
                      {pos.side}
                    </span>
                  </td>
                  <td className="p-2 text-right font-bold">{pos.quantity}</td>
                  <td className="p-2 text-right text-[#eaecef]">{pos.avgOpenPrice}</td>
                  <td className="p-2 text-right text-[#fcd535]">{pos.avgClosePrice}</td>
                  <td className="p-2 text-right text-[#929aa5]">${pos.feeUSD}</td>
                  <td className="p-2 text-right text-[#929aa5]">{pos.taxVND.toLocaleString()}</td>
                  <td
                    className={`p-2 text-right font-bold ${
                      pos.realizedPnLVND >= 0 ? 'text-[#0ecb81]' : 'text-[#f6465d]'
                    }`}
                  >
                    {pos.realizedPnLVND >= 0 ? '+' : ''}
                    {pos.realizedPnLVND.toLocaleString()} VND (${pos.realizedPnLUSD})
                  </td>
                  <td className="p-2 text-center text-[#707a8a] text-[11px]">
                    {pos.closeTime}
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
