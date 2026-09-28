'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { ArrowLeft, UserPlus, CheckCircle, Upload, ShieldCheck } from 'lucide-react';

const stepLabel = (active: boolean): React.CSSProperties => ({
  color: active ? 'var(--primary, #fcd535)' : 'var(--text-muted, #707a8a)',
  fontWeight: active ? 700 : 400,
});

export default function OpenAccountPage() {
  const router = useRouter();
  const [step, setStep] = useState<1 | 2 | 3 | 4>(1);
  const [formData, setFormData] = useState({
    fullName: '',
    phone: '',
    email: '',
    city: 'Hà Nội',
    identityNo: '',
  });
  const [loading, setLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');
  const [frontPreview, setFrontPreview] = useState<string | null>(null);
  const [backPreview, setBackPreview] = useState<string | null>(null);

  const handleIdUpload = (
    e: React.ChangeEvent<HTMLInputElement>,
    side: 'front' | 'back'
  ) => {
    const file = e.target.files?.[0];
    if (!file) return;
    const validTypes = ['image/jpeg', 'image/png', 'image/jpg'];
    if (!validTypes.includes(file.type)) {
      setErrorMsg('Ảnh eKYC phải đúng định dạng JPG hoặc PNG.');
      return;
    }
    if (file.size > 5 * 1024 * 1024) {
      setErrorMsg('Ảnh eKYC phải dưới 5MB.');
      return;
    }
    setErrorMsg('');
    const url = URL.createObjectURL(file);
    if (side === 'front') {
      if (frontPreview) URL.revokeObjectURL(frontPreview);
      setFrontPreview(url);
    } else {
      if (backPreview) URL.revokeObjectURL(backPreview);
      setBackPreview(url);
    }
  };

  const handleNext = (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMsg('');
    if (step === 1) {
      if (!formData.fullName.trim()) {
        setErrorMsg('Vui lòng nhập Họ và Tên (theo CCCD).');
        return;
      }
      if (formData.phone.replace(/\D/g, '').length < 9) {
        setErrorMsg('Số điện thoại phải có ít nhất 9 chữ số.');
        return;
      }
      if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(formData.email)) {
        setErrorMsg('Địa chỉ email chưa đúng định dạng.');
        return;
      }
      if (!formData.identityNo.trim()) {
        setErrorMsg('Vui lòng nhập số CMND/CCCD.');
        return;
      }
    }
    if (step === 2) {
      if (!frontPreview || !backPreview) {
        setErrorMsg('Vui lòng tải lên ảnh 2 mặt CCCD (JPG/PNG, dưới 5MB).');
        return;
      }
    }
    if (step < 4) {
      setStep((step + 1) as any);
    } else {
      setLoading(true);
      setTimeout(() => {
        setLoading(false);
        router.push('/login');
      }, 1200);
    }
  };

  return (
    <div className="login-container" style={{ paddingTop: 32, paddingBottom: 32 }}>
      <div className="login-card" style={{ maxWidth: 576 }}>
        <div style={{ marginBottom: 16 }}>
          <Link href="/login" style={{ display: 'inline-flex', alignItems: 'center', fontSize: 12, color: 'var(--text-muted-strong, #929aa5)', textDecoration: 'none' }}>
            <ArrowLeft style={{ width: 16, height: 16, marginRight: 4 }} /> Quay lại Đăng nhập
          </Link>
        </div>

        <div className="login-header">
          <div className="login-logo-box">
            <UserPlus style={{ width: 32, height: 32, color: 'var(--primary, #fcd535)' }} />
          </div>
          <h1 className="login-title">Mở Tài Khoản Giao Dịch Trực Tuyến</h1>
          <p className="login-subtitle">Đăng ký 100% Online eKYC - Kích hoạt ngay trong 5 phút</p>
        </div>

        {/* 4 Steps Indicator */}
        <div style={{
          display: 'flex', justifyContent: 'space-between', alignItems: 'center',
          marginBottom: 24, fontSize: 12,
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
        }}>
          <span style={stepLabel(step >= 1)}>1. Thông tin</span>
          <span style={{ color: 'var(--text-muted, #707a8a)' }}>&gt;</span>
          <span style={stepLabel(step >= 2)}>2. eKYC CCCD</span>
          <span style={{ color: 'var(--text-muted, #707a8a)' }}>&gt;</span>
          <span style={stepLabel(step >= 3)}>3. Dịch vụ</span>
          <span style={{ color: 'var(--text-muted, #707a8a)' }}>&gt;</span>
          <span style={stepLabel(step >= 4)}>4. Ký HĐ</span>
        </div>

        <form onSubmit={handleNext} className="login-form">
          {errorMsg && (
            <div style={{
              padding: 12, background: 'var(--trading-down-bg, rgba(246,70,93,0.12))',
              border: '1px solid var(--trading-down, #f6465d)',
              color: 'var(--trading-down, #f6465d)', fontSize: 12, fontWeight: 500,
              borderRadius: 'var(--radius-md, 6px)',
            }}>
              {errorMsg}
            </div>
          )}
          {step === 1 && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
              <div className="form-group">
                <label className="form-label">Họ và Tên (theo CCCD)</label>
                <input
                  type="text"
                  value={formData.fullName}
                  onChange={(e) => setFormData({ ...formData, fullName: e.target.value })}
                  placeholder="Ví dụ: NGUYỄN VĂN A"
                  required
                  className="form-input"
                  style={{ textTransform: 'uppercase' }}
                />
              </div>

              <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
                <div className="form-group">
                  <label className="form-label">Số Điện Thoại</label>
                  <input
                    type="tel"
                    value={formData.phone}
                    onChange={(e) => setFormData({ ...formData, phone: e.target.value })}
                    placeholder="0988xxxxxx"
                    required
                    className="form-input"
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">Email</label>
                  <input
                    type="email"
                    value={formData.email}
                    onChange={(e) => setFormData({ ...formData, email: e.target.value })}
                    placeholder="email@domain.com"
                    required
                    className="form-input"
                  />
                </div>
              </div>

              <div className="form-group">
                <label className="form-label">Tỉnh / Thành Phố</label>
                <select
                  value={formData.city}
                  onChange={(e) => setFormData({ ...formData, city: e.target.value })}
                  className="form-input"
                >
                  <option value="Hà Nội">Hà Nội</option>
                  <option value="TP. Hồ Chí Minh">TP. Hồ Chí Minh</option>
                  <option value="Đà Nẵng">Đà Nẵng</option>
                  <option value="Hải Phòng">Hải Phòng</option>
                  <option value="Cần Thơ">Cần Thơ</option>
                </select>
              </div>
            </div>
          )}

          {step === 2 && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
              <p style={{ fontSize: 12, color: 'var(--text-muted-strong, #929aa5)' }}>
                Tải lên ảnh chụp 2 mặt CMND/CCCD bản chính để hệ thống tự động bóc tách dữ liệu AI.
              </p>
              <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16 }}>
                {([
                  { label: 'Mặt Trước CCCD', side: 'front' as const, preview: frontPreview },
                  { label: 'Mặt Sau CCCD', side: 'back' as const, preview: backPreview },
                ]).map((slot) => (
                  <label key={slot.label} style={{
                    padding: 16, border: '1px dashed var(--hairline-on-dark, #2b3139)',
                    borderRadius: 'var(--radius-md, 6px)', textAlign: 'center',
                    cursor: 'pointer', background: 'var(--canvas-dark, #0b0e11)',
                    display: 'block',
                  }}>
                    <input
                      type="file"
                      accept=".jpg,.jpeg,.png"
                      style={{ display: 'none' }}
                      onChange={(e) => handleIdUpload(e, slot.side)}
                    />
                    {slot.preview ? (
                      <img src={slot.preview} alt={slot.label} style={{ width: '100%', height: 120, objectFit: 'cover', borderRadius: 4, marginBottom: 8 }} />
                    ) : (
                      <Upload style={{ width: 32, height: 32, color: 'var(--text-muted, #707a8a)', margin: '0 auto 8px' }} />
                    )}
                    <span style={{ fontSize: 12, color: 'var(--text-body, #eaecef)', display: 'block', fontWeight: 500 }}>{slot.label}</span>
                    <span style={{ fontSize: 10, color: 'var(--text-muted, #707a8a)' }}>JPG, PNG &lt; 5MB</span>
                  </label>
                ))}
              </div>
            </div>
          )}

          {step === 3 && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 12, fontSize: 12 }}>
              <label style={{ display: 'block', color: 'var(--text-body, #eaecef)', fontWeight: 500, marginBottom: 8 }}>Đăng ký các gói tiện ích gia tăng:</label>
              {[
                { title: 'Tài khoản Giao dịch Phái sinh MXV', desc: 'Kết nối liên thông Sở Giao dịch Hàng hóa Việt Nam' },
                { title: 'Dịch vụ Thông báo SMS Biến động tài khoản', desc: 'Nhận tin nhắn SMS tức thì khi khớp lệnh & nộp/rút tiền' },
              ].map((pkg) => (
                <div key={pkg.title} style={{
                  padding: 12, background: 'var(--canvas-dark, #0b0e11)',
                  border: '1px solid var(--hairline-on-dark, #2b3139)',
                  borderRadius: 'var(--radius-md, 6px)',
                  display: 'flex', alignItems: 'center', justifyContent: 'space-between',
                }}>
                  <div>
                    <div style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{pkg.title}</div>
                    <div style={{ color: 'var(--text-muted-strong, #929aa5)' }}>{pkg.desc}</div>
                  </div>
                  <input type="checkbox" defaultChecked style={{ accentColor: 'var(--primary, #fcd535)', width: 16, height: 16 }} />
                </div>
              ))}
            </div>
          )}

          {step === 4 && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 16, fontSize: 12 }}>
              <div style={{
                padding: 16, background: 'var(--trading-up-bg, rgba(14,203,129,0.12))',
                border: '1px solid var(--trading-up, #0ecb81)',
                color: 'var(--trading-up, #0ecb81)',
                borderRadius: 'var(--radius-md, 6px)',
                display: 'flex', alignItems: 'flex-start', gap: 12,
              }}>
                <CheckCircle style={{ width: 20, height: 20, flexShrink: 0, marginTop: 2 }} />
                <div>
                  <div style={{ fontWeight: 700 }}>Hồ sơ đăng ký đã sẵn sàng!</div>
                  <div style={{ color: 'var(--text-on-dark, #ffffff)', marginTop: 4 }}>
                    Bằng việc bấm nút &quot;Ký Hợp Đồng &amp; Hoàn Tất&quot;, Quý khách đồng ý với các Điều khoản &amp; Điều kiện giao dịch hàng hóa phái sinh tại SACT.
                  </div>
                </div>
              </div>
            </div>
          )}

          <div style={{ display: 'flex', gap: 12, marginTop: 24 }}>
            {step > 1 && (
              <button
                type="button"
                onClick={() => setStep((step - 1) as any)}
                style={{
                  width: '33%', background: 'var(--surface-elevated-dark, #2b3139)',
                  color: 'var(--text-on-dark, #ffffff)', fontWeight: 500,
                  padding: '10px 0', borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
                }}
              >
                Quay lại
              </button>
            )}
            <button
              type="submit"
              disabled={loading}
              className="submit-btn"
              style={{ flex: 1, fontSize: 12 }}
            >
              {loading ? 'Đang kích hoạt tài khoản...' : step === 4 ? 'Ký Hợp Đồng & Hoàn Tất' : 'Tiếp Theo'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
