'use client';

import React, { useState } from 'react';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import ProfileForm from '@/components/settings/ProfileForm';
import ServiceSubscription from '@/components/settings/ServiceSubscription';
import { Settings, User, Bell } from 'lucide-react';

export default function SettingsPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const [activeTab, setActiveTab] = useState<'PROFILE' | 'SUBSCRIPTION'>('PROFILE');

  return (
    <div className="min-h-screen bg-[#0b0e11] text-white flex flex-col font-sans">
      {/* Header */}
      <AccountHeader
        account={account}
        wsLatencyMs={wsLatencyMs}
        wsConnected={wsConnected}
        onOpenHotkeysModal={() => {}}
      />

      {/* Main Container */}
      <main className="flex-1 p-6 max-w-7xl w-full mx-auto space-y-6">
        {/* Title */}
        <div className="flex items-center justify-between border-b border-[#2b3139] pb-4">
          <div className="flex items-center space-x-3">
            <Settings className="w-7 h-7 text-[#fcd535]" />
            <div>
              <h1 className="text-xl font-bold text-white">Cài Đặt Tài Khoản &amp; Đăng Ký Dịch Vụ (HDSD 3.7)</h1>
              <p className="text-xs text-[#707a8a]">
                Quản lý hồ sơ cá nhân KYC, cập nhật thông tin liên hệ &amp; tùy chỉnh dịch vụ báo cáo
              </p>
            </div>
          </div>
        </div>

        {/* Navigation Tabs */}
        <div className="flex border-b border-[#2b3139] space-x-2 text-xs font-bold">
          <button
            type="button"
            onClick={() => setActiveTab('PROFILE')}
            className={`px-4 py-3 flex items-center space-x-2 border-b-2 transition-colors ${
              activeTab === 'PROFILE'
                ? 'border-[#fcd535] text-[#fcd535] bg-[#1e2329]'
                : 'border-transparent text-[#707a8a] hover:text-white'
            }`}
          >
            <User className="w-4 h-4" />
            <span>1. Hồ Sơ Cá Nhân &amp; KYC</span>
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('SUBSCRIPTION')}
            className={`px-4 py-3 flex items-center space-x-2 border-b-2 transition-colors ${
              activeTab === 'SUBSCRIPTION'
                ? 'border-[#fcd535] text-[#fcd535] bg-[#1e2329]'
                : 'border-transparent text-[#707a8a] hover:text-white'
            }`}
          >
            <Bell className="w-4 h-4" />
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
