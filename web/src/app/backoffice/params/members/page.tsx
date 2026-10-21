'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listTradingMembers,
  saveTradingMember,
  deleteTradingMember,
  exportTradingMembersCsv,
  errText,
  type TradingMember as MemberDto,
} from '@/lib/paramsApi';

/**
 * 09-36 — màn Thành viên kinh doanh – môi giới đọc `trading_members` trên
 * PostgreSQL.
 *
 * Dựng lại theo hình: **7 cột** (`Thao tác | Mã | Thành viên | Tên công ty |
 * Địa chỉ | Số điện thoại | Website`), ô tìm kiếm dưới mỗi header (lọc client),
 * nút **Thêm mới** + **Kết xuất**, sửa qua modal 7 trường, xoá qua icon thùng
 * rác. Ô liệt kê READ-ONLY — mọi ghi đi qua modal (mẫu của `params/currency`).
 *
 * Mã thành viên là **chuỗi số** (`member_code`, UNIQUE) ⇒ giữ nguyên chuỗi để
 * không mất số 0 đứng đầu; KHÔNG `Number()`.
 *
 * Màn này KHÔNG có trường tiền ⇒ không dùng `fmtMoney`/`toMoney4`/`TABULAR`
 * (Rule #1 chỉ áp cho tiền).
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
  return MEMBER_STATUSES.find((s) => s.value === v)?.label ?? v ?? '—';
}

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
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);
  const [filters, setFilters] = useState({
    code: '',
    memberType: '',
    company: '',
    address: '',
    phone: '',
    website: '',
  });

  const [form, setForm] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<string | null>(null);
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
      setFormErr('Mã thành viên phải là số, tối đa 20 ký tự.');
      return;
    }
    if (form.mode === 'create' && rows.some((r) => r.member_code === code)) {
      setFormErr('Mã thành viên đã tồn tại');
      return;
    }
    const companyName = form.companyName.trim();
    if (!companyName) {
      setFormErr('Tên công ty là bắt buộc.');
      return;
    }
    const phone = form.phone.trim();
    if (phone && !MEMBER_PHONE_RE.test(phone)) {
      setFormErr('Số điện thoại phải là số, tối đa 50 ký tự.');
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
      setFormErr(errText(err));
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
      setMessage({ text: errText(err), type: 'error' });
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
      setMessage({ text: errText(err), type: 'error' });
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
    <th style={{ padding: '0 12px 8px' }}>
      <input
        value={filters[field]}
        onChange={(e) => setFilters((s) => ({ ...s, [field]: e.target.value }))}
        placeholder="Tìm…"
        aria-label={`Tìm theo ${label}`}
        style={{
          width: '100%', padding: '4px 8px', fontSize: 12,
          background: '#0b0e11', color: '#eaecef',
          border: '1px solid #2b3139', borderRadius: 4,
        }}
      />
    </th>
  );

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Tham số hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">TV Kinh Doanh - Môi Giới</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>
          THÀNH VIÊN KINH DOANH – MÔI GIỚI (HDSD 2.2.7)
        </h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Danh sách thành viên kinh doanh và công ty môi giới được phép tham gia thị trường.{' '}
          <b style={{ color: '#fcd535' }}>Mã thành viên là số</b>, có khóa lạc quan khi lưu.
        </p>
      </div>

      {message && (
        <div
          role="alert"
          style={{
            marginBottom: 12, padding: '8px 12px', borderRadius: 4, fontSize: 13,
            background: message.type === 'error' ? 'rgba(246,70,93,0.12)' : 'rgba(14,203,129,0.12)',
            color: message.type === 'error' ? '#f6465d' : '#0ecb81',
          }}
        >
          {message.text}
        </div>
      )}

      <div
        style={{
          background: 'var(--surface-card-dark, #1e2329)',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
          borderRadius: 'var(--radius-md, 8px)',
          padding: 20,
        }}
      >
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <div style={{ fontSize: 14, fontWeight: 600 }}>DANH SÁCH THÀNH VIÊN</div>
          <div style={{ display: 'flex', gap: 8 }}>
            <button
              onClick={openCreate}
              style={{
                padding: '8px 12px', fontSize: 13, borderRadius: 4, cursor: 'pointer',
                background: '#0ecb81', color: '#000000', fontWeight: 600, border: 'none',
              }}
            >
              Thêm mới
            </button>
            <button
              onClick={() => void handleExport()}
              disabled={exporting || loading}
              style={{
                padding: '8px 12px', fontSize: 13, borderRadius: 4,
                cursor: exporting || loading ? 'not-allowed' : 'pointer',
                background: 'transparent', color: '#0ecb81', border: '1px solid #0ecb81',
                opacity: exporting || loading ? 0.6 : 1,
              }}
            >
              {exporting ? 'Đang kết xuất…' : 'Kết xuất'}
            </button>
            <button
              onClick={() => void load()}
              disabled={loading}
              style={{
                padding: '8px 12px', fontSize: 13, borderRadius: 4, cursor: 'pointer',
                background: 'transparent', color: '#eaecef', border: '1px solid #2b3139',
              }}
            >
              {loading ? 'Đang tải…' : 'Tải lại'}
            </button>
          </div>
        </div>

        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, textAlign: 'left' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid #2b3139', color: '#848e9c', fontSize: 11 }}>
              <th style={{ padding: 12, width: 120 }}>Thao tác</th>
              <th style={{ padding: 12 }}>Mã</th>
              <th style={{ padding: 12 }}>Thành viên</th>
              <th style={{ padding: 12 }}>Tên công ty</th>
              <th style={{ padding: 12 }}>Địa chỉ</th>
              <th style={{ padding: 12 }}>Số điện thoại</th>
              <th style={{ padding: 12 }}>Website</th>
            </tr>
            <tr style={{ borderBottom: '1px solid #2b3139' }}>
              <th style={{ padding: '0 12px 8px' }} />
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
                <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Đang tải dữ liệu từ máy chủ…
                </td>
              </tr>
            )}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Chưa khai báo thành viên nào.
                </td>
              </tr>
            )}
            {!loading && rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {!loading &&
              filtered.map((r) => (
                <tr key={r.member_code} style={{ borderBottom: '1px solid #2b3139' }}>
                  <td style={{ padding: 12 }}>
                    <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
                      <button
                        onClick={() => openEdit(r)}
                        aria-label={`Sửa ${r.member_code}`}
                        title="Sửa"
                        style={{
                          padding: '4px 6px', borderRadius: 4, cursor: 'pointer',
                          background: '#0ecb81', border: 'none', color: '#000000', lineHeight: 0,
                        }}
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
                        style={{
                          padding: '4px 6px', borderRadius: 4, cursor: 'pointer',
                          background: 'transparent', border: '1px solid #2b3139',
                          color: '#f6465d', lineHeight: 0,
                          opacity: deletingCode === r.member_code ? 0.6 : 1,
                        }}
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
                  <td style={{ padding: 12, fontFamily: 'monospace', fontWeight: 700, color: '#fcd535' }}>
                    {r.member_code}
                  </td>
                  <td style={{ padding: 12, fontSize: 12, color: '#848e9c' }}>
                    {memberTypeLabel(r.member_type)}
                  </td>
                  <td style={{ padding: 12, fontWeight: 600 }}>{r.company_name}</td>
                  <td style={{ padding: 12, fontSize: 12 }}>{r.address || '—'}</td>
                  <td style={{ padding: 12, fontSize: 12 }}>{r.phone || '—'}</td>
                  <td style={{ padding: 12, fontSize: 12 }}>
                    {r.website ? (
                      <a href={r.website} target="_blank" rel="noreferrer" style={{ color: '#0ecb81' }}>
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

        {!loading && rows.length > 0 && (
          <div style={{ marginTop: 12, textAlign: 'right', fontSize: 12, color: '#848e9c' }}>
            Tổng: {filtered.length} thành viên
          </div>
        )}
      </div>

      {form && (
        <div
          style={{
            position: 'fixed', inset: 0, zIndex: 50,
            display: 'flex', alignItems: 'center', justifyContent: 'center',
            backgroundColor: 'rgba(0,0,0,0.7)', padding: 16, overflowY: 'auto',
          }}
        >
          <div
            style={{
              width: '100%', maxWidth: 512, borderRadius: 'var(--radius-xl, 12px)',
              border: '1px solid var(--hairline-on-dark, #2b3139)',
              background: 'var(--surface-card-dark, #1e2329)', padding: 24,
            }}
          >
            <div
              style={{
                display: 'flex', alignItems: 'center', gap: 12,
                background: '#0ecb81', color: '#000000', marginBottom: 16,
                borderRadius: 'var(--radius-lg, 8px)', padding: '12px 16px',
              }}
            >
              <h3 style={{ fontSize: 18, fontWeight: 700, margin: 0, color: '#000000' }}>
                {form.mode === 'create' ? 'Thêm thành viên' : 'Sửa thành viên'}
              </h3>
            </div>

            <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
              <div>
                <label htmlFor="tm-code" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Mã thành viên <span style={{ color: '#f6465d' }}>*</span>
                </label>
                <input
                  id="tm-code"
                  value={form.code}
                  onChange={(e) => setForm({ ...form, code: e.target.value })}
                  disabled={form.mode === 'edit'}
                  inputMode="numeric"
                  autoFocus={form.mode === 'create'}
                  required
                  placeholder="VD: 0001"
                  style={{
                    ...modalInputStyle,
                    ...(form.mode === 'edit'
                      ? { background: '#181a20', color: '#848e9c', cursor: 'not-allowed' }
                      : {}),
                  }}
                />
              </div>

              <div>
                <label htmlFor="tm-type" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Thành viên kinh doanh/Thành viên môi giới <span style={{ color: '#f6465d' }}>*</span>
                </label>
                <select
                  id="tm-type"
                  value={form.memberType}
                  onChange={(e) => setForm({ ...form, memberType: e.target.value })}
                  required
                  style={modalInputStyle}
                >
                  {MEMBER_TYPES.map((t) => (
                    <option key={t.value} value={t.value}>
                      {t.label}
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label htmlFor="tm-company" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Tên công ty <span style={{ color: '#f6465d' }}>*</span>
                </label>
                <input
                  id="tm-company"
                  value={form.companyName}
                  onChange={(e) => setForm({ ...form, companyName: e.target.value })}
                  autoFocus={form.mode === 'edit'}
                  required
                  maxLength={4000}
                  placeholder="Tên công ty (tối đa 4000 ký tự)"
                  style={modalInputStyle}
                />
              </div>

              <div>
                <label htmlFor="tm-address" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Địa chỉ
                </label>
                <input
                  id="tm-address"
                  value={form.address}
                  onChange={(e) => setForm({ ...form, address: e.target.value })}
                  maxLength={4000}
                  placeholder="Địa chỉ công ty (tối đa 4000 ký tự)"
                  style={modalInputStyle}
                />
              </div>

              <div>
                <label htmlFor="tm-phone" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Số điện thoại
                </label>
                <input
                  id="tm-phone"
                  value={form.phone}
                  onChange={(e) => setForm({ ...form, phone: e.target.value })}
                  inputMode="numeric"
                  maxLength={50}
                  placeholder="VD: 0901234567"
                  style={modalInputStyle}
                />
              </div>

              <div>
                <label htmlFor="tm-website" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Website
                </label>
                <input
                  id="tm-website"
                  value={form.website}
                  onChange={(e) => setForm({ ...form, website: e.target.value })}
                  maxLength={255}
                  placeholder="https://"
                  style={modalInputStyle}
                />
              </div>

              <div>
                <label htmlFor="tm-status" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Trạng thái <span style={{ color: '#f6465d' }}>*</span>
                </label>
                <select
                  id="tm-status"
                  value={form.status}
                  onChange={(e) => setForm({ ...form, status: e.target.value })}
                  required
                  style={modalInputStyle}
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
                  style={{
                    padding: 12, fontSize: 13, borderRadius: 'var(--radius-lg, 8px)',
                    background: 'rgba(246,70,93,0.12)', color: '#f6465d',
                    border: '1px solid rgba(246,70,93,0.4)',
                  }}
                >
                  {formErr}
                </div>
              )}

              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 12, paddingTop: 8 }}>
                <button
                  type="button"
                  onClick={() => setForm(null)}
                  disabled={submitting}
                  style={{
                    padding: '8px 16px', background: 'var(--surface-elevated-dark, #2b3139)',
                    color: 'var(--text-muted-strong, #929aa5)', fontWeight: 500,
                    borderRadius: 'var(--radius-lg, 8px)', fontSize: 14,
                    opacity: submitting ? 0.6 : 1, cursor: submitting ? 'not-allowed' : 'pointer',
                  }}
                >
                  Đóng
                </button>
                <button
                  type="submit"
                  disabled={submitting}
                  style={{
                    padding: '8px 20px', background: '#0ecb81', color: '#000000',
                    fontWeight: 700, borderRadius: 'var(--radius-lg, 8px)', fontSize: 14,
                    opacity: submitting ? 0.7 : 1, cursor: submitting ? 'wait' : 'pointer',
                  }}
                >
                  {submitting ? 'Đang lưu…' : 'Chấp nhận'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

const modalInputStyle: React.CSSProperties = {
  width: '100%', padding: '10px 12px', fontSize: 14,
  color: 'var(--text-body, #eaecef)', background: '#0b0e11',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-lg, 8px)', fontFamily: 'inherit',
};
