'use client';

import React, { useState } from 'react';
import { Order, Contract } from '@/types/trading';
import { Edit3, AlertCircle, X, ChevronUp, ChevronDown } from 'lucide-react';

interface OrderModifyModalProps {
  order: Order;
  contract?: Contract;
  onClose: () => void;
  onConfirm: (orderId: string, newPrice: number, newQuantity: number) => void;
}

export default function OrderModifyModal({
  order,
  contract,
  onClose,
  onConfirm,
}: OrderModifyModalProps) {
  const tickSize = contract?.tickSize || 0.25;
  const initialMarginVND = contract?.initialMarginVND || 35000000;

  const [newPrice, setNewPrice] = useState<number>(order.price);
  const [newQuantity, setNewQuantity] = useState<number>(order.quantity);

  // Calculate IM Diff
  const currentIM = initialMarginVND * order.quantity;
  const newIM = initialMarginVND * newQuantity;
  const imDiff = newIM - currentIM;

  const handlePriceStep = (dir: 1 | -1) => {
    setNewPrice((prev) => +(prev + dir * tickSize).toFixed(2));
  };

  const handleQtyStep = (dir: 1 | -1) => {
    setNewQuantity((prev) => Math.max(1, prev + dir));
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onConfirm(order.orderId, newPrice, newQuantity);
    onClose();
  };

  return (
    <div className="modal-overlay">
      <div className="modal-card max-w-md w-full p-5 bg-[#1e2329] border border-[#2b3139] rounded-lg text-white shadow-2xl">
        <div className="flex items-center justify-between border-b border-[#2b3139] pb-3 mb-4">
          <div className="flex items-center space-x-2 text-[#fcd535]">
            <Edit3 className="w-5 h-5" />
            <h3 className="text-sm font-bold text-white">Sửa Lệnh Chờ (Order Amendment)</h3>
          </div>
          <button onClick={onClose} className="text-[#707a8a] hover:text-white">
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Order Details Header */}
        <div className="p-3 bg-[#0b0e11] border border-[#2b3139] rounded mb-4 text-xs space-y-1">
          <div className="flex justify-between">
            <span className="text-[#929aa5]">Mã Lệnh / Hợp Đồng:</span>
            <span className="font-bold text-white">{order.orderId} ({order.symbol})</span>
          </div>
          <div className="flex justify-between">
            <span className="text-[#929aa5]">Chiều &amp; Loại Lệnh:</span>
            <span className={order.side === 'BUY' ? 'text-[#0ecb81] font-bold' : 'text-[#f6465d] font-bold'}>
              {order.side} - {order.orderType}
            </span>
          </div>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4 text-xs">
          {/* Price Adjustment */}
          <div>
            <label className="block text-[#eaecef] mb-1 font-medium">Giá Đặt Mới (Price)</label>
            <div className="flex items-center space-x-1">
              <button
                type="button"
                onClick={() => handlePriceStep(-1)}
                className="px-3 py-2 bg-[#2b3139] hover:bg-[#363e47] text-white font-bold rounded"
              >
                -
              </button>
              <input
                type="number"
                step={tickSize}
                value={newPrice}
                onChange={(e) => setNewPrice(parseFloat(e.target.value) || 0)}
                className="flex-1 bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white font-mono text-center font-bold outline-none focus:border-[#fcd535]"
              />
              <button
                type="button"
                onClick={() => handlePriceStep(1)}
                className="px-3 py-2 bg-[#2b3139] hover:bg-[#363e47] text-white font-bold rounded"
              >
                +
              </button>
            </div>
            <div className="text-[10px] text-[#707a8a] mt-1">Giá cũ: {order.price} | Bước giá: {tickSize}</div>
          </div>

          {/* Quantity Adjustment */}
          <div>
            <label className="block text-[#eaecef] mb-1 font-medium">Khối Lượng Mới (Lot)</label>
            <div className="flex items-center space-x-1">
              <button
                type="button"
                onClick={() => handleQtyStep(-1)}
                className="px-3 py-2 bg-[#2b3139] hover:bg-[#363e47] text-white font-bold rounded"
              >
                -
              </button>
              <input
                type="number"
                min={1}
                value={newQuantity}
                onChange={(e) => setNewQuantity(parseInt(e.target.value) || 1)}
                className="flex-1 bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white font-mono text-center font-bold outline-none focus:border-[#fcd535]"
              />
              <button
                type="button"
                onClick={() => handleQtyStep(1)}
                className="px-3 py-2 bg-[#2b3139] hover:bg-[#363e47] text-white font-bold rounded"
              >
                +
              </button>
            </div>
            <div className="text-[10px] text-[#707a8a] mt-1">Khối lượng cũ: {order.quantity} lot</div>
          </div>

          {/* Margin impact notice */}
          {imDiff !== 0 && (
            <div className="p-3 bg-[rgba(252,213,53,0.1)] border border-[#fcd535] rounded text-[#fcd535] text-[11px] flex items-start space-x-2">
              <AlertCircle className="w-4 h-4 flex-shrink-0 mt-0.5" />
              <div>
                <span className="font-bold">Thay đổi ký quỹ yêu cầu:</span>{' '}
                {imDiff > 0 ? `+${imDiff.toLocaleString()} VND (Tăng ký quỹ)` : `${imDiff.toLocaleString()} VND (Giảm ký quỹ)`}
              </div>
            </div>
          )}

          <div className="flex space-x-3 pt-2">
            <button
              type="button"
              onClick={onClose}
              className="w-1/3 bg-[#2b3139] hover:bg-[#363e47] text-white font-medium py-2 rounded transition-colors"
            >
              Hủy bỏ
            </button>
            <button
              type="submit"
              className="flex-1 bg-[#fcd535] hover:bg-[#f0b90b] text-[#181a20] font-bold py-2 rounded transition-colors"
            >
              Xác Nhận Sửa Lệnh
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
