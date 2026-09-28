'use client';

import React, { useState } from 'react';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import ProfileForm from '@/components/settings/ProfileForm';
import ServiceSubscription from '@/components/settings/ServiceSubscription';
import { Settings, User, Bell } from 'lucide-react';

const tabBtnBase: React.CSSProperties = {
  padding: '12px 16px', display: 'flex', alignItems: 'center', gap: 8,
  border: 'none', borderBottom: '2px solid transparent', background: 'transparent',
  fontSize: 12, fontWeight: 700, cursor: 'pointer',
};

export default function SettingsPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const [activeTab, setActiveTab] = useState<'PROFILE' | 'SUBSCRIPTION'>('PROFILE');

  const tabStyle = (active: boolean): React.CSSProperties => ({
    ...tabBtnBase,
    borderBottom: active ? '2px solid var(--primary, #fcd535)' : '2px solid transparent',
    color: active ? 'var(--primary, #fcd535)' : 'var(--text-muted, #707a8a)',
    background: active ? 'var(--surface-card-dark, #1e2329)' : 'transparent',
  });

  return (
    <div style={{
      minHeight: '100vh', background: 'var(--canvas-dark, #0b0e11)',
      color: 'var(--text-on-dark, #ffffff)', display: 'flex', flexDirection: 'column',
      fontFamily: 'var(--font-text)',
    }}>
      {/* Header */}
      <AccountHeader
        account={account}
        wsLatencyMs={wsLatencyMs}
        wsConnected={wsConnected}
        onOpenHotkeysModal={() => {}}
      />

      {/* Main Container */}
      <main style={{ flex: 1, padding: 24, paddingBottom: 76, maxWidth: 1280, width: '100%', margin: '0 auto', display: 'flex', flexDirection: 'column', gap: 24 }}>
        {/* Title */}
        <div style={{
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 16,
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <Settings style={{ width: 28, height: 28, color: 'var(--primary, #fcd535)' }} />
            <div>
              <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Cài Đặt Tài Khoản &amp; Đăng Ký Dịch Vụ (HDSD 3.7)</h1>
              <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                Quản lý hồ sơ cá nhân KYC, cập nhật thông tin liên hệ &amp; tùy chỉnh dịch vụ báo cáo
              </p>
            </div>
          </div>
        </div>

        {/* Navigation Tabs */}
        <div style={{ display: 'flex', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', gap: 8, fontSize: 12, fontWeight: 700 }}>
          <button type="button" onClick={() => setActiveTab('PROFILE')} style={tabStyle(activeTab === 'PROFILE')}>
            <User style={{ width: 16, height: 16 }} />
            <span>1. Hồ Sơ Cá Nhân &amp; KYC</span>
          </button>

          <button type="button" onClick={() => setActiveTab('SUBSCRIPTION')} style={tabStyle(activeTab === 'SUBSCRIPTION')}>
            <Bell style={{ width: 16, height: 16 }} />
            <span>2. Đăng Ký Dịch Vụ Giá Trị Gia Tăng</span>
          </button>
        </div>

        {/* Content */}
        <div>
          {activeTab === 'PROFILE' && <ProfileForm />}
          {activeTab === 'SUBSCRIPTION' && <ServiceSubscription />}
        </div>
      </main>
    </div>
  );
}
