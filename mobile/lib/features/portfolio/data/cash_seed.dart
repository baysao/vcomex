import 'package:decimal/decimal.dart';

import '../models/cash_models.dart';

/// STK thụ hưởng đã đăng ký (HDSD 2.4.3 Bước 2).
///
/// `accountNo` đầy đủ CHỈ dùng khi submit body §6 (`/cash/transfer/bank`);
/// hiển thị luôn đi qua `maskBankAccount` ('***777') — Rule #6.
class BankBeneficiary {
  const BankBeneficiary({required this.bankName, required this.accountNo});

  final String bankName;

  /// Số tài khoản đầy đủ — chỉ submit §6, KHÔNG hiển thị/log đầy đủ.
  final String accountNo;
}

/// Danh sách STK thụ hưởng (seed 2 STK — P1 test TC_CASH_004 đã đăng ký chính chủ).
final List<BankBeneficiary> bankBeneficiarySeed = <BankBeneficiary>[
  BankBeneficiary(bankName: 'Vietcombank', accountNo: '007100123456777'),
  BankBeneficiary(bankName: 'ACB', accountNo: '123456789888'),
];

/// Số dư tiền seed — khớp AccountSummary 08-01/03 (`usableBalance` 98.500.000):
/// - `tckdBalance` = số dư TVKD (98.500.000);
/// - `mxvBalance` = ký quỹ đang giữ tại MXV (250.000.000);
/// - `withdrawableAmount` = hạn mức rút an toàn (40.000.000 < TVKD).
///
/// Mọi số dư dùng `Decimal` (Rule #1); chưa wire backend → fallback session.
final CashBalance cashBalanceSeed = CashBalance(
  tckdBalance: Decimal.parse('98500000'),
  mxvBalance: Decimal.parse('250000000'),
  withdrawableAmount: Decimal.parse('40000000'),
);

/// Sao kê tiền seed — 6 bản ghi mix loại giao dịch × trạng thái
/// (Hoàn tất / Chờ duyệt / Từ chối) để UI render đủ 3 badge.
final List<CashStatementEntry> cashStatementSeed = <CashStatementEntry>[
  CashStatementEntry(
    id: 'CST-0001',
    type: 'Nộp ký quỹ MXV',
    amount: Decimal.parse('-100000000'),
    status: CashStatementStatus.completed,
    createdAt: DateTime.utc(2026, 9, 22, 14, 30),
    note: 'Nộp ký quỹ lên MXV',
  ),
  CashStatementEntry(
    id: 'CST-0002',
    type: 'Chuyển khoản ngân hàng',
    amount: Decimal.parse('-30000000'),
    status: CashStatementStatus.completed,
    createdAt: DateTime.utc(2026, 9, 20, 9, 15),
    note: 'Chuyển khoản ra ngân hàng',
  ),
  CashStatementEntry(
    id: 'CST-0003',
    type: 'Rút ký quỹ MXV',
    amount: Decimal.parse('20000000'),
    status: CashStatementStatus.pending,
    createdAt: DateTime.utc(2026, 9, 24, 10, 5),
    note: 'Rút ký quỹ về TVKD',
  ),
  CashStatementEntry(
    id: 'CST-0004',
    type: 'Nộp ký quỹ MXV',
    amount: Decimal.parse('-50000000'),
    status: CashStatementStatus.completed,
    createdAt: DateTime.utc(2026, 9, 18, 16, 40),
    note: 'Nộp ký quỹ lên MXV',
  ),
  CashStatementEntry(
    id: 'CST-0005',
    type: 'Chuyển khoản ngân hàng',
    amount: Decimal.parse('-15000000'),
    status: CashStatementStatus.rejected,
    createdAt: DateTime.utc(2026, 9, 15, 11, 20),
    note: 'STK thụ hưởng chưa khớp',
  ),
  CashStatementEntry(
    id: 'CST-0006',
    type: 'Rút ký quỹ MXV',
    amount: Decimal.parse('50000000'),
    status: CashStatementStatus.completed,
    createdAt: DateTime.utc(2026, 9, 10, 8, 55),
    note: 'Rút ký quỹ về TVKD',
  ),
];