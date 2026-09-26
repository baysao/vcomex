'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import { useLanguage } from '@/context/LanguageContext';
import { Lock, User, Eye, EyeOff, ShieldCheck, Globe } from 'lucide-react';
import FirstTimePasswordModal from '@/components/auth/FirstTimePasswordModal';

export default function LoginPage() {
  const router = useRouter();
  const { login, isFirstLogin } = useAuth();
  const { language, setLanguage, t } = useLanguage();

  const [username, setUsername] = useState('045C000123');
  const [password, setPassword] = useState('123456');
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      const success = await login(username, password);
      if (success) {
        if (password !== '123456') {
          router.push('/');
        }
      } else {
        setError('Tên đăng nhập hoặc mật khẩu không chính xác.');
      }
    } catch (err) {
      setError('Đã xảy ra lỗi trong quá trình đăng nhập.');
    } finally {
      setLoading(false);
    }
  };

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
          <Globe className="w-4 h-4 mr-1 text-[#fcd535]" />
          <span>{language === 'vi' ? 'EN' : 'VI'}</span>
        </button>
      </div>

      <div className="login-card">
        {/* Brand Header */}
        <div className="login-header">
          <div className="login-logo-box">
            <ShieldCheck className="w-8 h-8 text-[#fcd535]" />
          </div>
          <h1 className="login-title">FCom Web Trading</h1>
          <p className="login-subtitle">Hệ Thống Giao Dịch Phái Sinh Hàng Hóa Chuyên Nghiệp</p>
        </div>

        {error && <div className="login-error-alert">{error}</div>}

        <form onSubmit={handleSubmit} className="login-form">
          <div className="form-group">
            <label className="form-label">{t('username')}</label>
            <div className="input-wrapper">
              <User className="input-icon" />
              <input
                type="text"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="Nhập số tài khoản / tên đăng nhập"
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

          <div className="flex justify-between items-center text-xs my-2">
            <Link href="/forgot-password" className="text-[#fcd535] hover:underline">
              {t('forgotPassword')}
            </Link>
            <Link href="/open-account" className="text-[#929aa5] hover:text-white hover:underline">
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
