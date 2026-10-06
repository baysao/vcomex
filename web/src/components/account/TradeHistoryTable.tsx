'use client';

import React from 'react';
import { ExecutionRecord } from '@/types/report';
import { Activity } from 'lucide-react';

interface TradeHistoryTableProps {
  executions: ExecutionRecord[];
}

const tdStyle: React.CSSProperties = { padding: 10 };

export default function TradeHistoryTable({ executions }: TradeHistoryTableProps) {
  const totalVolume = executions.reduce((sum, item) => sum + item.matchQty, 0);
  // 07-18: `fee` là MỘT cột duy nhất trong `order_matches` — trước đây cộng
  // `mxvFeeVND + brokerFeeVND` lấy từ mock, tức bịa ra một cách chia phí không có
  // trong dữ liệu. Nay cộng đúng một cột.
  const totalFees = executions.reduce((sum, item) => sum + item.feeVND, 0);

  return (
    <div style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-lg, 8px)', padding: 20,
      color: 'var(--text-on-dark, #ffffff)',
      display: 'flex', flexDirection: 'column', gap: 16,
    }}>
      <div style={{
        display: 'flex', justifyContent: 'space-between', alignItems: 'center',
        gap: 12, flexWrap: 'wrap',
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <Activity style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
          <h2 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
            Lịch Sử Khớp Lệnh (Trade Execution Fills - HDSD 3.5.4)
          </h2>
        </div>

        {/* Aggregate Stats */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 16, fontSize: 12 }}>
          <div>
            <span style={{ color: 'var(--text-muted, #707a8a)', display: 'block' }}>Tổng Khối Lượng Khớp:</span>
            <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontSize: 14 }}>{totalVolume} Lô</span>
          </div>
          <div>
            <span style={{ color: 'var(--text-muted, #707a8a)', display: 'block' }}>Tổng Phí Phát Sinh:</span>
            <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--primary, #fcd535)', fontSize: 14 }}>
              {totalFees.toLocaleString('vi-VN')} VND
            </span>
          </div>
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
              <th style={tdStyle}>MÃ KHỚP</th>
              <th style={tdStyle}>MÃ LỆNH</th>
              <th style={tdStyle}>THỜI GIAN (MS)</th>
              <th style={tdStyle}>HỢP ĐỒNG</th>
              <th style={tdStyle}>CHIỀU</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>GIÁ KHỚP</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>KL KHỚP</th>
{/* 07-18: gộp "PHÍ MXV" + "PHÍ TVKD" thành một cột — `order_matches` chỉ có
          một cột `fee`, nên tách là bịa số. */}
          <th style={{ ...tdStyle, textAlign: 'right' }} title="Chưa tách được phí MXV và phí TVKD — bảng chỉ lưu một cột phí.">
            PHÍ (VND)
          </th>
          <th style={{ ...tdStyle, textAlign: 'right' }}>GIÁ TRỊ (USD)</th>
            </tr>
          </thead>
          <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            {executions.length === 0 ? (
              <tr>
                <td colSpan={10} style={{ padding: 32, textAlign: 'center', color: 'var(--text-muted, #707a8a)' }}>
                  Chưa có lượt khớp lệnh nào trong khoảng thời gian chọn.
                </td>
              </tr>
            ) : (
              executions.map((item) => {
                const isBuy = item.side === 'BUY';
                return (
                  <tr key={item.executionId} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                    <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{item.executionId}</td>
                    <td style={{ ...tdStyle, color: 'var(--text-muted, #707a8a)' }}>{item.orderId}</td>
                    <td style={{ ...tdStyle, color: 'var(--text-muted, #707a8a)', fontSize: 11 }}>{item.matchTime}</td>
                    <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{item.contractCode}</td>
                    <td style={{ ...tdStyle, fontWeight: 700 }}>
                      <span style={{ color: isBuy ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)' }}>
                        {item.side}
                      </span>
                    </td>
                    <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>
                      {item.matchPrice.toFixed(1)}
                    </td>
                    <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-on-dark, #ffffff)' }}>{item.matchQty}</td>
{/* 07-18: gộp 2 cột phí thành 1 — `order_matches` chỉ có
                          cột `fee`, không tách được phí MXV và phí môi giới. */}
                      <td
                        style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-muted, #707a8a)' }}
                        title="Bảng order_matches chỉ có một cột phí; chưa tách được phí MXV và phí môi giới."
                      >
                        {item.feeVND.toLocaleString('vi-VN')}
                      </td>
                      <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>
                        ${item.netValueUSD.toLocaleString('vi-VN')}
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
