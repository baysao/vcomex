import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../../trading/presentation/widgets/order_form_widget.dart'
    show tradingFormatAmount;
import '../../models/cash_models.dart';
import '../../providers/cash_provider.dart';
import '../widgets/cash_transfer_sheet.dart';

/// Màn hình Tài sản (/assets — HDSD 2.4.3.4): thẻ số dư (Tiền TVKD /
/// Ký quỹ MXV / Khả dụng rút — Decimal tabular) + 4 tác vụ (Nộp MXV /
/// Rút MXV / Chuyển khoản NH / Sao kê) + lịch sử Sao kê tiền.
///
/// Widget này CHỈ `ref.listen` toast → SnackBar → clearToast; listener
/// `pinRequired` thuộc DUY NHẤT CashTransferSheet (tránh double-push).
class PortfolioScreen extends ConsumerStatefulWidget {
  const PortfolioScreen({super.key});

  @override
  ConsumerState<PortfolioScreen> createState() => _PortfolioScreenState();
}

class _PortfolioScreenState extends ConsumerState<PortfolioScreen> {
  bool _showStatement = true;

  void _openSheet(CashTransferType type) {
    showModalBottomSheet<void>(
      context: context,
      backgroundColor: AppColors.surfaceCard,
      isScrollControlled: true,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(12)),
      ),
      builder: (_) => CashTransferSheet(type: type),
    );
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(cashProvider);
    final notifier = ref.read(cashProvider.notifier);

    ref.listen<String?>(cashProvider.select((s) => s.toastMessage), (_, next) {
      if (next == null) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(next), duration: const Duration(seconds: 4)),
      );
      notifier.clearToast();
    });

    return Scaffold(
      backgroundColor: AppColors.canvasDark,
      appBar: AppBar(
        backgroundColor: AppColors.canvasDark,
        leadingWidth: 0,
        automaticallyImplyLeading: false,
        title: Text(
          'Tài sản',
          style: AppTypography.tabular(
            fontSize: 18,
            fontWeight: FontWeight.w700,
            color: AppColors.textWhite,
          ),
        ),
        actions: <Widget>[
          IconButton(
            icon: const Icon(Icons.refresh),
            color: AppColors.textBody,
            tooltip: 'Làm mới số dư',
            onPressed: () => notifier.loadCashData(),
          ),
        ],
      ),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: <Widget>[
          _BalanceCard(balance: state.balance),
          const SizedBox(height: 12),
          Row(
            children: <Widget>[
              _ActionButton(
                label: 'Nộp MXV',
                icon: Icons.upload,
                onTap: () => _openSheet(CashTransferType.mxvDeposit),
              ),
              _ActionButton(
                label: 'Rút MXV',
                icon: Icons.download,
                onTap: () => _openSheet(CashTransferType.mxvWithdraw),
              ),
              _ActionButton(
                label: 'Chuyển khoản NH',
                icon: Icons.account_balance,
                onTap: () => _openSheet(CashTransferType.bankTransfer),
              ),
              _ActionButton(
                label: 'Sao kê',
                icon: Icons.receipt_long,
                onTap: () => setState(() => _showStatement = !_showStatement),
              ),
            ],
          ),
          const SizedBox(height: 16),
          if (_showStatement) ...<Widget>[
            Text(
              'Sao kê tiền',
              style: AppTypography.tabular(
                fontSize: 14,
                fontWeight: FontWeight.w700,
                color: AppColors.textWhite,
              ),
            ),
            const SizedBox(height: 8),
            if (state.statement.isEmpty)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 20),
                child: Center(
                  child: Text(
                    'Chưa có giao dịch tiền',
                    style: AppTypography.tabular(
                      fontSize: 12,
                      color: AppColors.textMuted,
                    ),
                  ),
                ),
              )
            else
              for (final entry in state.statement) _StatementRow(entry: entry),
          ],
        ],
      ),
    );
  }
}

/// Thẻ số dư: Tiền TVKD / Ký quỹ MXV / Khả dụng rút — Decimal tabular.
class _BalanceCard extends StatelessWidget {
  const _BalanceCard({required this.balance});

  final CashBalance balance;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: AppColors.surfaceCard,
        borderRadius: BorderRadius.circular(8),
      ),
      child: Column(
        children: <Widget>[
          _BalanceRow(
            label: 'Tiền TVKD',
            value: balance.tckdBalance,
            color: AppColors.textWhite,
          ),
          const SizedBox(height: 10),
          _BalanceRow(
            label: 'Ký quỹ MXV',
            value: balance.mxvBalance,
            color: AppColors.textWhite,
          ),
          const SizedBox(height: 10),
          _BalanceRow(
            label: 'Khả dụng rút',
            value: balance.withdrawableAmount,
            color: AppColors.primaryYellow,
          ),
        ],
      ),
    );
  }
}

class _BalanceRow extends StatelessWidget {
  const _BalanceRow({
    required this.label,
    required this.value,
    required this.color,
  });

  final String label;
  final Decimal value;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Row(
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
          tradingFormatAmount(value),
          style: AppTypography.tabular(
            fontSize: 13,
            fontWeight: FontWeight.w700,
            color: color,
          ),
        ),
      ],
    );
  }
}

/// Một tác vụ (Nộp MXV / Rút MXV / Chuyển khoản NH / Sao kê).
class _ActionButton extends StatelessWidget {
  const _ActionButton({
    required this.label,
    required this.icon,
    required this.onTap,
  });

  final String label;
  final IconData icon;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Expanded(
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(8),
        child: Container(
          margin: const EdgeInsets.symmetric(horizontal: 3),
          padding: const EdgeInsets.symmetric(vertical: 10),
          decoration: BoxDecoration(
            color: AppColors.surfaceCard,
            borderRadius: BorderRadius.circular(8),
            border: Border.all(color: AppColors.hairline),
          ),
          child: Column(
            children: <Widget>[
              Icon(icon, color: AppColors.primaryYellow, size: 20),
              const SizedBox(height: 4),
              Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: AppTypography.tabular(
                  fontSize: 11,
                  color: AppColors.textBody,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Một dòng sao kê: loại + số tiền (màu theo chiều) + thời gian + badge.
class _StatementRow extends StatelessWidget {
  const _StatementRow({required this.entry});

  final CashStatementEntry entry;

  @override
  Widget build(BuildContext context) {
    final isIn = entry.amount >= Decimal.zero;
    final amountColor = isIn ? AppColors.tradingUp : AppColors.tradingDown;
    final badgeColor = switch (entry.status) {
      CashStatementStatus.pending => AppColors.primaryYellow,
      CashStatementStatus.completed => AppColors.tradingUp,
      CashStatementStatus.rejected => AppColors.tradingDown,
    };
    return Container(
      margin: const EdgeInsets.only(bottom: 8),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
      decoration: BoxDecoration(
        color: AppColors.surfaceCard,
        borderRadius: BorderRadius.circular(8),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              Expanded(
                child: Text(
                  entry.type,
                  style: AppTypography.tabular(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                    color: AppColors.textWhite,
                  ),
                ),
              ),
              Text(
                '${isIn ? '+' : ''}${tradingFormatAmount(entry.amount)}',
                style: AppTypography.tabular(
                  fontSize: 13,
                  fontWeight: FontWeight.w700,
                  color: amountColor,
                ),
              ),
            ],
          ),
          const SizedBox(height: 4),
          Row(
            children: <Widget>[
              Text(
                '${_formatTime(entry.createdAt)} · ${entry.id}',
                style: AppTypography.tabular(
                  fontSize: 11,
                  color: AppColors.textMuted,
                ),
              ),
              const Spacer(),
              Container(
                padding:
                    const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                decoration: BoxDecoration(
                  color: badgeColor.withValues(alpha: 0.15),
                  borderRadius: BorderRadius.circular(4),
                ),
                child: Text(
                  entry.status.label,
                  style: AppTypography.tabular(
                    fontSize: 10,
                    fontWeight: FontWeight.w600,
                    color: badgeColor,
                  ),
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

/// 'dd/MM HH:mm' — tránh dependency intl (không thêm dependency mới).
String _formatTime(DateTime dt) {
  String two(int v) => v.toString().padLeft(2, '0');
  return '${two(dt.day)}/${two(dt.month)} ${two(dt.hour)}:${two(dt.minute)}';
}