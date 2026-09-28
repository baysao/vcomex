'use client';

import React, { useState } from 'react';
import { FundBalanceSummary, FundTransferRequest } from '@/types/fund';
import { RefreshCw, AlertCircle, CheckCircle2, Lock } from 'lucide-react';

interface InternalTransferFormProps {
  balance: FundBalanceSummary;
  subAccounts: string[];
  onSubmitTransfer: (req: Partial<FundTransferRequest>) => void;
}

const fieldLabel: React.CSSProperties = {
  display: 'block', color: 'var(--text-body, #eaecef)',
  marginBottom: 4, fontWeight: 500, fontSize: 12,
};

const textInput: React.CSSProperties = {
  width: '100%', padding: '8px 12px', fontSize: 13,
  color: 'var(--text-on-dark, #ffffff)',
  background: 'var(--canvas-dark, #0b0e11)',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-md, 6px)',
};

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
      setErrorMsg('Số tiền chuyển nội bộ tối thiểu là 50.000 VND.');
      return;
    }
    if (amount > balance.usableCashTVKDVND) {
      setErrorMsg(
        `Số tiền chuyển vượt quá số dư TVKD khả dụng (${balance.usableCashTVKDVND.toLocaleString('vi-VN')} VND).`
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
      `Đã chuyển ${amount.toLocaleString('vi-VN')} VND từ ${sourceSubAccount} sang ${targetSubAccount} thành công!`
    );
    setAmountStr('');
    setPin('');
  };

  return (
    <div style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-lg, 8px)', padding: 20,
      color: 'var(--text-on-dark, #ffffff)', maxWidth: 576, margin: '0 auto',
    }}>
      <div style={{
        display: 'flex', alignItems: 'center', gap: 8,
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
        paddingBottom: 12, marginBottom: 16,
      }}>
        <RefreshCw style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
        <h2 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
          Chuyển Tiền Nội Bộ Giữa Các Tiểu Khoản
        </h2>
      </div>

      {successMsg && (
        <div style={{
          marginBottom: 16, padding: 12,
          background: 'var(--trading-up-bg, rgba(14,203,129,0.12))',
          border: '1px solid var(--trading-up, #0ecb81)',
          borderRadius: 'var(--radius-md, 6px)',
          color: 'var(--trading-up, #0ecb81)', fontSize: 12,
          display: 'flex', alignItems: 'center', gap: 8,
        }}>
          <CheckCircle2 style={{ width: 16, height: 16, flexShrink: 0 }} />
          <span>{successMsg}</span>
        </div>
      )}

      {errorMsg && (
        <div style={{
          marginBottom: 16, padding: 12,
          background: 'var(--trading-down-bg, rgba(246,70,93,0.12))',
          border: '1px solid var(--trading-down, #f6465d)',
          borderRadius: 'var(--radius-md, 6px)',
          color: 'var(--trading-down, #f6465d)', fontSize: 12,
          display: 'flex', alignItems: 'center', gap: 8,
        }}>
          <AlertCircle style={{ width: 16, height: 16, flexShrink: 0 }} />
          <span>{errorMsg}</span>
        </div>
      )}

      <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 16, fontSize: 12 }}>
        {/* Source Sub-account */}
        <div>
          <label style={fieldLabel}>Tiểu Khoản Trích Tiền (Nguồn)</label>
          <select
            value={sourceSubAccount}
            onChange={(e) => setSourceSubAccount(e.target.value)}
            style={{ ...textInput, fontFamily: 'var(--font-mono)', fontWeight: 700 }}
          >
            {subAccounts.map((acc) => (
              <option key={acc} value={acc}>
                {acc} (Tiền mặt TVKD: {balance.usableCashTVKDVND.toLocaleString('vi-VN')} VND)
              </option>
            ))}
          </select>
        </div>

        {/* Target Sub-account */}
        <div>
          <label style={fieldLabel}>Tiểu Khoản Nhận Tiền (Đích)</label>
          <select
            value={targetSubAccount}
            onChange={(e) => setTargetSubAccount(e.target.value)}
            style={{ ...textInput, fontFamily: 'var(--font-mono)', fontWeight: 700 }}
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
          <label style={fieldLabel}>Số Tiền Chuyển Nội Bộ (VND)</label>
          <input
            type="text"
            value={amountStr}
            onChange={handleAmountChange}
            placeholder="0 VND"
            className="tabular-nums"
            style={{ ...textInput, fontFamily: 'var(--font-mono)', fontWeight: 700, fontSize: 14 }}
          />
        </div>

        {/* Note */}
        <div>
          <label style={fieldLabel}>Nội Dung Chuyển Tiền</label>
          <input
            type="text"
            value={note}
            onChange={(e) => setNote(e.target.value)}
            style={textInput}
          />
        </div>

        {/* Transaction Security PIN */}
        <div>
          <label style={{ ...fieldLabel, display: 'flex', alignItems: 'center' }}>
            <Lock style={{ width: 14, height: 14, marginRight: 4, color: 'var(--primary, #fcd535)' }} /> Mật Khẩu Giao Dịch (PIN 6 Số)
          </label>
          <input
            type="password"
            maxLength={6}
            value={pin}
            onChange={(e) => setPin(e.target.value.replace(/\D/g, ''))}
            placeholder="******"
            className="tabular-nums"
            style={{ ...textInput, fontFamily: 'var(--font-mono)', textAlign: 'center', letterSpacing: 4, fontSize: 16, fontWeight: 700 }}
          />
        </div>

        <button
          type="submit"
          style={{
            width: '100%', background: 'var(--primary, #fcd535)',
            color: 'var(--on-primary, #181a20)', fontWeight: 700,
            padding: '10px 0', borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
          }}
        >
          Xác Nhận Chuyển Tiền Nội Bộ
        </button>
      </form>
    </div>
  );
}
