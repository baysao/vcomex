'use client';

import React, { useState } from 'react';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import OnlineConfirmationModal, { UnconfirmedOrder } from '@/components/utilities/OnlineConfirmationModal';
import PriceAlertModal from '@/components/utilities/PriceAlertModal';
import { Wrench, Bell, FileCheck } from 'lucide-react';

const MOCK_UNCONFIRMED_ORDERS: UnconfirmedOrder[] = [
  {
    orderId: 'ORD-8801',
    orderTime: '2026-09-25 14:15:20',
    contractCode: 'ZWEU24',
    side: 'BUY',
    price: 580.0,
    quantity: 2,
    matchPrice: 580.0,
    matchQty: 2,
    status: 'FILLED',
  },
  {
    orderId: 'ORD-8802',
    orderTime: '2026-09-25 11:30:45',
    contractCode: 'CLEV24',
    side: 'SELL',
    price: 74.5,
    quantity: 1,
    matchPrice: 74.5,
    matchQty: 1,
    status: 'FILLED',
  },
];

export default function UtilitiesPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const [activeTab, setActiveTab] = useState<'CONFIRMATION' | 'PRICE_ALERTS'>('CONFIRMATION');

  const handleConfirmAll = (pin: string, otp: string) => {
    console.log('Confirmed all orders with PIN & OTP');
  };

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
            <Wrench className="w-7 h-7 text-[#fcd535]" />
            <div>
              <h1 className="text-xl font-bold text-white">Trung Tâm Tiện Ích Bổ Trợ (HDSD 3.4)</h1>
              <p className="text-xs text-[#707a8a]">
                Xác nhận lệnh online bằng chữ ký điện tử &amp; Cài đặt cảnh báo giá phái sinh tự động
              </p>
            </div>
          </div>
        </div>

        {/* Navigation Tabs */}
        <div className="flex border-b border-[#2b3139] space-x-2 text-xs font-bold">
          <button
            type="button"
            onClick={() => setActiveTab('CONFIRMATION')}
            className={`px-4 py-3 flex items-center space-x-2 border-b-2 transition-colors ${
              activeTab === 'CONFIRMATION'
                ? 'border-[#fcd535] text-[#fcd535] bg-[#1e2329]'
                : 'border-transparent text-[#707a8a] hover:text-white'
            }`}
          >
            <FileCheck className="w-4 h-4" />
            <span>1. Xác Nhận Lệnh Online (Ký Số)</span>
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('PRICE_ALERTS')}
            className={`px-4 py-3 flex items-center space-x-2 border-b-2 transition-colors ${
              activeTab === 'PRICE_ALERTS'
                ? 'border-[#fcd535] text-[#fcd535] bg-[#1e2329]'
                : 'border-transparent text-[#707a8a] hover:text-white'
            }`}
          >
            <Bell className="w-4 h-4" />
            <span>2. Cảnh Báo Giá Phái Sinh</span>
          </button>
        </div>

        {/* Content */}
        <div>
          {activeTab === 'CONFIRMATION' && (
            <OnlineConfirmationModal
              unconfirmedOrders={MOCK_UNCONFIRMED_ORDERS}
              onConfirmAll={handleConfirmAll}
            />
          )}

          {activeTab === 'PRICE_ALERTS' && <PriceAlertModal />}
        </div>
      </main>
    </div>
  );
}
