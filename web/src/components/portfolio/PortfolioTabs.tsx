'use client';

import React, { useState } from 'react';
import { Position, Order, ExecutionReport, ClosedPosition, Contract } from '@/types/trading';
import { XCircle, Trash2, Edit3, Target, RefreshCw, Layers } from 'lucide-react';
import OrderModifyModal from '@/components/order/OrderModifyModal';
import BulkCancelModal from '@/components/order/BulkCancelModal';
import PositionTPSLModal from '@/components/portfolio/PositionTPSLModal';
import ClosedPositionsTab from '@/components/portfolio/ClosedPositionsTab';

interface PortfolioTabsProps {
  positions: Position[];
  closedPositions: ClosedPosition[];
  orders: Order[];
  executions: ExecutionReport[];
  contracts: Contract[];
  onClosePosition: (positionId: string, closeQty?: number) => void;
  onReversePosition: (positionId: string) => void;
  onSetTPSL: (positionId: string, tpPrice?: number, slPrice?: number) => void;
  onModifyOrder: (orderId: string, newPrice: number, newQuantity: number) => void;
  onCancelOrder: (orderId: string) => void;
  onCancelAllOrders: (sideFilter?: 'BUY' | 'SELL') => void;
}

type TabType = 'POSITIONS' | 'CLOSED_POSITIONS' | 'ORDERS' | 'EXECUTIONS';

export const PortfolioTabs: React.FC<PortfolioTabsProps> = ({
  positions,
  closedPositions,
  orders,
  executions,
  contracts,
  onClosePosition,
  onReversePosition,
  onSetTPSL,
  onModifyOrder,
  onCancelOrder,
  onCancelAllOrders,
}) => {
  const [activeTab, setActiveTab] = useState<TabType>('POSITIONS');

  // Modals state
  const [selectedModifyOrder, setSelectedModifyOrder] = useState<Order | null>(null);
  const [showBulkCancelModal, setShowBulkCancelModal] = useState(false);
  const [selectedTPSLPosition, setSelectedTPSLPosition] = useState<Position | null>(null);

  const workingOrders = orders.filter(
    (o) => o.status === 'NEW' || o.status === 'PARTIALLY_FILLED' || o.status === 'PENDING_NEW'
  );

  return (
    <div className="panel-card" style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
      {/* Tabs Bar */}
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          padding: '0 8px',
          borderBottom: '1px solid var(--hairline-on-dark)',
          backgroundColor: 'var(--surface-card-dark)',
          height: '34px',
          minHeight: '34px',
        }}
      >
        <div style={{ display: 'flex', gap: '4px' }}>
          <button
            type="button"
            onClick={() => setActiveTab('POSITIONS')}
            style={{
              padding: '4px 10px',
              fontSize: '11.5px',
              fontWeight: activeTab === 'POSITIONS' ? 600 : 400,
              color: activeTab === 'POSITIONS' ? 'var(--primary)' : 'var(--text-muted)',
              borderBottom: activeTab === 'POSITIONS' ? '2px solid var(--primary)' : '2px solid transparent',
              backgroundColor: 'transparent',
              borderRadius: 0,
            }}
          >
            Vị thế mở ({positions.length})
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('CLOSED_POSITIONS')}
            style={{
              padding: '4px 10px',
              fontSize: '11.5px',
              fontWeight: activeTab === 'CLOSED_POSITIONS' ? 600 : 400,
              color: activeTab === 'CLOSED_POSITIONS' ? 'var(--primary)' : 'var(--text-muted)',
              borderBottom: activeTab === 'CLOSED_POSITIONS' ? '2px solid var(--primary)' : '2px solid transparent',
              backgroundColor: 'transparent',
              borderRadius: 0,
            }}
          >
            Vị thế đóng ({closedPositions.length})
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('ORDERS')}
            style={{
              padding: '4px 10px',
              fontSize: '11.5px',
              fontWeight: activeTab === 'ORDERS' ? 600 : 400,
              color: activeTab === 'ORDERS' ? 'var(--primary)' : 'var(--text-muted)',
              borderBottom: activeTab === 'ORDERS' ? '2px solid var(--primary)' : '2px solid transparent',
              backgroundColor: 'transparent',
              borderRadius: 0,
            }}
          >
            Sổ lệnh chờ ({workingOrders.length})
          </button>

          <button
            type="button"
            onClick={() => setActiveTab('EXECUTIONS')}
            style={{
              padding: '4px 10px',
              fontSize: '11.5px',
              fontWeight: activeTab === 'EXECUTIONS' ? 600 : 400,
              color: activeTab === 'EXECUTIONS' ? 'var(--primary)' : 'var(--text-muted)',
              borderBottom: activeTab === 'EXECUTIONS' ? '2px solid var(--primary)' : '2px solid transparent',
              backgroundColor: 'transparent',
              borderRadius: 0,
            }}
          >
            Lịch sử khớp ({executions.length})
          </button>
        </div>

        {/* Bulk Cancel Action Trigger */}
        {activeTab === 'ORDERS' && workingOrders.length > 0 && (
          <button
            type="button"
            onClick={() => setShowBulkCancelModal(true)}
            style={{
              display: 'flex',
              alignItems: 'center',
              gap: '4px',
              padding: '2px 8px',
              fontSize: '10.5px',
              color: 'var(--trading-down)',
              backgroundColor: 'rgba(246, 70, 93, 0.1)',
              borderRadius: 'var(--radius-xs)',
              border: '1px solid rgba(246, 70, 93, 0.3)',
            }}
          >
            <Trash2 size={11} />
            <span>Hủy tất cả (Shift+C)</span>
          </button>
        )}
      </div>

      {/* Tab Content */}
      <div style={{ flex: 1, overflowY: 'auto' }}>
        {/* POSITIONS TAB */}
        {activeTab === 'POSITIONS' && (
          <div style={{ width: '100%', minWidth: '720px' }}>
            <div
              style={{
                display: 'grid',
                gridTemplateColumns: '80px 60px 50px 75px 75px 90px 100px 110px 140px',
                padding: '6px 12px',
                fontSize: '11px',
                color: 'var(--text-muted)',
                backgroundColor: 'var(--surface-card-dark)',
                borderBottom: '1px solid var(--hairline-on-dark)',
              }}
            >
              <div>Hợp đồng</div>
              <div>Chiều</div>
              <div style={{ textAlign: 'right' }}>KL</div>
              <div style={{ textAlign: 'right' }}>Giá vốn</div>
              <div style={{ textAlign: 'right' }}>Giá TT</div>
              <div style={{ textAlign: 'center' }}>TP / SL</div>
              <div style={{ textAlign: 'right' }}>PnL (USD)</div>
              <div style={{ textAlign: 'right' }}>PnL (VND)</div>
              <div style={{ textAlign: 'center' }}>Thao tác</div>
            </div>

            {positions.length === 0 ? (
              <div style={{ padding: '24px', textAlign: 'center', color: 'var(--text-muted)', fontSize: '12px' }}>
                Hiện không có vị thế mở nào
              </div>
            ) : (
              positions.map((pos) => {
                const isProfit = pos.unrealizedPnLUSD >= 0;
                const pnlColor = isProfit ? 'var(--trading-up)' : 'var(--trading-down)';

                return (
                  <div
                    key={pos.positionId}
                    style={{
                      display: 'grid',
                      gridTemplateColumns: '80px 60px 50px 75px 75px 90px 100px 110px 140px',
                      padding: '8px 12px',
                      alignItems: 'center',
                      fontSize: '12px',
                      borderBottom: '1px solid rgba(43, 49, 57, 0.4)',
                    }}
                    className="tabular-nums"
                  >
                    <div style={{ fontWeight: 600, color: 'var(--text-on-dark)' }}>{pos.symbol}</div>
                    <div>
                      <span
                        style={{
                          padding: '2px 5px',
                          borderRadius: '2px',
                          fontSize: '10px',
                          fontWeight: 700,
                          backgroundColor: pos.side === 'LONG' ? 'rgba(14, 203, 129, 0.15)' : 'rgba(246, 70, 93, 0.15)',
                          color: pos.side === 'LONG' ? 'var(--trading-up)' : 'var(--trading-down)',
                        }}
                      >
                        {pos.side}
                      </span>
                    </div>
                    <div style={{ textAlign: 'right', fontWeight: 600 }}>{pos.quantity}</div>
                    <div style={{ textAlign: 'right' }}>{pos.avgCostPrice.toFixed(2)}</div>
                    <div style={{ textAlign: 'right' }}>{pos.marketPrice.toFixed(2)}</div>

                    {/* TP / SL Button */}
                    <div style={{ textAlign: 'center' }}>
                      <button
                        type="button"
                        onClick={() => setSelectedTPSLPosition(pos)}
                        style={{
                          padding: '2px 5px',
                          fontSize: '10px',
                          borderRadius: '2px',
                          backgroundColor: 'rgba(252, 213, 53, 0.1)',
                          color: '#fcd535',
                          border: '1px solid rgba(252, 213, 53, 0.3)',
                        }}
                      >
                        {pos.takeProfitPrice || pos.stopLossPrice
                          ? `${pos.takeProfitPrice || '-'}/${pos.stopLossPrice || '-'}`
                          : '+ TP/SL'}
                      </button>
                    </div>

                    <div style={{ textAlign: 'right', fontWeight: 700, color: pnlColor }}>
                      {isProfit ? `+${pos.unrealizedPnLUSD.toFixed(2)}` : pos.unrealizedPnLUSD.toFixed(2)}
                    </div>
                    <div style={{ textAlign: 'right', fontWeight: 700, color: pnlColor }}>
                      {isProfit ? `+${pos.unrealizedPnLVND.toLocaleString('vi-VN')}` : pos.unrealizedPnLVND.toLocaleString('vi-VN')}
                    </div>

                    {/* Actions: Partial close, Reverse, Full Close */}
                    <div style={{ display: 'flex', gap: '3px', justifyContent: 'center' }}>
                      <button
                        type="button"
                        onClick={() => onReversePosition(pos.positionId)}
                        title="Đảo chiều vị thế"
                        style={{
                          padding: '2px 4px',
                          fontSize: '10px',
                          borderRadius: '2px',
                          backgroundColor: '#2b3139',
                          color: '#fcd535',
                        }}
                      >
                        <RefreshCw size={11} />
                      </button>
                      <button
                        type="button"
                        onClick={() => onClosePosition(pos.positionId, 1)}
                        title="Đóng 1 lot"
                        style={{
                          padding: '2px 4px',
                          fontSize: '10px',
                          borderRadius: '2px',
                          backgroundColor: '#2b3139',
                          color: '#eaecef',
                        }}
                      >
                        1 Lot
                      </button>
                      <button
                        type="button"
                        onClick={() => onClosePosition(pos.positionId)}
                        style={{
                          padding: '2px 6px',
                          fontSize: '10.5px',
                          borderRadius: 'var(--radius-xs)',
                          backgroundColor: 'rgba(246, 70, 93, 0.15)',
                          color: 'var(--trading-down)',
                          border: '1px solid rgba(246, 70, 93, 0.3)',
                        }}
                      >
                        Đóng
                      </button>
                    </div>
                  </div>
                );
              })
            )}
          </div>
        )}

        {/* CLOSED POSITIONS TAB */}
        {activeTab === 'CLOSED_POSITIONS' && (
          <ClosedPositionsTab closedPositions={closedPositions} />
        )}

        {/* WORKING ORDERS TAB */}
        {activeTab === 'ORDERS' && (
          <div style={{ width: '100%', minWidth: '650px' }}>
            <div
              style={{
                display: 'grid',
                gridTemplateColumns: '90px 70px 60px 50px 75px 60px 60px 80px 80px',
                padding: '6px 12px',
                fontSize: '11px',
                color: 'var(--text-muted)',
                backgroundColor: 'var(--surface-card-dark)',
                borderBottom: '1px solid var(--hairline-on-dark)',
              }}
            >
              <div>Thời gian</div>
              <div>Mã HĐ</div>
              <div>Chiều</div>
              <div>Loại</div>
              <div style={{ textAlign: 'right' }}>Giá đặt</div>
              <div style={{ textAlign: 'right' }}>Đặt</div>
              <div style={{ textAlign: 'right' }}>Khớp</div>
              <div style={{ textAlign: 'center' }}>Trạng thái</div>
              <div style={{ textAlign: 'center' }}>Thao tác</div>
            </div>

            {workingOrders.length === 0 ? (
              <div style={{ padding: '24px', textAlign: 'center', color: 'var(--text-muted)', fontSize: '12px' }}>
                Không có lệnh chờ nào đang treo
              </div>
            ) : (
              workingOrders.map((ord) => (
                <div
                  key={ord.orderId}
                  style={{
                    display: 'grid',
                    gridTemplateColumns: '90px 70px 60px 50px 75px 60px 60px 80px 80px',
                    padding: '8px 12px',
                    alignItems: 'center',
                    fontSize: '11.5px',
                    borderBottom: '1px solid rgba(43, 49, 57, 0.4)',
                  }}
                  className="tabular-nums"
                >
                  <div style={{ color: 'var(--text-muted)' }}>{ord.createTime.split(' ')[1] || ord.createTime}</div>
                  <div style={{ fontWeight: 600, color: 'var(--text-on-dark)' }}>{ord.symbol}</div>
                  <div>
                    <span
                      style={{
                        padding: '1px 4px',
                        borderRadius: '2px',
                        fontSize: '10px',
                        fontWeight: 700,
                        backgroundColor: ord.side === 'BUY' ? 'rgba(14, 203, 129, 0.15)' : 'rgba(246, 70, 93, 0.15)',
                        color: ord.side === 'BUY' ? 'var(--trading-up)' : 'var(--trading-down)',
                      }}
                    >
                      {ord.side}
                    </span>
                  </div>
                  <div>{ord.orderType}</div>
                  <div style={{ textAlign: 'right', fontWeight: 600 }}>{ord.price.toFixed(2)}</div>
                  <div style={{ textAlign: 'right' }}>{ord.quantity}</div>
                  <div style={{ textAlign: 'right', color: 'var(--trading-up)' }}>{ord.filledQuantity}</div>
                  <div style={{ textAlign: 'center' }}>
                    <span
                      style={{
                        padding: '1px 5px',
                        borderRadius: 'var(--radius-pill)',
                        fontSize: '9.5px',
                        fontWeight: 600,
                        backgroundColor: 'var(--surface-elevated-dark)',
                        color: 'var(--primary)',
                      }}
                    >
                      {ord.status}
                    </span>
                  </div>
                  <div style={{ textAlign: 'center', display: 'flex', gap: '4px', justifyContent: 'center' }}>
                    <button
                      type="button"
                      onClick={() => setSelectedModifyOrder(ord)}
                      style={{ padding: '2px', backgroundColor: 'transparent', color: '#fcd535' }}
                      title="Sửa lệnh"
                    >
                      <Edit3 size={13} />
                    </button>
                    <button
                      type="button"
                      onClick={() => onCancelOrder(ord.orderId)}
                      style={{ padding: '2px', backgroundColor: 'transparent', color: 'var(--trading-down)' }}
                      title="Hủy lệnh này"
                    >
                      <XCircle size={13} />
                    </button>
                  </div>
                </div>
              ))
            )}
          </div>
        )}

        {/* EXECUTIONS TAB */}
        {activeTab === 'EXECUTIONS' && (
          <div style={{ width: '100%', minWidth: '500px' }}>
            <div
              style={{
                display: 'grid',
                gridTemplateColumns: '90px 70px 60px 80px 60px 70px 80px',
                padding: '6px 12px',
                fontSize: '11px',
                color: 'var(--text-muted)',
                backgroundColor: 'var(--surface-card-dark)',
                borderBottom: '1px solid var(--hairline-on-dark)',
              }}
            >
              <div>Thời gian</div>
              <div>Mã HĐ</div>
              <div>Chiều</div>
              <div style={{ textAlign: 'right' }}>Giá khớp</div>
              <div style={{ textAlign: 'right' }}>KL khớp</div>
              <div style={{ textAlign: 'right' }}>Phí (USD)</div>
              <div style={{ textAlign: 'center' }}>Mã khớp</div>
            </div>

            {executions.length === 0 ? (
              <div style={{ padding: '24px', textAlign: 'center', color: 'var(--text-muted)', fontSize: '12px' }}>
                Chưa có khớp lệnh nào trong phiên
              </div>
            ) : (
              executions.map((exec) => (
                <div
                  key={exec.execId}
                  style={{
                    display: 'grid',
                    gridTemplateColumns: '90px 70px 60px 80px 60px 70px 80px',
                    padding: '8px 12px',
                    alignItems: 'center',
                    fontSize: '11.5px',
                    borderBottom: '1px solid rgba(43, 49, 57, 0.4)',
                  }}
                  className="tabular-nums"
                >
                  <div style={{ color: 'var(--text-muted)' }}>{exec.execTime.split(' ')[1] || exec.execTime}</div>
                  <div style={{ fontWeight: 600, color: 'var(--text-on-dark)' }}>{exec.symbol}</div>
                  <div>
                    <span
                      style={{
                        padding: '1px 4px',
                        borderRadius: '2px',
                        fontSize: '10px',
                        fontWeight: 700,
                        backgroundColor: exec.side === 'BUY' ? 'rgba(14, 203, 129, 0.15)' : 'rgba(246, 70, 93, 0.15)',
                        color: exec.side === 'BUY' ? 'var(--trading-up)' : 'var(--trading-down)',
                      }}
                    >
                      {exec.side}
                    </span>
                  </div>
                  <div style={{ textAlign: 'right', fontWeight: 600, color: 'var(--text-on-dark)' }}>
                    {exec.execPrice.toFixed(2)}
                  </div>
                  <div style={{ textAlign: 'right' }}>{exec.execQty}</div>
                  <div style={{ textAlign: 'right', color: 'var(--text-muted)' }}>${exec.feeUSD.toFixed(2)}</div>
                  <div style={{ textAlign: 'center', color: 'var(--text-muted-strong)', fontSize: '10px' }}>
                    {exec.execId.substring(0, 8)}
                  </div>
                </div>
              ))
            )}
          </div>
        )}
      </div>

      {/* Render Modals */}
      {selectedModifyOrder && (
        <OrderModifyModal
          order={selectedModifyOrder}
          contract={contracts.find((c) => c.symbol === selectedModifyOrder.symbol)}
          onClose={() => setSelectedModifyOrder(null)}
          onConfirm={onModifyOrder}
        />
      )}

      {showBulkCancelModal && (
        <BulkCancelModal
          orders={orders}
          onClose={() => setShowBulkCancelModal(false)}
          onConfirm={(filter) => {
            if (filter === 'ALL') onCancelAllOrders();
            else onCancelAllOrders(filter);
          }}
        />
      )}

      {selectedTPSLPosition && (
        <PositionTPSLModal
          position={selectedTPSLPosition}
          onClose={() => setSelectedTPSLPosition(null)}
          onConfirm={onSetTPSL}
        />
      )}
    </div>
  );
};
