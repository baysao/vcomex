'use client';

import React, { useState } from 'react';

interface AfterHoursOrder {
  id: string;
  subAccountNo: string;
  contractCode: string;
  side: 'BUY' | 'SELL';
  quantity: number;
  price: number;
  orderType: string;
  status: 'QUEUED' | 'PROCESSED' | 'FAILED';
  queuedAt: string;
}

const INITIAL_ORDERS: AfterHoursOrder[] = [
  {
    id: 'AH-001',
    subAccountNo: '00010001-01',
    contractCode: 'ZCEZ26',
    side: 'BUY',
    quantity: 5,
    price: 1250.50,
    orderType: 'LO',
    status: 'QUEUED',
    queuedAt: '2026-09-25 18:30:15',
  },
  {
    id: 'AH-002',
    subAccountNo: '00010002-01',
    contractCode: 'CLEZ26',
    side: 'SELL',
    quantity: 2,
    price: 78.40,
    orderType: 'LO',
    status: 'QUEUED',
    queuedAt: '2026-09-25 19:10:05',
  },
];

export default function AfterHoursOrdersPage() {
  const [orders, setOrders] = useState<AfterHoursOrder[]>(INITIAL_ORDERS);
  const [subAccountNo, setSubAccountNo] = useState('00010001-01');
  const [contractCode, setContractCode] = useState('ZCEZ26');
  const [side, setSide] = useState<'BUY' | 'SELL'>('BUY');
  const [quantity, setQuantity] = useState(1);
  const [price, setPrice] = useState(1250.0);

  const handleQueueOrder = (e: React.FormEvent) => {
    e.preventDefault();
    const newOrd: AfterHoursOrder = {
      id: `AH-00${orders.length + 1}`,
      subAccountNo,
      contractCode,
      side,
      quantity,
      price,
      orderType: 'LO',
      status: 'QUEUED',
      queuedAt: new Date().toLocaleString(),
    };
    setOrders([newOrd, ...orders]);
    alert('Đã thêm Lệnh sau giờ vào hàng chờ (QUEUED) thành công!');
  };

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Quản lý vận hành</span>
          <span>/</span>
          <span className="bo-sub-sm">Xử Lý Lệnh Sau Giờ Giao Dịch</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>XỬ LÝ LỆNH SAU GIỜ GIAO DỊCH (HDSD 2.6.3)</h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Tiếp nhận và xếp hàng chờ (Queue) các lệnh đặt sau giờ giao dịch chính thức để đẩy vào phiên GD tiếp theo
        </p>
      </div>

      <div style={{ display: 'grid', gridTemplateColumns: '320px 1fr', gap: 20 }}>
        {/* Form Đặt Lệnh Sau Giờ */}
        <div style={{
          background: 'var(--surface-card-dark, #1e2329)',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
          borderRadius: 'var(--radius-md, 8px)',
          padding: 20,
        }}>
          <h3 style={{ margin: '0 0 16px', fontSize: 14, fontWeight: 600 }}>TẠO LỆNH SAU GIỜ</h3>

          <form onSubmit={handleQueueOrder} style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            <div>
              <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Số tiểu khoản</label>
              <input
                type="text"
                value={subAccountNo}
                onChange={(e) => setSubAccountNo(e.target.value)}
                style={{
                  width: '100%', padding: '8px 10px', marginTop: 4, borderRadius: 4,
                  border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
                  color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
                }}
              />
            </div>

            <div>
              <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Mã hợp đồng</label>
              <input
                type="text"
                value={contractCode}
                onChange={(e) => setContractCode(e.target.value)}
                style={{
                  width: '100%', padding: '8px 10px', marginTop: 4, borderRadius: 4,
                  border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
                  color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
                }}
              />
            </div>

            <div>
              <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Chiều giao dịch</label>
              <div style={{ display: 'flex', gap: 10, marginTop: 4 }}>
                <button
                  type="button"
                  onClick={() => setSide('BUY')}
                  style={{
                    flex: 1, padding: '8px 0', border: 'none', borderRadius: 4,
                    background: side === 'BUY' ? '#0ecb81' : 'var(--canvas-dark, #0b0e11)',
                    color: side === 'BUY' ? '#ffffff' : 'var(--text-secondary, #848e9c)',
                    fontWeight: 600, cursor: 'pointer',
                  }}
                >MUA</button>
                <button
                  type="button"
                  onClick={() => setSide('SELL')}
                  style={{
                    flex: 1, padding: '8px 0', border: 'none', borderRadius: 4,
                    background: side === 'SELL' ? '#f6465d' : 'var(--canvas-dark, #0b0e11)',
                    color: side === 'SELL' ? '#ffffff' : 'var(--text-secondary, #848e9c)',
                    fontWeight: 600, cursor: 'pointer',
                  }}
                >BÁN</button>
              </div>
            </div>

            <div>
              <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Số lượng (Lô)</label>
              <input
                type="number"
                value={quantity}
                onChange={(e) => setQuantity(Number(e.target.value))}
                style={{
                  width: '100%', padding: '8px 10px', marginTop: 4, borderRadius: 4,
                  border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
                  color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
                }}
              />
            </div>

            <div>
              <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Giá đặt</label>
              <input
                type="number"
                step="0.01"
                value={price}
                onChange={(e) => setPrice(Number(e.target.value))}
                style={{
                  width: '100%', padding: '8px 10px', marginTop: 4, borderRadius: 4,
                  border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
                  color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
                }}
              />
            </div>

            <button
              type="submit"
              style={{
                marginTop: 10, padding: 10, border: 'none', borderRadius: 4,
                background: 'var(--primary, #fcd535)', color: '#000000',
                fontWeight: 600, fontSize: 13, cursor: 'pointer',
              }}
            >Thêm Vào Hàng Chờ Sau Giờ</button>
          </form>
        </div>

        {/* Danh sách Hàng chờ Lệnh Sau Giờ */}
        <div style={{
          background: 'var(--surface-card-dark, #1e2329)',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
          borderRadius: 'var(--radius-md, 8px)',
          padding: 20,
        }}>
          <h3 style={{ margin: '0 0 16px', fontSize: 14, fontWeight: 600 }}>HÀNG CHỜ LỆNH SAU GIỜ (QUEUED ORDERS)</h3>

          <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, textAlign: 'left' }}>
            <thead>
              <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>
                <th style={{ padding: 10 }}>MÃ LỆNH</th>
                <th style={{ padding: 10 }}>TIỂU KHOẢN</th>
                <th style={{ padding: 10 }}>HỢP ĐỒNG</th>
                <th style={{ padding: 10 }}>CHIỀU</th>
                <th style={{ padding: 10, textAlign: 'right' }}>SỐ LƯỢNG</th>
                <th style={{ padding: 10, textAlign: 'right' }}>GIÁ</th>
                <th style={{ padding: 10 }}>TRẠNG THÁI</th>
                <th style={{ padding: 10 }}>THỜI GIAN NHẬN</th>
              </tr>
            </thead>
            <tbody>
              {orders.map((o) => (
                <tr key={o.id} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td style={{ padding: 10, fontWeight: 600, fontFamily: 'monospace' }}>{o.id}</td>
                  <td style={{ padding: 10 }}>{o.subAccountNo}</td>
                  <td style={{ padding: 10, fontWeight: 600 }}>{o.contractCode}</td>
                  <td style={{ padding: 10, color: o.side === 'BUY' ? '#0ecb81' : '#f6465d', fontWeight: 600 }}>{o.side}</td>
                  <td style={{ padding: 10, textAlign: 'right', fontVariantNumeric: 'tabular-nums' }}>{o.quantity}</td>
                  <td style={{ padding: 10, textAlign: 'right', fontVariantNumeric: 'tabular-nums' }}>{o.price.toFixed(2)}</td>
                  <td style={{ padding: 10 }}>
                    <span style={{
                      padding: '2px 8px', borderRadius: 4, background: 'rgba(252,213,53,0.15)',
                      color: 'var(--primary, #fcd535)', fontWeight: 600, fontSize: 11,
                    }}>{o.status}</span>
                  </td>
                  <td style={{ padding: 10, fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>{o.queuedAt}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
