'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { ArrowLeft, UserPlus, CheckCircle, Upload, ShieldCheck } from 'lucide-react';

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

  const handleNext = (e: React.FormEvent) => {
    e.preventDefault();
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
    <div className="login-container min-h-screen py-8">
      <div className="login-card max-w-xl w-full">
        <div className="mb-4">
          <Link href="/login" className="inline-flex items-center text-xs text-[#929aa5] hover:text-[#fcd535]">
            <ArrowLeft className="w-4 h-4 mr-1" /> Quay lại Đăng nhập
          </Link>
        </div>

        <div className="login-header">
          <div className="login-logo-box">
            <UserPlus className="w-8 h-8 text-[#fcd535]" />
          </div>
          <h1 className="login-title">Mở Tài Khoản Giao Dịch Trực Tuyến</h1>
          <p className="login-subtitle">Đăng ký 100% Online eKYC - Kích hoạt ngay trong 5 phút</p>
        </div>

        {/* 4 Steps Indicator */}
        <div className="flex justify-between items-center mb-6 text-xs border-b border-[#2b3139] pb-3">
          <span className={step >= 1 ? 'text-[#fcd535] font-bold' : 'text-[#707a8a]'}>1. Thông tin</span>
          <span className="text-[#707a8a]">&gt;</span>
          <span className={step >= 2 ? 'text-[#fcd535] font-bold' : 'text-[#707a8a]'}>2. eKYC CCCD</span>
          <span className="text-[#707a8a]">&gt;</span>
          <span className={step >= 3 ? 'text-[#fcd535] font-bold' : 'text-[#707a8a]'}>3. Dịch vụ</span>
          <span className="text-[#707a8a]">&gt;</span>
          <span className={step >= 4 ? 'text-[#fcd535] font-bold' : 'text-[#707a8a]'}>4. Ký HĐ</span>
        </div>

        <form onSubmit={handleNext} className="login-form">
          {step === 1 && (
            <div className="space-y-4">
              <div className="form-group">
                <label className="form-label">Họ và Tên (theo CCCD)</label>
                <input
                  type="text"
                  value={formData.fullName}
                  onChange={(e) => setFormData({ ...formData, fullName: e.target.value })}
                  placeholder="Ví dụ: NGUYỄN VĂN A"
                  required
                  className="form-input uppercase"
                />
              </div>

              <div className="grid grid-cols-2 gap-3">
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
                  className="form-input bg-[#0b0e11]"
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
            <div className="space-y-4">
              <p className="text-xs text-[#929aa5]">
                Tải lên ảnh chụp 2 mặt CMND/CCCD bản chính để hệ thống tự động bóc tách dữ liệu AI.
              </p>
              <div className="grid grid-cols-2 gap-4">
                <div className="p-4 border border-dashed border-[#2b3139] hover:border-[#fcd535] rounded text-center cursor-pointer bg-[#0b0e11]">
                  <Upload className="w-8 h-8 text-[#707a8a] mx-auto mb-2" />
                  <span className="text-xs text-[#eaecef] block font-medium">Mặt Trước CCCD</span>
                  <span className="text-[10px] text-[#707a8a]">JPG, PNG &lt; 5MB</span>
                </div>
                <div className="p-4 border border-dashed border-[#2b3139] hover:border-[#fcd535] rounded text-center cursor-pointer bg-[#0b0e11]">
                  <Upload className="w-8 h-8 text-[#707a8a] mx-auto mb-2" />
                  <span className="text-xs text-[#eaecef] block font-medium">Mặt Sau CCCD</span>
                  <span className="text-[10px] text-[#707a8a]">JPG, PNG &lt; 5MB</span>
                </div>
              </div>
            </div>
          )}

          {step === 3 && (
            <div className="space-y-3 text-xs">
              <label className="block text-[#eaecef] font-medium mb-2">Đăng ký các gói tiện ích gia tăng:</label>
              <div className="p-3 bg-[#0b0e11] border border-[#2b3139] rounded flex items-center justify-between">
                <div>
                  <div className="font-bold text-white">Tài khoản Giao dịch Phái sinh MXV</div>
                  <div className="text-[#929aa5]">Kết nối liên thông Sở Giao dịch Hàng hóa Việt Nam</div>
                </div>
                <input type="checkbox" defaultChecked className="accent-[#fcd535] w-4 h-4" />
              </div>
              <div className="p-3 bg-[#0b0e11] border border-[#2b3139] rounded flex items-center justify-between">
                <div>
                  <div className="font-bold text-white">Dịch vụ Thông báo SMS Biến động tài khoản</div>
                  <div className="text-[#929aa5]">Nhận tin nhắn SMS tức thì khi khớp lệnh & nộp/rút tiền</div>
                </div>
                <input type="checkbox" defaultChecked className="accent-[#fcd535] w-4 h-4" />
              </div>
            </div>
          )}

          {step === 4 && (
            <div className="space-y-4 text-xs">
              <div className="p-4 bg-[rgba(14,203,129,0.1)] border border-[#0ecb81] text-[#0ecb81] rounded flex items-start space-x-3">
                <CheckCircle className="w-5 h-5 flex-shrink-0 mt-0.5" />
                <div>
                  <div className="font-bold">Hồ sơ đăng ký đã sẵn sàng!</div>
                  <div className="text-white mt-1">
                    Bằng việc bấm nút &quot;Ký Hợp Đồng &amp; Hoàn Tất&quot;, Quý khách đồng ý với các Điều khoản &amp; Điều kiện giao dịch hàng hóa phái sinh tại FCom.
                  </div>
                </div>
              </div>
            </div>
          )}

          <div className="flex space-x-3 mt-6">
            {step > 1 && (
              <button
                type="button"
                onClick={() => setStep((step - 1) as any)}
                className="w-1/3 bg-[#2b3139] hover:bg-[#363e47] text-white font-medium py-2.5 rounded text-xs transition-colors"
              >
                Quay lại
              </button>
            )}
            <button
              type="submit"
              disabled={loading}
              className="flex-1 bg-[#fcd535] hover:bg-[#f0b90b] text-[#181a20] font-bold py-2.5 rounded text-xs transition-colors"
            >
              {loading ? 'Đang kích hoạt tài khoản...' : step === 4 ? 'Ký Hợp Đồng & Hoàn Tất' : 'Tiếp Theo'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
