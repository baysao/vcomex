'use client';

import React, { useState } from 'react';
import { LinkedBankAccount, FundBalanceSummary, FundTransferRequest } from '@/types/fund';
import { Building2, AlertCircle, ArrowRight, ShieldCheck, CheckCircle2, Lock } from 'lucide-react';

interface BankTransferFormProps {
  balance: FundBalanceSummary;
  bankAccounts: LinkedBankAccount[];
  /**
   * 07-18 (UAT-004): thông báo khi không tải được tài khoản ngân hàng.
   * KHÔNG để trống âm thầm — dropdown rỗng mà không có lý do khiến người dùng tưởng
   * họ không có tài khoản ngân hàng nào, trong khi thật ra là lỗi mạng/API.
   */
  bankAccountsError?: string;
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

const bannerStyle = (accent: string, bg: string): React.CSSProperties => ({
  marginBottom: 16, padding: 12, background: bg,
  border: `1px solid ${accent}`, borderRadius: 'var(--radius-md, 6px)',
  color: accent, fontSize: 12,
  display: 'flex', alignItems: 'center', gap: 8,
});

export default function BankTransferForm({
  balance,
  bankAccounts,
  bankAccountsError,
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
      setErrorMsg('Số tiền rút tối thiểu là 50.000 VND.');
      return;
    }
    if (amount > maxWithdrawable) {
      setErrorMsg(
        `Số tiền rút vượt quá hạn mức khả dụng (${maxWithdrawable.toLocaleString('vi-VN')} VND).`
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
      `Đã khởi tạo lệnh rút ${amount.toLocaleString('vi-VN')} VND về tài khoản ${selectedBank?.bankName} (${selectedBank?.accountNo}) thành công!`
    );
    setShowOtpStep(false);
    setAmountStr('');
    setPin('');
    setOtp('');
  };

  return (
    <div style={cardStyle}>
      <div style={{
        display: 'flex', alignItems: 'center', gap: 8,
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
        paddingBottom: 12, marginBottom: 16,
      }}>
        <Building2 style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
        <h2 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
          Rút Tiền Ra Ngân Hàng Liên Kết (HDSD 3.3.1)
        </h2>
      </div>

      {successMsg && (
        <div style={bannerStyle('var(--trading-up, #0ecb81)', 'var(--trading-up-bg, rgba(14,203,129,0.12))')}>
          <CheckCircle2 style={{ width: 16, height: 16, flexShrink: 0 }} />
          <span>{successMsg}</span>
        </div>
      )}

      {errorMsg && (
        <div style={bannerStyle('var(--trading-down, #f6465d)', 'var(--trading-down-bg, rgba(246,70,93,0.12))')}>
          <AlertCircle style={{ width: 16, height: 16, flexShrink: 0 }} />
          <span>{errorMsg}</span>
        </div>
      )}

      {/* Available Balance Summary */}
      <div style={{
        display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, padding: 12,
        background: 'var(--canvas-dark, #0b0e11)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-md, 6px)', marginBottom: 20, fontSize: 12,
      }}>
        <div>
          <span style={{ color: 'var(--text-muted, #707a8a)', display: 'block' }}>Tiền mặt TVKD khả dụng:</span>
          <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--trading-up, #0ecb81)', fontSize: 14 }}>
            {balance.usableCashTVKDVND.toLocaleString('vi-VN')} VND
          </span>
        </div>
        <div>
          <span style={{ color: 'var(--text-muted, #707a8a)', display: 'block' }}>Hạn mức rút còn lại hôm nay:</span>
          <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--primary, #fcd535)', fontSize: 14 }}>
            {(balance.dailyLimitVND - balance.dailyWithdrawnVND).toLocaleString('vi-VN')} VND
          </span>
        </div>
      </div>

      {!showOtpStep ? (
        <form onSubmit={handleNextStep} style={{ display: 'flex', flexDirection: 'column', gap: 16, fontSize: 12 }}>
          {/* Sub-account selector */}
          <div>
            <label style={fieldLabel}>Tiểu Khoản Nguồn</label>
            <input
              type="text"
              readOnly
              value={balance.subAccountNo}
              style={{ ...textInput, fontFamily: 'var(--font-mono)', fontWeight: 700 }}
            />
          </div>

          {/* Bank selector */}
          <div>
            <label style={fieldLabel}>Ngân Hàng Nhận Thụ Hưởng</label>
            {/* 07-18: phân biệt 3 trạng thái — lỗi tải / không có tài khoản / có dữ liệu.
                Gộp cả hai vào "không có" là khiến người dùng đi tìm vấn đề ở chỗ
                không có vấn đề. */}
            {bankAccountsError && (
              <div
                role="alert"
                style={{
                  padding: '8px 12px', marginBottom: 8, borderRadius: 'var(--radius-sm, 4px)',
                  background: 'rgba(239, 68, 68, 0.12)',
                  border: '1px solid rgba(239, 68, 68, 0.4)',
                  color: 'var(--trading-down, #ef4444)', fontSize: 12,
                }}
              >
                Không tải được tài khoản ngân hàng: {bankAccountsError}
              </div>
            )}
            {!bankAccountsError && bankAccounts.length === 0 && (
              <div
                style={{
                  padding: '8px 12px', marginBottom: 8, borderRadius: 'var(--radius-sm, 4px)',
                  background: 'var(--canvas-dark, #0b0e11)',
                  border: '1px solid var(--hairline-on-dark, #2b3139)',
                  color: 'var(--text-muted, #707a8a)', fontSize: 12,
                }}
              >
                Khách hàng chưa đăng ký tài khoản ngân hàng nào.
              </div>
            )}
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              {bankAccounts.map((bank) => {
                const active = selectedBankId === bank.bankId;
                return (
                  <div
                    key={bank.bankId}
                    onClick={() => setSelectedBankId(bank.bankId)}
                    style={{
                      padding: 12, borderRadius: 'var(--radius-md, 6px)',
                      display: 'flex', alignItems: 'center', justifyContent: 'space-between',
                      cursor: 'pointer',
                      border: active
                        ? '1px solid var(--primary, #fcd535)'
                        : '1px solid var(--hairline-on-dark, #2b3139)',
                      background: active
                        ? 'rgba(252,213,53,0.08)'
                        : 'var(--canvas-dark, #0b0e11)',
                    }}
                  >
                    <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                      <Building2 style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
                      <div>
                        <div style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>
                          {bank.bankName} ({bank.bankCode})
                        </div>
                        <div style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>
                          STK: <span style={{ fontFamily: 'var(--font-mono)', color: 'var(--text-on-dark, #ffffff)' }}>{bank.accountNo}</span> | CTK: {bank.accountName}
                        </div>
                      </div>
                    </div>
                    {bank.isDefault && (
                      <span style={{
                        fontSize: 10, background: 'var(--surface-elevated-dark, #2b3139)',
                        padding: '2px 8px', borderRadius: 'var(--radius-sm, 4px)',
                        color: 'var(--primary, #fcd535)', fontWeight: 600,
                      }}>
                        Mặc định
                      </span>
                    )}
                  </div>
                );
              })}
            </div>
          </div>

          {/* Amount input & Quick percentage buttons */}
          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 4 }}>
              <label style={{ ...fieldLabel, marginBottom: 0 }}>Số Tiền Rút (VND)</label>
              <span className="tabular-nums" style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>
                Tối đa: {maxWithdrawable.toLocaleString('vi-VN')} VND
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
                { label: 'Tối đa', pct: 1.0 },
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

          {/* Fee & Calculation */}
          <div style={{
            padding: 12, background: 'var(--canvas-dark, #0b0e11)',
            border: '1px solid var(--hairline-on-dark, #2b3139)',
            borderRadius: 'var(--radius-md, 6px)',
            display: 'flex', flexDirection: 'column', gap: 6, fontSize: 12,
          }}>
            <div style={{ display: 'flex', justifyContent: 'space-between' }}>
              <span style={{ color: 'var(--text-muted, #707a8a)' }}>Phí giao dịch ngân hàng:</span>
              <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', color: 'var(--text-on-dark, #ffffff)' }}>{feeVND.toLocaleString('vi-VN')} VND</span>
            </div>
            <div style={{
              display: 'flex', justifyContent: 'space-between',
              paddingTop: 4, borderTop: '1px solid var(--hairline-on-dark, #2b3139)',
            }}>
              <span style={{ color: 'var(--text-on-dark, #ffffff)', fontWeight: 700 }}>Số tiền thực nhận vào tài khoản NH:</span>
              <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--primary, #fcd535)', fontSize: 14 }}>
                {netReceived.toLocaleString('vi-VN')} VND
              </span>
            </div>
          </div>

          <button
            type="submit"
            style={{
              width: '100%', background: 'var(--primary, #fcd535)',
              color: 'var(--on-primary, #181a20)', fontWeight: 700,
              padding: '10px 0', borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
              display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 4,
            }}
          >
            <span>Tiếp Tục Xác Thực</span>
            <ArrowRight style={{ width: 16, height: 16 }} />
          </button>
        </form>
      ) : (
        /* OTP & Security PIN Verification Step */
        <form onSubmit={handleConfirmSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 16, fontSize: 12 }}>
          <div style={{
            padding: 12, background: 'rgba(252,213,53,0.08)',
            border: '1px solid var(--primary, #fcd535)',
            borderRadius: 'var(--radius-md, 6px)',
            display: 'flex', flexDirection: 'column', gap: 4, fontSize: 12,
          }}>
            <div style={{ fontWeight: 700, color: 'var(--primary, #fcd535)', display: 'flex', alignItems: 'center' }}>
              <ShieldCheck style={{ width: 16, height: 16, marginRight: 4 }} /> Xác Thực Giao Dịch Rút Tiền
            </div>
            <div style={{ color: 'var(--text-on-dark, #ffffff)' }}>
              Số tiền rút:{' '}
              <strong className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', color: 'var(--primary, #fcd535)' }}>{amount.toLocaleString('vi-VN')} VND</strong>
            </div>
            <div style={{ color: 'var(--text-muted, #707a8a)' }}>
              Thụ hưởng: {selectedBank?.bankName} - {selectedBank?.accountNo} ({selectedBank?.accountName})
            </div>
          </div>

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

          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 4 }}>
              <label style={{ ...fieldLabel, marginBottom: 0, display: 'flex', alignItems: 'center' }}>
                <ShieldCheck style={{ width: 14, height: 14, marginRight: 4, color: 'var(--trading-up, #0ecb81)' }} /> Mã Xác Thực OTP (SMS/TOTP)
              </label>
              <button type="button" style={{ background: 'transparent', border: 'none', fontSize: 10, color: 'var(--primary, #fcd535)', cursor: 'pointer' }}>
                Gửi lại mã OTP
              </button>
            </div>
            <input
              type="text"
              maxLength={6}
              value={otp}
              onChange={(e) => setOtp(e.target.value.replace(/\D/g, ''))}
              placeholder="000000"
              className="tabular-nums"
              style={{ ...textInput, fontFamily: 'var(--font-mono)', textAlign: 'center', letterSpacing: 4, fontSize: 16, fontWeight: 700 }}
            />
          </div>

          <div style={{ display: 'flex', gap: 12, paddingTop: 8 }}>
            <button
              type="button"
              onClick={() => setShowOtpStep(false)}
              style={{
                width: '33%', background: 'var(--surface-elevated-dark, #2b3139)',
                color: 'var(--text-on-dark, #ffffff)', fontWeight: 500,
                padding: '10px 0', borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
              }}
            >
              Quay lại
            </button>
            <button
              type="submit"
              style={{
                flex: 1, background: 'var(--primary, #fcd535)',
                color: 'var(--on-primary, #181a20)', fontWeight: 700,
                padding: '10px 0', borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
              }}
            >
              Xác Nhận Rút Tiền
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
