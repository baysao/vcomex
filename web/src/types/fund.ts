export type FundTransferType =
  | 'BANK_WITHDRAW'
  | 'MXV_DEPOSIT'
  | 'MXV_WITHDRAW'
  | 'INTERNAL';

export type FundTransferStatus = 'PENDING' | 'SUCCESS' | 'REJECTED' | 'CANCELLED';

export interface LinkedBankAccount {
  bankId: string;
  bankCode: string;
  bankName: string;
  accountNo: string;
  accountName: string;
  branch: string;
  isDefault: boolean;
  dailyLimitVND: number;
}

export interface FundTransferRequest {
  requestId: string;
  subAccountNo: string;
  transferType: FundTransferType;
  amountVND: number;
  sourceAccount: string;
  targetAccount: string;
  targetBankCode?: string;
  targetBankName?: string;
  feeVND: number;
  note: string;
  status: FundTransferStatus;
  transactionTime: string;
  referenceNo?: string;
}

export interface FundBalanceSummary {
  subAccountNo: string;
  cashTVKDVND: number;
  usableCashTVKDVND: number;
  cashMXVVND: number;
  usableMarginMXVVND: number;
  withdrawableBankVND: number;
  dailyWithdrawnVND: number;
  dailyLimitVND: number;
}
