'use client';

import React, { useState } from 'react';
import { FundBalanceSummary, FundTransferRequest } from '@/types/fund';
import { RefreshCw, AlertCircle, CheckCircle2, Lock } from 'lucide-react';

interface InternalTransferFormProps {
  balance: FundBalanceSummary;
  subAccounts: string[];
  onSubmitTransfer: (req: Partial<FundTransferRequest>) => void;
}

export default function InternalTransferForm({
  balance,
  subAccounts,
  onSubmitTransfer,
}: InternalTransferFormProps) {
  const [sourceSubAccount, setSourceSubAccount] = useState<string>(balance.subAccountNo);
  const [targetSubAccount, setTargetSubAccount] = useState<string>(
    subAccounts.find((acc) => acc !== balance.subAccountNo) || ''
  );
  const [amountStr, setAmountStr] = useState<string>('');
  const [note, setNote] = useState<string>('Chuyen tien noi bo tieu khoan');
  const [pin, setPin] = useState<string>('');
  const [errorMsg, setErrorMsg] = useState<string>('');
  const [successMsg, setSuccessMsg] = useState<string>('');

  const amount = parseInt(amountStr.replace(/\D/g, '')) || 0;

  const handleAmountChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const raw = e.target.value.replace(/\D/g, '');
    const val = parseInt(raw) || 0;
    setAmountStr(val ? val.toLocaleString('vi-VN') : '');
    setErrorMsg('');
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!targetSubAccount) {
      setErrorMsg('Vui lòng chọn tiểu khoản nhận tiền.');
      return;
    }
    if (sourceSubAccount === targetSubAccount) {
      setErrorMsg('Tiểu khoản nguồn và tiểu khoản đích không được trùng nhau.');
      return;
    }
    if (amount < 50000) {
      setErrorMsg('Số tiền chuyển nội bộ tối thiểu là 50,000 VND.');
      return;
    }
    if (amount > balance.usableCashTVKDVND) {
      setErrorMsg(
        `Số tiền chuyển vượt quá số dư TVKD khả dụng (${balance.usableCashTVKDVND.toLocaleString()} VND).`
      );
      return;
    }
    if (pin.length < 6) {
      setErrorMsg('Vui lòng nhập Mật khẩu Giao dịch PIN (6 chữ số).');
      return;
    }

    onSubmitTransfer({
      subAccountNo: sourceSubAccount,
      transferType: 'INTERNAL',
      amountVND: amount,
      sourceAccount: sourceSubAccount,
      targetAccount: targetSubAccount,
      feeVND: 0,
      note,
    });

    setSuccessMsg(
      `Đã chuyển ${amount.toLocaleString()} VND từ ${sourceSubAccount} sang ${targetSubAccount} thành công!`
    );
    setAmountStr('');
    setPin('');
  };

  return (
    <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl max-w-xl mx-auto">
      <div className="flex items-center space-x-2 border-b border-[#2b3139] pb-3 mb-4">
        <RefreshCw className="w-5 h-5 text-[#fcd535]" />
        <h2 className="text-sm font-bold text-white uppercase tracking-wider">
          Chuyển Tiền Nội Bộ Giữa Các Tiểu Khoản
        </h2>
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

      <form onSubmit={handleSubmit} className="space-y-4 text-xs">
        {/* Source Sub-account */}
        <div>
          <label className="block text-[#eaecef] mb-1 font-medium">Tiểu Khoản Trích Tiền (Nguồn)</label>
          <select
            value={sourceSubAccount}
            onChange={(e) => setSourceSubAccount(e.target.value)}
            className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white font-mono font-bold outline-none focus:border-[#fcd535]"
          >
            {subAccounts.map((acc) => (
              <option key={acc} value={acc}>
                {acc} (Tiền mặt TVKD: {balance.usableCashTVKDVND.toLocaleString()} VND)
              </option>
            ))}
          </select>
        </div>

        {/* Target Sub-account */}
        <div>
          <label className="block text-[#eaecef] mb-1 font-medium">Tiểu Khoản Nhận Tiền (Đích)</label>
          <select
            value={targetSubAccount}
            onChange={(e) => setTargetSubAccount(e.target.value)}
            className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white font-mono font-bold outline-none focus:border-[#fcd535]"
          >
            {subAccounts
              .filter((acc) => acc !== sourceSubAccount)
              .map((acc) => (
                <option key={acc} value={acc}>
                  {acc}
                </option>
              ))}
          </select>
        </div>

        {/* Amount */}
        <div>
          <label className="block text-[#eaecef] mb-1 font-medium">Số Tiền Chuyển Nội Bộ (VND)</label>
          <input
            type="text"
            value={amountStr}
            onChange={handleAmountChange}
            placeholder="0 VND"
            className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white font-mono font-bold text-sm outline-none focus:border-[#fcd535]"
          />
        </div>

        {/* Note */}
        <div>
          <label className="block text-[#eaecef] mb-1 font-medium">Nội Dung Chuyển Tiền</label>
          <input
            type="text"
            value={note}
            onChange={(e) => setNote(e.target.value)}
            className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white outline-none focus:border-[#fcd535]"
          />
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
          className="w-full bg-[#fcd535] hover:bg-[#f0b90b] text-[#181a20] font-bold py-2.5 rounded transition-colors text-xs"
        >
          Xác Nhận Chuyển Tiền Nội Bộ
        </button>
      </form>
    </div>
  );
}
