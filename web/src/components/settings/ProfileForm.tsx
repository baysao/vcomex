'use client';

import React, { useState } from 'react';
import { User, ShieldCheck, Mail, Phone } from 'lucide-react';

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

  const textInput: React.CSSProperties = {
    width: '100%', padding: '8px 12px', fontSize: 13,
    color: 'var(--text-on-dark, #ffffff)',
    background: 'var(--canvas-dark, #0b0e11)',
    border: '1px solid var(--hairline-on-dark, #2b3139)',
    borderRadius: 'var(--radius-md, 6px)',
  };

  return (
    <div style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-lg, 8px)', padding: 20,
      color: 'var(--text-on-dark, #ffffff)',
      display: 'flex', flexDirection: 'column', gap: 20,
    }}>
      <div style={{
        display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <User style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
          <h2 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
            Hồ Sơ Cá Nhân &amp; Xác Thực KYC (HDSD 3.7.1)
          </h2>
        </div>
        <span style={{
          display: 'inline-flex', alignItems: 'center', gap: 4,
          padding: '4px 10px', borderRadius: 'var(--radius-sm, 4px)',
          fontSize: 12, fontWeight: 700,
          background: 'var(--trading-up-bg, rgba(14,203,129,0.12))',
          color: 'var(--trading-up, #0ecb81)',
        }}>
          <ShieldCheck style={{ width: 14, height: 14, marginRight: 4 }} /> Đã Xác Thực KYC
        </span>
      </div>

      {successMsg && (
        <div style={{
          padding: 12, background: 'var(--trading-up-bg, rgba(14,203,129,0.12))',
          border: '1px solid var(--trading-up, #0ecb81)',
          borderRadius: 'var(--radius-md, 6px)',
          color: 'var(--trading-up, #0ecb81)', fontSize: 12,
          display: 'flex', alignItems: 'center', gap: 8,
        }}>
          <ShieldCheck style={{ width: 16, height: 16, flexShrink: 0 }} />
          <span>{successMsg}</span>
        </div>
      )}

      {/* Readonly Identity Information */}
      <div style={{
        display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))',
        gap: 16, padding: 16,
        background: 'var(--canvas-dark, #0b0e11)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
      }}>
        <div>
          <span style={{ color: 'var(--text-muted, #707a8a)', display: 'block', marginBottom: 4 }}>Họ và Tên Chủ Tài Khoản:</span>
          <span style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontSize: 14 }}>{fullName}</span>
        </div>
        <div>
          <span style={{ color: 'var(--text-muted, #707a8a)', display: 'block', marginBottom: 4 }}>Số CMND / CCCD:</span>
          <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--primary, #fcd535)', fontSize: 14 }}>{identityCard}</span>
        </div>
        <div>
          <span style={{ color: 'var(--text-muted, #707a8a)', display: 'block', marginBottom: 4 }}>Ngày Cấp Căn Cước:</span>
          <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', color: 'var(--text-on-dark, #ffffff)', fontSize: 14 }}>{issueDate}</span>
        </div>
      </div>

      {/* Editable Contact Information Form */}
      <form onSubmit={!showOtp ? handleSendOtp : handleSaveProfile} style={{ display: 'flex', flexDirection: 'column', gap: 16, fontSize: 12 }}>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', gap: 16 }}>
          <div>
            <label style={{ display: 'flex', alignItems: 'center', color: 'var(--text-body, #eaecef)', marginBottom: 4, fontWeight: 500 }}>
              <Phone style={{ width: 14, height: 14, marginRight: 4, color: 'var(--trading-up, #0ecb81)' }} /> Số Điện Thoại Đăng Ký OTP
            </label>
            <input
              type="text"
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              className="tabular-nums"
              style={{ ...textInput, fontFamily: 'var(--font-mono)', fontWeight: 700 }}
            />
          </div>

          <div>
            <label style={{ display: 'flex', alignItems: 'center', color: 'var(--text-body, #eaecef)', marginBottom: 4, fontWeight: 500 }}>
              <Mail style={{ width: 14, height: 14, marginRight: 4, color: 'var(--primary, #fcd535)' }} /> Địa Chỉ Email Nhận Báo Cáo
            </label>
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="tabular-nums"
              style={{ ...textInput, fontFamily: 'var(--font-mono)' }}
            />
          </div>
        </div>

        {showOtp && (
          <div style={{
            padding: 12, background: 'var(--canvas-dark, #0b0e11)',
            border: '1px solid var(--primary, #fcd535)',
            borderRadius: 'var(--radius-md, 6px)',
            display: 'flex', flexDirection: 'column', gap: 8,
          }}>
            <label style={{ display: 'flex', alignItems: 'center', color: 'var(--text-body, #eaecef)', fontWeight: 500 }}>
              <ShieldCheck style={{ width: 14, height: 14, marginRight: 4, color: 'var(--primary, #fcd535)' }} /> Nhập Mã OTP Xác Thực Gửi Đến SĐT
            </label>
            <input
              type="text"
              maxLength={6}
              value={otp}
              onChange={(e) => setOtp(e.target.value.replace(/\D/g, ''))}
              placeholder="000000"
              className="tabular-nums"
              style={{
                ...textInput, background: 'var(--surface-elevated-dark, #2b3139)',
                fontFamily: 'var(--font-mono)', textAlign: 'center',
                letterSpacing: 4, fontSize: 16, fontWeight: 700,
              }}
            />
          </div>
        )}

        <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
          <button
            type="submit"
            style={{
              padding: '10px 20px', background: 'var(--primary, #fcd535)',
              color: 'var(--on-primary, #181a20)', fontWeight: 700,
              borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
            }}
          >
            {!showOtp ? 'Gửi OTP Cập Nhật Hồ Sơ' : 'Xác Nhận Lưu Thay Đổi'}
          </button>
        </div>
      </form>
    </div>
  );
}
