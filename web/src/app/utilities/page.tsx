'use client';

import React, { useState } from 'react';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import NoSourcePanel from '@/components/account/NoSourcePanel';
import PriceAlertModal from '@/components/utilities/PriceAlertModal';
import { Wrench, Bell, FileCheck } from 'lucide-react';

// 07-18: đã bỏ `MOCK_UNCONFIRMED_ORDERS` + `OnlineConfirmationModal` ở trang này.
// Danh sách bịa `ORD-8801`/`ORD-8802` kèm form PIN/OTP mà `handleConfirmAll` chỉ
// `console.log` khiến nhà đầu tư tưởng đã ký được lệnh thật. Không có nguồn
// trạng thái ký nên hiện "chưa có nguồn"; `OnlineConfirmationModal` được giữ lại
// cho kế hoạch xác nhận lệnh sau này.

export default function UtilitiesPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const [activeTab, setActiveTab] = useState<'CONFIRMATION' | 'PRICE_ALERTS'>('CONFIRMATION');

  const tabStyle = (active: boolean): React.CSSProperties => ({
    padding: '12px 16px', display: 'flex', alignItems: 'center', gap: 8,
    border: 'none', borderBottom: active
      ? '2px solid var(--primary, #fcd535)'
      : '2px solid transparent',
    background: active ? 'var(--surface-card-dark, #1e2329)' : 'transparent',
    color: active ? 'var(--primary, #fcd535)' : 'var(--text-muted, #707a8a)',
    fontSize: 12, fontWeight: 700, cursor: 'pointer',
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
            <Wrench style={{ width: 28, height: 28, color: 'var(--primary, #fcd535)' }} />
            <div>
              <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Trung Tâm Tiện Ích Bổ Trợ (HDSD 3.4)</h1>
              <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                Xác nhận lệnh online bằng chữ ký điện tử &amp; Cài đặt cảnh báo giá phái sinh tự động
              </p>
            </div>
          </div>
        </div>

        {/* Navigation Tabs */}
        <div style={{ display: 'flex', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', gap: 8, fontSize: 12, fontWeight: 700 }}>
          <button type="button" onClick={() => setActiveTab('CONFIRMATION')} style={tabStyle(activeTab === 'CONFIRMATION')}>
            <FileCheck style={{ width: 16, height: 16 }} />
            <span>1. Xác Nhận Lệnh Online (Ký Số)</span>
          </button>

          <button type="button" onClick={() => setActiveTab('PRICE_ALERTS')} style={tabStyle(activeTab === 'PRICE_ALERTS')}>
            <Bell style={{ width: 16, height: 16 }} />
            <span>2. Cảnh Báo Giá Phái Sinh</span>
          </button>
        </div>

        {/* Content */}
        <div>
          {activeTab === 'CONFIRMATION' && (
            <NoSourcePanel
              title="Xác nhận lệnh online chưa có nguồn dữ liệu"
              detail="Hệ thống chưa lưu trạng thái khách đã ký phiếu, nên chưa xác định được phiếu nào còn chờ xác nhận. Tính năng này sẽ nối vào nguồn thật ở kế hoạch riêng."
            />
          )}

          {activeTab === 'PRICE_ALERTS' && <PriceAlertModal />}
        </div>
      </main>
    </div>
  );
}
