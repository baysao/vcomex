import 'package:decimal/decimal.dart';

/// Báo cáo khớp lệnh từ phía sàn (execution report).
class ExecutionReport {
  const ExecutionReport({
    required this.orderId,
    required this.symbol,
    required this.execType,
    required this.price,
    required this.quantity,
    required this.status,
    required this.transactTime,
  });

  /// Mã lệnh do hệ thống sinh ra.
  final String orderId;

  /// Mã hợp đồng.
  final String symbol;

  /// Kiểu khớp: NEW | PARTIALLY_FILLED | FILLED | CANCELED | REPLACED | REJECTED.
  final String execType;

  /// Giá khớp.
  final Decimal price;

  /// Khối lượng khớp lũy kế.
  final Decimal quantity;

  /// Trạng thái lệnh.
  final String status;

  /// Thời điểm giao dịch (ISO-8601).
  final String transactTime;

  factory ExecutionReport.fromJson(Map<String, dynamic> json) {
    return ExecutionReport(
      orderId: json['orderId'] as String,
      symbol: json['symbol'] as String,
      execType: json['execType'] as String,
      price: _toDecimal(json['price']),
      quantity: _toDecimal(json['quantity']),
      status: json['status'] as String,
      transactTime: json['transactTime'] as String,
    );
  }

  Map<String, dynamic> toJson() {
    return <String, dynamic>{
      'orderId': orderId,
      'symbol': symbol,
      'execType': execType,
      'price': price.toString(),
      'quantity': quantity.toString(),
      'status': status,
      'transactTime': transactTime,
    };
  }

  static Decimal _toDecimal(dynamic value) {
    if (value is Decimal) return value;
    return Decimal.parse(value.toString());
  }
}