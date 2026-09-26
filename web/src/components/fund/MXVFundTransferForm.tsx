'use client';

import React, { useState } from 'react';
import { FundBalanceSummary, FundTransferRequest } from '@/types/fund';
import { ArrowDownUp, ShieldCheck, AlertCircle, CheckCircle2, Lock, ArrowRight } from 'lucide-react';

interface MXVFundTransferFormProps {
  balance: FundBalanceSummary;
  onSubmitTransfer: (req: Partial<FundTransferRequest>) => void;
}

export default function MXVFundTransferForm({
  balance,
  onSubmitTransfer,
}: MXVFundTransferFormProps) {
  const [activeTab, setActiveTab] = useState<'DEPOSIT' | 'WITHDRAW'>('DEPOSIT');
  const [amountStr, setAmountStr] = useState<string>('');
  const [pin, setPin] = useState<string>('');
  const [errorMsg, setErrorMsg] = useState<string>('');
  const [successMsg, setSuccessMsg] = useState<string>('');

  const isDeposit = activeTab === 'DEPOSIT';
  const maxAvailable = isDeposit ? balance.usableCashTVKDVND : balance.usableMarginMXVVND;

  const amount = parseInt(amountStr.replace(/\D/g, '')) || 0;

  const handleQuickPercent = (pct: number) => {
    const calculated = Math.floor((maxAvailable * pct) / 100);
    setAmountStr(calculated.toLocaleString('vi-VN'));
    setErrorMsg('');
  };

  const handleAmountChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const raw = e.target.value.replace(/\D/g, '');
    const val = parseInt(raw) || 0;
    setAmountStr(val ? val.toLocaleString('vi-VN') : '');
    setErrorMsg('');
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (amount < 100000) {
      setErrorMsg('Số tiền nộp/rút tối thiểu là 100,000 VND.');
      return;
    }
    if (amount > maxAvailable) {
      setErrorMsg(
        `Số tiền vượt quá số dư khả dụng (${maxAvailable.toLocaleString()} VND).`
      );
      return;
    }
    if (pin.length < 6) {
      setErrorMsg('Vui lòng nhập Mật khẩu Giao dịch PIN (6 chữ số).');
      return;
    }

    const type = isDeposit ? 'MXV_DEPOSIT' : 'MXV_WITHDRAW';
    onSubmitTransfer({
      subAccountNo: balance.subAccountNo,
      transferType: type,
      amountVND: amount,
      sourceAccount: isDeposit ? balance.subAccountNo : 'MXV_ACCOUNT',
      targetAccount: isDeposit ? 'MXV_ACCOUNT' : balance.subAccountNo,
      feeVND: 0, // MXV internal transfer is free
      note: isDeposit
        ? 'Nop ky quy Mo Vi the MXV'
        : 'Rut ky quy MXV ve Tieu khoan TVKD',
    });

    setSuccessMsg(
      isDeposit
        ? `Đã nộp ${amount.toLocaleString()} VND vào tài khoản giao dịch MXV thành công! Sức mua khả dụng đã tăng.`
        : `Đã rút ${amount.toLocaleString()} VND từ tài khoản MXV về Tiền mặt TVKD thành công!`
    );
    setAmountStr('');
    setPin('');
  };

  return (
    <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl max-w-xl mx-auto">
      <div className="flex items-center space-x-2 border-b border-[#2b3139] pb-3 mb-4">
        <ArrowDownUp className="w-5 h-5 text-[#fcd535]" />
        <h2 className="text-sm font-bold text-white uppercase tracking-wider">
          Nộp / Rút Tiền Ký Quỹ MXV (HDSD 3.3.2)
        </h2>
      </div>

      {/* Tabs */}
      <div className="grid grid-cols-2 gap-2 mb-4 p-1 bg-[#0b0e11] border border-[#2b3139] rounded">
        <button
          type="button"
          onClick={() => {
            setActiveTab('DEPOSIT');
            setErrorMsg('');
            setSuccessMsg('');
          }}
          className={`py-2 text-xs font-bold rounded transition-colors ${
            isDeposit
              ? 'bg-[#0ecb81] text-[#181a20]'
              : 'text-[#707a8a] hover:text-white'
          }`}
        >
          1. Nộp Tiền Sang MXV (Tăng Sức Mua)
        </button>
        <button
          type="button"
          onClick={() => {
            setActiveTab('WITHDRAW');
            setErrorMsg('');
            setSuccessMsg('');
          }}
          className={`py-2 text-xs font-bold rounded transition-colors ${
            !isDeposit
              ? 'bg-[#f6465d] text-white'
              : 'text-[#707a8a] hover:text-white'
          }`}
        >
          2. Rút Tiền Từ MXV (Về Tiền Mặt)
        </button>
      </div>

      {successMsg && (
        <div className="mb-4 p-3 bg-[rgba(14,203,129,0.1)] border border-[#0ecb81] rounded text-[#0ecb81] text-xs flex items-center space-x-2">
          <CheckCircle2 className="w-4 h-4 flex-shrink-0" />
          <span>{successMsg}</span>
        </div>
      )}

      {errorMsg && (
        <div className="mb-4 p-3 bg-[rgba(246,70,93,0.1)] border border-[#f6465d] rounded text-[#f6465d] text-xs flex items-center space-x-2">
          <AlertCircle className="w-4 h-4 flex-shrink-0" />
          <span>{errorMsg}</span>
        </div>
      )}

      {/* Balance Flow Visualizer */}
      <div className="p-3 bg-[#0b0e11] border border-[#2b3139] rounded mb-5 text-xs space-y-2">
        <div className="flex justify-between items-center">
          <div>
            <span className="text-[#707a8a] block">Tiền mặt TVKD khả dụng:</span>
            <span className="font-mono font-bold text-white text-sm">
              {balance.usableCashTVKDVND.toLocaleString()} VND
            </span>
          </div>
          <ArrowRight className="w-4 h-4 text-[#fcd535]" />
          <div className="text-right">
            <span className="text-[#707a8a] block">Ký quỹ MXV khả dụng:</span>
            <span className="font-mono font-bold text-[#0ecb81] text-sm">
              {balance.usableMarginMXVVND.toLocaleString()} VND
            </span>
          </div>
        </div>
      </div>

      <form onSubmit={handleSubmit} className="space-y-4 text-xs">
        <div>
          <div className="flex justify-between items-center mb-1">
            <label className="text-[#eaecef] font-medium">
              {isDeposit ? 'Số Tiền Nộp Sang MXV (VND)' : 'Số Tiền Rút Từ MXV (VND)'}
            </label>
            <span className="text-[11px] text-[#707a8a]">
              Tối đa: {maxAvailable.toLocaleString()} VND
            </span>
          </div>
          <input
            type="text"
            value={amountStr}
            onChange={handleAmountChange}
            placeholder="0 VND"
            className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white font-mono font-bold text-sm outline-none focus:border-[#fcd535]"
          />

          {/* Quick Pickers */}
          <div className="grid grid-cols-4 gap-2 mt-2">
            {[
              { label: '25%', pct: 0.25 },
              { label: '50%', pct: 0.5 },
              { label: '75%', pct: 0.75 },
              { label: '100%', pct: 1.0 },
            ].map((item) => (
              <button
                key={item.label}
                type="button"
                onClick={() => handleQuickPercent(item.pct)}
                className="py-1.5 bg-[#2b3139] hover:bg-[#363e47] text-white font-bold rounded text-[11px] transition-colors"
              >
                {item.label}
              </button>
            ))}
          </div>
        </div>

        {/* Transaction Security PIN */}
        <div>
          <label className="block text-[#eaecef] mb-1 font-medium flex items-center">
            <Lock className="w-3.5 h-3.5 mr-1 text-[#fcd535]" /> Mật Khẩu Giao Dịch (PIN 6 Số)
          </label>
          <input
            type="password"
            maxLength={6}
            value={pin}
            onChange={(e) => setPin(e.target.value.replace(/\D/g, ''))}
            placeholder="******"
            className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white font-mono text-center tracking-widest text-base font-bold outline-none focus:border-[#fcd535]"
          />
        </div>

        <button
          type="submit"
          className={`w-full font-bold py-2.5 rounded transition-colors text-xs flex items-center justify-center space-x-1 ${
            isDeposit
              ? 'bg-[#0ecb81] hover:bg-[#0baf6f] text-[#181a20]'
              : 'bg-[#f6465d] hover:bg-[#d9384d] text-white'
          }`}
        >
          <span>{isDeposit ? 'Xác Nhận Nộp Tiền Ký Quỹ MXV' : 'Xác Nhận Rút Tiền Về TVKD'}</span>
        </button>
      </form>
    </div>
  );
}
