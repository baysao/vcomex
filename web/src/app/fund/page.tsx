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
            <Wallet className="w-7 h-7 text-[#fcd535]" />
            <div>
              <h1 className="text-xl font-bold text-white">Quản Lý Giao Dịch Tiền (Fund Operations)</h1>
              <p className="text-xs text-[#707a8a]">
                Nộp / Rút tiền MXV, Chuyển tiền ra Ngân hàng liên kết &amp; Chuyển tiền nội bộ tiểu khoản
              </p>
            </div>
          </div>
        </div>

        {/* Tab Navigation */}
        <div className="flex border-b border-[#2b3139] space-x-2 text-xs font-bold">
          <button
            type="button"
            onClick={() => setActiveTab('MXV')}
            className={`px-4 py-3 flex items-center space-x-2 border-b-2 transition-colors ${
              activeTab === 'MXV'
                ? 'border-[#fcd535] text-[#fcd535] bg-[#1e2329]'
                : 'border-transparent text-[#707a8a] hover:text-white'
            }`}
          >
            <ArrowDownUp className="w-4 h-4" />
            <span>1. Nộp / Rút Tiền MXV</span>
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('BANK')}
            className={`px-4 py-3 flex items-center space-x-2 border-b-2 transition-colors ${
              activeTab === 'BANK'
                ? 'border-[#fcd535] text-[#fcd535] bg-[#1e2329]'
                : 'border-transparent text-[#707a8a] hover:text-white'
            }`}
          >
            <Building2 className="w-4 h-4" />
            <span>2. Chuyển Tiền Ra Ngân Hàng</span>
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('INTERNAL')}
            className={`px-4 py-3 flex items-center space-x-2 border-b-2 transition-colors ${
              activeTab === 'INTERNAL'
                ? 'border-[#fcd535] text-[#fcd535] bg-[#1e2329]'
                : 'border-transparent text-[#707a8a] hover:text-white'
            }`}
          >
            <RefreshCw className="w-4 h-4" />
            <span>3. Chuyển Tiền Nội Bộ</span>
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('HISTORY')}
            className={`px-4 py-3 flex items-center space-x-2 border-b-2 transition-colors ${
              activeTab === 'HISTORY'
                ? 'border-[#fcd535] text-[#fcd535] bg-[#1e2329]'
                : 'border-transparent text-[#707a8a] hover:text-white'
            }`}
          >
            <History className="w-4 h-4" />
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
