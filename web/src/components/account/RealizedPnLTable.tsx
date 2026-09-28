'use client';

import React from 'react';
import { RealizedPnLEntry } from '@/types/report';
import { TrendingUp } from 'lucide-react';

interface RealizedPnLTableProps {
  pnls: RealizedPnLEntry[];
}

const tdStyle: React.CSSProperties = { padding: 10 };

function pnlColor(value: number): string {
  return value >= 0 ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)';
}

export default function RealizedPnLTable({ pnls }: RealizedPnLTableProps) {
  const totalNetPnLVND = pnls.reduce((sum, item) => sum + item.netPnLVND, 0);
  const totalGrossPnLUSD = pnls.reduce((sum, item) => sum + item.grossPnLUSD, 0);
  const totalFeesVND = pnls.reduce((sum, item) => sum + item.totalFeeVND, 0);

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
          <TrendingUp style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
          <h2 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
            Báo Cáo Lãi / Lỗ Đã Thực Hiện (Realized PnL Report - HDSD 3.5.5)
          </h2>
        </div>

        {/* Total Summary */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 16, fontSize: 12 }}>
          <div>
            <span style={{ color: 'var(--text-muted, #707a8a)', display: 'block' }}>Tổng Lãi/Lỗ Thô:</span>
            <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, fontSize: 14, color: pnlColor(totalGrossPnLUSD) }}>
              {totalGrossPnLUSD >= 0 ? '+' : ''}${totalGrossPnLUSD.toLocaleString('vi-VN')} USD
            </span>
          </div>
          <div>
            <span style={{ color: 'var(--text-muted, #707a8a)', display: 'block' }}>Lãi / Lỗ Ròng (Net PnL):</span>
            <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, fontSize: 14, color: pnlColor(totalNetPnLVND) }}>
              {totalNetPnLVND >= 0 ? '+' : ''}
              {totalNetPnLVND.toLocaleString('vi-VN')} VND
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
              <th style={tdStyle}>MÃ HỢP ĐỒNG</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>KL ĐÃ ĐÓNG</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>GIÁ MỞ TB</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>GIÁ ĐÓNG TB</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>LÃI / LỖ THÔ (USD)</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>LÃI / LỖ THÔ (VND)</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>TỔNG PHÍ &amp; THUẾ (VND)</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>LÃI / LỖ RÒNG (VND)</th>
            </tr>
          </thead>
          <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            {pnls.length === 0 ? (
              <tr>
                <td colSpan={8} style={{ padding: 32, textAlign: 'center', color: 'var(--text-muted, #707a8a)' }}>
                  Chưa có vị thế nào được đóng trong kỳ báo cáo.
                </td>
              </tr>
            ) : (
              pnls.map((item) => (
                <tr key={item.contractCode} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{item.contractCode}</td>
                  <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-on-dark, #ffffff)' }}>{item.totalClosedQty} Lô</td>
                  <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-body, #eaecef)' }}>
                    {item.avgOpenPrice.toFixed(1)}
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-body, #eaecef)' }}>
                    {item.avgClosePrice.toFixed(1)}
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 700, color: pnlColor(item.grossPnLUSD) }}>
                    {item.grossPnLUSD >= 0 ? '+' : ''}${item.grossPnLUSD.toLocaleString('vi-VN')}
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 700, color: pnlColor(item.grossPnLVND) }}>
                    {item.grossPnLVND >= 0 ? '+' : ''}
                    {item.grossPnLVND.toLocaleString('vi-VN')}
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-muted, #707a8a)' }}>
                    {item.totalFeeVND.toLocaleString('vi-VN')}
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 700, fontSize: 14, color: pnlColor(item.netPnLVND) }}>
                    {item.netPnLVND >= 0 ? '+' : ''}
                    {item.netPnLVND.toLocaleString('vi-VN')}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
