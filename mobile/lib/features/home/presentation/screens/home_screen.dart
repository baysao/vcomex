import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';

import '../../../../core/models/account_summary.dart';
import '../../../../core/theme/app_colors.dart';
import '../widgets/home_top_bar.dart';
import '../widgets/market_overview_slider.dart';
import '../widgets/net_asset_card.dart';
import '../widgets/news_feed_widget.dart';
import '../widgets/quick_menu_widget.dart';

/// Trang chủ Dashboard (HDSD 2.1) — bố cục dọc 5 khu vực trên nền Binance Dark:
/// Top Bar → Thẻ NAV → Quick Menu → Slider Thị trường → Tin tức.
class HomeScreen extends StatelessWidget {
  const HomeScreen({super.key});

  /// Số liệu tài sản scaffold (Decimal) — kết nối API thật thuộc plan sau
  /// (boundaries 08-03); khớp các test home_test.dart.
  static final AccountSummary _seedSummary = AccountSummary(
    usableBalance: Decimal.parse('98500000'),
    netAssetValue: Decimal.parse('150000000'),
    marginRatio: Decimal.parse('112'),
  );

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: AppColors.canvasDark,
      body: SafeArea(
        child: ListView(
          padding: const EdgeInsets.symmetric(vertical: 8),
          children: <Widget>[
            const HomeTopBar(),
            const SizedBox(height: 8),
            NetAssetCard(summary: _seedSummary),
            const QuickMenuWidget(),
            const MarketOverviewSlider(),
            const NewsFeedWidget(),
            const SizedBox(height: 16),
          ],
        ),
      ),
    );
  }
}