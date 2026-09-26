import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../providers/trading_provider.dart';
import '../widgets/order_book_list.dart';
import '../widgets/order_form_widget.dart';

/// Màn Giao dịch (HDSD Mục 2.3) — thay placeholder 08-01 tại `/trade`.
///
/// - Form đặt lệnh (2.3.1–2.3.4) tự xử lý PIN gate (mở `PinVerificationScreen`).
/// - Sổ lệnh (2.3.5–2.3.8): tabs + Hủy tất cả/Sửa/Hủy + Tải thêm.
/// - `toastMessage` (đặt/sửa/hủy thành công) → SnackBar một lần rồi `clearToast`.
class TradingScreen extends ConsumerStatefulWidget {
  const TradingScreen({super.key});

  @override
  ConsumerState<TradingScreen> createState() => _TradingScreenState();
}

class _TradingScreenState extends ConsumerState<TradingScreen> {
  @override
  Widget build(BuildContext context) {
    // ref.listen trong build (pattern ConsumerStatefulWidget) — mỗi toast 1 lần.
    ref.listen<String?>(
      tradingProvider.select((s) => s.toastMessage),
      (_, next) {
        if (next == null) return;
        ScaffoldMessenger.of(context)
          ..hideCurrentSnackBar()
          ..showSnackBar(
            SnackBar(
              backgroundColor: AppColors.surfaceElevated,
              behavior: SnackBarBehavior.floating,
              content: Text(
                next,
                style: AppTypography.tabular(
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                  color: AppColors.textWhite,
                ),
              ),
            ),
          );
        ref.read(tradingProvider.notifier).clearToast();
      },
    );

    return Scaffold(
      backgroundColor: AppColors.canvasDark,
      appBar: AppBar(
        backgroundColor: AppColors.canvasDark,
        elevation: 0,
        title: Text(
          'Giao dịch',
          style: AppTypography.tabular(
            fontSize: 16,
            fontWeight: FontWeight.w700,
            color: AppColors.textWhite,
          ),
        ),
      ),
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(16, 8, 16, 24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: const <Widget>[
              OrderFormWidget(),
              SizedBox(height: 28),
              OrderBookList(),
            ],
          ),
        ),
      ),
    );
  }
}