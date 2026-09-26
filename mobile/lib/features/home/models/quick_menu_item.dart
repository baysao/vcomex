import 'package:flutter/material.dart';

/// Một chức năng trong Quick Menu — nguồn pool 7 chức năng (HDSD 2.1.2).
class QuickMenuItem {
  const QuickMenuItem({
    required this.id,
    required this.label,
    required this.icon,
  });

  /// Mã định danh — cũng là key lưu trong `shared_preferences` (AC-2).
  final String id;

  /// Nhãn hiển thị tiếng Việt (HDSD 2.1.2).
  final String label;

  /// Icon Material theo chuẩn Binance Dark (EPC-15).
  final IconData icon;
}

/// Catalog cố định đúng 7 chức năng Quick Menu (HDSD 2.1.2).
///
/// Order trong `pool` phản ánh thứ tự hiển thị khi tùy chỉnh; riêng lựa
/// chọn của người dùng được cá nhân hóa và lưu trong `shared_preferences`
/// (xem [quick_menu_provider]).
abstract final class QuickMenuCatalog {
  static const QuickMenuItem datLenh = QuickMenuItem(
    id: 'dat_lenh',
    label: 'Đặt lệnh',
    icon: Icons.add_chart,
  );
  static const QuickMenuItem bangGia = QuickMenuItem(
    id: 'bang_gia',
    label: 'Bảng giá',
    icon: Icons.show_chart,
  );
  static const QuickMenuItem napTien = QuickMenuItem(
    id: 'nap_tien',
    label: 'Nộp tiền',
    icon: Icons.south_west,
  );
  static const QuickMenuItem rutTien = QuickMenuItem(
    id: 'rut_tien',
    label: 'Rút tiền',
    icon: Icons.north_east,
  );
  static const QuickMenuItem viThe = QuickMenuItem(
    id: 'vi_the',
    label: 'Vị thế',
    icon: Icons.assessment,
  );
  static const QuickMenuItem chuyenTienMxv = QuickMenuItem(
    id: 'chuyen_tien_mxv',
    label: 'Chuyển tiền MXV',
    icon: Icons.swap_horiz,
  );
  static const QuickMenuItem caiDat = QuickMenuItem(
    id: 'cai_dat',
    label: 'Cài đặt',
    icon: Icons.settings,
  );

  /// Toàn bộ 7 chức năng trong pool (HDSD 2.1.2).
  static const List<QuickMenuItem> pool = <QuickMenuItem>[
    datLenh,
    bangGia,
    napTien,
    rutTien,
    viThe,
    chuyenTienMxv,
    caiDat,
  ];

  /// 4 chức năng mặc định ở lần mở đầu (HDSD 2.1.2).
  static const List<QuickMenuItem> defaultSelected = <QuickMenuItem>[
    datLenh,
    bangGia,
    napTien,
    viThe,
  ];

  /// Tra cứu theo `id` — trả về null nếu id không thuộc pool.
  static QuickMenuItem? byId(String id) {
    for (final item in pool) {
      if (item.id == id) return item;
    }
    return null;
  }
}