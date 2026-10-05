'use client';

import React, { useCallback, useEffect, useState } from 'react';

import { listMatches, errText, fmtMoney, type OrderMatch } from '@/lib/ordersApi';

const thStyle: React.CSSProperties = { padding: 12 };

const cellStyle: React.CSSProperties = { padding: 32, textAlign: 'center', color: 'var(--text-muted, #707a8a)', fontStyle: 'italic' };

export default function RealtimeMatchingPage() {
  const [isStreaming, setIsStreaming] = useState(true);
  const [matches, setMatches] = useState<OrderMatch[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [errorMsg, setErrorMsg] = useState('');

  const load = useCallback(async () => {
    try {
      const list = await listMatches({ limit: 50 });
      setMatches(list);
      setErrorMsg('');
    } catch (err) {
      setErrorMsg(errText(err));
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  // Stream đang bật → poll 5s (chưa có endpoint WS cho khớp lệnh Backoffice).
  useEffect(() => {
    if (!isStreaming) return;
    const id = setInterval(load, 5000);
    return () => clearInterval(id);
  }, [isStreaming, load]);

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
              {isLoading ? (
                <tr><td colSpan={9} style={cellStyle}>Đang tải dữ liệu khớp lệnh...</td></tr>
              ) : errorMsg ? (
                <tr><td colSpan={9} style={{ ...cellStyle, color: 'var(--trading-down, #f6465d)' }}>Không tải được dữ liệu: {errorMsg}</td></tr>
              ) : matches.length === 0 ? (
                <tr><td colSpan={9} style={cellStyle}>Chưa có lệnh khớp nào</td></tr>
              ) : matches.map((m) => (
                <tr key={m.match_id} style={{ borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td style={{ ...thStyle, fontWeight: 500, color: 'var(--primary, #fcd535)' }}>{m.match_id}</td>
                  <td className="tabular-nums" style={{ ...thStyle, color: 'var(--text-muted, #707a8a)' }}>{m.matched_at.replace('T', ' ').slice(0, 19)}</td>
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
                  <td className="tabular-nums" style={{ ...thStyle, textAlign: 'right', color: 'var(--trading-up, #0ecb81)' }}>{fmtMoney(m.price)}</td>
                  <td className="tabular-nums" style={{ ...thStyle, textAlign: 'right', color: 'var(--text-muted, #707a8a)' }}>{fmtMoney(m.fee)} VND</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
