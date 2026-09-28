import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../core/security/privacy_guard_widget.dart';
import '../core/theme/app_theme.dart';
import '../features/settings/providers/settings_provider.dart';
import 'routes/app_router.dart';

/// Biến thể "sáng" cơ bản — chỉ đổi brightness (light theme hoàn chỉnh để lại
/// UNIFY: không vẽ lại palette, chỉ dùng copyWith trên theme tối hiện có).
final ThemeData _lightTheme = AppTheme.darkTheme.copyWith(
  brightness: Brightness.light,
  colorScheme: AppTheme.darkTheme.colorScheme.copyWith(brightness: Brightness.light),
);

/// Functional root widget của FCom Mobile.
class FcomApp extends ConsumerWidget {
  const FcomApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    // Cài đặt cá nhân từ Menu (HDSD 2.4.6): themeMode mặc định tối.
    final settings = ref.watch(settingsProvider);
    final useLight = settings.themeMode == ThemeMode.light;
    return MaterialApp.router(
      title: 'SACT Mobile',
      debugShowCheckedModeBanner: false,
      theme: useLight ? _lightTheme : AppTheme.darkTheme,
      darkTheme: AppTheme.darkTheme,
      themeMode: settings.themeMode,
      routerConfig: ref.watch(routerProvider),
      // Privacy Guard bọc toàn bộ Navigator — che nội dung nhạy cảm
      // khi ứng dụng vào background (App Switcher).
      builder: (context, child) =>
          PrivacyGuard(child: child ?? const SizedBox.shrink()),
    );
  }
}