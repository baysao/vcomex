import 'dart:async';

import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../../../core/models/market_data.dart';
import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';

/// Cell giá nhấp nháy 300ms khi nhận tick mới (TC_MKT_004 / hiệu ứng blink).
///
/// - Khi `lastPrice` thay đổi: nền sáng `tradingUpBg` (tăng) hoặc
///   `tradingDownBg` (giảm) trong đúng 300ms rồi về bình thường.
/// - Bọc `RepaintBoundary` để thay đổi chỉ repaint ô này, không repaint bảng.
/// - Luôn dùng `AppTypography.tabular` (tabular-nums, FCom Rule #4).
class BlinkingPriceCell extends StatefulWidget {
  const BlinkingPriceCell({super.key, required this.data});

  final MarketData data;

  @override
  State<BlinkingPriceCell> createState() => _BlinkingPriceCellState();
}

class _BlinkingPriceCellState extends State<BlinkingPriceCell> {
  static const Duration _flashDuration = Duration(milliseconds: 300);

  static final NumberFormat _number = NumberFormat('#,##0');

  Color? _flashBg;
  Timer? _timer;

  @override
  void didUpdateWidget(BlinkingPriceCell oldWidget) {
    super.didUpdateWidget(oldWidget);
    final oldPrice = oldWidget.data.lastPrice;
    final newPrice = widget.data.lastPrice;
    if (oldPrice != newPrice) {
      _flash(newPrice > oldPrice);
    }
  }

  void _flash(bool isUp) {
    _timer?.cancel();
    setState(() => _flashBg = isUp ? AppColors.tradingUpBg : AppColors.tradingDownBg);
    _timer = Timer(_flashDuration, () {
      if (mounted) setState(() => _flashBg = null);
    });
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return RepaintBoundary(
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 6),
        decoration: BoxDecoration(
          color: _flashBg,
          borderRadius: BorderRadius.circular(4),
        ),
        alignment: Alignment.centerRight,
        child: Text(
          _number.format(int.parse(widget.data.lastPrice.round().toString())),
          style: AppTypography.tabular(
            fontSize: 13,
            fontWeight: FontWeight.w600,
            color: _priceColor(),
          ),
        ),
      ),
    );
  }

  Color _priceColor() {
    final change = widget.data.changePercent;
    if (change > Decimal.zero) return AppColors.tradingUp;
    if (change < Decimal.zero) return AppColors.tradingDown;
    return AppColors.textBody;
  }
}