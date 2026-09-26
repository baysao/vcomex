import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../widgets/contract_detail_sheet.dart';
import '../widgets/watchlist_manager_sheet.dart';
import '../widgets/watchlist_tab_bar.dart';
import '../widgets/watchlist_ticker_table.dart';

/// Bảng giá thời gian thực (HDSD Mục 2.2).
///
/// Cấu trúc: Tab bar danh mục → bảng giá realtime (blink 300ms) + nút quản lý.
/// Realtime stream qua `watchlistStreamProvider` (WebSocket — seam override
/// trong test).
class WatchlistScreen extends ConsumerWidget {
  const WatchlistScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    return Scaffold(
      backgroundColor: AppColors.canvasDark,
      appBar: AppBar(
        backgroundColor: AppColors.canvasDark,
        elevation: 0,
        title: Text(
          'Bảng giá',
          style: AppTypography.tabular(
            fontSize: 16,
            fontWeight: FontWeight.w700,
            color: AppColors.textWhite,
          ),
        ),
        actions: <Widget>[
          IconButton(
            icon: const Icon(Icons.tune, color: AppColors.textBody),
            tooltip: 'Quản lý danh mục',
            onPressed: () => WatchlistManagerSheet.show(context),
          ),
        ],
      ),
      body: Column(
        children: <Widget>[
          WatchlistTabBar(
            onAddCategory: () => WatchlistManagerSheet.show(context),
          ),
          Expanded(
            child: WatchlistTickerTable(
              onTapSymbol: (symbol) => ContractDetailSheet.show(context, symbol),
            ),
          ),
        ],
      ),
    );
  }
}