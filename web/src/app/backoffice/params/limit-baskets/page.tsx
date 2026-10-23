'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listLimitBaskets,
  saveLimitBasket,
  deleteLimitBasket,
  exportLimitBasketsCsv,
  nextLimitBasketCode,
  listPendingApprovals,
  approveTransaction,
  rejectTransaction,
  errText,
  UsersApiError,
  type PositionLimitBasket,
  type ApprovalTransaction,
} from '@/lib/paramsApi';
import { useBackoffice } from '../../context';
import ItemsTab from './items-tab';

/**
 * 09-42 — màn `/backoffice/params/limit-baskets`, 2 tab:
 *   1. "Rổ hạn mức"  (tab này) — CRUD rổ + nút "Kết xuất" + nút @ sinh mã.
 *   2. "Hợp đồng hạn mức"  (`items-tab.tsx`) — CRUD dòng hạn mức trong rổ.
 *
 * Bộ khung **house FDS v2.0** (copy 09-38/09-39/09-41): `.bo-page` · `.bo-header-row.bordered`
 * · `.bo-crumb` · `.bo-title` · `.bo-banner(.is-ok/.is-err/.is-warn)` · `.bo-h2` ·
 * `.bo-table-wrap` + `.bo-table` (ô lọc dưới header) · `.bo-btn(.is-primary/.is-ghost/
 * .is-sm/.is-lg/.down)` · `.bo-field(.is-search)` · `.bo-label` · `.bo-grid4` ·
 * `.modal-overlay` + `.modal-card` · `.bo-empty` · `.bo-code-primary` · `.num`/`.muted`/
 * `.strong` · `.span-all`. **0 hex / 0 rgba** (guard `web_style_guard_test.go`).
 *
 * Ngày: server trả RFC3339 ⇒ `dateOnly()` cắt 10 ký tự đầu (YYYY-MM-DD) cho ô
 * nhập, `toDDMMYYYY()` cho hiển thị (đúng định dạng đặc tả DD/MM/YYYY).
 * Số: hạn mức gửi **chuỗi** (số nguyên), không `Number()` cho tiền (Rule #1).
 */

/** 3 tính chất rổ (đặc tả). */
const NATURES = [
  { value: 'SYSTEM', label: 'Hệ thống' },
  { value: 'COMPLIANCE', label: 'Tuân thủ' },
  { value: 'NORMAL', label: 'Sản phẩm' },
] as const;

/** 2 trạng thái rổ (đặc tả). */
const STATUSES = [
  { value: 'ACTIVE', label: 'Hoạt động' },
  { value: 'EXPIRED', label: 'Hết hiệu lực' },
] as const;

// 09-46: bỏ `APPROVALS`/`APPROVAL_LABEL` — không còn cột "Trạng thái duyệt"
// (không có đường duyệt ⇒ mọi dòng mới đều ACTIVE theo mặc định DB).

const NATURE_LABEL: Record<string, string> = Object.fromEntries(
  NATURES.map((n) => [n.value, n.label]),
);

const STATUS_LABEL: Record<string, string> = Object.fromEntries(
  STATUSES.map((s) => [s.value, s.label]),
);

/** Ngày từ server (RFC3339) → `YYYY-MM-DD` cho ô nhập. */
function dateOnly(v?: string | null): string {
  return v ? v.slice(0, 10) : '';
}

/** Ngày `YYYY-MM-DD` → `DD/MM/YYYY` để hiển thị. */
function toDDMMYYYY(v?: string | null): string {
  const d = dateOnly(v);
  if (!d) return '';
  const [y, m, day] = d.split('-');
  return `${day}/${m}/${y}`;
}

/** Ngày hôm nay dạng `YYYY-MM-DD` (múi giờ máy client). */
function todayISO(): string {
  const d = new Date();
  const p = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

/** Ngày hết hạn mặc định = ngày hiệu lực + 100 năm (đặc tả). */
function expiryPlus100y(effective: string): string {
  const d = new Date(effective + 'T00:00:00');
  if (Number.isNaN(d.getTime())) return '';
  d.setFullYear(d.getFullYear() + 100);
  const p = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

type Message = { text: string; type: 'success' | 'error' | 'warn' };

type Form = {
  mode: 'create' | 'edit';
  id: string;
  basketCode: string;
  basketName: string;
  description: string;
  nature: string;
  effectiveDate: string;
  expiryDate: string;
  status: string;
  versionId?: string;
};

export default function LimitBasketsPage() {
  const { currentUserId, currentRole } = useBackoffice();
  const canAct = currentRole !== 'ROLE_MAKER';

  const [tab, setTab] = useState<'baskets' | 'items'>('baskets');
  const [rows, setRows] = useState<PositionLimitBasket[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<Message | null>(null);
  const [filters, setFilters] = useState({
    code: '',
    name: '',
    nature: '',
    effective: '',
    expiry: '',
    status: '',
  });
  const [form, setForm] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<{ text: string; kind: 'error' | 'warn' } | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [exporting, setExporting] = useState(false);

  // 09-51: GD chờ duyệt cho limit baskets — map entity_id → tx
  const [pendingTx, setPendingTx] = useState<Map<string, ApprovalTransaction>>(new Map());
  const [actingId, setActingId] = useState<string | null>(null);
  const [rejecting, setRejecting] = useState<ApprovalTransaction | null>(null);
  const [rejectReason, setRejectReason] = useState('');
  const [rejectErr, setRejectErr] = useState<string | null>(null);
  const [submittingReject, setSubmittingReject] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [basketRows, txList] = await Promise.all([
        listLimitBaskets(currentUserId || undefined),
        listPendingApprovals(currentUserId || undefined),
      ]);
      const map = new Map<string, ApprovalTransaction>();
      for (const tx of txList) {
        if (tx.entity_type === 'LIMIT_BASKET') {
          map.set(tx.entity_id, tx);
          if (!basketRows.some((r) => r.id === tx.entity_id || r.basket_code === tx.entity_id)) {
            let parsed: Record<string, unknown> = {};
            try {
              parsed = JSON.parse(tx.new_data || '{}') as Record<string, unknown>;
            } catch {
              // ignore
            }
            basketRows.unshift({
              id: tx.entity_id,
              basket_code: tx.entity_id,
              basket_name: String(parsed.basket_name || ''),
              description: String(parsed.description || ''),
              nature: String(parsed.nature || 'NORMAL'),
              status: String(parsed.status || 'ACTIVE'),
              approval_status: 'PENDING',
              effective_date: parsed.effective_date ? String(parsed.effective_date) : undefined,
              expiry_date: parsed.expiry_date ? String(parsed.expiry_date) : undefined,
              maker_id: tx.maker_id || '',
              checker_id: '',
              version_id: '0',
            });
          }
        }
      }
      setPendingTx(map);
      setRows(basketRows);
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setLoading(false);
    }
  }, [currentUserId]);

  useEffect(() => {
    void load();
  }, [load]);

  /** FDS §10.3 — 409 ở cấp trang ⇒ màu cảnh báo (vàng), tự ẩn sau 3s. */
  useEffect(() => {
    if (message?.type !== 'warn') return;
    const t = setTimeout(() => setMessage(null), 3000);
    return () => clearTimeout(t);
  }, [message]);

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

  const openCreate = () => {
    setFormErr(null);
    const today = todayISO();
    setForm({
      mode: 'create',
      id: '',
      basketCode: '',
      basketName: '',
      description: '',
      nature: 'NORMAL',
      effectiveDate: today,
      expiryDate: expiryPlus100y(today),
      status: 'ACTIVE',
    });
  };

  const openEdit = (b: PositionLimitBasket) => {
    setFormErr(null);
    setForm({
      mode: 'edit',
      id: b.id,
      basketCode: b.basket_code,
      basketName: b.basket_name ?? '',
      description: b.description ?? '',
      nature: b.nature || 'NORMAL',
      effectiveDate: dateOnly(b.effective_date),
      expiryDate: dateOnly(b.expiry_date),
      status: b.status || 'ACTIVE',
      versionId: b.version_id,
    });
  };

  /** Nút "Xem" — mở modal read-only (không sửa được). */
  /** Nút @ — sinh mã rổ 4 chữ số **không trùng** (server đảm bảo). */
  const generateCode = async () => {
    try {
      const code = await nextLimitBasketCode(undefined);
      setForm((f) => (f ? { ...f, basketCode: code, id: code } : f));
    } catch (err) {
      setFormErr({ text: errText(err), kind: 'error' });
    }
  };

  /** Validate client — báo sớm; **server vẫn là thẩm quyền** (validate đủ luật). */
  const validateForm = (f: Form): string | null => {
    if (!/^[0-9]{4}$/.test(f.basketCode.trim())) {
      return 'Mã rổ phải gồm 4 chữ số — bấm nút @ để sinh mã.';
    }
    if (!f.basketName.trim()) return 'Tên rổ là bắt buộc.';
    if (f.basketName.trim().length > 255) return 'Tên rổ tối đa 255 ký tự.';
    if (f.description.length > 500) return 'Diễn giải tên rổ chứng khoán tối đa 500 ký tự.';
    if (!f.effectiveDate) return 'Ngày hiệu lực là bắt buộc.';
    if (f.expiryDate) {
      if (f.expiryDate <= f.effectiveDate) return 'Ngày hết hạn phải sau ngày hiệu lực.';
      if (f.expiryDate < todayISO()) return 'Ngày hết hạn không được nhỏ hơn ngày hôm nay.';
    }
    return null;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form) return;
    const err = validateForm(form);
    if (err) {
      setFormErr({ text: err, kind: 'error' });
      return;
    }
    setSubmitting(true);
    setFormErr(null);
    try {
      const code = form.basketCode.trim();
      const payload = {
        basket_code: code,
        basket_name: form.basketName.trim(),
        description: form.description.trim(),
        nature: form.nature,
        effective_date: form.effectiveDate,
        expiry_date: form.expiryDate,
        status: form.status,
        // 09-46: bỏ `approval_status` khỏi body — server không còn nhận field
        // này (cột DB giữ nguyên, mặc định ACTIVE cho dòng mới).
      };
      if (form.mode === 'create') {
        await saveLimitBasket(code, payload, currentUserId || undefined);
        setForm(null);
        setMessage({ text: `Đã gửi yêu cầu tạo rổ hạn mức ${code} (chờ duyệt).`, type: 'success' });
      } else {
        await saveLimitBasket(form.id, { ...payload, version_id: form.versionId! }, currentUserId || undefined);
        setForm(null);
        setMessage({ text: `Đã gửi yêu cầu cập nhật rổ hạn mức ${code} (chờ duyệt).`, type: 'success' });
      }
      await load();
    } catch (err2) {
      if (err2 instanceof UsersApiError && err2.httpStatus === 409) {
        // FDS §10.3: 409 ở modal là trạng thái CHẶN ⇒ banner vàng, modal giữ mở.
        setFormErr({ text: err2.message || 'Dữ liệu đã thay đổi, đang tải lại...', kind: 'warn' });
        void load();
        return;
      }
      setFormErr({ text: errText(err2), kind: 'error' });
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (b: PositionLimitBasket) => {
    if (!window.confirm(`Xoá rổ hạn mức "${b.basket_code}"?`)) return;
    setDeletingId(b.id);
    setMessage(null);
    try {
      await deleteLimitBasket(b.id, b.version_id, currentUserId || undefined);
      setMessage({ text: `Đã gửi yêu cầu xoá rổ hạn mức ${b.basket_code} (chờ duyệt).`, type: 'success' });
      await load();
    } catch (err) {
      reportError(err);
    } finally {
      setDeletingId(null);
    }
  };

  const handleApprove = async (tx: ApprovalTransaction) => {
    if (!window.confirm(`Duyệt GD ${tx.trans_code} cho rổ hạn mức "${tx.entity_id}"?`)) return;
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
      setRejecting(null);
      setMessage({ text: `Đã từ chối GD ${rejecting.trans_code} (${rejecting.entity_id}).`, type: 'success' });
      await load();
    } catch (err) {
      setRejectErr(errText(err));
    } finally {
      setSubmittingReject(false);
    }
  };

  const statusText = (id: string) => {
    const tx = pendingTx.get(id);
    if (!tx) return null;
    if (tx.trans_code === '9997') return 'Chờ duyệt (Xoá)';
    if (tx.trans_code === '9998') return 'Chờ duyệt (Sửa)';
    return 'Chờ duyệt (Thêm mới)';
  };

  const handleExport = async () => {
    setExporting(true);
    setMessage(null);
    try {
      const blob = await exportLimitBasketsCsv();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'ro-han-muc.csv';
      a.click();
      URL.revokeObjectURL(url);
      setMessage({ text: 'Đã kết xuất danh sách rổ hạn mức.', type: 'success' });
    } catch (err) {
      reportError(err);
    } finally {
      setExporting(false);
    }
  };

  const needle = (s: string | null | undefined) => (s ?? '').trim().toLowerCase();
  const filtered = rows.filter(
    (b) =>
      needle(b.basket_code).includes(needle(filters.code)) &&
      needle(b.basket_name).includes(needle(filters.name)) &&
      (NATURE_LABEL[b.nature] ?? b.nature).toLowerCase().includes(needle(filters.nature)) &&
      toDDMMYYYY(b.effective_date).includes(needle(filters.effective)) &&
      toDDMMYYYY(b.expiry_date).includes(needle(filters.expiry)) &&
      (statusText(b.id) || statusText(b.basket_code) || (STATUS_LABEL[b.status] ?? b.status)).toLowerCase().includes(needle(filters.status)),
  );

  const filterCell = (field: keyof typeof filters, label: string) => (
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
            <span className="bo-sub-sm">Rổ Hạn Mức</span>
          </div>
          <h1 className="bo-title">RỔ HẠN MỨC (HDSD 2.2.10)</h1>
          <p className="bo-sub-sm">
            Danh mục rổ hạn mức vị thế và các mã hạn mức thuộc rổ.
            <span className="bo-cur"> Mã rổ do hệ thống sinh</span>, có khóa lạc quan khi lưu.
          </p>
        </div>
      </div>

      <div className="bo-tabs">
        <button
          type="button"
          onClick={() => setTab('baskets')}
          className={tab === 'baskets' ? 'bo-tab active' : 'bo-tab'}
        >
          Rổ hạn mức
        </button>
        <button
          type="button"
          onClick={() => setTab('items')}
          className={tab === 'items' ? 'bo-tab active' : 'bo-tab'}
        >
          Hợp đồng hạn mức
        </button>
      </div>

      {message && (
        <div role="alert" className={bannerClass}>
          {message.text}
        </div>
      )}

      {tab === 'items' ? (
        <ItemsTab baskets={rows} onChanged={load} />
      ) : (
        <>
          <div className="bo-header-row">
            <div className="bo-h2">BẢNG RỔ HẠN MỨC</div>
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
                  <th>Mã rổ</th>
                  <th>Tên rổ</th>
                  <th>Tính chất rổ</th>
                  <th>Ngày hiệu lực</th>
                  <th>Ngày hết hạn</th>
                  <th>Trạng thái</th>
                </tr>
                <tr>
                  <th style={{ padding: '0 16px 8px' }} />
                  {filterCell('code', 'mã rổ')}
                  {filterCell('name', 'tên rổ')}
                  {filterCell('nature', 'tính chất rổ')}
                  {filterCell('effective', 'ngày hiệu lực')}
                  {filterCell('expiry', 'ngày hết hạn')}
                  {filterCell('status', 'trạng thái')}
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
                      Chưa khai báo rổ hạn mức nào.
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
                  filtered.map((b) => {
                    const tx = pendingTx.get(b.id) || pendingTx.get(b.basket_code);
                    const pendingLabel = statusText(b.id) || statusText(b.basket_code);
                    return (
                      <tr key={b.id}>
                        <td>
                          <div className="bo-row">
                            <button
                              onClick={() => openEdit(b)}
                              disabled={!!tx}
                              aria-label={`Sửa ${b.basket_code}`}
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
                              onClick={() => void handleDelete(b)}
                              disabled={!!tx || deletingId === b.id}
                              aria-label={`Xoá ${b.basket_code}`}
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
                        <td className="bo-code-primary">{b.basket_code}</td>
                        <td className="strong">{b.basket_name || '—'}</td>
                        <td className="muted">{(NATURE_LABEL[b.nature] ?? b.nature) || '—'}</td>
                        <td className="num">{toDDMMYYYY(b.effective_date) || '—'}</td>
                        <td className="num">{toDDMMYYYY(b.expiry_date) || '—'}</td>
                        <td>
                          {pendingLabel ? (
                            <span className="bo-pill is-warn">{pendingLabel}</span>
                          ) : (
                            <span className="bo-pill is-ok">{(STATUS_LABEL[b.status] ?? b.status) || '—'}</span>
                          )}
                        </td>
                      </tr>
                    );
                  })}
              </tbody>
            </table>
          </div>

          {!loading && rows.length > 0 && (
            <div className="bo-right bo-sub-sm">Tổng: {filtered.length} rổ</div>
          )}
        </>
      )}

      {form && (
        <div className="modal-overlay">
          {/* 8 field lưới 4 cột: `.modal-card` mặc định 28rem ⇒ chỉ 2 cột ⇒
              mở rộng (layout, không phải màu) + cuộn nội bộ cho form cao. */}
          <div className="modal-card" style={{ maxWidth: '960px', maxHeight: '88vh', overflowY: 'auto' }}>
            <h3 className="bo-h4">
              {form.mode === 'create' ? 'Thêm mới rổ hạn mức' : 'Sửa rổ hạn mức'}
            </h3>

            <form onSubmit={handleSubmit} className="bo-stack-sm">
              <div className="bo-grid4">
                <div>
                  <label htmlFor="lb-code" className="bo-label">
                    Mã rổ (*)
                  </label>
                  <div className="bo-row">
                    <input
                      id="lb-code"
                      className="bo-field"
                      value={form.basketCode}
                      onChange={(e) => setForm({ ...form, basketCode: e.target.value })}
                      readOnly
                      required
                      maxLength={4}
                      placeholder="Bấm @ để sinh mã"
                    />
                    <button
                      type="button"
                      onClick={() => void generateCode()}
                      className="bo-btn is-ghost"
                      title="Sinh mã rổ không trùng"
                      aria-label="Sinh mã rổ"
                    >
                      @
                    </button>
                  </div>
                </div>
                <div>
                  <label htmlFor="lb-name" className="bo-label">
                    Tên rổ (*)
                  </label>
                  <input
                    id="lb-name"
                    className="bo-field"
                    value={form.basketName}
                    onChange={(e) => setForm({ ...form, basketName: e.target.value })}
                    required
                    maxLength={255}
                    placeholder="VD: Rổ hạn mức vị thế theo hàng hóa"
                  />
                </div>
                <div>
                  <label htmlFor="lb-nature" className="bo-label">
                    Tính chất rổ (*)
                  </label>
                  <select
                    id="lb-nature"
                    className="bo-field"
                    value={form.nature}
                    onChange={(e) => setForm({ ...form, nature: e.target.value })}
                    required
                  >
                    {NATURES.map((n) => (
                      <option key={n.value} value={n.value}>
                        {n.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="lb-status" className="bo-label">
                    Trạng thái (*)
                  </label>
                  <select
                    id="lb-status"
                    className="bo-field"
                    value={form.status}
                    onChange={(e) => setForm({ ...form, status: e.target.value })}
                    required
                  >
                    {STATUSES.map((s) => (
                      <option key={s.value} value={s.value}>
                        {s.label}
                      </option>
                    ))}
                  </select>
                </div>

                <div className="span-all">
                  <label htmlFor="lb-desc" className="bo-label">
                    Diễn giải tên rổ chứng khoán
                  </label>
                  <textarea
                    id="lb-desc"
                    className="bo-field"
                    value={form.description}
                    onChange={(e) => setForm({ ...form, description: e.target.value })}
                    rows={2}
                    maxLength={500}
                    placeholder="VD: Rổ áp dụng cho khách hàng cá nhân nội địa"
                    style={{ resize: 'vertical' }}
                  />
                </div>

                <div>
                  <label htmlFor="lb-eff" className="bo-label">
                    Ngày hiệu lực (*)
                  </label>
                  <input
                    id="lb-eff"
                    type="date"
                    className="bo-field"
                    value={form.effectiveDate}
                    onChange={(e) => {
                      const effectiveDate = e.target.value;
                      setForm({
                        ...form,
                        effectiveDate,
                        expiryDate:
                          form.mode === 'create' ? expiryPlus100y(effectiveDate) : form.expiryDate,
                      });
                    }}
                    required
                  />
                </div>
                <div>
                  <label htmlFor="lb-exp" className="bo-label">
                    Ngày hết hạn (*)
                  </label>
                  <input
                    id="lb-exp"
                    type="date"
                    className="bo-field"
                    value={form.expiryDate}
                    onChange={(e) => setForm({ ...form, expiryDate: e.target.value })}
                    required
                  />
                </div>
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
          <div className="modal-card" style={{ maxWidth: '480px' }}>
            <h3 className="bo-h4">
              Từ chối GD {rejecting.trans_code} — {rejecting.entity_id}
            </h3>
            <p className="bo-sub-sm">
              Vui lòng nhập lý do từ chối yêu cầu để người tạo (Maker) nắm thông tin.
            </p>

            <form onSubmit={submitReject} className="bo-stack-sm">
              <div>
                <label htmlFor="lb-reject-reason" className="bo-label">
                  Lý do từ chối (*)
                </label>
                <textarea
                  id="lb-reject-reason"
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
