'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { ArrowLeft, KeyRound, CheckCircle, ShieldCheck } from 'lucide-react';

export default function ForgotPasswordPage() {
  const router = useRouter();
  const [step, setStep] = useState<1 | 2 | 3>(1);
  const [accountNo, setAccountNo] = useState('');
  const [identityNo, setIdentityNo] = useState('');
  const [otp, setOtp] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [loading, setLoading] = useState(false);

  const handleStep1 = (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setTimeout(() => {
      setLoading(false);
      setStep(2);
    }, 800);
  };

  const handleStep2 = (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setTimeout(() => {
      setLoading(false);
      setStep(3);
    }, 800);
  };

  const handleStep3 = (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setTimeout(() => {
      setLoading(false);
      router.push('/login');
    }, 1000);
  };

  return (
    <div className="login-container">
      <div className="login-card">
        <div className="mb-4">
          <Link href="/login" className="inline-flex items-center text-xs text-[#929aa5] hover:text-[#fcd535]">
            <ArrowLeft className="w-4 h-4 mr-1" /> Quay lại Đăng nhập
          </Link>
        </div>

        <div className="login-header">
          <div className="login-logo-box">
            <KeyRound className="w-8 h-8 text-[#fcd535]" />
          </div>
          <h1 className="login-title">Quên Mật Khẩu</h1>
          <p className="login-subtitle">Khôi phục mật khẩu tài khoản giao dịch FCom</p>
        </div>

        {/* Wizard Step Indicator */}
        <div className="flex justify-between items-center mb-6 text-xs border-b border-[#2b3139] pb-3">
          <span className={step >= 1 ? 'text-[#fcd535] font-bold' : 'text-[#707a8a]'}>1. Xác thực TK</span>
          <span className="text-[#707a8a]">&gt;</span>
          <span className={step >= 2 ? 'text-[#fcd535] font-bold' : 'text-[#707a8a]'}>2. Nhập OTP</span>
          <span className="text-[#707a8a]">&gt;</span>
          <span className={step >= 3 ? 'text-[#fcd535] font-bold' : 'text-[#707a8a]'}>3. Đặt MK Mới</span>
        </div>

        {step === 1 && (
          <form onSubmit={handleStep1} className="login-form">
            <div className="form-group">
              <label className="form-label">Số Tài Khoản Chứng Khoán / GDCK</label>
              <input
                type="text"
                value={accountNo}
                onChange={(e) => setAccountNo(e.target.value)}
                placeholder="Ví dụ: 045C000123"
                required
                className="form-input"
              />
            </div>

            <div className="form-group">
              <label className="form-label">Số CMND / CCCD / Hộ Chiếu</label>
              <input
                type="text"
                value={identityNo}
                onChange={(e) => setIdentityNo(e.target.value)}
                placeholder="Nhập 12 số CCCD cá nhân"
                required
                className="form-input"
              />
            </div>

            <button type="submit" disabled={loading} className="submit-btn">
              {loading ? 'Đang gửi thông tin...' : 'Tiếp Theo (Gửi Mã OTP)'}
            </button>
          </form>
        )}

        {step === 2 && (
          <form onSubmit={handleStep2} className="login-form">
            <p className="text-xs text-[#929aa5] mb-3">
              Mã xác thực OTP 6 chữ số đã được gửi tới SĐT đăng ký <strong>***456</strong>
            </p>
            <div className="form-group">
              <label className="form-label">Mã Xác Thực OTP</label>
              <input
                type="text"
                maxLength={6}
                value={otp}
                onChange={(e) => setOtp(e.target.value)}
                placeholder="6 chữ số OTP"
                required
                className="form-input text-center tracking-widest text-base font-mono"
              />
            </div>

            <button type="submit" disabled={loading} className="submit-btn">
              {loading ? 'Đang xác thực...' : 'Xác Nhận Mã OTP'}
            </button>
          </form>
        )}

        {step === 3 && (
          <form onSubmit={handleStep3} className="login-form">
            <div className="form-group">
              <label className="form-label">Mật Khẩu Đăng Nhập Mới</label>
              <input
                type="password"
                value={newPassword}
                onChange={(e) => setNewPassword(e.target.value)}
                placeholder="Tối thiểu 8 ký tự"
                required
                className="form-input"
              />
            </div>

            <button type="submit" disabled={loading} className="submit-btn">
              {loading ? 'Đang cập nhật...' : 'Hoàn Tất Khôi Phục'}
            </button>
          </form>
        )}
      </div>
    </div>
  );
}
