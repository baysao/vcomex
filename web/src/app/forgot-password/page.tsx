'use client';

import React, { useState, useEffect, useRef } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { ArrowLeft, KeyRound, ShieldCheck, RefreshCw } from 'lucide-react';

const OTP_VALID_SECONDS = 300;
const RESEND_LOCK_SECONDS = 60;
const MAX_OTP_ATTEMPTS = 5;

function stripDiacritics(s: string): string {
  return s.normalize('NFD').replace(/[\u0300-\u036f]/g, '');
}

function maskContact(contact: string, isEmail: boolean): string {
  if (isEmail) {
    const [local, domain] = contact.split('@');
    return `${local[0] ?? ''}***@${domain ?? ''}`;
  }
  const digits = contact.replace(/\D/g, '');
  return `***${digits.slice(-3)}`;
}

function randomCode(len: number): string {
  let s = '';
  for (let i = 0; i < len; i++) s += Math.floor(Math.random() * 10).toString();
  return s;
}

export default function ForgotPasswordPage() {
  const router = useRouter();
  const [step, setStep] = useState<1 | 2 | 3>(1);
  const [fullName, setFullName] = useState('');
  const [contact, setContact] = useState('');
  const [identityNo, setIdentityNo] = useState('');
  const [captchaValue, setCaptchaValue] = useState('');
  const [captchaInput, setCaptchaInput] = useState('');
  const [captchaNonce, setCaptchaNonce] = useState(0); // vẽ lại captcha
  const [otp, setOtp] = useState<string | null>(null);
  const [otpInput, setOtpInput] = useState('');
  const [expiresAt, setExpiresAt] = useState<number | null>(null);
  const [secondsLeft, setSecondsLeft] = useState(0);
  const [resendAvailableAt, setResendAvailableAt] = useState(0);
  const [attempts, setAttempts] = useState(0);
  const [isEmailContact, setIsEmailContact] = useState(false);
  const [loading, setLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');
  const canvasRef = useRef<HTMLCanvasElement>(null);

  const drawCaptcha = () => {
    const code = randomCode(5);
    setCaptchaValue(code);
    const canvas = canvasRef.current;
    if (canvas) {
      const ctx = canvas.getContext('2d');
      if (ctx) {
        ctx.clearRect(0, 0, canvas.width, canvas.height);
        ctx.fillStyle = '#0b0e11';
        ctx.fillRect(0, 0, canvas.width, canvas.height);
        ctx.font = 'bold 28px monospace';
        ctx.fillStyle = '#fcd535';
        // Nhiễu nhẹ chống OCR copy-paste (mô phỏng, không phải bảo mật thật)
        for (let i = 0; i < code.length; i++) {
          const x = 12 + i * 26 + Math.floor(Math.random() * 4);
          const y = 30 + Math.floor(Math.random() * 8) - 4;
          ctx.save();
          ctx.translate(x, y);
          ctx.rotate((Math.random() - 0.5) * 0.4);
          ctx.fillText(code[i], 0, 0);
          ctx.restore();
        }
        ctx.strokeStyle = '#2b3139';
        for (let i = 0; i < 3; i++) {
          ctx.beginPath();
          ctx.moveTo(Math.random() * 150, Math.random() * 40);
          ctx.lineTo(Math.random() * 150, Math.random() * 40);
          ctx.stroke();
        }
      }
    }
  };

  useEffect(() => {
    drawCaptcha();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [captchaNonce]);

  // Đếm ngược OTP + cleanup khi unmount (tránh rò rỉ interval)
  useEffect(() => {
    if (expiresAt === null) return;
    const id = setInterval(() => {
      const left = Math.max(0, Math.floor((expiresAt - Date.now()) / 1000));
      setSecondsLeft(left);
      if (left <= 0) clearInterval(id);
    }, 500);
    return () => clearInterval(id);
  }, [expiresAt]);

  const fmtCountdown = (s: number) =>
    `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;

  const handleStep1 = (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMsg('');
    if (!fullName.trim()) {
      setErrorMsg('Vui lòng nhập Họ và Tên.');
      return;
    }
    if (/[^\x00-\x7F]/.test(fullName)) {
      setErrorMsg('Họ và Tên phải nhập không dấu (vd: NGUYEN VAN A).');
      return;
    }
    const trimmed = contact.trim();
    const isEmail = /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(trimmed);
    const isPhone = /^0\d{9}$/.test(trimmed.replace(/[\s.]/g, ''));
    if (!isEmail && !isPhone) {
      setErrorMsg('Vui lòng nhập Số điện thoại (10 số, bắt đầu bằng 0) hoặc Email hợp lệ.');
      return;
    }
    const digits = identityNo.replace(/\D/g, '');
    if (digits.length !== 9 && digits.length !== 12) {
      setErrorMsg('CMND phải 9 số, CCCD phải 12 số.');
      return;
    }
    if (captchaInput.trim().toUpperCase() !== captchaValue) {
      setErrorMsg('Mã captcha chưa đúng. Vui lòng thử lại hoặc làm mới.');
      return;
    }
    setIsEmailContact(isEmail);
    setStep(2);
  };

  const handleGetOtp = () => {
    const now = Date.now();
    if (now < resendAvailableAt) return;
    setOtp(randomCode(6));
    setOtpInput('');
    setAttempts(0);
    setExpiresAt(now + OTP_VALID_SECONDS * 1000);
    setSecondsLeft(OTP_VALID_SECONDS);
    setResendAvailableAt(now + RESEND_LOCK_SECONDS * 1000);
    setErrorMsg('');
  };

  const handleStep2 = (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMsg('');
    if (otp === null || expiresAt === null || Date.now() > expiresAt) {
      setErrorMsg('Mã OTP đã hết hạn (5 phút). Vui lòng bấm “Gửi lại mã OTP”.');
      return;
    }
    if (otpInput.trim() !== otp) {
      const next = attempts + 1;
      setAttempts(next);
      if (next >= MAX_OTP_ATTEMPTS) {
        resetToStep1();
        setErrorMsg('Nhập sai OTP quá 5 lần. Vui lòng bắt đầu lại từ bước 1.');
        return;
      }
      setErrorMsg(`Mã OTP chưa đúng (lần ${next}/${MAX_OTP_ATTEMPTS}).`);
      return;
    }
    setStep(3);
  };

  const resetToStep1 = () => {
    setOtp(null);
    setOtpInput('');
    setExpiresAt(null);
    setAttempts(0);
    setCaptchaInput('');
    setCaptchaNonce((n) => n + 1);
    setStep(1);
  };

  const stepLabel = (active: boolean): React.CSSProperties => ({
    color: active ? 'var(--primary, #fcd535)' : 'var(--text-muted, #707a8a)',
    fontWeight: active ? 700 : 400,
  });

  const resendLocked = Date.now() < resendAvailableAt;
  const otpExpired = otp !== null && expiresAt !== null && Date.now() > expiresAt;

  return (
    <div className="login-container">
      <div className="login-card" style={{ maxWidth: 480 }}>
        <div style={{ marginBottom: 16 }}>
          <Link href="/login" style={{ display: 'inline-flex', alignItems: 'center', fontSize: 12, color: 'var(--text-muted-strong, #929aa5)', textDecoration: 'none' }}>
            <ArrowLeft style={{ width: 16, height: 16, marginRight: 4 }} /> Quay lại Đăng nhập
          </Link>
        </div>

        <div className="login-header">
          <div className="login-logo-box">
            <KeyRound style={{ width: 32, height: 32, color: 'var(--primary, #fcd535)' }} />
          </div>
          <h1 className="login-title">Quên Mật Khẩu</h1>
          <p className="login-subtitle">Khôi phục mật khẩu tài khoản giao dịch SACT</p>
        </div>

        {/* Wizard Step Indicator */}
        <div style={{
          display: 'flex', justifyContent: 'space-between', alignItems: 'center',
          marginBottom: 24, fontSize: 12,
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
        }}>
          <span style={stepLabel(step >= 1)}>1. Xác thực TK</span>
          <span style={{ color: 'var(--text-muted, #707a8a)' }}>&gt;</span>
          <span style={stepLabel(step >= 2)}>2. Nhập OTP</span>
          <span style={{ color: 'var(--text-muted, #707a8a)' }}>&gt;</span>
          <span style={stepLabel(step >= 3)}>3. Nhận MK mới</span>
        </div>

        {errorMsg && (
          <div style={{
            marginBottom: 16, padding: 12,
            background: 'var(--trading-down-bg, rgba(246,70,93,0.12))',
            border: '1px solid var(--trading-down, #f6465d)',
            color: 'var(--trading-down, #f6465d)', fontSize: 12, fontWeight: 500,
            borderRadius: 'var(--radius-md, 6px)',
          }}>
            {errorMsg}
          </div>
        )}

        {step === 1 && (
          <form onSubmit={handleStep1} className="login-form">
            <div className="form-group">
              <label className="form-label">Họ và Tên (không dấu) (*)</label>
              <input
                type="text"
                value={fullName}
                onChange={(e) => setFullName(e.target.value)}
                placeholder="VD: NGUYEN VAN A"
                required
                className="form-input"
              />
            </div>

            <div className="form-group">
              <label className="form-label">Số Điện Thoại / Email đã đăng ký (*)</label>
              <input
                type="text"
                value={contact}
                onChange={(e) => setContact(e.target.value)}
                placeholder="0901234567 hoặc email@domain.com"
                required
                className="form-input"
              />
            </div>

            <div className="form-group">
              <label className="form-label">Số CMND (9 số) / CCCD (12 số) (*)</label>
              <input
                type="text"
                inputMode="numeric"
                value={identityNo}
                onChange={(e) => setIdentityNo(e.target.value.replace(/\D/g, ''))}
                placeholder="Nhập số giấy tờ đã đăng ký"
                required
                className="form-input"
              />
            </div>

            <div className="form-group">
              <label className="form-label">Mã captcha (*)</label>
              <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
                <canvas ref={canvasRef} width={150} height={40} style={{ borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)' }} />
                <button
                  type="button"
                  onClick={() => setCaptchaNonce((n) => n + 1)}
                  title="Làm mới mã captcha"
                  aria-label="Làm mới mã captcha"
                  style={{
                    padding: 8, background: 'var(--surface-elevated-dark, #2b3139)',
                    color: 'var(--primary, #fcd535)', borderRadius: 6, border: 'none', cursor: 'pointer',
                    display: 'inline-flex',
                  }}
                >
                  <RefreshCw style={{ width: 16, height: 16 }} />
                </button>
                <input
                  type="text"
                  value={captchaInput}
                  onChange={(e) => setCaptchaInput(e.target.value)}
                  placeholder="Nhập mã trong hình"
                  required
                  className="form-input"
                  style={{ flex: 1 }}
                />
              </div>
            </div>

            <button type="submit" disabled={loading} className="submit-btn">
              {loading ? 'Đang gửi thông tin...' : 'Tiếp Theo'}
            </button>
          </form>
        )}

        {step === 2 && (
          <form onSubmit={handleStep2} className="login-form">
            <p style={{ fontSize: 12, color: 'var(--text-muted-strong, #929aa5)' }}>
              Xác thực danh tính cho <strong style={{ color: 'var(--text-on-dark, #ffffff)' }}>{stripDiacritics(fullName) || fullName}</strong>
              {' '}({maskContact(contact, isEmailContact)})
            </p>

            {otp === null ? (
              <button type="button" onClick={handleGetOtp} className="submit-btn">
                Lấy OTP (hiệu lực 5 phút)
              </button>
            ) : (
              <>
                <div className="form-group">
                  <label className="form-label">
                    Mã Xác Thực OTP (còn {fmtCountdown(secondsLeft)})
                  </label>
                  <input
                    type="text"
                    inputMode="numeric"
                    maxLength={6}
                    value={otpInput}
                    onChange={(e) => setOtpInput(e.target.value.replace(/\D/g, ''))}
                    placeholder="6 chữ số OTP"
                    required
                    disabled={otpExpired}
                    className="form-input"
                  />
                </div>

                <button type="submit" disabled={loading || otpExpired} className="submit-btn">
                  Xác Nhận Mã OTP
                </button>

                <button
                  type="button"
                  onClick={handleGetOtp}
                  disabled={resendLocked}
                  style={{
                    background: 'transparent', border: 'none', fontSize: 12,
                    color: resendLocked ? 'var(--text-muted, #707a8a)' : 'var(--primary, #fcd535)',
                    cursor: resendLocked ? 'not-allowed' : 'pointer', textAlign: 'center',
                  }}
                >
                  {resendLocked ? 'Gửi lại mã OTP (thử lại sau ít phút)' : 'Gửi lại mã OTP'}
                </button>
              </>
            )}

            <button
              type="button"
              onClick={resetToStep1}
              style={{ background: 'transparent', border: 'none', fontSize: 12, color: 'var(--text-muted, #707a8a)', cursor: 'pointer', textAlign: 'center' }}
            >
              Quay lại bước 1
            </button>
          </form>
        )}

        {step === 3 && (
          <div className="login-form">
            <div style={{
              padding: 16, background: 'var(--trading-up-bg, rgba(14,203,129,0.12))',
              border: '1px solid var(--trading-up, #0ecb81)',
              borderRadius: 'var(--radius-md, 6px)', fontSize: 13,
              color: 'var(--text-body, #eaecef)', display: 'flex', flexDirection: 'column', gap: 8,
            }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, color: 'var(--trading-up, #0ecb81)', fontWeight: 700 }}>
                <ShieldCheck style={{ width: 18, height: 18 }} /> Mật khẩu mới đã được gửi!
              </div>
              <div>
                Mật khẩu đăng nhập mới đã gửi đến{' '}
                <strong>{maskContact(contact, isEmailContact)}</strong>. Vui lòng đăng
                nhập lại bằng mật khẩu mới, hệ thống sẽ yêu cầu đổi mật khẩu ngay.
              </div>
            </div>

            <button
              type="button"
              onClick={() => {
                try {
                  // Handoff cho AuthContext.login: lần đăng nhập kế tiếp bắt đổi pass
                  sessionStorage.setItem('sact_force_change', '1');
                } catch {
                  /* bỏ qua khi storage không khả dụng */
                }
                router.push('/login');
              }}
              className="submit-btn"
            >
              Về Đăng Nhập
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
