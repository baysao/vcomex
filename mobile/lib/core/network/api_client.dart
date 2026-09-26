import 'package:dio/dio.dart';

/// Envelope API FCom: `{ status, code, data, error }`.
///
/// - `status`: "SUCCESS" | "ERROR"
/// - `code`: mã lỗi nghiệp vụ khi không thành công
/// - `data`: payload (chỉ khi thành công)
/// - `error`: mô tả lỗi (chỉ khi không thành công)
class ApiEnvelope<T> {
  const ApiEnvelope({
    required this.status,
    required this.code,
    this.data,
    this.error,
  });

  factory ApiEnvelope.fromJson(Map<String, dynamic> json) {
    return ApiEnvelope<T>(
      status: json['status'] as String? ?? '',
      code: json['code'] as String? ?? '',
      data: json['data'] as T?,
      error: json['error'] as String?,
    );
  }

  final String status;
  final String code;
  final T? data;
  final String? error;

  bool get isSuccess => status == 'SUCCESS';
}

/// Ngoại lệ chuẩn khi API trả về envelope lỗi hoặc mạng/thời gian chờ.
class ApiException implements Exception {
  const ApiException(this.code, this.message);

  final String code;
  final String message;

  @override
  String toString() => 'ApiException($code): $message';
}

/// REST client chuẩn envelope FCom.
///
/// - Tự unwrap `{ status, code, data, error }`.
/// - Timeout 5s connect & receive.
/// - Interceptor chèn `Authorization: Bearer <token>` khi có token.
class ApiClient {
  ApiClient({
    Dio? dio,
    String baseUrl = const String.fromEnvironment(
      'API_BASE_URL',
      defaultValue: 'https://api.fcom.vn',
    ),
    String Function()? tokenProvider,
  }) : _tokenProvider = tokenProvider,
       _dio = dio ??
           Dio(
             BaseOptions(
               baseUrl: baseUrl,
               connectTimeout: const Duration(seconds: 5),
               receiveTimeout: const Duration(seconds: 5),
               headers: const <String, dynamic>{'Content-Type': 'application/json'},
             ),
           ) {
    _dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) {
          final token = _tokenProvider?.call();
          if (token != null && token.isNotEmpty) {
            options.headers['Authorization'] = 'Bearer $token';
          }
          handler.next(options);
        },
      ),
    );
  }

  final Dio _dio;
  final String Function()? _tokenProvider;

  /// GET và trả về `data` đã unwrap từ envelope.
  Future<T?> getData<T>(
    String path, {
    Map<String, dynamic>? queryParameters,
    required T Function(dynamic data) decoder,
  }) async {
    final response = await _dio.get<Map<String, dynamic>>(
      path,
      queryParameters: queryParameters,
    );
    return _unwrap(response.data, decoder);
  }

  /// POST và trả về `data` đã unwrap từ envelope.
  Future<T?> postData<T>(
    String path, {
    Object? body,
    required T Function(dynamic data) decoder,
  }) async {
    final response = await _dio.post<Map<String, dynamic>>(path, data: body);
    return _unwrap(response.data, decoder);
  }

  /// PUT và trả về `data` đã unwrap từ envelope.
  ///
  /// Dùng cho `PUT /orders/{order_id}/amend` (API §4.2) — thêm mới để
  /// KHÔNG đổi chữ ký `getData`/`postData` (giữ stub test 08-02→08-04).
  Future<T?> putData<T>(
    String path, {
    Object? body,
    required T Function(dynamic data) decoder,
  }) async {
    final response = await _dio.put<Map<String, dynamic>>(path, data: body);
    return _unwrap(response.data, decoder);
  }

  T? _unwrap<T>(Map<String, dynamic>? body, T Function(dynamic data) decoder) {
    final envelope = ApiEnvelope<dynamic>.fromJson(body ?? <String, dynamic>{});
    if (!envelope.isSuccess) {
      throw ApiException(
        envelope.code.isNotEmpty ? envelope.code : 'UNKNOWN',
        envelope.error ?? 'API request failed with status ${envelope.status}',
      );
    }
    return decoder(envelope.data);
  }
}