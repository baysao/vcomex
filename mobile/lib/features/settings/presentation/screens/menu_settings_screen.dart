import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../../auth/domain/biometric_service.dart';
import '../../../auth/presentation/screens/pin_verification_screen.dart';
import '../../../auth/presentation/widgets/pin_pad_widget.dart';
import '../../../auth/providers/auth_provider.dart';
import '../../providers/settings_provider.dart';
import '../widgets/notification_settings_tile.dart';

/// Màn hình Menu `/menu` (HDSD 2.4.6 / 2.5), thay placeholder:
///
/// 1. Header tài khoản (sub-account TVKD — profile đầy đủ để lại UNIFY).
/// 2. Cài đặt bảo mật: Đổi mã PIN (xác minh PIN cũ → đặt PIN mới) + Sinh trắc học
///    (toggle qua 08-02, chỉ bật khi thiết bị hỗ trợ + xác thực thành công).
/// 3. Ngôn ngữ VI/EN (persist `app.language`).
/// 4. Cài đặt thông báo: 3 topic push (HDSD 2.4.6).
/// 5. Chế độ nền Sáng/Tối (persist `app.theme` — chỉ đổi brightness cơ bản).
/// 6. Đăng xuất: xác nhận → xoá session an toàn → Auth Guard về `/login`.
class MenuSettingsScreen extends ConsumerStatefulWidget {
  const MenuSettingsScreen({super.key});

  @override
  ConsumerState<MenuSettingsScreen> createState() => _MenuSettingsScreenState();
}

class _MenuSettingsScreenState extends ConsumerState<MenuSettingsScreen> {
  bool _biometricSupported = false;
  bool _pinExists = true;
  bool _changePinOpen = false;

  @override
  void initState() {
    super.initState();
    _checkBiometricSupport();
    _checkPinExists();
  }

  Future<void> _checkBiometricSupport() async {
    final supported = await ref.read(biometricServiceProvider).canAuthenticate();
    if (!mounted) return;
    setState(() => _biometricSupported = supported);
  }

  Future<void> _checkPinExists() async {
    final exists = await ref.read(pinServiceProvider).hasPin();
    if (!mounted) return;
    setState(() => _pinExists = exists);
  }

  /// HDSD 2.4.6: xác minh PIN hiện tại (nếu có) → bottom sheet đặt PIN mới
  /// (nhập 2 lần khớp nhau) → setPin qua PinService (SHA-256 salt — Rule #6).
  Future<void> _changePin() async {
    if (_changePinOpen) return;
    _changePinOpen = true;
    try {
      if (_pinExists) {
        final verified = await Navigator.of(context).push<bool>(
          MaterialPageRoute<bool>(
            builder: (_) => const PinVerificationScreen(title: 'Xác nhận mã PIN'),
          ),
        );
        if (verified != true || !mounted) return;
      }
      if (!mounted) return;
      final saved = await showModalBottomSheet<bool>(
        context: context,
        backgroundColor: AppColors.surfaceCard,
        isScrollControlled: true,
        builder: (_) => const _ChangePinSheet(),
      );
      if (saved == true && mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('Đã đổi mã PIN thành công')),
        );
      }
    } finally {
      _changePinOpen = false;
    }
  }

  Future<void> _onBiometricChanged(bool value) async {
    if (value) {
      if (!_biometricSupported) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('Thiết bị không hỗ trợ sinh trắc học')),
        );
        return;
      }
      final result = await ref.read(biometricServiceProvider).authenticate();
      if (!mounted) return;
      if (!result.isSuccess) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('Xác thực sinh trắc học không thành công')),
        );
        return;
      }
    }
    await ref.read(settingsProvider.notifier).setBiometricEnabled(value);
  }

  Future<void> _confirmLogout() async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        backgroundColor: AppColors.surfaceCard,
        title: const Text('Đăng xuất?'),
        content: const Text(
            'Phiên đăng nhập sẽ được xoá an toàn. Bạn cần đăng nhập lại để tiếp tục giao dịch.'),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: const Text('Đóng'),
          ),
          FilledButton(
            style:
                FilledButton.styleFrom(backgroundColor: AppColors.primaryYellow),
            onPressed: () => Navigator.of(context).pop(true),
            child: const Text('Đăng xuất',
                style: TextStyle(color: AppColors.textOnPrimary)),
          ),
        ],
      ),
    );
    if (confirmed == true) {
      await ref.read(authProvider.notifier).logout();
    }
  }

  @override
  Widget build(BuildContext context) {
    final settings = ref.watch(settingsProvider);
    return Scaffold(
      backgroundColor: AppColors.canvasDark,
      appBar: AppBar(title: const Text('Menu')),
      body: ListView(
        children: <Widget>[
          const _AccountHeader(),
          const _SectionTitle('Cài đặt bảo mật'),
          ListTile(
            leading: const Icon(Icons.lock_outline, color: AppColors.textMuted),
            title: const Text('Đổi mã PIN'),
            subtitle: const Text('Bảo vệ thao tác giao dịch bằng mã PIN 6 số'),
            trailing: const Icon(Icons.chevron_right, color: AppColors.textMuted),
            onTap: _changePin,
          ),
          SwitchListTile(
            secondary: const Icon(Icons.fingerprint, color: AppColors.textMuted),
            title: const Text('Sinh trắc học'),
            subtitle: const Text('Đăng nhập nhanh bằng vân tay / FaceID'),
            value: settings.biometricEnabled,
            onChanged: _biometricSupported ? _onBiometricChanged : null,
          ),
          const _SectionTitle('Ngôn ngữ'),
          const _LanguageSelector(),
          const _SectionTitle('Cài đặt thông báo'),
          const NotificationSettingsTile(),
          const _SectionTitle('Chế độ nền'),
          SwitchListTile(
            secondary:
                const Icon(Icons.brightness_medium, color: AppColors.textMuted),
            title: const Text('Chế độ sáng'),
            subtitle: const Text('Tạm thời chỉ đổi độ sáng nền (sáng/tối)'),
            value: settings.themeMode == ThemeMode.light,
            onChanged: (value) => ref
                .read(settingsProvider.notifier)
                .setThemeMode(value ? ThemeMode.light : ThemeMode.dark),
          ),
          const _SectionTitle('Tài khoản'),
          ListTile(
            leading: const Icon(Icons.logout, color: AppColors.tradingDown),
            title: Text('Đăng xuất',
                style: AppTypography.tabular(color: AppColors.tradingDown)),
            onTap: _confirmLogout,
          ),
        ],
      ),
    );
  }
}

/// Header tài khoản TVKD — sub-account khớp seed/cash 08-07
/// (`045C001234.01`); profile tên người dùng từ backend để lại UNIFY.
class _AccountHeader extends StatelessWidget {
  const _AccountHeader();

  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.fromLTRB(16, 16, 16, 8),
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: AppColors.surfaceCard,
        borderRadius: BorderRadius.circular(12),
      ),
      child: Row(
        children: <Widget>[
          Container(
            width: 44,
            height: 44,
            decoration: BoxDecoration(
              color: AppColors.surfaceElevated,
              shape: BoxShape.circle,
            ),
            child: const Icon(Icons.person_outline, color: AppColors.textBody),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text('Tài khoản TVKD',
                    style: AppTypography.tabular(color: AppColors.textMuted)),
                const SizedBox(height: 2),
                Text('045C001234.01',
                    style: AppTypography.tabular(
                      fontSize: 18,
                      fontWeight: FontWeight.w600,
                      color: AppColors.textBody,
                    )),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _SectionTitle extends StatelessWidget {
  const _SectionTitle(this.title);

  final String title;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 20, 16, 6),
      child: Text(title,
          style: AppTypography.tabular(
            fontSize: 13,
            fontWeight: FontWeight.w600,
            color: AppColors.primaryYellow,
          )),
    );
  }
}

/// Ngôn ngữ VI/EN — persist `app.language` (i18n toàn phần để lại UNIFY).
class _LanguageSelector extends ConsumerWidget {
  const _LanguageSelector();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final language = ref.watch(settingsProvider).language;
    final notifier = ref.read(settingsProvider.notifier);
    return Column(
      children: <Widget>[
        for (final candidate in AppLanguage.values)
          ListTile(
            dense: true,
            leading: Icon(
              candidate == language
                  ? Icons.radio_button_checked
                  : Icons.radio_button_unchecked,
              color: candidate == language
                  ? AppColors.primaryYellow
                  : AppColors.textMuted,
            ),
            title: Text(candidate.label,
                style: AppTypography.tabular(color: AppColors.textBody)),
            onTap: () => notifier.setLanguage(candidate),
          ),
      ],
    );
  }
}

/// Bottom sheet đặt mã PIN mới: nhập 2 lần khớp nhau → PinService.setPin.
///
/// PIN chỉ hiển thị dạng chấm (PinPadWidget); không lưu/log plaintext (Rule #6).
class _ChangePinSheet extends ConsumerStatefulWidget {
  const _ChangePinSheet();

  @override
  ConsumerState<_ChangePinSheet> createState() => _ChangePinSheetState();
}

class _ChangePinSheetState extends ConsumerState<_ChangePinSheet> {
  final GlobalKey<PinPadWidgetState> _padKey = GlobalKey<PinPadWidgetState>();
  bool _confirming = false;
  String? _firstPin;
  String? _error;
  bool _saving = false;

  Future<void> _onPinCompleted(String pin) async {
    if (!_confirming) {
      setState(() {
        _firstPin = pin;
        _confirming = true;
        _error = null;
      });
      // Xóa pad để bước "nhập lại" bắt đầu từ 6 chấm trống.
      _padKey.currentState?.clear();
      return;
    }
    if (pin != _firstPin) {
      setState(() {
        _confirming = false;
        _firstPin = null;
        _error = 'Mã PIN nhập lại không khớp. Vui lòng thử lại.';
      });
      _padKey.currentState?.clear();
      return;
    }
    setState(() => _saving = true);
    await ref.read(pinServiceProvider).setPin(pin);
    if (!mounted) return;
    Navigator.of(context).pop(true);
  }

  @override
  Widget build(BuildContext context) {
    return SafeArea(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(24, 24, 24, 16),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            Text(
              _error ?? (_confirming ? 'Nhập lại mã PIN mới' : 'Nhập mã PIN mới'),
              style: AppTypography.tabular(
                fontSize: 16,
                fontWeight: FontWeight.w600,
                color:
                    _error != null ? AppColors.tradingDown : AppColors.textBody,
              ),
            ),
            if (_error != null) const SizedBox(height: 4),
            if (_error != null)
              Text('Mã PIN gồm 6 chữ số — không lộ trong quá trình nhập',
                  style: AppTypography.tabular(
                    fontSize: 12,
                    color: AppColors.textMuted,
                  )),
            const SizedBox(height: 16),
            PinPadWidget(
              key: _padKey,
              onCompleted: _saving ? (_) {} : _onPinCompleted,
            ),
          ],
        ),
      ),
    );
  }
}