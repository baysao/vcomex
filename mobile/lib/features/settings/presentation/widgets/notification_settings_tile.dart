import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/notifications/push_notification_service.dart';
import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';

/// Cài đặt thông báo từng loại (HDSD 2.4.6): 3 switch (Khớp lệnh / Giao dịch
/// tiền / Ký quỹ) → subscribe/unsubscribe topic FCM (retry ≤ 3), persist.
///
/// Hiển thị vòng xoay khi đang đồng bộ + lỗi inline khi retry cạn (ở mức 3).
class NotificationSettingsTile extends ConsumerWidget {
  const NotificationSettingsTile({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final prefs = ref.watch(notificationPrefsProvider);
    final errorMessage = prefs.errorMessage;
    return Column(
      children: <Widget>[
        for (final topic in NotificationTopic.values)
          _TopicSwitchRow(
            topic: topic,
            enabled: prefs.enabledFor(topic),
            syncing: prefs.syncingTopic == topic,
            onChanged: (value) =>
                ref.read(notificationPrefsProvider.notifier).toggle(topic, value),
          ),
        if (errorMessage != null)
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 12),
            child: Row(
              children: <Widget>[
                const Icon(Icons.error_outline,
                    size: 16, color: AppColors.tradingDown),
                const SizedBox(width: 6),
                Expanded(
                  child: Text(
                    errorMessage,
                    style: AppTypography.tabular(
                      fontSize: 12,
                      color: AppColors.tradingDown,
                    ),
                  ),
                ),
                TextButton(
                  onPressed: () =>
                      ref.read(notificationPrefsProvider.notifier).clearError(),
                  child: const Text('Đóng'),
                ),
              ],
            ),
          ),
      ],
    );
  }
}

class _TopicSwitchRow extends StatelessWidget {
  const _TopicSwitchRow({
    required this.topic,
    required this.enabled,
    required this.syncing,
    required this.onChanged,
  });

  final NotificationTopic topic;
  final bool enabled;
  final bool syncing;
  final ValueChanged<bool> onChanged;

  @override
  Widget build(BuildContext context) {
    final IconData icon = switch (topic) {
      NotificationTopic.orderFill => Icons.swap_vert,
      NotificationTopic.cash => Icons.account_balance_wallet_outlined,
      NotificationTopic.margin => Icons.trending_up,
    };
    return SwitchListTile(
      value: enabled,
      onChanged: syncing ? null : onChanged,
      title: Text(topic.label, style: AppTypography.tabular(color: AppColors.textBody)),
      secondary: SizedBox(
        width: 22,
        height: 22,
        child: syncing
            ? const CircularProgressIndicator(strokeWidth: 2)
            : Icon(icon, color: AppColors.textMuted, size: 20),
      ),
    );
  }
}