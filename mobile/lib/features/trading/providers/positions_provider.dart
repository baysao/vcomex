import 'dart:async';

import 'package:decimal/decimal.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/models/market_depth.dart';
import '../../../core/network/api_client.dart';
import '../../auth/providers/auth_provider.dart';
import '../data/position_seed.dart';
import '../models/position_models.dart';
import 'trading_provider.dart' show depthStreamProvider;

/// Trạng thái tab Vị thế mở: danh sách mở + đã đóng (session) + PIN gate.
class PositionsState {
  const PositionsState({
    required this.positions,
    required this.closedPositions,
    required this.pinRequired,
    required this.errorMessage,
    required this.toastMessage,
  });

  /// Vị thế đang mở (REST `/positions/open` + seed fallback).
  final List<OpenPosition> positions;

  /// Vị thế đã đóng trong session (hiển thị sau đóng — HDSD "Vị thế đóng").
  final List<ClosedPosition> closedPositions;

  /// `true` = cần mở PinVerificationScreen trước khi thực hiện thao tác.
  final bool pinRequired;

  /// Lỗi nghiệp vụ/API hiện tại (inline).
  final String? errorMessage;

  /// Toast thành công một lần (đọc xong → `clearToast`).
  final String? toastMessage;

  PositionsState copyWith({
    List<OpenPosition>? positions,
    List<ClosedPosition>? closedPositions,
    bool? pinRequired,
    String? Function()? errorMessage,
    String? Function()? toastMessage,
  }) {
    return PositionsState(
      positions: positions ?? this.positions,
      closedPositions: closedPositions ?? this.closedPositions,
      pinRequired: pinRequired ?? this.pinRequired,
      errorMessage: errorMessage != null ? errorMessage() : this.errorMessage,
      toastMessage: toastMessage != null ? toastMessage() : this.toastMessage,
    );
  }
}

final positionsProvider =
    StateNotifierProvider<PositionsNotifier, PositionsState>((ref) {
  return PositionsNotifier(ref);
});

class PositionsNotifier extends StateNotifier<PositionsState> {
  PositionsNotifier(this._ref)
      : super(const PositionsState(
          positions: <OpenPosition>[],
          closedPositions: <ClosedPosition>[],
          pinRequired: false,
          errorMessage: null,
          toastMessage: null,
        )) {
    // Merge giá realtime từ depth@ 08-05 vào marketPrice (TC_POS_001):
    // LONG thanh lý theo Bid, SHORT theo Ask (giá bảo thủ).
    _ref.listen<AsyncValue<MarketDepth>>(depthStreamProvider, (_, next) {
      final depth = next.valueOrNull;
      if (depth == null) return;
      var changed = false;
      final updated = <OpenPosition>[
        for (final p in state.positions)
          if (p.contractCode == depth.symbol)
            () {
              final tick = p.side == PositionSide.long
                  ? depth.bestBid
                  : depth.bestAsk;
              if (tick == null || tick == p.marketPrice) return p;
              changed = true;
              return p.copyWith(marketPrice: tick);
            }()
          else
            p,
      ];
      if (changed) state = state.copyWith(positions: updated);
    });
    // PIN được xác thực (08-02) → tự tiếp tục thao tác đang chờ.
    _ref.listen<AuthState>(authProvider, (_, next) {
      if (!next.pinVerified) return;
      final pending = _pendingAction;
      _pendingAction = null;
      if (pending != null) {
        state = state.copyWith(pinRequired: false);
        pending();
      }
    });
    // Vị thế mở: REST /positions/open; chưa wire backend → fallback seed.
    unawaited(loadOpenPositions());
  }

  final Ref _ref;

  /// Hành động chờ sau khi PIN được xác thực — KHÔNG lưu PIN (Rule #6).
  Future<void> Function()? _pendingAction;

  ApiClient get _api => _ref.read(apiClientProvider);

  /// Load vị thế mở REST `/positions/open`; chưa wire backend → seed fallback.
  Future<void> loadOpenPositions() async {
    try {
      final data = await _api.getData<dynamic>(
        '/positions/open',
        decoder: (dynamic d) => d,
      );
      final rows = (data as List<dynamic>?)?.cast<Map<String, dynamic>>();
      if (rows == null || rows.isEmpty) {
        throw const ApiException('EMPTY_RESPONSE', 'Không có vị thế mở');
      }
      state = state.copyWith(
        positions: rows.map(OpenPosition.fromPositionJson).toList(),
        errorMessage: () => null,
      );
    } catch (_) {
      // Backend chưa wire — seed vị thế (session, ghi chú UNIFY).
      state = state.copyWith(
        positions: positionSeed,
        errorMessage: () => null,
      );
    }
  }

  void clearError() => state = state.copyWith(errorMessage: () => null);

  void clearToast() => state = state.copyWith(toastMessage: () => null);

  /// Người dùng bỏ màn PIN → hủy hành động chờ, không gửi lệnh.
  void cancelPinGate() {
    _pendingAction = null;
    state = state.copyWith(pinRequired: false);
  }

  OpenPosition? _find(String positionId) {
    for (final p in state.positions) {
      if (p.positionId == positionId) return p;
    }
    return null;
  }

  /// Đóng vị thế toàn phần / một phần (HDSD 2.3.5.3, TC_POS_002/003) —
  /// validate KL → PIN gate → `POST /positions/close`.
  Future<void> closePosition(String positionId, Decimal closeQty) async {
    final position = _find(positionId);
    if (position == null) {
      state = state.copyWith(
        errorMessage: () => 'Không tìm thấy vị thế',
      );
      return;
    }
    if (closeQty < Decimal.one ||
        closeQty != Decimal.fromInt(closeQty.toInt()) ||
        closeQty > position.openQuantity) {
      state = state.copyWith(
        errorMessage: () =>
            'Khối lượng đóng phải từ 1 lô và không vượt khối lượng mở',
      );
      return;
    }
    await _withPinGate(() => _submitClose(position, closeQty));
  }

  /// Đảo chiều vị thế (TC_POS_004, API §10.1) — PIN gate →
  /// `POST /positions/reverse` (server đóng + mở MKT ngược chiều KL ×2).
  Future<void> reversePosition(String positionId) async {
    final position = _find(positionId);
    if (position == null) {
      state = state.copyWith(
        errorMessage: () => 'Không tìm thấy vị thế',
      );
      return;
    }
    await _withPinGate(() => _submitReverse(position));
  }

  /// PIN gate (pattern `_withPinGate` 08-05): chưa `markPinVerified` →
  /// lưu hành động chờ + báo UI mở PinVerificationScreen (08-02).
  Future<void> _withPinGate(Future<void> Function() action) async {
    if (_ref.read(authProvider).pinVerified) {
      await action();
      return;
    }
    _pendingAction = action;
    state = state.copyWith(pinRequired: true);
  }

  Future<void> _submitClose(OpenPosition position, Decimal closeQty) async {
    try {
      final data = await _api.postData<Object?>(
        '/positions/close',
        body: <String, dynamic>{
          'position_id': position.positionId,
          'close_quantity': closeQty.toInt(),
        },
        decoder: (dynamic d) => d,
      );
      if (data == null) {
        throw const ApiException('EMPTY_RESPONSE', 'Phản hồi đóng trống');
      }
      // Realized PnL tính local tại giá thị trường hiện tại (Decimal).
      final closed = ClosedPosition.fromClose(
        position,
        closeQty,
        position.marketPrice,
        DateTime.now(),
      );
      final isFull = closeQty >= position.openQuantity;
      final positions = <OpenPosition>[
        for (final p in state.positions)
          if (p.positionId == position.positionId)
            if (!isFull)
              p.copyWith(
                openQuantity: p.openQuantity - closeQty,
              )
          else
            p.copyWith(openQuantity: Decimal.zero),
      ]..removeWhere((p) => p.openQuantity <= Decimal.zero);
      state = state.copyWith(
        positions: positions,
        closedPositions: <ClosedPosition>[closed, ...state.closedPositions],
        toastMessage: () => 'Đóng vị thế thành công',
        errorMessage: () => null,
      );
    } on ApiException catch (e) {
      state = state.copyWith(errorMessage: () => e.message);
    } catch (_) {
      state = state.copyWith(
        errorMessage: () => 'Không thể đóng vị thế — thử lại',
      );
    }
  }

  Future<void> _submitReverse(OpenPosition position) async {
    try {
      final data = await _api.postData<Map<String, dynamic>>(
        '/positions/reverse',
        // Rule #6: KHÔNG bao giờ gửi/lưu PIN qua wire — xác thực cục bộ 08-02.
        body: <String, dynamic>{'position_id': position.positionId},
        decoder: (dynamic d) => (d as Map<String, dynamic>),
      );
      if (data == null) {
        throw const ApiException('EMPTY_RESPONSE', 'Phản hồi đảo chiều trống');
      }
      // Response §10.1: {closed_position_id, new_order_id, new_side, quantity}.
      // Fallback flip-side local khi server thiếu field.
      final flipped = position.side == PositionSide.long
          ? PositionSide.short
          : PositionSide.long;
      final newSide = data.containsKey('contract_code')
          ? OpenPosition.fromPositionJson(
              data.map((k, v) => MapEntry(k.toString(), v)),
            ).side
          : PositionSideX.fromApiValue(
              data['new_side'] as String? ?? flipped.apiValue,
            );
      final rawQty = data['quantity'];
      final newQty = rawQty is num
          ? Decimal.fromInt(rawQty.toInt())
          : position.openQuantity;
      final positions = <OpenPosition>[
        for (final p in state.positions)
          p.positionId == position.positionId
              ? p.copyWith(side: newSide, openQuantity: newQty)
              : p,
      ];
      state = state.copyWith(
        positions: positions,
        toastMessage: () => 'Đảo chiều vị thế thành công',
        errorMessage: () => null,
      );
    } on ApiException catch (e) {
      state = state.copyWith(errorMessage: () => e.message);
    } catch (_) {
      state = state.copyWith(
        errorMessage: () => 'Không thể đảo chiều vị thế — thử lại',
      );
    }
  }
}
