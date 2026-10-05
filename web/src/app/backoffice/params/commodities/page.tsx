'use client';

/**
 * 09-27 Task 5 — `params/commodities` đọc API thật.
 *
 * Trước đây màn giữ mảng `INITIAL_COMMODITIES` và luồng "trình duyệt" giả
 * (setState, không ghi gì — kể cả `margin_vnd` được bịa bằng
 * `marginOrig * 25450`). Nay gọi `/params/commodities` thật.
 *
 * Mọi số là **chuỗi decimal** (Rule #1) vì server dùng `decimal.Decimal`. Ô nhập
 * là `type="text"`: `type="number"` + `parseFloat` sẽ ép float. Biểu phí và ký
 * quỹ hiển thị qua `fmtMoney` + `tabular-nums`.
 */

import React, { useCallback, useEffect, useState } from 'react';
import { useBackoffice } from '../../context';
import {
  listCommodities,
  saveCommodity,
  errText,
  fmtMoney,
  TABULAR,
  type CommodityConfig,
} from '@/lib/paramsApi';

export default function CommoditiesPage() {
  const { currentUserId } = useBackoffice();
  const [rows, setRows] = useState<CommodityConfig[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState<{ text: string; error: boolean } | null>(null);

  const [showAddModal, setShowAddModal] = useState(false);
  const [code, setCode] = useState('');
  const [name, setName] = useState('');
  const [group, setGroup] = useState('AGRICULTURE');
  const [exchange, setExchange] = useState('CBOT');
  const [countryCode, setCountryCode] = useState('US');
  const [minTick, setMinTick] = useState('0.00001');
  const [contractSize, setContractSize] = useState('');
  const [contractUnit, setContractUnit] = useState('');
  const [lot, setLot] = useState(1);
  const [minQty, setMinQty] = useState(1);
  const [priceUnitDesc, setPriceUnitDesc] = useState('');
  const [priceUnit, setPriceUnit] = useState('1.0000');
  const [expiryMonths, setExpiryMonths] = useState('3,6,9,12');
  // Ký quỹ gốc là số tiền USD — giữ CHUỖI (Rule #1).
  const [marginOrig, setMarginOrig] = useState('3000.0000');
  const [marginVnd, setMarginVnd] = useState('');
  const [currency, setCurrency] = useState('USD');
  const [commodityFee, setCommodityFee] = useState('0.0000');
  const [commStatus, setCommStatus] = useState('ACTIVE');
  const [bandType, setBandType] = useState('ABSOLUTE');
  const [bandValue, setBandValue] = useState('0.0000');
  const [tradingHours, setTradingHours] = useState('');
  const [notes, setNotes] = useState('');

  const load = useCallback(async () => {
    setLoading(true);
    try {
      setRows(await listCommodities(currentUserId || undefined));
      setMessage(null);
    } catch (err) {
      setMessage({ text: errText(err), error: true });
    } finally {
      setLoading(false);
    }
  }, [currentUserId]);

  useEffect(() => {
    void load();
  }, [load]);

  /** Kiểm chuỗi decimal không dấu phân cách nhóm; trả '' nếu hợp lệ. */
  const decimalError = (label: string, v: string, required: boolean): string | null => {
    const s = v.trim();
    if (s === '') return required ? `${label} là bắt buộc.` : null;
    if (!/^\d{1,18}(\.\d{1,5})?$/.test(s)) {
      return `${label} phải là số thập phân dạng chuỗi (ví dụ 2200.0000).`;
    }
    return null;
  };

  const handleSubmitAdd = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmedCode = code.trim();
    if (!/^[A-Za-z0-9_-]{1,20}$/.test(trimmedCode)) {
      setMessage({ text: 'Mã hàng hóa phải là 1–20 ký tự chữ/số/gạch.', error: true });
      return;
    }

    // Biểu phí/ký quỹ phải là chuỗi decimal hợp lệ trước khi gửi (Rule #1).
    for (const [label, v, req] of [
      ['Bước giá tối thiểu', minTick, true],
      ['Đơn vị báo giá', priceUnit, true],
      ['Ký quỹ gốc', marginOrig, true],
      ['Biểu phí hàng hóa', commodityFee, true],
      ['Giá trị giới hạn', bandValue, false],
      ['Ký quỹ VND', marginVnd, false],
    ] as const) {
      const err = decimalError(label, v, req);
      if (err) {
        setMessage({ text: err, error: true });
        return;
      }
    }

    setSaving(true);
    try {
      await saveCommodity(
        trimmedCode,
        {
          commodity_name: name.trim(),
          commodity_group: group,
          exchange: exchange.trim(),
          country_code: countryCode.trim(),
          min_tick_step: minTick.trim(),
          contract_size: contractSize.trim(),
          contract_unit: contractUnit.trim(),
          lot,
          min_qty: minQty,
          price_quote_desc: priceUnitDesc.trim(),
          price_quote_unit: priceUnit.trim(),
          expiration_months: expiryMonths.trim(),
          margin_original_currency: marginOrig.trim(),
          margin_vnd: marginVnd.trim(),
          currency_code: currency.trim(),
          commodity_fee: commodityFee.trim(),
          status: commStatus,
          price_limit_type: bandType,
          price_limit_value: bandValue.trim(),
          trading_hours: tradingHours.trim(),
          notes: notes.trim(),
          maker_id: currentUserId || undefined,
        },
        currentUserId || undefined,
      );
      await load();
      setShowAddModal(false);
      setCode('');
      setName('');
      setMessage({
        text: `Đã lưu hàng hóa ${trimmedCode} (version 1). Hồ sơ GD 9999 cần Checker duyệt ở màn Hàng chờ.`,
        error: false,
      });
    } catch (err) {
      setMessage({ text: errText(err), error: true });
    } finally {
      setSaving(false);
    }
  };

  const inputStyle: React.CSSProperties = {
    width: '100%', padding: '8px 12px', background: '#0b0e11',
    border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4,
  };
  const labelStyle: React.CSSProperties = {
    display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4,
  };

  return (
    <div style={{ padding: 24, background: '#0b0e11', color: '#eaecef', minHeight: '100vh', fontFamily: "'Inter', sans-serif" }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <div>
          <div className="bo-crumb">
            <span>Tham số hệ thống</span>
            <span>/</span>
            <span className="bo-sub-sm">Quản Lý Danh Mục Hàng Hóa</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', margin: 0 }}>📦 HDSD 2.2.7 - Danh Mục Hàng Hóa Phái Sinh</h1>
          <p style={{ fontSize: 13, color: '#848e9c', margin: '4px 0 0' }}>Khai báo hàng hóa, ký quỹ gốc quy đổi và biểu phí giao dịch</p>
        </div>
        <div style={{ display: 'flex', gap: 10 }}>
          <button onClick={() => void load()} disabled={loading} style={{
            background: '#2b3139', color: '#eaecef', border: '1px solid #2b3139', padding: '8px 14px', borderRadius: 4, cursor: loading ? 'wait' : 'pointer', opacity: loading ? 0.6 : 1,
          }}>
            {loading ? 'Đang tải…' : 'Tải lại'}
          </button>
          <button onClick={() => setShowAddModal(true)} style={{
            background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer'
          }}>+ Thêm Hàng Hóa (GD 9999)</button>
        </div>
      </div>

      {message && (
        <div style={{
          padding: 12, borderRadius: 6, marginBottom: 16, fontSize: 13, fontWeight: 500,
          background: message.error ? 'rgba(246,70,93,0.15)' : 'rgba(14,203,129,0.15)',
          color: message.error ? '#f6465d' : '#0ecb81',
          border: `1px solid ${message.error ? '#f6465d' : '#0ecb81'}`,
        }}>
          {message.text}
        </div>
      )}

      <div style={{ background: '#1e2329', borderRadius: 8, border: '1px solid #2b3139', overflow: 'auto' }}>
        {/* `TABULAR` là CSSProperties (fontVariantNumeric) nên gộp vào `style`,
            không đặt làm className. */}
        <table style={{ ...TABULAR, width: '100%', borderCollapse: 'collapse', textAlign: 'left', fontSize: 13, fontFamily: "'JetBrains Mono', monospace" }}>
          <thead>
            <tr style={{ background: '#181a20', borderBottom: '1px solid #2b3139', color: '#848e9c', fontFamily: "'Inter', sans-serif" }}>
              <th style={{ padding: 12 }}>Mã HH</th>
              <th style={{ padding: 12 }}>Tên Hàng Hóa</th>
              <th style={{ padding: 12 }}>Nhóm</th>
              <th style={{ padding: 12 }}>Sàn</th>
              <th style={{ padding: 12, textAlign: 'right' }}>Bước Giá</th>
              <th style={{ padding: 12, textAlign: 'right' }}>Ký Quỹ Gốc</th>
              <th style={{ padding: 12 }}>NTG</th>
              <th style={{ padding: 12, textAlign: 'right' }}>Biểu Phí</th>
              <th style={{ padding: 12 }}>Version</th>
              <th style={{ padding: 12 }}>Trạng Thái</th>
            </tr>
          </thead>
          <tbody>
            {loading && rows.length === 0 && (
              <tr><td colSpan={10} style={{ padding: 24, textAlign: 'center', color: '#848e9c', fontFamily: "'Inter', sans-serif" }}>Đang tải dữ liệu từ máy chủ…</td></tr>
            )}
            {!loading && rows.length === 0 && (
              <tr><td colSpan={10} style={{ padding: 24, textAlign: 'center', color: '#848e9c', fontFamily: "'Inter', sans-serif" }}>Chưa khai báo hàng hóa nào.</td></tr>
            )}
            {!loading && rows.map((c) => (
              <tr key={c.commodity_code} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: 12, fontWeight: 700, color: '#fcd535' }}>{c.commodity_code}</td>
                <td style={{ padding: 12, fontFamily: "'Inter', sans-serif", fontWeight: 500 }}>{c.commodity_name || <span style={{ color: '#848e9c' }}>—</span>}</td>
                <td style={{ padding: 12, fontFamily: "'Inter', sans-serif" }}>{c.commodity_group}</td>
                <td style={{ padding: 12, fontFamily: "'Inter', sans-serif" }}>{c.exchange}</td>
                {/* Số: giữ nguyên chuỗi từ server, chèn dấu phân cách trên CHUỖI. */}
                <td style={{ padding: 12, textAlign: 'right' }}>{c.min_tick_step}</td>
                <td style={{ padding: 12, textAlign: 'right', color: '#fcd535', fontWeight: 600 }}>{fmtMoney(c.margin_original_currency)}</td>
                <td style={{ padding: 12, fontFamily: "'Inter', sans-serif" }}>{c.currency_code}</td>
                <td style={{ padding: 12, textAlign: 'right', color: '#0ecb81' }}>{fmtMoney(c.commodity_fee)}</td>
                <td style={{ padding: 12, color: '#848e9c' }}>{c.version_id}</td>
                <td style={{ padding: 12, fontFamily: "'Inter', sans-serif" }}>{c.status && (
                  <span style={{ background: 'rgba(14,203,129,0.15)', color: '#0ecb81', padding: '2px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600 }}>{c.status}</span>
                )}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {showAddModal && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <form onSubmit={handleSubmitAdd} style={{ background: '#1e2329', padding: 24, borderRadius: 8, width: 520, border: '1px solid #2b3139', maxHeight: '90vh', overflowY: 'auto' }}>
            <h3 style={{ margin: '0 0 16px', color: '#fcd535' }}>GD 9999 - Khai Báo Hàng Hóa</h3>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={labelStyle}>Mã Hàng Hóa *</label>
                <input type="text" value={code} onChange={(e) => setCode(e.target.value)} required placeholder="ZLE" style={inputStyle} />
              </div>
              <div>
                <label style={labelStyle}>Tên Hàng Hóa *</label>
                <input type="text" value={name} onChange={(e) => setName(e.target.value)} required placeholder="Dầu Đậu Tương" style={inputStyle} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={labelStyle}>Nhóm *</label>
                <select value={group} onChange={(e) => setGroup(e.target.value)} style={inputStyle}>
                  <option value="AGRICULTURE">Nông nghiệp</option>
                  <option value="METALS">Kim loại</option>
                  <option value="ENERGY">Năng lượng</option>
                  <option value="INDUSTRIAL">Công nghiệp</option>
                </select>
              </div>
              <div>
                <label style={labelStyle}>Sàn *</label>
                <input type="text" value={exchange} onChange={(e) => setExchange(e.target.value)} required placeholder="CBOT" style={inputStyle} />
              </div>
              <div>
                <label style={labelStyle}>Quốc gia</label>
                <input type="text" value={countryCode} onChange={(e) => setCountryCode(e.target.value)} placeholder="US" style={inputStyle} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={labelStyle}>Bước giá tối thiểu *</label>
                <input type="text" inputMode="decimal" value={minTick} onChange={(e) => setMinTick(e.target.value)} required placeholder="0.00001" className="tabular-nums" style={inputStyle} />
              </div>
              <div>
                <label style={labelStyle}>Ký quỹ gốc (NTG) *</label>
                <input type="text" inputMode="decimal" value={marginOrig} onChange={(e) => setMarginOrig(e.target.value)} required placeholder="3000.0000" className="tabular-nums" style={inputStyle} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={labelStyle}>Ký quỹ quy đổi (VND)</label>
                <input type="text" inputMode="decimal" value={marginVnd} onChange={(e) => setMarginVnd(e.target.value)} placeholder="để trống nếu chưa quy đổi" className="tabular-nums" style={inputStyle} />
              </div>
              <div>
                <label style={labelStyle}>Biểu phí hàng hóa *</label>
                <input type="text" inputMode="decimal" value={commodityFee} onChange={(e) => setCommodityFee(e.target.value)} required placeholder="2.5000" className="tabular-nums" style={inputStyle} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={labelStyle}>Nhóm Hợp Đồng</label>
                <input type="text" value={contractSize} onChange={(e) => setContractSize(e.target.value)} placeholder="60000 lbs/Lot" style={inputStyle} />
              </div>
              <div>
                <label style={labelStyle}>Đơn Vị HĐ</label>
                <input type="text" value={contractUnit} onChange={(e) => setContractUnit(e.target.value)} placeholder="Pound" style={inputStyle} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={labelStyle}>Mô Tả Đơn Vị Báo Giá</label>
                <input type="text" value={priceUnitDesc} onChange={(e) => setPriceUnitDesc(e.target.value)} placeholder="Cent/pound" style={inputStyle} />
              </div>
              <div>
                <label style={labelStyle}>Đơn Vị Báo Giá *</label>
                <input type="text" inputMode="decimal" value={priceUnit} onChange={(e) => setPriceUnit(e.target.value)} required placeholder="1.0000" className="tabular-nums" style={inputStyle} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={labelStyle}>Tháng Đáo Hạn</label>
                <input type="text" value={expiryMonths} onChange={(e) => setExpiryMonths(e.target.value)} placeholder="3,6,9,12" style={inputStyle} />
              </div>
              <div>
                <label style={labelStyle}>Tiền tệ *</label>
                <input type="text" value={currency} onChange={(e) => setCurrency(e.target.value)} required placeholder="USD" style={inputStyle} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={labelStyle}>Kiểu Giới Hạn Giá</label>
                <select value={bandType} onChange={(e) => setBandType(e.target.value)} style={inputStyle}>
                  <option value="ABSOLUTE">Tuyệt đối</option>
                  <option value="RELATIVE">Tương đối</option>
                </select>
              </div>
              <div>
                <label style={labelStyle}>Giá Trị Giới Hạn</label>
                <input type="text" inputMode="decimal" value={bandValue} onChange={(e) => setBandValue(e.target.value)} placeholder="0.0000" className="tabular-nums" style={inputStyle} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={labelStyle}>Giờ Giao Dịch</label>
                <input type="text" value={tradingHours} onChange={(e) => setTradingHours(e.target.value)} placeholder="08:30-13:15;13:30-19:20" style={inputStyle} />
              </div>
              <div>
                <label style={labelStyle}>Trạng Thái *</label>
                <select value={commStatus} onChange={(e) => setCommStatus(e.target.value)} style={inputStyle}>
                  <option value="ACTIVE">Hoạt động</option>
                  <option value="INACTIVE">Ngừng</option>
                </select>
              </div>
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={labelStyle}>Ghi Chú</label>
              <input type="text" value={notes} onChange={(e) => setNotes(e.target.value)} style={inputStyle} />
            </div>
            <div style={{ fontSize: 12, color: '#848e9c', marginBottom: 12 }}>
              Số tiền và tỷ lệ nhập dưới dạng <b>chuỗi</b> — không làm tròn qua float.
              {lot > 0 && minQty > 0 ? '' : ' Lot và khối lượng tối thiểu phải ≥ 1.'}
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" onClick={() => setShowAddModal(false)} style={{ background: '#2b3139', color: '#eaecef', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Hủy</button>
              <button type="submit" disabled={saving} style={{ background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: saving ? 'wait' : 'pointer', opacity: saving ? 0.6 : 1 }}>
                {saving ? 'Đang lưu…' : 'Lưu Hàng Hóa'}
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}