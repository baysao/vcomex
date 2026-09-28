'use client';

import React from 'react';
import { ClosedPosition } from '@/types/trading';

interface ClosedPositionsTabProps {
  closedPositions: ClosedPosition[];
}

const tdStyle: React.CSSProperties = { padding: 8 };

export default function ClosedPositionsTab({ closedPositions }: ClosedPositionsTabProps) {
  const totalNetRealizedVND = closedPositions.reduce(
    (acc, pos) => acc + (pos.realizedPnLVND - pos.taxVND),
    0
  );

  const isProfit = totalNetRealizedVND >= 0;

  return (
    <div style={{ width: '100%', fontSize: 12 }}>
      {/* Header Summary */}
      <div style={{
        padding: 12, background: 'var(--canvas-dark, #0b0e11)',
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
        display: 'flex', justifyContent: 'space-between', alignItems: 'center', fontSize: 12,
      }}>
        <span style={{ color: 'var(--text-muted-strong, #929aa5)' }}>
          Tổng Vị Thế Đã Tất Toán Trong Ngày:{' '}
          <strong className="tabular-nums" style={{ color: 'var(--text-on-dark, #ffffff)' }}>{closedPositions.length}</strong>
        </span>
        <div>
          <span style={{ color: 'var(--text-muted-strong, #929aa5)' }}>
            Tổng Lãi/Lỗ Thực Hiện Ròng (Net Realized PnL):{' '}
            <strong
              className="tabular-nums"
              style={{
                fontFamily: 'var(--font-mono)', fontSize: 14,
                color: isProfit ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)',
              }}
            >
              {isProfit ? '+' : ''}
              {totalNetRealizedVND.toLocaleString('vi-VN')} VND
            </strong>
          </span>
        </div>
      </div>

      {/* Closed Positions Table */}
      <div style={{ overflowX: 'auto' }}>
        <table style={{ width: '100%', textAlign: 'left', borderCollapse: 'collapse' }}>
          <thead>
            <tr style={{
              background: 'var(--surface-elevated-dark, #2b3139)',
              color: 'var(--text-muted, #707a8a)',
              borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', fontSize: 11,
            }}>
              <th style={tdStyle}>MÃ HĐ</th>
              <th style={tdStyle}>CHIỀU</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>SL ĐÓNG</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>GIÁ MỞ TB</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>GIÁ ĐÓNG TB</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>PHÍ USD</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>THUẾ VND</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>LÃI/LỖ THỰC HIỆN</th>
              <th style={{ ...tdStyle, textAlign: 'center' }}>THỜI GIAN ĐÓNG</th>
            </tr>
          </thead>
          <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            {closedPositions.length === 0 ? (
              <tr>
                <td colSpan={9} style={{ padding: 32, textAlign: 'center', color: 'var(--text-muted, #707a8a)' }}>
                  Chưa có vị thế đóng trong phiên giao dịch hôm nay.
                </td>
              </tr>
            ) : (
              closedPositions.map((pos) => {
                const posProfit = pos.realizedPnLVND >= 0;
                const isLong = pos.side === 'LONG';
                return (
                  <tr key={pos.closedId} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                    <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{pos.symbol}</td>
                    <td style={{
                      ...tdStyle, fontWeight: 700,
                      color: isLong ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)',
                    }}>
                      {pos.side}
                    </td>
                    <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 700 }}>{pos.quantity}</td>
                    <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-body, #eaecef)' }}>{pos.avgOpenPrice}</td>
                    <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--primary, #fcd535)' }}>{pos.avgClosePrice}</td>
                    <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-muted-strong, #929aa5)' }}>${pos.feeUSD}</td>
                    <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-muted-strong, #929aa5)' }}>{pos.taxVND.toLocaleString('vi-VN')}</td>
                    <td style={{
                      ...tdStyle, textAlign: 'right', fontWeight: 700,
                      color: posProfit ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)',
                    }}>
                      {posProfit ? '+' : ''}
                      {pos.realizedPnLVND.toLocaleString('vi-VN')} VND (${pos.realizedPnLUSD})
                    </td>
                    <td style={{ ...tdStyle, textAlign: 'center', color: 'var(--text-muted, #707a8a)', fontSize: 11 }}>
                      {pos.closeTime}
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
