import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../../core/theme/app_colors.dart';

/// Bàn phím PIN 6 số (1-9, 0, backspace) — tự submit khi nhập đủ 6 chữ số,
/// có haptic feedback mỗi lần bấm.
class PinPadWidget extends StatefulWidget {
  const PinPadWidget({super.key, required this.onCompleted, this.onChanged});

  /// Gọi khi đủ 6 chữ số — callback kèm PIN đã nhập.
  final void Function(String pin) onCompleted;

  /// Gọi sau mỗi lần thay đổi số đã nhập (optional).
  final void Function(String pin)? onChanged;

  @override
  PinPadWidgetState createState() => PinPadWidgetState();
}

class PinPadWidgetState extends State<PinPadWidget> {
  static const int pinLength = 6;

  final List<int> _digits = <int>[];

  bool get isComplete => _digits.length == pinLength;

  void _addDigit(int digit) {
    if (isComplete) return;
    HapticFeedback.lightImpact();
    setState(() => _digits.add(digit));
    final pin = _currentPin();
    widget.onChanged?.call(pin);
    if (isComplete) {
      widget.onCompleted(pin);
    }
  }

  void _removeDigit() {
    if (_digits.isEmpty) return;
    HapticFeedback.selectionClick();
    setState(() => _digits.removeLast());
    widget.onChanged?.call(_currentPin());
  }

  String _currentPin() => _digits.join();

  /// Xóa toàn bộ số đã nhập (khi PIN sai).
  void clear() {
    if (_digits.isEmpty) return;
    setState(_digits.clear);
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        _buildDots(),
        const SizedBox(height: 28),
        GridView.count(
          crossAxisCount: 3,
          shrinkWrap: true,
          physics: const NeverScrollableScrollPhysics(),
          mainAxisSpacing: 12,
          crossAxisSpacing: 12,
          children: <Widget>[
            for (final digit in <int>[1, 2, 3, 4, 5, 6, 7, 8, 9])
              _PadKey(
                label: '$digit',
                onTap: () => _addDigit(digit),
              ),
            const SizedBox.shrink(),
            _PadKey(
              label: '0',
              onTap: () => _addDigit(0),
            ),
            _PadKey(
              label: '',
              icon: Icons.backspace_outlined,
              onTap: _removeDigit,
            ),
          ],
        ),
      ],
    );
  }

  Widget _buildDots() {
    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: <Widget>[
        for (var i = 0; i < pinLength; i++)
          AnimatedContainer(
            duration: const Duration(milliseconds: 150),
            margin: const EdgeInsets.symmetric(horizontal: 8),
            width: 14,
            height: 14,
            decoration: BoxDecoration(
              shape: BoxShape.circle,
              color: i < _digits.length
                  ? AppColors.primaryYellow
                  : AppColors.surfaceElevated,
              border: Border.all(
                color: i < _digits.length
                    ? AppColors.primaryYellow
                    : AppColors.borderStrong,
              ),
            ),
          ),
      ],
    );
  }
}

class _PadKey extends StatelessWidget {
  const _PadKey({required this.label, this.icon, required this.onTap});

  final String label;
  final IconData? icon;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Material(
      color: AppColors.surfaceCard,
      borderRadius: BorderRadius.circular(12),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(12),
        child: SizedBox(
          height: 64,
          child: Center(
            child: icon != null
                ? Icon(icon, color: AppColors.textBody, size: 24)
                : Text(
                    label,
                    style: const TextStyle(
                      fontSize: 24,
                      fontWeight: FontWeight.w500,
                      color: AppColors.textBody,
                    ),
                  ),
          ),
        ),
      ),
    );
  }
}