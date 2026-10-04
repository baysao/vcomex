'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import {
  listCustomers,
  approveCustomer,
  rejectCustomer,
  UsersApiError,
  type Customer,
} from '@/lib/customersApi';

function errText(err: unknown): string {
  if (err instanceof UsersApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}

export default function AutoProcessPage() {
  const [customers, setCustomers] = useState<Customer[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selected, setSelected] = useState<Customer | null>(null);
  const [action, setAction] = useState<'APPROVE' | 'REJECT' | null>(null);
  const [reason, setReason] = useState('');
  const [msg, setMsg] = useState('');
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

  const confirm = async () => {
    if (!selected || !action) return;
    if (action === 'REJECT' && !reason.trim()) {
      setMsg('Từ chối cần nhập lý do.');
      return;
    }
    setActing(true);
    try {
      const session = getStoredSession();
      if (action === 'APPROVE') {
        await approveCustomer(selected.customer_id, reason.trim() || undefined, session?.user.id);
        setMsg(`Đã duyệt khách hàng ${selected.customer_code}.`);
      } else {
        await rejectCustomer(selected.customer_id, reason.trim(), session?.user.id);
        setMsg(`Đã từ chối khách hàng ${selected.customer_code}.`);
      }
      setSelected(null);
      setAction(null);
      setReason('');
      await load();
    } catch (e) {
      setMsg(errText(e));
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
            <span className="cur">Duyệt hồ sơ chờ (PENDING)</span>
          </div>
          <h1 className="bo-h1">Duyệt Hồ Sơ Khách Hàng (HDSD 2.3.6)</h1>
          <p className="bo-sub-sm">Danh sách hồ sơ PENDING từ API — duyệt hoặc từ chối (bắt buộc lý do khi từ chối).</p>
        </div>
      </div>

      {msg && <div className="bo-banner is-ok">{msg}</div>}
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
                <tr><td colSpan={5} className="bo-empty">Không có hồ sơ PENDING nào.</td></tr>
              ) : (
                customers.map((c) => (
                  <tr key={c.customer_id}>
                    <td className="strong">{c.customer_code}</td>
                    <td>{c.full_name}</td>
                    <td><span className="bo-pill is-info">{c.customer_type}</span></td>
                    <td><span className="bo-pill is-warn">{c.status}</span></td>
                    <td className="ctr">
                      <span style={{ display: 'inline-flex', gap: 8 }}>
                        <button onClick={() => { setSelected(c); setAction('APPROVE'); setReason(''); setMsg(''); }} className="bo-btn is-sm is-ok">Duyệt</button>
                        <button onClick={() => { setSelected(c); setAction('REJECT'); setReason(''); setMsg(''); }} className="bo-btn is-sm is-danger">Từ chối</button>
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
        <div className="modal-overlay" onClick={() => { setSelected(null); setAction(null); }}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <h3 style={{ fontSize: 18, fontWeight: 700, marginBottom: 16 }}>
              {action === 'APPROVE' ? `Duyệt ${selected.customer_code}` : `Từ chối ${selected.customer_code}`}
            </h3>
            <div style={{ marginBottom: 12 }}>
              <label className="bo-label">Ghi chú / Lý do {action === 'REJECT' ? '(*)' : '(tùy chọn)'}</label>
              <textarea rows={3} value={reason} onChange={(e) => setReason(e.target.value)} placeholder="Nhập lý do…" className="bo-field" style={{ resize: 'vertical' }} />
            </div>
            <div className="bo-row" style={{ justifyContent: 'flex-end', gap: 12 }}>
              <button onClick={() => { setSelected(null); setAction(null); }} className="bo-btn is-ghost">Quay lại</button>
              <button onClick={() => void confirm()} disabled={acting} className={action === 'REJECT' ? 'bo-btn is-danger' : 'bo-btn is-ok'}>
                {acting ? 'Đang xử lý…' : 'Xác nhận'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
