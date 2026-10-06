'use client';

import React from 'react';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import SecurityScreen from '@/components/security/SecurityScreen';
import { ShieldCheck } from 'lucide-react';

/**
 * 07-10-FIX F1 — Trang Bảo mật cho nhà đầu tư (guide §3.8).
 * Route `/security`: đăng ký 2FA, đổi mật khẩu đăng nhập, thiết bị đã xác minh.
 */
export default function SecurityPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();

  return (
    <div
      style={{
        minHeight: '100vh',
        background: 'var(--canvas-dark, #0b0e11)',
        color: 'var(--text-on-dark, #ffffff)',
        display: 'flex',
        flexDirection: 'column',
        fontFamily: 'var(--font-text)',
      }}
    >
      <AccountHeader
        account={account}
        wsLatencyMs={wsLatencyMs}
        wsConnected={wsConnected}
        onOpenHotkeysModal={() => {}}
      />

      <main
        style={{
          flex: 1,
          padding: 24,
          paddingBottom: 76,
          maxWidth: 1280,
          width: '100%',
          margin: '0 auto',
          display: 'flex',
          flexDirection: 'column',
          gap: 24,
        }}
      >
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: 12,
            borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
            paddingBottom: 16,
          }}
        >
          <ShieldCheck style={{ width: 28, height: 28, color: 'var(--primary, #fcd535)' }} />
          <div>
            <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>
              Bảo Mật (HDSD 3.8)
            </h1>
            <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
              Xác thực 2 yếu tố, mật khẩu đăng nhập và thiết bị đã xác minh
            </p>
          </div>
        </div>

        <SecurityScreen />
      </main>
    </div>
  );
}
