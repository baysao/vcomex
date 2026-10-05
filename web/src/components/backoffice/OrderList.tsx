'use client';

import React from 'react';

import { fmtMoney } from '@/lib/ordersApi';

interface OrderListProps {
  orders: any[];
  onApprove?: (orderId: string) => void;
  onReject?: (orderId: string) => void;
  onCancel?: (orderId: string) => void;
  currentUserId?: string;
}

const thStyle: React.CSSProperties = { padding: 12 };

const pillStyle = (bg: string, color: string, border: string): React.CSSProperties => ({
  display: 'inline-block', padding: '2px 8px', borderRadius: 'var(--radius-sm, 4px)',
  fontSize: 10, fontWeight: 700, background: bg, color, border: `1px solid ${border}`,
});

const smallBtnStyle: React.CSSProperties = {
  padding: '4px 8px', borderRadius: 'var(--radius-sm, 4px)',
  fontSize: 11, fontWeight: 500, color: '#ffffff', margin: '0 4px',
};

function statusPill(status: string): React.CSSProperties {
  if (status === 'PENDING') return pillStyle('rgba(245,172,55,0.12)', 'var(--trading-ref, #f5ac37)', 'rgba(245,172,55,0.3)');
  if (status === 'APPROVED' || status === 'SENT') return pillStyle('rgba(59,130,246,0.12)', 'var(--info, #3b82f6)', 'rgba(59,130,246,0.3)');
  if (status === 'FILLED') return pillStyle('var(--trading-up-bg, rgba(14,203,129,0.12))', 'var(--trading-up, #0ecb81)', 'rgba(14,203,129,0.3)');
  return pillStyle('var(--trading-down-bg, rgba(246,70,93,0.12))', 'var(--trading-down, #f6465d)', 'rgba(246,70,93,0.3)');
}

export default function OrderList({ orders, onApprove, onReject, onCancel, currentUserId = '1002' }: OrderListProps) {
  return (
    <div style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-lg, 8px)', overflow: 'hidden',
    }}>
      <div style={{ overflowX: 'auto' }}>
        <table style={{ width: '100%', textAlign: 'left', fontSize: 12, color: 'var(--text-body, #eaecef)', borderCollapse: 'collapse' }}>
          <thead style={{
            background: 'var(--surface-elevated-dark, #2b3139)',
            color: 'var(--text-muted-strong, #929aa5)', fontWeight: 600,
            textTransform: 'uppercase', letterSpacing: '0.5px',
            borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
          }}>
            <tr>
              <th style={thStyle}>Mã Lệnh</th>
              <th style={thStyle}>Tiểu Khoản</th>
              <th style={thStyle}>Mã CK</th>
              <th style={thStyle}>Chiều</th>
              <th style={thStyle}>Loại</th>
              <th style={{ ...thStyle, textAlign: 'right' }}>Khối Lượng</th>
              <th style={{ ...thStyle, textAlign: 'right' }}>Giá Đặt</th>
              <th style={{ ...thStyle, textAlign: 'center' }}>Trạng Thái</th>
              <th style={thStyle}>Maker</th>
              <th style={{ ...thStyle, textAlign: 'center' }}>Thao Tác</th>
            </tr>
          </thead>
          <tbody style={{ fontFamily: 'var(--font-mono)' }}>
            {orders.length === 0 ? (
              <tr>
                <td colSpan={10} style={{ padding: 32, textAlign: 'center', color: 'var(--text-muted, #707a8a)', fontStyle: 'italic' }}>
                  Không có lệnh nào trong danh sách
                </td>
              </tr>
            ) : (
              orders.map((o) => {
                const isSelf = o.maker_id === currentUserId;
                return (
                  <tr key={o.order_id} style={{ borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                    <td style={{ ...thStyle, fontWeight: 500, color: 'var(--text-on-dark, #ffffff)' }}>{o.order_id}</td>
                    <td style={thStyle}>{o.sub_account_no}</td>
                    <td style={{ ...thStyle, fontWeight: 600, color: 'var(--primary, #fcd535)' }}>{o.contract_code}</td>
                    <td style={thStyle}>
                      <span style={o.side === 'BUY'
                        ? pillStyle('var(--trading-up-bg, rgba(14,203,129,0.12))', 'var(--trading-up, #0ecb81)', 'rgba(14,203,129,0.3)')
                        : pillStyle('var(--trading-down-bg, rgba(246,70,93,0.12))', 'var(--trading-down, #f6465d)', 'rgba(246,70,93,0.3)')}>
                        {o.side}
                      </span>
                    </td>
                    <td style={{ ...thStyle, color: 'var(--text-muted, #707a8a)' }}>{o.order_type}</td>
                    <td className="tabular-nums" style={{ ...thStyle, textAlign: 'right', fontWeight: 600, color: 'var(--text-on-dark, #ffffff)' }}>{o.quantity}</td>
                    <td className="tabular-nums" style={{ ...thStyle, textAlign: 'right', color: 'var(--text-body, #eaecef)' }}>
                      {o.order_type === 'MKT' ? 'MKT' : fmtMoney(String(o.price ?? ''))}
                    </td>
                    <td style={{ ...thStyle, textAlign: 'center' }}>
                      <span style={statusPill(o.status)}>
                        {o.status}
                      </span>
                    </td>
                    <td style={{ ...thStyle, color: 'var(--text-muted, #707a8a)' }}>{o.maker_id}</td>
                    <td style={{ ...thStyle, textAlign: 'center' }}>
                      {o.status === 'PENDING' && onApprove && (
                        <button
                          disabled={isSelf}
                          onClick={() => onApprove(o.order_id)}
                          title={isSelf ? 'Không thể tự duyệt lệnh chính mình tạo (SoD)' : 'Duyệt Lệnh'}
                          style={{
                            ...smallBtnStyle,
                            background: isSelf ? 'var(--surface-elevated-dark, #2b3139)' : 'var(--trading-up, #0ecb81)',
                            color: isSelf ? 'var(--text-muted, #707a8a)' : '#ffffff',
                            border: isSelf ? '1px solid var(--hairline-on-dark, #2b3139)' : 'none',
                            cursor: isSelf ? 'not-allowed' : 'pointer',
                          }}
                        >
                          Duyệt
                        </button>
                      )}
                      {o.status === 'PENDING' && onReject && (
                        <button
                          disabled={isSelf}
                          onClick={() => onReject(o.order_id)}
                          title={isSelf ? 'Không thể tự từ chối lệnh chính mình tạo (SoD)' : 'Từ Chối'}
                          style={{
                            ...smallBtnStyle,
                            background: isSelf ? 'var(--surface-elevated-dark, #2b3139)' : 'var(--trading-down, #f6465d)',
                            color: isSelf ? 'var(--text-muted, #707a8a)' : '#ffffff',
                            border: isSelf ? '1px solid var(--hairline-on-dark, #2b3139)' : 'none',
                            cursor: isSelf ? 'not-allowed' : 'pointer',
                          }}
                        >
                          Từ Chối
                        </button>
                      )}
                      {(o.status === 'SENT' || o.status === 'PARTIAL_FILLED') && onCancel && (
                        <button
                          onClick={() => onCancel(o.order_id)}
                          style={{ ...smallBtnStyle, background: '#b45309', color: '#ffffff' }}
                        >
                          Hủy Lệnh
                        </button>
                      )}
                    </td>
                  </tr>
                );
              })
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
