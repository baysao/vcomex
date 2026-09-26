import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// Ngôn ngữ hiển thị (HDSD 2.4.6). Mặc định Tiếng Việt; persist `app.language`.
///
/// i18n toàn phần (flutter_localizations + dịch toàn bộ màn hình) thuộc UNIFY —
/// selector này lưu lựa chọn để backend/UI dùng sau.
enum AppLanguage {
  vi('Tiếng Việt'),
  en('English');

  const AppLanguage(this.label);

  final String label;

  String get storageValue => name;

  static AppLanguage fromStorage(String? value) => AppLanguage.values.firstWhere(
        (l) => l.name == value,
        orElse: () => AppLanguage.vi,
      );
}

/// Cài đặt cá nhân trong Menu `/menu` (HDSD 2.4.6 / 2.5).
class AppSettingsState {
  const AppSettingsState({
    this.language = AppLanguage.vi,
    this.themeMode = ThemeMode.dark,
    this.biometricEnabled = false,
  });

  final AppLanguage language;

  /// Mặc định Tối (design system Binance Dark 08-01); light chỉ đổi brightness
  /// cơ bản — palette hoàn chỉnh để lại UNIFY.
  final ThemeMode themeMode;

  /// Ưu tiên quick-login sinh trắc học (08-02).
  final bool biometricEnabled;

  AppSettingsState copyWith({
    AppLanguage? language,
    ThemeMode? themeMode,
    bool? biometricEnabled,
  }) {
    return AppSettingsState(
      language: language ?? this.language,
      themeMode: themeMode ?? this.themeMode,
      biometricEnabled: biometricEnabled ?? this.biometricEnabled,
    );
  }
}

final settingsProvider =
    StateNotifierProvider<SettingsNotifier, AppSettingsState>((ref) {
  return SettingsNotifier();
});

class SettingsNotifier extends StateNotifier<AppSettingsState> {
  SettingsNotifier() : super(const AppSettingsState()) {
    restore();
  }

  static const String languageKey = 'app.language';
  static const String themeKey = 'app.theme';
  static const String biometricKey = 'app.biometric';

  /// Đọc lựa chọn đã lưu; thiếu/hỏng → giữ mặc định.
  Future<void> restore() async {
    final prefs = await SharedPreferences.getInstance();
    final language = AppLanguage.fromStorage(prefs.getString(languageKey));
    final themeMode =
        prefs.getString(themeKey) == 'light' ? ThemeMode.light : ThemeMode.dark;
    final biometricEnabled = prefs.getBool(biometricKey) ?? false;
    if (!mounted) return;
    state = AppSettingsState(
      language: language,
      themeMode: themeMode,
      biometricEnabled: biometricEnabled,
    );
  }

  Future<void> setLanguage(AppLanguage language) async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(languageKey, language.storageValue);
    if (!mounted) return;
    state = state.copyWith(language: language);
  }

  Future<void> setThemeMode(ThemeMode mode) async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(themeKey, mode == ThemeMode.light ? 'light' : 'dark');
    if (!mounted) return;
    state = state.copyWith(themeMode: mode);
  }

  Future<void> setBiometricEnabled(bool value) async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.setBool(biometricKey, value);
    if (!mounted) return;
    state = state.copyWith(biometricEnabled: value);
  }
}