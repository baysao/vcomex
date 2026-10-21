'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  getSystemParam,
  listSystemParams,
  saveSystemParam,
  createSystemParam,
  deleteSystemParam,
  exportSystemParamsCsv,
  errText,
  UsersApiError,
  type SystemParameter,
} from '@/lib/paramsApi';

/**
 * 09-25 Task 4 — màn Tham số hệ thống đọc `system_parameters` trên PostgreSQL.
 * 09-31 — dựng lại theo hình: ô tìm kiếm dưới mỗi header (lọc tại client), sửa
 * qua bút chì, kết xuất CSV. 09-34 — gỡ maker-checker: 4 cột (Thao tác | Tên tham
 * số | Giá trị | Mô tả), không còn cột Trạng thái / nút Duyệt; tạo/sửa hiệu lực
 * ngay, xoá là xoá thật.
 * 09-37 — **chuẩn hoá style theo FDS v2.0**: bỏ hết inline style/hex ⇒ dùng
 * class house `.bo-*` + token của `web/src/app/globals.css` (spec:
 * `docs/fcom-design-system-guidelines.md`; xem `LRN-2026-0024`).
 *
 * Ghi tham số dùng optimistic lock: luôn gửi `version_id` của bản ghi **vừa đọc**.
 * Server trả 400 nếu thiếu, 409 nếu lệch ⇒ nếu có người khác sửa giữa lúc, màn báo
 * xung đột thay vì âm thầm ghi đè.
 */

/** Khớp `appsec.ValidateID` phía server: 1..64 ký tự [A-Za-z0-9_-]. */
const PARAM_KEY_RE = /^[A-Za-z0-9_-]{1,64}$/;

type Message = { text: string; type: 'success' | 'error' | 'warn' };

type Form =
  | { mode: 'create'; key: string; value: string; desc: string }
  | { mode: 'edit'; key: string; value: string; desc: string; versionId: string };

export default function SystemParamsPage() {
  const [rows, setRows] = useState<SystemParameter[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<Message | null>(null);
  const [filters, setFilters] = useState({ key: '', value: '', desc: '' });

  const [form, setForm] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<{ text: string; kind: 'error' | 'warn' } | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [deletingKey, setDeletingKey] = useState<string | null>(null);
  const [exporting, setExporting] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      // KHÔNG setMessage(null) ở đây (09-32): load chạy sau MỌI thao tác —
      // tự xoá message sẽ làm banner thành công biến mất ngay (backlog 09-29).
      // Lỗi tải vẫn set message như cũ.
      setRows(await listSystemParams(undefined));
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
   * (không đỏ) + tự ẩn sau 3s. Timer do effect quản lý (cleanup khi message đổi).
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
      const fresh = await getSystemParam(code, undefined);
      setForm((f) => (f && f.mode === 'edit' && f.key === code ? { ...f, versionId: fresh.version_id } : f));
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
    setForm({ mode: 'create', key: '', value: '', desc: '' });
  };

  const openEdit = (p: SystemParameter) => {
    setFormErr(null);
    setForm({
      mode: 'edit',
      key: p.param_key,
      value: p.param_value,
      desc: p.description,
      versionId: p.version_id,
    });
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form) return;

    if (form.mode === 'create') {
      const key = form.key.trim();
      if (!PARAM_KEY_RE.test(key)) {
        setFormErr({ text: 'Mã tham số chỉ gồm chữ, số, gạch dưới/gạch ngang (1-64 ký tự).', kind: 'error' });
        return;
      }
      if (rows.some((r) => r.param_key === key)) {
        setFormErr({ text: 'Mã tham số đã tồn tại', kind: 'error' });
        return;
      }
      setSubmitting(true);
      setFormErr(null);
      try {
        await createSystemParam(key, {
          param_value: form.value.trim(),
          description: form.desc.trim(),
        });
        setForm(null);
        setMessage({ text: `Đã tạo tham số ${key}`, type: 'success' });
        await load();
      } catch (err) {
        // 409 ở chế độ TẠO = mã đã tồn tại ⇒ lỗi NGƯỜI DÙNG (đỏ) + message server.
        if (err instanceof UsersApiError && err.httpStatus === 409) {
          setFormErr({ text: err.message || 'Mã tham số đã tồn tại.', kind: 'error' });
        } else {
          setFormErr({ text: errText(err), kind: 'error' });
        }
      } finally {
        setSubmitting(false);
      }
      return;
    }

    const raw = form.value.trim();
    if (raw === '') {
      setFormErr({ text: 'Giá trị không được để trống.', kind: 'error' });
      return;
    }
    const key = form.key;
    setSubmitting(true);
    setFormErr(null);
    try {
      await saveSystemParam(key, {
        param_value: raw,
        description: form.desc.trim(),
        version_id: form.versionId,
      });
      setForm(null);
      setMessage({ text: `Đã cập nhật ${key}`, type: 'success' });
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
        setFormErr({ text: err.message || 'Dữ liệu đã thay đổi, đang tải lại...', kind: 'warn' });
        void refreshVersion(key);
        return;
      }
      setFormErr({ text: errText(err), kind: 'error' });
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (p: SystemParameter) => {
    if (!window.confirm(`Xoá tham số "${p.param_key}"?`)) return;
    setDeletingKey(p.param_key);
    setMessage(null);
    try {
      await deleteSystemParam(p.param_key, p.version_id);
      setMessage({ text: `Đã xoá tham số ${p.param_key}.`, type: 'success' });
      await load();
    } catch (err) {
      reportError(err);
    } finally {
      setDeletingKey(null);
    }
  };

  const handleExport = async () => {
    setExporting(true);
    setMessage(null);
    try {
      const blob = await exportSystemParamsCsv();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'tham-so-he-thong.csv';
      a.click();
      URL.revokeObjectURL(url);
      setMessage({ text: 'Đã kết xuất tham số hệ thống.', type: 'success' });
    } catch (err) {
      reportError(err);
    } finally {
      setExporting(false);
    }
  };

  const needle = (s: string) => s.trim().toLowerCase();
  const filtered = rows.filter(
    (p) =>
      p.param_key.toLowerCase().includes(needle(filters.key)) &&
      (p.param_value || '').toLowerCase().includes(needle(filters.value)) &&
      (p.description || '').toLowerCase().includes(needle(filters.desc)),
  );

  const filterCell = (field: 'key' | 'value' | 'desc', label: string) => (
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
            <span className="bo-sub-sm">Tham Số Hệ Thống</span>
          </div>
          <h1 className="bo-title">THAM SỐ HỆ THỐNG (HDSD 2.2.5)</h1>
          <p className="bo-sub-sm">
            Khai báo tham số chung dùng cho toàn hệ thống (thuế, kỳ hạn, mặc định...){' '}
            <span className="bo-cur">Ghi có khóa lạc quan</span> (gửi kèm version của bản ghi vừa
            đọc); xoá là xoá thật.
          </p>
        </div>
      </div>

      {message && (
        <div role="alert" className={bannerClass}>
          {message.text}
        </div>
      )}

      <div className="bo-header-row">
        <div className="bo-h2">DANH SÁCH THAM SỐ</div>
        <div className="bo-row">
          <button onClick={openCreate} className="bo-btn is-primary is-lg">
            Tạo tham số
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
              <th style={{ width: 140 }}>Thao tác</th>
              <th>Tên tham số</th>
              <th>Giá trị</th>
              <th>Mô tả</th>
            </tr>
            <tr>
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('key', 'tên tham số')}
              {filterCell('value', 'giá trị')}
              {filterCell('desc', 'mô tả')}
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={4} className="bo-empty">
                  Đang tải dữ liệu từ máy chủ...
                </td>
              </tr>
            )}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={4} className="bo-empty">
                  Chưa có tham số nào trong hệ thống.
                </td>
              </tr>
            )}
            {!loading && rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={4} className="bo-empty">
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {!loading &&
              filtered.map((p) => (
                <tr key={p.param_key}>
                  <td>
                    <div className="bo-row">
                      <button
                        onClick={() => openEdit(p)}
                        aria-label={`Sửa ${p.param_key}`}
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
                        onClick={() => void handleDelete(p)}
                        disabled={deletingKey === p.param_key}
                        aria-label={`Xoá ${p.param_key}`}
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
                  <td className="bo-code-primary">{p.param_key}</td>
                  <td className="tabular-nums">{p.param_value || '—'}</td>
                  <td className="muted">{p.description || '—'}</td>
                </tr>
              ))}
          </tbody>
        </table>
      </div>

      {!loading && rows.length > 0 && (
        <div className="bo-right bo-sub-sm">Tổng: {filtered.length} tham số</div>
      )}

      {form && (
        <div className="modal-overlay">
          <div className="modal-card">
            <h3 className="bo-h4">
              {form.mode === 'create' ? 'Tạo tham số hệ thống' : 'Sửa tham số hệ thống'}
            </h3>

            <form onSubmit={handleSubmit} className="bo-stack-sm">
              <div>
                <label htmlFor="param-key" className="bo-label">
                  Mã tham số {form.mode === 'create' ? '(*)' : ''}
                </label>
                <input
                  id="param-key"
                  className="bo-field"
                  value={form.key}
                  onChange={(e) => setForm({ ...form, key: e.target.value })}
                  disabled={form.mode === 'edit'}
                  autoFocus={form.mode === 'create'}
                  required={form.mode === 'create'}
                  placeholder="VD: TAX_VAT_DEFAULT"
                />
              </div>

              <div>
                <label htmlFor="param-value" className="bo-label">
                  Giá trị tham số
                </label>
                <input
                  id="param-value"
                  className="bo-field tabular-nums"
                  value={form.value}
                  onChange={(e) => setForm({ ...form, value: e.target.value })}
                  autoFocus={form.mode === 'edit'}
                />
              </div>

              <div>
                <label htmlFor="param-desc" className="bo-label">
                  Mô tả
                </label>
                <textarea
                  id="param-desc"
                  className="bo-field"
                  value={form.desc}
                  onChange={(e) => setForm({ ...form, desc: e.target.value })}
                  rows={3}
                  style={{ resize: 'vertical' }}
                />
              </div>

              {form.mode === 'edit' && (
                <div className="bo-micro">Lưu thay đổi sẽ áp dụng ngay giá trị mới.</div>
              )}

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
