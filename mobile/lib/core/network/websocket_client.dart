import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:decimal/decimal.dart';
import 'package:flutter/foundation.dart';

import '../models/market_depth.dart';
import '../models/market_tick.dart';

/// WebSocket client streaming giá thị trường (ticker) realtime.
///
/// - Gửi `SUBSCRIBE` envelope (API §8.2) cho các kênh `ticker@{symbol}`
///   và `depth@{symbol}` (08-05).
/// - Parse khung push `{stream, data}` (API §8.3.1/§8.3.2) trên background
///   isolate (`compute`) để không lag UI thread 60fps.
/// - `onPriceFlash(isUp)` hook cho hiệu ứng nhấp nháy giá 300ms
///   (lên `tradingUp` / xuống `tradingDown`).
/// - Tự động reconnect sau 3s khi mất kết nối và **gửi lại Subscribe** (TC_MKT_004).
class WebSocketClient {
  WebSocketClient({required this.url});

  /// URL ticker stream (VD: wss://ws-market.fcomtrading.vn/ws/v1).
  final String url;

  final StreamController<MarketTick> _controller =
      StreamController<MarketTick>.broadcast();
  final StreamController<MarketDepth> _depthController =
      StreamController<MarketDepth>.broadcast();
  WebSocket? _socket;
  Decimal? _lastPrice;
  bool _manualClosed = false;

  /// Kênh đã đăng ký — dùng để re-subscribe sau mỗi lần reconnect (TC_MKT_004).
  List<String> _channels = const <String>[];

  /// Stream giá realtime (kênh ticker).
  Stream<MarketTick> get tickerStream => _controller.stream;

  /// Stream sổ lệnh độ sâu realtime (kênh depth@, API §8.3.2).
  Stream<MarketDepth> get depthStream => _depthController.stream;

  /// Hook nhấp nháy giá: `true` = up (tradingUp), `false` = down (tradingDown).
  void Function(bool isUp)? onPriceFlash;

  Future<void> connect() async {
    _manualClosed = false;
    final socket = await WebSocket.connect(url);
    _socket = socket;
    socket.listen(
      (message) => _handleMessage(message),
      onDone: () => _onDisconnected(),
      onError: (Object error) => _onDisconnected(),
    );
    if (_channels.isNotEmpty) {
      await subscribe(_channels);
    }
  }

  /// Gửi `SUBSCRIBE` envelope (API §8.2):
  /// `{"action":"SUBSCRIBE","channels":["ticker@ZCU26", ...]}`.
  Future<void> subscribe(List<String> channels) async {
    _channels = channels;
    final socket = _socket;
    if (socket == null) return;
    socket.add(jsonEncode(subscribePayload(channels)));
  }

  /// Envelope SUBSCRIBE chuẩn API §8.2 — static để unit test không cần socket.
  static Map<String, dynamic> subscribePayload(List<String> channels) {
    return <String, dynamic>{'action': 'SUBSCRIBE', 'channels': channels};
  }

  /// Decode khung push `depth@{symbol}` (API §8.3.2) — static để unit test
  /// KHÔNG cần socket/compute: `{"stream":"depth@ZCU26","data":{...}}`.
  /// Trả `null` nếu không phải tin depth@ hoặc payload không hợp lệ.
  @visibleForTesting
  static MarketDepth? decodeDepthEnvelope(String rawMessage) {
    try {
      final envelope = jsonDecode(rawMessage) as Map<String, dynamic>;
      final streamName = envelope['stream'];
      final data = envelope['data'];
      if (streamName is! String || !streamName.startsWith('depth@')) return null;
      if (data is! Map<String, dynamic>) return null;
      return MarketDepth.fromDepthJson(data);
    } catch (_) {
      return null;
    }
  }

  Future<void> _handleMessage(dynamic rawMessage) async {
    if (rawMessage is! String || rawMessage.isEmpty) return;
    final Map<String, dynamic> envelope;
    try {
      envelope = jsonDecode(rawMessage) as Map<String, dynamic>;
    } catch (_) {
      return; // Tin nhắn không hợp lệ — bỏ qua.
    }
    final streamName = envelope['stream'];
    final data = envelope['data'];
    if (streamName is! String) return;
    if (data is! Map<String, dynamic>) return;

    if (streamName.startsWith('ticker@')) {
      await _handleTicker(data);
    } else if (streamName.startsWith('depth@')) {
      await _handleDepth(data);
    }
  }

  Future<void> _handleTicker(Map<String, dynamic> data) async {
    // Parse trên isolate nền (compute) — giữ UI thread mượt 60fps.
    final tick = await compute(_parseMarketTick, jsonEncode(data));
    final previous = _lastPrice;
    _lastPrice = tick.lastPrice;
    if (onPriceFlash != null && previous != null) {
      final isUp = tick.lastPrice > previous;
      onPriceFlash!(isUp);
    }
    if (!_controller.isClosed) {
      _controller.add(tick);
    }
  }

  Future<void> _handleDepth(Map<String, dynamic> data) async {
    // Parse trên isolate nền (compute) — không lag UI thread.
    final depth = await compute(_parseMarketDepth, jsonEncode(data));
    if (!_depthController.isClosed) {
      _depthController.add(depth);
    }
  }

  Future<void> _onDisconnected() async {
    _socket = null;
    if (_manualClosed || (_controller.isClosed && _depthController.isClosed)) {
      return;
    }
    // Retry sau 3 giây — rồi `connect()` sẽ gửi lại Subscribe (TC_MKT_004).
    await Future<void>.delayed(const Duration(seconds: 3));
    await connect();
  }

  void close() {
    _manualClosed = true;
    _socket?.close();
    _socket = null;
    _controller.close();
    _depthController.close();
  }
}

/// Top-level function (bắt buộc cho `compute` chạy trên isolate nền).
MarketTick _parseMarketTick(String rawData) {
  final json = jsonDecode(rawData) as Map<String, dynamic>;
  return MarketTick.fromTickerJson(json);
}

/// Top-level function (bắt buộc cho `compute`) — parse depth@ (API §8.3.2).
MarketDepth _parseMarketDepth(String rawData) {
  final json = jsonDecode(rawData) as Map<String, dynamic>;
  return MarketDepth.fromDepthJson(json);
}