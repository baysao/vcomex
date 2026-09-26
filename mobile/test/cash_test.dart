import 'dart:convert';

import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';

import 'package:fcom_mobile/app/app.dart';
import 'package:fcom_mobile/core/network/api_client.dart';
import 'package:fcom_mobile/features/auth/presentation/screens/pin_verification_screen.dart';
import 'package:fcom_mobile/features/auth/providers/auth_provider.dart';
import 'package:fcom_mobile/features/portfolio/data/cash_seed.dart';
import 'package:fcom_mobile/features/portfolio/models/cash_models.dart';
import 'package:fcom_mobile/features/portfolio/providers/cash_provider.dart';
import 'package:fcom_mobile/features/portfolio/presentation/screens/portfolio_screen.dart';
import 'package:fcom_mobile/features/portfolio/presentation/widgets/cash_transfer_sheet.dart';

void main() {
  setUpAll(() {
    GoogleFonts.config.allowRuntimeFetching = false;
  });

  setUp(() {
    FlutterSecureStorage.setMockInitialValues(<String, String>{});
  });

  // ── Task 1: models + seed + provider (AC-2 provider + AC-3) ──

  group('CashTransferType + validateAmount (HDSD 2.4.3 + TC_CASH_003)', () {
    test('CashTransferType: label VN + apiPath §6', () {
      expect(CashTransferType.mxvDeposit.label, 'Nộp ký quỹ MXV');
      expect(CashTransferType.mxvDeposit.apiPath, '/cash/margin/mxv-deposit');
      expect(CashTransferType.mxvWithdraw.apiPath, '/cash/margin/mxv-withdraw');
      expect(CashTransferType.bankTransfer.label, 'Chuyển khoản Ngân hàng');
      expect(CashTransferType.bankTransfer.apiPath, '/cash/transfer/bank');
    });

    test('amount ≤ 0 → "Số tiền phải lớn hơn 0" cho cả 3 loại (AC-3 inline)', () {
      for (final type in CashTransferType.values) {
        expect(
          validateAmount(type, Decimal.zero, cashBalanceSeed),
          'Số tiền phải lớn hơn 0',
        );
        expect(
          validateAmount(type, Decimal.fromInt(-5), cashBalanceSeed),
          'Số tiền phải lớn hơn 0',
        );
      }
    });

    test('Nộp MXV: amount ≤ số dư TVKD → hợp lệ; > → chặn', () {
      expect(
        validateAmount(
            CashTransferType.mxvDeposit, Decimal.parse('50000000'), cashBalanceSeed),
        isNull,
      );
      expect(
        validateAmount(
            CashTransferType.mxvDeposit, Decimal.parse('98500000'), cashBalanceSeed),
        isNull,
      );
      expect(
        validateAmount(
            CashTransferType.mxvDeposit, Decimal.parse('98600000'), cashBalanceSeed),
        'Số tiền nộp phải ≤ số dư tiền TVKD',
      );
    });

    test('Rút MXV / Chuyển NH: vượt hạn mức rút → ERR_CASH_003 (TC_CASH_003)', () {
      expect(
        validateAmount(
            CashTransferType.mxvWithdraw, Decimal.parse('40000000'), cashBalanceSeed),
        isNull,
      );
      expect(
        validateAmount(
            CashTransferType.bankTransfer, Decimal.parse('20000000'), cashBalanceSeed),
        isNull,
      );
      const msg = 'ERR_CASH_003: Số tiền yêu cầu rút vượt quá hạn mức rút an toàn';
      expect(
        validateAmount(
            CashTransferType.mxvWithdraw, Decimal.parse('40000001'), cashBalanceSeed),
        msg,
      );
      expect(
        validateAmount(
            CashTransferType.bankTransfer, Decimal.parse('40000001'), cashBalanceSeed),
        msg,
      );
    });
  });

  group('CashBalance/CashStatementEntry/mask (Rule #1 + #6)', () {
    test('fromCashJson parse snake_case §6 (Decimal)', () {
      final b = CashBalance.fromCashJson(<String, dynamic>{
        'tckd_balance': '88880000',
        'mxv_balance': '120000000',
        'withdrawable_amount': '33000000',
      });
      expect(b.tckdBalance, Decimal.parse('88880000'));
      expect(b.mxvBalance, Decimal.parse('120000000'));
      expect(b.withdrawableAmount, Decimal.parse('33000000'));

      final e = CashStatementEntry.fromCashJson(<String, dynamic>{
        'id': 'TXN-5',
        'type': 'Chuyển khoản NH',
        'amount': '-15000000',
        'status': 'PENDING_APPROVAL',
        'created_at': '2026-09-24T10:05:00.000Z',
        'note': 'Rút về',
      });
      expect(e.id, 'TXN-5');
      expect(e.amount, Decimal.parse('-15000000'));
      expect(e.status, CashStatementStatus.pending);
      expect(e.createdAt, DateTime.utc(2026, 9, 24, 10, 5));
      expect(e.toCashJson()['status'], 'PENDING_APPROVAL');
    });

    test('maskBankAccount chỉ giữ 3 số cuối — STK không lộ (Rule #6)', () {
      expect(maskBankAccount('007100123456777'), '***777');
      expect(maskBankAccount('123456789888'), '***888');
      expect(maskBankAccount('12'), '***12');
    });

    test('Seed: khớp AccountSummary 08-01/03 + sao kê 6 bản ghi đủ 3 trạng thái',
        () {
      expect(cashBalanceSeed.tckdBalance, Decimal.parse('98500000'));
      expect(
        cashBalanceSeed.withdrawableAmount < cashBalanceSeed.tckdBalance,
        isTrue,
      );
      expect(cashStatementSeed.length, greaterThanOrEqualTo(6));
      expect(
        cashStatementSeed.map((e) => e.status).toSet(),
        containsAll(<CashStatementStatus>[
          CashStatementStatus.completed,
          CashStatementStatus.pending,
          CashStatementStatus.rejected,
        ]),
      );
    });
  });

  group('CashNotifier (seam /cash/* + PIN gate)', () {
    Future<(ProviderContainer, _CashStubApiClient)> pumpProvider({
      bool failTransfer = false,
      bool returnCash = true,
    }) async {
      final stub = _CashStubApiClient(
        failTransfer: failTransfer,
        returnCash: returnCash,
      );
      final container = ProviderContainer(
        overrides: <Override>[apiClientProvider.overrideWithValue(stub)],
      );
      addTearDown(container.dispose);
      // Dựng notifier NGAY → loadCashData chạy.
      container.read(cashProvider.notifier);
      await pumpEventQueue();
      return (container, stub);
    }

    test('loadCashData: GET /cash/balance + /cash/statement → dữ liệu API', () async {
      final (container, stub) = await pumpProvider();
      final state = container.read(cashProvider);
      expect(stub.calls, contains('GET /cash/balance'));
      expect(stub.calls, contains('GET /cash/statement'));
      expect(state.balance.tckdBalance, cashBalanceSeed.tckdBalance);
      expect(state.statement.length, cashStatementSeed.length);
    });

    test('loadCashData: API null/empty → fallback seed (chưa wire backend)',
        () async {
      final (container, stub) = await pumpProvider(returnCash: false);
      final state = container.read(cashProvider);
      expect(state.balance.tckdBalance, cashBalanceSeed.tckdBalance);
      expect(state.statement, cashStatementSeed);
      expect(stub.calls, contains('GET /cash/balance'));
    });

    test('Nộp MXV hợp lệ → POST /cash/margin/mxv-deposit body §6 (không PIN) + '
        'toast + refresh (TC_CASH_001)', () async {
      final (container, stub) = await pumpProvider();
      container.read(authProvider.notifier).markPinVerified();

      await container.read(cashProvider.notifier).submitTransfer(
            CashTransferType.mxvDeposit,
            Decimal.parse('50000000'),
          );

      expect(
        stub.calls.where((c) => c.contains('/cash/margin/mxv-deposit')),
        hasLength(1),
      );
      final body = stub.transferBodies.single;
      expect(body['sub_account_no'], '045C001234.01');
      expect(body['amount'], 50000000);
      expect(body.containsKey('bank_account_no'), isFalse);
      // Rule #6: không có key/X pin trong body.
      expect(body.containsKey('pin'), isFalse);
      expect(jsonEncode(body).contains('pin'), isFalse);
      final state = container.read(cashProvider);
      expect(state.toastMessage, 'Nộp ký quỹ thành công');
      expect(state.errorMessage, isNull);
      // Refresh: GET balance được gọi ≥ 2 lần (load đầu + sau submit).
      expect(
        stub.calls.where((c) => c == 'GET /cash/balance').length,
        greaterThanOrEqualTo(2),
      );
    });

    test('Rút MXV hợp lệ → POST /cash/margin/mxv-withdraw + toast (TC_CASH_002)',
        () async {
      final (container, stub) = await pumpProvider();
      container.read(authProvider.notifier).markPinVerified();

      await container.read(cashProvider.notifier).submitTransfer(
            CashTransferType.mxvWithdraw,
            Decimal.parse('20000000'),
          );

      expect(stub.calls, contains('POST /cash/margin/mxv-withdraw'));
      expect(container.read(cashProvider).toastMessage, 'Rút ký quỹ thành công');
    });

    test('Chuyển khoản NH → POST /cash/transfer/bank body {sub_account_no, '
        'bank_account_no, amount, note} — không PIN, STK đầy đủ chỉ ở body §6',
        () async {
      final (container, stub) = await pumpProvider();
      container.read(authProvider.notifier).markPinVerified();

      await container.read(cashProvider.notifier).submitTransfer(
            CashTransferType.bankTransfer,
            Decimal.parse('30000000'),
            bankAccountNo: '007100123456777',
            feeType: 'Phí ngoài',
          );

      expect(stub.calls, contains('POST /cash/transfer/bank'));
      final body = stub.transferBodies.single;
      expect(body['sub_account_no'], '045C001234.01');
      expect(body['bank_account_no'], '007100123456777');
      expect(body['amount'], 30000000);
      expect(body['note'], contains('Phí ngoài'));
      expect(jsonEncode(body), isNot(contains('pin')));
      expect(container.read(cashProvider).toastMessage, 'Chuyển khoản thành công');
    });

    test('Vượt hạn mức rút an toàn → ERR_CASH_003, KHÔNG gọi API (TC_CASH_003)',
        () async {
      final (container, stub) = await pumpProvider();
      container.read(authProvider.notifier).markPinVerified();

      await container.read(cashProvider.notifier).submitTransfer(
            CashTransferType.bankTransfer,
            Decimal.parse('50000000'), // > withdrawableAmount 40.000.000
            bankAccountNo: '007100123456777',
          );

      expect(
        container.read(cashProvider).errorMessage,
        'ERR_CASH_003: Số tiền yêu cầu rút vượt quá hạn mức rút an toàn',
      );
      expect(stub.calls.where((c) => c.startsWith('POST')), isEmpty);
      expect(container.read(cashProvider).toastMessage, isNull);
    });

    test('Amount ≤ 0 → "Số tiền phải lớn hơn 0", KHÔNG gọi API', () async {
      final (container, stub) = await pumpProvider();

      await container.read(cashProvider.notifier).submitTransfer(
            CashTransferType.mxvDeposit,
            Decimal.zero,
          );

      expect(container.read(cashProvider).errorMessage, 'Số tiền phải lớn hơn 0');
      expect(stub.calls.where((c) => c.startsWith('POST')), isEmpty);
    });

    test('PIN gate: chưa verify → pinRequired, KHÔNG gọi API; verify → tự gửi',
        () async {
      final (container, stub) = await pumpProvider();

      await container.read(cashProvider.notifier).submitTransfer(
            CashTransferType.mxvDeposit,
            Decimal.parse('50000000'),
          );
      expect(container.read(cashProvider).pinRequired, isTrue);
      expect(stub.calls.where((c) => c.startsWith('POST')), isEmpty);

      container.read(authProvider.notifier).markPinVerified();
      await pumpEventQueue();

      final state = container.read(cashProvider);
      expect(state.pinRequired, isFalse);
      expect(state.toastMessage, 'Nộp ký quỹ thành công');
      expect(stub.calls, contains('POST /cash/margin/mxv-deposit'));
    });

    test('cancelPinGate: bỏ PIN → hủy hành động chờ, không gửi', () async {
      final (container, stub) = await pumpProvider();

      await container.read(cashProvider.notifier).submitTransfer(
            CashTransferType.mxvDeposit,
            Decimal.parse('50000000'),
          );
      expect(container.read(cashProvider).pinRequired, isTrue);

      container.read(cashProvider.notifier).cancelPinGate();
      expect(container.read(cashProvider).pinRequired, isFalse);

      container.read(authProvider.notifier).markPinVerified();
      await pumpEventQueue();
      expect(stub.calls.where((c) => c.startsWith('POST')), isEmpty);
    });

    test('Lỗi API → errorMessage (không toast)', () async {
      final (container, stub) = await pumpProvider(failTransfer: true);
      container.read(authProvider.notifier).markPinVerified();

      await container.read(cashProvider.notifier).submitTransfer(
            CashTransferType.mxvWithdraw,
            Decimal.parse('20000000'),
          );

      expect(container.read(cashProvider).errorMessage, 'Số dư không đủ');
      expect(container.read(cashProvider).toastMessage, isNull);
    });
  });

  // ── Task 2: PortfolioScreen /assets + sheet + router (AC-1/2/3/4 UI) ──

  Future<(ProviderContainer, _CashStubApiClient)> pumpPortfolio(
    WidgetTester tester, {
    bool failTransfer = false,
    bool returnCash = true,
  }) async {
    tester.view.physicalSize = const Size(1080, 2600);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    final stub = _CashStubApiClient(
      failTransfer: failTransfer,
      returnCash: returnCash,
    );
    final container = ProviderContainer(
      overrides: <Override>[apiClientProvider.overrideWithValue(stub)],
    );
    addTearDown(container.dispose);
    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: const MaterialApp(home: PortfolioScreen()),
      ),
    );
    // Chờ loadCashData (REST → fallback seed) hoàn tất.
    await tester.pump();
    await tester.pump();
    return (container, stub);
  }

  group('PortfolioScreen /assets (AC-1)', () {
    testWidgets('Thẻ số dư tabular (TVKD/MXV/Khả dụng) + 4 nút + sao kê đủ '
        'badge trạng thái', (tester) async {
      await pumpPortfolio(tester);

      expect(find.text('Tài sản'), findsOneWidget);
      expect(find.text('Tiền TVKD'), findsOneWidget);
      expect(find.text('Ký quỹ MXV'), findsOneWidget);
      expect(find.text('Khả dụng rút'), findsOneWidget);
      expect(find.text('98.500.000'), findsOneWidget);
      expect(find.text('250.000.000'), findsOneWidget);
      expect(find.text('40.000.000'), findsOneWidget);

      // 4 tác vụ (HDSD 2.4.3.4).
      expect(find.text('Nộp MXV'), findsOneWidget);
      expect(find.text('Rút MXV'), findsOneWidget);
      expect(find.text('Chuyển khoản NH'), findsOneWidget);
      expect(find.text('Sao kê'), findsOneWidget);

      // Sao kê: 6 bản ghi + đủ 3 badge trạng thái.
      expect(find.text('Sao kê tiền'), findsOneWidget);
      expect(find.text('Nộp ký quỹ MXV'), findsWidgets);
      expect(find.text('Hoàn tất'), findsWidgets);
      expect(find.text('Chờ duyệt'), findsOneWidget);
      expect(find.text('Từ chối'), findsOneWidget);
    });
  });

  group('CashTransferSheet (HDSD 2.4.3 Bước 2–4 + PIN gate)', () {
    testWidgets('Sheet Nộp MXV: nhập tiền → popup Xác nhận → (đã verify) toast + '
        'POST đúng body (AC-2)', (tester) async {
      final (container, stub) = await pumpPortfolio(tester);
      container.read(authProvider.notifier).markPinVerified();
      await tester.pump();

      await tester.tap(find.text('Nộp MXV'));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 400));

      // Sheet mở với title loại giao dịch (HDSD 2.4.3).
      expect(find.byType(CashTransferSheet), findsOneWidget);
      expect(find.text('Tài khoản nguồn'), findsOneWidget);
      expect(find.textContaining('NANO'), findsWidgets);

      await tester.enterText(find.byType(TextField), '50000000');
      await tester.pump();
      await tester.tap(find.text('Tiếp theo'));
      await tester.pump();

      // popup Xác nhận (HDSD Bước 4: Xác nhận / Đóng).
      expect(find.text('Xác nhận giao dịch'), findsOneWidget);
      expect(find.text('Đóng'), findsOneWidget);

      await tester.tap(find.text('Xác nhận'));
      await tester.pump();
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 400)); // sheet đóng

      expect(stub.calls, contains('POST /cash/margin/mxv-deposit'));
      expect(stub.transferBodies.single['amount'], 50000000);
      expect(find.text('Nộp ký quỹ thành công'), findsOneWidget); // SnackBar
      // Flush SnackBar 4s để hết timer trước khi kết thúc test.
      await tester.pump(const Duration(seconds: 5));
    });

    testWidgets('Sheet Chuyển khoản NH: STK dropdown (mask) + Loại phí + '
        'confirm → POST bank (HDSD Bước 2)', (tester) async {
      final (container, stub) = await pumpPortfolio(tester);
      container.read(authProvider.notifier).markPinVerified();
      await tester.pump();

      await tester.tap(find.text('Chuyển khoản NH'));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 400));

      expect(find.byType(CashTransferSheet), findsOneWidget); // sheet mở
      // STK thụ hưởng hiển thị mask '***777' — KHÔNG lộ STK đầy đủ (Rule #6).
      expect(find.textContaining('Vietcombank'), findsOneWidget);
      expect(find.textContaining('***777'), findsOneWidget);
      expect(find.textContaining('007100123456777'), findsNothing);
      // Loại phí: Phí trong / Phí ngoài.
      expect(find.text('Phí trong'), findsOneWidget);
      expect(find.text('Phí ngoài'), findsOneWidget);

      await tester.tap(find.text('Phí ngoài'));
      await tester.pump();
      await tester.enterText(find.byType(TextField), '30000000');
      await tester.pump();
      await tester.tap(find.text('Tiếp theo'));
      await tester.pump();

      // popup Xác nhận tóm tắt: STK mask + Loại phí đã chọn.
      expect(find.text('Xác nhận giao dịch'), findsOneWidget);
      expect(find.textContaining('Phí ngoài'), findsWidgets);
      expect(find.textContaining('***777'), findsWidgets);

      await tester.tap(find.text('Xác nhận'));
      await tester.pump();
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 400)); // sheet đóng

      expect(stub.calls, contains('POST /cash/transfer/bank'));
      final body = stub.transferBodies.single;
      expect(body['bank_account_no'], '007100123456777');
      expect(body['amount'], 30000000);
      expect(body['note'], contains('Phí ngoài'));
      await tester.pump(const Duration(seconds: 5));
    });

    testWidgets('Vượt hạn mức rút → ERR_CASH_003 inline, không mở confirm, '
        'không API (TC_CASH_003 / AC-3)', (tester) async {
      final (_, stub) = await pumpPortfolio(tester);

      await tester.tap(find.text('Rút MXV'));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 400));

      await tester.enterText(find.byType(TextField), '50000000'); // > 40tr
      await tester.pump();
      await tester.tap(find.text('Tiếp theo'));
      await tester.pump();

      expect(
        find.text(
            'ERR_CASH_003: Số tiền yêu cầu rút vượt quá hạn mức rút an toàn'),
        findsOneWidget,
      );
      expect(find.text('Xác nhận giao dịch'), findsNothing);
      expect(stub.calls.where((c) => c.startsWith('POST')), isEmpty);

      // Nhập 0 → inline "Số tiền phải lớn hơn 0" (AC-3).
      await tester.enterText(find.byType(TextField), '0');
      await tester.pump();
      await tester.tap(find.text('Tiếp theo'));
      await tester.pump();
      expect(find.text('Số tiền phải lớn hơn 0'), findsOneWidget);
      expect(stub.calls.where((c) => c.startsWith('POST')), isEmpty);
    });

    testWidgets('Chưa verify PIN → mở PinVerificationScreen, chưa gọi API (AC-2)',
        (tester) async {
      final (container, stub) = await pumpPortfolio(tester);

      await tester.tap(find.text('Nộp MXV'));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 400));

      await tester.enterText(find.byType(TextField), '50000000');
      await tester.pump();
      await tester.tap(find.text('Tiếp theo'));
      await tester.pump();
      await tester.tap(find.text('Xác nhận'));
      await tester.pump();

      expect(container.read(cashProvider).pinRequired, isTrue);
      await tester.pump(const Duration(milliseconds: 400)); // route transition

      expect(find.byType(PinVerificationScreen), findsOneWidget);
      expect(stub.calls.where((c) => c.startsWith('POST')), isEmpty);
    });
  });

  group('Router smoke (AC-4)', () {
    testWidgets('Sau đăng nhập, tab Tài sản = PortfolioScreen; Auth Guard '
        'nguyên vẹn', (tester) async {
      tester.view.physicalSize = const Size(1080, 2600);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);

      await tester.pumpWidget(
        ProviderScope(
          overrides: <Override>[
            apiClientProvider.overrideWithValue(_CashStubApiClient()),
          ],
          child: const FcomApp(),
        ),
      );
      await tester.pumpAndSettle();

      // Chưa đăng nhập → Auth Guard vẫn redirect về /login.
      expect(find.byType(PortfolioScreen), findsNothing);

      await tester.enterText(
        find.widgetWithText(TextFormField, 'Tên đăng nhập'),
        'trader01',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Mật khẩu'),
        'Secret!123',
      );
      await tester.tap(find.widgetWithText(FilledButton, 'Đăng nhập'));
      await tester.pumpAndSettle();

      // Chuyển tab Tài sản trong BottomNavigationBar.
      await tester.tap(find.descendant(
        of: find.byType(BottomNavigationBar),
        matching: find.text('Tài sản'),
      ));
      await tester.pumpAndSettle();

      expect(find.byType(PortfolioScreen), findsOneWidget);
      expect(find.text('Tiền TVKD'), findsOneWidget);
    });
  });
}

/// ApiClient stub cho Giao dịch tiền: /auth/login + /cash/balance +
/// /cash/statement → seed; POST /cash/* ghi lại path/body; tùy chọn fail.
class _CashStubApiClient extends ApiClient {
  _CashStubApiClient({this.failTransfer = false, this.returnCash = true});

  /// Khi `true`, POST /cash/* ném ApiException (lỗi nghiệp vụ).
  final bool failTransfer;

  /// Khi `false`, GET /cash/* trả null → provider fallback seed.
  final bool returnCash;

  final List<String> calls = <String>[];
  final List<Map<String, dynamic>> transferBodies = <Map<String, dynamic>>[];

  @override
  Future<T?> getData<T>(
    String path, {
    Map<String, dynamic>? queryParameters,
    required T Function(dynamic data) decoder,
  }) async {
    calls.add('GET $path');
    if (!returnCash) return null;
    if (path == '/cash/balance') {
      return decoder(cashBalanceSeed.toCashJson());
    }
    if (path == '/cash/statement') {
      return decoder(<dynamic>[
        for (final e in cashStatementSeed) e.toCashJson(),
      ]);
    }
    return null;
  }

  @override
  Future<T?> postData<T>(
    String path, {
    Object? body,
    required T Function(dynamic data) decoder,
  }) async {
    calls.add('POST $path');
    if (path == '/auth/login') {
      return decoder(<String, dynamic>{
        'accessToken': 'test-access-token',
        'refreshToken': 'test-refresh-token',
      });
    }
    if (failTransfer) {
      throw const ApiException('ERR_CASH_003', 'Số dư không đủ');
    }
    final b = body as Map<String, dynamic>;
    transferBodies.add(b);
    return decoder(<String, dynamic>{
      'status': 'SUCCESS',
      'code': 'SUCCESS',
      'data': <String, dynamic>{'ok': true},
    });
  }
}