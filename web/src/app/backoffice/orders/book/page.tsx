'use client';

import React, { useState } from 'react';

const cardStyle: React.CSSProperties = {
  background: 'var(--surface-card-dark, #1e2329)',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-lg, 8px)', padding: 20,
};

const h2Style: React.CSSProperties = {
  fontSize: 12, fontWeight: 600, textTransform: 'uppercase', letterSpacing: '0.5px',
  marginBottom: 12, display: 'flex', alignItems: 'center', justifyContent: 'space-between',
};

const tdStyle: React.CSSProperties = { padding: 8 };

export default function OrderBookPage() {
  const [contractCode, setContractCode] = useState('ZCEU26');

  const bids = [
    { price: 650.0, qty: 15, orders: 3 },
    { price: 649.75, qty: 22, orders: 5 },
    { price: 649.5, qty: 40, orders: 8 },
    { price: 649.25, qty: 10, orders: 2 },
    { price: 649.0, qty: 65, orders: 12 },
  ];

  const asks = [
    { price: 650.25, qty: 18, orders: 4 },
    { price: 650.5, qty: 30, orders: 6 },
    { price: 650.75, qty: 25, orders: 4 },
    { price: 651.0, qty: 50, orders: 9 },
    { price: 651.25, qty: 80, orders: 14 },
  ];

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <div>
          <div className="bo-crumb">
            <span>Lệnh</span>
            <span>/</span>
            <span className="bo-sub-sm">Sổ Lệnh</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', letterSpacing: '-0.3px' }}>Sổ Lệnh Thị Trường (Order Book - DOM L2)</h1>
          <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', marginTop: 4 }}>HDSD Section 2.5.6 - Xem độ sâu thị trường chi tiết cho hợp đồng</p>
        </div>
        <div>
          <input
            type="text"
            value={contractCode}
            onChange={(e) => setContractCode(e.target.value.toUpperCase())}
            style={{
              padding: '6px 12px', fontSize: 12,
              color: 'var(--primary, #fcd535)', fontFamily: 'var(--font-mono)', fontWeight: 700,
            }}
          />
        </div>
      </div>

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(320px, 1fr))', gap: 24 }}>
        {/* Bids */}
        <div style={cardStyle}>
          <h2 style={{ ...h2Style, color: 'var(--trading-up, #0ecb81)' }}>
            <span>Dư Mua (Bids)</span>
            <span style={{ fontSize: 10, color: 'var(--text-muted, #707a8a)' }}>Tổng: 152 lô</span>
          </h2>
          <table style={{ width: '100%', textAlign: 'left', fontSize: 12, color: 'var(--text-body, #eaecef)', borderCollapse: 'collapse' }}>
            <thead style={{
              background: 'var(--surface-elevated-dark, #2b3139)',
              color: 'var(--text-muted-strong, #929aa5)', fontWeight: 600,
              borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
            }}>
              <tr>
                <th style={tdStyle}>Giá Mua</th>
                <th style={{ ...tdStyle, textAlign: 'right' }}>Khối Lượng</th>
                <th style={{ ...tdStyle, textAlign: 'right' }}>Số Lệnh</th>
              </tr>
            </thead>
            <tbody style={{ fontFamily: 'var(--font-mono)' }}>
              {bids.map((b, idx) => (
                <tr key={idx} style={{ borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td className="tabular-nums" style={{ ...tdStyle, fontWeight: 700, color: 'var(--trading-up, #0ecb81)' }}>{b.price.toFixed(2)}</td>
                  <td className="tabular-nums" style={{ ...tdStyle, textAlign: 'right', fontWeight: 600, color: 'var(--text-on-dark, #ffffff)' }}>{b.qty}</td>
                  <td className="tabular-nums" style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-muted, #707a8a)' }}>{b.orders}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {/* Asks */}
        <div style={cardStyle}>
          <h2 style={{ ...h2Style, color: 'var(--trading-down, #f6465d)' }}>
            <span>Dư Bán (Asks)</span>
            <span style={{ fontSize: 10, color: 'var(--text-muted, #707a8a)' }}>Tổng: 203 lô</span>
          </h2>
          <table style={{ width: '100%', textAlign: 'left', fontSize: 12, color: 'var(--text-body, #eaecef)', borderCollapse: 'collapse' }}>
            <thead style={{
              background: 'var(--surface-elevated-dark, #2b3139)',
              color: 'var(--text-muted-strong, #929aa5)', fontWeight: 600,
              borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
            }}>
              <tr>
                <th style={tdStyle}>Giá Bán</th>
                <th style={{ ...tdStyle, textAlign: 'right' }}>Khối Lượng</th>
                <th style={{ ...tdStyle, textAlign: 'right' }}>Số Lệnh</th>
              </tr>
            </thead>
            <tbody style={{ fontFamily: 'var(--font-mono)' }}>
              {asks.map((a, idx) => (
                <tr key={idx} style={{ borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td className="tabular-nums" style={{ ...tdStyle, fontWeight: 700, color: 'var(--trading-down, #f6465d)' }}>{a.price.toFixed(2)}</td>
                  <td className="tabular-nums" style={{ ...tdStyle, textAlign: 'right', fontWeight: 600, color: 'var(--text-on-dark, #ffffff)' }}>{a.qty}</td>
                  <td className="tabular-nums" style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-muted, #707a8a)' }}>{a.orders}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
