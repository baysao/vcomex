import 'dart:async';

import 'package:decimal/decimal.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_client.dart';
import '../../auth/providers/auth_provider.dart';
import '../data/cash_seed.dart';
import '../models/cash_models.dart';

/// Trạng thái Giao dịch tiền (/assets): số dư + sao kê + PIN gate.
class CashState {
  const CashState({
    required this.balance,
    required this.statement,
    required this.pinRequired,
    required this.errorMessage,
    required this.toastMessage,
  });

  /// Số dư tiền TVKD / ký quỹ MXV / hạn mức rút (Decimal — Rule #1).
  final CashBalance balance;

  /// Sao kê biến động số dư (mới nhất trước).
  final List<CashStatementEntry> statement;

  /// `true` = cần mở PinVerificationScreen (08-02) trước khi gửi giao dịch.
  final bool pinRequired;

  /// Lỗi nghiệp vụ/API hiện tại (inline trong sheet).
  final String? errorMessage;

  /// Toast thành công một lần (đọc xong → `clearToast`).
  final String? toastMessage;

  CashState copyWith({
    CashBalance? balance,
    List<CashStatementEntry>? statement,
    bool? pinRequired,
    String? Function()? errorMessage,
    String? Function()? toastMessage,
  }) {
    return CashState(
      balance: balance ?? this.balance,
      statement: statement ?? this.statement,
      pinRequired: pinRequired ?? this.pinRequired,
      errorMessage: errorMessage != null ? errorMessage() : this.errorMessage,
      toastMessage: toastMessage != null ? toastMessage() : this.toastMessage,
    );
  }
}

final cashProvider = StateNotifierProvider<CashNotifier, CashState>((ref) {
  return CashNotifier(ref);
});

/// Phụ trách Giao dịch tiền (HDSD 2.4.3, TC_CASH_001..004):
/// load số dư/sao kê + 3 loại submit (Nộp/Rút MXV, Chuyển khoản NH)
/// qua PIN gate `_withPinGate` (pattern 08-05) + seam `apiClientProvider`.
class CashNotifier extends StateNotifier<CashState> {
  CashNotifier(this._ref)
      : super(CashState(
          balance: cashBalanceSeed,
          statement: const <CashStatementEntry>[],
          pinRequired: false,
          errorMessage: null,
          toastMessage: null,
        )) {
    // PIN được xác thực (08-02) → tự tiếp tục giao dịch đang chờ.
    _ref.listen<AuthState>(authProvider, (_, next) {
      if (!next.pinVerified) return;
      final pending = _pendingAction;
      _pendingAction = null;
      if (pending != null) {
        state = state.copyWith(pinRequired: false);
        pending();
      }
    });
    // Số dư + sao kê: REST /cash/*; chưa wire backend → fallback seed.
    unawaited(loadCashData());
  }

  final Ref _ref;

  /// Hành động chờ sau khi PIN được xác thực — KHÔNG lưu PIN (Rule #6).
  Future<void> Function()? _pendingAction;

  ApiClient get _api => _ref.read(apiClientProvider);

  /// Load số dư + sao kê (GET /cash/balance + GET /cash/statement).
  /// Chưa wire backend → fallback seed (session, ghi chú UNIFY).
  Future<void> loadCashData() async {
    try {
      final balance = await _api.getData<dynamic>(
        '/cash/balance',
        decoder: (dynamic d) => d,
      );
      final statements = await _api.getData<dynamic>(
        '/cash/statement',
        decoder: (dynamic d) => d,
      );
      final balanceMap = balance as Map<String, dynamic>?;
      final statementRows =
          (statements as List<dynamic>?)?.cast<Map<String, dynamic>>();
      if (balanceMap == null || statementRows == null || statementRows.isEmpty) {
        throw const ApiException('EMPTY_RESPONSE', 'Không có dữ liệu tiền');
      }
      state = state.copyWith(
        balance: CashBalance.fromCashJson(balanceMap),
        statement: <CashStatementEntry>[
          for (final row in statementRows) CashStatementEntry.fromCashJson(row),
        ],
        errorMessage: () => null,
      );
    } catch (_) {
      // Backend chưa wire — seed số dư + sao kê (session, ghi chú UNIFY).
      state = state.copyWith(
        balance: cashBalanceSeed,
        statement: cashStatementSeed,
        errorMessage: () => null,
      );
    }
  }

  void clearError() => state = state.copyWith(errorMessage: () => null);

  void clearToast() => state = state.copyWith(toastMessage: () => null);

  /// Người dùng bỏ màn PIN → hủy hành động chờ, không gửi giao dịch.
  void cancelPinGate() {
    _pendingAction = null;
    state = state.copyWith(pinRequired: false);
  }

  /// Gửi giao dịch tiền (TC_CASH_001/002/004): validate trước → PIN gate →
  /// POST seam §6 (KHÔNG PIN) → toast + refresh số dư/sao kê.
  ///
  /// `feeType` là lựa chọn Loại phí (Phí trong/Phí ngoài — HDSD Bước 2),
  /// giữ ở UI (hiển thị trên popup Xác nhận); body §6 không chứa trường phí.
  Future<void> submitTransfer(
    CashTransferType type,
    Decimal amount, {
    String? bankAccountNo,
    String? feeType,
    String? note,
  }) async {
    final error = validateAmount(type, amount, state.balance);
    if (error != null) {
      // Chặn ngay — KHÔNG gọi API (AC-3, TC_CASH_003).
      state = state.copyWith(errorMessage: () => error);
      return;
    }
    await _withPinGate(
      () => _submit(
        type,
        amount,
        bankAccountNo: bankAccountNo,
        feeType: feeType,
        note: note,
      ),
    );
  }

  /// PIN gate (pattern `_withPinGate` 08-05): chưa `markPinVerified` →
  /// lưu hành động chờ + báo UI mở PinVerificationScreen (08-02).
  Future<void> _withPinGate(Future<void> Function() action) async {
    if (_ref.read(authProvider).pinVerified) {
      await action();
      return;
    }
    _pendingAction = action;
    state = state.copyWith(pinRequired: true);
  }

  Future<void> _submit(
    CashTransferType type,
    Decimal amount, {
    String? bankAccountNo,
    String? feeType,
    String? note,
  }) async {
    try {
      final body = <String, dynamic>{
        'sub_account_no': '045C001234.01',
        'amount': amount.toInt(),
      };
      if (type == CashTransferType.bankTransfer) {
        // §6: body bank có bank_account_no + note (STK mask CHỈ khi hiển thị).
        // Loại phí (Phí trong/Phí ngoài) ghi vào note — body §6 không có trường phí.
        body['bank_account_no'] = bankAccountNo ?? '';
        body['note'] = note ??
            (feeType == null
                ? 'Chuyển khoản ngân hàng'
                : 'Chuyển khoản ngân hàng (phí $feeType)');
      }
      // Rule #6: KHÔNG bao giờ gửi/lưu PIN qua wire — xác thực cục bộ 08-02.
      final data = await _api.postData<Object?>(
        type.apiPath,
        body: body,
        decoder: (dynamic d) => d,
      );
      if (data == null) {
        throw const ApiException('EMPTY_RESPONSE', 'Phản hồi giao dịch trống');
      }
      state = state.copyWith(
        toastMessage: () => _toastFor(type),
        errorMessage: () => null,
      );
      // Refresh số dư + sao kê sau giao dịch thành công (bản ghi mới PENDING).
      await loadCashData();
    } on ApiException catch (e) {
      state = state.copyWith(errorMessage: () => e.message);
    } catch (_) {
      state = state.copyWith(
        errorMessage: () => 'Không thể thực hiện giao dịch — thử lại',
      );
    }
  }

  static String _toastFor(CashTransferType type) {
    switch (type) {
      case CashTransferType.mxvDeposit:
        return 'Nộp ký quỹ thành công';
      case CashTransferType.mxvWithdraw:
        return 'Rút ký quỹ thành công';
      case CashTransferType.bankTransfer:
        return 'Chuyển khoản thành công';
    }
  }
}