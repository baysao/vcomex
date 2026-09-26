import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../../../features/auth/presentation/screens/pin_verification_screen.dart';
import '../../../home/data/seed_market_data.dart';
import '../../models/order_models.dart';
import '../../providers/trading_provider.dart';
import 'order_type_selector.dart';
import 'quick_qty_slider.dart';

/// Form đặt lệnh (HDSD 2.3.1–2.3.4) — mọi số định dạng tabular (Rule #4),
/// mọi phép tính `Decimal` (Rule #1), màu chỉ từ `AppColors`.
///
/// Luồng: nhập mã/lệnh/giá/KL → xem tạm tính ký quỹ → "Đặt lệnh Mua/Bán".
/// Khi chưa verify PIN (08-02) → mở `PinVerificationScreen`; đúng PIN → lệnh
/// được gửi (không bao giờ gửi PIN — Rule #6).
class OrderFormWidget extends ConsumerStatefulWidget {
  const OrderFormWidget({super.key});

  @override
  ConsumerState<OrderFormWidget> createState() => _OrderFormWidgetState();
}

class _OrderFormWidgetState extends ConsumerState<OrderFormWidget> {
  bool _pinDialogOpen = false;

  ProviderSubscription<bool>? _pinSub;

  @override
  void initState() {
    super.initState();
    // Riverpod 2.x: `ref.listen` chỉ dùng trong build — ngoài build (initState)
    // phải dùng `listenManual` + đóng subscription khi dispose.
    // Chưa verify PIN → mở màn PIN rồi tự tiếp tục action (TC_AUTH_004).
    _pinSub = ref.listenManual<bool>(
      tradingProvider.select((s) => s.pinRequired),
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
      ref.read(tradingProvider.notifier).cancelPinGate();
    }
  }

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(tradingProvider);
    final notifier = ref.read(tradingProvider.notifier);
    final spec = state.spec;
    final showPrice = state.orderType == OrderType.lo ||
        state.orderType == OrderType.stl;
    final showStop = state.orderType.isConditional;
    final canPlace =
        state.validationError == null && state.hasMargin;
    final isBuy = state.side == OrderSide.buy;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        // ── Hợp đồng ──
        _sectionLabel('Hợp đồng'),
        Container(
          width: double.infinity,
          padding: const EdgeInsets.symmetric(horizontal: 12),
          decoration: BoxDecoration(
            color: AppColors.surfaceCard,
            borderRadius: BorderRadius.circular(6),
            border: Border.all(color: AppColors.hairline),
          ),
          child: DropdownButtonHideUnderline(
            child: DropdownButton<String>(
              value: state.selectedSymbol,
              isExpanded: true,
              dropdownColor: AppColors.surfaceElevated,
              iconEnabledColor: AppColors.textMuted,
              style: AppTypography.tabular(
                fontSize: 14,
                fontWeight: FontWeight.w600,
                color: AppColors.textWhite,
              ),
              items: <DropdownMenuItem<String>>[
                for (final row in marketSeedRows)
                  DropdownMenuItem<String>(
                    value: row.data.symbol,
                    child: Text(
                      row.data.symbol,
                      style: AppTypography.tabular(
                        fontSize: 14,
                        color: AppColors.textWhite,
                      ),
                    ),
                  ),
              ],
              onChanged: (String? value) {
                if (value != null) notifier.selectSymbol(value);
              },
            ),
          ),
        ),
        const SizedBox(height: 12),

        // ── Mua/LONG · Bán/SHORT ──
        Row(
          children: <Widget>[
            Expanded(
              child: _SideButton(
                label: 'Mua',
                subLabel: 'LONG',
                selected: isBuy,
                up: true,
                onTap: () => notifier.setSide(OrderSide.buy),
              ),
            ),
            const SizedBox(width: 8),
            Expanded(
              child: _SideButton(
                label: 'Bán',
                subLabel: 'SHORT',
                selected: !isBuy,
                up: false,
                onTap: () => notifier.setSide(OrderSide.sell),
              ),
            ),
          ],
        ),
        const SizedBox(height: 12),

        // ── Loại lệnh ──
        const OrderTypeSelector(),
        const SizedBox(height: 12),

        // ── Giá đặt / Giá dừng (theo loại lệnh) ──
        if (showPrice) ...<Widget>[
          _NumericField(
            key: const ValueKey<String>('trading.priceField'),
            label: 'Giá đặt',
            value: state.price,
            step: spec.tickSize,
            onChanged: notifier.setPrice,
            onStep: notifier.stepPrice,
          ),
          const SizedBox(height: 12),
        ],
        if (showStop) ...<Widget>[
          _NumericField(
            key: const ValueKey<String>('trading.stopField'),
            label: 'Giá dừng',
            value: state.stopPrice,
            step: spec.tickSize,
            onChanged: notifier.setStopPrice,
            onStep: notifier.stepPrice,
          ),
          const SizedBox(height: 12),
        ],

        // ── Giá thị trường realtime (depth@) ──
        _MarketPriceBox(state: state),
        const SizedBox(height: 12),

        // ── Khối lượng ──
        _NumericField(
          key: const ValueKey<String>('trading.qtyField'),
          label: 'Khối lượng (lô)',
          value: state.quantity,
          step: Decimal.one,
          onChanged: notifier.setQuantity,
          onStep: notifier.stepQuantity,
        ),
        const SizedBox(height: 12),
        const QuickQtySlider(),
        const SizedBox(height: 12),

        // ── Ngày hiệu lực ──
        _sectionLabel('Ngày hiệu lực'),
        Wrap(
          spacing: 8,
          children: <Widget>[
            for (final validity in ValidityType.values)
              _ValidityChip(
                label: validity.label,
                selected: validity == state.validity,
                onTap: () => notifier.setValidity(validity),
              ),
          ],
        ),
        if (state.validity == ValidityType.gtd) ...<Widget>[
          const SizedBox(height: 8),
          _GtdDateField(
            expireDate: state.expireDate,
            onTap: () async {
              final now = DateTime.now();
              final picked = await showDatePicker(
                context: context,
                initialDate: state.expireDate ?? now,
                firstDate: now,
                lastDate: now.add(const Duration(days: 365)),
              );
              if (picked != null) notifier.setExpireDate(picked);
            },
          ),
        ],
        const SizedBox(height: 12),

        // ── Tạm tính ký quỹ ──
        _MarginEstimateBox(state: state),
        const SizedBox(height: 16),

        // ── Lỗi inline ──
        if (state.errorMessage != null) ...<Widget>[
          Container(
            width: double.infinity,
            padding: const EdgeInsets.all(10),
            decoration: BoxDecoration(
              color: AppColors.tradingDownBg,
              borderRadius: BorderRadius.circular(6),
            ),
            child: Text(
              state.errorMessage!,
              style: AppTypography.tabular(
                fontSize: 12,
                color: AppColors.tradingDown,
              ),
            ),
          ),
          const SizedBox(height: 12),
        ],

        // ── Nút chính ──
        SizedBox(
          width: double.infinity,
          height: 48,
          child: ElevatedButton(
            onPressed: canPlace ? () => notifier.placeOrder() : null,
            style: ElevatedButton.styleFrom(
              backgroundColor: isBuy
                  ? AppColors.tradingUp
                  : AppColors.tradingDown,
              foregroundColor: canPlace
                  ? AppColors.textOnPrimary
                  : AppColors.textMuted,
              disabledBackgroundColor: AppColors.surfaceElevated,
              shadowColor: Colors.transparent,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(6),
              ),
            ),
            child: Text(
              'Đặt lệnh ${state.side.label}',
              style: AppTypography.tabular(
                fontSize: 15,
                fontWeight: FontWeight.w700,
                color: canPlace
                    ? AppColors.textOnPrimary
                    : AppColors.textMuted,
              ),
            ),
          ),
        ),
        const SizedBox(height: 8),
      ],
    );
  }

  Widget _sectionLabel(String text) => Padding(
        padding: const EdgeInsets.only(bottom: 6),
        child: Text(
          text,
          style: AppTypography.tabular(
            fontSize: 12,
            fontWeight: FontWeight.w500,
            color: AppColors.textMuted,
          ),
        ),
      );
}

/// Khung giá thị trường realtime: Giá tham chiếu / Bid / Ask (depth@).
class _MarketPriceBox extends StatelessWidget {
  const _MarketPriceBox({required this.state});

  final TradingState state;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(
        color: AppColors.surfaceCard,
        borderRadius: BorderRadius.circular(6),
        border: Border.all(color: AppColors.hairline),
      ),
      child: Column(
        children: <Widget>[
          _priceRow('Giá thị trường', state.referencePrice,
              AppColors.textBody),
          const SizedBox(height: 4),
          _priceRow('Giá Mua (Bid)', state.bidPrice, AppColors.tradingUp),
          const SizedBox(height: 4),
          _priceRow('Giá Bán (Ask)', state.askPrice, AppColors.tradingDown),
        ],
      ),
    );
  }

  Widget _priceRow(String label, Decimal value, Color color) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.spaceBetween,
      children: <Widget>[
        Text(
          label,
          style: AppTypography.tabular(
            fontSize: 12,
            color: AppColors.textMuted,
          ),
        ),
        Text(
          _formatAmount(value),
          style: AppTypography.tabular(
            fontSize: 13,
            fontWeight: FontWeight.w600,
            color: color,
          ),
        ),
      ],
    );
  }
}

/// Bảng tạm tính ký quỹ pre-trade (Rule #2) — tabular (Rule #4).
class _MarginEstimateBox extends StatelessWidget {
  const _MarginEstimateBox({required this.state});

  final TradingState state;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(
        color: AppColors.surfaceCard,
        borderRadius: BorderRadius.circular(6),
        border: Border.all(color: AppColors.hairline),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          _row(
            'Ký quỹ yêu cầu (tạm tính)',
            '${_formatAmount(state.estimatedMargin)} đ',
            state.hasMargin ? AppColors.textBody : AppColors.tradingDown,
          ),
          const SizedBox(height: 4),
          _row(
            'Ký quỹ khả dụng',
            '${_formatAmount(state.account.usableBalance)} đ',
            AppColors.textBody,
          ),
          const SizedBox(height: 4),
          _row(
            'KL tối đa theo ký quỹ',
            '${_formatAmount(state.maxQtyByMargin)} lô',
            AppColors.accentTurquoise,
          ),
          if (!state.hasMargin) ...<Widget>[
            const SizedBox(height: 8),
            Text(
              'Ký quỹ khả dụng không đủ để đặt lệnh này',
              style: AppTypography.tabular(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: AppColors.tradingDown,
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _row(String label, String value, Color color) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.spaceBetween,
      children: <Widget>[
        Text(
          label,
          style: AppTypography.tabular(
            fontSize: 12,
            color: AppColors.textMuted,
          ),
        ),
        Text(
          value,
          style: AppTypography.tabular(
            fontSize: 13,
            fontWeight: FontWeight.w600,
            color: color,
          ),
        ),
      ],
    );
  }
}

/// Chọn ngày hết hiệu lực khi lệnh GTD (HDSD 2.3.1 Bước 2).
class _GtdDateField extends StatelessWidget {
  const _GtdDateField({required this.expireDate, required this.onTap});

  final DateTime? expireDate;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final text = expireDate == null
        ? 'Chọn ngày'
        : '${expireDate!.day.toString().padLeft(2, '0')}/'
            '${expireDate!.month.toString().padLeft(2, '0')}/'
            '${expireDate!.year}';
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(6),
      child: Container(
        width: double.infinity,
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
        decoration: BoxDecoration(
          color: AppColors.surfaceElevated,
          borderRadius: BorderRadius.circular(6),
          border: Border.all(color: AppColors.hairline),
        ),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: <Widget>[
            Text(
              'Ngày hết hiệu lực',
              style: AppTypography.tabular(
                fontSize: 12,
                color: AppColors.textMuted,
              ),
            ),
            Text(
              text,
              style: AppTypography.tabular(
                fontSize: 13,
                fontWeight: FontWeight.w600,
                color: AppColors.textWhite,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Nút chọn hướng Mua/LONG · Bán/SHORT (HDSD 2.3).
class _SideButton extends StatelessWidget {
  const _SideButton({
    required this.label,
    required this.subLabel,
    required this.selected,
    required this.up,
    required this.onTap,
  });

  final String label;
  final String subLabel;
  final bool selected;
  final bool up;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final accent = up ? AppColors.tradingUp : AppColors.tradingDown;
    final bg = selected ? (up ? AppColors.tradingUpBg : AppColors.tradingDownBg)
        : AppColors.surfaceCard;
    final fg = selected ? accent : AppColors.textMuted;
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(6),
      child: Container(
        height: 40,
        decoration: BoxDecoration(
          color: bg,
          borderRadius: BorderRadius.circular(6),
          border: Border.all(color: selected ? accent : AppColors.hairline),
        ),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: <Widget>[
            Text(
              label,
              style: AppTypography.tabular(
                fontSize: 14,
                fontWeight: FontWeight.w700,
                color: fg,
              ),
            ),
            const SizedBox(width: 6),
            Text(
              subLabel,
              style: AppTypography.tabular(
                fontSize: 10,
                fontWeight: selected ? FontWeight.w700 : FontWeight.w500,
                color: fg,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Chip ngày hiệu lực DAY / GTC / GTD.
class _ValidityChip extends StatelessWidget {
  const _ValidityChip({
    required this.label,
    required this.selected,
    required this.onTap,
  });

  final String label;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(6),
      child: Container(
        height: 30,
        alignment: Alignment.center,
        padding: const EdgeInsets.symmetric(horizontal: 12),
        decoration: BoxDecoration(
          color: selected ? AppColors.surfaceElevated : AppColors.surfaceCard,
          borderRadius: BorderRadius.circular(6),
          border: Border.all(
            color: selected ? AppColors.primaryYellow : AppColors.hairline,
          ),
        ),
        child: Text(
          label,
          style: AppTypography.tabular(
            fontSize: 12,
            fontWeight: selected ? FontWeight.w700 : FontWeight.w500,
            color: selected ? AppColors.textWhite : AppColors.textMuted,
          ),
        ),
      ),
    );
  }
}

/// Trường nhập số (Giá/Giá dừng/Khối lượng) với nút ± bước `step`.
/// Giá trị lưu trong provider là `Decimal`; hiển thị tabular (Rule #4).
class _NumericField extends StatefulWidget {
  const _NumericField({
    super.key,
    required this.label,
    required this.value,
    required this.step,
    required this.onChanged,
    required this.onStep,
  });

  final String label;
  final Decimal value;
  final Decimal step;
  final ValueChanged<Decimal> onChanged;
  final ValueChanged<Decimal> onStep;

  @override
  State<_NumericField> createState() => _NumericFieldState();
}

class _NumericFieldState extends State<_NumericField> {
  late final TextEditingController _controller;
  bool _syncing = false;

  @override
  void initState() {
    super.initState();
    _controller = TextEditingController(text: _format(widget.value));
  }

  @override
  void didUpdateWidget(covariant _NumericField oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.value != widget.value) {
      _syncing = true;
      _controller.text = _format(widget.value);
      _syncing = false;
    }
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  static String _format(Decimal value) =>
      value <= Decimal.zero ? '' : value.toString();

  void _handleChanged(String text) {
    if (_syncing) return;
    final parsed = Decimal.tryParse(text.trim());
    widget.onChanged(parsed ?? Decimal.zero);
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Text(
          widget.label,
          style: AppTypography.tabular(
            fontSize: 12,
            color: AppColors.textMuted,
          ),
        ),
        const SizedBox(height: 6),
        Row(
          children: <Widget>[
            _StepButton('-', () => widget.onStep(-widget.step)),
            Expanded(
              child: Container(
                height: 36,
                decoration: BoxDecoration(
                  color: AppColors.surfaceElevated,
                  borderRadius: BorderRadius.circular(6),
                  border: Border.all(color: AppColors.hairline),
                ),
                child: TextField(
                  controller: _controller,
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
                    hintStyle: AppTypography.tabular(
                      fontSize: 14,
                      color: AppColors.textMuted,
                    ),
                  ),
                  onChanged: _handleChanged,
                ),
              ),
            ),
            _StepButton('+', () => widget.onStep(widget.step)),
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

/// Định dạng số VN: dấu chấm phân tách hàng nghìn (VD: 3.710.000).
String tradingFormatAmount(Decimal value) {
  final text = value.toString();
  final clean =
      text.endsWith('.0') ? text.substring(0, text.length - 2) : text;
  final parts = clean.split('.');
  final integer = parts[0];
  final buffer = StringBuffer();
  final digits = integer.length;
  for (var i = 0; i < digits; i++) {
    buffer.write(integer[i]);
    final remaining = digits - i - 1;
    if (remaining > 0 && remaining % 3 == 0) buffer.write('.');
  }
  if (parts.length > 1) buffer.write('.${parts[1]}');
  return buffer.toString();
}

String _formatAmount(Decimal value) => tradingFormatAmount(value);