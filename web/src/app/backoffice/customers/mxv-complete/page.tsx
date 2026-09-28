'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useMxvStore, createDecision, reviewTxn, type MxvTxn } from '../_mxvStore';

const tdStyle: React.CSSProperties = { padding: '12px 16px' };

export default function MxvCompletePage() {
  const [activeTab, setActiveTab] = useState<'COMPLETE' | 'REVIEW'>('COMPLETE');
  const { txns } = useMxvStore();
  const [selected, setSelected] = useState<MxvTxn | null>(null);
  const [action, setAction] = useState<'COMPLETE' | 'REJECT' | 'APPROVE_TXN' | 'REJECT_TXN' | null>(null);
  const [reason, setReason] = useState('');
  const [actorId, setActorId] = useState('1002');
  const [errorMsg, setErrorMsg] = useState('');
  const [successMsg, setSuccessMsg] = useState('');

  const openAction = (txn: MxvTxn, a: 'COMPLETE' | 'REJECT') => {
    setSelected(txn);
    setAction(a);
    setReason('');
    setErrorMsg('');
    setSuccessMsg('');
  };

  const openReview = (txn: MxvTxn, a: 'APPROVE_TXN' | 'REJECT_TXN') => {
    setSelected(txn);
    setAction(a);
    setReason('');
    setErrorMsg('');
    setSuccessMsg('');
  };

  const closePopup = () => {
    setSelected(null);
    setAction(null);
    setReason('');
    setErrorMsg('');
  };

  const handleConfirm = () => {
    if (!selected || !action) return;
    setErrorMsg('');

    if (action === 'COMPLETE' || action === 'REJECT') {
      const res = createDecision(
        selected.sub_account_no,
        action === 'COMPLETE' ? 'DC03' : 'DC02',
        actorId,
        reason
      );
      if (!res.ok) {
        setErrorMsg(res.error);
        return;
      }
      setSuccessMsg(
        action === 'COMPLETE'
          ? `Đã sinh GD ${res.dc_id} (Hoàn tất mở tài khoản MXV) chờ duyệt.`
          : `Đã sinh GD ${res.dc_id} (Từ chối mở tài khoản MXV) chờ duyệt.`
      );
    } else {
      // Duyệt / Từ chối GD qua store (SoD + lý do kiểm tra trong store, câu chữ giữ nguyên)
      const res = reviewTxn(selected.dc_id, action === 'APPROVE_TXN', actorId, reason);
      if (!res.ok) {
        setErrorMsg(res.error);
        return;
      }
      if (action === 'APPROVE_TXN' && selected.dc_type === 'DC03') {
        setSuccessMsg(`Đã duyệt ${selected.dc_id} — trạng thái MXV tài khoản ${selected.sub_account_no} thành Hoạt động.`);
      } else if (action === 'APPROVE_TXN' && selected.dc_type === 'DC02') {
        setSuccessMsg(`Đã duyệt ${selected.dc_id} — revert trạng thái mở tài khoản ${selected.sub_account_no}.`);
      } else {
        const next = action === 'APPROVE_TXN' ? 'APPROVED' : 'REJECTED';
        setSuccessMsg(`Đã ${next === 'APPROVED' ? 'duyệt' : 'từ chối'} GD ${selected.dc_id}.`);
      }
    }
    setSelected(null);
    setAction(null);
    setReason('');
  };

  const pendingDc01 = txns.filter((t) => t.dc_type === 'DC01' && t.status === 'PENDING');
  const pendingReview = txns.filter((t) => (t.dc_type === 'DC02' || t.dc_type === 'DC03') && t.status === 'PENDING');

  const dcPill = (t: string) => {
    const map: Record<string, [string, string, string]> = {
      DC01: ['rgba(252,213,53,0.12)', 'var(--primary, #fcd535)', 'rgba(252,213,53,0.3)'],
      DC02: ['var(--trading-down-bg, rgba(246,70,93,0.12))', 'var(--trading-down, #f6465d)', 'rgba(246,70,93,0.3)'],
      DC03: ['var(--trading-up-bg, rgba(14,203,129,0.12))', 'var(--trading-up, #0ecb81)', 'rgba(14,203,129,0.3)'],
    };
    const [bg, fg, bd] = map[t] ?? ['var(--surface-elevated-dark, #2b3139)', 'var(--text-muted, #707a8a)', 'var(--hairline-on-dark, #2b3139)'];
    return (
      <span style={{ display: 'inline-block', padding: '2px 10px', fontSize: 12, fontWeight: 700, borderRadius: 'var(--radius-sm, 4px)', background: bg, color: fg, border: `1px solid ${bd}` }}>
        {t}
      </span>
    );
  };

  const statusPill = (s: MxvTxn['status']) => {
    if (s === 'PENDING') {
      return <span className="bo-pill is-warn">Chờ duyệt</span>;
    }
    if (s === 'APPROVED') {
      return <span className="bo-pill is-ok">Đã duyệt</span>;
    }
    return <span className="bo-pill is-err">Từ chối</span>;
  };

  return (
    <div className="bo-page">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/customers">Quản lý Khách hàng</Link>
            <span>/</span>
            <span className="cur">Hoàn tất / Từ chối</span>
          </div>
          <h1 className="bo-h1">Hoàn Tất / Từ Chối Mở Tài Khoản MXV (HDSD 2.3.3–2.3.4)</h1>
          <p className="bo-sub-sm">Xử lý thủ công khi không kết nối MXV: hoàn tất sinh DC03, từ chối sinh DC02 (bắt buộc lý do), duyệt GD kèm SoD.</p>
        </div>
      </div>

      {successMsg && <div className="bo-banner is-ok">{successMsg}</div>}

      <div className="bo-tabs">
        {([
          { key: 'COMPLETE', label: '1. Hoàn tất / Từ chối mở TK' },
          { key: 'REVIEW', label: '2. Duyệt GD DC02/DC03' },
        ] as const).map((t) => (
          <button
            key={t.key}
            onClick={() => setActiveTab(t.key)}
            className={activeTab === t.key ? 'bo-tab active' : 'bo-tab'}
          >
            {t.label}
          </button>
        ))}
      </div>

      {activeTab === 'COMPLETE' ? (
        <div className="bo-table-wrap">
          <table className="bo-table">
            <thead>
              <tr>
                <th>Tiểu khoản</th>
                <th>Khách hàng</th>
                <th>GD gốc</th>
                <th className="ctr">Thao tác</th>
              </tr>
            </thead>
            <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
              {pendingDc01.length === 0 ? (
                <tr><td colSpan={4} className="bo-empty">Không có GD DC01 chờ xử lý (sang màn Gửi MXV để tạo).</td></tr>
              ) : (
                pendingDc01.map((t) => (
                  <tr key={t.dc_id}>
                    <td className="strong">{t.sub_account_no}</td>
                    <td>{t.customer_name}</td>
                    <td>{dcPill(t.dc_type)} <span className="muted">{t.dc_id}</span></td>
                    <td className="ctr">
                      <span style={{ display: 'inline-flex', gap: 8 }}>
                        <button onClick={() => openAction(t, 'COMPLETE')} className="bo-btn is-sm is-ok">Hoàn tất</button>
                        <button onClick={() => openAction(t, 'REJECT')} className="bo-btn is-sm is-danger">Từ chối</button>
                      </span>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      ) : (
        <div className="bo-table-wrap">
          <table className="bo-table">
            <thead>
              <tr>
                <th>Mã GD</th>
                <th>Loại</th>
                <th>Tiểu khoản</th>
                <th>Maker</th>
                <th className="ctr">Trạng thái</th>
                <th className="ctr">Duyệt GD</th>
              </tr>
            </thead>
            <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
              {pendingReview.length === 0 && txns.filter((t) => t.dc_type !== 'DC01').length === 0 ? (
                <tr><td colSpan={6} className="bo-empty">Chưa có GD DC02/DC03 nào.</td></tr>
              ) : (
                txns.filter((t) => t.dc_type !== 'DC01').map((t) => (
                  <tr key={t.dc_id}>
                    <td className="strong">{t.dc_id}</td>
                    <td>{dcPill(t.dc_type)}</td>
                    <td>{t.sub_account_no}</td>
                    <td className="muted">#{t.maker_id}</td>
                    <td className="ctr">{statusPill(t.status)}</td>
                    <td className="ctr">
                      {t.status === 'PENDING' ? (
                        <span style={{ display: 'inline-flex', gap: 8, alignItems: 'center' }}>
                          <select
                            value={actorId}
                            onChange={(e) => setActorId(e.target.value)}
                            className="bo-field"
                            style={{ width: 'auto', padding: '4px 8px', fontSize: 12 }}
                            aria-label="Checker thực hiện"
                          >
                            <option value="1002">Checker #1002</option>
                            <option value="1001">Checker #1001 (= Maker test SoD)</option>
                          </select>
                          <button onClick={() => openReview(t, 'APPROVE_TXN')} className="bo-btn is-sm is-ok">Duyệt</button>
                          <button onClick={() => openReview(t, 'REJECT_TXN')} className="bo-btn is-sm is-danger">Từ chối</button>
                        </span>
                      ) : (
                        <span className="muted">—</span>
                      )}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      )}

      {selected && action && (
        <div className="modal-overlay" onClick={() => { setSelected(null); setAction(null); setErrorMsg(''); }}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <h3 style={{ fontSize: 18, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', marginBottom: 16 }}>
              {action === 'COMPLETE' && `Hoàn tất mở tài khoản ${selected.sub_account_no}`}
              {action === 'REJECT' && `Từ chối mở tài khoản ${selected.sub_account_no}`}
              {action === 'APPROVE_TXN' && `Duyệt GD ${selected.dc_id}`}
              {action === 'REJECT_TXN' && `Từ chối GD ${selected.dc_id}`}
            </h3>
            {(action === 'REJECT' || action === 'REJECT_TXN') && (
              <div style={{ marginBottom: 12 }}>
                <label className="bo-label">Lý do từ chối (*)</label>
                <textarea
                  rows={3}
                  value={reason}
                  onChange={(e) => setReason(e.target.value)}
                  placeholder="Nhập lý do cụ thể..."
                  className="bo-field"
                  style={{ fontFamily: 'inherit', resize: 'vertical' }}
                />
              </div>
            )}
            {action === 'COMPLETE' && (
              <p className="bo-sub-sm" style={{ marginBottom: 12 }}>
                Xác nhận sẽ sinh GD DC03; sau khi duyệt, trạng thái MXV tài khoản thành Hoạt động.
              </p>
            )}
            {errorMsg && (
              <div className="bo-banner is-err" style={{ marginBottom: 12 }}>{errorMsg}</div>
            )}
            <div className="bo-row" style={{ justifyContent: 'flex-end', gap: 12 }}>
              <button onClick={() => { setSelected(null); setAction(null); setErrorMsg(''); }} className="bo-btn is-ghost">Quay lại</button>
              <button onClick={handleConfirm} className={`bo-btn ${(action === 'REJECT' || action === 'REJECT_TXN') ? 'is-danger' : 'is-ok'}`}>
                Xác nhận
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
