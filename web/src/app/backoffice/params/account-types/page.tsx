'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';

interface AccountType {
  account_type_code: string;
  account_type_name: string;
  category: string;
  nature: string;
  margin_basket: string;
  limit_basket: string;
  maint_margin_pct: number;
  call_margin_pct: number;
  force_close_pct: number;
  use_for: string;
  status: string;
}

const INITIAL_TYPES: AccountType[] = [
  {
    account_type_code: 'ACC_MARGIN_STD',
    account_type_name: 'Tài Khoản Ký Quỹ Tiêu Chuẩn',
    category: 'MARGIN_M',
    nature: 'NORMAL_N',
    margin_basket: 'MB_STANDARD',
    limit_basket: 'PL_STANDARD',
    maint_margin_pct: 80.0,
    call_margin_pct: 70.0,
    force_close_pct: 50.0,
    use_for: 'STANDARD',
    status: 'ACTIVE',
  },
  {
    account_type_code: 'ACC_MARGIN_COMPLIANCE',
    account_type_name: 'Tài Khoản Ký Quỹ An Toàn Tuân Thủ',
    category: 'MARGIN_M',
    nature: 'COMPLIANCE_C',
    margin_basket: 'MB_COMPLIANCE_120',
    limit_basket: 'PL_STRICT_RISK',
    maint_margin_pct: 85.0,
    call_margin_pct: 75.0,
    force_close_pct: 60.0,
    use_for: 'STANDARD',
    status: 'ACTIVE',
  },
];

export default function AccountTypesPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [types, setTypes] = useState<AccountType[]>(INITIAL_TYPES);
  const [showAddModal, setShowAddModal] = useState(false);
  const [code, setCode] = useState('');
  const [name, setName] = useState('');
  const [maintPct, setMaintPct] = useState(80);
  const [callPct, setCallPct] = useState(70);
  const [forcePct, setForcePct] = useState(50);
  const [acctKind, setAcctKind] = useState('M');
  const [acctNature, setAcctNature] = useState('C');
  const [marginBasket, setMarginBasket] = useState('MB_STANDARD');
  const [limitBasket, setLimitBasket] = useState('PL_STANDARD');
  const [useFor, setUseFor] = useState('STANDARD');
  const [acctStatus, setAcctStatus] = useState('ACTIVE');
  const [message, setMessage] = useState('');
  const [pendingTx, setPendingTx] = useState<{ id: string; type: AccountType; makerId: string } | null>(null);

  const handleSubmitAdd = (e: React.FormEvent) => {
    e.preventDefault();

    // Threshold Hierarchy Validation Rule
    if (maintPct < callPct) {
      setMessage('❌ Lỗi quy tắc: Tỷ lệ Ký Quỹ Duy Trì (Maintenance) phải >= Call Margin!');
      return;
    }
    if (callPct <= forcePct) {
      setMessage('❌ Lỗi quy tắc: Tỷ lệ Call Margin phải > Force Close!');
      return;
    }
    // HDSD: 3 tỷ lệ là số nguyên dương >= 0, <= 100%
    for (const [label, v] of [['Duy trì', maintPct], ['Call', callPct], ['Force Close', forcePct]] as const) {
      if (!Number.isFinite(v) || v < 0 || v > 100) {
        setMessage(`❌ Lỗi quy tắc: Tỷ lệ ${label} phải trong khoảng 0–100%!`);
        return;
      }
    }

    const newT: AccountType = {
      account_type_code: code,
      account_type_name: name,
      category: acctKind === 'M' ? 'MARGIN_M' : 'TRADING_T',
      nature: acctNature,
      margin_basket: marginBasket,
      limit_basket: limitBasket,
      maint_margin_pct: maintPct,
      call_margin_pct: callPct,
      force_close_pct: forcePct,
      use_for: useFor,
      status: acctStatus,
    };
    setPendingTx({
      id: `GD-9999-ACCTYPE-${Date.now().toString().slice(-4)}`,
      type: newT,
      makerId: currentUserId,
    });
    setMessage(`[GD 9999] Đã trình duyệt khai báo Loại hình tài khoản ${code}. Đang chờ Checker duyệt!`);
    setShowAddModal(false);
  };

  const handleApproveTx = () => {
    if (!pendingTx) return;

    if (pendingTx.makerId === currentUserId) {
      setMessage(`❌ [SOD BREACH SEV-1]: Checker (${currentUserId}) trùng với Maker (${pendingTx.makerId})!`);
      return;
    }

    setTypes(prev => [...prev, pendingTx.type]);
    setMessage(`✅ [GD 9999 APPROVED]: Đã duyệt thành công Loại hình tài khoản ${pendingTx.type.account_type_code}!`);
    setPendingTx(null);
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
          <p style={{ fontSize: 13, color: '#848e9c', margin: '4px 0 0' }}>Cấu hình danh mục loại hình tài khoản giao dịch, ngưỡng tỷ lệ Ký quỹ duy trì & Cưỡng chế</p>
        </div>
        <button onClick={() => setShowAddModal(true)} style={{
          background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer'
        }}>+ Khai Báo Loại Hình TK (GD 9999)</button>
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
              <h3 style={{ margin: '8px 0 4px', fontSize: 14 }}>Chờ duyệt Loại hình TK: <code>{pendingTx.type.account_type_code}</code></h3>
              <p style={{ margin: 0, fontSize: 12, color: '#848e9c' }}>Tên: <b>{pendingTx.type.account_type_name}</b> | Duy trì: <b>{pendingTx.type.maint_margin_pct}%</b> | Call: <b>{pendingTx.type.call_margin_pct}%</b> | Force Close: <b>{pendingTx.type.force_close_pct}%</b> | Maker: <code>{pendingTx.makerId}</code></p>
            </div>
            <div style={{ display: 'flex', gap: 10 }}>
              <button onClick={handleApproveTx} style={{ background: '#0ecb81', color: '#fff', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' }}>Duyệt Loại TK</button>
              <button onClick={() => { setPendingTx(null); setMessage('Đã hủy giao dịch pending'); }} style={{ background: '#2b3139', color: '#848e9c', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Từ chối</button>
            </div>
          </div>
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
              <th style={{ padding: 12 }}>Rổ Ký Quỹ Gắn Cùng</th>
              <th style={{ padding: 12 }}>KQ Duy Trì (%)</th>
              <th style={{ padding: 12 }}>Call Margin (%)</th>
              <th style={{ padding: 12 }}>Force Close (%)</th>
              <th style={{ padding: 12 }}>Trạng Thái</th>
            </tr>
          </thead>
          <tbody>
            {types.map((t) => (
              <tr key={t.account_type_code} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: 12, fontWeight: 700, color: '#fcd535' }}>{t.account_type_code}</td>
                <td style={{ padding: 12, fontWeight: 500 }}>{t.account_type_name}</td>
                <td style={{ padding: 12 }}><span style={{ background: '#2b3139', padding: '2px 8px', borderRadius: 4, fontSize: 11 }}>{t.category}</span></td>
                <td style={{ padding: 12 }}><span style={{ background: '#2b3139', padding: '2px 8px', borderRadius: 4, fontSize: 11 }}>{t.nature}</span></td>
                <td style={{ padding: 12, color: '#848e9c' }}>{t.margin_basket}</td>
                <td style={{ padding: 12, fontVariantNumeric: 'tabular-nums', fontWeight: 600, color: '#0ecb81' }}>{t.maint_margin_pct}%</td>
                <td style={{ padding: 12, fontVariantNumeric: 'tabular-nums', fontWeight: 600, color: '#fcd535' }}>{t.call_margin_pct}%</td>
                <td style={{ padding: 12, fontVariantNumeric: 'tabular-nums', fontWeight: 600, color: '#f6465d' }}>{t.force_close_pct}%</td>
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
                  <option value="M">Ký quỹ (M)</option>
                  <option value="T">Giao dịch (T)</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tính chất *</label>
                <select value={acctNature} onChange={(e) => setAcctNature(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                  <option value="C">Tuân thủ (C)</option>
                  <option value="S">Hệ thống (S)</option>
                  <option value="N">Sản phẩm (N)</option>
                </select>
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, marginBottom: 12 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Rổ Hệ số ký quỹ</label>
                <input type="text" value={marginBasket} onChange={(e) => setMarginBasket(e.target.value)} placeholder="MB_STANDARD" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Rổ Hạn mức</label>
                <input type="text" value={limitBasket} onChange={(e) => setLimitBasket(e.target.value)} placeholder="PL_STANDARD" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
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
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 10, marginBottom: 16 }}>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Duy trì (%)</label>
                <input type="number" value={maintPct} onChange={(e) => setMaintPct(parseFloat(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Call (%)</label>
                <input type="number" value={callPct} onChange={(e) => setCallPct(parseFloat(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Force Close (%)</label>
                <input type="number" value={forcePct} onChange={(e) => setForcePct(parseFloat(e.target.value))} required style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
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