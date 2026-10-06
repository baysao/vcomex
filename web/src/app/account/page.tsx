'use client';

import React, { useState } from 'react';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import { useAuth } from '@/context/AuthContext';
import AssetSummaryView from '@/components/account/AssetSummaryView';
import CashStatementTable from '@/components/account/CashStatementTable';
import OrderHistoryTable from '@/components/account/OrderHistoryTable';
import TradeHistoryTable from '@/components/account/TradeHistoryTable';
import RealizedPnLTable from '@/components/account/RealizedPnLTable';

import {
  fetchCashStatements,
  fetchOrderHistory,
  fetchTradeHistory,
  TradeHistoryEntry,
  fetchPositions,
  OpenPosition,
} from '@/lib/reportApi';
import NoSourcePanel from '@/components/account/NoSourcePanel';
import PositionsTable from '@/components/account/PositionsTable';
import ReportSection, { ReportState } from '@/components/account/ReportSection';
import {
  AssetSummaryDetail,
  CashLedgerEntry,
  OrderAuditRecord,
  ExecutionRecord,
  RealizedPnLEntry,
} from '@/types/report';
import { UserCheck, PieChart, FileText, ListFilter, Activity, TrendingUp, CheckSquare } from 'lucide-react';


export default function AccountManagementPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const [activeTab, setActiveTab] = useState<
    'ASSET' | 'CASH_STATEMENT' | 'ORDERS' | 'TRADES' | 'REALIZED_PNL' | 'CONFIRM'
  >('ASSET');

  // 07-18 (UAT-003): 3 tab đọc API thật. Tiền được parse MỘT LẦN trong `reportApi.ts`
  // rồi đưa vào đây dạng số — component không tự parse lại.
  // 07-18: sub account lấy từ PHIÊN ĐĂNG NHẬP (`activeSubAccount`), KHÔNG lấy
  // `useTradingState().account.subAccountNo` — value đó là `'045C000123-1'`
  // hardcode từ 07-09 (mã khách + "-1"), guard sở hữu từ chối 403. Nguồn đúng
  // cũng là nguồn của header nên đổi sub ở header là đổi cả báo cáo này.
  const { activeSubAccount } = useAuth();
  const subNo = activeSubAccount?.subAccountNo ?? '';
  // 07-18: state lưu theo kiểu mà COMPONENT dùng (`CashLedgerEntry` /
  // `OrderAuditRecord` / `ExecutionRecord`), đã map từ DTO thô trong `reportApi.ts`.
  // Nhờ vậy không phải ép kiểu ở chỗ render.
  const [cashState, setCashState] = useState<ReportState<CashLedgerEntry>>({
    status: 'idle',
    items: [],
    total: 0,
  });
  const [ordersState, setOrdersState] = useState<ReportState<OrderAuditRecord>>({
    status: 'idle',
    items: [],
    total: 0,
  });
  const [tradesState, setTradesState] = useState<ReportState<ExecutionRecord>>({
    status: 'idle',
    items: [],
    total: 0,
  });
  // 07-19: vị thế đang mở (suy ra từ `order_matches`). Tách khỏi `cashState` vì nó
  // là nguồn khác, và tab 1 hiển thị cả hai.
  const [positionsState, setPositionsState] = useState<ReportState<OpenPosition>>({
    status: 'idle',
    items: [],
    total: 0,
  });

  const loadPositions = React.useCallback(async () => {
    setPositionsState((s) => ({ ...s, status: 'loading' }));
    try {
      const r = await fetchPositions(subNo);
      setPositionsState({ status: 'ready', items: r.items, total: r.page.total });
    } catch (e) {
      setPositionsState({ status: 'error', items: [], total: 0, error: e instanceof Error ? e.message : 'lỗi không xác định' });
    }
  }, [subNo]);

  const loadCash = React.useCallback(async () => {
    setCashState((s) => ({ ...s, status: 'loading' }));
    try {
      const r = await fetchCashStatements(subNo);
      setCashState({
        status: 'ready',
        // Đổi tên field cho khớp `CashLedgerEntry`. KHÔNG parse ở đây — `reportApi.ts`
        // đã parse đúng một lần.
        items: r.items.map((x) => ({
          transactionId: x.transactionId,
          timestamp: x.occurredAt,
          transactionType: x.transactionType,
          description: x.description,
          amountVND: x.amountVND,
          runningBalanceVND: x.runningBalanceVND,
          referenceNo: x.referenceNo,
        })),
        total: r.page.total,
      });
    } catch (e) {
      setCashState({ status: 'error', items: [], total: 0, error: e instanceof Error ? e.message : 'lỗi không xác định' });
    }
  }, [subNo]);

  const loadOrders = React.useCallback(async () => {
    setOrdersState((s) => ({ ...s, status: 'loading' }));
    try {
      const r = await fetchOrderHistory(subNo);
      setOrdersState({
        status: 'ready',
        items: r.items.map((x) => {
          // 07-18: `status` truyền THẲNG từ DB. Bản đầu ép `SENT`/`APPROVED`/
          // `PENDING` thành `'FILLED'` để lấy vừa union UI cũ, hậu quả là
          // `DEV-ORD-0003` (status thật `SENT`) hiện "Đã Khớp". `types/report.ts`
          // đã đổi union sang đúng `broker_orders_status_check` nên không cần ép.
          const typeMap: Record<string, OrderAuditRecord['orderType']> = {
            LO: 'LO',
            MKT: 'MKT',
            STP: 'STP',
            STL: 'STP-L',
          };
          // `timeline` dựng từ CỐT CÓ THẬT trong `broker_orders`
          // (`created_at`/`approved_at`/`rejected_at`). Không bịa mốc thời gian.
          const timeline: OrderAuditRecord['timeline'] = [{ time: x.placedAt, status: 'Đặt lệnh', note: x.status }];
          return {
            orderId: x.orderId,
            time: x.placedAt,
            contractCode: x.contractCode,
            side: (x.side === 'SELL' ? 'SELL' : 'BUY') as OrderAuditRecord['side'],
            orderType: typeMap[x.orderType] ?? 'LO',
            price: x.price,
            quantity: x.quantity,
            status: x.status,
            reason: x.rejectReason,
            timeline,
          };
        }),
        total: r.page.total,
      });
    } catch (e) {
      setOrdersState({ status: 'error', items: [], total: 0, error: e instanceof Error ? e.message : 'lỗi không xác định' });
    }
  }, [subNo]);

  const loadTrades = React.useCallback(async () => {
    setTradesState((s) => ({ ...s, status: 'loading' }));
    try {
      const r = await fetchTradeHistory(subNo);
      setTradesState({
        status: 'ready',
        items: r.items.map((x) => ({
          executionId: x.matchId,
          orderId: x.orderId,
          matchTime: x.matchedAt,
          contractCode: x.contractCode,
          side: (x.side === 'SELL' ? 'SELL' : 'BUY') as ExecutionRecord['side'],
          matchPrice: x.matchPrice,
          matchQty: x.matchQty,
          feeVND: x.feeVND,
          netValueUSD: x.netValueUSD,
        })),
        total: r.page.total,
      });
    } catch (e) {
      setTradesState({ status: 'error', items: [], total: 0, error: e instanceof Error ? e.message : 'lỗi không xác định' });
    }
  }, [subNo]);

  // Chỉ tải khi tab được mở — không tải trước 3 báo cáo cho tab đang xem.
  React.useEffect(() => {
    if (activeTab === 'CASH_STATEMENT' && cashState.status === 'idle') void loadCash();
    if (activeTab === 'ORDERS' && ordersState.status === 'idle') void loadOrders();
    if (activeTab === 'TRADES' && tradesState.status === 'idle') void loadTrades();
    if (activeTab === 'ASSET' && positionsState.status === 'idle') void loadPositions();
  }, [activeTab, cashState.status, ordersState.status, tradesState.status, positionsState.status, loadCash, loadOrders, loadTrades, loadPositions]);

  const tabStyle = (active: boolean): React.CSSProperties => ({
    padding: '12px 16px', display: 'flex', alignItems: 'center', gap: 8,
    border: 'none', borderBottom: active
      ? '2px solid var(--primary, #fcd535)'
      : '2px solid transparent',
    background: active ? 'var(--surface-card-dark, #1e2329)' : 'transparent',
    color: active ? 'var(--primary, #fcd535)' : 'var(--text-muted, #707a8a)',
    fontSize: 12, fontWeight: 700, cursor: 'pointer', whiteSpace: 'nowrap',
  });

  return (
    <div style={{
      minHeight: '100vh', background: 'var(--canvas-dark, #0b0e11)',
      color: 'var(--text-on-dark, #ffffff)', display: 'flex', flexDirection: 'column',
      fontFamily: 'var(--font-text)',
    }}>
      {/* Header */}
      <AccountHeader
        account={account}
        wsLatencyMs={wsLatencyMs}
        wsConnected={wsConnected}
        onOpenHotkeysModal={() => {}}
      />

      {/* Main Container */}
      <main style={{ flex: 1, padding: 24, paddingBottom: 76, maxWidth: 1280, width: '100%', margin: '0 auto', display: 'flex', flexDirection: 'column', gap: 24 }}>
        {/* Title */}
        <div style={{
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 16,
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <UserCheck style={{ width: 28, height: 28, color: 'var(--primary, #fcd535)' }} />
            <div>
              <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Quản Lý &amp; Báo Cáo Tài Khoản (HDSD 3.5)</h1>
              <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                Tổng hợp tài sản, sao kê dòng tiền, audit trail lịch sử đặt/khớp lệnh &amp; báo cáo Lãi/Lỗ
              </p>
            </div>
          </div>
        </div>

        {/* Tab Navigation */}
        <div style={{ display: 'flex', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', gap: 8, fontSize: 12, fontWeight: 700, overflowX: 'auto' }}>
          <button type="button" onClick={() => setActiveTab('ASSET')} style={tabStyle(activeTab === 'ASSET')}>
            <PieChart style={{ width: 16, height: 16 }} />
            <span>1. Tổng Quan Tài Sản (NAV)</span>
          </button>

          <button type="button" onClick={() => setActiveTab('CASH_STATEMENT')} style={tabStyle(activeTab === 'CASH_STATEMENT')}>
            <FileText style={{ width: 16, height: 16 }} />
            <span>2. Sao Kê Tiền</span>
          </button>

          <button type="button" onClick={() => setActiveTab('ORDERS')} style={tabStyle(activeTab === 'ORDERS')}>
            <ListFilter style={{ width: 16, height: 16 }} />
            <span>3. Lịch Sử Đặt Lệnh</span>
          </button>

          <button type="button" onClick={() => setActiveTab('TRADES')} style={tabStyle(activeTab === 'TRADES')}>
            <Activity style={{ width: 16, height: 16 }} />
            <span>4. Lịch Sử Khớp Lệnh</span>
          </button>

          <button type="button" onClick={() => setActiveTab('REALIZED_PNL')} style={tabStyle(activeTab === 'REALIZED_PNL')}>
            <TrendingUp style={{ width: 16, height: 16 }} />
            <span>5. Báo Cáo Lãi / Lỗ Thực Hiện</span>
          </button>

          {/* 07-10-FIX F4 — Xác nhận lệnh mở được từ tab Tài khoản (guide §3.4.1
              đặt dưới Tài khoản → Thanh toán, không chỉ ở /utilities). 07-18: tab
              này hiện `NoSourcePanel` vì chưa có nguồn trạng thái ký — xem chú
              thích cạnh nội dung bên dưới. */}
          <button type="button" onClick={() => setActiveTab('CONFIRM')} style={tabStyle(activeTab === 'CONFIRM')}>
            <CheckSquare style={{ width: 16, height: 16 }} />
            <span>6. Xác Nhận Lệnh</span>
          </button>
        </div>

        {/* Tab Content Rendering */}
        <div>
          {/* 07-18: tab 1 (Tổng quan tài sản) chuyển sang `NoSourcePanel`. Lý do:
              PostgreSQL KHÔNG có bảng `positions` (chỉ có `positions_for_force_close`,
              `position_closures`, `position_cost_basis` — đều là bảng phụ cho một màn
              Backoffice), nên chưa tổng hợp được tài sản. Thuộc `07-19`.
              Giữ `MOCK_ASSET_SUMMARY` ở đây là hiển thị số tài chính bịa cho khách —
              đúng dạng lỗi "nút chỉ diễn" đã dính nhiều lần trong dự án. */}
{activeTab === 'ASSET' && (
              // 07-19: vị thế đọc thật. Phần NAV / P&L tạm tính vẫn nói rõ là chưa có
              // nguồn vì thiếu hệ số nhân (`commodities.contract_size` rỗng) — không điền
              // số bịa để lấp chỗ trống.
              <>
                <ReportSection
                  state={positionsState}
                  onReload={loadPositions}
                  loadingLabel="Đang tải vị thế…"
                  emptyLabel="Tiểu khoản này chưa có vị thế đang mở."
                  errorLabel="Không tải được vị thế:"
                >
                  <PositionsTable positions={positionsState.items} />
                </ReportSection>
                <NoSourcePanel
                  title="Tổng tài sản ròng và lãi/lỗ tạm tính chưa có nguồn dữ liệu"
                  detail="Công thức định giá cần hệ số nhân của hợp đồng, mà cấu trúc danh mục hiện chưa có giá trị cho trường đó. Vị thế và giá vốn ở trên là số thật; phần định giá sẽ bổ sung khi có dữ liệu danh mục từ MXV."
                />
              </>
            )}
          {activeTab === 'CASH_STATEMENT' && (
            <ReportSection
              state={cashState}
              onReload={loadCash}
              loadingLabel="Đang tải sao kê tiền…"
              emptyLabel="Tiểu khoản này chưa có giao dịch tiền nào."
              errorLabel="Không tải được sao kê tiền:"
            >
              <CashStatementTable entries={cashState.items} />
            </ReportSection>
          )}
          {activeTab === 'ORDERS' && (
            <ReportSection
              state={ordersState}
              onReload={loadOrders}
              loadingLabel="Đang tải lịch sử đặt lệnh…"
              emptyLabel="Tiểu khoản này chưa có lệnh nào."
              errorLabel="Không tải được lịch sử đặt lệnh:"
            >
              <OrderHistoryTable orders={ordersState.items} />
            </ReportSection>
          )}
          {activeTab === 'TRADES' && (
            <ReportSection
              state={tradesState}
              onReload={loadTrades}
              loadingLabel="Đang tải lịch sử khớp lệnh…"
              emptyLabel="Tiểu khoản này chưa có lệnh khớp nào."
              errorLabel="Không tải được lịch sử khớp lệnh:"
            >
              <TradeHistoryTable executions={tradesState.items} />
            </ReportSection>
          )}
          {/* 07-18: tab 5 (Lãi/Lỗ thực hiện) cũng chưa có nguồn — PG không có bảng
              P&L chuẩn, chỉ có `order_matches` (fill, không có dấu vết đóng vị thế
              hay giá vốn). Cùng `07-19`. `MOCK_REALIZED_PNL` không được hiển thị. */}
          {activeTab === 'REALIZED_PNL' && (
            <NoSourcePanel
              title="Báo cáo Lãi/Lỗ thực hiện chưa có nguồn dữ liệu"
              detail="Hệ thống chưa lưu giá vốn và dấu vết đóng vị thế, nên chưa tính được lãi/lỗ đã thực hiện. Đang xây ở plan 07-19."
            />
          )}
          {activeTab === 'CONFIRM' && (
            // 07-18: KHÔNG truyền `unconfirmedOrders={[]}` vào
            // `OnlineConfirmationModal` — với mảng rỗng, component hiện "Tất cả các
            // phiếu lệnh giao dịch đã được ký xác nhận đầy đủ", tức khẳng định
            // khách đã ký trong khi DB không lưu trạng thái ký. Đã khảo sát:
            // `broker_orders`/`order_matches` không có cột nào ghi khách đã ký,
            // và `PENDING` là chờ maker-checker Backoffice chứ không phải chờ
            // khách. Nên hiện "chưa có nguồn" thay vì khẳng định sai.
            <NoSourcePanel
              title="Xác nhận lệnh online chưa có nguồn dữ liệu"
              detail="Hệ thống chưa lưu trạng thái khách đã ký phiếu, nên không xác định được phiếu nào còn chờ xác nhận. Đã tách khỏi phạm vi 07-18 và đưa sang kế hoạch riêng."
            />
          )}
        </div>
      </main>
    </div>
  );
}
