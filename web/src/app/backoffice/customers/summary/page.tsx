'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import { listCustomers, UsersApiError, type Customer } from '@/lib/customersApi';

function errText(err: unknown): string {
  if (err instanceof UsersApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}

const STATUSES = ['PENDING_KYC', 'PENDING', 'ACTIVE', 'REJECTED', 'CLOSED'] as const;

export default function MxvSummaryPage() {
  const [customers, setCustomers] = useState<Customer[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = async () => {
    setLoading(true);
    try {
      const session = getStoredSession();
      const res = await listCustomers({ limit: 500, offset: 0 }, session?.user.id);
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

  const countBy = (s: string) => customers.filter((c) => c.status === s).length;

  return (
    <div className="bo-page">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/customers">Quản lý Khách hàng</Link>
            <span>/</span>
            <span className="cur">Tổng hợp</span>
          </div>
          <h1 className="bo-h1">Tổng Hợp Khách Hàng Theo Trạng Thái (HDSD 2.3.5)</h1>
          <p className="bo-sub-sm">Số đếm hồ sơ theo trạng thái duyệt, đọc trực tiếp từ API.</p>
        </div>
        <Link href="/backoffice/customers/mxv-submit" className="bo-btn is-primary">Sang màn Gửi MXV</Link>
      </div>

      {loading && <div className="bo-empty">Đang tải…</div>}
      {error && (
        <div className="bo-banner is-err">{error} <button onClick={() => void load()} className="bo-btn is-sm is-primary">Thử lại</button></div>
      )}

      {!loading && !error && (
        <>
          <div className="bo-grid4">
            {STATUSES.map((s) => (
              <div key={s} className="bo-stat">
                <div className="bo-stat-label">{s}</div>
                <div className="bo-stat-value tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>{countBy(s)}</div>
              </div>
            ))}
          </div>

          <div className="bo-table-wrap">
            <table className="bo-table">
              <thead>
                <tr>
                  <th>Mã KH</th>
                  <th>Khách hàng</th>
                  <th>Loại</th>
                  <th>Trạng thái</th>
                  <th>Cập nhật lúc</th>
                </tr>
              </thead>
              <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
                {customers.length === 0 ? (
                  <tr><td colSpan={5} className="bo-empty">Không có khách hàng nào.</td></tr>
                ) : (
                  customers.map((r) => (
                    <tr key={r.customer_id}>
                      <td className="strong"><Link href={`/backoffice/customers/${encodeURIComponent(r.customer_id)}`}>{r.customer_code}</Link></td>
                      <td>{r.full_name}</td>
                      <td><span className="bo-pill is-info">{r.customer_type}</span></td>
                      <td><span className="bo-pill is-muted">{r.status}</span></td>
                      <td className="muted">{r.updated_at}</td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </>
      )}
    </div>
  );
}
