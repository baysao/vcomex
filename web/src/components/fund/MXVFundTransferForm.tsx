'use client';

import React, { useState } from 'react';
import { FundBalanceSummary, FundTransferRequest } from '@/types/fund';
import { ArrowDownUp, ShieldCheck, AlertCircle, CheckCircle2, Lock, ArrowRight } from 'lucide-react';

interface MXVFundTransferFormProps {
  balance: FundBalanceSummary;
  onSubmitTransfer: (req: Partial<FundTransferRequest>) => void;
}

const cardStyle: React.CSSProperties = {
  background: 'var(--surface-card-dark, #1e2329)',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-lg, 8px)', padding: 20,
  color: 'var(--text-on-dark, #ffffff)', maxWidth: 576, margin: '0 auto',
};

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
      setErrorMsg('Số tiền nộp/rút tối thiểu là 100.000 VND.');
      return;
    }
    if (amount > maxAvailable) {
      setErrorMsg(
        `Số tiền vượt quá số dư khả dụng (${maxAvailable.toLocaleString('vi-VN')} VND).`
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
        ? `Đã nộp ${amount.toLocaleString('vi-VN')} VND vào tài khoản giao dịch MXV thành công! Sức mua khả dụng đã tăng.`
        : `Đã rút ${amount.toLocaleString('vi-VN')} VND từ tài khoản MXV về Tiền mặt TVKD thành công!`
    );
    setAmountStr('');
    setPin('');
  };

  const tabStyle = (active: boolean, activeBg: string): React.CSSProperties => ({
    padding: '8px 0', fontSize: 12, fontWeight: 700,
    borderRadius: 'var(--radius-md, 6px)',
    background: active ? activeBg : 'transparent',
    color: active ? 'var(--on-primary, #181a20)' : 'var(--text-muted, #707a8a)',
    cursor: 'pointer', border: 'none', flex: 1,
  });

  return (
    <div style={cardStyle}>
      <div style={{
        display: 'flex', alignItems: 'center', gap: 8,
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
        paddingBottom: 12, marginBottom: 16,
      }}>
        <ArrowDownUp style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
        <h2 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
          Nộp / Rút Tiền Ký Quỹ MXV (HDSD 3.3.2)
        </h2>
      </div>

      {/* Tabs */}
      <div style={{
        display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 8, marginBottom: 16,
        padding: 4, background: 'var(--canvas-dark, #0b0e11)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-md, 6px)',
      }}>
        <button
          type="button"
          onClick={() => {
            setActiveTab('DEPOSIT');
            setErrorMsg('');
            setSuccessMsg('');
          }}
          style={tabStyle(isDeposit, 'var(--trading-up, #0ecb81)')}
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
          style={{
            ...tabStyle(!isDeposit, 'var(--trading-down, #f6465d)'),
            color: !isDeposit ? '#ffffff' : 'var(--text-muted, #707a8a)',
          }}
        >
          2. Rút Tiền Từ MXV (Về Tiền Mặt)
        </button>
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

      {/* Balance Flow Visualizer */}
      <div style={{
        padding: 12, background: 'var(--canvas-dark, #0b0e11)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-md, 6px)', marginBottom: 20, fontSize: 12,
        display: 'flex', flexDirection: 'column', gap: 8,
      }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <div>
            <span style={{ color: 'var(--text-muted, #707a8a)', display: 'block' }}>Tiền mặt TVKD khả dụng:</span>
            <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontSize: 14 }}>
              {balance.usableCashTVKDVND.toLocaleString('vi-VN')} VND
            </span>
          </div>
          <ArrowRight style={{ width: 16, height: 16, color: 'var(--primary, #fcd535)' }} />
          <div style={{ textAlign: 'right' }}>
            <span style={{ color: 'var(--text-muted, #707a8a)', display: 'block' }}>Ký quỹ MXV khả dụng:</span>
            <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--trading-up, #0ecb81)', fontSize: 14 }}>
              {balance.usableMarginMXVVND.toLocaleString('vi-VN')} VND
            </span>
          </div>
        </div>
      </div>

      <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 16, fontSize: 12 }}>
        <div>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 4 }}>
            <label style={{ ...fieldLabel, marginBottom: 0 }}>
              {isDeposit ? 'Số Tiền Nộp Sang MXV (VND)' : 'Số Tiền Rút Từ MXV (VND)'}
            </label>
            <span className="tabular-nums" style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>
              Tối đa: {maxAvailable.toLocaleString('vi-VN')} VND
            </span>
          </div>
          <input
            type="text"
            value={amountStr}
            onChange={handleAmountChange}
            placeholder="0 VND"
            className="tabular-nums"
            style={{ ...textInput, fontFamily: 'var(--font-mono)', fontWeight: 700, fontSize: 14 }}
          />

          {/* Quick Pickers */}
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 8, marginTop: 8 }}>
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
                style={{
                  padding: '6px 0', background: 'var(--surface-elevated-dark, #2b3139)',
                  color: 'var(--text-on-dark, #ffffff)', fontWeight: 700,
                  borderRadius: 'var(--radius-sm, 4px)', fontSize: 11,
                }}
              >
                {item.label}
              </button>
            ))}
          </div>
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
            width: '100%', fontWeight: 700, padding: '10px 0',
            borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
            display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 4,
            background: isDeposit ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)',
            color: isDeposit ? 'var(--on-primary, #181a20)' : '#ffffff',
          }}
        >
          <span>{isDeposit ? 'Xác Nhận Nộp Tiền Ký Quỹ MXV' : 'Xác Nhận Rút Tiền Về TVKD'}</span>
        </button>
      </form>
    </div>
  );
}
