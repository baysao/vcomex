'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import { useLanguage } from '@/context/LanguageContext';
import { Lock, User, Eye, EyeOff, ShieldCheck, Globe } from 'lucide-react';
import FirstTimePasswordModal from '@/components/auth/FirstTimePasswordModal';

export default function LoginPage() {
  const router = useRouter();
  const { login, isFirstLogin, isAuthenticated, sessionReady } = useAuth();
  const { language, setLanguage, t } = useLanguage();

  const [username, setUsername] = useState('045C000123');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [mode, setMode] = useState<'fcom' | 'sact'>('fcom');

  useEffect(() => {
    if (sessionReady && isAuthenticated) {
      router.replace('/');
    }
  }, [sessionReady, isAuthenticated, router]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (!username.trim()) {
      setError('Vui lòng nhập tên đăng nhập (số tài khoản chứng khoán).');
      return;
    }
    // 07-35: mode FCom giữ validate mã TKCK cũ; mode SACT nhận username SACT
    // tự do (ví dụ 002C222002 — không khớp regex FCom nên không ép).
    if (mode === 'fcom' && !/^\d{3}[A-Z]\d{6}$/.test(username.trim())) {
      setError('Tên đăng nhập phải là mã tài khoản chứng khoán (ví dụ: 045C000123).');
      return;
    }
    setLoading(true);

    try {
      const success = await login(username, password, { mode });
      if (success) {
        router.push('/');
      } else {
        setError('Tên đăng nhập hoặc mật khẩu không chính xác.');
      }
    } catch (err) {
      setError('Đã xảy ra lỗi trong quá trình đăng nhập.');
    } finally {
      setLoading(false);
    }
  };

  if (!sessionReady || isAuthenticated) {
    return null;
  }

  return (
    <div className="login-container">
      {/* Background Glows */}
      <div className="login-bg-glow-1" />
      <div className="login-bg-glow-2" />

      {/* Language Switcher Bar */}
      <div className="login-lang-bar">
        <button
          onClick={() => setLanguage(language === 'vi' ? 'en' : 'vi')}
          className="lang-toggle-btn"
        >
          <Globe style={{ width: 16, height: 16, marginRight: 4, color: 'var(--primary, #fcd535)' }} />
          <span>{language === 'vi' ? 'EN' : 'VI'}</span>
        </button>
      </div>

      <div className="login-card">
        {/* Brand Header */}
        <div className="login-header">
          <div className="login-logo-box">
            <ShieldCheck style={{ width: 32, height: 32, color: 'var(--primary, #fcd535)' }} />
          </div>
          <h1 className="login-title">SACT Web Trading</h1>
          <p className="login-subtitle">Hệ Thống Giao Dịch Phái Sinh Hàng Hóa Chuyên Nghiệp</p>
        </div>

        {error && <div className="login-error-alert">{error}</div>}

        {/* 07-35: chọn cổng đăng nhập — FCom (mặc định, giữ hành vi cũ) hoặc
            SACT live (verify qua gateway ở server, nhận cùng phiên INVESTOR). */}
        <div style={{ display: 'flex', gap: 8, marginBottom: 16 }} role="tablist" aria-label="Cổng đăng nhập">
          {(['fcom', 'sact'] as const).map((m) => (
            <button
              key={m}
              type="button"
              role="tab"
              aria-selected={mode === m}
              onClick={() => { setMode(m); setError(''); }}
              style={{
                flex: 1, padding: '8px 12px', borderRadius: 8, fontSize: 13, fontWeight: 700, cursor: 'pointer',
                background: mode === m ? 'var(--primary, #fcd535)' : 'transparent',
                color: mode === m ? '#000' : 'var(--text-muted, #707a8a)',
                border: '1px solid var(--hairline-on-dark, #2b3139)',
              }}
            >
              {m === 'fcom' ? 'Tài khoản FCom' : 'Tài khoản SACT'}
            </button>
          ))}
        </div>

        <form onSubmit={handleSubmit} className="login-form">
          <div className="form-group">
            <label className="form-label">{t('username')}</label>
            <div className="input-wrapper">
              <User className="input-icon" />
              <input
                type="text"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder={mode === 'sact' ? 'Tên đăng nhập SACT (ví dụ: 002C222002)' : 'Nhập số tài khoản / tên đăng nhập'}
                required
                className="form-input"
              />
            </div>
          </div>

          <div className="form-group">
            <label className="form-label">{t('password')}</label>
            <div className="input-wrapper">
              <Lock className="input-icon" />
              <input
                type={showPassword ? 'text' : 'password'}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="Nhập mật khẩu"
                required
                className="form-input pr-10"
              />
              <button
                type="button"
                onClick={() => setShowPassword(!showPassword)}
                className="eye-toggle-btn"
              >
                {showPassword ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
              </button>
            </div>
          </div>

          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', fontSize: 12, margin: '8px 0' }}>
            <Link href="/forgot-password" style={{ color: 'var(--primary, #fcd535)', textDecoration: 'none' }}>
              {t('forgotPassword')}
            </Link>
            <Link href="/open-account" style={{ color: 'var(--text-muted-strong, #929aa5)', textDecoration: 'none' }}>
              {t('openAccount')}
            </Link>
          </div>

          <button
            type="submit"
            disabled={loading}
            className="submit-btn"
          >
            {loading ? 'Đang xử lý...' : t('login')}
          </button>
        </form>

        <div className="login-footer">
          <span>Hỗ trợ Kỹ thuật & Khách hàng: <strong>1900 6868</strong></span>
        </div>
      </div>

      {/* Modal Đổi mật khẩu lần đầu */}
      {isFirstLogin && <FirstTimePasswordModal />}
    </div>
  );
}
