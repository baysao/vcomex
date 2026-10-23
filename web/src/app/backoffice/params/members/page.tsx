'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  getTradingMember,
  listTradingMembers,
  saveTradingMember,
  deleteTradingMember,
  exportTradingMembersCsv,
  listPendingApprovals,
  approveTransaction,
  rejectTransaction,
  errText,
  UsersApiError,
  type TradingMember as MemberDto,
  type ApprovalTransaction,
} from '@/lib/paramsApi';
import { useBackoffice } from '../../context';

/**
 * 09-36 — màn Thành viên kinh doanh – môi giới đọc `trading_members` trên
 * PostgreSQL. 09-37 — **chuẩn hoá style theo FDS v2.0**: bỏ hết inline
 * style/hex ⇒ dùng class house `.bo-*` + token của `web/src/app/globals.css`
 * (spec: `docs/fcom-design-system-guidelines.md`; xem `LRN-2026-0024`).
 * 09-50 — **Quy trình Duyệt inline (Maker-Checker SoD)**: Maker tạo/sửa/xoá gửi GD
 * 9999/9998/9997 chờ duyệt; Checker thấy nút Duyệt / Từ chối inline trên từng dòng.
 *
 * Bố cục: 8 cột (`Thao tác | Mã | Thành viên | Tên công ty | Địa chỉ |
 * Số điện thoại | Website | Trạng thái`), ô tìm kiếm dưới mỗi header (lọc client),
 * nút **Thêm mới** + **Kết xuất**, sửa qua modal 7 trường, xoá qua icon thùng rác.
 *
 * Mã thành viên là **chuỗi số** (`member_code`, UNIQUE) ⇒ giữ nguyên chuỗi để
 * không mất số 0 đứng đầu; KHÔNG `Number()`.
 *
 * Màn này KHÔNG có trường tiền ⇒ không dùng `fmtMoney`/`toMoney4` (Rule #1 chỉ áp
 * cho tiền). Mọi ô trong bảng là **mã/địa chỉ** (chuỗi) ⇒ không cần `.num`.
 */

/** Mã thành viên: chỉ chữ số, tối đa 20 ký tự (cột `member_code VARCHAR(20)`). */
const MEMBER_CODE_RE = /^[0-9]{1,20}$/;

/** Số điện thoại: chỉ chữ số, tối đa 50 ký tự (cột `phone VARCHAR(50)`). */
const MEMBER_PHONE_RE = /^[0-9]{1,50}$/;

/** Loại thành viên (HDSD 2.2.7) — combobox 2 giá trị. */
const MEMBER_TYPES = [
  { value: 'TRADING_MEMBER', label: 'Thành viên kinh doanh' },
  { value: 'BROKERAGE_MEMBER', label: 'Thành viên môi giới' },
] as const;

/** Trạng thái thành viên — combobox 4 giá trị. */
const MEMBER_STATUSES = [
  { value: 'ACTIVE', label: 'Đang hoạt động' },
  { value: 'PAUSED', label: 'Tạm dừng giao dịch' },
  { value: 'STOPPED', label: 'Ngừng giao dịch' },
  { value: 'TERMINATED', label: 'Đã chấm dứt tư cách' },
] as const;

function memberTypeLabel(v: string): string {
  return MEMBER_TYPES.find((t) => t.value === v)?.label ?? v;
}

function memberStatusLabel(v: string): string {
  return MEMBER_STATUSES.find((s) => s.value === v)?.label ?? v;
}

type Message = { text: string; type: 'success' | 'error' | 'warn' };

type Form = {
  mode: 'create' | 'edit';
  code: string;
  memberType: string;
  companyName: string;
  address: string;
  phone: string;
  website: string;
  status: string;
  versionId?: string;
};

export default function MembersPage() {
  const { currentUserId, currentRole } = useBackoffice();
  const canAct = currentRole !== 'ROLE_MAKER';

  const [rows, setRows] = useState<MemberDto[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<Message | null>(null);
  const [filters, setFilters] = useState({
    code: '',
    memberType: '',
    company: '',
    address: '',
    phone: '',
    website: '',
    status: '',
  });

  const [form, setForm] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<{ text: string; kind: 'error' | 'warn' } | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [deletingCode, setDeletingCode] = useState<string | null>(null);
  const [exporting, setExporting] = useState(false);

  // 09-50: GD chờ duyệt cho trading members — map entity_id → tx (để hiện badge + nút inline)
  const [pendingTx, setPendingTx] = useState<Map<string, ApprovalTransaction>>(new Map());
  const [actingId, setActingId] = useState<string | null>(null);
  const [rejecting, setRejecting] = useState<ApprovalTransaction | null>(null);
  const [rejectReason, setRejectReason] = useState('');
  const [rejectErr, setRejectErr] = useState<string | null>(null);
  const [submittingReject, setSubmittingReject] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [memberRows, txList] = await Promise.all([
        listTradingMembers(currentUserId || undefined),
        listPendingApprovals(currentUserId || undefined),
      ]);
      const map = new Map<string, ApprovalTransaction>();
      for (const tx of txList) {
        if (tx.entity_type === 'TRADING_MEMBER') {
          map.set(tx.entity_id, tx);
          if (!memberRows.some((r) => r.member_code === tx.entity_id)) {
            let parsed: Record<string, unknown> = {};
            try {
              parsed = JSON.parse(tx.new_data || '{}') as Record<string, unknown>;
            } catch {
              // ignore json parse error
            }
            memberRows.unshift({
              id: tx.entity_id,
              member_code: tx.entity_id,
              member_type: String(parsed.member_type || 'TRADING_MEMBER'),
              company_name: String(parsed.company_name || ''),
              address: String(parsed.address || ''),
              phone: String(parsed.phone || ''),
              website: String(parsed.website || ''),
              status: 'PENDING',
              maker_id: tx.maker_id,
              checker_id: '',
              created_at: tx.created_at,
              updated_at: tx.created_at,
              version_id: '0',
            });
          }
        }
      }
      setPendingTx(map);
      setRows(memberRows);
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setLoading(false);
    }
  }, [currentUserId]);

  useEffect(() => {
    void load();
  }, [load]);

  /**
   * FDS §10.3 — 409 (optimistic lock) KHÔNG phải lỗi người dùng ⇒ màu cảnh báo
   * (không đỏ) + tự ẩn sau 3s. Timer do effect quản lý (cleanup khi message đổi)
   * để không giết banner mới hơn.
   */
  useEffect(() => {
    if (message?.type !== 'warn') return;
    const t = setTimeout(() => setMessage(null), 3000);
    return () => clearTimeout(t);
  }, [message]);

  /**
   * Sau 409 (chế độ SỬA): nạp lại `version_id` của dòng để lần bấm "Chấp nhận"
   * sau dùng version MỚI. Nếu không, modal kẹt 409 mãi (gửi lại version cũ).
   */
  const refreshVersion = async (code: string) => {
    try {
      const fresh = await getTradingMember(code, undefined);
      setForm((f) => (f && f.mode === 'edit' && f.code === code ? { ...f, versionId: fresh.version_id } : f));
    } catch {
      /* dòng đã bị xoá ⇒ để người dùng tự xử lý */
    }
    void load();
  };

  const reportError = useCallback(
    (err: unknown) => {
      if (err instanceof UsersApiError && err.httpStatus === 409) {
        // Copy lấy từ server (409 gộp version lệch / mã trùng) — đừng bỏ mất.
        setMessage({ text: err.message || 'Dữ liệu đã thay đổi, đang tải lại...', type: 'warn' });
        void load();
        return;
      }
      setMessage({ text: errText(err), type: 'error' });
    },
    [load],
  );

  const openCreate = () => {
    setFormErr(null);
    setForm({
      mode: 'create',
      code: '',
      memberType: MEMBER_TYPES[0].value,
      companyName: '',
      address: '',
      phone: '',
      website: '',
      status: MEMBER_STATUSES[0].value,
    });
  };

  const openEdit = (r: MemberDto) => {
    setFormErr(null);
    setForm({
      mode: 'edit',
      code: r.member_code,
      memberType: r.member_type,
      companyName: r.company_name,
      address: r.address ?? '',
      phone: r.phone ?? '',
      website: r.website ?? '',
      status: r.status,
      versionId: r.version_id,
    });
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form) return;

    const code = form.code.trim();
    if (!MEMBER_CODE_RE.test(code)) {
      setFormErr({ text: 'Mã thành viên phải là số, tối đa 20 ký tự.', kind: 'error' });
      return;
    }
    if (form.mode === 'create' && rows.some((r) => r.member_code === code)) {
      setFormErr({ text: 'Mã thành viên đã tồn tại', kind: 'error' });
      return;
    }
    const companyName = form.companyName.trim();
    if (!companyName) {
      setFormErr({ text: 'Tên công ty là bắt buộc.', kind: 'error' });
      return;
    }
    const phone = form.phone.trim();
    if (phone && !MEMBER_PHONE_RE.test(phone)) {
      setFormErr({ text: 'Số điện thoại phải là số, tối đa 50 ký tự.', kind: 'error' });
      return;
    }

    setSubmitting(true);
    setFormErr(null);
    try {
      const payload = {
        member_code: code,
        member_type: form.memberType,
        company_name: companyName,
        address: form.address.trim(),
        phone,
        website: form.website.trim(),
        status: form.status,
      };
      if (form.mode === 'create') {
        // KHÔNG gửi version_id ⇒ server tạo dòng mới ⇒ 201.
        await saveTradingMember(code, payload, undefined);
        setForm(null);
        setMessage({ text: `Đã gửi yêu cầu thêm thành viên ${code} (chờ duyệt).`, type: 'success' });
      } else {
        await saveTradingMember(code, { ...payload, version_id: form.versionId! }, undefined);
        setForm(null);
        setMessage({ text: `Đã gửi yêu cầu cập nhật thành viên ${code} (chờ duyệt).`, type: 'success' });
      }
      await load();
    } catch (err) {
      if (err instanceof UsersApiError && err.httpStatus === 409) {
        if (form.mode === 'create') {
          setFormErr({ text: err.message || 'Mã đã tồn tại.', kind: 'error' });
        } else {
          setFormErr({ text: err.message || 'Dữ liệu đã thay đổi, đang tải lại...', kind: 'warn' });
          void refreshVersion(code);
        }
        return;
      }
      setFormErr({ text: errText(err), kind: 'error' });
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (r: MemberDto) => {
    if (!window.confirm(`Xoá thành viên "${r.member_code}"?`)) return;
    setDeletingCode(r.member_code);
    setMessage(null);
    try {
      await deleteTradingMember(r.member_code, r.version_id, undefined);
      setMessage({ text: `Đã gửi yêu cầu xoá thành viên ${r.member_code} (chờ duyệt).`, type: 'success' });
      await load();
    } catch (err) {
      reportError(err);
    } finally {
      setDeletingCode(null);
    }
  };

  const handleApprove = async (tx: ApprovalTransaction) => {
    if (!window.confirm(`Duyệt GD ${tx.trans_code} cho thành viên "${tx.entity_id}"?`)) return;
    setActingId(tx.id);
    setMessage(null);
    try {
      await approveTransaction(tx.id, currentUserId || undefined);
      setMessage({ text: `Đã duyệt GD ${tx.trans_code} (${tx.entity_id}).`, type: 'success' });
      await load();
    } catch (err) {
      if (err instanceof UsersApiError && err.httpStatus === 403) {
        setMessage({ text: err.message || 'Bạn không có quyền duyệt yêu cầu này.', type: 'error' });
      } else if (err instanceof UsersApiError && err.httpStatus === 409) {
        setMessage({ text: err.message || 'Dữ liệu đã thay đổi, đang tải lại...', type: 'warn' });
        void load();
      } else {
        setMessage({ text: errText(err), type: 'error' });
      }
    } finally {
      setActingId(null);
    }
  };

  const openReject = (tx: ApprovalTransaction) => {
    setRejectErr(null);
    setRejectReason('');
    setRejecting(tx);
  };

  const submitReject = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!rejecting) return;
    if (!rejectReason.trim()) {
      setRejectErr('Lý do từ chối là bắt buộc.');
      return;
    }
    setSubmittingReject(true);
    setRejectErr(null);
    try {
      await rejectTransaction(rejecting.id, rejectReason.trim(), currentUserId || undefined);
      setMessage({ text: `Đã từ chối GD ${rejecting.trans_code} (${rejecting.entity_id}).`, type: 'success' });
      setRejecting(null);
      await load();
    } catch (err) {
      if (err instanceof UsersApiError && err.httpStatus === 409) {
        setRejectErr(err.message || 'Dữ liệu đã thay đổi, đang tải lại...');
        void load();
      } else {
        setRejectErr(errText(err));
      }
    } finally {
      setSubmittingReject(false);
    }
  };

  const handleExport = async () => {
    setExporting(true);
    setMessage(null);
    try {
      const blob = await exportTradingMembersCsv();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'thanh-vien-kinh-doanh.csv';
      a.click();
      URL.revokeObjectURL(url);
      setMessage({ text: 'Đã kết xuất danh sách thành viên.', type: 'success' });
    } catch (err) {
      reportError(err);
    } finally {
      setExporting(false);
    }
  };

  const statusText = (code: string, status: string) => {
    const tx = pendingTx.get(code);
    if (!tx) return memberStatusLabel(status);
    if (tx.trans_code === '9997') return 'Chờ duyệt (Xoá)';
    if (tx.trans_code === '9998') return 'Chờ duyệt (Sửa)';
    return 'Chờ duyệt (Thêm mới)';
  };

  const needle = (s: string) => s.trim().toLowerCase();
  const filtered = rows.filter(
    (r) =>
      r.member_code.toLowerCase().includes(needle(filters.code)) &&
      memberTypeLabel(r.member_type).toLowerCase().includes(needle(filters.memberType)) &&
      (r.company_name ?? '').toLowerCase().includes(needle(filters.company)) &&
      (r.address ?? '').toLowerCase().includes(needle(filters.address)) &&
      (r.phone ?? '').toLowerCase().includes(needle(filters.phone)) &&
      (r.website ?? '').toLowerCase().includes(needle(filters.website)) &&
      statusText(r.member_code, r.status).toLowerCase().includes(needle(filters.status)),
  );

  const filterCell = (
    field: 'code' | 'memberType' | 'company' | 'address' | 'phone' | 'website' | 'status',
    label: string,
  ) => (
    <th style={{ padding: '0 16px 8px' }}>
      <input
        className="bo-field is-search"
        value={filters[field]}
        onChange={(e) => setFilters((s) => ({ ...s, [field]: e.target.value }))}
        placeholder="Tìm…"
        aria-label={`Tìm theo ${label}`}
        style={{ textTransform: 'none' }}
      />
    </th>
  );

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
            <span>Tham số hệ thống</span>
            <span>/</span>
            <span className="bo-sub-sm">TV Kinh Doanh - Môi Giới</span>
          </div>
          <h1 className="bo-title">THÀNH VIÊN KINH DOANH - MÔI GIỚI (HDSD 2.2.7)</h1>
          <p className="bo-sub-sm">
            Danh sách thành viên kinh doanh và công ty môi giới được phép tham gia thị trường.{' '}
            <span className="bo-cur">Quy trình Duyệt 2 bước</span> (Maker submit, Checker duyệt inline).
          </p>
        </div>
      </div>

      {message && (
        <div role="alert" className={bannerClass}>
          {message.text}
        </div>
      )}

      <div className="bo-header-row">
        <div className="bo-h2">DANH SÁCH THÀNH VIÊN</div>
        <div className="bo-row">
          <button onClick={openCreate} className="bo-btn is-primary is-lg">
            Thêm mới
          </button>
          <button
            onClick={() => void handleExport()}
            disabled={exporting || loading}
            className="bo-btn is-ghost"
          >
            {exporting ? 'Đang kết xuất...' : 'Kết xuất'}
          </button>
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
              <th>Mã</th>
              <th>Thành viên</th>
              <th>Tên công ty</th>
              <th>Địa chỉ</th>
              <th>Số điện thoại</th>
              <th>Website</th>
              <th>Trạng thái</th>
            </tr>
            <tr>
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('code', 'mã')}
              {filterCell('memberType', 'thành viên')}
              {filterCell('company', 'tên công ty')}
              {filterCell('address', 'địa chỉ')}
              {filterCell('phone', 'số điện thoại')}
              {filterCell('website', 'website')}
              {filterCell('status', 'trạng thái')}
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={8} className="bo-empty">
                  Đang tải dữ liệu từ máy chủ...
                </td>
              </tr>
            )}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={8} className="bo-empty">
                  Chưa khai báo thành viên nào.
                </td>
              </tr>
            )}
            {!loading && rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={8} className="bo-empty">
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {!loading &&
              filtered.map((r) => {
                const tx = pendingTx.get(r.member_code);
                return (
                  <tr key={r.member_code}>
                    <td>
                      <div className="bo-row">
                        <button
                          onClick={() => openEdit(r)}
                          disabled={!!tx}
                          aria-label={`Sửa ${r.member_code}`}
                          title={tx ? 'Đang chờ duyệt' : 'Sửa'}
                          className="bo-btn is-sm"
                          style={{ minHeight: 28 }}
                        >
                          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                            <path d="M12 20h9" />
                            <path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z" />
                          </svg>
                        </button>
                        <button
                          onClick={() => void handleDelete(r)}
                          disabled={!!tx || deletingCode === r.member_code}
                          aria-label={`Xoá ${r.member_code}`}
                          title={tx ? 'Đang chờ duyệt' : 'Xoá'}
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
                        {canAct && tx && (
                          <>
                            <button
                              onClick={() => void handleApprove(tx)}
                              disabled={actingId === tx.id}
                              aria-label={`Duyệt ${tx.entity_id}`}
                              title="Duyệt"
                              className="bo-btn is-sm is-primary"
                              style={{ minHeight: 28 }}
                            >
                              Duyệt
                            </button>
                            <button
                              onClick={() => openReject(tx)}
                              disabled={actingId === tx.id}
                              aria-label={`Từ chối ${tx.entity_id}`}
                              title="Từ chối"
                              className="bo-btn is-sm down"
                              style={{ minHeight: 28 }}
                            >
                              Từ chối
                            </button>
                          </>
                        )}
                      </div>
                    </td>
                    <td className="bo-code-primary">{r.member_code}</td>
                    <td className="muted">{memberTypeLabel(r.member_type)}</td>
                    <td className="strong">{r.company_name}</td>
                    <td>{r.address || '—'}</td>
                    <td>{r.phone || '—'}</td>
                    <td>
                      {r.website ? (
                        <a href={r.website} target="_blank" rel="noreferrer" className="up">
                          {r.website}
                        </a>
                      ) : (
                        '—'
                      )}
                    </td>
                    <td>
                      {tx ? (
                        <span className="bo-pill is-warn">{statusText(r.member_code, r.status)}</span>
                      ) : (
                        <span className="bo-pill is-ok">{memberStatusLabel(r.status)}</span>
                      )}
                    </td>
                  </tr>
                );
              })}
          </tbody>
        </table>
      </div>

      {!loading && rows.length > 0 && (
        <div className="bo-right bo-sub-sm">Tổng: {filtered.length} thành viên</div>
      )}

      {form && (
        <div className="modal-overlay">
          <div className="modal-card">
            <h3 className="bo-h4">
              {form.mode === 'create' ? 'Thêm thành viên' : 'Sửa thành viên'}
            </h3>

            <form onSubmit={handleSubmit} className="bo-stack-sm">
              <div>
                <label htmlFor="tm-code" className="bo-label">
                  Mã thành viên (*)
                </label>
                <input
                  id="tm-code"
                  className="bo-field"
                  value={form.code}
                  onChange={(e) => setForm({ ...form, code: e.target.value })}
                  disabled={form.mode === 'edit'}
                  inputMode="numeric"
                  autoFocus={form.mode === 'create'}
                  required
                  placeholder="VD: 0001"
                />
              </div>

              <div>
                <label htmlFor="tm-type" className="bo-label">
                  Thành viên kinh doanh/Thành viên môi giới (*)
                </label>
                <select
                  id="tm-type"
                  className="bo-field"
                  value={form.memberType}
                  onChange={(e) => setForm({ ...form, memberType: e.target.value })}
                  required
                >
                  {MEMBER_TYPES.map((t) => (
                    <option key={t.value} value={t.value}>
                      {t.label}
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label htmlFor="tm-company" className="bo-label">
                  Tên công ty (*)
                </label>
                <input
                  id="tm-company"
                  className="bo-field"
                  value={form.companyName}
                  onChange={(e) => setForm({ ...form, companyName: e.target.value })}
                  autoFocus={form.mode === 'edit'}
                  required
                  maxLength={4000}
                  placeholder="Tên công ty (tối đa 4000 ký tự)"
                />
              </div>

              <div>
                <label htmlFor="tm-address" className="bo-label">
                  Địa chỉ
                </label>
                <input
                  id="tm-address"
                  className="bo-field"
                  value={form.address}
                  onChange={(e) => setForm({ ...form, address: e.target.value })}
                  maxLength={4000}
                  placeholder="Địa chỉ công ty (tối đa 4000 ký tự)"
                />
              </div>

              <div>
                <label htmlFor="tm-phone" className="bo-label">
                  Số điện thoại
                </label>
                <input
                  id="tm-phone"
                  className="bo-field"
                  value={form.phone}
                  onChange={(e) => setForm({ ...form, phone: e.target.value })}
                  inputMode="numeric"
                  maxLength={50}
                  placeholder="VD: 0901234567"
                />
              </div>

              <div>
                <label htmlFor="tm-website" className="bo-label">
                  Website
                </label>
                <input
                  id="tm-website"
                  className="bo-field"
                  value={form.website}
                  onChange={(e) => setForm({ ...form, website: e.target.value })}
                  maxLength={255}
                  placeholder="https://"
                />
              </div>

              <div>
                <label htmlFor="tm-status" className="bo-label">
                  Trạng thái (*)
                </label>
                <select
                  id="tm-status"
                  className="bo-field"
                  value={form.status}
                  onChange={(e) => setForm({ ...form, status: e.target.value })}
                  required
                >
                  {MEMBER_STATUSES.map((s) => (
                    <option key={s.value} value={s.value}>
                      {s.label}
                    </option>
                  ))}
                </select>
              </div>

              {formErr && (
                <div
                  role="alert"
                  className={formErr.kind === 'warn' ? 'bo-banner is-warn' : 'bo-banner is-err'}
                >
                  {formErr.text}
                </div>
              )}

              <div className="bo-row" style={{ justifyContent: 'flex-end' }}>
                <button
                  type="button"
                  onClick={() => setForm(null)}
                  disabled={submitting}
                  className="bo-btn is-ghost"
                >
                  Đóng
                </button>
                <button type="submit" disabled={submitting} className="bo-btn is-primary is-lg">
                  {submitting ? 'Đang lưu...' : 'Chấp nhận'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {rejecting && (
        <div className="modal-overlay">
          <div className="modal-card">
            <h3 className="bo-h4">
              Từ chối giao dịch {rejecting.trans_code} ({rejecting.entity_id})
            </h3>
            <form onSubmit={submitReject} className="bo-stack-sm">
              <div>
                <label htmlFor="reject-reason" className="bo-label">
                  Lý do từ chối (*)
                </label>
                <textarea
                  id="reject-reason"
                  className="bo-field"
                  rows={3}
                  required
                  autoFocus
                  value={rejectReason}
                  onChange={(e) => setRejectReason(e.target.value)}
                  placeholder="Nhập lý do từ chối yêu cầu..."
                />
              </div>

              {rejectErr && (
                <div role="alert" className="bo-banner is-err">
                  {rejectErr}
                </div>
              )}

              <div className="bo-row" style={{ justifyContent: 'flex-end' }}>
                <button
                  type="button"
                  onClick={() => setRejecting(null)}
                  disabled={submittingReject}
                  className="bo-btn is-ghost"
                >
                  Đóng
                </button>
                <button
                  type="submit"
                  disabled={submittingReject}
                  className="bo-btn down is-lg"
                >
                  {submittingReject ? 'Đang từ chối...' : 'Từ chối'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

