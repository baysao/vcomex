'use client';

import React, { useState } from 'react';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import AssetSummaryView from '@/components/account/AssetSummaryView';
import CashStatementTable from '@/components/account/CashStatementTable';
import OrderHistoryTable from '@/components/account/OrderHistoryTable';
import TradeHistoryTable from '@/components/account/TradeHistoryTable';
import RealizedPnLTable from '@/components/account/RealizedPnLTable';
import {
  AssetSummaryDetail,
  CashLedgerEntry,
  OrderAuditRecord,
  ExecutionRecord,
  RealizedPnLEntry,
} from '@/types/report';
import { UserCheck, PieChart, FileText, ListFilter, Activity, TrendingUp } from 'lucide-react';

const MOCK_ASSET_SUMMARY: AssetSummaryDetail = {
  subAccountNo: '045C000123-1',
  totalEquityVND: 512400000,
  cashTVKDVND: 150000000,
  cashMXVVND: 350000000,
  openPnLUSD: 500,
  openPnLVND: 12400000,
  initialMarginVND: 148750000,
  maintenanceMarginVND: 119000000,
  usableMarginVND: 213650000,
  marginRatio: 42.5,
  statusLevel: 'SAFE',
};

const MOCK_CASH_LEDGER: CashLedgerEntry[] = [
  {
    transactionId: 'LEDGER-8801',
    timestamp: '2026-09-25 14:30:10',
    transactionType: 'Nộp ký quỹ MXV',
    description: 'Chuyển tiền từ Tiền mặt TVKD sang Ký quỹ MXV',
    amountVND: -100000000,
    runningBalanceVND: 150000000,
  },
  {
    transactionId: 'LEDGER-8802',
    timestamp: '2026-09-25 10:15:22',
    transactionType: 'Chốt Lãi Vị Thế',
    description: 'Tất toán vị thế ZWEU24 (2 Lô)',
    amountVND: 24800000,
    runningBalanceVND: 250000000,
  },
  {
    transactionId: 'LEDGER-8803',
    timestamp: '2026-09-24 16:00:00',
    transactionType: 'Phí Giao Dịch',
    description: 'Trừ phí giao dịch MXV và TVKD phiên 24/09',
    amountVND: -700000,
    runningBalanceVND: 225200000,
  },
];

const MOCK_ORDER_HISTORY: OrderAuditRecord[] = [
  {
    orderId: 'ORD-10089',
    time: '2026-09-25 14:10:02',
    contractCode: 'ZWEU24',
    side: 'BUY',
    orderType: 'LO',
    price: 580.25,
    quantity: 2,
    status: 'FILLED',
    timeline: [
      { time: '14:10:02.102', status: 'PENDING', note: 'Gửi lệnh từ Client Web Trading' },
      { time: '14:10:02.115', status: 'SENT', note: 'Order Engine chuyển tiếp MXV Gateway' },
      { time: '14:10:02.145', status: 'MATCHED', note: 'Khớp toàn bộ 2 lô @ 580.25' },
    ],
  },
  {
    orderId: 'ORD-10090',
    time: '2026-09-25 11:05:40',
    contractCode: 'CLEV24',
    side: 'SELL',
    orderType: 'STP-L',
    price: 72.5,
    quantity: 1,
    status: 'CANCELLED',
    timeline: [
      { time: '11:05:40.012', status: 'PENDING', note: 'Gửi lệnh Stop-Limit' },
      { time: '11:15:00.000', status: 'CANCELLED', note: 'Khách hàng chủ động hủy lệnh' },
    ],
  },
];

const MOCK_EXECUTIONS: ExecutionRecord[] = [
  {
    executionId: 'FILL-99012',
    orderId: 'ORD-10089',
    matchTime: '2026-09-25 14:10:02.145',
    contractCode: 'ZWEU24',
    side: 'BUY',
    matchPrice: 580.25,
    matchQty: 2,
    mxvFeeVND: 250000,
    brokerFeeVND: 100000,
    netValueUSD: 58025,
  },
];

const MOCK_REALIZED_PNL: RealizedPnLEntry[] = [
  {
    contractCode: 'ZWEU24',
    totalClosedQty: 4,
    avgOpenPrice: 575.0,
    avgClosePrice: 585.0,
    grossPnLUSD: 1000,
    grossPnLVND: 24800000,
    totalFeeVND: 1400000,
    netPnLVND: 23400000,
  },
  {
    contractCode: 'CLEV24',
    totalClosedQty: 1,
    avgOpenPrice: 75.2,
    avgClosePrice: 74.0,
    grossPnLUSD: -1200,
    grossPnLVND: -29760000,
    totalFeeVND: 350000,
    netPnLVND: -30110000,
  },
];

export default function AccountManagementPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const [activeTab, setActiveTab] = useState<
    'ASSET' | 'CASH_STATEMENT' | 'ORDERS' | 'TRADES' | 'REALIZED_PNL'
  >('ASSET');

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
            <UserCheck className="w-7 h-7 text-[#fcd535]" />
            <div>
              <h1 className="text-xl font-bold text-white">Quản Lý &amp; Báo Cáo Tài Khoản (HDSD 3.5)</h1>
              <p className="text-xs text-[#707a8a]">
                Tổng hợp tài sản, sao kê dòng tiền, audit trail lịch sử đặt/khớp lệnh &amp; báo cáo Lãi/Lỗ
              </p>
            </div>
          </div>
        </div>

        {/* Tab Navigation */}
        <div className="flex border-b border-[#2b3139] space-x-2 text-xs font-bold overflow-x-auto">
          <button
            type="button"
            onClick={() => setActiveTab('ASSET')}
            className={`px-4 py-3 flex items-center space-x-2 border-b-2 transition-colors whitespace-nowrap ${
              activeTab === 'ASSET'
                ? 'border-[#fcd535] text-[#fcd535] bg-[#1e2329]'
                : 'border-transparent text-[#707a8a] hover:text-white'
            }`}
          >
            <PieChart className="w-4 h-4" />
            <span>1. Tổng Quan Tài Sản (NAV)</span>
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('CASH_STATEMENT')}
            className={`px-4 py-3 flex items-center space-x-2 border-b-2 transition-colors whitespace-nowrap ${
              activeTab === 'CASH_STATEMENT'
                ? 'border-[#fcd535] text-[#fcd535] bg-[#1e2329]'
                : 'border-transparent text-[#707a8a] hover:text-white'
            }`}
          >
            <FileText className="w-4 h-4" />
            <span>2. Sao Kê Tiền</span>
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('ORDERS')}
            className={`px-4 py-3 flex items-center space-x-2 border-b-2 transition-colors whitespace-nowrap ${
              activeTab === 'ORDERS'
                ? 'border-[#fcd535] text-[#fcd535] bg-[#1e2329]'
                : 'border-transparent text-[#707a8a] hover:text-white'
            }`}
          >
            <ListFilter className="w-4 h-4" />
            <span>3. Lịch Sử Đặt Lệnh</span>
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('TRADES')}
            className={`px-4 py-3 flex items-center space-x-2 border-b-2 transition-colors whitespace-nowrap ${
              activeTab === 'TRADES'
                ? 'border-[#fcd535] text-[#fcd535] bg-[#1e2329]'
                : 'border-transparent text-[#707a8a] hover:text-white'
            }`}
          >
            <Activity className="w-4 h-4" />
            <span>4. Lịch Sử Khớp Lệnh</span>
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('REALIZED_PNL')}
            className={`px-4 py-3 flex items-center space-x-2 border-b-2 transition-colors whitespace-nowrap ${
              activeTab === 'REALIZED_PNL'
                ? 'border-[#fcd535] text-[#fcd535] bg-[#1e2329]'
                : 'border-transparent text-[#707a8a] hover:text-white'
            }`}
          >
            <TrendingUp className="w-4 h-4" />
            <span>5. Báo Cáo Lãi / Lỗ Thực Hiện</span>
          </button>
        </div>

        {/* Tab Content Rendering */}
        <div>
          {activeTab === 'ASSET' && <AssetSummaryView asset={MOCK_ASSET_SUMMARY} />}
          {activeTab === 'CASH_STATEMENT' && (
            <CashStatementTable entries={MOCK_CASH_LEDGER} />
          )}
          {activeTab === 'ORDERS' && <OrderHistoryTable orders={MOCK_ORDER_HISTORY} />}
          {activeTab === 'TRADES' && <TradeHistoryTable executions={MOCK_EXECUTIONS} />}
          {activeTab === 'REALIZED_PNL' && (
            <RealizedPnLTable pnls={MOCK_REALIZED_PNL} />
          )}
        </div>
      </main>
    </div>
  );
}
