'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import {
  listCustomers,
  getCustomerDetail,
  submitToMxv,
  UsersApiError,
  type Customer,
} from '@/lib/customersApi';

function errText(err: unknown): string {
  if (err instanceof UsersApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}

export default function MxvSubmitPage() {
  const [customers, setCustomers] = useState<Customer[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [searchQuery, setSearchQuery] = useState('');
  const [selected, setSelected] = useState<Customer | null>(null);
  const [successMsg, setSuccessMsg] = useState('');
  const [errorMsg, setErrorMsg] = useState('');
  const [sending, setSending] = useState(false);

  const load = async () => {
    setLoading(true);
    try {
      const session = getStoredSession();
      const res = await listCustomers(
        { status: 'PENDING', q: searchQuery.trim() || undefined, limit: 100, offset: 0 },
        session?.user.id,
      );
      setCustomers(res.customers);
      setError(null);
    } catch (e) {
      setError(errText(e));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const t = window.setTimeout(() => void load(), 300);
    return () => window.clearTimeout(t);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [searchQuery]);

  const handleConfirmSend = async () => {
    if (!selected) return;
    setSending(true);
    try {
      const session = getStoredSession();
      await getCustomerDetail(selected.customer_id, session?.user.id);
      const updated = await submitToMxv(selected.customer_id, session?.user.id);
      setErrorMsg('');
      setSuccessMsg(`Đã gửi yêu cầu mở TKGD cho ${updated.customer_code} lên MXV.`);
      setSelected(null);
      await load();
    } catch (e) {
      setSuccessMsg('');
      setErrorMsg(errText(e));
      setSelected(null);
    } finally {
      setSending(false);
    }
  };

  return (
    <div className="bo-page">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/customers">Quản lý Khách hàng</Link>
            <span>/</span>
            <span className="cur">Gửi MXV</span>
          </div>
          <h1 className="bo-h1">Gửi Thông Tin Mở TKGD Lên MXV (HDSD 2.3.2)</h1>
          <p className="bo-sub-sm">Danh sách hồ sơ PENDING từ API — kiểm tra chi tiết trước khi gửi MXV.</p>
        </div>
      </div>

      {successMsg && <div className="bo-banner is-ok">{successMsg}</div>}
      {errorMsg && <div className="bo-banner is-err">{errorMsg}</div>}
      {loading && <div className="bo-empty">Đang tải…</div>}
      {error && <div className="bo-banner is-err">{error} <button onClick={() => void load()} className="bo-btn is-sm is-primary">Thử lại</button></div>}

      <div className="bo-card">
        <div className="bo-row" style={{ marginBottom: 12 }}>
          <div style={{ maxWidth: 384, flex: 1 }}>
            <input
              type="text"
              placeholder="Tìm theo mã KH, tên khách hàng..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="bo-field"
            />
          </div>
        </div>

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
              {customers.length === 0 && !loading ? (
                <tr><td colSpan={5} className="bo-empty">Không có hồ sơ nào khớp.</td></tr>
              ) : (
                customers.map((a) => (
                  <tr key={a.customer_id}>
                    <td className="strong">{a.customer_code}</td>
                    <td>{a.full_name}</td>
                    <td><span className="bo-pill is-info">{a.customer_type}</span></td>
                    <td><span className="bo-pill is-warn">{a.status}</span></td>
                    <td className="ctr">
                      <button
                        onClick={() => { setSelected(a); setSuccessMsg(''); setErrorMsg(''); }}
                        className="bo-btn is-sm is-primary"
                      >
                        Gửi MXV
                      </button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {selected && (
        <div className="modal-overlay" onClick={() => setSelected(null)}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <h3 style={{ fontSize: 18, fontWeight: 700, marginBottom: 16 }}>Xác nhận gửi TKGD lên MXV</h3>
            <div className="bo-well bo-stack-xs" style={{ marginBottom: 16, fontSize: 13 }}>
              <div><span className="bo-sub-sm">Mã KH: </span><strong>{selected.customer_code}</strong></div>
              <div><span className="bo-sub-sm">Khách hàng: </span><strong>{selected.full_name}</strong></div>
            </div>
            <div className="bo-row" style={{ justifyContent: 'flex-end', gap: 12 }}>
              <button onClick={() => setSelected(null)} className="bo-btn is-ghost">Quay lại</button>
              <button onClick={() => void handleConfirmSend()} disabled={sending} className="bo-btn is-primary">
                {sending ? 'Đang gửi…' : 'Chấp nhận gửi MXV'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
