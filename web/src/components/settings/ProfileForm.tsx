'use client';

import React, { useState } from 'react';
import { User, ShieldCheck, Mail, Phone, Lock, AlertCircle, CheckCircle2 } from 'lucide-react';

export default function ProfileForm() {
  const [fullName] = useState<string>('NGUYỄN VĂN A');
  const [identityCard] = useState<string>('001099012345');
  const [issueDate] = useState<string>('15/08/2021');
  const [phone, setPhone] = useState<string>('0912345678');
  const [email, setEmail] = useState<string>('nguyenvana@gmail.com');

  const [otp, setOtp] = useState<string>('');
  const [showOtp, setShowOtp] = useState<boolean>(false);
  const [successMsg, setSuccessMsg] = useState<string>('');

  const handleSendOtp = (e: React.FormEvent) => {
    e.preventDefault();
    setShowOtp(true);
  };

  const handleSaveProfile = (e: React.FormEvent) => {
    e.preventDefault();
    if (otp.length < 6) return;

    setSuccessMsg('Đã cập nhật thông tin liên hệ thành công!');
    setShowOtp(false);
    setOtp('');
  };

  return (
    <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl space-y-5">
      <div className="flex items-center justify-between border-b border-[#2b3139] pb-3">
        <div className="flex items-center space-x-2">
          <User className="w-5 h-5 text-[#fcd535]" />
          <h2 className="text-sm font-bold text-white uppercase tracking-wider">
            Hồ Sơ Cá Nhân &amp; Xác Thực KYC (HDSD 3.7.1)
          </h2>
        </div>
        <span className="px-2.5 py-1 rounded text-xs font-bold bg-[rgba(14,203,129,0.15)] text-[#0ecb81] flex items-center">
          <ShieldCheck className="w-3.5 h-3.5 mr-1" /> Đã Xác Thực KYC
        </span>
      </div>

      {successMsg && (
        <div className="p-3 bg-[rgba(14,203,129,0.1)] border border-[#0ecb81] rounded text-[#0ecb81] text-xs flex items-center space-x-2">
          <CheckCircle2 className="w-4 h-4 flex-shrink-0" />
          <span>{successMsg}</span>
        </div>
      )}

      {/* Readonly Identity Information */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4 p-4 bg-[#0b0e11] border border-[#2b3139] rounded text-xs">
        <div>
          <span className="text-[#707a8a] block mb-1">Họ và Tên Chủ Tài Khoản:</span>
          <span className="font-bold text-white text-sm">{fullName}</span>
        </div>
        <div>
          <span className="text-[#707a8a] block mb-1">Số CMND / CCCD:</span>
          <span className="font-mono font-bold text-[#fcd535] text-sm">{identityCard}</span>
        </div>
        <div>
          <span className="text-[#707a8a] block mb-1">Ngày Cấp Căn Cước:</span>
          <span className="font-mono text-white text-sm">{issueDate}</span>
        </div>
      </div>

      {/* Editable Contact Information Form */}
      <form onSubmit={!showOtp ? handleSendOtp : handleSaveProfile} className="space-y-4 text-xs">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label className="block text-[#eaecef] mb-1 font-medium flex items-center">
              <Phone className="w-3.5 h-3.5 mr-1 text-[#0ecb81]" /> Số Điện Thoại Đăng Ký OTP
            </label>
            <input
              type="text"
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white font-mono font-bold outline-none focus:border-[#fcd535]"
            />
          </div>

          <div>
            <label className="block text-[#eaecef] mb-1 font-medium flex items-center">
              <Mail className="w-3.5 h-3.5 mr-1 text-[#fcd535]" /> Địa Chỉ Email Nhận Báo Cáo
            </label>
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white font-mono outline-none focus:border-[#fcd535]"
            />
          </div>
        </div>

        {showOtp && (
          <div className="p-3 bg-[#0b0e11] border border-[#fcd535] rounded space-y-2">
            <label className="block text-[#eaecef] font-medium flex items-center">
              <Lock className="w-3.5 h-3.5 mr-1 text-[#fcd535]" /> Nhập Mã OTP Xác Thực Gửi Đến SĐT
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
        )}

        <div className="flex justify-end">
          <button
            type="submit"
            className="px-5 py-2.5 bg-[#fcd535] hover:bg-[#f0b90b] text-[#181a20] font-bold rounded transition-colors text-xs"
          >
            {!showOtp ? 'Gửi OTP Cập Nhật Hồ Sơ' : 'Xác Nhận Lưu Thay Đổi'}
          </button>
        </div>
      </form>
    </div>
  );
}
