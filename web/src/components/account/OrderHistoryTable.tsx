'use client';

import React, { useState } from 'react';
import { OrderAuditRecord } from '@/types/report';
import { ListFilter, ChevronDown, ChevronRight, Clock } from 'lucide-react';

interface OrderHistoryTableProps {
  orders: OrderAuditRecord[];
}

const tdStyle: React.CSSProperties = { padding: 10 };

function statusBadgeStyle(status: string): React.CSSProperties {
  const base: React.CSSProperties = {
    display: 'inline-block', padding: '2px 8px', borderRadius: 'var(--radius-sm, 4px)',
    fontSize: 10, fontWeight: 700,
  };
  switch (status) {
    case 'FILLED':
      return { ...base, background: 'var(--trading-up-bg, rgba(14,203,129,0.12))', color: 'var(--trading-up, #0ecb81)' };
    case 'PARTIAL_FILLED':
    case 'PENDING':
    case 'APPROVED':
    case 'SENT':
      return { ...base, background: 'rgba(252,213,53,0.12)', color: 'var(--primary, #fcd535)' };
    case 'REJECTED':
      return { ...base, background: 'var(--trading-down-bg, rgba(246,70,93,0.12))', color: 'var(--trading-down, #f6465d)' };
    default:
      return { ...base, background: 'var(--surface-elevated-dark, #2b3139)', color: 'var(--text-muted, #707a8a)' };
  }
}

export default function OrderHistoryTable({ orders }: OrderHistoryTableProps) {
  const [statusFilter, setStatusFilter] = useState<string>('ALL');
  const [expandedOrderId, setExpandedOrderId] = useState<string | null>(null);

  const filtered = orders.filter((ord) => {
    if (statusFilter === 'ALL') return true;
    return ord.status === statusFilter;
  });

  // 07-18: nhãn theo đúng từ khoá DB, không gộp trạng thái. Trước đây
    // 'SENT'/'PENDING' bị đổi thành 'Đã Khớp' — investor thấy lệnh chưa khớp
    // nhưng bị báo đã khớp.
    const ORDER_STATUS_LABELS: Record<string, string> = {
      PENDING: 'Chờ Duyệt',
      APPROVED: 'Đã Duyệt',
      SENT: 'Đã Gửi Sàn',
      PARTIAL_FILLED: 'Khớp Một Phần',
      FILLED: 'Đã Khớp',
      CANCELED: 'Đã Hủy',
      REJECTED: 'Từ Chối',
      EXPIRED: 'Hết Hạn',
    };

    const getStatusBadge = (status: string) => {
      const label = ORDER_STATUS_LABELS[status] ?? status;
      return <span style={statusBadgeStyle(status)}>{label}</span>;
    };

  const toggleExpand = (id: string) => {
    setExpandedOrderId((prev) => (prev === id ? null : id));
  };

  return (
    <div style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-lg, 8px)', padding: 20,
      color: 'var(--text-on-dark, #ffffff)',
      display: 'flex', flexDirection: 'column', gap: 16,
    }}>
      <div style={{
        display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <ListFilter style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
          <h2 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
            Lịch Sử Đặt Lệnh Chi Tiết (Order Audit History - HDSD 3.5.3)
          </h2>
        </div>

        <div>
          <select
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
            style={{
              padding: '6px 12px', fontSize: 12,
              color: 'var(--text-on-dark, #ffffff)',
              background: 'var(--canvas-dark, #0b0e11)',
              border: '1px solid var(--hairline-on-dark, #2b3139)',
              borderRadius: 'var(--radius-md, 6px)',
            }}
          >
            <option value="ALL">Tất cả Trạng Thái Lệnh</option>
            {Object.entries(ORDER_STATUS_LABELS).map(([value, label]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </select>
        </div>
      </div>

      <div style={{ overflowX: 'auto' }}>
        <table style={{ width: '100%', textAlign: 'left', fontSize: 12, borderCollapse: 'collapse' }}>
          <thead>
            <tr style={{
              background: 'var(--canvas-dark, #0b0e11)',
              color: 'var(--text-muted, #707a8a)',
              borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
            }}>
              <th style={{ ...tdStyle, width: 32 }}></th>
              <th style={tdStyle}>MÃ LỆNH</th>
              <th style={tdStyle}>THỜI GIAN</th>
              <th style={tdStyle}>HỢP ĐỒNG</th>
              <th style={tdStyle}>CHIỀU</th>
              <th style={tdStyle}>LOẠI LỆNH</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>GIÁ ĐẶT</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>SL ĐẶT</th>
              <th style={{ ...tdStyle, textAlign: 'center' }}>TRẠNG THÁI</th>
            </tr>
          </thead>
          <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            {filtered.length === 0 ? (
              <tr>
                <td colSpan={9} style={{ padding: 32, textAlign: 'center', color: 'var(--text-muted, #707a8a)' }}>
                  Không tìm thấy lịch sử đặt lệnh nào.
                </td>
              </tr>
            ) : (
              filtered.map((item) => {
                const isExpanded = expandedOrderId === item.orderId;
                const isBuy = item.side === 'BUY';
                return (
                  <React.Fragment key={item.orderId}>
                    <tr
                      onClick={() => toggleExpand(item.orderId)}
                      style={{
                        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
                        cursor: 'pointer',
                      }}
                    >
                      <td style={{ ...tdStyle, textAlign: 'center' }}>
                        {isExpanded ? (
                          <ChevronDown style={{ width: 16, height: 16, color: 'var(--primary, #fcd535)' }} />
                        ) : (
                          <ChevronRight style={{ width: 16, height: 16, color: 'var(--text-muted, #707a8a)' }} />
                        )}
                      </td>
                      <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{item.orderId}</td>
                      <td style={{ ...tdStyle, color: 'var(--text-muted, #707a8a)', fontSize: 11 }}>{item.time}</td>
                      <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{item.contractCode}</td>
                      <td style={{ ...tdStyle, fontWeight: 700 }}>
                        <span style={{ color: isBuy ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)' }}>
                          {item.side}
                        </span>
                      </td>
                      <td style={{ ...tdStyle, fontWeight: 600, color: 'var(--primary, #fcd535)' }}>{item.orderType}</td>
                      <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>
                        {item.price.toFixed(1)}
                      </td>
                      <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-on-dark, #ffffff)' }}>{item.quantity}</td>
                      <td style={{ ...tdStyle, textAlign: 'center' }}>{getStatusBadge(item.status)}</td>
                    </tr>

                    {/* Timeline Audit Detail Row */}
                    {isExpanded && (
                      <tr style={{ background: 'var(--canvas-dark, #0b0e11)', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                        <td colSpan={9} style={{ padding: '16px 16px 16px 48px', display: 'flex', flexDirection: 'column', gap: 8 }}>
                          <div style={{ fontSize: 12, fontWeight: 700, color: 'var(--primary, #fcd535)', display: 'flex', alignItems: 'center', marginBottom: 8 }}>
                            <Clock style={{ width: 14, height: 14, marginRight: 4 }} /> Audit Trail Lịch Sử Lệnh: {item.orderId}
                          </div>
                          <div style={{ display: 'flex', flexDirection: 'column', gap: 6, borderLeft: '2px solid var(--hairline-on-dark, #2b3139)', paddingLeft: 12 }}>
                            {item.timeline.map((tl, idx) => (
                              <div key={idx} style={{ display: 'flex', alignItems: 'center', gap: 12, fontSize: 11 }}>
                                <span style={{ fontFamily: 'var(--font-mono)', color: 'var(--text-muted, #707a8a)' }}>{tl.time}</span>
                                <span style={{
                                  padding: '2px 6px', borderRadius: 'var(--radius-sm, 4px)',
                                  background: 'var(--surface-elevated-dark, #2b3139)',
                                  fontWeight: 700, color: 'var(--text-on-dark, #ffffff)',
                                }}>
                                  {tl.status}
                                </span>
                                <span style={{ color: 'var(--text-body, #eaecef)' }}>{tl.note}</span>
                              </div>
                            ))}
                          </div>
                        </td>
                      </tr>
                    )}
                  </React.Fragment>
                );
              })
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
