'use client';

import React, { useState } from 'react';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import { useLanguage } from '@/context/LanguageContext';
import { ShieldAlert, Lock, Eye, EyeOff, CheckCircle } from 'lucide-react';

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
      <div className="modal-card max-w-md w-full p-6 bg-[#1e2329] border border-[#2b3139] rounded-lg shadow-2xl">
        <div className="flex items-center space-x-3 mb-4 text-[#fcd535]">
          <ShieldAlert className="w-7 h-7 flex-shrink-0" />
          <h2 className="text-lg font-bold text-white">{t('firstTimeLoginTitle')}</h2>
        </div>

        <p className="text-xs text-[#929aa5] mb-5 leading-relaxed">
          {t('firstTimeLoginNotice')}
        </p>

        {error && (
          <div className="mb-4 p-3 bg-[rgba(246,70,93,0.15)] border border-[#f6465d] text-[#f6465d] text-xs rounded">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-4 text-xs">
          {/* Mật khẩu Đăng nhập mới */}
          <div>
            <label className="block text-[#eaecef] mb-1 font-medium">{t('newPassword')}</label>
            <div className="relative">
              <input
                type={showPass ? 'text' : 'password'}
                value={newPassword}
                onChange={(e) => setNewPassword(e.target.value)}
                placeholder="Tối thiểu 8 ký tự"
                required
                className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white placeholder-[#707a8a] focus:border-[#fcd535] outline-none"
              />
              <button
                type="button"
                onClick={() => setShowPass(!showPass)}
                className="absolute right-3 top-2.5 text-[#707a8a] hover:text-white"
              >
                {showPass ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
              </button>
            </div>
          </div>

          <div>
            <label className="block text-[#eaecef] mb-1 font-medium">{t('confirmNewPassword')}</label>
            <input
              type={showPass ? 'text' : 'password'}
              value={confirmNewPassword}
              onChange={(e) => setConfirmNewPassword(e.target.value)}
              placeholder="Nhập lại mật khẩu mới"
              required
              className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white placeholder-[#707a8a] focus:border-[#fcd535] outline-none"
            />
          </div>

          {/* Mật khẩu PIN Giao dịch mới */}
          <div className="pt-2 border-t border-[#2b3139]">
            <label className="block text-[#eaecef] mb-1 font-medium">{t('newPin')}</label>
            <div className="relative">
              <input
                type={showPin ? 'text' : 'password'}
                value={newPin}
                onChange={(e) => setNewPin(e.target.value)}
                placeholder="6 chữ số bảo mật giao dịch"
                maxLength={6}
                required
                className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white placeholder-[#707a8a] focus:border-[#fcd535] outline-none tabular-nums"
              />
              <button
                type="button"
                onClick={() => setShowPin(!showPin)}
                className="absolute right-3 top-2.5 text-[#707a8a] hover:text-white"
              >
                {showPin ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
              </button>
            </div>
          </div>

          <div>
            <label className="block text-[#eaecef] mb-1 font-medium">{t('confirmNewPin')}</label>
            <input
              type={showPin ? 'text' : 'password'}
              value={confirmNewPin}
              onChange={(e) => setConfirmNewPin(e.target.value)}
              placeholder="Nhập lại mã PIN 6 chữ số"
              maxLength={6}
              required
              className="w-full bg-[#0b0e11] border border-[#2b3139] rounded px-3 py-2 text-white placeholder-[#707a8a] focus:border-[#fcd535] outline-none tabular-nums"
            />
          </div>

          <button
            type="submit"
            disabled={loading}
            className="w-full mt-4 bg-[#fcd535] hover:bg-[#f0b90b] text-[#181a20] font-bold py-2.5 rounded text-sm transition-colors"
          >
            {loading ? 'Đang cập nhật...' : t('confirm')}
          </button>
        </form>
      </div>
    </div>
  );
}
