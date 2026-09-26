'use client';

import React, { useState } from 'react';
import { FileCheck, ShieldCheck, CheckCircle2, Lock, AlertCircle } from 'lucide-react';

export interface UnconfirmedOrder {
  orderId: string;
  orderTime: string;
  contractCode: string;
  side: 'BUY' | 'SELL';
  price: number;
  quantity: number;
  matchPrice: number;
  matchQty: number;
  status: 'FILLED' | 'PARTIAL';
}

interface OnlineConfirmationModalProps {
  unconfirmedOrders: UnconfirmedOrder[];
  onConfirmAll: (pin: string, otp: string) => void;
}

export default function OnlineConfirmationModal({
  unconfirmedOrders,
  onConfirmAll,
}: OnlineConfirmationModalProps) {
  const [orders, setOrders] = useState<UnconfirmedOrder[]>(unconfirmedOrders);
  const [pin, setPin] = useState<string>('');
  const [otp, setOtp] = useState<string>('');
  const [showOtp, setShowOtp] = useState<boolean>(false);
  const [errorMsg, setErrorMsg] = useState<string>('');
  const [successMsg, setSuccessMsg] = useState<string>('');

  const handleStartSigning = () => {
    if (orders.length === 0) {
      setErrorMsg('Không có phiếu lệnh nào cần ký xác nhận.');
      return;
    }
    setErrorMsg('');
    setShowOtp(true);
  };

  const handleConfirmSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (pin.length < 6) {
      setErrorMsg('Vui lòng nhập Mật khẩu Giao dịch PIN (6 chữ số).');
      return;
    }
    if (otp.length < 6) {
      setErrorMsg('Vui lòng nhập mã OTP xác thực ký số (6 chữ số).');
      return;
    }

    onConfirmAll(pin, otp);
    setSuccessMsg(
      `Đã ký số xác nhận thành công toàn bộ ${orders.length} phiếu lệnh bằng Chứng thư / OTP!`
    );
    setOrders([]);
    setShowOtp(false);
    setPin('');
    setOtp('');
  };

  return (
    <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl space-y-4">
      <div className="flex items-center justify-between border-b border-[#2b3139] pb-3">
        <div className="flex items-center space-x-2">
          <FileCheck className="w-5 h-5 text-[#fcd535]" />
          <h2 className="text-sm font-bold text-white uppercase tracking-wider">
            Xác Nhận Lệnh Online / Ký Số Phiếu Giao Dịch (HDSD 3.4.1)
          </h2>
        </div>
        <span className="text-xs text-[#707a8a]">
          Cần xác nhận: <strong className="text-[#fcd535]">{orders.length}</strong> phiếu
        </span>
      </div>

      {successMsg && (
        <div className="p-3 bg-[rgba(14,203,129,0.1)] border border-[#0ecb81] rounded text-[#0ecb81] text-xs flex items-center space-x-2">
          <CheckCircle2 className="w-4 h-4 flex-shrink-0" />
          <span>{successMsg}</span>
        </div>
      )}

      {errorMsg && (
        <div className="p-3 bg-[rgba(246,70,93,0.1)] border border-[#f6465d] rounded text-[#f6465d] text-xs flex items-center space-x-2">
          <AlertCircle className="w-4 h-4 flex-shrink-0" />
          <span>{errorMsg}</span>
        </div>
      )}

      {/* Orders Table */}
      <div className="overflow-x-auto">
        <table className="w-full text-left text-xs border-collapse">
          <thead>
            <tr className="bg-[#0b0e11] text-[#707a8a] border-b border-[#2b3139]">
              <th className="p-2.5">MÃ LỆNH</th>
              <th className="p-2.5">THỜI GIAN ĐẶT</th>
              <th className="p-2.5">HỢP ĐỒNG</th>
              <th className="p-2.5">CHIỀU</th>
              <th className="p-2.5 text-right">GIÁ ĐẶT</th>
              <th className="p-2.5 text-right">KL KHỚP</th>
              <th className="p-2.5 text-right">GIÁ KHỚP TB</th>
              <th className="p-2.5 text-center">TRẠNG THÁI KÝ</th>
            </tr>
          </thead>
          <tbody>
            {orders.length === 0 ? (
              <tr>
                <td colSpan={8} className="p-8 text-center text-[#707a8a]">
                  Tất cả các phiếu lệnh giao dịch đã được ký xác nhận đầy đủ.
                </td>
              </tr>
            ) : (
              orders.map((ord) => (
                <tr
                  key={ord.orderId}
                  className="border-b border-[#2b3139] hover:bg-[#2b3139] transition-colors tabular-nums"
                >
                  <td className="p-2.5 font-mono font-bold text-white">{ord.orderId}</td>
                  <td className="p-2.5 text-[#707a8a] text-[11px]">{ord.orderTime}</td>
                  <td className="p-2.5 font-bold text-white">{ord.contractCode}</td>
                  <td className="p-2.5 font-bold">
                    <span className={ord.side === 'BUY' ? 'text-[#0ecb81]' : 'text-[#f6465d]'}>
                      {ord.side}
                    </span>
                  </td>
                  <td className="p-2.5 text-right font-mono text-white">{ord.price.toFixed(1)}</td>
                  <td className="p-2.5 text-right font-mono text-white">{ord.matchQty}</td>
                  <td className="p-2.5 text-right font-mono text-[#fcd535]">
                    {ord.matchPrice.toFixed(1)}
                  </td>
                  <td className="p-2.5 text-center">
                    <span className="px-2 py-0.5 rounded text-[10px] font-bold bg-[rgba(252,213,53,0.15)] text-[#fcd535]">
                      Chưa Ký
                    </span>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {/* Signing Action Form */}
      {orders.length > 0 && !showOtp && (
        <div className="flex justify-end pt-2 border-t border-[#2b3139]">
          <button
            type="button"
            onClick={handleStartSigning}
            className="px-5 py-2.5 bg-[#fcd535] hover:bg-[#f0b90b] text-[#181a20] font-bold text-xs rounded transition-colors flex items-center space-x-1"
          >
            <ShieldCheck className="w-4 h-4 mr-1" />
            <span>Ký Xác Nhận Hàng Loạt ({orders.length} Lệnh)</span>
          </button>
        </div>
      )}

      {showOtp && (
        <form onSubmit={handleConfirmSubmit} className="p-4 bg-[#0b0e11] border border-[#fcd535] rounded space-y-4 text-xs">
          <div className="font-bold text-[#fcd535] flex items-center">
            <ShieldCheck className="w-4 h-4 mr-1" /> Ký Số Điện Tử Xác Nhận {orders.length} Phiếu Lệnh
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className="block text-[#eaecef] mb-1 font-medium flex items-center">
                <Lock className="w-3.5 h-3.5 mr-1 text-[#fcd535]" /> Mật Khẩu PIN 6 Số
              </label>
              <input
                type="password"
                maxLength={6}
                value={pin}
                onChange={(e) => setPin(e.target.value.replace(/\D/g, ''))}
                placeholder="******"
                className="w-full bg-[#1e2329] border border-[#2b3139] rounded px-3 py-2 text-white font-mono text-center tracking-widest text-base font-bold outline-none focus:border-[#fcd535]"
              />
            </div>

            <div>
              <label className="block text-[#eaecef] mb-1 font-medium flex items-center">
                <ShieldCheck className="w-3.5 h-3.5 mr-1 text-[#0ecb81]" /> Mã OTP Xác Thực
              </label>
              <input
                type="text"
                maxLength={6}
                value={otp}
                onChange={(e) => setOtp(e.target.value.replace(/\D/g, ''))}
                placeholder="000000"
                className="w-full bg-[#1e2329] border border-[#2b3139] rounded px-3 py-2 text-white font-mono text-center tracking-widest text-base font-bold outline-none focus:border-[#fcd535]"
              />
            </div>
          </div>

          <div className="flex justify-end space-x-3 pt-2">
            <button
              type="button"
              onClick={() => setShowOtp(false)}
              className="px-4 py-2 bg-[#2b3139] hover:bg-[#363e47] text-white font-medium rounded transition-colors"
            >
              Hủy bỏ
            </button>
            <button
              type="submit"
              className="px-5 py-2 bg-[#0ecb81] hover:bg-[#0baf6f] text-[#181a20] font-bold rounded transition-colors"
            >
              Xác Nhận Ký Số
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
