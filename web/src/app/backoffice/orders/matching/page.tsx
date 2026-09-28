'use client';

import React, { useState } from 'react';

const thStyle: React.CSSProperties = { padding: 12 };

export default function RealtimeMatchingPage() {
  const [isStreaming, setIsStreaming] = useState(true);

  const matches = [
    {
      match_id: 'M-990123',
      order_id: 'ORD-1002',
      sub_account_no: '045C000123-1',
      contract_code: 'ZLEK26',
      side: 'SELL',
      quantity: 2,
      price: 62.5,
      fee: 25000,
      matched_at: '2026-09-25 14:15:30',
    },
    {
      match_id: 'M-990122',
      order_id: 'ORD-1000',
      sub_account_no: '045C000456-1',
      contract_code: 'ZCEU26',
      side: 'BUY',
      quantity: 5,
      price: 650.0,
      fee: 62500,
      matched_at: '2026-09-25 14:12:05',
    },
  ];

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <div>
          <div className="bo-crumb">
            <span>Lệnh</span>
            <span>/</span>
            <span className="bo-sub-sm">Khớp Lệnh</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', letterSpacing: '-0.3px' }}>Khớp Lệnh Real-time (Matching Stream)</h1>
          <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', marginTop: 4 }}>HDSD Section 2.5.5 - Theo dõi luồng khớp lệnh trực tiếp từ MXV Engine</p>
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          <button
            onClick={() => setIsStreaming(!isStreaming)}
            style={{
              padding: '6px 12px', borderRadius: 'var(--radius-md, 6px)',
              fontSize: 12, fontWeight: 500,
              background: isStreaming
                ? 'var(--trading-up-bg, rgba(14,203,129,0.12))'
                : 'var(--surface-elevated-dark, #2b3139)',
              color: isStreaming
                ? 'var(--trading-up, #0ecb81)'
                : 'var(--text-muted, #707a8a)',
              border: isStreaming
                ? '1px solid rgba(14,203,129,0.3)'
                : '1px solid var(--hairline-on-dark, #2b3139)',
            }}
          >
            {isStreaming ? '● WebSocket Active' : '○ Stream Paused'}
          </button>
        </div>
      </div>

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
                <th style={thStyle}>Mã Khớp (Match ID)</th>
                <th style={thStyle}>Thời Gian</th>
                <th style={thStyle}>Mã Lệnh</th>
                <th style={thStyle}>Tiểu Khoản</th>
                <th style={thStyle}>Mã CK</th>
                <th style={thStyle}>Chiều</th>
                <th style={{ ...thStyle, textAlign: 'right' }}>Khối Lượng</th>
                <th style={{ ...thStyle, textAlign: 'right' }}>Giá Khớp</th>
                <th style={{ ...thStyle, textAlign: 'right' }}>Phí Khớp</th>
              </tr>
            </thead>
            <tbody style={{ fontFamily: 'var(--font-mono)' }}>
              {matches.map((m) => (
                <tr key={m.match_id} style={{ borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td style={{ ...thStyle, fontWeight: 500, color: 'var(--primary, #fcd535)' }}>{m.match_id}</td>
                  <td className="tabular-nums" style={{ ...thStyle, color: 'var(--text-muted, #707a8a)' }}>{m.matched_at}</td>
                  <td style={{ ...thStyle, color: 'var(--text-body, #eaecef)' }}>{m.order_id}</td>
                  <td style={thStyle}>{m.sub_account_no}</td>
                  <td style={{ ...thStyle, fontWeight: 600, color: 'var(--text-on-dark, #ffffff)' }}>{m.contract_code}</td>
                  <td style={thStyle}>
                    <span style={{
                      display: 'inline-block', padding: '2px 8px', borderRadius: 'var(--radius-sm, 4px)',
                      fontSize: 10, fontWeight: 700,
                      background: m.side === 'BUY'
                        ? 'var(--trading-up-bg, rgba(14,203,129,0.12))'
                        : 'var(--trading-down-bg, rgba(246,70,93,0.12))',
                      color: m.side === 'BUY' ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)',
                      border: m.side === 'BUY' ? '1px solid rgba(14,203,129,0.3)' : '1px solid rgba(246,70,93,0.3)',
                    }}>
                      {m.side}
                    </span>
                  </td>
                  <td className="tabular-nums" style={{ ...thStyle, textAlign: 'right', fontWeight: 600, color: 'var(--text-on-dark, #ffffff)' }}>{m.quantity}</td>
                  <td className="tabular-nums" style={{ ...thStyle, textAlign: 'right', color: 'var(--trading-up, #0ecb81)' }}>{m.price.toFixed(2)}</td>
                  <td className="tabular-nums" style={{ ...thStyle, textAlign: 'right', color: 'var(--text-muted, #707a8a)' }}>{m.fee.toLocaleString('vi-VN')} VND</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
