'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listSystemParams,
  saveSystemParam,
  createSystemParam,
  deleteSystemParam,
  exportSystemParamsCsv,
  errText,
  type SystemParameter,
} from '@/lib/paramsApi';

/** Khớp `appsec.ValidateID` phía server: 1..64 ký tự [A-Za-z0-9_-]. */
const PARAM_KEY_RE = /^[A-Za-z0-9_-]{1,64}$/;

type Form =
  | { mode: 'create'; key: string; value: string; desc: string }
  | { mode: 'edit'; key: string; value: string; desc: string; versionId: string };

/**
 * 09-25 Task 4 — màn Tham số hệ thống đọc `system_parameters` trên PostgreSQL.
 * 09-31 — dựng lại theo hình: ô tìm kiếm dưới mỗi header (lọc tại client), sửa qua
 * bút chì, kết xuất CSV.
 * 09-34 — gỡ maker-checker: 4 cột (Thao tác | Tên tham số | Giá trị | Mô tả), không
 * còn cột Trạng thái / nút Duyệt; tạo/sửa hiệu lực ngay, xoá là xoá thật.
 *
 * Ghi tham số dùng optimistic lock: luôn gửi `version_id` của bản ghi **vừa đọc**.
 * Server trả 400 nếu thiếu, 409 nếu lệch ⇒ nếu có người khác sửa giữa lúc, màn báo
 * xung đột thay vì âm thầm ghi đè.
 */
export default function SystemParamsPage() {
  const [rows, setRows] = useState<SystemParameter[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);
  const [filters, setFilters] = useState({ key: '', value: '', desc: '' });

  const [form, setForm] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<string | null>(null);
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
        setFormErr('Mã tham số chỉ gồm chữ, số, gạch dưới/gạch ngang (1–64 ký tự).');
        return;
      }
      if (rows.some((r) => r.param_key === key)) {
        setFormErr('Mã tham số đã tồn tại');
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
        setFormErr(errText(err));
      } finally {
        setSubmitting(false);
      }
      return;
    }

    const raw = form.value.trim();
    if (raw === '') {
      setFormErr('Giá trị không được để trống.');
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
      setFormErr(errText(err));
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
      setMessage({ text: errText(err), type: 'error' });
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
      setMessage({ text: errText(err), type: 'error' });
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

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Tham số hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Tham Số Hệ Thống</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>
          THAM SỐ HỆ THỐNG (HDSD 2.2.5)
        </h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Khai báo tham số chung dùng cho toàn hệ thống (thuế, kỳ hạn, mặc định…){' '}
          <b style={{ color: '#fcd535' }}>Ghi có khóa lạc quan</b> (gửi kèm version của
          bản ghi vừa đọc); xoá là xoá thật.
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
          <div style={{ fontSize: 14, fontWeight: 600 }}>DANH SÁCH THAM SỐ</div>
          <div style={{ display: 'flex', gap: 8 }}>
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
              onClick={openCreate}
              style={{
                padding: '8px 12px', fontSize: 13, borderRadius: 4, cursor: 'pointer',
                background: '#fcd535', color: '#000000', fontWeight: 600, border: 'none',
              }}
            >
              Tạo tham số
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
              <th style={{ padding: 12, width: 140 }}>Thao tác</th>
              <th style={{ padding: 12 }}>Tên tham số</th>
              <th style={{ padding: 12 }}>Giá trị</th>
              <th style={{ padding: 12 }}>Mô tả</th>
            </tr>
            <tr style={{ borderBottom: '1px solid #2b3139' }}>
              <th style={{ padding: '0 12px 8px' }} />
              {(['key', 'value', 'desc'] as const).map((f) => (
                <th key={f} style={{ padding: '0 12px 8px' }}>
                  <input
                    value={filters[f]}
                    onChange={(e) => setFilters((s) => ({ ...s, [f]: e.target.value }))}
                    placeholder="Tìm…"
                    aria-label={`Tìm theo ${f}`}
                    style={{
                      width: '100%', padding: '4px 8px', fontSize: 12,
                      background: '#0b0e11', color: '#eaecef',
                      border: '1px solid #2b3139', borderRadius: 4,
                    }}
                  />
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={4} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Đang tải dữ liệu từ máy chủ…
                </td>
              </tr>
            )}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={4} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Chưa có tham số nào trong hệ thống.
                </td>
              </tr>
            )}
            {!loading && rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={4} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {!loading &&
              filtered.map((p) => (
                <tr key={p.param_key} style={{ borderBottom: '1px solid #2b3139' }}>
                  <td style={{ padding: 12 }}>
                    <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
                      <button
                        onClick={() => openEdit(p)}
                        aria-label={`Sửa ${p.param_key}`}
                        title="Sửa"
                        style={{
                          padding: '4px 6px', borderRadius: 4, cursor: 'pointer',
                          background: 'transparent', border: '1px solid #2b3139',
                          color: '#eaecef', lineHeight: 0,
                        }}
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
                        style={{
                          padding: '4px 6px', borderRadius: 4, cursor: 'pointer',
                          background: 'transparent', border: '1px solid #2b3139',
                          color: '#f6465d', lineHeight: 0,
                          opacity: deletingKey === p.param_key ? 0.6 : 1,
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
                    {p.param_key}
                  </td>
                  <td style={{ padding: 12, fontFamily: 'monospace' }}>
                    {p.param_value || '—'}
                  </td>
                  <td style={{ padding: 12, fontSize: 12, color: '#848e9c' }}>
                    {p.description || '—'}
                  </td>
                </tr>
              ))}
          </tbody>
        </table>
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
                color: '#fcd535', marginBottom: 16,
                borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
              }}
            >
              <h3 style={{ fontSize: 18, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>
                {form.mode === 'create' ? 'Tạo tham số hệ thống' : 'Sửa tham số hệ thống'}
              </h3>
            </div>

            <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
              <div>
                <label htmlFor="param-key" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Mã tham số {form.mode === 'create' && <span style={{ color: '#f6465d' }}>*</span>}
                </label>
                <input
                  id="param-key"
                  value={form.key}
                  onChange={(e) => setForm({ ...form, key: e.target.value })}
                  disabled={form.mode === 'edit'}
                  autoFocus={form.mode === 'create'}
                  required={form.mode === 'create'}
                  placeholder="VD: TAX_VAT_DEFAULT"
                  style={{
                    ...modalInputStyle,
                    ...(form.mode === 'edit'
                      ? { background: '#181a20', color: '#848e9c', cursor: 'not-allowed' }
                      : {}),
                  }}
                />
              </div>

              <div>
                <label htmlFor="param-value" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Giá trị tham số
                </label>
                <input
                  id="param-value"
                  value={form.value}
                  onChange={(e) => setForm({ ...form, value: e.target.value })}
                  autoFocus={form.mode === 'edit'}
                  style={modalInputStyle}
                />
              </div>

              <div>
                <label htmlFor="param-desc" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Mô tả
                </label>
                <textarea
                  id="param-desc"
                  value={form.desc}
                  onChange={(e) => setForm({ ...form, desc: e.target.value })}
                  rows={3}
                  style={{ ...modalInputStyle, resize: 'vertical' }}
                />
              </div>

              {form.mode === 'edit' && (
                <div style={{ fontSize: 11, color: '#5e6673' }}>
                  Lưu thay đổi sẽ áp dụng ngay giá trị mới.
                </div>
              )}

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
                    padding: '8px 20px', background: '#fcd535', color: '#000000',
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
