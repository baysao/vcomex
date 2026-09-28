'use client';

import React from 'react';
import Link from 'next/link';
import { useMxvStore } from '../_mxvStore';

// Mock độc lập ĐÃ XÓA (09-10-FIX UAT-001): bảng dưới đọc TRỰC TIẾP từ store
// dùng chung nên số liệu luôn khớp 2 màn kia theo thời gian thực.

const tdStyle: React.CSSProperties = { padding: '12px 16px' };

function mxvPill(s: string) {
  if (s === 'DA_GUI') return <span className="bo-pill is-warn">Đã gửi MXV</span>;
  if (s === 'HOAT_DONG') return <span className="bo-pill is-ok">Hoạt động</span>;
  if (s === 'TU_CHOI') return <span className="bo-pill is-err">Từ chối</span>;
  return <span className="bo-pill is-muted">Chưa gửi</span>;
}

export default function MxvSummaryPage() {
  // Số đếm suy ra TRỰC TIẾP từ store dùng chung — khớp 2 màn kia theo thời gian thực.
  const { accounts } = useMxvStore();

  const SUMMARY = [
    { status: 'CHƯA_GỬI', label: 'Chờ gửi MXV', count: accounts.filter((a) => a.mxv_status === 'CHUA_GUI').length },
    { status: 'DA_GUI', label: 'Đã gửi chờ duyệt', count: accounts.filter((a) => a.mxv_status === 'DA_GUI').length },
    { status: 'HOAT_DONG', label: 'MXV Hoạt động', count: accounts.filter((a) => a.mxv_status === 'HOAT_DONG').length },
    { status: 'TU_CHOI', label: 'Bị từ chối', count: accounts.filter((a) => a.mxv_status === 'TU_CHOI').length },
  ] as const;
  return (
    <div className="bo-page">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/customers">Quản lý Khách hàng</Link>
            <span>/</span>
            <span className="cur">Tổng hợp</span>
          </div>
          <h1 className="bo-h1">Tổng Hợp Tài Khoản MXV (HDSD 2.3.5)</h1>
          <p className="bo-sub-sm">Số đếm tài khoản theo trạng thái mở TKGD trên MXV.</p>
        </div>
        <Link href="/backoffice/customers/mxv-submit" className="bo-btn is-primary">
          Sang màn Gửi MXV
        </Link>
      </div>

      <div className="bo-grid4">
        {SUMMARY.map((s) => (
          <div key={s.status} className="bo-stat">
            <div className="bo-stat-label">{s.label.toUpperCase()}</div>
            <div className="bo-stat-value tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>{s.count}</div>
          </div>
        ))}
      </div>

      <div className="bo-table-wrap">
        <table className="bo-table">
          <thead>
            <tr>
              <th>Tiểu khoản</th>
              <th>Khách hàng</th>
              <th>Loại TK</th>
              <th>Trạng thái MXV</th>
              <th>Cập nhật lúc</th>
            </tr>
          </thead>
          <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            {accounts.map((r) => (
              <tr key={r.sub_account_no}>
                <td className="strong">{r.sub_account_no}</td>
                <td>{r.customer_name}</td>
                <td><span className="bo-pill is-info">{r.account_type}</span></td>
                <td>{mxvPill(r.mxv_status)}</td>
                <td className="muted">{r.sent_at || '-'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
