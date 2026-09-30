'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';

interface CurrencyRate {
  currency_code: string;
  exchange_rate: number;
  buy_rate: number;
  sell_rate: number;
  status: string;
  updated_at: string;
  version_id: number;
}

const INITIAL_RATES: CurrencyRate[] = [
  { currency_code: 'USD', exchange_rate: 25450.00, buy_rate: 25420.00, sell_rate: 25480.00, status: 'ACTIVE', updated_at: '2026-09-26 09:00:00', version_id: 1 },
  { currency_code: 'JPY', exchange_rate: 168.50, buy_rate: 167.20, sell_rate: 169.80, status: 'ACTIVE', updated_at: '2026-09-26 09:00:00', version_id: 1 },
  { currency_code: 'MYR', exchange_rate: 5720.00, buy_rate: 5700.00, sell_rate: 5740.00, status: 'ACTIVE', updated_at: '2026-09-26 09:00:00', version_id: 1 },
  { currency_code: 'CNY', exchange_rate: 3510.00, buy_rate: 3495.00, sell_rate: 3525.00, status: 'ACTIVE', updated_at: '2026-09-26 09:00:00', version_id: 1 },
];

export default function CurrencyFXPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [rates, setRates] = useState<CurrencyRate[]>(INITIAL_RATES);
  const [selectedRate, setSelectedRate] = useState<CurrencyRate | null>(null);
  const [newRate, setNewRate] = useState<number>(0);
  const [newBuy, setNewBuy] = useState<number>(0);
  const [newSell, setNewSell] = useState<number>(0);
  const [filterCode, setFilterCode] = useState('');
  const [message, setMessage] = useState('');
  const [pendingTx, setPendingTx] = useState<{ id: string; currency: string; oldRate: number; newRate: number; oldBuy: number; newBuy: number; oldSell: number; newSell: number; makerId: string } | null>(null);

  const handleOpenEdit = (r: CurrencyRate) => {
    setSelectedRate(r);
    setNewRate(r.exchange_rate);
    setNewBuy(r.buy_rate);
    setNewSell(r.sell_rate);
    setMessage('');
  };

  const handleSubmitEdit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedRate) return;

    setPendingTx({
      id: `GD-9998-FX-${Date.now().toString().slice(-4)}`,
      currency: selectedRate.currency_code,
      oldRate: selectedRate.exchange_rate,
      newRate: newRate,
      oldBuy: selectedRate.buy_rate,
      newBuy: newBuy,
      oldSell: selectedRate.sell_rate,
      newSell: newSell,
      makerId: currentUserId,
    });
    setMessage(`[GD 9998] Đã tạo yêu cầu cập nhật tỷ giá nguyên tệ ${selectedRate.currency_code}. Đang chờ Checker phê duyệt!`);
    setSelectedRate(null);
  };

  const handleApproveTx = () => {
    if (!pendingTx) return;

    if (pendingTx.makerId === currentUserId) {
      setMessage(`❌ [SOD BREACH SEV-1]: Kiểm soát viên (${currentUserId}) không được trùng với Người tạo yêu cầu Maker (${pendingTx.makerId})!`);
      return;
    }

    setRates(prev => prev.map(r => r.currency_code === pendingTx.currency ? { ...r, exchange_rate: pendingTx.newRate, buy_rate: pendingTx.newBuy, sell_rate: pendingTx.newSell, updated_at: new Date().toISOString().replace('T', ' ').slice(0, 19), version_id: r.version_id + 1 } : r));
    setMessage(`✅ [GD 9998 APPROVED]: Đã duyệt tỷ giá mới cho ${pendingTx.currency} = ${pendingTx.newRate.toLocaleString('vi-VN')}/${pendingTx.newBuy.toLocaleString('vi-VN')}/${pendingTx.newSell.toLocaleString('vi-VN')} VND (quy đổi/mua/bán). Tất cả ký quỹ VND đã tự động tính lại!`);
    setPendingTx(null);
  };

  return (
    <div style={{ padding: 24, background: '#0b0e11', color: '#eaecef', minHeight: '100vh', fontFamily: "'Inter', sans-serif" }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <div>
          <div className="bo-crumb">
            <span>Tham số hệ thống</span>
            <span>/</span>
            <span className="bo-sub-sm">Tỷ Giá Nguyên Tệ</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', margin: 0 }}>🔱 HDSD 2.2.6 - Tỷ Giá Quy Đổi Nguyên Tệ</h1>
          <p style={{ fontSize: 13, color: '#848e9c', margin: '4px 0 0' }}>Cấu hình tỷ giá hối đoái quy đổi tiền về VND cho việc tính toán Ký quỹ & PnL</p>
        </div>
        <div style={{ background: '#1e2329', padding: '6px 14px', borderRadius: 4, border: '1px solid #2b3139', fontSize: 12 }}>
          Quyền hiện tại: <span style={{ color: '#fcd535', fontWeight: 600 }}>{currentRole}</span> ({currentUserId})
        </div>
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
              <span style={{ background: '#fcd535', color: '#0b0e11', padding: '2px 8px', borderRadius: 4, fontWeight: 700, fontSize: 11 }}>GD 9998 PENDING</span>
              <h3 style={{ margin: '8px 0 4px', fontSize: 14 }}>Chờ duyệt tỷ giá: <code>{pendingTx.currency}</code></h3>
              <p style={{ margin: 0, fontSize: 12, color: '#848e9c' }}>
                Quy đổi: <b style={{ color: '#f6465d' }}>{pendingTx.oldRate.toLocaleString('vi-VN')}</b> ➔ <b style={{ color: '#0ecb81' }}>{pendingTx.newRate.toLocaleString('vi-VN')}</b> |
                Mua: <b style={{ color: '#f6465d' }}>{pendingTx.oldBuy.toLocaleString('vi-VN')}</b> ➔ <b style={{ color: '#0ecb81' }}>{pendingTx.newBuy.toLocaleString('vi-VN')}</b> |
                Bán: <b style={{ color: '#f6465d' }}>{pendingTx.oldSell.toLocaleString('vi-VN')}</b> ➔ <b style={{ color: '#0ecb81' }}>{pendingTx.newSell.toLocaleString('vi-VN')}</b> VND | Maker: <code>{pendingTx.makerId}</code>
              </p>
            </div>
            <div style={{ display: 'flex', gap: 10 }}>
              <button onClick={handleApproveTx} style={{
                background: '#0ecb81', color: '#fff', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer'
              }}>Duyệt Tỷ Giá (Checker)</button>
              <button onClick={() => { setPendingTx(null); setMessage('Đã hủy giao dịch pending'); }} style={{
                background: '#2b3139', color: '#848e9c', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer'
              }}>Từ chối</button>
            </div>
          </div>
        </div>
      )}

      <div style={{ display: 'flex', gap: 12, alignItems: 'center', marginBottom: 16 }}>
        <input
          type="text"
          placeholder="Lọc theo mã nguyên tệ..."
          value={filterCode}
          onChange={(e) => setFilterCode(e.target.value)}
          style={{ width: '100%', maxWidth: 320, padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 6, fontSize: 13 }}
        />
        <button onClick={() => {
          const rows = rates.filter((r) => r.currency_code.toLowerCase().includes(filterCode.toLowerCase()));
          const csv = ['Ma,TyGiaQuyDoi,TyGiaMua,TyGiaBan,TrangThai,CapNhat',
            ...rows.map((r) => [r.currency_code, r.exchange_rate, r.buy_rate, r.sell_rate, r.status, r.updated_at].join(','))].join('\n');
          const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
          const a = document.createElement('a');
          a.href = url;
          a.download = 'ty-gia-nguyen-te.csv';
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
              <th style={{ padding: 12 }}>Mã Nguyên Tệ</th>
              <th style={{ padding: 12 }}>Tỷ Giá Hạch Toán (VND)</th>
              <th style={{ padding: 12 }}>Tỷ Giá Mua</th>
              <th style={{ padding: 12 }}>Tỷ Giá Bán</th>
              <th style={{ padding: 12 }}>Trạng Thái</th>
              <th style={{ padding: 12 }}>Thời Gian Cập Nhật</th>
              <th style={{ padding: 12, textAlign: 'right' }}>Thao Tác</th>
            </tr>
          </thead>
          <tbody>
            {rates.filter((r) => r.currency_code.toLowerCase().includes(filterCode.toLowerCase())).map((r) => (
              <tr key={r.currency_code} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: 12, fontWeight: 700, color: '#fcd535' }}>{r.currency_code}</td>
                <td style={{ padding: 12, fontFamily: 'monospace', fontVariantNumeric: 'tabular-nums', fontWeight: 600, color: '#0ecb81' }}>
                  {r.exchange_rate.toLocaleString('vi-VN')} VND
                </td>
                <td style={{ padding: 12, fontVariantNumeric: 'tabular-nums' }}>{r.buy_rate.toLocaleString('vi-VN')}</td>
                <td style={{ padding: 12, fontVariantNumeric: 'tabular-nums' }}>{r.sell_rate.toLocaleString('vi-VN')}</td>
                <td style={{ padding: 12 }}>
                  <span style={{ background: 'rgba(14,203,129,0.15)', color: '#0ecb81', padding: '2px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600 }}>{r.status}</span>
                </td>
                <td style={{ padding: 12, color: '#848e9c' }}>{r.updated_at}</td>
                <td style={{ padding: 12, textAlign: 'right' }}>
                  <button onClick={() => handleOpenEdit(r)} style={{
                    background: 'rgba(252,213,53,0.1)', color: '#fcd535', border: '1px solid #fcd535',
                    padding: '4px 10px', borderRadius: 4, cursor: 'pointer', fontSize: 12, fontWeight: 500
                  }}>Cập Nhật (GD 9998)</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {selectedRate && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <form onSubmit={handleSubmitEdit} style={{ background: '#1e2329', padding: 24, borderRadius: 8, width: 420, border: '1px solid #2b3139' }}>
            <h3 style={{ margin: '0 0 16px', color: '#fcd535' }}>Cập Nhật Tỷ Giá - {selectedRate.currency_code}</h3>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Nguyên tệ *</label>
              <input
                type="text"
                value={selectedRate.currency_code}
                disabled
                style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#848e9c', borderRadius: 4 }}
              />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tỷ giá quy đổi *</label>
              <input
                type="number"
                step="0.01"
                value={newRate}
                onChange={(e) => setNewRate(parseFloat(e.target.value))}
                required
                style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}
              />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tỷ giá mua *</label>
              <input
                type="number"
                step="0.01"
                value={newBuy}
                onChange={(e) => setNewBuy(parseFloat(e.target.value))}
                required
                style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}
              />
            </div>
            <div style={{ marginBottom: 16 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tỷ giá bán *</label>
              <input
                type="number"
                step="0.01"
                value={newSell}
                onChange={(e) => setNewSell(parseFloat(e.target.value))}
                required
                style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}
              />
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" onClick={() => setSelectedRate(null)} style={{ background: '#2b3139', color: '#eaecef', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Hủy</button>
              <button type="submit" style={{ background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' }}>Trình Duyệt (GD 9998)</button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
