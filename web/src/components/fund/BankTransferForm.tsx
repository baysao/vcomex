'use client';

import React, { useState } from 'react';
import { LinkedBankAccount, FundBalanceSummary, FundTransferRequest } from '@/types/fund';
import { Building2, AlertCircle, ArrowRight, ShieldCheck, CheckCircle2, Lock } from 'lucide-react';

interface BankTransferFormProps {
  balance: FundBalanceSummary;
  bankAccounts: LinkedBankAccount[];
  onSubmitTransfer: (req: Partial<FundTransferRequest>) => void;
}

export default function BankTransferForm({
  balance,
  bankAccounts,
  onSubmitTransfer,
}: BankTransferFormProps) {
  const [selectedBankId, setSelectedBankId] = useState<string>(
    bankAccounts.find((b) => b.isDefault)?.bankId || bankAccounts[0]?.bankId || ''
  );
  const [amountStr, setAmountStr] = useState<string>('');
  const [note, setNote] = useState<string>('Rut tien ve tai khoan ngan hang');
  const [pin, setPin] = useState<string>('');
  const [otp, setOtp] = useState<string>('');
  const [showOtpStep, setShowOtpStep] = useState<boolean>(false);
  const [errorMsg, setErrorMsg] = useState<string>('');
  const [successMsg, setSuccessMsg] = useState<string>('');

  const selectedBank = bankAccounts.find((b) => b.bankId === selectedBankId);
  const maxWithdrawable = Math.min(
    balance.usableCashTVKDVND,
    balance.dailyLimitVND - balance.dailyWithdrawnVND
  );

  const amount = parseInt(amountStr.replace(/\D/g, '')) || 0;
  const feeVND = amount > 0 ? 11000 : 0; // 11,000 VND standard transfer fee
  const netReceived = Math.max(0, amount - feeVND);

  const handleQuickPercent = (pct: number) => {
    const calculated = Math.floor((maxWithdrawable * pct) / 100);
    setAmountStr(calculated.toLocaleString('vi-VN'));
    setErrorMsg('');
  };

  const handleAmountChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const raw = e.target.value.replace(/\D/g, '');
    const val = parseInt(raw) || 0;
    setAmountStr(val ? val.toLocaleString('vi-VN') : '');
    setErrorMsg('');
  };

  const handleNextStep = (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedBank) {
      setErrorMsg('Vui lòng chọn ngân hàng thụ hưởng.');
      return;
    }
    if (amount < 50000) {
      setErrorMsg('Số tiền rút tối thiểu là 50,000 VND.');
      return;
    }
    if (amount > maxWithdrawable) {
      setErrorMsg(
        `Số tiền rút vượt quá hạn mức khả dụng (${maxWithdrawable.toLocaleString()} VND).`
      );
      return;
    }
    setErrorMsg('');
    setShowOtpStep(true);
  };

  const handleConfirmSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (pin.length < 6) {
      setErrorMsg('Vui lòng nhập Mật khẩu Giao dịch PIN (6 chữ số).');
      return;
    }
    if (otp.length < 6) {
      setErrorMsg('Vui lòng nhập mã OTP xác thực (6 chữ số).');
      return;
    }

    onSubmitTransfer({
      subAccountNo: balance.subAccountNo,
      transferType: 'BANK_WITHDRAW',
      amountVND: amount,
      sourceAccount: balance.subAccountNo,
      targetAccount: selectedBank?.accountNo,
      targetBankCode: selectedBank?.bankCode,
      targetBankName: selectedBank?.bankName,
      feeVND,
      note,
    });

    setSuccessMsg(
      `Đã khởi tạo lệnh rút ${amount.toLocaleString()} VND về tài khoản ${selectedBank?.bankName} (${selectedBank?.accountNo}) thành công!`
    );
    setShowOtpStep(false);
    setAmountStr('');
    setPin('');
    setOtp('');
  };

  return (
    <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl max-w-xl mx-auto">
      <div className="flex items-center space-x-2 border-b border-[#2b3139] pb-3 mb-4">
        <Building2 className="w-5 h-5 text-[#fcd535]" />
        <h2 className="text-sm font-bold text-white uppercase tracking-wider">
          Rút Tiền Ra Ngân Hàng Liên Kết (HDSD 3.3.1)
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

      {/* Available Balance Summary */}
      <div className="grid grid-cols-2 gap-3 p-3 bg-[#0b0e11] border border-[#2b3139] rounded mb-5 text-xs">
        <div>
          <span className="text-[#707a8a] block">Tiền mặt TVKD khả dụng:</span>
          <span className="font-mono font-bold text-[#0ecb81] text-sm">
            {balance.usableCashTVKDVND.toLocaleString()} VND
          </span>
        </div>
        <div>
          <span className="text-[#707a8a] block">Hạn mức rút còn lại hôm nay:</span>
          <span className="font-mono font-bold text-[#fcd535] text-sm">
            {(balance.dailyLimitVND - balance.dailyWithdrawnVND).toLocaleString()} VND
          </span>
        </div>
      </div>

      {!showOtpStep ? (
        <form onSubmit={handleNextStep} className="space-y-4 text-xs">
          {/* Sub-account selector */}
          <div>
            <label className="block text-[#eaecef] mb-1 font-medium">Tiểu Khoản Nguồn</label>
            <input
              type="text"
              readOnly
              value={balance.subAccountNo}
              className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white font-mono font-bold outline-none"
            />
          </div>

          {/* Bank selector */}
          <div>
            <label className="block text-[#eaecef] mb-1 font-medium">Ngân Hàng Nhận Thụ Hưởng</label>
            <div className="space-y-2">
              {bankAccounts.map((bank) => (
                <label
                  key={bank.bankId}
                  onClick={() => setSelectedBankId(bank.bankId)}
                  className={`p-3 border rounded flex items-center justify-between cursor-pointer transition-colors ${
                    selectedBankId === bank.bankId
                      ? 'border-[#fcd535] bg-[rgba(252,213,53,0.08)]'
                      : 'border-[#2b3139] bg-[#0b0e11] hover:border-[#707a8a]'
                  }`}
                >
                  <div className="flex items-center space-x-3">
                    <Building2 className="w-5 h-5 text-[#fcd535]" />
                    <div>
                      <div className="font-bold text-white">
                        {bank.bankName} ({bank.bankCode})
                      </div>
                      <div className="text-[11px] text-[#707a8a]">
                        STK: <span className="font-mono text-white">{bank.accountNo}</span> | CTK: {bank.accountName}
                      </div>
                    </div>
                  </div>
                  {bank.isDefault && (
                    <span className="text-[10px] bg-[#2b3139] px-2 py-0.5 rounded text-[#fcd535] font-semibold">
                      Mặc định
                    </span>
                  )}
                </label>
              ))}
            </div>
          </div>

          {/* Amount input & Quick percentage buttons */}
          <div>
            <div className="flex justify-between items-center mb-1">
              <label className="text-[#eaecef] font-medium">Số Tiền Rút (VND)</label>
              <span className="text-[11px] text-[#707a8a]">
                Tối đa: {maxWithdrawable.toLocaleString()} VND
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
                { label: 'Tối đa', pct: 1.0 },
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

          {/* Fee & Calculation */}
          <div className="p-3 bg-[#0b0e11] border border-[#2b3139] rounded space-y-1.5 text-xs">
            <div className="flex justify-between">
              <span className="text-[#707a8a]">Phí giao dịch ngân hàng:</span>
              <span className="font-mono text-white">{feeVND.toLocaleString()} VND</span>
            </div>
            <div className="flex justify-between pt-1 border-t border-[#2b3139]">
              <span className="text-white font-bold">Số tiền thực nhận vào tài khoản NH:</span>
              <span className="font-mono font-bold text-[#fcd535] text-sm">
                {netReceived.toLocaleString()} VND
              </span>
            </div>
          </div>

          <button
            type="submit"
            className="w-full bg-[#fcd535] hover:bg-[#f0b90b] text-[#181a20] font-bold py-2.5 rounded transition-colors text-xs flex items-center justify-center space-x-1"
          >
            <span>Tiếp Tục Xác Thực</span>
            <ArrowRight className="w-4 h-4" />
          </button>
        </form>
      ) : (
        /* OTP & Security PIN Verification Step */
        <form onSubmit={handleConfirmSubmit} className="space-y-4 text-xs">
          <div className="p-3 bg-[rgba(252,213,53,0.08)] border border-[#fcd535] rounded text-xs space-y-1">
            <div className="font-bold text-[#fcd535] flex items-center">
              <ShieldCheck className="w-4 h-4 mr-1" /> Xác Thực Giao Dịch Rút Tiền
            </div>
            <div className="text-white">
              Số tiền rút: <strong className="font-mono text-[#fcd535]">{amount.toLocaleString()} VND</strong>
            </div>
            <div className="text-[#707a8a]">
              Thụ hưởng: {selectedBank?.bankName} - {selectedBank?.accountNo} ({selectedBank?.accountName})
            </div>
          </div>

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

          <div>
            <div className="flex justify-between items-center mb-1">
              <label className="text-[#eaecef] font-medium flex items-center">
                <ShieldCheck className="w-3.5 h-3.5 mr-1 text-[#0ecb81]" /> Mã Xác Thực OTP (SMS/TOTP)
              </label>
              <button type="button" className="text-[10px] text-[#fcd535] hover:underline">
                Gửi lại mã OTP
              </button>
            </div>
            <input
              type="text"
              maxLength={6}
              value={otp}
              onChange={(e) => setOtp(e.target.value.replace(/\D/g, ''))}
              placeholder="000000"
              className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white font-mono text-center tracking-widest text-base font-bold outline-none focus:border-[#fcd535]"
            />
          </div>

          <div className="flex space-x-3 pt-2">
            <button
              type="button"
              onClick={() => setShowOtpStep(false)}
              className="w-1/3 bg-[#2b3139] hover:bg-[#363e47] text-white font-medium py-2.5 rounded transition-colors"
            >
              Quay lại
            </button>
            <button
              type="submit"
              className="flex-1 bg-[#fcd535] hover:bg-[#f0b90b] text-[#181a20] font-bold py-2.5 rounded transition-colors"
            >
              Xác Nhận Rút Tiền
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
