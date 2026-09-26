'use client';

import React from 'react';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import SupportCenter from '@/components/support/SupportCenter';
import { HelpCircle } from 'lucide-react';

export default function SupportPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();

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
            <HelpCircle className="w-7 h-7 text-[#fcd535]" />
            <div>
              <h1 className="text-xl font-bold text-white">Hỗ Trợ Khách Hàng &amp; Thông Số Kỹ Thuật (HDSD 3.6)</h1>
              <p className="text-xs text-[#707a8a]">
                Tổng đài tư vấn 24/7, sổ tay thông số hợp đồng MXV &amp; mạng lưới chi nhánh CTCK FCom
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
