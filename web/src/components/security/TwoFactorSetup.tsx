'use client';

import React, { useState } from 'react';
import { ShieldCheck, Smartphone, Key, CheckCircle2, QrCode } from 'lucide-react';
import { useAuth } from '@/context/AuthContext';

export default function TwoFactorSetup() {
  const { user } = useAuth();
  const [method, setMethod] = useState<'TOTP' | 'SMS'>(user?.twoFactorMethod === 'SMS' ? 'SMS' : 'TOTP');
  const [enabled, setEnabled] = useState(user?.twoFactorEnabled ?? true);
  const [otpCode, setOtpCode] = useState('');
  const [successMsg, setSuccessMsg] = useState('');

  const handleSave = (e: React.FormEvent) => {
    e.preventDefault();
    setSuccessMsg('Đã cập nhật phương thức xác thực 2 yếu tố thành công!');
    setTimeout(() => setSuccessMsg(''), 3000);
  };

  return (
    <div className="p-5 bg-[#1e2329] border border-[#2b3139] rounded-lg text-white">
      <div className="flex items-center space-x-3 mb-4 text-[#fcd535] border-b border-[#2b3139] pb-3">
        <ShieldCheck className="w-6 h-6" />
        <h3 className="text-sm font-bold text-white">Xác Thực 2 Yếu Tố (2FA - Two-Factor Authentication)</h3>
      </div>

      <p className="text-xs text-[#929aa5] mb-5 leading-relaxed">
        Bảo vệ tài khoản giao dịch khỏi truy cập trái phép. Mỗi giao dịch hoặc đăng nhập trên thiết bị mới sẽ yêu cầu mã OTP thời gian thực.
      </p>

      {successMsg && (
        <div className="mb-4 p-3 bg-[rgba(14,203,129,0.15)] border border-[#0ecb81] text-[#0ecb81] text-xs rounded flex items-center space-x-2">
          <CheckCircle2 className="w-4 h-4 flex-shrink-0" />
          <span>{successMsg}</span>
        </div>
      )}

      <form onSubmit={handleSave} className="space-y-4 text-xs">
        <div className="grid grid-cols-2 gap-4">
          {/* Method 1: Google Authenticator */}
          <div
            onClick={() => setMethod('TOTP')}
            className={`p-4 border rounded cursor-pointer transition-all ${
              method === 'TOTP'
                ? 'border-[#fcd535] bg-[rgba(252,213,53,0.05)]'
                : 'border-[#2b3139] hover:border-[#707a8a] bg-[#0b0e11]'
            }`}
          >
            <div className="flex items-center space-x-3 mb-2">
              <Key className="w-5 h-5 text-[#fcd535]" />
              <span className="font-bold text-white">Google Authenticator (TOTP)</span>
            </div>
            <p className="text-[11px] text-[#707a8a]">
              Sinh mã 6 số ứng dụng Authenticator không phụ thuộc sóng di động.
            </p>
          </div>

          {/* Method 2: SMS OTP */}
          <div
            onClick={() => setMethod('SMS')}
            className={`p-4 border rounded cursor-pointer transition-all ${
              method === 'SMS'
                ? 'border-[#fcd535] bg-[rgba(252,213,53,0.05)]'
                : 'border-[#2b3139] hover:border-[#707a8a] bg-[#0b0e11]'
            }`}
          >
            <div className="flex items-center space-x-3 mb-2">
              <Smartphone className="w-5 h-5 text-[#2dbdb6]" />
              <span className="font-bold text-white">Tin Nhắn SMS OTP</span>
            </div>
            <p className="text-[11px] text-[#707a8a]">
              Nhận mã OTP qua tin nhắn SMS tới số di động đã đăng ký (***456).
            </p>
          </div>
        </div>

        {method === 'TOTP' && (
          <div className="p-4 bg-[#0b0e11] border border-[#2b3139] rounded space-y-3">
            <div className="flex items-center space-x-4">
              <div className="w-24 h-24 bg-white p-1 rounded flex items-center justify-center">
                <QrCode className="w-20 h-20 text-black" />
              </div>
              <div className="space-y-1">
                <div className="font-bold text-white">Mã Khóa Bí Mật (Secret Key):</div>
                <div className="font-mono text-[#fcd535] text-sm bg-[#1e2329] px-2 py-1 rounded inline-block">
                  FCOM-9981-2283-MXV
                </div>
                <p className="text-[10px] text-[#707a8a]">Quét mã QR trên bằng ứng dụng Google Authenticator hoặc Authy.</p>
              </div>
            </div>
          </div>
        )}

        <div className="pt-2 flex items-center justify-between">
          <label className="flex items-center space-x-2 cursor-pointer">
            <input
              type="checkbox"
              checked={enabled}
              onChange={(e) => setEnabled(e.target.checked)}
              className="accent-[#fcd535] w-4 h-4"
            />
            <span className="text-white font-medium">Bật bảo vệ 2FA cho tất cả các giao dịch tiền &amp; đăng nhập</span>
          </label>

          <button
            type="submit"
            className="bg-[#fcd535] hover:bg-[#f0b90b] text-[#181a20] font-bold px-5 py-2 rounded text-xs transition-colors"
          >
            Lưu Cấu Hình 2FA
          </button>
        </div>
      </form>
    </div>
  );
}
