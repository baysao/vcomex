'use client';

import React, { useState } from 'react';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import BankTransferForm from '@/components/fund/BankTransferForm';
import MXVFundTransferForm from '@/components/fund/MXVFundTransferForm';
import InternalTransferForm from '@/components/fund/InternalTransferForm';
import FundHistoryTable from '@/components/fund/FundHistoryTable';
import { LinkedBankAccount, FundBalanceSummary, FundTransferRequest } from '@/types/fund';
import { fetchBankAccounts, BankAccount } from '@/lib/reportApi';
import { useAuth } from '@/context/AuthContext';
// 07-18: `useTradingState().account.subAccountNo` là `'045C000123-1'` hardcode
// từ 07-09 (mã khách + "-1") — guard sở hữu chặn 403. Sub thật nằm ở phiên.
import { Wallet, ArrowDownUp, Building2, RefreshCw, History } from 'lucide-react';

// 07-18 (UAT-004): `MOCK_BANK_ACCOUNTS` và `MOCK_SUB_ACCOUNTS` ĐÃ BỎ. Trước đây
// `/fund` hiện tài khoản ngân hàng và danh sách tiểu khoản của NGƯỜI KHÁC — số tài
// khoản `045C000123-1..-3` không thuộc nhà đầu tư đang đăng nhập, và tên ngân hàng
// bịa. Nay đọc từ API thật, có guard kiểm chủ tiểu khoản.

export default function FundManagementPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const [activeTab, setActiveTab] = useState<'MXV' | 'BANK' | 'INTERNAL' | 'HISTORY'>('MXV');

  // 07-18: ngân hàng lấy từ API. Tiểu khoản lấy từ `subAccounts` của AuthContext
  // (đã là tiểu khoản thật của investor) — không cần API riêng cho danh sách này.
  const [bankAccounts, setBankAccounts] = useState<LinkedBankAccount[]>([]);
  const [bankError, setBankError] = useState<string>('');
  const { subAccounts, activeSubAccount } = useAuth();
  const subAccountOptions = subAccounts.map((s) => s.subAccountNo);
  // Sub thật lấy từ phiên đăng nhập — đây cũng là nguồn của header nên đổi sub ở
  // header thì báo cáo ngân hàng theo sub đó.
  const activeSubNo = activeSubAccount?.subAccountNo ?? '';

  const loadBankAccounts = React.useCallback(async () => {
    setBankError('');
    if (!activeSubNo) {
      setBankAccounts([]);
      setBankError('Chưa có tiểu khoản nào trong phiên đăng nhập');
      return;
    }
    try {
      const res = await fetchBankAccounts(activeSubNo);
      setBankAccounts(
        res.items.map((b: BankAccount, idx: number) => ({
          bankId: `BANK-${idx + 1}`,
          bankCode: b.bankCode,
          bankName: b.bankName,
          accountNo: b.accountNumber,
          accountName: b.accountHolder,
          // Cột `branch` và hạn mức/ngày KHÔNG có trong bảng
          // `customer_bank_accounts` — để rỗng thay vì bịa số.
          branch: '',
          isDefault: b.isDefault,
          dailyLimitVND: 0,
        }))
      );
    } catch (e) {
      setBankAccounts([]);
      setBankError(e instanceof Error ? e.message : 'Không tải được tài khoản ngân hàng');
    }
  }, [activeSubNo]);

  React.useEffect(() => {
    void loadBankAccounts();
  }, [loadBankAccounts]);

  // Dynamic balance state for demonstration
  const [fundBalance, setFundBalance] = useState<FundBalanceSummary>({
    subAccountNo: activeSubNo || account.subAccountNo,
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
              bankAccounts={bankAccounts}
              bankAccountsError={bankError}
              onSubmitTransfer={handleCreateTransfer}
            />
          )}

          {activeTab === 'INTERNAL' && (
            <InternalTransferForm
              balance={fundBalance}
              subAccounts={subAccountOptions}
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
