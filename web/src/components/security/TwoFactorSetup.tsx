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

  const methodCard = (active: boolean): React.CSSProperties => ({
    padding: 16,
    border: active ? '1px solid var(--primary, #fcd535)' : '1px solid var(--hairline-on-dark, #2b3139)',
    borderRadius: 'var(--radius-md, 6px)',
    background: active ? 'rgba(252,213,53,0.05)' : 'var(--canvas-dark, #0b0e11)',
    cursor: 'pointer',
  });

  return (
    <div style={{
      padding: 20, background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-lg, 8px)', color: 'var(--text-on-dark, #ffffff)',
    }}>
      <div style={{
        display: 'flex', alignItems: 'center', gap: 12, marginBottom: 16,
        color: 'var(--primary, #fcd535)',
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
      }}>
        <ShieldCheck style={{ width: 24, height: 24 }} />
        <h3 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Xác Thực 2 Yếu Tố (2FA - Two-Factor Authentication)</h3>
      </div>

      <p style={{ fontSize: 12, color: 'var(--text-muted-strong, #929aa5)', marginBottom: 20, lineHeight: 1.6 }}>
        Bảo vệ tài khoản giao dịch khỏi truy cập trái phép. Mỗi giao dịch hoặc đăng nhập trên thiết bị mới sẽ yêu cầu mã OTP thời gian thực.
      </p>

      {successMsg && (
        <div style={{
          marginBottom: 16, padding: 12,
          background: 'var(--trading-up-bg, rgba(14,203,129,0.12))',
          border: '1px solid var(--trading-up, #0ecb81)',
          color: 'var(--trading-up, #0ecb81)', fontSize: 12, borderRadius: 'var(--radius-md, 6px)',
          display: 'flex', alignItems: 'center', gap: 8,
        }}>
          <CheckCircle2 style={{ width: 16, height: 16, flexShrink: 0 }} />
          <span>{successMsg}</span>
        </div>
      )}

      <form onSubmit={handleSave} style={{ display: 'flex', flexDirection: 'column', gap: 16, fontSize: 12 }}>
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16 }}>
          {/* Method 1: Google Authenticator */}
          <div onClick={() => setMethod('TOTP')} style={methodCard(method === 'TOTP')}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 8 }}>
              <Key style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
              <span style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Google Authenticator (TOTP)</span>
            </div>
            <p style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>
              Sinh mã 6 số ứng dụng Authenticator không phụ thuộc sóng di động.
            </p>
          </div>

          {/* Method 2: SMS OTP */}
          <div onClick={() => setMethod('SMS')} style={methodCard(method === 'SMS')}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 8 }}>
              <Smartphone style={{ width: 20, height: 20, color: 'var(--color-floor, #2dbdb6)' }} />
              <span style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Tin Nhắn SMS OTP</span>
            </div>
            <p style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>
              Nhận mã OTP qua tin nhắn SMS tới số di động đã đăng ký (***456).
            </p>
          </div>
        </div>

        {method === 'TOTP' && (
          <div style={{
            padding: 16, background: 'var(--canvas-dark, #0b0e11)',
            border: '1px solid var(--hairline-on-dark, #2b3139)',
            borderRadius: 'var(--radius-md, 6px)',
            display: 'flex', flexDirection: 'column', gap: 12,
          }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
              <div style={{
                width: 96, height: 96, background: '#ffffff', padding: 4,
                borderRadius: 'var(--radius-sm, 4px)',
                display: 'flex', alignItems: 'center', justifyContent: 'center',
              }}>
                <QrCode style={{ width: 80, height: 80, color: '#000000' }} />
              </div>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                <div style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Mã Khóa Bí Mật (Secret Key):</div>
                <div style={{
                  fontFamily: 'var(--font-mono)', color: 'var(--primary, #fcd535)',
                  fontSize: 14, background: 'var(--surface-card-dark, #1e2329)',
                  padding: '4px 8px', borderRadius: 'var(--radius-sm, 4px)', display: 'inline-block',
                }}>
                  SACT-9981-2283-MXV
                </div>
                <p style={{ fontSize: 10, color: 'var(--text-muted, #707a8a)' }}>Quét mã QR trên bằng ứng dụng Google Authenticator hoặc Authy.</p>
              </div>
            </div>
          </div>
        )}

        <div style={{ paddingTop: 8, display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <label style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer' }}>
            <input
              type="checkbox"
              checked={enabled}
              onChange={(e) => setEnabled(e.target.checked)}
              style={{ width: 16, height: 16, accentColor: 'var(--primary, #fcd535)' }}
            />
            <span style={{ color: 'var(--text-on-dark, #ffffff)', fontWeight: 500 }}>Bật bảo vệ 2FA cho tất cả các giao dịch tiền &amp; đăng nhập</span>
          </label>

          <button
            type="submit"
            style={{
              background: 'var(--primary, #fcd535)', color: 'var(--on-primary, #181a20)',
              fontWeight: 700, padding: '8px 20px',
              borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
            }}
          >
            Lưu Cấu Hình 2FA
          </button>
        </div>
      </form>
    </div>
  );
}
