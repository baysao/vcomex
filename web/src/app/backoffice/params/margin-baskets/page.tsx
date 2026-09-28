'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';

interface MarginBasket {
  basket_code: string;
  basket_name: string;
  nature: string;
  indiv_margin_pct: number;
  corp_margin_pct: number;
  status: string;
}

const INITIAL_BASKETS: MarginBasket[] = [
  { basket_code: 'MB_STANDARD', basket_name: 'Rổ Ký Quỹ Tiêu Chuẩn 100%', nature: 'NORMAL', indiv_margin_pct: 100, corp_margin_pct: 100, status: 'ACTIVE' },
  { basket_code: 'MB_COMPLIANCE_120', basket_name: 'Rổ Ký Quỹ Tuân Thủ An Toàn 120%', nature: 'COMPLIANCE', indiv_margin_pct: 120, corp_margin_pct: 120, status: 'ACTIVE' },
  { basket_code: 'MB_VIP_PREFERENTIAL_90', basket_name: 'Rổ Ưu Đãi VIP Khách Hàng Lớn 90%', nature: 'NORMAL', indiv_margin_pct: 90, corp_margin_pct: 90, status: 'ACTIVE' },
];

export default function MarginBasketsPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [baskets, setBaskets] = useState<MarginBasket[]>(INITIAL_BASKETS);
  const [showAddModal, setShowAddModal] = useState(false);
  const [code, setCode] = useState('');
  const [name, setName] = useState('');
  const [nature, setNature] = useState('NORMAL');
  const [pct, setPct] = useState(100);
  const [message, setMessage] = useState('');
  const [pendingTx, setPendingTx] = useState<{ id: string; basket: MarginBasket; makerId: string } | null>(null);

  const handleSubmitAdd = (e: React.FormEvent) => {
    e.preventDefault();
    const newB: MarginBasket = {
      basket_code: code,
      basket_name: name,
      nature,
      indiv_margin_pct: pct,
      corp_margin_pct: pct,
      status: 'ACTIVE',
    };
    setPendingTx({
      id: `GD-9999-MBASKET-${Date.now().toString().slice(-4)}`,
      basket: newB,
      makerId: currentUserId,
    });
    setMessage(`[GD 9999] Đã tạo yêu cầu khai báo Rổ ký quỹ ${code}. Đang chờ Checker duyệt!`);
    setShowAddModal(false);
  };

  const handleApproveTx = () => {
    if (!pendingTx) return;

    if (pendingTx.makerId === currentUserId) {
      setMessage(`❌ [SOD BREACH SEV-1]: Checker (${currentUserId}) trùng với Maker (${pendingTx.makerId})!`);
      return;
    }

    setBaskets(prev => [...prev, pendingTx.basket]);
    setMessage(`✅ [GD 9999 APPROVED]: Đã duyệt thành công Rổ ký quỹ ${pendingTx.basket.basket_code}!`);
    setPendingTx(null);
  };

  return (
    <div style={{ padding: 24, background: '#0b0e11', color: '#eaecef', minHeight: '100vh', fontFamily: "'Inter', sans-serif" }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <div>
          <div className="bo-crumb">
            <span>Tham số hệ thống</span>
            <span>/</span>
            <span className="bo-sub-sm">Rổ Hệ Số Ký Quỹ (2.2.9)</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', margin: 0 }}>📊 HDSD 2.2.9 - Rổ Hệ Số Ký Quỹ (Margin Ratio Baskets)</h1>
          <p style={{ fontSize: 13, color: '#848e9c', margin: '4px 0 0' }}>Thiết lập và phân loại các Rổ ký quỹ áp dụng cho từng loại hình tài khoản giao dịch</p>
        </div>
        <button onClick={() => setShowAddModal(true)} style={{
          background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer'
        }}>+ Khai Báo Rổ Ký Quỹ (GD 9999)</button>
      </div>

      {message && (
        <div style={{
          padding: 12, borderRadius: 6, marginBottom: 16, fontSize: 13, fontWeight: 500,
          background: message.includes('❌') ? 'rgba(246,70,93,0.15)' : 'rgba(14,203,129,0.15)',
          color: message.includes('❌') ? '#f6465d' : '#0ecb81',
          border: `1px solid ${message.includes('❌') ? '#f6465d' : '#0ecb81'}`,
        }}>
          {message}
        </div>
      )}

      {pendingTx && (
        <div style={{ background: '#1e2329', border: '1px dashed #fcd535', borderRadius: 8, padding: 16, marginBottom: 20 }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <div>
              <span style={{ background: '#fcd535', color: '#0b0e11', padding: '2px 8px', borderRadius: 4, fontWeight: 700, fontSize: 11 }}>GD 9999 PENDING</span>
              <h3 style={{ margin: '8px 0 4px', fontSize: 14 }}>Chờ duyệt Rổ ký quỹ: <code>{pendingTx.basket.basket_code}</code></h3>
              <p style={{ margin: 0, fontSize: 12, color: '#848e9c' }}>Tên: <b>{pendingTx.basket.basket_name}</b> | Tính chất: <b>{pendingTx.basket.nature}</b> | Hệ số: <b>{pendingTx.basket.indiv_margin_pct}%</b> | Maker: <code>{pendingTx.makerId}</code></p>
            </div>
            <div style={{ display: 'flex', gap: 10 }}>
              <button onClick={handleApproveTx} style={{ background: '#0ecb81', color: '#fff', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' }}>Duyệt Rổ Ký Quỹ</button>
              <button onClick={() => { setPendingTx(null); setMessage('Đã hủy giao dịch pending'); }} style={{ background: '#2b3139', color: '#848e9c', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Từ chối</button>
            </div>
          </div>
        </div>
      )}

      <div style={{ background: '#1e2329', borderRadius: 8, border: '1px solid #2b3139', overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'left', fontSize: 13 }}>
          <thead>
            <tr style={{ background: '#181a20', borderBottom: '1px solid #2b3139', color: '#848e9c' }}>
              <th style={{ padding: 12 }}>Mã Rổ</th>
              <th style={{ padding: 12 }}>Tên Rổ Ký Quỹ</th>
              <th style={{ padding: 12 }}>Tính Chất (Nature)</th>
              <th style={{ padding: 12 }}>Hệ Số Cá Nhân (%)</th>
              <th style={{ padding: 12 }}>Hệ Số Tổ Chức (%)</th>
              <th style={{ padding: 12 }}>Trạng Thái</th>
            </tr>
          </thead>
          <tbody>
            {baskets.map((b) => (
              <tr key={b.basket_code} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: 12, fontWeight: 700, color: '#fcd535' }}>{b.basket_code}</td>
                <td style={{ padding: 12, fontWeight: 500 }}>{b.basket_name}</td>
                <td style={{ padding: 12 }}><span style={{ background: '#2b3139', padding: '2px 8px', borderRadius: 4, fontSize: 11 }}>{b.nature}</span></td>
                <td style={{ padding: 12, fontVariantNumeric: 'tabular-nums', fontWeight: 600, color: '#0ecb81' }}>{b.indiv_margin_pct}%</td>
                <td style={{ padding: 12, fontVariantNumeric: 'tabular-nums', fontWeight: 600, color: '#0ecb81' }}>{b.corp_margin_pct}%</td>
                <td style={{ padding: 12 }}>
                  <span style={{ background: 'rgba(14,203,129,0.15)', color: '#0ecb81', padding: '2px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600 }}>{b.status}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {showAddModal && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <form onSubmit={handleSubmitAdd} style={{ background: '#1e2329', padding: 24, borderRadius: 8, width: 440, border: '1px solid #2b3139' }}>
            <h3 style={{ margin: '0 0 16px', color: '#fcd535' }}>GD 9999 - Khai Báo Rổ Ký Quỹ Mới</h3>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Mã Rổ Ký Quỹ</label>
              <input type="text" value={code} onChange={(e) => setCode(e.target.value)} required placeholder="MB_SPECIAL_110" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tên Rổ Ký Quỹ</label>
              <input type="text" value={name} onChange={(e) => setName(e.target.value)} required placeholder="Rổ Ký Quỹ Đặc Thù 110%" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 16 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tính chất</label>
                <select value={nature} onChange={(e) => setNature(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="NORMAL">Thông thường (NORMAL)</option>
                  <option value="COMPLIANCE">Tuân thủ (COMPLIANCE)</option>
                  <option value="SYSTEM">Hệ thống (SYSTEM)</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Hệ số Ký quỹ (%)</label>
                <input type="number" value={pct} onChange={(e) => setPct(parseFloat(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" onClick={() => setShowAddModal(false)} style={{ background: '#2b3139', color: '#eaecef', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Hủy</button>
              <button type="submit" style={{ background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' }}>Gửi Trình Duyệt GD 9999</button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
