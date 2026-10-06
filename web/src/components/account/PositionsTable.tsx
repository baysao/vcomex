'use client';

import React from 'react';
import type { OpenPosition } from '@/lib/reportApi';

interface PositionsTableProps {
  positions: OpenPosition[];
}

// PositionsTable — 07-19: vị thế đang mở, suy ra từ `order_matches`.
//
// CỐ Ý KHÔNG CÓ CỘT LÃI/LỖ. Công thức P&L nhân với hệ số nhân (`Multiplier`), mà
// `commodities.contract_size` hiện rỗng nên chưa có hệ số. Điền 0 vào đây là hiển thị
// sai cho nhà đầu tư — đúng dạng lỗi `SENT` bị hiện "Đã Khớp" ở `07-18`.
const thStyle: React.CSSProperties = {
  padding: '8px 10px', textAlign: 'left', fontSize: 11, fontWeight: 700,
  color: 'var(--text-muted, #707a8a)', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
  whiteSpace: 'nowrap',
};
const tdStyle: React.CSSProperties = {
  padding: '8px 10px', fontSize: 12,
  borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', whiteSpace: 'nowrap',
};
const numStyle: React.CSSProperties = { ...tdStyle, textAlign: 'right', fontVariantNumeric: 'tabular-nums' };

const fmtInt = (n: number): string => new Intl.NumberFormat('vi-VN').format(n);
const fmtMoney = (n: number): string => `${fmtInt(n)} VND`;

export default function PositionsTable({ positions }: PositionsTableProps) {
  if (positions.length === 0) {
    return (
      <div style={{ padding: 16, fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
        Chưa có vị thế đang mở. Mọi lệnh đã khớp đều được đóng.
      </div>
    );
  }

  return (
    <div style={{ overflowX: 'auto' }}>
      <table style={{ width: '100%', borderCollapse: 'collapse' }}>
        <thead>
          <tr>
            <th style={thStyle}>HỢP ĐỒNG</th>
            <th style={thStyle}>CHIỀU</th>
            <th style={{ ...thStyle, textAlign: 'right' }}>KHỐI LƯỢNG</th>
            <th style={{ ...thStyle, textAlign: 'right' }}>GIÁ VỐN BQ</th>
            <th style={{ ...thStyle, textAlign: 'right' }}>PHÍ ĐÃ TRẢ</th>
          </tr>
        </thead>
        <tbody>
          {positions.map((p, i) => (
            <tr key={`${p.contractCode}-${p.side}-${i}`}>
              <td style={{ ...tdStyle, fontWeight: 700 }}>{p.contractCode}</td>
              <td style={tdStyle}>
                <span
                  style={{
                    display: 'inline-block', padding: '2px 8px', borderRadius: 4,
                    fontSize: 10, fontWeight: 700,
                    background: p.side === 'BUY'
                      ? 'var(--trading-up-bg, rgba(14,203,129,0.12))'
                      : 'var(--trading-down-bg, rgba(246,70,93,0.12))',
                    color: p.side === 'BUY'
                      ? 'var(--trading-up, #0ecb81)'
                      : 'var(--trading-down, #f6465d)',
                  }}
                >
                  {p.side === 'BUY' ? 'MUA (LONG)' : 'BÁN (SHORT)'}
                </span>
              </td>
              <td style={numStyle}>{fmtInt(p.quantity)}</td>
              <td style={numStyle}>{fmtInt(p.avgCostPrice)}</td>
              <td style={numStyle}>{fmtMoney(p.totalFeeVND)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}