import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:local_auth/local_auth.dart';

import '../../../../core/theme/app_colors.dart';
import '../../providers/auth_provider.dart';

/// Nút đăng nhập bằng sinh trắc học — icon theo platform
/// (FaceID iOS / vân tay Android), ẩn hoàn toàn khi thiết bị không hỗ trợ.
class BiometricButton extends ConsumerStatefulWidget {
  const BiometricButton({super.key});

  @override
  ConsumerState<BiometricButton> createState() => _BiometricButtonState();
}

class _BiometricButtonState extends ConsumerState<BiometricButton> {
  bool _canUseBiometrics = false;
  IconData _icon = Icons.fingerprint;
  bool _loading = false;

  @override
  void initState() {
    super.initState();
    _initBiometrics();
  }

  Future<void> _initBiometrics() async {
    final service = ref.read(biometricServiceProvider);
    var can = false;
    var icon = Icons.fingerprint;
    try {
      can = await service.canAuthenticate();
      if (can) {
        final types = await service.availableBiometrics();
        if (types.contains(BiometricType.face)) {
          icon = Icons.face;
        }
      }
    } catch (_) {
      can = false;
    }
    if (!mounted) return;
    setState(() {
      _canUseBiometrics = can;
      _icon = icon;
    });
  }

  Future<void> _onTap() async {
    setState(() => _loading = true);
    await ref.read(authProvider.notifier).authenticateWithBiometrics();
    if (!mounted) return;
    setState(() => _loading = false);
  }

  @override
  Widget build(BuildContext context) {
    if (!_canUseBiometrics) return const SizedBox.shrink();
    return Center(
      child: Container(
        width: 56,
        height: 56,
        decoration: const BoxDecoration(
          color: AppColors.surfaceElevated,
          shape: BoxShape.circle,
        ),
        child: _loading
            ? const Padding(
                padding: EdgeInsets.all(16),
                child: CircularProgressIndicator(
                  strokeWidth: 2.5,
                  color: AppColors.primaryYellow,
                ),
              )
            : IconButton(
                padding: EdgeInsets.zero,
                onPressed: _onTap,
                icon: Icon(_icon, color: AppColors.primaryYellow, size: 26),
                tooltip: 'Đăng nhập bằng sinh trắc học',
              ),
      ),
    );
  }
}