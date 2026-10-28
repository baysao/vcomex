'use client';

/**
 * 09-53 — màn `/backoffice/customers` theo HDSD 2.4.1 (image 1):
 *   listing 18 cột + ô lọc dưới header + cột Thao tác với 3 nút CRUD inline
 *   (Xem / Sửa / Xoá). Bỏ modal Duyệt/Từ chối inline cũ — Checker duyệt GD 9999/9998/9997
 *   tại Trang chủ (spec image25/image32/image37); badge vàng cột Trạng thái chỉ ra
 *   dòng có GD PENDING.
 *
 * Bộ khung house FDS v2.0: `.bo-page` · `.bo-header-row.bordered` · `.bo-crumb` ·
 * `.bo-title` · `.bo-micro` · `.bo-banner` · `.bo-h2` · `.bo-table-wrap` + `.bo-table`
 * (ô lọc dòng 2) · `.bo-btn(.is-primary/.is-ghost/.is-sm/.down)` · `.bo-row` ·
 * `.bo-field.is-search` · `.bo-pill(.is-ok/.is-warn/.is-err/.is-info/.is-purple/.is-muted)`
 * · `.bo-empty` · `.num`/`.muted`/`.strong`/`.bo-code-primary`. 0 hex, 0 inline-style màu
 * (guard `web_style_guard_test.go`).
 *
 * 09-55: bỏ dropdown `<details>` (FDS không có `.bo-menu` house ⇒ deviation đã ghi 09-53),
 * thay bằng 3 nút icon inline đúng pattern house `params/account-types`. 8 tab Thông tin
 * chi tiết mở từ tab bar của màn chi tiết (09-54) — deep-link `?tab=` gỡ khỏi listing.
 * Xoá → DELETE sinh GD 9997 (soft-close khi Checker duyệt). Sửa → `/edit/{id}`
 * (09-66-FIX: view page không còn đọc `?edit=1` nên listing trỏ thẳng route sửa).
 */

import React, { useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import { useBackoffice } from '../context';
import {
  listCustomers,
  deleteCustomer,
  UsersApiError,
  type ApiMeta,
  type Customer,
  type CustomerStatus,
  type ApprovalTransaction,
} from '@/lib/customersApi';
import { listPendingApprovals, errText } from '@/lib/paramsApi';

const PAGE_SIZE = 20;
const SEARCH_DEBOUNCE_MS = 300;

const STATUS_OPTIONS = [
  { value: 'ALL', label: 'Tất cả Trạng thái' },
  { value: 'PENDING_KYC', label: 'Chờ duyệt' },
  { value: 'ACTIVE', label: 'Đã kích hoạt' },
  { value: 'REJECTED', label: 'Bị từ chối' },
  { value: 'CLOSED', label: 'Đã đóng' },
] as const;

const TYPE_OPTIONS = [
  { value: 'ALL', label: 'Tất cả Loại KH' },
  { value: 'INDIVIDUAL', label: 'Cá nhân' },
  { value: 'CORPORATE', label: 'Tổ chức' },
] as const;

const TRANS_LABEL: Record<string, string> = {
  '9999': 'Thêm mới',
  '9998': 'Sửa',
  '9997': 'Xoá',
};

type Message = { text: string; type: 'success' | 'error' | 'warn' };

const statusPill = (status: CustomerStatus): { cls: string; label: string } => {
  switch (status) {
    case 'ACTIVE':
      return { cls: 'bo-pill is-ok', label: 'Đã kích hoạt' };
    case 'PENDING_KYC':
    case 'PENDING':
      return { cls: 'bo-pill is-warn', label: 'Chờ duyệt' };
    case 'REJECTED':
      return { cls: 'bo-pill is-err', label: 'Bị từ chối' };
    case 'CLOSED':
      return { cls: 'bo-pill is-muted', label: 'Đã đóng' };
    default:
      return { cls: 'bo-pill is-muted', label: status };
  }
};

const fmtDate = (v?: string): string => (v ? v.substring(0, 10) : '—');

export default function BackofficeCustomersPage() {
  const { currentUserId } = useBackoffice();

  const [customers, setCustomers] = useState<Customer[]>([]);
  const [meta, setMeta] = useState<ApiMeta | null>(null);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<Message | null>(null);
  const [pendingTx, setPendingTx] = useState<Map<string, ApprovalTransaction>>(new Map());
  const [deletingId, setDeletingId] = useState<string | null>(null);

  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('ALL');
  const [typeFilter, setTypeFilter] = useState<string>('ALL');
  const [page, setPage] = useState(1);
  const limit = PAGE_SIZE;

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await listCustomers(
        {
          status: statusFilter === 'ALL' ? undefined : statusFilter,
          type: typeFilter === 'ALL' ? undefined : typeFilter,
          q: searchQuery.trim() || undefined,
          limit,
          offset: (page - 1) * limit,
        },
        currentUserId || undefined,
      );
      setCustomers(res.customers);
      setMeta(res.meta ?? null);
      if (res.meta && res.meta.total_pages > 0 && page > res.meta.total_pages) {
        setPage(res.meta.total_pages);
      }
      const txList = await listPendingApprovals(currentUserId || undefined);
      const map = new Map<string, ApprovalTransaction>();
      for (const tx of txList) {
        if (tx.entity_type === 'CUSTOMER') map.set(tx.entity_id, tx);
      }
      setPendingTx(map);
    } catch (err) {
      setCustomers([]);
      setMeta(null);
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setLoading(false);
    }
  }, [searchQuery, statusFilter, typeFilter, page, limit, currentUserId]);

  useEffect(() => {
    let cancelled = false;
    const timer = window.setTimeout(() => {
      if (!cancelled) void load();
    }, SEARCH_DEBOUNCE_MS);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [load]);

  /** FDS §10.3 — 409/warn ở cấp trang ⇒ vàng, tự ẩn 3s. */
  useEffect(() => {
    if (message?.type !== 'warn') return;
    const t = setTimeout(() => setMessage(null), 3000);
    return () => clearTimeout(t);
  }, [message]);

  const applyFilter = (setter: (v: string) => void) => (value: string) => {
    setter(value);
    setPage(1);
  };

  const reportError = useCallback(
    (err: unknown) => {
      if (err instanceof UsersApiError && err.httpStatus === 409) {
        setMessage({ text: err.message || 'Dữ liệu đã thay đổi, đang tải lại...', type: 'warn' });
        void load();
        return;
      }
      setMessage({ text: errText(err), type: 'error' });
    },
    [load],
  );

  const handleDelete = async (c: Customer) => {
    if (!window.confirm(`Xoá hồ sơ ${c.customer_code} - ${c.full_name}? Hệ thống sẽ sinh GD 9997 chờ Checker duyệt.`)) return;
    setDeletingId(c.customer_id);
    try {
      const tx = await deleteCustomer(c.customer_id, currentUserId || undefined);
      setMessage({
        text: `Đã sinh GD ${tx.trans_code} (id ${tx.id}) chờ duyệt. Hồ sơ ${c.customer_code} chưa thay đổi tới khi Checker chấp nhận.`,
        type: 'success',
      });
      await load();
    } catch (err) {
      reportError(err);
    } finally {
      setDeletingId(null);
    }
  };

  const bannerClass = message
    ? message.type === 'error'
      ? 'bo-banner is-err'
      : message.type === 'warn'
        ? 'bo-banner is-warn'
        : 'bo-banner is-ok'
    : '';

  return (
    <div className="bo-page">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <span>Khách hàng</span>
            <span>/</span>
            <span className="bo-sub-sm">Quản lý khách hàng</span>
          </div>
          <h1 className="bo-title">HDSD 2.4.1 - Quản lý Khách hàng</h1>
          <p className="bo-micro">
            Mở hồ sơ khách hàng, khai báo thông tin chung. Duyệt/Từ chối GD 9999/9998/9997
            thực hiện tại Trang chủ.<span className="bo-cur"> Maker tạo/sửa/xoá, Checker duyệt.</span>
          </p>
        </div>
        <Link href="/backoffice/customers/create" className="bo-btn is-primary">
          + Mở hồ sơ Khách hàng mới
        </Link>
      </div>

      {message && (
        <div role="alert" className={bannerClass}>
          {message.text}
        </div>
      )}

      <div className="bo-header-row">
        <div className="bo-h2">DANH SÁCH KHÁCH HÀNG</div>
        <div className="bo-row">
          <input
            className="bo-field is-search"
            value={searchQuery}
            onChange={(e) => applyFilter(setSearchQuery)(e.target.value)}
            placeholder="Tìm theo Mã KH, Họ tên, Số giấy tờ, Email…"
            aria-label="Tìm kiếm khách hàng"
            style={{ textTransform: 'none', minWidth: 280 }}
          />
          <select
            value={statusFilter}
            onChange={(e) => applyFilter(setStatusFilter)(e.target.value)}
            className="bo-field"
            style={{ maxWidth: 200 }}
            aria-label="Lọc trạng thái"
          >
            {STATUS_OPTIONS.map((o) => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>
          <select
            value={typeFilter}
            onChange={(e) => applyFilter(setTypeFilter)(e.target.value)}
            className="bo-field"
            style={{ maxWidth: 200 }}
            aria-label="Lọc loại khách hàng"
          >
            {TYPE_OPTIONS.map((o) => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>
          <button onClick={() => void load()} disabled={loading} className="bo-btn is-ghost">
            {loading ? 'Đang tải...' : 'Tải lại'}
          </button>
        </div>
      </div>

      <div className="bo-table-wrap">
        <table className="bo-table">
          <thead>
            <tr>
              <th style={{ width: 180 }}>Thao tác</th>
              <th>Mã KH</th>
              <th>Họ tên</th>
              <th>Số TK</th>
              <th>Loại KH</th>
              <th>Loại giấy tờ</th>
              <th>Số giấy tờ</th>
              <th>Ngày cấp</th>
              <th>Nơi cấp</th>
              <th>Giới tính</th>
              <th>Ngày sinh</th>
              <th>Loại hình</th>
              <th>MST</th>
              <th>Email</th>
              <th>Ngày hiệu lực</th>
              <th>Ngày hết hạn</th>
              <th>Trạng thái</th>
            </tr>
          </thead>
          <tbody>
            {loading && customers.length === 0 && (
              <tr>
                <td colSpan={17} className="bo-empty">Đang tải dữ liệu từ máy chủ...</td>
              </tr>
            )}
            {!loading && customers.length === 0 && (
              <tr>
                <td colSpan={17} className="bo-empty">Không tìm thấy hồ sơ khách hàng thỏa mãn điều kiện lọc.</td>
              </tr>
            )}
            {!loading &&
              customers.map((c) => {
                const tx = pendingTx.get(c.customer_id);
                const st = statusPill(c.status);
                return (
                  <tr key={c.customer_id}>
                    <td>
                      <div className="bo-row">
                        <Link
                          href={`/backoffice/customers/${c.customer_id}`}
                          aria-label={`Xem ${c.customer_code}`}
                          title="Xem hồ sơ"
                          className="bo-btn is-sm"
                          style={{ minHeight: 28 }}
                        >
                          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                            <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7Z" />
                            <circle cx="12" cy="12" r="3" />
                          </svg>
                        </Link>
                        <Link
                          href={`/backoffice/customers/edit/${c.customer_id}`}
                          aria-label={`Sửa ${c.customer_code}`}
                          title="Sửa (GD 9998)"
                          className="bo-btn is-sm"
                          style={{ minHeight: 28 }}
                        >
                          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                            <path d="M12 20h9" />
                            <path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z" />
                          </svg>
                        </Link>
                        <button
                          onClick={() => void handleDelete(c)}
                          disabled={deletingId === c.customer_id}
                          aria-label={`Xoá ${c.customer_code}`}
                          title="Xoá (GD 9997)"
                          className="bo-btn is-sm down"
                          style={{ minHeight: 28 }}
                        >
                          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                            <path d="M3 6h18" />
                            <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
                            <path d="M10 11v6" />
                            <path d="M14 11v6" />
                          </svg>
                        </button>
                      </div>
                    </td>
                    <td className="bo-code-primary">{c.customer_code}</td>
                    <td className="strong">{c.full_name}</td>
                    <td className="num">{c.custody_account || '—'}</td>
                    <td className="muted">
                      {c.customer_type === 'INDIVIDUAL' ? (
                        <span className="bo-pill is-info">Cá nhân</span>
                      ) : (
                        <span className="bo-pill is-purple">Tổ chức</span>
                      )}
                    </td>
                    <td className="muted">{c.id_type || '—'}</td>
                    <td className="num">{c.id_number}</td>
                    <td className="num">{fmtDate(c.id_issue_date)}</td>
                    <td className="muted">{c.id_issue_place || '—'}</td>
                    <td className="muted">
                      {c.gender === 'MALE' ? 'Nam' : c.gender === 'FEMALE' ? 'Nữ' : 'Khác'}
                    </td>
                    <td className="num">{fmtDate(c.dob)}</td>
                    <td className="muted">{c.resident_status === 'FOREIGN' ? 'Nước ngoài' : 'Trong nước'}</td>
                    <td className="num">{c.tax_code || '—'}</td>
                    <td className="muted">{c.email}</td>
                    <td className="num">{fmtDate(c.approved_at)}</td>
                    <td className="muted">—</td>
                    <td>
                      <span className={st.cls}>{st.label}</span>
                      {c.is_online_trading && <span className="bo-pill is-info" style={{ marginLeft: 4 }}>TK</span>}
                      {c.is_call_trading && <span className="bo-pill is-purple" style={{ marginLeft: 4 }}>MXV</span>}
                      {tx && (
                        <span className="bo-pill is-warn" style={{ marginLeft: 4 }}>
                          Chờ duyệt ({TRANS_LABEL[tx.trans_code] ?? tx.trans_code})
                        </span>
                      )}
                    </td>
                  </tr>
                );
              })}
          </tbody>
        </table>
      </div>

      {!loading && customers.length > 0 && (
        <div className="bo-right bo-sub-sm">Tổng: {meta?.total_records ?? customers.length} hồ sơ</div>
      )}

      {meta && (meta.total_pages ?? 0) > 1 && (
        <div className="bo-between">
          <span className="bo-sub-sm">
            Trang {page} / {meta.total_pages}
          </span>
          <div className="bo-row">
            <button
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              disabled={loading || page <= 1}
              className="bo-btn is-sm is-ghost"
            >
              ← Trang trước
            </button>
            <button
              onClick={() => setPage((p) => Math.min(meta.total_pages ?? 1, p + 1))}
              disabled={loading || page >= (meta.total_pages ?? 1)}
              className="bo-btn is-sm is-ghost"
            >
              Trang sau →
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
