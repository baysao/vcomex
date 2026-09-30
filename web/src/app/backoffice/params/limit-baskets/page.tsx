'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';

interface LimitBasket {
  basket_code: string;
  basket_name: string;
  nature: string;
  indiv_limit: number;
  corp_limit: number;
  effective_date: string;
  expiry_date: string;
  status: string;
}

const INITIAL_LIMIT_BASKETS: LimitBasket[] = [
  { basket_code: 'PL_STANDARD', basket_name: 'Hạn Mức Vị Thế Tiêu Chuẩn', nature: 'NORMAL', indiv_limit: 100, corp_limit: 500, effective_date: '2026-01-01', expiry_date: '2126-01-01', status: 'ACTIVE' },
  { basket_code: 'PL_STRICT_RISK', basket_name: 'Hạn Mức Kiểm Soát Rủi Ro Cao', nature: 'COMPLIANCE', indiv_limit: 20, corp_limit: 100, effective_date: '2026-01-01', expiry_date: '2126-01-01', status: 'ACTIVE' },
  { basket_code: 'PL_INSTITUTIONAL', basket_name: 'Hạn Mức Vị Thế Quỹ / Tổ Chức', nature: 'NORMAL', indiv_limit: 500, corp_limit: 2000, effective_date: '2026-01-01', expiry_date: '2126-01-01', status: 'ACTIVE' },
];

export default function LimitBasketsPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [baskets, setBaskets] = useState<LimitBasket[]>(INITIAL_LIMIT_BASKETS);
  const [showAddModal, setShowAddModal] = useState(false);
  const [code, setCode] = useState('');
  const [name, setName] = useState('');
  const [nature, setNature] = useState('NORMAL');
  const [indivLimit, setIndivLimit] = useState(100);
  const [corpLimit, setCorpLimit] = useState(500);
  const [effDate, setEffDate] = useState('2026-09-28');
  const [expDate, setExpDate] = useState('2126-09-28');
  const [basketStatus, setBasketStatus] = useState('ACTIVE');
  const [filterCode, setFilterCode] = useState('');
  const [message, setMessage] = useState('');
  const [pendingTx, setPendingTx] = useState<{ id: string; basket: LimitBasket; makerId: string } | null>(null);

  const handleSubmitAdd = (e: React.FormEvent) => {
    e.preventDefault();
    const newB: LimitBasket = {
      basket_code: code,
      basket_name: name,
      nature,
      indiv_limit: indivLimit,
      corp_limit: corpLimit,
      effective_date: effDate,
      expiry_date: expDate,
      status: basketStatus,
    };
    setPendingTx({
      id: `GD-9999-LIMIT-${Date.now().toString().slice(-4)}`,
      basket: newB,
      makerId: currentUserId,
    });
    setMessage(`[GD 9999] Đã trình duyệt Rổ hạn mức vị thế ${code}. Đang chờ Checker duyệt!`);
    setShowAddModal(false);
  };

  const handleApproveTx = () => {
    if (!pendingTx) return;

    if (pendingTx.makerId === currentUserId) {
      setMessage(`❌ [SOD BREACH SEV-1]: Checker (${currentUserId}) trùng với Maker (${pendingTx.makerId})!`);
      return;
    }

    setBaskets(prev => [...prev, pendingTx.basket]);
    setMessage(`✅ [GD 9999 APPROVED]: Đã duyệt Rổ hạn mức vị thế ${pendingTx.basket.basket_code}!`);
    setPendingTx(null);
  };

  return (
    <div style={{ padding: 24, background: '#0b0e11', color: '#eaecef', minHeight: '100vh', fontFamily: "'Inter', sans-serif" }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <div>
          <div className="bo-crumb">
            <span>Tham số hệ thống</span>
            <span>/</span>
            <span className="bo-sub-sm">Rổ Hạn Mức</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', margin: 0 }}>🎯 HDSD 2.2.10 - Rổ Hạn Mức Vị Thế (Position Limit Baskets)</h1>
          <p style={{ fontSize: 13, color: '#848e9c', margin: '4px 0 0' }}>Khai báo rổ hạn mức số lượng Hợp đồng mở (Open Interest) tối đa cho cá nhân và tổ chức</p>
        </div>
        <button onClick={() => setShowAddModal(true)} style={{
          background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer'
        }}>+ Khai Báo Rổ Hạn Mức (GD 9999)</button>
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
              <h3 style={{ margin: '8px 0 4px', fontSize: 14 }}>Chờ duyệt Rổ hạn mức: <code>{pendingTx.basket.basket_code}</code></h3>
              <p style={{ margin: 0, fontSize: 12, color: '#848e9c' }}>Tên: <b>{pendingTx.basket.basket_name}</b> | Cá nhân: <b>{pendingTx.basket.indiv_limit} Lot</b> | Tổ chức: <b>{pendingTx.basket.corp_limit} Lot</b> | Maker: <code>{pendingTx.makerId}</code></p>
            </div>
            <div style={{ display: 'flex', gap: 10 }}>
              <button onClick={handleApproveTx} style={{ background: '#0ecb81', color: '#fff', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' }}>Duyệt Rổ Hạn Mức</button>
              <button onClick={() => { setPendingTx(null); setMessage('Đã hủy giao dịch pending'); }} style={{ background: '#2b3139', color: '#848e9c', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Từ chối</button>
            </div>
          </div>
        </div>
      )}

      <div style={{ display: 'flex', gap: 12, alignItems: 'center', marginBottom: 16 }}>
        <input
          type="text"
          placeholder="Tìm theo mã rổ..."
          value={filterCode}
          onChange={(e) => setFilterCode(e.target.value)}
          style={{ width: '100%', maxWidth: 320, padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 6, fontSize: 13 }}
        />
        <button onClick={() => {
          const rows = baskets.filter((b) => b.basket_code.toLowerCase().includes(filterCode.toLowerCase()));
          const csv = ['Ma,Ten,TinhChat,CaNhanLot,ToChucLot,HieuLuc,HetHan,TrangThai',
            ...rows.map((b) => [b.basket_code, b.basket_name, b.nature, b.indiv_limit, b.corp_limit, b.effective_date, b.expiry_date, b.status].join(','))].join('\n');
          const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
          const a = document.createElement('a');
          a.href = url;
          a.download = 'ro-han-muc.csv';
          a.click();
          URL.revokeObjectURL(url);
        }} style={{ background: '#2b3139', color: '#eaecef', border: '1px solid #2b3139', padding: '8px 16px', borderRadius: 6, cursor: 'pointer', fontSize: 13 }}>
          Kết xuất CSV
        </button>
      </div>

      <div style={{ background: '#1e2329', borderRadius: 8, border: '1px solid #2b3139', overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'left', fontSize: 13 }}>
          <thead>
            <tr style={{ background: '#181a20', borderBottom: '1px solid #2b3139', color: '#848e9c' }}>
              <th style={{ padding: 12 }}>Mã Rổ</th>
              <th style={{ padding: 12 }}>Tên Rổ Hạn Mức</th>
              <th style={{ padding: 12 }}>Tính Chất</th>
              <th style={{ padding: 12 }}>Hạn Mức Cá Nhân (Lot)</th>
              <th style={{ padding: 12 }}>Hạn Mức Tổ Chức (Lot)</th>
              <th style={{ padding: 12 }}>Trạng Thái</th>
            </tr>
          </thead>
          <tbody>
            {baskets.filter((b) => b.basket_code.toLowerCase().includes(filterCode.toLowerCase())).map((b) => (
              <tr key={b.basket_code} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: 12, fontWeight: 700, color: '#fcd535' }}>{b.basket_code}</td>
                <td style={{ padding: 12, fontWeight: 500 }}>{b.basket_name}</td>
                <td style={{ padding: 12 }}><span style={{ background: '#2b3139', padding: '2px 8px', borderRadius: 4, fontSize: 11 }}>{b.nature}</span></td>
                <td style={{ padding: 12, fontVariantNumeric: 'tabular-nums', fontWeight: 600, color: '#fcd535' }}>{b.indiv_limit} Lot</td>
                <td style={{ padding: 12, fontVariantNumeric: 'tabular-nums', fontWeight: 600, color: '#fcd535' }}>{b.corp_limit} Lot</td>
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
            <h3 style={{ margin: '0 0 16px', color: '#fcd535' }}>GD 9999 - Khai Báo Rổ Hạn Mức Vị Thế</h3>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Mã Rổ Hạn Mức</label>
              <input type="text" value={code} onChange={(e) => setCode(e.target.value)} required placeholder="PL_PRO_200" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tên Rổ Hạn Mức</label>
              <input type="text" value={name} onChange={(e) => setName(e.target.value)} required placeholder="Rổ Hạn Mức Chuyên Nghiệp 200 Lot" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tính chất rổ *</label>
              <select value={nature} onChange={(e) => setNature(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                <option value="SYSTEM">Hệ thống (SYSTEM)</option>
                <option value="COMPLIANCE">Tuân thủ (COMPLIANCE)</option>
                <option value="NORMAL">Sản phẩm (NORMAL)</option>
              </select>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Ngày hiệu lực *</label>
                <input type="date" value={effDate} onChange={(e) => setEffDate(e.target.value)} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Ngày hết hạn *</label>
                <input type="date" value={expDate} onChange={(e) => setExpDate(e.target.value)} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Trạng thái *</label>
              <select value={basketStatus} onChange={(e) => setBasketStatus(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                <option value="ACTIVE">Hoạt động</option>
                <option value="EXPIRED">Hết hiệu lực</option>
              </select>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 16 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Cá Nhân (Lot)</label>
                <input type="number" value={indivLimit} onChange={(e) => setIndivLimit(parseInt(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tổ Chức (Lot)</label>
                <input type="number" value={corpLimit} onChange={(e) => setCorpLimit(parseInt(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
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
