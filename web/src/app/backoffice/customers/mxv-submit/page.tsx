'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import {
  listSubAccounts,
  submitToMxv,
  UsersApiError,
  type SubAccountWithCustomer,
} from '@/lib/customersApi';

function errText(err: unknown): string {
  if (err instanceof UsersApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}

function fmtNum(v: string): string {
  const n = parseFloat(v);
  if (Number.isNaN(n)) return v;
  return n.toLocaleString('vi-VN', { minimumFractionDigits: 0, maximumFractionDigits: 2 });
}

function fmtDate(iso: string): string {
  if (!iso) return '';
  try {
    return new Date(iso).toLocaleDateString('vi-VN');
  } catch {
    return iso;
  }
}

function subTypeDisplay(t: string): string {
  if (t === 'STANDARD') return 'FUTURE';
  return t;
}

export default function MxvSubmitPage() {
  const [items, setItems] = useState<SubAccountWithCustomer[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [searchQuery, setSearchQuery] = useState('');
  const [typeFilter, setTypeFilter] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [selected, setSelected] = useState<SubAccountWithCustomer | null>(null);
  const [successMsg, setSuccessMsg] = useState('');
  const [errorMsg, setErrorMsg] = useState('');
  const [sending, setSending] = useState(false);

  const load = async () => {
    setLoading(true);
    try {
      const session = getStoredSession();
      const res = await listSubAccounts(
        {
          sub_account_type: typeFilter || undefined,
          status: statusFilter || undefined,
          q: searchQuery.trim() || undefined,
          limit: 100,
          offset: 0,
        },
        session?.user.id,
      );
      setItems(res.items);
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
  }, [searchQuery, typeFilter, statusFilter]);

  const handleConfirmSend = async () => {
    if (!selected?.customer_id) return;
    setSending(true);
    try {
      const session = getStoredSession();
      await submitToMxv(selected.customer_id, session?.user.id);
      setErrorMsg('');
      setSuccessMsg(`Đã sinh GD DC01 chờ CHECKER duyệt cho ${selected.customer_code}.`);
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
          <p className="bo-sub-sm">Danh sách tiểu khoản — kiểm tra chi tiết trước khi gửi MXV.</p>
        </div>
      </div>

      {successMsg && <div className="bo-banner is-ok">{successMsg}</div>}
      {errorMsg && <div className="bo-banner is-err">{errorMsg}</div>}
      {loading && <div className="bo-empty">Đang tải…</div>}
      {error && <div className="bo-banner is-err">{error} <button onClick={() => void load()} className="bo-btn is-sm is-primary">Thử lại</button></div>}

      <div className="bo-card">
        <div className="bo-row" style={{ marginBottom: 12, gap: 12 }}>
          <div style={{ maxWidth: 320, flex: 1 }}>
            <input
              type="text"
              placeholder="Tìm theo số TKGD, mã KH, tên, số CCCD..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="bo-field"
            />
          </div>
          <div>
            <select
              value={typeFilter}
              onChange={(e) => setTypeFilter(e.target.value)}
              className="bo-field"
            >
              <option value="">Tất cả loại HĐ</option>
              <option value="STANDARD">FUTURE</option>
              <option value="NANO">NANO</option>
            </select>
          </div>
          <div>
            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              className="bo-field"
            >
              <option value="">Tất cả trạng thái</option>
              <option value="ACTIVE">ACTIVE</option>
              <option value="LOCKED">LOCKED</option>
              <option value="CLOSED">CLOSED</option>
            </select>
          </div>
        </div>

        <div className="bo-table-wrap">
          <table className="bo-table">
            <thead>
              <tr>
                <th>Số TKGD</th>
                <th>Mã KH</th>
                <th>Khách hàng</th>
                <th>Số CCCD</th>
                <th>Loại khách</th>
                <th>Loại HĐ</th>
                <th className="num">Số dư TKKD</th>
                <th className="num">Số dư TK MXV</th>
                <th className="num">Pending nạp</th>
                <th className="num">Pending rút MXV</th>
                <th className="num">Pending rút NH</th>
                <th>Trạng thái TK</th>
                <th>Trạng thái KH</th>
                <th>Ngày tạo</th>
                <th>Cập nhật</th>
                <th className="ctr">Thao tác</th>
              </tr>
            </thead>
            <tbody>
              {items.length === 0 && !loading ? (
                <tr><td colSpan={16} className="bo-empty">Không có tiểu khoản nào khớp.</td></tr>
              ) : (
                items.map((a) => (
                  <tr key={a.sub_account_no}>
                    <td className="strong">{a.sub_account_no}</td>
                    <td>{a.customer_code}</td>
                    <td>{a.full_name}</td>
                    <td className="num">{a.id_number}</td>
                    <td><span className="bo-pill is-info">{a.customer_type}</span></td>
                    <td><span className="bo-pill is-info">{subTypeDisplay(a.sub_account_type)}</span></td>
                    <td className="num">{fmtNum(a.cash_balance_tvkd)}</td>
                    <td className="num">{fmtNum(a.cash_balance_mxv)}</td>
                    <td className="num">{fmtNum(a.pending_deposit_mxv)}</td>
                    <td className="num">{fmtNum(a.pending_withdraw_mxv)}</td>
                    <td className="num">{fmtNum(a.pending_withdraw_bank)}</td>
                    <td><span className={`bo-pill ${a.status === 'ACTIVE' ? 'is-ok' : 'is-warn'}`}>{a.status}</span></td>
                    <td><span className={`bo-pill ${a.customer_status === 'ACTIVE' ? 'is-ok' : 'is-warn'}`}>{a.customer_status}</span></td>
                    <td>{fmtDate(a.created_at)}</td>
                    <td>{fmtDate(a.updated_at)}</td>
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
              <div><span className="bo-sub-sm">Số TKGD: </span><strong>{selected.sub_account_no}</strong></div>
              <div><span className="bo-sub-sm">Mã KH: </span><strong>{selected.customer_code}</strong></div>
              <div><span className="bo-sub-sm">Khách hàng: </span><strong>{selected.full_name}</strong></div>
              <div><span className="bo-sub-sm">Số CCCD: </span><strong className="num">{selected.id_number}</strong></div>
              <div><span className="bo-sub-sm">Loại khách: </span><span className="bo-pill is-info">{selected.customer_type}</span></div>
              <div><span className="bo-sub-sm">Loại HĐ: </span><span className="bo-pill is-info">{subTypeDisplay(selected.sub_account_type)}</span></div>
              <div><span className="bo-sub-sm">Số dư TKKD: </span><strong className="num">{fmtNum(selected.cash_balance_tvkd)}</strong></div>
              <div><span className="bo-sub-sm">Số dư TK MXV: </span><strong className="num">{fmtNum(selected.cash_balance_mxv)}</strong></div>
              <div><span className="bo-sub-sm">Pending nạp: </span><strong className="num">{fmtNum(selected.pending_deposit_mxv)}</strong></div>
              <div><span className="bo-sub-sm">Pending rút MXV: </span><strong className="num">{fmtNum(selected.pending_withdraw_mxv)}</strong></div>
              <div><span className="bo-sub-sm">Pending rút NH: </span><strong className="num">{fmtNum(selected.pending_withdraw_bank)}</strong></div>
              <div><span className="bo-sub-sm">Trạng thái TK: </span><span className={`bo-pill ${selected.status === 'ACTIVE' ? 'is-ok' : 'is-warn'}`}>{selected.status}</span></div>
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
