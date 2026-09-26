import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../../../core/models/account_summary.dart';
import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';

/// Thẻ Tổng tài sản ròng (HDSD 2.1.1) — Eye-toggle ẩn/hiện số dư +
/// Tỷ lệ ký quỹ với trạng thái màu chuẩn Binance.
///
/// Mọi số tài chính dùng `Decimal` và `AppTypography.tabular`
/// (= `FontFeature.tabularFigures`, FCom Rule #4 — các số không nhảy vị trí).
class NetAssetCard extends StatefulWidget {
  const NetAssetCard({super.key, required this.summary});

  final AccountSummary summary;

  @override
  State<NetAssetCard> createState() => _NetAssetCardState();
}

class _NetAssetCardState extends State<NetAssetCard> {
  static final NumberFormat _vnd = NumberFormat('#,##0');

  bool _hidden = false;

  @override
  Widget build(BuildContext context) {
    final s = widget.summary;
    return Container(
      margin: const EdgeInsets.symmetric(horizontal: 16),
      padding: const EdgeInsets.all(20),
      decoration: BoxDecoration(
        color: AppColors.surfaceCard,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: AppColors.hairline),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  'Tổng tài sản ròng',
                  style: AppTypography.tabular(
                    fontSize: 13,
                    color: AppColors.textMuted,
                  ),
                ),
              ),
              IconButton(
                tooltip: _hidden ? 'Hiện số dư' : 'Ẩn số dư',
                visualDensity: VisualDensity.compact,
                icon: Icon(
                  _hidden ? Icons.visibility_off : Icons.visibility,
                  color: AppColors.textMuted,
                  size: 20,
                ),
                onPressed: () => setState(() => _hidden = !_hidden),
              ),
            ],
          ),
          Text(
            _hidden ? _maskVnd(s.netAssetValue) : _formatVnd(s.netAssetValue),
            style: AppTypography.tabular(
              fontSize: 28,
              fontWeight: FontWeight.w700,
              color: AppColors.textWhite,
            ),
          ),
          const SizedBox(height: 16),
          Row(
            children: [
              Expanded(
                child: _LabelValueRow(
                  label: 'Khả dụng',
                  value: _hidden
                      ? _maskVnd(s.usableBalance)
                      : _formatVnd(s.usableBalance),
                  color: AppColors.textBody,
                ),
              ),
              const SizedBox(width: 12),
              Expanded(child: _buildMarginRatio(s.marginRatio)),
            ],
          ),
        ],
      ),
    );
  }

  /// Chuỗi tiền VND locale-safe: format `#,##0` + suffix ' VND'
  /// (không phụ thuộc khởi tạo locale data trong test).
  String _formatVnd(Decimal value) {
    final rounded = int.parse(value.round().toString());
    return '${_vnd.format(rounded)} VND';
  }

  /// Che số tiền giữ độ rộng: `150,000,000 VND` → `***,***,*** VND`.
  String _maskVnd(Decimal value) {
    final formatted = _formatVnd(value);
    final pieces = formatted.split(' ');
    final maskedDigits = pieces.first.replaceAll(RegExp(r'\d'), '*');
    return maskedDigits.isEmpty ? formatted : '$maskedDigits ${pieces.last}';
  }

  Widget _buildMarginRatio(Decimal ratio) {
    final color = _marginColor(ratio);
    return _LabelValueRow(
      label: 'Tỷ lệ ký quỹ',
      value: '${ratio.round()}%',
      color: color,
      badge: _MarginBadge(label: _marginLabel(ratio), color: color),
    );
  }

  Color _marginColor(Decimal ratio) {
    if (ratio >= Decimal.fromInt(120)) return AppColors.tradingUp; // An toàn
    if (ratio >= Decimal.fromInt(100)) return AppColors.primaryYellow; // Warning
    return AppColors.tradingDown; // Nguy hiểm
  }

  String _marginLabel(Decimal ratio) {
    if (ratio >= Decimal.fromInt(120)) return 'AN TOÀN';
    if (ratio >= Decimal.fromInt(100)) return 'WARNING';
    return 'NGUY HIỂM';
  }
}

/// Một dòng nhãn + giá trị (dùng cho "Khả dụng" và "Tỷ lệ ký quỹ").
class _LabelValueRow extends StatelessWidget {
  const _LabelValueRow({
    required this.label,
    required this.value,
    required this.color,
    this.badge,
  });

  final String label;
  final String value;
  final Color color;
  final Widget? badge;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          label,
          style: AppTypography.tabular(fontSize: 12, color: AppColors.textMuted),
        ),
        const SizedBox(height: 4),
        Row(
          children: [
            Flexible(
              child: Text(
                value,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: AppTypography.tabular(
                  fontSize: 14,
                  fontWeight: FontWeight.w600,
                  color: color,
                ),
              ),
            ),
            if (badge != null) ...[
              const SizedBox(width: 6),
              badge!,
            ],
          ],
        ),
      ],
    );
  }
}

/// Badge trạng thái ký quỹ (AN TOÀN / WARNING / NGUY HIỂM).
class _MarginBadge extends StatelessWidget {
  const _MarginBadge({required this.label, required this.color});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.15),
        borderRadius: BorderRadius.circular(4),
      ),
      child: Text(
        label,
        style: AppTypography.tabular(
          fontSize: 10,
          fontWeight: FontWeight.w700,
          color: color,
        ),
      ),
    );
  }
}