'use client';

/**
 * 09-27 Task 5 — `params/account-types` đọc API thật.
 *
 * Trước đây màn này giữ mảng `INITIAL_TYPES` và một luồng "trình duyệt" giả
 * (setState, không ghi gì). Nay gọi `/params/account-types` thật, đọc từ
 * PostgreSQL.
 *
 * Ba ngưỡng ký quỹ là **chuỗi decimal** (Rule #1): server dùng
 * `decimal.Decimal` nên JSON ra chuỗi. Ô nhập cũng là `type="text"` — dùng
 * `type="number"` sẽ ép qua `parseFloat`, đúng thứ Rule #1 cấm. Thứ tự ngưỡng
 * (`duy trì ≥ call > force close`) kiểm ở biên trước khi gửi, và server kiểm
 * lại.
 */

import React, { useCallback, useEffect, useState } from 'react';
import { useBackoffice } from '../../context';
import {
  listAccountTypes,
  saveAccountType,
  errText,
  type AccountTypeConfig,
} from '@/lib/paramsApi';

export default function AccountTypesPage() {
  const { currentUserId } = useBackoffice();
  const [rows, setRows] = useState<AccountTypeConfig[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState<{ text: string; error: boolean } | null>(null);

  const [showAddModal, setShowAddModal] = useState(false);
  const [code, setCode] = useState('');
  const [name, setName] = useState('');
  // Ngưỡng giữ dạng CHUỖI từ lúc nhập, không đi qua number.
  const [maintPct, setMaintPct] = useState('80.00');
  const [callPct, setCallPct] = useState('70.00');
  const [forcePct, setForcePct] = useState('50.00');
  const [acctKind, setAcctKind] = useState('MARGIN_M');
  const [acctNature, setAcctNature] = useState('NORMAL_N');
  const [marginBasket, setMarginBasket] = useState('');
  const [limitBasket, setLimitBasket] = useState('');
  const [useFor, setUseFor] = useState('STANDARD');
  const [acctStatus, setAcctStatus] = useState('ACTIVE');

  const load = useCallback(async () => {
    setLoading(true);
    try {
      setRows(await listAccountTypes(currentUserId || undefined));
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

  /**
   * So sánh ngưỡng bằng **string decimal** mà không `Number(...)`.
   * Chuỗi "80.00" vs "70.00": so sánh số thực là cần thiết vì "9" < "10" theo
   * thứ tự chuỗi. Cách rẻ nhất đúng: tách phần nguyên/thập phân rồi so từng
   * chữ số. Ngưỡng là phần trăm 0–100 nên độ chính xác này là quá đủ.
   */
  const compareDecimalStrings = (a: string, b: string): number => {
    const [ai, af = ''] = a.trim().split('.');
    const [bi, bf = ''] = b.trim().split('.');
    const aiN = ai.replace(/^0+(?=\d)/, '') || '0';
    const biN = bi.replace(/^0+(?=\d)/, '') || '0';
    if (aiN.length !== biN.length) return aiN.length - biN.length;
    if (aiN !== biN) return aiN < biN ? -1 : 1;
    const width = Math.max(af.length, bf.length);
    const ap = af.padEnd(width, '0');
    const bp = bf.padEnd(width, '0');
    if (ap === bp) return 0;
    return ap < bp ? -1 : 1;
  };

  const isValidPct = (v: string): boolean => {
    const s = v.trim();
    if (!/^\d{1,3}(\.\d{1,4})?$/.test(s)) return false;
    return compareDecimalStrings(s, '0') >= 0 && compareDecimalStrings(s, '100') <= 0;
  };

  const handleSubmitAdd = async (e: React.FormEvent) => {
    e.preventDefault();
    const m = maintPct.trim();
    const c = callPct.trim();
    const f = forcePct.trim();

    for (const [label, v] of [['Duy trì', m], ['Call', c], ['Force Close', f]] as const) {
      if (!isValidPct(v)) {
        setMessage({ text: `Tỷ lệ ${label} phải là số 0–100 (ví dụ 80.00).`, error: true });
        return;
      }
    }
    if (compareDecimalStrings(m, c) < 0) {
      setMessage({ text: 'Tỷ lệ Ký Quỹ Duy Trì phải ≥ Call Margin.', error: true });
      return;
    }
    if (compareDecimalStrings(c, f) <= 0) {
      setMessage({ text: 'Tỷ lệ Call Margin phải > Force Close.', error: true });
      return;
    }

    setSaving(true);
    try {
      await saveAccountType(
        code.trim(),
        {
          account_type_name: name.trim(),
          account_category: acctKind,
          nature: acctNature,
          applicable_subtype: useFor,
          status: acctStatus,
          maintenance_margin_pct: m,
          call_margin_pct: c,
          force_close_pct: f,
          margin_basket_id: marginBasket.trim(),
          limit_basket_id: limitBasket.trim(),
          maker_id: currentUserId || undefined,
        },
        currentUserId || undefined,
      );
      await load();
      setShowAddModal(false);
      setCode('');
      setName('');
      setMessage({
        text: `Đã lưu loại hình tài khoản ${code.trim()} (version 1). Hồ sơ GD 9999 cần Checker duyệt ở màn Hàng chờ.`,
        error: false,
      });
    } catch (err) {
      setMessage({ text: errText(err), error: true });
    } finally {
      setSaving(false);
    }
  };

  return (
    <div style={{ padding: 24, background: '#0b0e11', color: '#eaecef', minHeight: '100vh', fontFamily: "'Inter', sans-serif" }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <div>
          <div className="bo-crumb">
            <span>Tham số hệ thống</span>
            <span>/</span>
            <span className="bo-sub-sm">Quản Lý Loại Hình Tài Khoản</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', margin: 0 }}>📋 HDSD 2.2.12 - Khai Báo Loại Hình Tài Khoản</h1>
          <p style={{ fontSize: 13, color: '#848e9c', margin: '4px 0 0' }}>Cấu hình danh mục loại hình tài khoản giao dịch, ngưỡng tỷ lệ Ký quỹ duy trì &amp; Cưỡng chế</p>
        </div>
        <div style={{ display: 'flex', gap: 10 }}>
          <button onClick={() => void load()} disabled={loading} style={{
            background: '#2b3139', color: '#eaecef', border: '1px solid #2b3139', padding: '8px 14px', borderRadius: 4, cursor: loading ? 'wait' : 'pointer', opacity: loading ? 0.6 : 1,
          }}>
            {loading ? 'Đang tải…' : 'Tải lại'}
          </button>
          <button onClick={() => setShowAddModal(true)} style={{
            background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer'
          }}>+ Khai Báo Loại Hình TK (GD 9999)</button>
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

      <div style={{ background: '#1e2329', borderRadius: 8, border: '1px solid #2b3139', overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'left', fontSize: 13 }}>
          <thead>
            <tr style={{ background: '#181a20', borderBottom: '1px solid #2b3139', color: '#848e9c' }}>
              <th style={{ padding: 12 }}>Mã Loại TK</th>
              <th style={{ padding: 12 }}>Tên Loại Hình Tài Khoản</th>
              <th style={{ padding: 12 }}>Phân Loại</th>
              <th style={{ padding: 12 }}>Tính Chất</th>
              <th style={{ padding: 12 }}>Rổ Ký Quỹ</th>
              <th style={{ padding: 12 }}>Rổ Hạn Mức</th>
              <th style={{ padding: 12 }}>Duy Trì (%)</th>
              <th style={{ padding: 12 }}>Call Margin (%)</th>
              <th style={{ padding: 12 }}>Force Close (%)</th>
              <th style={{ padding: 12 }}>Dùng Cho</th>
              <th style={{ padding: 12 }}>Version</th>
              <th style={{ padding: 12 }}>Trạng Thái</th>
            </tr>
          </thead>
          <tbody className="tabular-nums">
            {loading && rows.length === 0 && (
              <tr><td colSpan={12} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>Đang tải dữ liệu từ máy chủ…</td></tr>
            )}
            {!loading && rows.length === 0 && (
              <tr><td colSpan={12} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>Chưa khai báo loại hình tài khoản nào.</td></tr>
            )}
            {!loading && rows.map((t) => (
              <tr key={t.account_type_code} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: 12, fontWeight: 700, color: '#fcd535' }}>{t.account_type_code}</td>
                <td style={{ padding: 12, fontWeight: 500 }}>{t.account_type_name}</td>
                <td style={{ padding: 12 }}><span style={{ background: '#2b3139', padding: '2px 8px', borderRadius: 4, fontSize: 11 }}>{t.account_category}</span></td>
                <td style={{ padding: 12 }}><span style={{ background: '#2b3139', padding: '2px 8px', borderRadius: 4, fontSize: 11 }}>{t.nature}</span></td>
                {/* Rổ có thể NULL (chưa gắn) — hiện dấu gạch thay vì chuỗi rỗng. */}
                <td style={{ padding: 12, color: '#848e9c' }}>{t.margin_basket_id || '—'}</td>
                <td style={{ padding: 12, color: '#848e9c' }}>{t.limit_basket_id || '—'}</td>
                {/* Ngưỡng: hiển thị NGUYÊN CHUỖI — không Number(), không % (chuỗi đã có 2 chữ số). */}
                <td style={{ padding: 12, fontWeight: 600, color: '#0ecb81' }}>{t.maintenance_margin_pct}</td>
                <td style={{ padding: 12, fontWeight: 600, color: '#fcd535' }}>{t.call_margin_pct}</td>
                <td style={{ padding: 12, fontWeight: 600, color: '#f6465d' }}>{t.force_close_pct}</td>
                <td style={{ padding: 12, color: '#848e9c' }}>{t.applicable_subtype}</td>
                <td style={{ padding: 12, color: '#848e9c' }}>{t.version_id}</td>
                <td style={{ padding: 12 }}>
                  <span style={{ background: 'rgba(14,203,129,0.15)', color: '#0ecb81', padding: '2px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600 }}>{t.status}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {showAddModal && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <form onSubmit={handleSubmitAdd} style={{ background: '#1e2329', padding: 24, borderRadius: 8, width: 460, border: '1px solid #2b3139' }}>
            <h3 style={{ margin: '0 0 16px', color: '#fcd535' }}>GD 9999 - Khai Báo Loại Hình Tài Khoản</h3>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Mã Loại TK</label>
              <input type="text" value={code} onChange={(e) => setCode(e.target.value)} required placeholder="ACC_VIP_PRO" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tên Loại Hình TK</label>
              <input type="text" value={name} onChange={(e) => setName(e.target.value)} required placeholder="Tài Khoản Ký Quỹ VIP Pro" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Loại tài khoản *</label>
                <select value={acctKind} onChange={(e) => setAcctKind(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="MARGIN_M">Ký quỹ (M)</option>
                  <option value="TRADING_T">Giao dịch (T)</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tính chất *</label>
                <select value={acctNature} onChange={(e) => setAcctNature(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="NORMAL_N">Sản phẩm (N)</option>
                  <option value="COMPLIANCE_C">Tuân thủ (C)</option>
                  <option value="SYSTEM_S">Hệ thống (S)</option>
                </select>
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Rổ Hệ số ký quỹ</label>
                <input type="text" value={marginBasket} onChange={(e) => setMarginBasket(e.target.value)} placeholder="để trống nếu chưa gắn" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Rổ Hạn mức</label>
                <input type="text" value={limitBasket} onChange={(e) => setLimitBasket(e.target.value)} placeholder="để trống nếu chưa gắn" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Sử dụng cho loại TK *</label>
                <select value={useFor} onChange={(e) => setUseFor(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="STANDARD">Sàn tiêu chuẩn (CBOT, CME..)</option>
                  <option value="LME">LME</option>
                  <option value="SPREAD">Spread</option>
                  <option value="NANO">Nano-sized</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Trạng thái *</label>
                <select value={acctStatus} onChange={(e) => setAcctStatus(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="ACTIVE">Hoạt động</option>
                  <option value="INACTIVE">Không hoạt động</option>
                </select>
              </div>
            </div>
            {/* Ô nhập là TEXT + giữ chuỗi: `type="number"` + `parseFloat` sẽ ép
                float — đúng thứ Rule #1 cấm (và làm mất chữ số ở biên). */}
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 10, marginBottom: 16 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Duy trì (%)</label>
                <input type="text" inputMode="decimal" value={maintPct} onChange={(e) => setMaintPct(e.target.value)} required placeholder="80.00" className="tabular-nums" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Call (%)</label>
                <input type="text" inputMode="decimal" value={callPct} onChange={(e) => setCallPct(e.target.value)} required placeholder="70.00" className="tabular-nums" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Force Close (%)</label>
                <input type="text" inputMode="decimal" value={forcePct} onChange={(e) => setForcePct(e.target.value)} required placeholder="50.00" className="tabular-nums" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
            </div>
            <div style={{ fontSize: 12, color: '#848e9c', marginBottom: 12 }}>
              Thứ tự bắt buộc: Duy trì ≥ Call &gt; Force Close.
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" onClick={() => setShowAddModal(false)} style={{ background: '#2b3139', color: '#eaecef', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Hủy</button>
              <button type="submit" disabled={saving} style={{ background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: saving ? 'wait' : 'pointer', opacity: saving ? 0.6 : 1 }}>
                {saving ? 'Đang lưu…' : 'Lưu Loại Hình TK'}
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}