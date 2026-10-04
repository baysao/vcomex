'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import {
  listCustomers,
  completeAccountOpening,
  approveCustomer,
  rejectCustomer,
  UsersApiError,
  type Customer,
} from '@/lib/customersApi';

function errText(err: unknown): string {
  if (err instanceof UsersApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}

export default function MxvCompletePage() {
  const [customers, setCustomers] = useState<Customer[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selected, setSelected] = useState<Customer | null>(null);
  const [action, setAction] = useState<'COMPLETE' | 'APPROVE' | 'REJECT' | null>(null);
  const [reason, setReason] = useState('');
  const [successMsg, setSuccessMsg] = useState('');
  const [errorMsg, setErrorMsg] = useState('');
  const [acting, setActing] = useState(false);

  const load = async () => {
    setLoading(true);
    try {
      const session = getStoredSession();
      const res = await listCustomers({ status: 'PENDING', limit: 100, offset: 0 }, session?.user.id);
      setCustomers(res.customers);
      setError(null);
    } catch (e) {
      setError(errText(e));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void load();
  }, []);

  const openAction = (c: Customer, a: 'COMPLETE' | 'APPROVE' | 'REJECT') => {
    setSelected(c);
    setAction(a);
    setReason('');
    setErrorMsg('');
    setSuccessMsg('');
  };

  const handleConfirm = async () => {
    if (!selected || !action) return;
    if (action === 'REJECT' && !reason.trim()) {
      setErrorMsg('Từ chối cần nhập lý do.');
      return;
    }
    setActing(true);
    try {
      const session = getStoredSession();
      const uid = session?.user.id;
      if (action === 'COMPLETE') {
        const updated = await completeAccountOpening(selected.customer_id, uid);
        setSuccessMsg(`Đã hoàn tất mở tài khoản cho ${updated.customer_code} (ACTIVE).`);
      } else if (action === 'APPROVE') {
        await approveCustomer(selected.customer_id, reason.trim() || undefined, uid);
        setSuccessMsg(`Đã duyệt khách hàng ${selected.customer_code}.`);
      } else {
        await rejectCustomer(selected.customer_id, reason.trim(), uid);
        setSuccessMsg(`Đã từ chối khách hàng ${selected.customer_code}.`);
      }
      setSelected(null);
      setAction(null);
      setReason('');
      await load();
    } catch (e) {
      setErrorMsg(errText(e));
    } finally {
      setActing(false);
    }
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
          <h1 className="bo-h1">Hoàn Tất / Duyệt Mở Tài Khoản MXV (HDSD 2.3.3–2.3.4)</h1>
          <p className="bo-sub-sm">Hồ sơ PENDING từ API: hoàn tất mở TK, duyệt hoặc từ chối (từ chối bắt buộc lý do).</p>
        </div>
      </div>

      {successMsg && <div className="bo-banner is-ok">{successMsg}</div>}
      {errorMsg && <div className="bo-banner is-err">{errorMsg}</div>}
      {loading && <div className="bo-empty">Đang tải…</div>}
      {error && <div className="bo-banner is-err">{error} <button onClick={() => void load()} className="bo-btn is-sm is-primary">Thử lại</button></div>}

      {!loading && !error && (
        <div className="bo-table-wrap">
          <table className="bo-table">
            <thead>
              <tr>
                <th>Mã KH</th>
                <th>Khách hàng</th>
                <th>Loại</th>
                <th>Trạng thái</th>
                <th className="ctr">Thao tác</th>
              </tr>
            </thead>
            <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
              {customers.length === 0 ? (
                <tr><td colSpan={5} className="bo-empty">Không có hồ sơ PENDING nào (sang màn Gửi MXV để tạo).</td></tr>
              ) : (
                customers.map((t) => (
                  <tr key={t.customer_id}>
                    <td className="strong">{t.customer_code}</td>
                    <td>{t.full_name}</td>
                    <td><span className="bo-pill is-info">{t.customer_type}</span></td>
                    <td><span className="bo-pill is-warn">{t.status}</span></td>
                    <td className="ctr">
                      <span style={{ display: 'inline-flex', gap: 8 }}>
                        <button onClick={() => openAction(t, 'COMPLETE')} className="bo-btn is-sm is-ok">Hoàn tất</button>
                        <button onClick={() => openAction(t, 'APPROVE')} className="bo-btn is-sm is-primary">Duyệt</button>
                        <button onClick={() => openAction(t, 'REJECT')} className="bo-btn is-sm is-danger">Từ chối</button>
                      </span>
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
            <h3 style={{ fontSize: 18, fontWeight: 700, marginBottom: 16 }}>
              {action === 'COMPLETE' && `Hoàn tất mở tài khoản ${selected.customer_code}`}
              {action === 'APPROVE' && `Duyệt ${selected.customer_code}`}
              {action === 'REJECT' && `Từ chối ${selected.customer_code}`}
            </h3>
            {action === 'REJECT' && (
              <div style={{ marginBottom: 12 }}>
                <label className="bo-label">Lý do từ chối (*)</label>
                <textarea rows={3} value={reason} onChange={(e) => setReason(e.target.value)} placeholder="Nhập lý do cụ thể..." className="bo-field" style={{ resize: 'vertical' }} />
              </div>
            )}
            {action === 'APPROVE' && (
              <div style={{ marginBottom: 12 }}>
                <label className="bo-label">Ghi chú (tùy chọn)</label>
                <textarea rows={2} value={reason} onChange={(e) => setReason(e.target.value)} className="bo-field" style={{ resize: 'vertical' }} />
              </div>
            )}
            {errorMsg && <div className="bo-banner is-err" style={{ marginBottom: 12 }}>{errorMsg}</div>}
            <div className="bo-row" style={{ justifyContent: 'flex-end', gap: 12 }}>
              <button onClick={() => { setSelected(null); setAction(null); setErrorMsg(''); }} className="bo-btn is-ghost">Quay lại</button>
              <button onClick={() => void handleConfirm()} disabled={acting} className={action === 'REJECT' ? 'bo-btn is-danger' : 'bo-btn is-ok'}>
                {acting ? 'Đang xử lý…' : 'Xác nhận'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
