'use client';

import React, { useState } from 'react';
import { Order } from '@/types/trading';
import { Trash2, AlertTriangle, X } from 'lucide-react';

interface BulkCancelModalProps {
  orders: Order[];
  onClose: () => void;
  onConfirm: (filter: 'ALL' | 'BUY' | 'SELL') => void;
}

export default function BulkCancelModal({
  orders,
  onClose,
  onConfirm,
}: BulkCancelModalProps) {
  const [filterOption, setFilterOption] = useState<'ALL' | 'BUY' | 'SELL'>('ALL');

  const workingOrders = orders.filter((o) => o.status === 'NEW' || o.status === 'PARTIALLY_FILLED');
  const buyCount = workingOrders.filter((o) => o.side === 'BUY').length;
  const sellCount = workingOrders.filter((o) => o.side === 'SELL').length;

  const targetCount =
    filterOption === 'ALL'
      ? workingOrders.length
      : filterOption === 'BUY'
      ? buyCount
      : sellCount;

  const handleExecute = () => {
    onConfirm(filterOption);
    onClose();
  };

  return (
    <div className="modal-overlay">
      <div className="modal-card max-w-md w-full p-5 bg-[#1e2329] border border-[#2b3139] rounded-lg text-white shadow-2xl">
        <div className="flex items-center justify-between border-b border-[#2b3139] pb-3 mb-4">
          <div className="flex items-center space-x-2 text-[#f6465d]">
            <Trash2 className="w-5 h-5" />
            <h3 className="text-sm font-bold text-white">Hủy Lệnh Hàng Loạt (Bulk Order Cancel)</h3>
          </div>
          <button onClick={onClose} className="text-[#707a8a] hover:text-white">
            <X className="w-4 h-4" />
          </button>
        </div>

        <p className="text-xs text-[#929aa5] mb-4">
          Vui lòng chọn điều kiện hủy tất cả các lệnh đang chờ khớp (Working Orders). Thao tác không thể hoàn tác.
        </p>

        <div className="space-y-2 mb-5 text-xs">
          <label
            onClick={() => setFilterOption('ALL')}
            className={`p-3 border rounded flex items-center justify-between cursor-pointer transition-colors ${
              filterOption === 'ALL'
                ? 'border-[#fcd535] bg-[rgba(252,213,53,0.08)]'
                : 'border-[#2b3139] bg-[#0b0e11] hover:border-[#707a8a]'
            }`}
          >
            <div>
              <div className="font-bold text-white">Hủy Tất Cả Lệnh Chờ (ALL)</div>
              <div className="text-[10px] text-[#707a8a]">Bao gồm cả lệnh Mua và lệnh Bán</div>
            </div>
            <span className="font-mono font-bold text-[#fcd535] text-sm">{workingOrders.length} lệnh</span>
          </label>

          <label
            onClick={() => setFilterOption('BUY')}
            className={`p-3 border rounded flex items-center justify-between cursor-pointer transition-colors ${
              filterOption === 'BUY'
                ? 'border-[#0ecb81] bg-[rgba(14,203,129,0.08)]'
                : 'border-[#2b3139] bg-[#0b0e11] hover:border-[#707a8a]'
            }`}
          >
            <div>
              <div className="font-bold text-[#0ecb81]">Chỉ Hủy Tất Cả Lệnh MUA (BUY)</div>
              <div className="text-[10px] text-[#707a8a]">Giữ lại toàn bộ lệnh Bán</div>
            </div>
            <span className="font-mono font-bold text-[#0ecb81] text-sm">{buyCount} lệnh</span>
          </label>

          <label
            onClick={() => setFilterOption('SELL')}
            className={`p-3 border rounded flex items-center justify-between cursor-pointer transition-colors ${
              filterOption === 'SELL'
                ? 'border-[#f6465d] bg-[rgba(246,70,93,0.08)]'
                : 'border-[#2b3139] bg-[#0b0e11] hover:border-[#707a8a]'
            }`}
          >
            <div>
              <div className="font-bold text-[#f6465d]">Chỉ Hủy Tất Cả Lệnh BÁN (SELL)</div>
              <div className="text-[10px] text-[#707a8a]">Giữ lại toàn bộ lệnh Mua</div>
            </div>
            <span className="font-mono font-bold text-[#f6465d] text-sm">{sellCount} lệnh</span>
          </label>
        </div>

        <div className="flex space-x-3">
          <button
            type="button"
            onClick={onClose}
            className="w-1/3 bg-[#2b3139] hover:bg-[#363e47] text-white font-medium py-2 rounded text-xs transition-colors"
          >
            Đóng
          </button>
          <button
            type="button"
            disabled={targetCount === 0}
            onClick={handleExecute}
            className="flex-1 bg-[#f6465d] hover:bg-[#d9384d] text-white font-bold py-2 rounded text-xs transition-colors disabled:opacity-50"
          >
            Xác Nhận Hủy ({targetCount} Lệnh)
          </button>
        </div>
      </div>
    </div>
  );
}
