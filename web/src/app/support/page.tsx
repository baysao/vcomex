'use client';

import React from 'react';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import SupportCenter from '@/components/support/SupportCenter';
import { HelpCircle } from 'lucide-react';

export default function SupportPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();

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
            <HelpCircle style={{ width: 28, height: 28, color: 'var(--primary, #fcd535)' }} />
            <div>
              <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Hỗ Trợ Khách Hàng &amp; Thông Số Kỹ Thuật (HDSD 3.6)</h1>
              <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                Tổng đài tư vấn 24/7, sổ tay thông số hợp đồng MXV &amp; mạng lưới chi nhánh CTCK SACT
              </p>
            </div>
          </div>
        </div>

        {/* Support Center Component */}
        <SupportCenter />
      </main>
    </div>
  );
}
