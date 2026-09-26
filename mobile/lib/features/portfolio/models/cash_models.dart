import 'package:decimal/decimal.dart';

/// Loại giao dịch tiền (HDSD 2.4.3) — nhãn VN + path API §6.
enum CashTransferType {
  mxvDeposit('Nộp ký quỹ MXV', '/cash/margin/mxv-deposit'),
  mxvWithdraw('Rút ký quỹ MXV', '/cash/margin/mxv-withdraw'),
  bankTransfer('Chuyển khoản Ngân hàng', '/cash/transfer/bank');

  const CashTransferType(this.label, this.apiPath);

  /// Tên hiển thị nút / sheet (HDSD 2.4.3).
  final String label;

  /// Endpoint POST §6 (qua seam `apiClientProvider`).
  final String apiPath;
}

/// Số dư tiền chi tiết tại TVKD và MXV (API §6 `GET /cash/balance`).
///
/// Mọi số dư dùng `Decimal` — KHÔNG bao giờ float/double (Rule #1).
class CashBalance {
  const CashBalance({
    required this.tckdBalance,
    required this.mxvBalance,
    required this.withdrawableAmount,
  });

  /// Số dư tiền TVKD (nguồn nộp ký quỹ MXV + nhận tiền rút về).
  final Decimal tckdBalance;

  /// Số dư ký quỹ đang giữ tại MXV.
  final Decimal mxvBalance;

  /// Hạn mức rút an toàn (sau rút margin ratio ≥ 100%).
  final Decimal withdrawableAmount;

  factory CashBalance.fromCashJson(Map<String, dynamic> json) {
    return CashBalance(
      tckdBalance: _toDecimal(json['tckd_balance']),
      mxvBalance: _toDecimal(json['mxv_balance']),
      withdrawableAmount: _toDecimal(json['withdrawable_amount']),
    );
  }

  Map<String, dynamic> toCashJson() {
    return <String, dynamic>{
      'tckd_balance': tckdBalance.toString(),
      'mxv_balance': mxvBalance.toString(),
      'withdrawable_amount': withdrawableAmount.toString(),
    };
  }

  CashBalance copyWith({
    Decimal? tckdBalance,
    Decimal? mxvBalance,
    Decimal? withdrawableAmount,
  }) {
    return CashBalance(
      tckdBalance: tckdBalance ?? this.tckdBalance,
      mxvBalance: mxvBalance ?? this.mxvBalance,
      withdrawableAmount: withdrawableAmount ?? this.withdrawableAmount,
    );
  }

  static Decimal _toDecimal(dynamic value) {
    if (value is Decimal) return value;
    return Decimal.parse(value.toString());
  }
}

/// Trạng thái một bản ghi sao kê tiền (badge: Chờ duyệt / Hoàn tất / Từ chối).
enum CashStatementStatus {
  pending('Chờ duyệt'),
  completed('Hoàn tất'),
  rejected('Từ chối');

  const CashStatementStatus(this.label);

  /// Nhãn hiển thị (badge trạng thái — HDSD 2.4.3.4).
  final String label;

  static CashStatementStatus fromApiValue(String value) {
    switch (value.toUpperCase()) {
      case 'COMPLETED':
      case 'SUCCESS':
        return CashStatementStatus.completed;
      case 'REJECTED':
      case 'FAILED':
        return CashStatementStatus.rejected;
      case 'PENDING':
      case 'PENDING_APPROVAL':
      default:
        return CashStatementStatus.pending;
    }
  }

  String get apiValue {
    switch (this) {
      case CashStatementStatus.pending:
        return 'PENDING_APPROVAL';
      case CashStatementStatus.completed:
        return 'COMPLETED';
      case CashStatementStatus.rejected:
        return 'REJECTED';
    }
  }
}

/// Một dòng sao kê tiền (API §6 `GET /cash/statement`).
class CashStatementEntry {
  const CashStatementEntry({
    required this.id,
    required this.type,
    required this.amount,
    required this.status,
    required this.createdAt,
    this.note,
  });

  /// Mã giao dịch.
  final String id;

  /// Loại giao dịch (nhãn hiển thị: 'Nộp ký quỹ MXV', 'Rút ký quỹ MXV', ...).
  final String type;

  /// Số tiền (Decimal) — dương = tiền vào, âm = tiền ra.
  final Decimal amount;

  /// Trạng thái duyệt (PENDING_APPROVAL / COMPLETED / REJECTED).
  final CashStatementStatus status;

  /// Thời gian giao dịch.
  final DateTime createdAt;

  /// Ghi chú (nếu có).
  final String? note;

  factory CashStatementEntry.fromCashJson(Map<String, dynamic> json) {
    return CashStatementEntry(
      id: json['id'] as String? ?? '',
      type: json['type'] as String? ?? '',
      amount: _toDecimal(json['amount']),
      status: CashStatementStatus.fromApiValue(json['status'] as String? ?? ''),
      createdAt: DateTime.tryParse(json['created_at'] as String? ?? '') ??
          DateTime.fromMillisecondsSinceEpoch(0),
      note: json['note'] as String?,
    );
  }

  Map<String, dynamic> toCashJson() {
    return <String, dynamic>{
      'id': id,
      'type': type,
      'amount': amount.toString(),
      'status': status.apiValue,
      'created_at': createdAt.toIso8601String(),
      'note': note,
    };
  }

  static Decimal _toDecimal(dynamic value) {
    if (value is Decimal) return value;
    return Decimal.parse(value.toString());
  }
}

/// Validate số tiền theo loại giao dịch (HDSD 2.4.3 + TC_CASH_003):
/// - Nộp MXV: `amount ≤ số dư tiền TVKD`;
/// - Rút MXV / Chuyển khoản NH: `amount ≤ hạn mức rút an toàn` →
///   vượt → `ERR_CASH_003` (chặn ngay, KHÔNG gọi API — AC-3).
///
/// Trả `null` khi hợp lệ, ngược lại trả thông báo inline cho form.
String? validateAmount(CashTransferType type, Decimal amount, CashBalance balance) {
  if (amount <= Decimal.zero) return 'Số tiền phải lớn hơn 0';
  switch (type) {
    case CashTransferType.mxvDeposit:
      if (amount > balance.tckdBalance) {
        return 'Số tiền nộp phải ≤ số dư tiền TVKD';
      }
    case CashTransferType.mxvWithdraw:
    case CashTransferType.bankTransfer:
      if (amount > balance.withdrawableAmount) {
        return 'ERR_CASH_003: Số tiền yêu cầu rút vượt quá hạn mức rút an toàn';
      }
  }
  return null;
}

/// Che số tài khoản ngân hàng khi hiển thị: chỉ giữ 3 chữ số cuối
/// (Rule #6 — không hiển thị/log STK đầy đủ). VD '007100123456777' → '***777'.
String maskBankAccount(String accountNo) {
  final clean = accountNo.replaceAll(RegExp(r'\D'), '');
  if (clean.length <= 3) return '***$clean';
  return '***${clean.substring(clean.length - 3)}';
}

/// `decimal 3.x` không có sẵn `toInt()` — tiện ích cục bộ (mirror order_models).
extension CashDecimalIntX on Decimal {
  int toInt() => toBigInt().toInt();
}