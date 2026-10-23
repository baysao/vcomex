'use client';

/**
 * 09-48 — màn `/backoffice/params/account-types`, 1 tab duy nhất (bỏ "Chờ duyệt"):
 *   listing theo Image 1 + CRUD qua luồng submit (PUT/DELETE chỉ tạo GD 9999/9998/9997
 *   chờ duyệt, KHÔNG ghi bảng).
 *
 * Duyệt/Từ chối diễn ra INLINE trên cột Thao tác cho CHECKER/ADMIN khi dòng có GD
 * PENDING (badge vàng trên cột Trạng thái). Maker chỉ thấy Sửa/Xoá.
 *
 * Bộ khung **house FDS v2.0** (copy 09-41 margin-baskets): `.bo-page` ·
 * `.bo-header-row.bordered` · `.bo-crumb` · `.bo-title` · `.bo-banner` ·
 * `.bo-h2` · `.bo-table-wrap` + `.bo-table` (ô lọc dưới header) ·
 * `.bo-btn(.is-primary/.is-ghost/.is-sm)` · `.bo-field` · `.bo-label` · `.bo-grid4` ·
 * `.modal-overlay` + `.modal-card` · `.bo-empty` · `.bo-code-primary` · `.num`/`.muted`/
 * `.strong`. 0 hex, 0 inline-style màu (guard `web_style_guard_test.go`).
 *
 * Ba ngưỡng ký quỹ là **chuỗi decimal nguyên 0–100** (Rule #1): ô nhập
 * `type="text"` — không `type="number"` (ép qua `parseFloat`, đúng thứ Rule #1
 * cấm). Thứ tự `duy trì ≥ call ≥ force` kiểm ở biên, server kiểm lại (D6).
 */

import React, { useCallback, useEffect, useState } from 'react';
import { useBackoffice } from '../../context';
import {
  listAccountTypes,
  saveAccountType,
  deleteAccountType,
  nextAccountTypeCode,
  approveTransaction,
  rejectTransaction,
  listPendingApprovals,
  errText,
  UsersApiError,
  type AccountTypeConfig,
  type ApprovalTransaction,
} from '@/lib/paramsApi';

// ── Option maps (D4/D5 — value khớp enum server; label theo spec user) ────────
const CATEGORY_OPTIONS = [
  { value: 'MARGIN_M', label: 'Ký quỹ (M)' },
  { value: 'TRADING_T', label: 'Giao dịch (T)' },
] as const;
const NATURE_OPTIONS = [
  { value: 'COMPLIANCE', label: 'Tuân thủ (C)' },
  { value: 'SYSTEM', label: 'Hệ thống (S)' },
  { value: 'NORMAL', label: 'Sản phẩm (N)' },
] as const;
const NATURE_BY_CATEGORY: Record<string, readonly { value: string; label: string }[]> = {
  MARGIN_M: NATURE_OPTIONS.filter((o) => o.value === 'COMPLIANCE'),
  TRADING_T: NATURE_OPTIONS.filter((o) => o.value !== 'COMPLIANCE'),
};
const SUBTYPE_OPTIONS = [
  { value: 'STANDARD', label: 'Sàn tiêu chuẩn (CBOT, CME..)' },
  { value: 'LME', label: 'LME' },
  { value: 'SPREAD', label: 'Spread' },
  { value: 'NANO', label: 'Nano-sized' },
] as const;
const STATUS_OPTIONS = [
  { value: 'ACTIVE', label: 'Hoạt động' },
  { value: 'INACTIVE', label: 'Không hoạt động' },
] as const;

const allNatures = NATURE_OPTIONS;
const labelOf = (opts: readonly { value: string; label: string }[], v: string) =>
  opts.find((o) => o.value === v)?.label ?? v;

type Message = { text: string; type: 'success' | 'error' | 'warn' };

type Form = {
  mode: 'create' | 'edit';
  code: string;
  name: string;
  category: string;
  nature: string;
  marginBasket: string;
  limitBasket: string;
  maint: string;
  call: string;
  force: string;
  subtype: string;
  status: string;
  versionId?: number;
};

const emptyForm = (): Form => ({
  mode: 'create',
  code: '',
  name: '',
  category: 'MARGIN_M',
  nature: 'COMPLIANCE',
  marginBasket: '',
  limitBasket: '',
  maint: '80',
  call: '70',
  force: '50',
  subtype: 'STANDARD',
  status: 'ACTIVE',
});

const TRANS_LABEL: Record<string, string> = {
  '9999': 'Thêm mới',
  '9998': 'Sửa',
  '9997': 'Xoá',
};

function summarize(tx: ApprovalTransaction): string {
  if (!tx.new_data) return '—';
  try {
    const o = JSON.parse(tx.new_data) as Record<string, unknown>;
    const name = typeof o.account_type_name === 'string' ? o.account_type_name : '';
    const maint = typeof o.maintenance_margin_pct === 'string' ? o.maintenance_margin_pct : '';
    return name ? `${name}${maint ? ` · duy trì ${maint}%` : ''}` : tx.entity_id;
  } catch {
    return tx.entity_id;
  }
}

export default function AccountTypesPage() {
  const { currentUserId, currentRole } = useBackoffice();
  const canAct = currentRole !== 'ROLE_MAKER';

  const [rows, setRows] = useState<AccountTypeConfig[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<Message | null>(null);
  const [filters, setFilters] = useState({
    code: '',
    name: '',
    category: '',
    nature: '',
    marginBasket: '',
    limitBasket: '',
    maint: '',
    call: '',
    force: '',
    subtype: '',
    status: '',
  });
  const [form, setForm] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<{ text: string; kind: 'error' | 'warn' } | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [deletingCode, setDeletingCode] = useState<string | null>(null);

  // 09-48: GD chờ duyệt cho account-types — map entity_id → tx (để hiện badge + nút inline)
  const [pendingTx, setPendingTx] = useState<Map<string, ApprovalTransaction>>(new Map());
  const [actingId, setActingId] = useState<string | null>(null);
  const [rejecting, setRejecting] = useState<ApprovalTransaction | null>(null);
  const [rejectReason, setRejectReason] = useState('');
  const [formErr2, setFormErr2] = useState<string | null>(null);
  const [submittingReject, setSubmittingReject] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      setRows(await listAccountTypes(currentUserId || undefined));
      const txList = await listPendingApprovals(currentUserId || undefined);
      const map = new Map<string, ApprovalTransaction>();
      for (const tx of txList) {
        if (tx.entity_type === 'ACCOUNT_TYPE') map.set(tx.entity_id, tx);
      }
      setPendingTx(map);
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setLoading(false);
    }
  }, [currentUserId]);

  useEffect(() => {
    void load();
  }, [load]);

  /** FDS §10.3 — 409 ở cấp trang ⇒ vàng, tự ẩn 3s. */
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
    setForm(emptyForm());
  };

  const openEdit = (t: AccountTypeConfig) => {
    setFormErr(null);
    setForm({
      mode: 'edit',
      code: t.account_type_code,
      name: t.account_type_name,
      category: t.account_category,
      nature: t.nature,
      marginBasket: t.margin_basket_id ?? '',
      limitBasket: t.limit_basket_id ?? '',
      maint: t.maintenance_margin_pct,
      call: t.call_margin_pct,
      force: t.force_close_pct,
      subtype: t.applicable_subtype,
      status: t.status,
      versionId: t.version_id,
    });
  };

  const changeCategory = (category: string) => {
    setForm((f) => {
      if (!f) return f;
      const valid = NATURE_BY_CATEGORY[category] ?? [];
      const nature = valid.some((o) => o.value === f.nature) ? f.nature : (valid[0]?.value ?? '');
      return { ...f, category, nature };
    });
  };

  const generateCode = async () => {
    try {
      const code = await nextAccountTypeCode(currentUserId || undefined);
      setForm((f) => (f ? { ...f, code } : f));
    } catch (err) {
      setFormErr({ text: errText(err), kind: 'error' });
    }
  };

  const isIntPct = (v: string) => /^\d{1,3}$/.test(v.trim()) && parseInt(v.trim(), 10) <= 100;

  const validateForm = (f: Form): string | null => {
    if (!f.code.trim()) return 'Mã loại hình là bắt buộc (bấm @ để sinh).';
    if (f.mode === 'create' && !/^[A-Za-z0-9_]{1,64}$/.test(f.code.trim())) {
      return 'Mã loại hình chỉ gồm chữ/ số/ dấu gạch dưới.';
    }
    if (!f.name.trim()) return 'Tên loại hình TK là bắt buộc.';
    for (const [label, v] of [
      ['Duy trì', f.maint],
      ['Call', f.call],
      ['Force Close', f.force],
    ] as const) {
      if (!isIntPct(v)) return `Mức ${label} phải là số NGUYÊN 0–100 (vd: 80).`;
    }
    const m = parseInt(f.maint.trim(), 10);
    const c = parseInt(f.call.trim(), 10);
    const fc = parseInt(f.force.trim(), 10);
    if (m < c) return 'Mức ký quỹ duy trì phải ≥ Call Margin.';
    if (c < fc) return 'Call Margin phải ≥ Force Close.';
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
      const code = form.code.trim();
      const tx = await saveAccountType(
        code,
        {
          account_type_name: form.name.trim(),
          account_category: form.category,
          nature: form.nature,
          margin_basket_id: form.marginBasket.trim(),
          limit_basket_id: form.limitBasket.trim(),
          maintenance_margin_pct: form.maint.trim(),
          call_margin_pct: form.call.trim(),
          force_close_pct: form.force.trim(),
          applicable_subtype: form.subtype,
          status: form.status,
          ...(form.mode === 'edit' ? { version_id: form.versionId } : {}),
        },
        currentUserId || undefined,
      );
      setForm(null);
      setMessage({
        text:
          form.mode === 'create'
            ? `Đã gửi GD ${tx.trans_code} khai báo loại hình ${code} — chờ CHECKER duyệt inline.`
            : `Đã gửi GD ${tx.trans_code} sửa loại hình ${code} — chờ CHECKER duyệt inline.`,
        type: 'success',
      });
      await load();
    } catch (err2) {
      if (err2 instanceof UsersApiError && err2.httpStatus === 409) {
        setFormErr({ text: err2.message || 'Dữ liệu đã thay đổi, đang tải lại...', kind: 'warn' });
        void load();
        return;
      }
      setFormErr({ text: errText(err2), kind: 'error' });
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (t: AccountTypeConfig) => {
    if (!window.confirm(`Gửi yêu cầu XOÁ loại hình "${t.account_type_code}" (GD 9997, chờ duyệt)?`)) return;
    setDeletingCode(t.account_type_code);
    setMessage(null);
    try {
      const tx = await deleteAccountType(t.account_type_code, currentUserId || undefined);
      setMessage({
        text: `Đã gửi GD ${tx.trans_code} xoá loại hình ${t.account_type_code} — chờ CHECKER duyệt inline (duyệt xong chuyển INACTIVE).`,
        type: 'success',
      });
      await load();
    } catch (err) {
      reportError(err);
    } finally {
      setDeletingCode(null);
    }
  };

  const handleApprove = async (tx: ApprovalTransaction) => {
    if (!window.confirm(`Duyệt GD ${tx.trans_code} cho loại hình "${tx.entity_id}"?`)) return;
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
    setFormErr2(null);
    setRejectReason('');
    setRejecting(tx);
  };

  const submitReject = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!rejecting) return;
    if (!rejectReason.trim()) {
      setFormErr2('Lý do từ chối là bắt buộc.');
      return;
    }
    setSubmittingReject(true);
    setFormErr2(null);
    try {
      await rejectTransaction(rejecting.id, rejectReason.trim(), currentUserId || undefined);
      setMessage({ text: `Đã từ chối GD ${rejecting.trans_code} (${rejecting.entity_id}).`, type: 'success' });
      setRejecting(null);
      await load();
    } catch (err) {
      if (err instanceof UsersApiError && err.httpStatus === 409) {
        setFormErr2(err.message || 'Dữ liệu đã thay đổi, đang tải lại...');
        void load();
      } else {
        setFormErr2(errText(err));
      }
    } finally {
      setSubmittingReject(false);
    }
  };

  const handleExport = () => {
    const esc = (v: string) => (/[",\n]/.test(v) ? `"${v.replace(/"/g, '""')}"` : v);
    const head = [
      'MaLoaiHinh',
      'TenLoaiHinhTK',
      'LoaiTaiKhoan',
      'TinhChat',
      'RoHeSoKyQuy',
      'RoHanMuc',
      'KyQuyDuyTri(%)',
      'CallMargin(%)',
      'ForceClose(%)',
      'SuDungChoLoaiTK',
      'TrangThai',
      'TrangThaiDuyet',
    ];
    const body = filtered.map((t) => {
      const tx = pendingTx.get(t.account_type_code);
      const approvalStatus = tx ? (tx.trans_code === '9997' ? 'Cho xoa' : tx.trans_code === '9998' ? 'Cho sua' : 'Cho them') : '—';
      return [
        t.account_type_code,
        t.account_type_name,
        labelOf(CATEGORY_OPTIONS, t.account_category),
        labelOf(allNatures, t.nature),
        t.margin_basket_id || '',
        t.limit_basket_id || '',
        t.maintenance_margin_pct,
        t.call_margin_pct,
        t.force_close_pct,
        labelOf(SUBTYPE_OPTIONS, t.applicable_subtype),
        t.status,
        approvalStatus,
      ]
        .map((v) => esc(String(v)))
        .join(',');
    });
    const csv = [head.join(','), ...body].join('\n');
    const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
    const a = document.createElement('a');
    a.href = url;
    a.download = 'loai-hinh-tai-khoan.csv';
    a.click();
    URL.revokeObjectURL(url);
    setMessage({ text: 'Đã kết xuất danh sách loại hình tài khoản.', type: 'success' });
  };

  const needle = (s: string | null | undefined) => (s ?? '').trim().toLowerCase();
  const filtered = rows.filter(
    (t) =>
      needle(t.account_type_code).includes(needle(filters.code)) &&
      needle(t.account_type_name).includes(needle(filters.name)) &&
      needle(labelOf(CATEGORY_OPTIONS, t.account_category)).includes(needle(filters.category)) &&
      needle(labelOf(allNatures, t.nature)).includes(needle(filters.nature)) &&
      needle(t.margin_basket_id).includes(needle(filters.marginBasket)) &&
      needle(t.limit_basket_id).includes(needle(filters.limitBasket)) &&
      needle(t.maintenance_margin_pct).includes(needle(filters.maint)) &&
      needle(t.call_margin_pct).includes(needle(filters.call)) &&
      needle(t.force_close_pct).includes(needle(filters.force)) &&
      needle(labelOf(SUBTYPE_OPTIONS, t.applicable_subtype)).includes(needle(filters.subtype)) &&
      needle(t.status).includes(needle(filters.status)),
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
            <span className="bo-sub-sm">Quản Lý Loại Hình Tài Khoản</span>
          </div>
          <h1 className="bo-title">HDSD 2.2.12 - Khai Báo Loại Hình Tài Khoản</h1>
          <p className="bo-sub-sm">
            Cấu hình danh mục loại hình tài khoản giao dịch, ngưỡng tỷ lệ Ký quỹ duy trì &amp;
            Cưỡng chế.<span className="bo-cur"> Maker tạo/sửa/xoá, CHECKER duyệt inline.</span>
          </p>
        </div>
      </div>

      {message && (
        <div role="alert" className={bannerClass}>
          {message.text}
        </div>
      )}

      <div className="bo-header-row">
        <div className="bo-h2">BẢNG LOẠI HÌNH TÀI KHOẢN</div>
        <div className="bo-row">
          <button onClick={openCreate} className="bo-btn is-primary is-lg">
            + Thêm mới
          </button>
          <button
            onClick={handleExport}
            disabled={loading}
            className="bo-btn is-ghost"
          >
            Kết xuất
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
              <th>Loại hình</th>
              <th>Tên loại hình TK</th>
              <th>Loại tài khoản</th>
              <th>Tính chất</th>
              <th>Rổ hệ số ký quỹ</th>
              <th>Rổ hạn mức</th>
              <th>Mức ký quỹ duy trì (%)</th>
              <th>Mức ký quỹ cho lệnh khớp (%)</th>
              <th>Mức tất toán vị thế bắt buộc (%)</th>
              <th>Sử dụng cho loại TK</th>
              <th>Trạng thái</th>
            </tr>
            <tr>
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('code', 'loại hình')}
              {filterCell('name', 'tên loại hình')}
              {filterCell('category', 'loại tài khoản')}
              {filterCell('nature', 'tính chất')}
              {filterCell('marginBasket', 'rổ hệ số ký quỹ')}
              {filterCell('limitBasket', 'rổ hạn mức')}
              {filterCell('maint', 'mức duy trì')}
              {filterCell('call', 'call margin')}
              {filterCell('force', 'force close')}
              {filterCell('subtype', 'sử dụng cho')}
              {filterCell('status', 'trạng thái')}
            </tr>
          </thead>
          <tbody>
            {loading && rows.length === 0 && (
              <tr>
                <td colSpan={12} className="bo-empty">
                  Đang tải dữ liệu từ máy chủ...
                </td>
              </tr>
            )}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={12} className="bo-empty">
                  Chưa khai báo loại hình tài khoản nào.
                </td>
              </tr>
            )}
            {!loading && rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={12} className="bo-empty">
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {!loading &&
              filtered.map((t) => {
                const tx = pendingTx.get(t.account_type_code);
                return (
                  <tr key={t.account_type_code}>
                    <td>
                      <div className="bo-row">
                        <button
                          onClick={() => openEdit(t)}
                          aria-label={`Sửa ${t.account_type_code}`}
                          title="Sửa (GD 9998)"
                          className="bo-btn is-sm"
                          style={{ minHeight: 28 }}
                        >
                          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                            <path d="M12 20h9" />
                            <path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z" />
                          </svg>
                        </button>
                        <button
                          onClick={() => void handleDelete(t)}
                          disabled={deletingCode === t.account_type_code}
                          aria-label={`Xoá ${t.account_type_code}`}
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
                        {canAct && tx && (
                          <>
                            <button
                              onClick={() => void handleApprove(tx)}
                              disabled={actingId === tx.id}
                              aria-label={`Duyệt GD ${tx.trans_code} ${tx.entity_id}`}
                              title="Duyệt"
                              className="bo-btn is-sm is-primary"
                              style={{ minHeight: 28 }}
                            >
                              Duyệt
                            </button>
                            <button
                              onClick={() => openReject(tx)}
                              disabled={actingId === tx.id}
                              aria-label={`Từ chối GD ${tx.trans_code} ${tx.entity_id}`}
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
                    <td className="bo-code-primary">{t.account_type_code}</td>
                    <td className="strong">{t.account_type_name || '—'}</td>
                    <td className="muted">{labelOf(CATEGORY_OPTIONS, t.account_category)}</td>
                    <td className="muted">{labelOf(allNatures, t.nature)}</td>
                    <td className="muted">{t.margin_basket_id || '—'}</td>
                    <td className="muted">{t.limit_basket_id || '—'}</td>
                    <td className="num strong">{t.maintenance_margin_pct}</td>
                    <td className="num">{t.call_margin_pct}</td>
                    <td className="num">{t.force_close_pct}</td>
                    <td className="muted">{labelOf(SUBTYPE_OPTIONS, t.applicable_subtype)}</td>
                    <td className="muted">
                      {labelOf(STATUS_OPTIONS, t.status)}
                      {tx && (
                        <span className="bo-pill warn" style={{ marginLeft: 4 }}>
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

      {!loading && rows.length > 0 && (
        <div className="bo-right bo-sub-sm">Tổng: {filtered.length} loại hình TK</div>
      )}

      {form && (
        <div className="modal-overlay">
          <div className="modal-card" style={{ maxWidth: '960px', maxHeight: '88vh', overflowY: 'auto' }}>
            <h3 className="bo-h4">
              {form.mode === 'create'
                ? 'GD 9999 - Khai báo loại hình tài khoản'
                : `GD 9998 - Sửa loại hình ${form.code}`}
            </h3>

            <form onSubmit={handleSubmit} className="bo-stack-sm">
              <div className="bo-grid4">
                <div>
                  <label htmlFor="at-code" className="bo-label">
                    Mã loại hình (*)
                  </label>
                  <div className="bo-row">
                    <input
                      id="at-code"
                      className="bo-field"
                      value={form.code}
                      onChange={(e) => setForm({ ...form, code: e.target.value })}
                      readOnly={form.mode === 'edit'}
                      required
                      maxLength={64}
                      placeholder="Bấm @ để sinh mã"
                    />
                    {form.mode === 'create' && (
                      <button
                        type="button"
                        onClick={() => void generateCode()}
                        className="bo-btn is-ghost"
                        title="Sinh mã loại hình không trùng"
                        aria-label="Sinh mã loại hình"
                      >
                        @
                      </button>
                    )}
                  </div>
                </div>
                <div>
                  <label htmlFor="at-name" className="bo-label">
                    Tên loại hình TK (*)
                  </label>
                  <input
                    id="at-name"
                    className="bo-field"
                    value={form.name}
                    onChange={(e) => setForm({ ...form, name: e.target.value })}
                    required
                    maxLength={255}
                    placeholder="VD: Tài khoản ký quỹ VIP"
                  />
                </div>
                <div>
                  <label htmlFor="at-category" className="bo-label">
                    Loại tài khoản (*)
                  </label>
                  <select
                    id="at-category"
                    className="bo-field"
                    value={form.category}
                    onChange={(e) => changeCategory(e.target.value)}
                    required
                  >
                    {CATEGORY_OPTIONS.map((o) => (
                      <option key={o.value} value={o.value}>
                        {o.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="at-nature" className="bo-label">
                    Tính chất (*)
                  </label>
                  <select
                    id="at-nature"
                    className="bo-field"
                    value={form.nature}
                    onChange={(e) => setForm({ ...form, nature: e.target.value })}
                    required
                  >
                    {(NATURE_BY_CATEGORY[form.category] ?? []).map((o) => (
                      <option key={o.value} value={o.value}>
                        {o.label}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label htmlFor="at-mbasket" className="bo-label">
                    Rổ hệ số ký quỹ
                  </label>
                  <input
                    id="at-mbasket"
                    className="bo-field"
                    value={form.marginBasket}
                    onChange={(e) => setForm({ ...form, marginBasket: e.target.value })}
                    placeholder="để trống nếu chưa gắn"
                  />
                </div>
                <div>
                  <label htmlFor="at-lbasket" className="bo-label">
                    Rổ hạn mức
                  </label>
                  <input
                    id="at-lbasket"
                    className="bo-field"
                    value={form.limitBasket}
                    onChange={(e) => setForm({ ...form, limitBasket: e.target.value })}
                    placeholder="để trống nếu chưa gắn"
                  />
                </div>
                <div>
                  <label htmlFor="at-subtype" className="bo-label">
                    Sử dụng cho loại TK (*)
                  </label>
                  <select
                    id="at-subtype"
                    className="bo-field"
                    value={form.subtype}
                    onChange={(e) => setForm({ ...form, subtype: e.target.value })}
                    required
                  >
                    {SUBTYPE_OPTIONS.map((o) => (
                      <option key={o.value} value={o.value}>
                        {o.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="at-status" className="bo-label">
                    Trạng thái (*)
                  </label>
                  <select
                    id="at-status"
                    className="bo-field"
                    value={form.status}
                    onChange={(e) => setForm({ ...form, status: e.target.value })}
                    required
                  >
                    {STATUS_OPTIONS.map((o) => (
                      <option key={o.value} value={o.value}>
                        {o.label}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label htmlFor="at-maint" className="bo-label">
                    Mức ký quỹ duy trì (%) (*)
                  </label>
                  <input
                    id="at-maint"
                    className="bo-field tabular-nums"
                    value={form.maint}
                    onChange={(e) => setForm({ ...form, maint: e.target.value })}
                    required
                    inputMode="numeric"
                    placeholder="80"
                  />
                </div>
                <div>
                  <label htmlFor="at-call" className="bo-label">
                    Mức ký quỹ cho lệnh khớp (%) (*)
                  </label>
                  <input
                    id="at-call"
                    className="bo-field tabular-nums"
                    value={form.call}
                    onChange={(e) => setForm({ ...form, call: e.target.value })}
                    required
                    inputMode="numeric"
                    placeholder="70"
                  />
                </div>
                <div>
                  <label htmlFor="at-force" className="bo-label">
                    Mức tất toán vị thế bắt buộc (%) (*)
                  </label>
                  <input
                    id="at-force"
                    className="bo-field tabular-nums"
                    value={form.force}
                    onChange={(e) => setForm({ ...form, force: e.target.value })}
                    required
                    inputMode="numeric"
                    placeholder="50"
                  />
                </div>
              </div>

              <div className="bo-sub-sm">Thứ tự bắt buộc: Duy trì ≥ Call ≥ Force Close.</div>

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
                  Hủy
                </button>
                <button type="submit" disabled={submitting} className="bo-btn is-primary is-lg">
                  {submitting ? 'Đang gửi...' : form.mode === 'create' ? 'Tạo (GD 9999)' : 'Sửa (GD 9998)'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {rejecting && (
        <div className="modal-overlay">
          <div className="modal-card" style={{ maxWidth: '520px' }}>
            <h3 className="bo-h4">
              Từ chối GD {rejecting.trans_code} ({rejecting.entity_id})
            </h3>
            <form onSubmit={submitReject} className="bo-stack-sm">
              <div>
                <label htmlFor="ap-reason" className="bo-label">
                  Lý do từ chối (*)
                </label>
                <textarea
                  id="ap-reason"
                  className="bo-field"
                  value={rejectReason}
                  onChange={(e) => setRejectReason(e.target.value)}
                  required
                  rows={3}
                  maxLength={500}
                  placeholder="VD: ngưỡng ký quỹ duy trì chưa đúng"
                />
              </div>

              {formErr2 && (
                <div role="alert" className="bo-banner is-err">
                  {formErr2}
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
                <button type="submit" disabled={submittingReject} className="bo-btn is-primary is-lg">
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
