import 'package:flutter/material.dart';

import '../theme/app_colors.dart';

/// Bảo vệ quyền riêng tư: phủ toàn màn hình (canvas + logo FCom) khi
/// ứng dụng chuyển sang `inactive`/`paused`/`hidden` — che số dư tài khoản
/// trong App Switcher / khi vào background.
///
/// Child vẫn giữ nguyên state — chỉ che UI, không reset màn hình.
class PrivacyGuard extends StatefulWidget {
  const PrivacyGuard({super.key, required this.child});

  final Widget child;

  @override
  State<PrivacyGuard> createState() => _PrivacyGuardState();
}

class _PrivacyGuardState extends State<PrivacyGuard>
    with WidgetsBindingObserver {
  bool _hidden = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    final hidden = state == AppLifecycleState.inactive ||
        state == AppLifecycleState.paused ||
        state == AppLifecycleState.hidden;
    if (hidden != _hidden && mounted) {
      setState(() => _hidden = hidden);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Stack(
      fit: StackFit.expand,
      children: <Widget>[
        widget.child,
        if (_hidden) const _PrivacyOverlay(),
      ],
    );
  }
}

class _PrivacyOverlay extends StatelessWidget {
  const _PrivacyOverlay();

  @override
  Widget build(BuildContext context) {
    return IgnorePointer(
      child: Container(
        color: AppColors.canvasDark,
        child: Center(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: const <Widget>[
              Icon(Icons.trending_up, size: 48, color: AppColors.primaryYellow),
              SizedBox(height: 12),
              Text(
                'FCom Mobile',
                style: TextStyle(
                  color: AppColors.textMuted,
                  fontSize: 14,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}