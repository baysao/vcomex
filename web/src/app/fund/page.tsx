'use client';

import React, { useState } from 'react';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import BankTransferForm from '@/components/fund/BankTransferForm';
import MXVFundTransferForm from '@/components/fund/MXVFundTransferForm';
import InternalTransferForm from '@/components/fund/InternalTransferForm';
import FundHistoryTable from '@/components/fund/FundHistoryTable';
import { LinkedBankAccount, FundBalanceSummary, FundTransferRequest } from '@/types/fund';
import { Wallet, ArrowDownUp, Building2, RefreshCw, History } from 'lucide-react';

const MOCK_BANK_ACCOUNTS: LinkedBankAccount[] = [
  {
    bankId: 'BANK-01',
    bankCode: 'VCB',
    bankName: 'Ngân hàng TMCP Ngoại Thương Việt Nam (Vietcombank)',
    accountNo: '1012345678',
    accountName: 'NGUYEN VAN A',
    branch: 'Sở Giao Dịch Hà Nội',
    isDefault: true,
    dailyLimitVND: 500000000,
  },
  {
    bankId: 'BANK-02',
    bankCode: 'BIDV',
    bankName: 'Ngân hàng TMCP Đầu tư và Phát triển Việt Nam',
    accountNo: '2151000998877',
    accountName: 'NGUYEN VAN A',
    branch: 'Chi nhánh Cầu Giấy',
    isDefault: false,
    dailyLimitVND: 500000000,
  },
];

const MOCK_SUB_ACCOUNTS = ['045C000123-1', '045C000123-2', '045C000123-3'];

export default function FundManagementPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const [activeTab, setActiveTab] = useState<'MXV' | 'BANK' | 'INTERNAL' | 'HISTORY'>('MXV');

  // Dynamic balance state for demonstration
  const [fundBalance, setFundBalance] = useState<FundBalanceSummary>({
    subAccountNo: account.subAccountNo,
    cashTVKDVND: account.cashTVKD,
    usableCashTVKDVND: account.cashTVKD,
    cashMXVVND: account.cashMXV,
    usableMarginMXVVND: account.usableMarginVND,
    withdrawableBankVND: account.cashTVKD,
    dailyWithdrawnVND: 50000000,
    dailyLimitVND: 500000000,
  });

  const [history, setHistory] = useState<FundTransferRequest[]>([
    {
      requestId: 'FT-9901',
      subAccountNo: '045C000123-1',
      transferType: 'MXV_DEPOSIT',
      amountVND: 100000000,
      sourceAccount: '045C000123-1',
      targetAccount: 'MXV_ACCOUNT',
      feeVND: 0,
      note: 'Nop ky quy Mo Vi the MXV',
      status: 'SUCCESS',
      transactionTime: '2026-09-25 09:15:30',
    },
    {
      requestId: 'FT-9902',
      subAccountNo: '045C000123-1',
      transferType: 'BANK_WITHDRAW',
      amountVND: 50000000,
      sourceAccount: '045C000123-1',
      targetAccount: '1012345678',
      targetBankCode: 'VCB',
      targetBankName: 'Vietcombank',
      feeVND: 11000,
      note: 'Rut tien ve tai khoan ngan hang',
      status: 'SUCCESS',
      transactionTime: '2026-09-24 16:40:12',
    },
    {
      requestId: 'FT-9903',
      subAccountNo: '045C000123-1',
      transferType: 'INTERNAL',
      amountVND: 30000000,
      sourceAccount: '045C000123-1',
      targetAccount: '045C000123-2',
      feeVND: 0,
      note: 'Chuyen tien noi bo tieu khoan',
      status: 'SUCCESS',
      transactionTime: '2026-09-23 11:20:00',
    },
  ]);

  const handleCreateTransfer = (req: Partial<FundTransferRequest>) => {
    const nowStr = new Date().toISOString().replace('T', ' ').substring(0, 19);
    const newReq: FundTransferRequest = {
      requestId: `FT-${Math.floor(1000 + Math.random() * 9000)}`,
      subAccountNo: req.subAccountNo || account.subAccountNo,
      transferType: req.transferType || 'BANK_WITHDRAW',
      amountVND: req.amountVND || 0,
      sourceAccount: req.sourceAccount || account.subAccountNo,
      targetAccount: req.targetAccount || '',
      targetBankCode: req.targetBankCode,
      targetBankName: req.targetBankName,
      feeVND: req.feeVND || 0,
      note: req.note || '',
      status: 'SUCCESS',
      transactionTime: nowStr,
    };

    setHistory((prev) => [newReq, ...prev]);

    // Update balances dynamically
    if (req.transferType === 'MXV_DEPOSIT') {
      setFundBalance((prev) => ({
        ...prev,
        usableCashTVKDVND: prev.usableCashTVKDVND - (req.amountVND || 0),
        usableMarginMXVVND: prev.usableMarginMXVVND + (req.amountVND || 0),
      }));
    } else if (req.transferType === 'MXV_WITHDRAW') {
      setFundBalance((prev) => ({
        ...prev,
        usableCashTVKDVND: prev.usableCashTVKDVND + (req.amountVND || 0),
        usableMarginMXVVND: prev.usableMarginMXVVND - (req.amountVND || 0),
      }));
    } else if (req.transferType === 'BANK_WITHDRAW') {
      setFundBalance((prev) => ({
        ...prev,
        usableCashTVKDVND: prev.usableCashTVKDVND - (req.amountVND || 0),
        dailyWithdrawnVND: prev.dailyWithdrawnVND + (req.amountVND || 0),
      }));
    }
  };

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
            <Wallet style={{ width: 28, height: 28, color: 'var(--primary, #fcd535)' }} />
            <div>
              <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Quản Lý Giao Dịch Tiền (Fund Operations)</h1>
              <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                Nộp / Rút tiền MXV, Chuyển tiền ra Ngân hàng liên kết &amp; Chuyển tiền nội bộ tiểu khoản
              </p>
            </div>
          </div>
        </div>

        {/* Tab Navigation */}
        <div style={{ display: 'flex', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', gap: 8, fontSize: 12, fontWeight: 700 }}>
          <button type="button" onClick={() => setActiveTab('MXV')} style={tabStyle(activeTab === 'MXV')}>
            <ArrowDownUp style={{ width: 16, height: 16 }} />
            <span>1. Nộp / Rút Tiền MXV</span>
          </button>

          <button type="button" onClick={() => setActiveTab('BANK')} style={tabStyle(activeTab === 'BANK')}>
            <Building2 style={{ width: 16, height: 16 }} />
            <span>2. Chuyển Tiền Ra Ngân Hàng</span>
          </button>

          <button type="button" onClick={() => setActiveTab('INTERNAL')} style={tabStyle(activeTab === 'INTERNAL')}>
            <RefreshCw style={{ width: 16, height: 16 }} />
            <span>3. Chuyển Tiền Nội Bộ</span>
          </button>

          <button type="button" onClick={() => setActiveTab('HISTORY')} style={tabStyle(activeTab === 'HISTORY')}>
            <History style={{ width: 16, height: 16 }} />
            <span>4. Nhật Ký Giao Dịch</span>
          </button>
        </div>

        {/* Tab Contents */}
        <div>
          {activeTab === 'MXV' && (
            <MXVFundTransferForm
              balance={fundBalance}
              onSubmitTransfer={handleCreateTransfer}
            />
          )}

          {activeTab === 'BANK' && (
            <BankTransferForm
              balance={fundBalance}
              bankAccounts={MOCK_BANK_ACCOUNTS}
              onSubmitTransfer={handleCreateTransfer}
            />
          )}

          {activeTab === 'INTERNAL' && (
            <InternalTransferForm
              balance={fundBalance}
              subAccounts={MOCK_SUB_ACCOUNTS}
              onSubmitTransfer={handleCreateTransfer}
            />
          )}

          {activeTab === 'HISTORY' && (
            <FundHistoryTable history={history} />
          )}
        </div>
      </main>
    </div>
  );
}
