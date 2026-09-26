import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../../auth/presentation/screens/pin_verification_screen.dart';
import '../../../trading/presentation/widgets/order_form_widget.dart'
    show tradingFormatAmount;
import '../../data/cash_seed.dart';
import '../../models/cash_models.dart';
import '../../providers/cash_provider.dart';

/// Sheet Giao dịch tiền (HDSD 2.4.3): tài khoản nguồn NANO + số tiền
/// (quick amounts 10/50/100 tr) + (bank) STK thụ hưởng (mask) + Loại phí
/// (Phí trong/Phí ngoài) → "Tiếp theo" → popup Xác nhận (Xác nhận / Đóng)
/// → `submitTransfer` (PIN gate) → toast + refresh số dư/sao kê.
///
/// Sheet SỞ HỮU DUY NHẤT listener `cashProvider.pinRequired`
/// (`ref.listenManual` + dispose — pattern OpenPositionsTab 08-06);
/// PortfolioScreen KHÔNG thêm listener thứ 2 (tránh double-push). Toast do
/// PortfolioScreen hiển thị; sheet tự đóng khi giao dịch thành công (toast).
class CashTransferSheet extends ConsumerStatefulWidget {
  const CashTransferSheet({super.key, required this.type});

  final CashTransferType type;

  @override
  ConsumerState<CashTransferSheet> createState() => _CashTransferSheetState();
}

class _CashTransferSheetState extends ConsumerState<CashTransferSheet> {
  static const List<String> _feeOptions = <String>['Phí trong', 'Phí ngoài'];

  final TextEditingController _amountController = TextEditingController();
  String _bankAccountNo = bankBeneficiarySeed.first.accountNo;
  String _feeType = 'Phí trong';
  String? _inlineError;
  bool _pinDialogOpen = false;

  ProviderSubscription<bool>? _pinSub;

  @override
  void initState() {
    super.initState();
    _pinSub = ref.listenManual<bool>(
      cashProvider.select((s) => s.pinRequired),
      (_, next) {
        if (!next || _pinDialogOpen) return;
        _pinDialogOpen = true;
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (!mounted) return;
          _openPinGate();
        });
      },
    );
  }

  @override
  void dispose() {
    _pinSub?.close();
    _amountController.dispose();
    super.dispose();
  }

  Future<void> _openPinGate() async {
    final ok = await Navigator.of(context).push<bool>(
      MaterialPageRoute<bool>(
        builder: (_) => const PinVerificationScreen(),
      ),
    );
    _pinDialogOpen = false;
    if (ok != true && mounted) {
      ref.read(cashProvider.notifier).cancelPinGate();
    }
  }

  /// Số tiền nhập — lọc ký tự không phải số rồi parse Decimal (Rule #1).
  Decimal get _amount {
    final clean = _amountController.text.replaceAll(RegExp(r'[^\d]'), '');
    return Decimal.tryParse(clean) ?? Decimal.zero;
  }

  Future<void> _next() async {
    final balance = ref.read(cashProvider).balance;
    final error = validateAmount(widget.type, _amount, balance);
    if (error != null) {
      setState(() => _inlineError = error);
      return;
    }
    setState(() => _inlineError = null);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => _buildConfirmDialog(),
    );
    if (confirmed != true || !mounted) return;
    await ref.read(cashProvider.notifier).submitTransfer(
          widget.type,
          _amount,
          bankAccountNo: widget.type == CashTransferType.bankTransfer
              ? _bankAccountNo
              : null,
          feeType: widget.type == CashTransferType.bankTransfer
              ? _feeType
              : null,
        );
  }

  Widget _buildConfirmDialog() {
    final isBank = widget.type == CashTransferType.bankTransfer;
    return AlertDialog(
      backgroundColor: AppColors.surfaceCard,
      title: Text(
        'Xác nhận giao dịch',
        style: AppTypography.tabular(
          fontSize: 15,
          fontWeight: FontWeight.w700,
          color: AppColors.textWhite,
        ),
      ),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          _DialogRow(label: 'Loại giao dịch', value: widget.type.label),
          _DialogRow(label: 'Tài khoản nguồn', value: 'NANO'),
          if (isBank) _DialogRow(label: 'STK thụ hưởng', value: maskBankAccount(_bankAccountNo)),
          if (isBank) _DialogRow(label: 'Loại phí', value: _feeType),
          const SizedBox(height: 10),
          Text(
            'Số tiền ${tradingFormatAmount(_amount)} VND',
            style: AppTypography.tabular(
              fontSize: 13,
              fontWeight: FontWeight.w700,
              color: AppColors.textWhite,
            ),
          ),
        ],
      ),
      actions: <Widget>[
        TextButton(
          onPressed: () => Navigator.of(context).pop(false),
          child: Text(
            'Đóng',
            style: AppTypography.tabular(
              fontSize: 13,
              color: AppColors.textMuted,
            ),
          ),
        ),
        TextButton(
          onPressed: () => Navigator.of(context).pop(true),
          child: Text(
            'Xác nhận',
            style: AppTypography.tabular(
              fontSize: 13,
              fontWeight: FontWeight.w700,
              color: AppColors.primaryYellow,
            ),
          ),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(cashProvider);

    ref.listen<String?>(cashProvider.select((s) => s.toastMessage), (_, next) {
      if (next == null || !mounted) return;
      // Giao dịch thành công → đóng sheet (SnackBar hiển thị ở /assets).
      Navigator.of(context).pop();
    });

    final isBank = widget.type == CashTransferType.bankTransfer;
    return Padding(
      padding: EdgeInsets.only(
        left: 16,
        right: 16,
        top: 16,
        bottom: MediaQuery.of(context).viewInsets.bottom + 24,
      ),
      child: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Center(
              child: Container(
                width: 36,
                height: 4,
                decoration: BoxDecoration(
                  color: AppColors.borderStrong,
                  borderRadius: BorderRadius.circular(2),
                ),
              ),
            ),
            const SizedBox(height: 16),
            Text(
              widget.type.label,
              style: AppTypography.tabular(
                fontSize: 16,
                fontWeight: FontWeight.w700,
                color: AppColors.textWhite,
              ),
            ),
            const SizedBox(height: 16),
            const _FieldLabel('Tài khoản nguồn'),
            Container(
              width: double.infinity,
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 10),
              decoration: BoxDecoration(
                color: AppColors.surfaceElevated,
                borderRadius: BorderRadius.circular(6),
              ),
              child: Text(
                'NANO · Số dư ${tradingFormatAmount(state.balance.tckdBalance)} VND',
                style: AppTypography.tabular(
                  fontSize: 13,
                  color: AppColors.textBody,
                ),
              ),
            ),
            const SizedBox(height: 12),
            const _FieldLabel('Số tiền'),
            TextField(
              controller: _amountController,
              keyboardType: TextInputType.number,
              style: AppTypography.tabular(
                fontSize: 14,
                color: AppColors.textWhite,
              ),
              decoration: InputDecoration(
                hintText: '0',
                hintStyle: AppTypography.tabular(
                  fontSize: 14,
                  color: AppColors.textMuted,
                ),
                filled: true,
                fillColor: AppColors.surfaceElevated,
                border: OutlineInputBorder(
                  borderRadius: BorderRadius.circular(6),
                  borderSide: BorderSide.none,
                ),
                contentPadding:
                    const EdgeInsets.symmetric(horizontal: 10, vertical: 12),
              ),
              onChanged: (_) {
                if (_inlineError != null) {
                  setState(() => _inlineError = null);
                }
                ref.read(cashProvider.notifier).clearError();
              },
            ),
            const SizedBox(height: 8),
            Row(
              children: <Widget>[
                for (final million in const <int>[10, 50, 100])
                  _QuickAmount(
                    '$million triệu',
                    () => setState(
                      () => _amountController.text = '${million * 1000000}',
                    ),
                  ),
              ],
            ),
            if (isBank) ...<Widget>[
              const SizedBox(height: 12),
              const _FieldLabel('STK thụ hưởng'),
              Container(
                width: double.infinity,
                padding: const EdgeInsets.symmetric(horizontal: 10),
                decoration: BoxDecoration(
                  color: AppColors.surfaceElevated,
                  borderRadius: BorderRadius.circular(6),
                ),
                child: DropdownButtonHideUnderline(
                  child: DropdownButton<String>(
                    value: _bankAccountNo,
                    isExpanded: true,
                    dropdownColor: AppColors.surfaceElevated,
                    iconEnabledColor: AppColors.textMuted,
                    style: AppTypography.tabular(
                      fontSize: 13,
                      color: AppColors.textBody,
                    ),
                    items: <DropdownMenuItem<String>>[
                      for (final b in bankBeneficiarySeed)
                        DropdownMenuItem<String>(
                          value: b.accountNo,
                          child: Text(
                            '${b.bankName} · ${maskBankAccount(b.accountNo)}',
                            style: AppTypography.tabular(
                              fontSize: 13,
                              color: AppColors.textBody,
                            ),
                          ),
                        ),
                    ],
                    onChanged: (v) =>
                        setState(() => _bankAccountNo = v ?? _bankAccountNo),
                  ),
                ),
              ),
              const SizedBox(height: 12),
              const _FieldLabel('Loại phí'),
              Row(
                children: <Widget>[
                  for (final opt in _feeOptions)
                    Padding(
                      padding: const EdgeInsets.only(right: 8),
                      child: ChoiceChip(
                        label: Text(
                          opt,
                          style: AppTypography.tabular(
                            fontSize: 12,
                            fontWeight: FontWeight.w600,
                            color: _feeType == opt
                                ? AppColors.textOnPrimary
                                : AppColors.textBody,
                          ),
                        ),
                        selected: _feeType == opt,
                        selectedColor: AppColors.primaryYellow,
                        backgroundColor: AppColors.surfaceElevated,
                        side: BorderSide(
                          color: _feeType == opt
                              ? AppColors.primaryYellow
                              : AppColors.hairline,
                        ),
                        onSelected: (_) => setState(() => _feeType = opt),
                      ),
                    ),
                ],
              ),
            ],
            if (_inlineError != null) ...<Widget>[
              const SizedBox(height: 8),
              Text(
                _inlineError!,
                style: AppTypography.tabular(
                  fontSize: 12,
                  color: AppColors.tradingDown,
                ),
              ),
            ],
            if (state.errorMessage != null) ...<Widget>[
              const SizedBox(height: 8),
              Text(
                state.errorMessage!,
                style: AppTypography.tabular(
                  fontSize: 12,
                  color: AppColors.tradingDown,
                ),
              ),
            ],
            const SizedBox(height: 20),
            SizedBox(
              width: double.infinity,
              height: 44,
              child: FilledButton(
                style: FilledButton.styleFrom(
                  backgroundColor: AppColors.primaryYellow,
                  foregroundColor: AppColors.textOnPrimary,
                ),
                onPressed: _next,
                child: Text(
                  'Tiếp theo',
                  style: AppTypography.tabular(
                    fontSize: 14,
                    fontWeight: FontWeight.w700,
                    color: AppColors.textOnPrimary,
                  ),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Nhãn trường (tài khoản nguồn / số tiền / STK / loại phí).
class _FieldLabel extends StatelessWidget {
  const _FieldLabel(this.text);

  final String text;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 6),
      child: Text(
        text,
        style: AppTypography.tabular(fontSize: 12, color: AppColors.textMuted),
      ),
    );
  }
}

/// Chip số tiền nhanh (10/50/100 triệu).
class _QuickAmount extends StatelessWidget {
  const _QuickAmount(this.label, this.onTap);

  final String label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(right: 8),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(6),
        child: Container(
          padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
          decoration: BoxDecoration(
            color: AppColors.surfaceElevated,
            borderRadius: BorderRadius.circular(6),
            border: Border.all(color: AppColors.hairline),
          ),
          child: Text(
            label,
            style: AppTypography.tabular(
              fontSize: 12,
              color: AppColors.textBody,
            ),
          ),
        ),
      ),
    );
  }
}

/// Một dòng tóm tắt trong popup Xác nhận (HDSD Bước 4).
class _DialogRow extends StatelessWidget {
  const _DialogRow({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 6),
      child: Row(
        children: <Widget>[
          Text(
            label,
            style: AppTypography.tabular(
              fontSize: 12,
              color: AppColors.textMuted,
            ),
          ),
          const Spacer(),
          Text(
            value,
            style: AppTypography.tabular(
              fontSize: 12,
              fontWeight: FontWeight.w600,
              color: AppColors.textBody,
            ),
          ),
        ],
      ),
    );
  }
}