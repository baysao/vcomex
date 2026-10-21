'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  getTradingMember,
  listTradingMembers,
  saveTradingMember,
  deleteTradingMember,
  exportTradingMembersCsv,
  errText,
  UsersApiError,
  type TradingMember as MemberDto,
} from '@/lib/paramsApi';

/**
 * 09-36 — màn Thành viên kinh doanh – môi giới đọc `trading_members` trên
 * PostgreSQL. 09-37 — **chuẩn hoá style theo FDS v2.0**: bỏ hết inline
 * style/hex ⇒ dùng class house `.bo-*` + token của `web/src/app/globals.css`
 * (spec: `docs/fcom-design-system-guidelines.md`; xem `LRN-2026-0024`).
 *
 * Bố cục: 7 cột theo hình (`Thao tác | Mã | Thành viên | Tên công ty | Địa chỉ |
 * Số điện thoại | Website`), ô tìm kiếm dưới mỗi header (lọc client), nút
 * **Thêm mới** + **Kết xuất**, sửa qua modal 7 trường, xoá qua icon thùng rác.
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
  });

  const [form, setForm] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<{ text: string; kind: 'error' | 'warn' } | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [deletingCode, setDeletingCode] = useState<string | null>(null);
  const [exporting, setExporting] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      // KHÔNG setMessage(null) ở đây (09-32): load chạy sau MỌI thao tác —
      // tự xoá message sẽ làm banner thành công biến mất ngay.
      setRows(await listTradingMembers(undefined));
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setLoading(false);
    }
  }, []);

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
        setMessage({ text: `Đã tạo thành viên ${code}.`, type: 'success' });
      } else {
        await saveTradingMember(code, { ...payload, version_id: form.versionId! }, undefined);
        setForm(null);
        setMessage({ text: `Đã cập nhật thành viên ${code}.`, type: 'success' });
      }
      await load();
    } catch (err) {
      // FDS §10.3: 409 (optimistic lock) không phải lỗi người dùng ⇒ banner CẢNH
      // BÁO (vàng), không đỏ; modal giữ mở để người dùng thấy lý do.
      if (err instanceof UsersApiError && err.httpStatus === 409) {
        // Server gộp HAI nguyên nhân vào cùng mã 409: version lệch (SỬA) và mã
        // đã tồn tại (TẠO). Phân biệt bằng mode của form:
        //   TẠO ⇒ lỗi NGƯỜI DÙNG (đỏ, phải đổi mã);
        //   SỬA ⇒ xung đột phiên bản (vàng) + nạp lại `version_id` để bấm
        //   "Chấp nhận" lần sau KHÔNG kẹt 409 mãi.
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
      setMessage({ text: `Đã xoá thành viên ${r.member_code}.`, type: 'success' });
      await load();
    } catch (err) {
      reportError(err);
    } finally {
      setDeletingCode(null);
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

  const needle = (s: string) => s.trim().toLowerCase();
  const filtered = rows.filter(
    (r) =>
      r.member_code.toLowerCase().includes(needle(filters.code)) &&
      memberTypeLabel(r.member_type).toLowerCase().includes(needle(filters.memberType)) &&
      (r.company_name ?? '').toLowerCase().includes(needle(filters.company)) &&
      (r.address ?? '').toLowerCase().includes(needle(filters.address)) &&
      (r.phone ?? '').toLowerCase().includes(needle(filters.phone)) &&
      (r.website ?? '').toLowerCase().includes(needle(filters.website)),
  );

  const filterCell = (
    field: 'code' | 'memberType' | 'company' | 'address' | 'phone' | 'website',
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
            <span className="bo-cur">Mã thành viên là số</span>, có khóa lạc quan khi lưu.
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
              <th style={{ width: 120 }}>Thao tác</th>
              <th>Mã</th>
              <th>Thành viên</th>
              <th>Tên công ty</th>
              <th>Địa chỉ</th>
              <th>Số điện thoại</th>
              <th>Website</th>
            </tr>
            <tr>
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('code', 'mã')}
              {filterCell('memberType', 'thành viên')}
              {filterCell('company', 'tên công ty')}
              {filterCell('address', 'địa chỉ')}
              {filterCell('phone', 'số điện thoại')}
              {filterCell('website', 'website')}
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={7} className="bo-empty">
                  Đang tải dữ liệu từ máy chủ...
                </td>
              </tr>
            )}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={7} className="bo-empty">
                  Chưa khai báo thành viên nào.
                </td>
              </tr>
            )}
            {!loading && rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={7} className="bo-empty">
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {!loading &&
              filtered.map((r) => (
                <tr key={r.member_code}>
                  <td>
                    <div className="bo-row">
                      <button
                        onClick={() => openEdit(r)}
                        aria-label={`Sửa ${r.member_code}`}
                        title="Sửa"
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
                        disabled={deletingCode === r.member_code}
                        aria-label={`Xoá ${r.member_code}`}
                        title="Xoá"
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
                </tr>
              ))}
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
    </div>
  );
}

