'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';

interface Commodity {
  commodity_code: string;
  commodity_name: string;
  commodity_group: string;
  exchange: string;
  country_code: string;
  min_tick: number;
  contract_size: string;
  contract_unit: string;
  lot: number;
  min_qty: number;
  price_unit_desc: string;
  price_unit: number;
  expiry_months: string;
  margin_orig: number;
  margin_vnd: number;
  currency: string;
  commodity_fee: number;
  status: string;
  margin_band_type: string;
  margin_band_value: string;
  trading_hours: string;
  notes: string;
}

const INITIAL_COMMODITIES: Commodity[] = [
  { commodity_code: 'ZLE', commodity_name: 'Dầu Đậu Tương (Soybean Oil)', commodity_group: 'AGRICULTURE', exchange: 'CBOT', country_code: 'US', min_tick: 0.0001, contract_size: '60000 lbs/Lot', contract_unit: 'Pound', lot: 1, min_qty: 1, price_unit_desc: 'Cent/pound', price_unit: 0.01, expiry_months: '3,6,9,12', margin_orig: 2200, margin_vnd: 55990000, currency: 'USD', commodity_fee: 2.5, status: 'ACTIVE', margin_band_type: 'RELATIVE', margin_band_value: '7.0', trading_hours: '08:30-13:15;13:30-19:20', notes: '' },
  { commodity_code: 'SILF', commodity_name: 'Bạc Kỳ Hạn (Silver Micro)', commodity_group: 'METALS', exchange: 'COMEX', country_code: 'US', min_tick: 0.001, contract_size: '1000 troy ounces/Lot', contract_unit: 'troy ounce', lot: 1, min_qty: 1, price_unit_desc: 'Usd/troy ounce', price_unit: 0.001, expiry_months: '1,3,5,7,9,12', margin_orig: 5000, margin_vnd: 127250000, currency: 'USD', commodity_fee: 3.0, status: 'ACTIVE', margin_band_type: 'ABSOLUTE', margin_band_value: '150', trading_hours: '07:00-06:00', notes: '' },
  { commodity_code: 'CLE', commodity_name: 'Dầu Thô WTI (Crude Oil)', commodity_group: 'ENERGY', exchange: 'NYMEX', country_code: 'US', min_tick: 0.01, contract_size: '1000 barrels/Lot', contract_unit: 'Barrel', lot: 1, min_qty: 1, price_unit_desc: 'Usd/barrel', price_unit: 0.01, expiry_months: '1,2,3,4,5,6,7,8,9,10,11,12', margin_orig: 6500, margin_vnd: 165425000, currency: 'USD', commodity_fee: 3.5, status: 'ACTIVE', margin_band_type: 'RELATIVE', margin_band_value: '10.0', trading_hours: '08:00-22:00', notes: '' },
];

export default function CommoditiesPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [commodities, setCommodities] = useState<Commodity[]>(INITIAL_COMMODITIES);
  const [showAddModal, setShowAddModal] = useState(false);
  const [code, setCode] = useState('');
  const [name, setName] = useState('');
  const [group, setGroup] = useState('AGRICULTURE');
  const [exchange, setExchange] = useState('CBOT');
  const [countryCode, setCountryCode] = useState('US');
  const [minTick, setMinTick] = useState(0.0001);
  const [contractSize, setContractSize] = useState('');
  const [contractUnit, setContractUnit] = useState('');
  const [lot, setLot] = useState(1);
  const [minQty, setMinQty] = useState(1);
  const [priceUnitDesc, setPriceUnitDesc] = useState('');
  const [priceUnit, setPriceUnit] = useState(0.01);
  const [expiryMonths, setExpiryMonths] = useState('3,6,9,12');
  const [marginOrig, setMarginOrig] = useState(3000);
  const [currency, setCurrency] = useState('USD');
  const [commodityFee, setCommodityFee] = useState(0);
  const [commStatus, setCommStatus] = useState('ACTIVE');
  const [bandType, setBandType] = useState('RELATIVE');
  const [bandValue, setBandValue] = useState('');
  const [tradingHours, setTradingHours] = useState('');
  const [notes, setNotes] = useState('');
  const [message, setMessage] = useState('');
  const [pendingTx, setPendingTx] = useState<{ id: string; comm: Commodity; makerId: string } | null>(null);

  const handleSubmitAdd = (e: React.FormEvent) => {
    e.preventDefault();
    const newComm: Commodity = {
      commodity_code: code,
      commodity_name: name,
      commodity_group: group,
      exchange: exchange,
      country_code: countryCode,
      min_tick: minTick,
      contract_size: contractSize,
      contract_unit: contractUnit,
      lot: lot,
      min_qty: minQty,
      price_unit_desc: priceUnitDesc,
      price_unit: priceUnit,
      expiry_months: expiryMonths,
      margin_orig: marginOrig,
      margin_vnd: marginOrig * 25450,
      currency: currency,
      commodity_fee: commodityFee,
      status: commStatus,
      margin_band_type: bandType,
      margin_band_value: bandValue,
      trading_hours: tradingHours,
      notes: notes,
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
            <span className="bo-sub-sm">Thông Tin Hàng Hóa - Hợp Đồng</span>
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
          <form onSubmit={handleSubmitAdd} style={{ background: '#1e2329', padding: 24, borderRadius: 8, width: 660, maxHeight: '90vh', overflowY: 'auto', border: '1px solid #2b3139' }}>
            <h3 style={{ margin: '0 0 16px', color: '#fcd535' }}>GD 9999 - Khai Báo Hàng Hóa Mới</h3>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Mã Hàng Hóa *</label>
              <input type="text" value={code} onChange={(e) => setCode(e.target.value)} required placeholder="ZSE" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tên Hàng Hóa *</label>
              <input type="text" value={name} onChange={(e) => setName(e.target.value)} required placeholder="Đậu Tương (Soybeans)" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Nhóm *</label>
                <select value={group} onChange={(e) => setGroup(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="AGRICULTURE">Nông sản (AGRICULTURE)</option>
                  <option value="METALS">Kim loại (METALS)</option>
                  <option value="ENERGY">Năng lượng (ENERGY)</option>
                  <option value="INDUSTRIAL_RAW">Nguyên liệu công nghiệp</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Sở giao dịch *</label>
                <select value={exchange} onChange={(e) => setExchange(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  {['CBOT', 'ICE EU', 'ICE SGX', 'NYMEX', 'COMEX', 'SGX', 'LME', 'ICE US', 'TOCOM', 'BMDX'].map((x) => (
                    <option key={x} value={x}>{x}</option>
                  ))}
                </select>
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Mã quốc gia</label>
                <input type="text" value={countryCode} onChange={(e) => setCountryCode(e.target.value)} placeholder="US" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Bước giá tối thiểu *</label>
                <input type="number" step="0.00001" value={minTick} onChange={(e) => setMinTick(parseFloat(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Độ lớn hợp đồng</label>
                <input type="text" value={contractSize} onChange={(e) => setContractSize(e.target.value)} placeholder="5000 giạ /Lot" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Đơn vị hợp đồng</label>
                <input type="text" value={contractUnit} onChange={(e) => setContractUnit(e.target.value)} placeholder="Bushel" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Lô *</label>
                <input type="number" min="1" step="1" value={lot} onChange={(e) => setLot(parseInt(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>KL tối thiểu *</label>
                <input type="number" min="1" step="1" value={minQty} onChange={(e) => setMinQty(parseInt(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Diễn giải đơn vị yết giá</label>
                <input type="text" value={priceUnitDesc} onChange={(e) => setPriceUnitDesc(e.target.value)} placeholder="Cent/giạ" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Đơn vị yết giá *</label>
                <input type="number" step="0.01" value={priceUnit} onChange={(e) => setPriceUnit(parseFloat(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Các tháng đến hạn (cách nhau dấu phẩy)</label>
              <input type="text" value={expiryMonths} onChange={(e) => setExpiryMonths(e.target.value)} placeholder="3,6,9,12" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Ký quỹ (nguyên tệ) *</label>
                <input type="number" value={marginOrig} onChange={(e) => setMarginOrig(parseFloat(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Ký quỹ (VND, tính sẵn)</label>
                <input type="text" value={(marginOrig * 25450).toLocaleString('vi-VN')} disabled style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#848e9c', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tiền tệ *</label>
                <select value={currency} onChange={(e) => setCurrency(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="USD">USD (US Dollar)</option>
                  <option value="JPY">JPY (Japanese Yen)</option>
                  <option value="MYR">MYR (Malaysian Ringgit)</option>
                  <option value="CNY">CNY (Chinese Yuan)</option>
                </select>
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Phí hàng hóa</label>
                <input type="number" step="0.01" value={commodityFee} onChange={(e) => setCommodityFee(parseFloat(e.target.value))} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Trạng thái *</label>
                <select value={commStatus} onChange={(e) => setCommStatus(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="ACTIVE">Hoạt động</option>
                  <option value="INACTIVE">Không hoạt động</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Loại biên độ *</label>
                <select value={bandType} onChange={(e) => setBandType(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="ABSOLUTE">Tuyệt đối</option>
                  <option value="RELATIVE">Tương đối</option>
                </select>
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Giá trị biên độ *</label>
                <input type="text" value={bandValue} onChange={(e) => setBandValue(e.target.value)} required placeholder={bandType === 'RELATIVE' ? 'VD: 7.0 (%)' : 'VD: 150 (số nguyên dương)'} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Giờ giao dịch</label>
                <input type="text" value={tradingHours} onChange={(e) => setTradingHours(e.target.value)} placeholder="08:30-13:15;13:30-19:20" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ marginBottom: 16 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Ghi chú</label>
              <input type="text" value={notes} onChange={(e) => setNotes(e.target.value)} placeholder="Tối đa 4000 ký tự" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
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

/*
 * 09-25 Task 4 - COI Y GIU NGUYEN DU LIEU MO PHONG (DONOTWIRE)
 *
 * Aggregate cua man nay CHUA duoc noi PostgreSQL: adapter tra `errSchemaDrift`
 * (HTTP 501 / `ERR_PARAMS_004`) vi `09_09` bi `CREATE TABLE IF NOT EXISTS` bo qua
 * am tham cho bang da do `000001_core_and_accounts`. Xem `09-27-PLAN.md`.
 *
 * KHONG sua man nay thanh API that khi giu chung du lieu gia - UI se nhan du lieu sai
 * am tham ma khong bao gio bi phat hien. Hay go `09-27` truoc.
 */