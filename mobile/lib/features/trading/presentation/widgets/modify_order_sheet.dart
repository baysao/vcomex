import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../../watchlist/data/contract_spec_seed.dart';
import '../../models/order_models.dart';
import '../../providers/trading_provider.dart';
import 'order_form_widget.dart' show tradingFormatAmount;

/// Sheet Sửa lệnh chờ khớp (HDSD 2.3.7, TC_ORD_006) — sửa Giá + Khối lượng.
/// Mọi số `Decimal` (Rule #1); hiển thị tabular (Rule #4); xác nhận → gọi
/// `amendOrder` (PIN gate ở provider). Sheet tự đóng trước khi amend.
class ModifyOrderSheet extends ConsumerStatefulWidget {
  const ModifyOrderSheet({super.key, required this.order});

  final TradingOrder order;

  @override
  ConsumerState<ModifyOrderSheet> createState() => _ModifyOrderSheetState();
}

class _ModifyOrderSheetState extends ConsumerState<ModifyOrderSheet> {
  late final TextEditingController _priceController;
  late final TextEditingController _qtyController;
  late final Decimal _tickSize;
  String? _error;

  @override
  void initState() {
    super.initState();
    _priceController = TextEditingController(
      text: widget.order.price > Decimal.zero
          ? widget.order.price.toString()
          : '',
    );
    _qtyController = TextEditingController(
      text: widget.order.quantity.toString(),
    );
    // Bước giá của hợp đồng (contractSpec 08-04) — không hardcode.
    _tickSize = contractSpecOf(widget.order.contractCode).tickSize;
  }

  @override
  void dispose() {
    _priceController.dispose();
    _qtyController.dispose();
    super.dispose();
  }

  void _stepPrice(bool up) =>
      _step(_priceController, up ? _tickSize : -_tickSize);

  void _stepQty(bool up) => _step(_qtyController, up ? Decimal.one : -Decimal.one);

  void _step(TextEditingController controller, Decimal delta) {
    final current = Decimal.tryParse(controller.text.trim()) ?? Decimal.zero;
    final next = current + delta;
    setState(() {
      controller.text = next <= Decimal.zero ? '' : next.toString();
      controller.selection =
          TextSelection.collapsed(offset: controller.text.length);
      _error = null;
    });
  }

  void _confirm() {
    final newPrice = Decimal.tryParse(_priceController.text.trim());
    final newQty = Decimal.tryParse(_qtyController.text.trim());
    if (newPrice == null || newPrice <= Decimal.zero) {
      setState(() => _error = 'Vui lòng nhập giá mới lớn hơn 0');
      return;
    }
    if (newQty == null || newQty < Decimal.one) {
      setState(() => _error = 'Khối lượng mới phải từ 1 lô');
      return;
    }
    Navigator.of(context).pop();
    ref.read(tradingProvider.notifier).amendOrder(
          widget.order.id,
          newPrice,
          newQty,
        );
  }

  @override
  Widget build(BuildContext context) {
    final order = widget.order;
    return Padding(
      padding: EdgeInsets.only(
        left: 16,
        right: 16,
        top: 16,
        bottom: MediaQuery.of(context).viewInsets.bottom + 16,
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Container(
            width: 36,
            height: 4,
            margin: const EdgeInsets.only(bottom: 12),
            decoration: BoxDecoration(
              color: AppColors.hairline,
              borderRadius: BorderRadius.circular(2),
            ),
          ),
          Text(
            'Sửa lệnh ${order.id}',
            style: AppTypography.tabular(
              fontSize: 15,
              fontWeight: FontWeight.w700,
              color: AppColors.textWhite,
            ),
          ),
          const SizedBox(height: 2),
          Text(
            '${order.contractCode} · ${order.side.label} ${order.type.label}'
            ' · KL đã khớp ${tradingFormatAmount(order.filledQuantity)}',
            style: AppTypography.tabular(
              fontSize: 11,
              color: AppColors.textMuted,
            ),
          ),
          const SizedBox(height: 14),
          _SheetField(
            key: const ValueKey<String>('modify.priceField'),
            label: 'Giá mới',
            controller: _priceController,
            onMinus: () => _stepPrice(false),
            onPlus: () => _stepPrice(true),
          ),
          const SizedBox(height: 12),
          _SheetField(
            key: const ValueKey<String>('modify.qtyField'),
            label: 'Khối lượng mới (lô)',
            controller: _qtyController,
            onMinus: () => _stepQty(false),
            onPlus: () => _stepQty(true),
          ),
          if (_error != null) ...<Widget>[
            const SizedBox(height: 8),
            Text(
              _error!,
              style: AppTypography.tabular(
                fontSize: 12,
                color: AppColors.tradingDown,
              ),
            ),
          ],
          const SizedBox(height: 16),
          Row(
            children: <Widget>[
              Expanded(
                child: OutlinedButton(
                  onPressed: () => Navigator.of(context).pop(),
                  style: OutlinedButton.styleFrom(
                    foregroundColor: AppColors.textMuted,
                    side: const BorderSide(color: AppColors.hairline),
                    padding: const EdgeInsets.symmetric(vertical: 12),
                  ),
                  child: const Text('Hủy bỏ'),
                ),
              ),
              const SizedBox(width: 10),
              Expanded(
                child: ElevatedButton(
                  onPressed: _confirm,
                  style: ElevatedButton.styleFrom(
                    backgroundColor: AppColors.primaryYellow,
                    foregroundColor: AppColors.textOnPrimary,
                    padding: const EdgeInsets.symmetric(vertical: 12),
                  ),
                  child: Text(
                    'Xác nhận sửa',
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
        ],
      ),
    );
  }
}

/// Trường số tối giản trong sheet: nhãn + TextField + nút ± bước cố định.
class _SheetField extends StatelessWidget {
  const _SheetField({
    super.key,
    required this.label,
    required this.controller,
    required this.onMinus,
    required this.onPlus,
  });

  final String label;
  final TextEditingController controller;
  final VoidCallback onMinus;
  final VoidCallback onPlus;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Text(
          label,
          style: AppTypography.tabular(
            fontSize: 12,
            color: AppColors.textMuted,
          ),
        ),
        const SizedBox(height: 6),
        Row(
          children: <Widget>[
            _StepButton('-', onMinus),
            Expanded(
              child: Container(
                height: 36,
                decoration: BoxDecoration(
                  color: AppColors.surfaceElevated,
                  borderRadius: BorderRadius.circular(6),
                  border: Border.all(color: AppColors.hairline),
                ),
                child: TextField(
                  controller: controller,
                  keyboardType: const TextInputType.numberWithOptions(
                    decimal: true,
                  ),
                  textAlign: TextAlign.center,
                  style: AppTypography.tabular(
                    fontSize: 14,
                    fontWeight: FontWeight.w600,
                    color: AppColors.textWhite,
                  ),
                  decoration: InputDecoration(
                    isDense: true,
                    contentPadding: const EdgeInsets.symmetric(
                      horizontal: 8,
                      vertical: 9,
                    ),
                    border: InputBorder.none,
                    hintText: 'Nhập giá',
                    hintStyle: AppTypography.tabular(
                      fontSize: 14,
                      color: AppColors.textMuted,
                    ),
                  ),
                ),
              ),
            ),
            _StepButton('+', onPlus),
          ],
        ),
      ],
    );
  }
}

class _StepButton extends StatelessWidget {
  const _StepButton(this.label, this.onTap);

  final String label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(6),
      child: Container(
        width: 32,
        height: 36,
        alignment: Alignment.center,
        decoration: BoxDecoration(
          color: AppColors.surfaceCard,
          borderRadius: BorderRadius.circular(6),
          border: Border.all(color: AppColors.hairline),
        ),
        child: Text(
          label,
          style: AppTypography.tabular(
            fontSize: 16,
            fontWeight: FontWeight.w600,
            color: AppColors.textWhite,
          ),
        ),
      ),
    );
  }
}