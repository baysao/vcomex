import 'package:flutter/material.dart';

import 'app_colors.dart';
import 'app_typography.dart';

/// Binance Dark application theme — single source of truth for theming.
///
/// Uses `ThemeData.dark()` semantics on the Binance canvas, with the
/// iconic yellow `primaryYellow` for primary actions and standard trading
/// semantics (up `tradingUp` / down `tradingDown`).
abstract final class AppTheme {
  static ThemeData get darkTheme {
    const scheme = ColorScheme.dark(
      primary: AppColors.primaryYellow,
      onPrimary: AppColors.textOnPrimary,
      secondary: AppColors.accentTurquoise,
      onSecondary: AppColors.canvasDark,
      surface: AppColors.surfaceCard,
      onSurface: AppColors.textBody,
      error: AppColors.tradingDown,
      onError: AppColors.textWhite,
    );

    return ThemeData(
      useMaterial3: true,
      brightness: Brightness.dark,
      colorScheme: scheme,
      scaffoldBackgroundColor: AppColors.canvasDark,
      textTheme: AppTypography.darkTextTheme(),
      appBarTheme: const AppBarTheme(
        backgroundColor: AppColors.surfaceCard,
        elevation: 0,
        centerTitle: false,
        titleTextStyle: TextStyle(
          color: AppColors.textBody,
          fontSize: 18,
          fontWeight: FontWeight.w600,
        ),
        iconTheme: IconThemeData(color: AppColors.textBody),
      ),
      bottomNavigationBarTheme: const BottomNavigationBarThemeData(
        backgroundColor: AppColors.surfaceCard,
        selectedItemColor: AppColors.primaryYellow,
        unselectedItemColor: AppColors.textMuted,
        type: BottomNavigationBarType.fixed,
        selectedLabelStyle: TextStyle(
          fontSize: 11,
          fontWeight: FontWeight.w600,
          fontFeatures: [FontFeature.tabularFigures()],
        ),
        unselectedLabelStyle: TextStyle(
          fontSize: 11,
          fontFeatures: [FontFeature.tabularFigures()],
        ),
      ),
      dividerColor: AppColors.hairline,
      cardColor: AppColors.surfaceCard,
      splashColor: AppColors.primaryYellowActive.withValues(alpha: 0.08),
      highlightColor: AppColors.primaryYellowActive.withValues(alpha: 0.06),
    );
  }
}