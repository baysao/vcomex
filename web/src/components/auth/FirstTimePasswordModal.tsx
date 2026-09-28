'use client';

import React, { useState } from 'react';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import { useLanguage } from '@/context/LanguageContext';
import { ShieldAlert, Eye, EyeOff } from 'lucide-react';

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

const eyeBtn: React.CSSProperties = {
  position: 'absolute', right: 12, top: 10,
  background: 'transparent', border: 'none',
  color: 'var(--text-muted, #707a8a)', cursor: 'pointer',
  display: 'inline-flex', padding: 0,
};

export default function FirstTimePasswordModal() {
  const router = useRouter();
  const { changeFirstTimePassword } = useAuth();
  const { t } = useLanguage();

  const [newPassword, setNewPassword] = useState('');
  const [confirmNewPassword, setConfirmNewPassword] = useState('');
  const [newPin, setNewPin] = useState('');
  const [confirmNewPin, setConfirmNewPin] = useState('');

  const [showPass, setShowPass] = useState(false);
  const [showPin, setShowPin] = useState(false);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');

    if (newPassword.length < 8) {
      setError('Mật khẩu mới phải có tối thiểu 8 ký tự.');
      return;
    }
    if (newPassword === '123456') {
      setError('Mật khẩu mới không được trùng mật khẩu mặc định 123456.');
      return;
    }
    if (newPassword !== confirmNewPassword) {
      setError('Mật khẩu nhập lại không trùng khớp.');
      return;
    }
    if (newPin.length < 6) {
      setError('Mật khẩu giao dịch (PIN) phải có tối thiểu 6 chữ số.');
      return;
    }
    if (newPin !== confirmNewPin) {
      setError('Mật khẩu PIN nhập lại không trùng khớp.');
      return;
    }

    setLoading(true);
    try {
      await changeFirstTimePassword(newPassword, newPin);
      router.push('/');
    } catch (err) {
      setError('Đã xảy ra lỗi khi cập nhật mật khẩu.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="modal-overlay">
      <div className="modal-card">
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 16, color: 'var(--primary, #fcd535)' }}>
          <ShieldAlert style={{ width: 28, height: 28, flexShrink: 0 }} />
          <h2 style={{ fontSize: 18, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{t('firstTimeLoginTitle')}</h2>
        </div>

        <p style={{ fontSize: 12, color: 'var(--text-muted-strong, #929aa5)', marginBottom: 20, lineHeight: 1.6 }}>
          {t('firstTimeLoginNotice')}
        </p>

        {error && (
          <div style={{
            marginBottom: 16, padding: 12,
            background: 'var(--trading-down-bg, rgba(246,70,93,0.12))',
            border: '1px solid var(--trading-down, #f6465d)',
            color: 'var(--trading-down, #f6465d)', fontSize: 12,
            borderRadius: 'var(--radius-md, 6px)',
          }}>
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 16, fontSize: 12 }}>
          {/* Mật khẩu Đăng nhập mới */}
          <div>
            <label style={fieldLabel}>{t('newPassword')}</label>
            <div style={{ position: 'relative' }}>
              <input
                type={showPass ? 'text' : 'password'}
                value={newPassword}
                onChange={(e) => setNewPassword(e.target.value)}
                placeholder="Tối thiểu 8 ký tự"
                required
                style={textInput}
              />
              <button type="button" onClick={() => setShowPass(!showPass)} style={eyeBtn} aria-label="Hiện/ẩn mật khẩu">
                {showPass
                  ? <EyeOff style={{ width: 16, height: 16 }} />
                  : <Eye style={{ width: 16, height: 16 }} />}
              </button>
            </div>
          </div>

          <div>
            <label style={fieldLabel}>{t('confirmNewPassword')}</label>
            <input
              type={showPass ? 'text' : 'password'}
              value={confirmNewPassword}
              onChange={(e) => setConfirmNewPassword(e.target.value)}
              placeholder="Nhập lại mật khẩu mới"
              required
              style={textInput}
            />
          </div>

          {/* Mật khẩu PIN Giao dịch mới */}
          <div style={{ paddingTop: 8, borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
            <label style={fieldLabel}>{t('newPin')}</label>
            <div style={{ position: 'relative' }}>
              <input
                type={showPin ? 'text' : 'password'}
                value={newPin}
                onChange={(e) => setNewPin(e.target.value)}
                placeholder="6 chữ số bảo mật giao dịch"
                maxLength={6}
                required
                className="tabular-nums"
                style={{ ...textInput, fontFamily: 'var(--font-mono)' }}
              />
              <button type="button" onClick={() => setShowPin(!showPin)} style={eyeBtn} aria-label="Hiện/ẩn PIN">
                {showPin
                  ? <EyeOff style={{ width: 16, height: 16 }} />
                  : <Eye style={{ width: 16, height: 16 }} />}
              </button>
            </div>
          </div>

          <div>
            <label style={fieldLabel}>{t('confirmNewPin')}</label>
            <input
              type={showPin ? 'text' : 'password'}
              value={confirmNewPin}
              onChange={(e) => setConfirmNewPin(e.target.value)}
              placeholder="Nhập lại mã PIN 6 chữ số"
              maxLength={6}
              required
              className="tabular-nums"
              style={{ ...textInput, fontFamily: 'var(--font-mono)' }}
            />
          </div>

          <button type="submit" disabled={loading} className="submit-btn" style={{ marginTop: 16, fontSize: 14 }}>
            {loading ? 'Đang cập nhật...' : t('confirm')}
          </button>
        </form>
      </div>
    </div>
  );
}
