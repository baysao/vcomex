'use client';

import React, { useState } from 'react';
import { Position } from '@/types/trading';
import { Target, X, TrendingUp, TrendingDown, DollarSign } from 'lucide-react';

interface PositionTPSLModalProps {
  position: Position;
  onClose: () => void;
  onConfirm: (positionId: string, tpPrice?: number, slPrice?: number) => void;
}

const USD_TO_VND = 25400;

export default function PositionTPSLModal({
  position,
  onClose,
  onConfirm,
}: PositionTPSLModalProps) {
  const [tpPrice, setTpPrice] = useState<string>(
    position.takeProfitPrice ? String(position.takeProfitPrice) : ''
  );
  const [slPrice, setSlPrice] = useState<string>(
    position.stopLossPrice ? String(position.stopLossPrice) : ''
  );

  const tpNum = parseFloat(tpPrice) || 0;
  const slNum = parseFloat(slPrice) || 0;

  // Expected TP PnL
  let expectedTPUSD = 0;
  if (tpNum > 0) {
    const diff = position.side === 'LONG' ? tpNum - position.avgCostPrice : position.avgCostPrice - tpNum;
    expectedTPUSD = +(diff * position.multiplier * position.quantity).toFixed(2);
  }

  // Expected SL PnL
  let expectedSLUSD = 0;
  if (slNum > 0) {
    const diff = position.side === 'LONG' ? slNum - position.avgCostPrice : position.avgCostPrice - slNum;
    expectedSLUSD = +(diff * position.multiplier * position.quantity).toFixed(2);
  }

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onConfirm(position.positionId, tpNum || undefined, slNum || undefined);
    onClose();
  };

  return (
    <div className="modal-overlay">
      <div className="modal-card max-w-md w-full p-5 bg-[#1e2329] border border-[#2b3139] rounded-lg text-white shadow-2xl">
        <div className="flex items-center justify-between border-b border-[#2b3139] pb-3 mb-4">
          <div className="flex items-center space-x-2 text-[#fcd535]">
            <Target className="w-5 h-5" />
            <h3 className="text-sm font-bold text-white">Gắn Lệnh Chốt Lời (TP) &amp; Cắt Lỗ (SL)</h3>
          </div>
          <button onClick={onClose} className="text-[#707a8a] hover:text-white">
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Position Summary */}
        <div className="p-3 bg-[#0b0e11] border border-[#2b3139] rounded mb-4 text-xs space-y-1">
          <div className="flex justify-between">
            <span className="text-[#929aa5]">Hợp Đồng / Hướng:</span>
            <span className="font-bold text-white">
              {position.symbol} (
              <span className={position.side === 'LONG' ? 'text-[#0ecb81]' : 'text-[#f6465d]'}>
                {position.side} {position.quantity} lot
              </span>
              )
            </span>
          </div>
          <div className="flex justify-between">
            <span className="text-[#929aa5]">Giá Vốn Trung Bình:</span>
            <span className="font-mono font-bold text-white">{position.avgCostPrice}</span>
          </div>
          <div className="flex justify-between">
            <span className="text-[#929aa5]">Giá Thị Trường Hiện Tại:</span>
            <span className="font-mono font-bold text-[#fcd535]">{position.marketPrice}</span>
          </div>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4 text-xs">
          {/* Take Profit (TP) */}
          <div>
            <div className="flex justify-between items-center mb-1">
              <label className="text-[#0ecb81] font-bold flex items-center">
                <TrendingUp className="w-4 h-4 mr-1" /> Giá Chốt Lời (Take Profit - TP)
              </label>
              {expectedTPUSD !== 0 && (
                <span className="text-[#0ecb81] font-mono font-bold">
                  +${expectedTPUSD.toLocaleString()} (+{Math.round(expectedTPUSD * USD_TO_VND).toLocaleString()} VND)
                </span>
              )}
            </div>
            <input
              type="number"
              step="any"
              value={tpPrice}
              onChange={(e) => setTpPrice(e.target.value)}
              placeholder="Nhập giá chốt lời mong muốn"
              className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white font-mono font-bold outline-none focus:border-[#0ecb81]"
            />
          </div>

          {/* Stop Loss (SL) */}
          <div>
            <div className="flex justify-between items-center mb-1">
              <label className="text-[#f6465d] font-bold flex items-center">
                <TrendingDown className="w-4 h-4 mr-1" /> Giá Cắt Lỗ (Stop Loss - SL)
              </label>
              {expectedSLUSD !== 0 && (
                <span className="text-[#f6465d] font-mono font-bold">
                  ${expectedSLUSD.toLocaleString()} ({Math.round(expectedSLUSD * USD_TO_VND).toLocaleString()} VND)
                </span>
              )}
            </div>
            <input
              type="number"
              step="any"
              value={slPrice}
              onChange={(e) => setSlPrice(e.target.value)}
              placeholder="Nhập giá cắt lỗ kích hoạt"
              className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white font-mono font-bold outline-none focus:border-[#f6465d]"
            />
          </div>

          <div className="flex space-x-3 pt-2">
            <button
              type="button"
              onClick={onClose}
              className="w-1/3 bg-[#2b3139] hover:bg-[#363e47] text-white font-medium py-2 rounded transition-colors"
            >
              Bỏ qua
            </button>
            <button
              type="submit"
              className="flex-1 bg-[#fcd535] hover:bg-[#f0b90b] text-[#181a20] font-bold py-2 rounded transition-colors"
            >
              Lưu Cài Đặt TP/SL
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
