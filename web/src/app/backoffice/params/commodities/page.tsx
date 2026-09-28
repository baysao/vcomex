'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';

interface Commodity {
  commodity_code: string;
  commodity_name: string;
  commodity_group: string;
  exchange: string;
  margin_orig: number;
  margin_vnd: number;
  currency: string;
  status: string;
}

const INITIAL_COMMODITIES: Commodity[] = [
  { commodity_code: 'ZLE', commodity_name: 'Dầu Đậu Tương (Soybean Oil)', commodity_group: 'AGRICULTURE', exchange: 'CBOT', margin_orig: 2200, margin_vnd: 55990000, currency: 'USD', status: 'ACTIVE' },
  { commodity_code: 'SILF', commodity_name: 'Bạc Kỳ Hạn (Silver Micro)', commodity_group: 'METALS', exchange: 'COMEX', margin_orig: 5000, margin_vnd: 127250000, currency: 'USD', status: 'ACTIVE' },
  { commodity_code: 'CLE', commodity_name: 'Dầu Thô WTI (Crude Oil)', commodity_group: 'ENERGY', exchange: 'NYMEX', margin_orig: 6500, margin_vnd: 165425000, currency: 'USD', status: 'ACTIVE' },
];

export default function CommoditiesPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [commodities, setCommodities] = useState<Commodity[]>(INITIAL_COMMODITIES);
  const [showAddModal, setShowAddModal] = useState(false);
  const [code, setCode] = useState('');
  const [name, setName] = useState('');
  const [group, setGroup] = useState('AGRICULTURE');
  const [exchange, setExchange] = useState('CBOT');
  const [marginOrig, setMarginOrig] = useState(3000);
  const [message, setMessage] = useState('');
  const [pendingTx, setPendingTx] = useState<{ id: string; comm: Commodity; makerId: string } | null>(null);

  const handleSubmitAdd = (e: React.FormEvent) => {
    e.preventDefault();
    const newComm: Commodity = {
      commodity_code: code,
      commodity_name: name,
      commodity_group: group,
      exchange: exchange,
      margin_orig: marginOrig,
      margin_vnd: marginOrig * 25450,
      currency: 'USD',
      status: 'ACTIVE',
    };
    setPendingTx({
      id: `GD-9999-COMM-${Date.now().toString().slice(-4)}`,
      comm: newComm,
      makerId: currentUserId,
    });
    setMessage(`[GD 9999] Đã trình duyệt thêm mới Hàng hóa ${code}. Đang chờ Checker phê duyệt!`);
    setShowAddModal(false);
  };

  const handleApproveTx = () => {
    if (!pendingTx) return;

    if (pendingTx.makerId === currentUserId) {
      setMessage(`❌ [SOD BREACH SEV-1]: Checker (${currentUserId}) trùng với Maker (${pendingTx.makerId})!`);
      return;
    }

    setCommodities(prev => [...prev, pendingTx.comm]);
    setMessage(`✅ [GD 9999 APPROVED]: Đã duyệt thành công Hàng hóa ${pendingTx.comm.commodity_code}!`);
    setPendingTx(null);
  };

  return (
    <div style={{ padding: 24, background: '#0b0e11', color: '#eaecef', minHeight: '100vh', fontFamily: "'Inter', sans-serif" }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <div>
          <div className="bo-crumb">
            <span>Tham số hệ thống</span>
            <span>/</span>
            <span className="bo-sub-sm">Hàng Hóa & Hợp Đồng (2.2.8)</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', margin: 0 }}>📦 HDSD 2.2.8 - Danh Mục Hàng Hóa & Hợp Đồng</h1>
          <p style={{ fontSize: 13, color: '#848e9c', margin: '4px 0 0' }}>Khai báo sản phẩm hàng hóa phái sinh và kỳ hạn hợp đồng liên thông MXV</p>
        </div>
        <button onClick={() => setShowAddModal(true)} style={{
          background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer'
        }}>+ Thêm Hàng Hóa (GD 9999)</button>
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
              <h3 style={{ margin: '8px 0 4px', fontSize: 14 }}>Chờ duyệt Hàng hóa: <code>{pendingTx.comm.commodity_code}</code></h3>
              <p style={{ margin: 0, fontSize: 12, color: '#848e9c' }}>Tên: <b>{pendingTx.comm.commodity_name}</b> | Sàn: <b>{pendingTx.comm.exchange}</b> | Ký quỹ nguyên tệ: <b>${pendingTx.comm.margin_orig.toLocaleString()} USD</b> | Maker: <code>{pendingTx.makerId}</code></p>
            </div>
            <div style={{ display: 'flex', gap: 10 }}>
              <button onClick={handleApproveTx} style={{ background: '#0ecb81', color: '#fff', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' }}>Duyệt Hàng Hóa</button>
              <button onClick={() => { setPendingTx(null); setMessage('Đã hủy giao dịch pending'); }} style={{ background: '#2b3139', color: '#848e9c', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Từ chối</button>
            </div>
          </div>
        </div>
      )}

      <div style={{ background: '#1e2329', borderRadius: 8, border: '1px solid #2b3139', overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'left', fontSize: 13 }}>
          <thead>
            <tr style={{ background: '#181a20', borderBottom: '1px solid #2b3139', color: '#848e9c' }}>
              <th style={{ padding: 12 }}>Mã HH</th>
              <th style={{ padding: 12 }}>Tên Hàng Hóa</th>
              <th style={{ padding: 12 }}>Nhóm Hàng</th>
              <th style={{ padding: 12 }}>Sàn GD</th>
              <th style={{ padding: 12 }}>Ký Quỹ Nguyên Tệ</th>
              <th style={{ padding: 12 }}>Ký Quỹ Quy Đổi VND</th>
              <th style={{ padding: 12 }}>Trạng Thái</th>
            </tr>
          </thead>
          <tbody>
            {commodities.map((c) => (
              <tr key={c.commodity_code} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: 12, fontWeight: 700, color: '#fcd535' }}>{c.commodity_code}</td>
                <td style={{ padding: 12, fontWeight: 500 }}>{c.commodity_name}</td>
                <td style={{ padding: 12 }}><span style={{ background: '#2b3139', padding: '2px 8px', borderRadius: 4, fontSize: 11 }}>{c.commodity_group}</span></td>
                <td style={{ padding: 12, fontWeight: 600 }}>{c.exchange}</td>
                <td style={{ padding: 12, fontVariantNumeric: 'tabular-nums' }}>${c.margin_orig.toLocaleString()} {c.currency}</td>
                <td style={{ padding: 12, fontVariantNumeric: 'tabular-nums', color: '#0ecb81', fontWeight: 600 }}>{c.margin_vnd.toLocaleString('vi-VN')} VND</td>
                <td style={{ padding: 12 }}>
                  <span style={{ background: 'rgba(14,203,129,0.15)', color: '#0ecb81', padding: '2px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600 }}>{c.status}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {showAddModal && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <form onSubmit={handleSubmitAdd} style={{ background: '#1e2329', padding: 24, borderRadius: 8, width: 440, border: '1px solid #2b3139' }}>
            <h3 style={{ margin: '0 0 16px', color: '#fcd535' }}>GD 9999 - Khai Báo Hàng Hóa Mới</h3>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Mã Hàng Hóa</label>
              <input type="text" value={code} onChange={(e) => setCode(e.target.value)} required placeholder="ZSE" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tên Hàng Hóa</label>
              <input type="text" value={name} onChange={(e) => setName(e.target.value)} required placeholder="Đậu Tương (Soybeans)" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Nhóm</label>
                <select value={group} onChange={(e) => setGroup(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="AGRICULTURE">Nông sản (AGRICULTURE)</option>
                  <option value="METALS">Kim loại (METALS)</option>
                  <option value="ENERGY">Năng lượng (ENERGY)</option>
                  <option value="INDUSTRIAL_RAW">Nguyên liệu công nghiệp</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Sàn Inter-exchange</label>
                <input type="text" value={exchange} onChange={(e) => setExchange(e.target.value)} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ marginBottom: 16 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Ký Quỹ Ban Đầu Nguyên Tệ ($ USD)</label>
              <input type="number" value={marginOrig} onChange={(e) => setMarginOrig(parseFloat(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" onClick={() => setShowAddModal(false)} style={{ background: '#2b3139', color: '#eaecef', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Hủy</button>
              <button type="submit" style={{ background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' }}>Trình Duyệt GD 9999</button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
