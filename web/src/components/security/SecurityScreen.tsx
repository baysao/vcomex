'use client';

import React, { useState } from 'react';
import { ShieldCheck, KeyRound, Smartphone } from 'lucide-react';
import TwoFactorSetup from './TwoFactorSetup';
import DeviceManagement from './DeviceManagement';

const tabBtnBase: React.CSSProperties = {
  padding: '12px 16px',
  display: 'flex',
  alignItems: 'center',
  gap: 8,
  border: 'none',
  borderBottom: '2px solid transparent',
  background: 'transparent',
  fontSize: 12,
  fontWeight: 700,
  cursor: 'pointer',
};

type SecurityTab = 'TWO_FACTOR' | 'PASSWORD' | 'DEVICES';

/**
 * 07-10-FIX F1 — Vỏ màn Bảo mật cho nhà đầu tư (guide §3.8).
 *
 * Gắn 3 phần đã có/sẽ có: đăng ký 2FA (`TwoFactorSetup`), đổi mật khẩu đăng
 * nhập (form dưới đây), thiết bị đã xác minh (`DeviceManagement`). Hai component
 * cũ trước đây import ở 0 nơi — từ giờ được mount thật ở route `/security`.
 *
 * Ranh giới nói rõ: 2FA và thiết bị hiện chỉ quản lý state cục bộ (chưa có API
 * backend cho investor — ngoài phạm vi 6 plan backend đã chốt). Form đổi mật
 * khẩu cũng vậy: nút ở trạng thái disabled kèm chú thích, KHÔNG giả vờ đổi được.
 */
export default function SecurityScreen() {
  const [activeTab, setActiveTab] = useState<SecurityTab>('TWO_FACTOR');

  const tabStyle = (active: boolean): React.CSSProperties => ({
    ...tabBtnBase,
    borderBottom: active ? '2px solid var(--primary, #fcd535)' : '2px solid transparent',
    color: active ? 'var(--primary, #fcd535)' : 'var(--text-muted, #707a8a)',
    background: active ? 'var(--surface-card-dark, #1e2329)' : 'transparent',
  });

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      <div
        style={{
          display: 'flex',
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
          gap: 8,
          fontSize: 12,
          fontWeight: 700,
        }}
      >
        <button type="button" onClick={() => setActiveTab('TWO_FACTOR')} style={tabStyle(activeTab === 'TWO_FACTOR')}>
          <ShieldCheck style={{ width: 16, height: 16 }} />
          <span>1. Xác Thực 2 Yếu Tố</span>
        </button>
        <button type="button" onClick={() => setActiveTab('PASSWORD')} style={tabStyle(activeTab === 'PASSWORD')}>
          <KeyRound style={{ width: 16, height: 16 }} />
          <span>2. Mật Khẩu Đăng Nhập</span>
        </button>
        <button type="button" onClick={() => setActiveTab('DEVICES')} style={tabStyle(activeTab === 'DEVICES')}>
          <Smartphone style={{ width: 16, height: 16 }} />
          <span>3. Thiết Bị Đã Xác Minh</span>
        </button>
      </div>

      <div>
        {activeTab === 'TWO_FACTOR' && <TwoFactorSetup />}
        {activeTab === 'PASSWORD' && <PasswordChangeForm />}
        {activeTab === 'DEVICES' && <DeviceManagement />}
      </div>
    </div>
  );
}

/**
 * Form đổi mật khẩu đăng nhập (guide §3.8: mật khẩu hiện tại, mật khẩu mới,
 * nhập lại mật khẩu mới; hiện tại và mới phải khác nhau).
 *
 * CỐ Ý DISABLED: chưa có endpoint đổi mật khẩu cho investor. Một form "đổi
 * được" mà chỉ setState local là nói dối nguy hiểm hơn là nút mờ — nên nút ở
 * trạng thái disabled kèm chú thích cho tới khi có API (ngoài phạm vi 6 plan
 * backend hiện tại).
 */
function PasswordChangeForm() {
  return (
    <div
      style={{
        padding: 20,
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-lg, 8px)',
        color: 'var(--text-on-dark, #ffffff)',
      }}
    >
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          gap: 12,
          marginBottom: 16,
          color: 'var(--primary, #fcd535)',
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
          paddingBottom: 12,
        }}
      >
        <KeyRound style={{ width: 24, height: 24 }} />
        <h3 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>
          Đổi Mật Khẩu Đăng Nhập
        </h3>
      </div>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 12, opacity: 0.55 }}>
        {['Mật khẩu hiện tại', 'Mật khẩu mới', 'Nhập lại mật khẩu mới'].map((label) => (
          <label key={label} style={{ display: 'flex', flexDirection: 'column', gap: 6, fontSize: 12 }}>
            <span style={{ color: 'var(--text-muted, #707a8a)' }}>{label}</span>
            <input
              type="password"
              disabled
              placeholder="••••••"
              style={{
                padding: '10px 12px',
                background: 'var(--canvas-dark, #0b0e11)',
                border: '1px solid var(--hairline-on-dark, #2b3139)',
                borderRadius: 'var(--radius-sm, 4px)',
                color: 'var(--text-on-dark, #ffffff)',
              }}
            />
          </label>
        ))}
        <button
          type="button"
          disabled
          title="Chưa có API đổi mật khẩu cho nhà đầu tư — nút mở khi có backend"
          style={{
            padding: '10px',
            borderRadius: 'var(--radius-sm, 4px)',
            fontWeight: 700,
            cursor: 'not-allowed',
          }}
        >
          Tiếp Tục (cần backend)
        </button>
        <p style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>
          Chức năng đổi mật khẩu yêu cầu API phía server — hiện chưa có trong phạm vi
          6 plan backend đã chốt. Mật khẩu hiện tại và mật khẩu mới phải khác nhau
          (quy tắc guide §3.8) sẽ được kiểm khi API có mặt.
        </p>
      </div>
    </div>
  );
}
