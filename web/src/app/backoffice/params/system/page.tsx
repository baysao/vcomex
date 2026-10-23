'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  getSystemParam,
  listSystemParams,
  saveSystemParam,
  createSystemParam,
  deleteSystemParam,
  exportSystemParamsCsv,
  listPendingApprovals,
  approveTransaction,
  rejectTransaction,
  errText,
  UsersApiError,
  type SystemParameter,
  type ApprovalTransaction,
} from '@/lib/paramsApi';
import { useBackoffice } from '../../context';

/**
 * 09-25 Task 4 — màn Tham số hệ thống đọc `system_parameters` trên PostgreSQL.
 * 09-31 — dựng lại theo hình: ô tìm kiếm dưới mỗi header (lọc tại client), sửa
 * qua bút chì, kết xuất CSV.
 * 09-37 — **chuẩn hoá style theo FDS v2.0**: bỏ hết inline style/hex ⇒ dùng
 * class house `.bo-*` + token của `web/src/app/globals.css` (spec:
 * `docs/fcom-design-system-guidelines.md`; xem `LRN-2026-0024`).
 * 09-50 — **Quy trình Duyệt inline (Maker-Checker SoD)**: Maker tạo/sửa/xoá gửi GD
 * 9999/9998/9997 chờ duyệt; Checker thấy nút Duyệt / Từ chối inline trên từng dòng.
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
  const { currentUserId, currentRole } = useBackoffice();
  const canAct = currentRole !== 'ROLE_MAKER';

  const [rows, setRows] = useState<SystemParameter[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<Message | null>(null);
  const [filters, setFilters] = useState({ key: '', value: '', desc: '', status: '' });

  const [form, setForm] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<{ text: string; kind: 'error' | 'warn' } | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [deletingKey, setDeletingKey] = useState<string | null>(null);
  const [exporting, setExporting] = useState(false);

  // 09-50: GD chờ duyệt cho system params — map entity_id → tx (để hiện badge + nút inline)
  const [pendingTx, setPendingTx] = useState<Map<string, ApprovalTransaction>>(new Map());
  const [actingId, setActingId] = useState<string | null>(null);
  const [rejecting, setRejecting] = useState<ApprovalTransaction | null>(null);
  const [rejectReason, setRejectReason] = useState('');
  const [rejectErr, setRejectErr] = useState<string | null>(null);
  const [submittingReject, setSubmittingReject] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [sysRows, txList] = await Promise.all([
        listSystemParams(currentUserId || undefined),
        listPendingApprovals(currentUserId || undefined),
      ]);
      const map = new Map<string, ApprovalTransaction>();
      for (const tx of txList) {
        if (tx.entity_type === 'SYSTEM_PARAM') {
          map.set(tx.entity_id, tx);
          if (!sysRows.some((r) => r.param_key === tx.entity_id)) {
            let parsed: Record<string, unknown> = {};
            try {
              parsed = JSON.parse(tx.new_data || '{}') as Record<string, unknown>;
            } catch {
              // ignore json parse error
            }
            sysRows.unshift({
              param_key: tx.entity_id,
              param_value: String(parsed.param_value || ''),
              description: String(parsed.description || ''),
              data_type: 'STRING',
              category: 'SYSTEM',
              maker_id: tx.maker_id,
              checker_id: '',
              updated_at: tx.created_at,
              version_id: '0',
            });
          }
        }
      }
      setPendingTx(map);
      setRows(sysRows);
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
        setMessage({ text: `Đã gửi yêu cầu tạo tham số ${key} (chờ duyệt).`, type: 'success' });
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
      setMessage({ text: `Đã gửi yêu cầu cập nhật ${key} (chờ duyệt).`, type: 'success' });
      await load();
    } catch (err) {
      if (err instanceof UsersApiError && err.httpStatus === 409) {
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
      setMessage({ text: `Đã gửi yêu cầu xoá tham số ${p.param_key} (chờ duyệt).`, type: 'success' });
      await load();
    } catch (err) {
      reportError(err);
    } finally {
      setDeletingKey(null);
    }
  };

  const handleApprove = async (tx: ApprovalTransaction) => {
    if (!window.confirm(`Duyệt GD ${tx.trans_code} cho tham số "${tx.entity_id}"?`)) return;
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

  const statusText = (key: string) => {
    const tx = pendingTx.get(key);
    if (!tx) return 'Hoạt động';
    if (tx.trans_code === '9997') return 'Chờ duyệt (Xoá)';
    if (tx.trans_code === '9998') return 'Chờ duyệt (Sửa)';
    return 'Chờ duyệt (Thêm mới)';
  };

  const needle = (s: string) => s.trim().toLowerCase();
  const filtered = rows.filter(
    (p) =>
      p.param_key.toLowerCase().includes(needle(filters.key)) &&
      (p.param_value || '').toLowerCase().includes(needle(filters.value)) &&
      (p.description || '').toLowerCase().includes(needle(filters.desc)) &&
      statusText(p.param_key).toLowerCase().includes(needle(filters.status)),
  );

  const filterCell = (field: 'key' | 'value' | 'desc' | 'status', label: string) => (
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
              <th style={{ width: 180 }}>Thao tác</th>
              <th>Tên tham số</th>
              <th>Giá trị</th>
              <th>Mô tả</th>
              <th>Trạng thái</th>
            </tr>
            <tr>
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('key', 'tên tham số')}
              {filterCell('value', 'giá trị')}
              {filterCell('desc', 'mô tả')}
              {filterCell('status', 'trạng thái')}
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={5} className="bo-empty">
                  Đang tải dữ liệu từ máy chủ...
                </td>
              </tr>
            )}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={5} className="bo-empty">
                  Chưa có tham số nào trong hệ thống.
                </td>
              </tr>
            )}
            {!loading && rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={5} className="bo-empty">
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {!loading &&
              filtered.map((p) => {
                const tx = pendingTx.get(p.param_key);
                return (
                  <tr key={p.param_key}>
                    <td>
                      <div className="bo-row">
                        <button
                          onClick={() => openEdit(p)}
                          disabled={!!tx}
                          aria-label={`Sửa ${p.param_key}`}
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
                          onClick={() => void handleDelete(p)}
                          disabled={!!tx || deletingKey === p.param_key}
                          aria-label={`Xoá ${p.param_key}`}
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
                    <td className="bo-code-primary">{p.param_key}</td>
                    <td className="tabular-nums">{p.param_value || '—'}</td>
                    <td className="muted">{p.description || '—'}</td>
                    <td>
                      {tx ? (
                        <span className="bo-pill is-warn">{statusText(p.param_key)}</span>
                      ) : (
                        <span className="bo-pill is-ok">Hoạt động</span>
                      )}
                    </td>
                  </tr>
                );
              })}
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
                <div className="bo-micro">Lưu thay đổi sẽ gửi yêu cầu duyệt tới Checker.</div>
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
