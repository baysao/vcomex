import 'package:decimal/decimal.dart';

/// Tổng hợp tài sản tiểu khoản.
class AccountSummary {
  const AccountSummary({
    required this.usableBalance,
    required this.netAssetValue,
    required this.marginRatio,
  });

  /// Số dư khả dụng.
  final Decimal usableBalance;

  /// Tài sản ròng.
  final Decimal netAssetValue;

  /// Tỷ lệ ký quỹ duy trì AF (%).
  final Decimal marginRatio;

  factory AccountSummary.fromJson(Map<String, dynamic> json) {
    return AccountSummary(
      usableBalance: _toDecimal(json['usableBalance']),
      netAssetValue: _toDecimal(json['netAssetValue']),
      marginRatio: _toDecimal(json['marginRatio']),
    );
  }

  Map<String, dynamic> toJson() {
    return <String, dynamic>{
      'usableBalance': usableBalance.toString(),
      'netAssetValue': netAssetValue.toString(),
      'marginRatio': marginRatio.toString(),
    };
  }

  static Decimal _toDecimal(dynamic value) {
    if (value is Decimal) return value;
    return Decimal.parse(value.toString());
  }
}