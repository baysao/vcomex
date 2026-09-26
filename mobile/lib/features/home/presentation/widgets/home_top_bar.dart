import 'package:flutter/material.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';

/// Top Bar Trang chủ (HDSD 2.1.1): avatar + tên tiểu khoản | tìm kiếm | thông báo.
class HomeTopBar extends StatelessWidget {
  const HomeTopBar({super.key, this.subAccountLabel = '045C000123-1'});

  /// Tên tiểu khoản mặc định theo HDSD — dữ liệu thật kết nối ở plan sau
  /// (boundaries 08-03).
  final String subAccountLabel;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
      child: Row(
        children: [
          CircleAvatar(
            radius: 18,
            backgroundColor: AppColors.surfaceElevated,
            child: const Icon(Icons.person, color: AppColors.textMuted, size: 20),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Text(
              subAccountLabel,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: AppTypography.tabular(
                fontSize: 15,
                fontWeight: FontWeight.w600,
                color: AppColors.textWhite,
              ),
            ),
          ),
          IconButton(
            tooltip: 'Tìm kiếm mã hợp đồng',
            icon: const Icon(Icons.search, color: AppColors.textBody),
            onPressed: () => _comingSoon(context, 'Tìm kiếm mã hợp đồng'),
          ),
          const SizedBox(width: 4),
          IconButton(
            tooltip: 'Thông báo',
            icon: Badge(
              label: const Text('3'),
              backgroundColor: AppColors.primaryYellow,
              textColor: AppColors.textOnPrimary,
              child: const Icon(Icons.notifications_none, color: AppColors.textBody),
            ),
            onPressed: () => _comingSoon(context, 'Thông báo'),
          ),
        ],
      ),
    );
  }

  void _comingSoon(BuildContext context, String message) {
    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(SnackBar(content: Text('$message — sẽ có trong bản sau')));
  }
}