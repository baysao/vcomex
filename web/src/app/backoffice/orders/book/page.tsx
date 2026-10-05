'use client';

import React, { useCallback, useEffect, useState } from 'react';

import { listOrders, errText, fmtMoney } from '@/lib/ordersApi';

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

interface BookLevel {
  price: string;
  qty: number;
  orders: number;
}

// So sánh chuỗi số thập phân KHÔNG qua Number (Rule #1) — chỉ dùng để sắp xếp.
function cmpDecimal(a: string, b: string): number {
  const negA = a.startsWith('-');
  const negB = b.startsWith('-');
  if (negA !== negB) return negA ? -1 : 1;
  const [ia, fa = ''] = (negA ? a.slice(1) : a).split('.');
  const [ib, fb = ''] = (negB ? b.slice(1) : b).split('.');
  const sign = negA ? -1 : 1;
  if (ia.length !== ib.length) return sign * (ia.length - ib.length);
  if (ia !== ib) return (ia < ib ? -1 : 1) * sign;
  const maxLen = Math.max(fa.length, fb.length);
  const fa2 = fa.padEnd(maxLen, '0');
  const fb2 = fb.padEnd(maxLen, '0');
  if (fa2 === fb2) return 0;
  return (fa2 < fb2 ? -1 : 1) * sign;
}

export default function OrderBookPage() {
  const [contractCode, setContractCode] = useState('ZCEU26');
  const [bids, setBids] = useState<BookLevel[]>([]);
  const [asks, setAsks] = useState<BookLevel[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [errorMsg, setErrorMsg] = useState('');

  // DOM L2 gộp từ lệnh broker đang chờ khớp của hợp đồng — GET /broker-orders.
  const load = useCallback(async (contract: string) => {
    setIsLoading(true);
    try {
      const { orders } = await listOrders({ contract_code: contract, limit: 1000 });
      const RESTING = new Set(['PENDING', 'APPROVED', 'SENT', 'PARTIAL_FILLED']);
      const buy = new Map<string, { qty: number; count: number }>();
      const sell = new Map<string, { qty: number; count: number }>();
      for (const o of orders) {
        if (!RESTING.has(o.status) || o.order_type === 'MKT') continue;
        const book = o.side === 'BUY' ? buy : sell;
        const cur = book.get(o.price) ?? { qty: 0, count: 0 };
        book.set(o.price, { qty: cur.qty + o.quantity, count: cur.count + 1 });
      }
      const toLevels = (m: Map<string, { qty: number; count: number }>, desc: boolean): BookLevel[] =>
        Array.from(m.entries())
          .map(([price, v]) => ({ price, qty: v.qty, orders: v.count }))
          .sort((a, b) => (desc ? cmpDecimal(b.price, a.price) : cmpDecimal(a.price, b.price)));
      setBids(toLevels(buy, true));
      setAsks(toLevels(sell, false));
      setErrorMsg('');
    } catch (err) {
      setErrorMsg(errText(err));
    } finally {
      setIsLoading(false);
    }
  }, []);

  // Debounce 400ms khi người dùng gõ mã hợp đồng.
  useEffect(() => {
    const t = setTimeout(() => load(contractCode.trim()), 400);
    return () => clearTimeout(t);
  }, [contractCode, load]);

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

      {errorMsg && (
        <div style={{
          padding: 16, borderRadius: 'var(--radius-lg, 8px)', fontSize: 13, fontWeight: 500,
          background: 'var(--trading-down-bg, rgba(246,70,93,0.12))',
          border: '1px solid rgba(246,70,93,0.3)', color: 'var(--trading-down, #f6465d)',
        }}>
          ✕ Không tải được sổ lệnh: {errorMsg}
        </div>
      )}

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(320px, 1fr))', gap: 24 }}>
        {/* Bids */}
        <div style={cardStyle}>
          <h2 style={{ ...h2Style, color: 'var(--trading-up, #0ecb81)' }}>
            <span>Dư Mua (Bids)</span>
            <span style={{ fontSize: 10, color: 'var(--text-muted, #707a8a)' }}>Tổng: {bids.reduce((s, b) => s + b.qty, 0)} lô</span>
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
              {isLoading ? (
                <tr><td colSpan={3} style={{ padding: 24, textAlign: 'center', color: 'var(--text-muted, #707a8a)', fontStyle: 'italic' }}>Đang tải dư mua...</td></tr>
              ) : bids.length === 0 ? (
                <tr><td colSpan={3} style={{ padding: 24, textAlign: 'center', color: 'var(--text-muted, #707a8a)', fontStyle: 'italic' }}>Không có dư mua nào</td></tr>
              ) : bids.map((b, idx) => (
                <tr key={idx} style={{ borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td className="tabular-nums" style={{ ...tdStyle, fontWeight: 700, color: 'var(--trading-up, #0ecb81)' }}>{fmtMoney(b.price)}</td>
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
            <span style={{ fontSize: 10, color: 'var(--text-muted, #707a8a)' }}>Tổng: {asks.reduce((s, a) => s + a.qty, 0)} lô</span>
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
              {isLoading ? (
                <tr><td colSpan={3} style={{ padding: 24, textAlign: 'center', color: 'var(--text-muted, #707a8a)', fontStyle: 'italic' }}>Đang tải dư bán...</td></tr>
              ) : asks.length === 0 ? (
                <tr><td colSpan={3} style={{ padding: 24, textAlign: 'center', color: 'var(--text-muted, #707a8a)', fontStyle: 'italic' }}>Không có dư bán nào</td></tr>
              ) : asks.map((a, idx) => (
                <tr key={idx} style={{ borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td className="tabular-nums" style={{ ...tdStyle, fontWeight: 700, color: 'var(--trading-down, #f6465d)' }}>{fmtMoney(a.price)}</td>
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
