import 'package:flutter/material.dart';

/// Binance Pro Dark palette — 100% aligned with binance-DESIGN.md (EPC-15).
///
/// Source of truth: `binance-DESIGN.md` (repository root) and
/// `.paul/phases/08-mobile-app-native/08-CONTEXT.md`.
abstract final class AppColors {
  // ── Canvas & Surface ──
  static const Color canvasDark = Color(0xFF0B0E11); // App background
  static const Color surfaceCard = Color(0xFF1E2329); // Card / widget background
  static const Color surfaceElevated = Color(0xFF2B3139); // Dropdown / modal / selected item
  static const Color hairline = Color(0xFF2B3139); // 1px separator
  static const Color borderStrong = Color(0xFF474D57);

  // ── Brand & Actions ──
  static const Color primaryYellow = Color(0xFFFCD535); // Primary CTA (Buy / Confirm)
  static const Color primaryYellowActive = Color(0xFFF0B90B);
  static const Color textOnPrimary = Color(0xFF181A20);

  // ── Trading Semantics ──
  static const Color tradingUp = Color(0xFF0ECB81); // Up / Buy / Long
  static const Color tradingUpBg = Color(0x1F0ECB81);
  static const Color tradingDown = Color(0xFFF6465D); // Down / Sell / Short
  static const Color tradingDownBg = Color(0x1FF6465D);
  static const Color tradingRef = Color(0xFFFCD535); // Reference price
  static const Color accentTurquoise = Color(0xFF2DBDB6); // Conditional order accent (STP/STL)

  // ── Text & Neutral ──
  static const Color textWhite = Color(0xFFFFFFFF);
  static const Color textBody = Color(0xFFEAECEF);
  static const Color textMuted = Color(0xFF707A8A);
}