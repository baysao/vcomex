import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../providers/auth_provider.dart';
import '../widgets/pin_pad_widget.dart';

/// Màn hình xác thực PIN 6 số — dùng trước các thao tác quan trọng
/// (đặt lệnh / chuyển tiền trong Plan 08-03 → 08-06).
///
/// `Navigator.pop(true)` khi PIN đúng; hiển thị lỗi + chống brute-force nhẹ
/// (delay 300ms từ lần sai thứ 5).
class PinVerificationScreen extends ConsumerStatefulWidget {
  const PinVerificationScreen({super.key, this.title = 'Nhập mã PIN'});

  final String title;

  @override
  ConsumerState<PinVerificationScreen> createState() =>
      _PinVerificationScreenState();
}

class _PinVerificationScreenState extends ConsumerState<PinVerificationScreen> {
  final _padKey = GlobalKey<PinPadWidgetState>();
  int _errorCount = 0;
  bool _checking = false;

  Future<void> _onPinCompleted(String pin) async {
    if (_checking) return;
    setState(() => _checking = true);

    final verified = await ref.read(pinServiceProvider).verifyPin(pin);

    if (!mounted) return;
    setState(() => _checking = false);

    if (verified) {
      ref.read(authProvider.notifier).markPinVerified();
      Navigator.of(context).pop(true);
      return;
    }

    setState(() {
      _errorCount++;
    });
    _padKey.currentState?.clear();
    if (_errorCount >= 5) {
      await Future<void>.delayed(const Duration(milliseconds: 300));
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: AppColors.canvasDark,
      appBar: AppBar(title: Text(widget.title)),
      body: SafeArea(
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 32, vertical: 16),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Text(
                widget.title,
                style: AppTypography.tabular(
                  fontSize: 20,
                  fontWeight: FontWeight.w600,
                  color: AppColors.textWhite,
                ),
              ),
              const SizedBox(height: 8),
              Text(
                'Nhập 6 chữ số để tiếp tục',
                style: AppTypography.tabular(
                  fontSize: 14,
                  color: AppColors.textMuted,
                ),
              ),
              const SizedBox(height: 32),
              PinPadWidget(key: _padKey, onCompleted: _onPinCompleted),
              const SizedBox(height: 24),
              if (_errorCount > 0)
                Text(
                  'Mã PIN không đúng',
                  style: AppTypography.tabular(
                    fontSize: 14,
                    color: AppColors.tradingDown,
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}