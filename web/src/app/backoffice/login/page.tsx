'use client';

// 09-19 — Trang đăng nhập Backoffice (phân hệ 9999).
//
// Tái dùng ngôn ngữ visual của trang investor (`login-container/card/header`,
// `login-error-alert`, icon lucide) và class sẵn trong `globals.css` — không
// copy CSS, không copy logic mock. Đăng nhập thật qua `authApi.login`
// (endpoint 09-18), phiên do `BackofficeProvider` giữ.

import React, { useState } from 'react';
import { useRouter } from 'next/navigation';
import { Lock, User, Eye, EyeOff, ShieldCheck } from 'lucide-react';
import { useBackoffice } from '../context';
import { AuthApiError } from '@/lib/authApi';

function errText(err: unknown): string {
  if (err instanceof AuthApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}

export default function BackofficeLoginPage() {
  const router = useRouter();
  const { login } = useBackoffice();

  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (!username.trim()) {
      setError('Vui lòng nhập tên đăng nhập.');
      return;
    }
    if (!password) {
      setError('Vui lòng nhập mật khẩu.');
      return;
    }
    setLoading(true);
    try {
      const ok = await login(username.trim(), password);
      // Không giữ password trong state sau khi submit xong.
      setPassword('');
      if (ok) {
        router.push('/backoffice');
      } else {
        setError('Tên đăng nhập hoặc mật khẩu không chính xác.');
      }
    } catch (err) {
      setPassword('');
      setError(errText(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="login-container">
      {/* Background Glows */}
      <div className="login-bg-glow-1" />
      <div className="login-bg-glow-2" />

      <div className="login-card">
        {/* Brand Header */}
        <div className="login-header">
          <div className="login-logo-box">
            <ShieldCheck style={{ width: 32, height: 32, color: 'var(--primary, #fcd535)' }} />
          </div>
          <h1 className="login-title">Backoffice 9999</h1>
          <p className="login-subtitle">Cổng Tác Nghiệp Maker-Checker</p>
        </div>

        {error && <div className="login-error-alert">{error}</div>}

        <form onSubmit={handleSubmit} className="login-form">
          <div className="form-group">
            <label className="form-label">Tên đăng nhập</label>
            <div className="input-wrapper">
              <User className="input-icon" />
              <input
                type="text"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="Nhập tên đăng nhập vận hành"
                required
                autoComplete="username"
                className="form-input"
              />
            </div>
          </div>

          <div className="form-group">
            <label className="form-label">Mật khẩu</label>
            <div className="input-wrapper">
              <Lock className="input-icon" />
              <input
                type={showPassword ? 'text' : 'password'}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="Nhập mật khẩu"
                required
                autoComplete="current-password"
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

          <button
            type="submit"
            disabled={loading}
            className="submit-btn"
          >
            {loading ? 'Đang xử lý...' : 'Đăng nhập'}
          </button>
        </form>

        <div className="login-footer">
          <span>Khu vực vận hành nội bộ — mọi thao tác được ghi nhận.</span>
        </div>
      </div>
    </div>
  );
}
