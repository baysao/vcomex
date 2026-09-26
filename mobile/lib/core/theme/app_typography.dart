import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

import 'app_colors.dart';

/// Financial typography for FCom Mobile.
///
/// Every numeric text uses `FontFeature.tabularFigures()` (equivalent of
/// `font-variant-numeric: tabular-nums`) so balances, prices and quantities
/// do not jitter or shift layout as digits stream in.
///
/// Font: JetBrains Mono (fallback Roboto Mono / monospace), loaded via
/// google_fonts at runtime; stops rendering jitter in live tickers.
abstract final class AppTypography {
  /// Base financial-number style with tabular figures enabled.
  static TextStyle tabular({
    double fontSize = 14,
    FontWeight fontWeight = FontWeight.w500,
    Color color = AppColors.textBody,
  }) {
    return GoogleFonts.jetBrainsMono(
      fontSize: fontSize,
      fontWeight: fontWeight,
      color: color,
      fontFeatures: const [FontFeature.tabularFigures()],
    );
  }

  /// Complete dark text theme for the application.
  static TextTheme darkTextTheme() {
    return TextTheme(
      displaySmall: tabular(fontSize: 32, fontWeight: FontWeight.w700, color: AppColors.textWhite),
      headlineMedium: tabular(fontSize: 24, fontWeight: FontWeight.w700, color: AppColors.textWhite),
      titleLarge: tabular(fontSize: 18, fontWeight: FontWeight.w600, color: AppColors.textBody),
      titleMedium: tabular(fontSize: 16, fontWeight: FontWeight.w600, color: AppColors.textBody),
      bodyLarge: tabular(fontSize: 16, fontWeight: FontWeight.w400, color: AppColors.textBody),
      bodyMedium: tabular(fontSize: 14, fontWeight: FontWeight.w400, color: AppColors.textBody),
      bodySmall: tabular(fontSize: 12, fontWeight: FontWeight.w400, color: AppColors.textMuted),
      labelLarge: tabular(fontSize: 14, fontWeight: FontWeight.w600, color: AppColors.primaryYellow),
      labelMedium: tabular(fontSize: 12, fontWeight: FontWeight.w500, color: AppColors.textMuted),
    );
  }
}