'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listFeeSchedules,
  saveFeeSchedule,
  deleteFeeSchedule,
  exportFeeSchedulesCsv,
  nextFeeCode,
  listPendingApprovals,
  approveTransaction,
  rejectTransaction,
  fmtMoney,
  errText,
  UsersApiError,
  type FeeSchedule,
  type ApprovalTransaction,
} from '@/lib/paramsApi';
import { useBackoffice } from '../../context';
import DetailsTab from './details-tab';

/**
 * 09-44 — màn `/backoffice/params/fees`, 2 tab:
 *   1. "Thông tin biểu phí"  (tab này) — CRUD biểu phí + "Kết xuất" + nút @ sinh mã.
 *   2. "Thông tin chi tiết biểu phí"  (`details-tab.tsx`) — CRUD dòng chi tiết.
 *
 * Bộ khung **house FDS v2.0** (copy 09-38/09-39/09-41/09-42): `.bo-page` ·
 * `.bo-header-row.bordered` · `.bo-crumb` · `.bo-title` · `.bo-banner(.is-ok/.is-err/
 * .is-warn)` · `.bo-h2` · `.bo-table-wrap` + `.bo-table` (ô lọc dưới header) ·
 * `.bo-btn(.is-primary/.is-ghost/.is-sm/.is-lg/.down)` · `.bo-field(.is-search)` ·
 * `.bo-label` · `.bo-grid4` · `.modal-overlay` + `.modal-card` · `.bo-empty` ·
 * `.bo-code-primary` · `.num`/`.muted`/`.strong` · `.span-all`.
 * **0 hex / 0 rgba** (guard `web_style_guard_test.go`).
 *
 * Ngày: server trả RFC3339 ⇒ `dateOnly()` cắt 10 ký tự đầu (YYYY-MM-DD) cho ô
 * nhập, `toDDMMYYYY()` cho hiển thị (đúng định dạng đặc tả DD/MM/YYYY).
 * Tiền: giữ **chuỗi**, dùng `fmtMoney` để hiển thị (Rule #1).
 */

/** 3 loại biểu phí. */
const FEE_TYPES = [
  { value: 'TRADING_FEE', label: 'Phí giao dịch' },
  { value: 'CASH_INTEREST', label: 'Lãi tiền gửi (Cash on hand)' },
  { value: 'IM_INTEREST', label: 'Lãi tiền gửi (IM)' },
] as const;

/** 3 tính chất biểu phí. */
const FEE_NATURES = [
  { value: 'SYSTEM', label: 'Hệ thống' },
  { value: 'NORMAL', label: 'Sản phẩm' },
  { value: 'CUSTOMER', label: 'Khách hàng' },
] as const;

/** 3 phạm vi áp dụng. */
const FEE_SCOPES = [
  { value: 'ALL', label: 'Toàn bộ' },
  { value: 'COMMODITY', label: 'Theo mã hàng hóa' },
  { value: 'CONTRACT', label: 'Theo mã hợp đồng' },
] as const;

/** 3 loại: Cố định | Lũy tiến (chưa dùng) | Bậc tháng (chưa dùng). */
const FEE_CALC_TYPES = [
  { value: 'FIXED', label: 'Cố định' },
  { value: 'PROGRESSIVE', label: 'Lũy tiến' },
  { value: 'TIERED', label: 'Bậc tháng' },
] as const;

/** 3 cách tính: Giá trị cố định (mặc định) | Tỷ lệ phần trăm | Giá trị quy định. */
const FEE_CALC_MODES = [
  { value: 'FIXED_VALUE', label: 'Giá trị cố định' },
  { value: 'PERCENT', label: 'Tỷ lệ phần trăm' },
  { value: 'PRESCRIBED', label: 'Giá trị quy định' },
] as const;

/** 2 cách tính theo: Số lượng giao dịch (mặc định) | Giá trị giao dịch. */
const FEE_CALC_BASES = [
  { value: 'TRANSACTION_QTY', label: 'Số lượng giao dịch' },
  { value: 'TRANSACTION_VALUE', label: 'Giá trị giao dịch' },
] as const;

/** 2 trạng thái. */
const FEE_STATUSES = [
  { value: 'ACTIVE', label: 'Hoạt động' },
  { value: 'INACTIVE', label: 'Không hoạt động' },
] as const;

/** 6 kênh giao dịch (ALL = mặc định). */
const FEE_CHANNELS = [
  { value: 'ALL', label: 'ALL' },
  { value: 'ONLINE', label: 'Online' },
  { value: 'FLOOR', label: 'Sàn GD' },
  { value: 'CALL_CENTER', label: 'Call Center' },
  { value: 'MOBILE', label: 'Mobile' },
  { value: 'OPEN_API', label: 'Open API' },
] as const;

/** 3 loại lệnh (ALL = mặc định). */
const FEE_ORDER_SIDES = [
  { value: 'ALL', label: 'ALL' },
  { value: 'BUY', label: 'Mua' },
  { value: 'SELL', label: 'Bán' },
] as const;

/** 2 kiểu số cho ô giá trị tối thiểu/tối đa (UI-only: quyết định cách validate). */
const NUMBER_TYPES = [
  { value: 'INT', label: 'Số nguyên' },
  { value: 'DEC', label: 'Số thập phân' },
] as const;

const TYPE_LABEL: Record<string, string> = Object.fromEntries(
  FEE_TYPES.map((t) => [t.value, t.label]),
);
const NATURE_LABEL: Record<string, string> = Object.fromEntries(
  FEE_NATURES.map((t) => [t.value, t.label]),
);
const SCOPE_LABEL: Record<string, string> = Object.fromEntries(
  FEE_SCOPES.map((t) => [t.value, t.label]),
);
const CALC_TYPE_LABEL: Record<string, string> = Object.fromEntries(
  FEE_CALC_TYPES.map((t) => [t.value, t.label]),
);
const CALC_MODE_LABEL: Record<string, string> = Object.fromEntries(
  FEE_CALC_MODES.map((t) => [t.value, t.label]),
);
const STATUS_LABEL: Record<string, string> = Object.fromEntries(
  FEE_STATUSES.map((t) => [t.value, t.label]),
);
const CHANNEL_LABEL: Record<string, string> = Object.fromEntries(
  FEE_CHANNELS.map((t) => [t.value, t.label]),
);
const SIDE_LABEL: Record<string, string> = Object.fromEntries(
  FEE_ORDER_SIDES.map((t) => [t.value, t.label]),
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
  feeCode: string;
  feeName: string;
  feeType: string;
  nature: string;
  scope: string;
  minFee: string;
  minType: string;
  maxFee: string;
  maxType: string;
  calcType: string;
  calcMode: string;
  calcBasis: string;
  feeValue: string;
  status: string;
  effectiveDate: string;
  expiryDate: string;
  channel: string;
  orderSide: string;
  versionId?: number;
};

export default function FeesPage() {
  const { currentUserId, currentRole } = useBackoffice();
  const canAct = currentRole !== 'ROLE_MAKER';

  const [tab, setTab] = useState<'fees' | 'details'>('fees');
  const [rows, setRows] = useState<FeeSchedule[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<Message | null>(null);
  const [filters, setFilters] = useState({
    type: '',
    nature: '',
    code: '',
    name: '',
    min: '',
    max: '',
    calcType: '',
    calcValue: '',
    status: '',
    effective: '',
    expiry: '',
  });
  const [form, setForm] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<{ text: string; kind: 'error' | 'warn' } | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [exporting, setExporting] = useState(false);

  // 09-51: GD chờ duyệt cho fees — map entity_id → tx
  const [pendingTx, setPendingTx] = useState<Map<string, ApprovalTransaction>>(new Map());
  const [actingId, setActingId] = useState<string | null>(null);
  const [rejecting, setRejecting] = useState<ApprovalTransaction | null>(null);
  const [rejectReason, setRejectReason] = useState('');
  const [rejectErr, setRejectErr] = useState<string | null>(null);
  const [submittingReject, setSubmittingReject] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [feeRows, txList] = await Promise.all([
        listFeeSchedules(currentUserId || undefined),
        listPendingApprovals(currentUserId || undefined),
      ]);
      const map = new Map<string, ApprovalTransaction>();
      for (const tx of txList) {
        if (tx.entity_type === 'FEE_SCHEDULE') {
          map.set(tx.entity_id, tx);
          if (!feeRows.some((r) => r.id === tx.entity_id || r.fee_code === tx.entity_id)) {
            let parsed: Record<string, unknown> = {};
            try {
              parsed = JSON.parse(tx.new_data || '{}') as Record<string, unknown>;
            } catch {
              // ignore
            }
            feeRows.unshift({
              id: tx.entity_id,
              fee_code: tx.entity_id,
              fee_name: String(parsed.fee_name || ''),
              fee_type: String(parsed.fee_type || 'TRADING_FEE'),
              nature: String(parsed.nature || 'SYSTEM'),
              scope: String(parsed.scope || 'ALL'),
              min_fee: parsed.min_fee != null ? String(parsed.min_fee) : '0',
              max_fee: parsed.max_fee != null ? String(parsed.max_fee) : '0',
              calc_type: String(parsed.calc_type || 'FIXED'),
              calc_mode: String(parsed.calc_mode || 'FIXED_VALUE'),
              calc_basis: String(parsed.calc_basis || 'TRANSACTION_QTY'),
              fee_value: parsed.fee_value != null ? String(parsed.fee_value) : '0',
              status: String(parsed.status || 'ACTIVE'),
              effective_date: parsed.effective_date ? String(parsed.effective_date) : undefined,
              expiry_date: parsed.expiry_date ? String(parsed.expiry_date) : undefined,
              channel: String(parsed.channel || 'ALL'),
              order_side: String(parsed.order_side || 'ALL'),
              maker_id: tx.maker_id || '',
              checker_id: '',
              version_id: 0,
            });
          }
        }
      }
      setPendingTx(map);
      setRows(feeRows);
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
      feeCode: '',
      feeName: '',
      feeType: 'TRADING_FEE',
      nature: 'SYSTEM',
      scope: 'ALL',
      minFee: '',
      minType: 'INT',
      maxFee: '',
      maxType: 'INT',
      calcType: 'FIXED',
      calcMode: 'FIXED_VALUE',
      calcBasis: 'TRANSACTION_QTY',
      feeValue: '',
      status: 'ACTIVE',
      effectiveDate: today,
      expiryDate: expiryPlus100y(today),
      channel: 'ALL',
      orderSide: 'ALL',
    });
  };

  const openEdit = (f: FeeSchedule) => {
    setFormErr(null);
    setForm({
      mode: 'edit',
      id: f.id,
      feeCode: f.fee_code,
      feeName: f.fee_name ?? '',
      feeType: f.fee_type || 'TRADING_FEE',
      nature: f.nature || 'SYSTEM',
      scope: f.scope || 'ALL',
      minFee: f.min_fee ?? '',
      minType: 'INT',
      maxFee: f.max_fee ?? '',
      maxType: 'INT',
      calcType: f.calc_type || 'FIXED',
      calcMode: f.calc_mode || 'FIXED_VALUE',
      calcBasis: f.calc_basis || 'TRANSACTION_QTY',
      feeValue: f.fee_value ?? '',
      status: f.status || 'ACTIVE',
      effectiveDate: dateOnly(f.effective_date),
      expiryDate: dateOnly(f.expiry_date),
      channel: f.channel || 'ALL',
      orderSide: f.order_side || 'ALL',
      versionId: f.version_id,
    });
  };

  /** Nút @ — sinh mã biểu phí 4 chữ số **không trùng** (server đảm bảo). */
  const generateCode = async () => {
    try {
      const code = await nextFeeCode(undefined);
      setForm((f) => (f ? { ...f, feeCode: code, id: code } : f));
    } catch (err) {
      setFormErr({ text: errText(err), kind: 'error' });
    }
  };

  /** Validate client — báo sớm; **server vẫn là thẩm quyền** (validate đủ luật). */
  const validateForm = (f: Form): string | null => {
    if (!f.feeCode.trim()) return 'Mã biểu phí là bắt buộc.';
    if (f.feeCode.trim().length > 50) return 'Mã biểu phí tối đa 50 ký tự.';
    if (!f.feeName.trim()) return 'Tên biểu phí là bắt buộc.';
    if (!f.effectiveDate) return 'Ngày hiệu lực là bắt buộc.';
    if (f.effectiveDate < todayISO()) return 'Ngày hiệu lực không được nhỏ hơn ngày hôm nay.';
    if (f.expiryDate && f.expiryDate < f.effectiveDate) {
      return 'Ngày hết hạn phải lớn hơn hoặc bằng ngày hiệu lực.';
    }
    const num = (label: string, v: string, kind: string) => {
      if (!v.trim()) return null;
      if (kind === 'INT' && !/^\d+$/.test(v.trim())) return `${label} phải là số nguyên dương.`;
      if (kind === 'DEC' && !/^\d+(\.\d{1,4})?$/.test(v.trim())) {
        return `${label} phải là số với tối đa 4 chữ số thập phân.`;
      }
      return null;
    };
    const e1 = num('Giá trị tối thiểu', f.minFee, f.minType);
    if (e1) return e1;
    const e2 = num('Giá trị tối đa', f.maxFee, f.maxType);
    if (e2) return e2;
    const e3 = num('Giá trị quy định', f.feeValue, 'DEC');
    if (e3) return e3;
    if (f.minFee && f.maxFee && Number(f.maxFee) < Number(f.minFee)) {
      return 'Giá trị tối đa phải lớn hơn hoặc bằng giá trị tối thiểu.';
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
      const code = form.feeCode.trim();
      const payload = {
        fee_code: code,
        fee_name: form.feeName.trim(),
        fee_type: form.feeType,
        nature: form.nature,
        scope: form.scope,
        min_fee: form.minFee.trim(),
        max_fee: form.maxFee.trim(),
        calc_type: form.calcType,
        calc_mode: form.calcMode,
        calc_basis: form.calcBasis,
        fee_value: form.feeValue.trim(),
        status: form.status,
        effective_date: form.effectiveDate,
        expiry_date: form.expiryDate,
        channel: form.channel,
        order_side: form.orderSide,
      };
      if (form.mode === 'create') {
        await saveFeeSchedule(code, payload, currentUserId || undefined);
        setForm(null);
        setMessage({ text: `Đã gửi yêu cầu tạo biểu phí ${code} (chờ duyệt).`, type: 'success' });
      } else {
        await saveFeeSchedule(form.id, { ...payload, version_id: form.versionId }, currentUserId || undefined);
        setForm(null);
        setMessage({ text: `Đã gửi yêu cầu cập nhật biểu phí ${code} (chờ duyệt).`, type: 'success' });
      }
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

  const handleDelete = async (f: FeeSchedule) => {
    if (!window.confirm(`Xoá biểu phí "${f.fee_code}"?`)) return;
    setDeletingId(f.id);
    setMessage(null);
    try {
      await deleteFeeSchedule(f.id, f.version_id, currentUserId || undefined);
      setMessage({ text: `Đã gửi yêu cầu xoá biểu phí ${f.fee_code} (chờ duyệt).`, type: 'success' });
      await load();
    } catch (err) {
      reportError(err);
    } finally {
      setDeletingId(null);
    }
  };

  const handleApprove = async (tx: ApprovalTransaction) => {
    if (!window.confirm(`Duyệt GD ${tx.trans_code} cho biểu phí "${tx.entity_id}"?`)) return;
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
      const blob = await exportFeeSchedulesCsv();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'bieu-phi.csv';
      a.click();
      URL.revokeObjectURL(url);
      setMessage({ text: 'Đã kết xuất danh sách biểu phí.', type: 'success' });
    } catch (err) {
      reportError(err);
    } finally {
      setExporting(false);
    }
  };

  const needle = (s: string | null | undefined) => (s ?? '').trim().toLowerCase();
  const filtered = rows.filter(
    (f) =>
      (TYPE_LABEL[f.fee_type] ?? f.fee_type).toLowerCase().includes(needle(filters.type)) &&
      (NATURE_LABEL[f.nature] ?? f.nature).toLowerCase().includes(needle(filters.nature)) &&
      needle(f.fee_code).includes(needle(filters.code)) &&
      needle(f.fee_name).includes(needle(filters.name)) &&
      needle(f.min_fee).includes(needle(filters.min)) &&
      needle(f.max_fee).includes(needle(filters.max)) &&
      (CALC_TYPE_LABEL[f.calc_type] ?? f.calc_type).toLowerCase().includes(needle(filters.calcType)) &&
      needle(f.fee_value).includes(needle(filters.calcValue)) &&
      (statusText(f.id) || statusText(f.fee_code) || (STATUS_LABEL[f.status] ?? f.status)).toLowerCase().includes(needle(filters.status)),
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
            <span className="bo-sub-sm">Biểu Phí</span>
          </div>
          <h1 className="bo-title">BIỂU PHÍ (HDSD 2.2.11)</h1>
          <p className="bo-sub-sm">
            Khai báo biểu phí và các mã hạn mức thuộc biểu phí.
            <span className="bo-cur"> Mã biểu phí do hệ thống sinh</span>, có khóa lạc quan khi lưu.
          </p>
        </div>
      </div>

      <div className="bo-tabs">
        <button
          type="button"
          onClick={() => setTab('fees')}
          className={tab === 'fees' ? 'bo-tab active' : 'bo-tab'}
        >
          Thông tin biểu phí
        </button>
        <button
          type="button"
          onClick={() => setTab('details')}
          className={tab === 'details' ? 'bo-tab active' : 'bo-tab'}
        >
          Thông tin chi tiết biểu phí
        </button>
      </div>

      {message && (
        <div role="alert" className={bannerClass}>
          {message.text}
        </div>
      )}

      {tab === 'details' ? (
        <DetailsTab fees={rows} onChanged={load} />
      ) : (
        <>
          <div className="bo-header-row">
            <div className="bo-h2">BẢNG BIỂU PHÍ</div>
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
                  <th>Loại biểu phí</th>
                  <th>Tính chất</th>
                  <th>Mã biểu</th>
                  <th>Tên biểu phí</th>
                  <th>Giá trị tối thiểu</th>
                  <th>Giá trị tối đa</th>
                  <th>Loại quy định</th>
                  <th>Giá trị quy định</th>
                  <th>Trạng thái</th>
                  <th>Ngày hiệu lực</th>
                  <th>Ngày hết hiệu lực</th>
                </tr>
                <tr>
                  <th style={{ padding: '0 16px 8px' }} />
                  {filterCell('type', 'loại biểu phí')}
                  {filterCell('nature', 'tính chất')}
                  {filterCell('code', 'mã biểu')}
                  {filterCell('name', 'tên biểu phí')}
                  {filterCell('min', 'giá trị tối thiểu')}
                  {filterCell('max', 'giá trị tối đa')}
                  {filterCell('calcType', 'loại quy định')}
                  {filterCell('calcValue', 'giá trị quy định')}
                  {filterCell('status', 'trạng thái')}
                  {filterCell('effective', 'ngày hiệu lực')}
                  {filterCell('expiry', 'ngày hết hiệu lực')}
                </tr>
              </thead>
              <tbody>
                {loading && (
                  <tr>
                    <td colSpan={12} className="bo-empty">
                      Đang tải dữ liệu từ máy chủ...
                    </td>
                  </tr>
                )}
                {!loading && rows.length === 0 && (
                  <tr>
                    <td colSpan={12} className="bo-empty">
                      Chưa khai báo biểu phí nào.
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
                  filtered.map((f) => {
                    const tx = pendingTx.get(f.id) || pendingTx.get(f.fee_code);
                    const pendingLabel = statusText(f.id) || statusText(f.fee_code);
                    return (
                      <tr key={f.id}>
                        <td>
                          <div className="bo-row">
                            <button
                              onClick={() => openEdit(f)}
                              disabled={!!tx}
                              aria-label={`Sửa ${f.fee_code}`}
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
                              onClick={() => void handleDelete(f)}
                              disabled={!!tx || deletingId === f.id}
                              aria-label={`Xoá ${f.fee_code}`}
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
                        <td className="muted">{TYPE_LABEL[f.fee_type] ?? f.fee_type}</td>
                        <td className="muted">{NATURE_LABEL[f.nature] ?? f.nature}</td>
                        <td className="bo-code-primary">{f.fee_code}</td>
                        <td className="strong">{f.fee_name || '—'}</td>
                        <td className="num">{fmtMoney(f.min_fee ?? '')}</td>
                        <td className="num">{fmtMoney(f.max_fee ?? '')}</td>
                        <td className="muted">{CALC_TYPE_LABEL[f.calc_type] ?? f.calc_type}</td>
                        <td className="num">{fmtMoney(f.fee_value ?? '')}</td>
                        <td>
                          {pendingLabel ? (
                            <span className="bo-pill is-warn">{pendingLabel}</span>
                          ) : (
                            <span className="bo-pill is-ok">{(STATUS_LABEL[f.status] ?? f.status) || '—'}</span>
                          )}
                        </td>
                        <td className="num">{toDDMMYYYY(f.effective_date) || '—'}</td>
                        <td className="num">{toDDMMYYYY(f.expiry_date) || '—'}</td>
                      </tr>
                    );
                  })}
              </tbody>
            </table>
          </div>

          {!loading && rows.length > 0 && (
            <div className="bo-right bo-sub-sm">Tổng: {filtered.length} biểu phí</div>
          )}
        </>
      )}

      {form && (
        <div className="modal-overlay">
          {/* 18 field lưới 4 cột: `.modal-card` mặc định 28rem ⇒ chỉ 2 cột ⇒
              mở rộng (layout, không phải màu) + cuộn nội bộ cho form cao. */}
          <div className="modal-card" style={{ maxWidth: '960px', maxHeight: '88vh', overflowY: 'auto' }}>
            <h3 className="bo-h4">
              {form.mode === 'create' ? 'Thêm mới biểu phí' : 'Sửa biểu phí'}
            </h3>

            <form onSubmit={handleSubmit} className="bo-stack-sm">
              <div className="bo-grid4">
                <div>
                  <label htmlFor="fb-code" className="bo-label">
                    Biểu phí (*)
                  </label>
                  <div className="bo-row">
                    <input
                      id="fb-code"
                      className="bo-field"
                      value={form.feeCode}
                      onChange={(e) => setForm({ ...form, feeCode: e.target.value })}
                      required
                      maxLength={50}
                      placeholder="Bấm @ để sinh mã"
                    />
                    <button
                      type="button"
                      onClick={() => void generateCode()}
                      className="bo-btn is-ghost"
                      title="Sinh mã biểu phí không trùng"
                      aria-label="Sinh mã biểu phí"
                    >
                      @
                    </button>
                  </div>
                </div>
                <div>
                  <label htmlFor="fb-name" className="bo-label">
                    Tên biểu phí (*)
                  </label>
                  <input
                    id="fb-name"
                    className="bo-field"
                    value={form.feeName}
                    onChange={(e) => setForm({ ...form, feeName: e.target.value })}
                    required
                    maxLength={255}
                    placeholder="VD: Phí GD nano"
                  />
                </div>
                <div>
                  <label htmlFor="fb-type" className="bo-label">
                    Loại biểu phí (*)
                  </label>
                  <select
                    id="fb-type"
                    className="bo-field"
                    value={form.feeType}
                    onChange={(e) => setForm({ ...form, feeType: e.target.value })}
                    required
                  >
                    {FEE_TYPES.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="fb-nature" className="bo-label">
                    Tính chất biểu phí (*)
                  </label>
                  <select
                    id="fb-nature"
                    className="bo-field"
                    value={form.nature}
                    onChange={(e) => setForm({ ...form, nature: e.target.value })}
                    required
                  >
                    {FEE_NATURES.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label htmlFor="fb-scope" className="bo-label">
                    Phạm vi áp dụng (*)
                  </label>
                  <select
                    id="fb-scope"
                    className="bo-field"
                    value={form.scope}
                    onChange={(e) => setForm({ ...form, scope: e.target.value })}
                    required
                  >
                    {FEE_SCOPES.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="fb-min" className="bo-label">
                    Giá trị tối thiểu
                  </label>
                  <input
                    id="fb-min"
                    className="bo-field tabular-nums"
                    value={form.minFee}
                    onChange={(e) => setForm({ ...form, minFee: e.target.value })}
                    inputMode="numeric"
                    placeholder="VD: 0"
                  />
                </div>
                <div>
                  <label htmlFor="fb-mintype" className="bo-label">
                    Kiểu số
                  </label>
                  <select
                    id="fb-mintype"
                    className="bo-field"
                    value={form.minType}
                    onChange={(e) => setForm({ ...form, minType: e.target.value })}
                  >
                    {NUMBER_TYPES.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="fb-max" className="bo-label">
                    Giá trị tối đa
                  </label>
                  <input
                    id="fb-max"
                    className="bo-field tabular-nums"
                    value={form.maxFee}
                    onChange={(e) => setForm({ ...form, maxFee: e.target.value })}
                    inputMode="numeric"
                    placeholder="VD: 350000"
                  />
                </div>

                <div>
                  <label htmlFor="fb-maxtype" className="bo-label">
                    Kiểu số
                  </label>
                  <select
                    id="fb-maxtype"
                    className="bo-field"
                    value={form.maxType}
                    onChange={(e) => setForm({ ...form, maxType: e.target.value })}
                  >
                    {NUMBER_TYPES.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="fb-calctype" className="bo-label">
                    Loại (*)
                  </label>
                  <select
                    id="fb-calctype"
                    className="bo-field"
                    value={form.calcType}
                    onChange={(e) => setForm({ ...form, calcType: e.target.value })}
                    required
                  >
                    {FEE_CALC_TYPES.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="fb-calcmode" className="bo-label">
                    Cách tính (*)
                  </label>
                  <select
                    id="fb-calcmode"
                    className="bo-field"
                    value={form.calcMode}
                    onChange={(e) => setForm({ ...form, calcMode: e.target.value })}
                    required
                  >
                    {FEE_CALC_MODES.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="fb-value" className="bo-label">
                    Giá trị quy định
                  </label>
                  <input
                    id="fb-value"
                    className="bo-field tabular-nums"
                    value={form.feeValue}
                    onChange={(e) => setForm({ ...form, feeValue: e.target.value })}
                    inputMode="numeric"
                    placeholder="VD: 350000"
                  />
                </div>

                <div>
                  <label htmlFor="fb-status" className="bo-label">
                    Trạng thái (*)
                  </label>
                  <select
                    id="fb-status"
                    className="bo-field"
                    value={form.status}
                    onChange={(e) => setForm({ ...form, status: e.target.value })}
                    required
                  >
                    {FEE_STATUSES.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="fb-eff" className="bo-label">
                    Ngày hiệu lực (*)
                  </label>
                  <input
                    id="fb-eff"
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
                  <label htmlFor="fb-exp" className="bo-label">
                    Ngày hết hạn (*)
                  </label>
                  <input
                    id="fb-exp"
                    type="date"
                    className="bo-field"
                    value={form.expiryDate}
                    onChange={(e) => setForm({ ...form, expiryDate: e.target.value })}
                    required
                  />
                </div>
                <div>
                  <label htmlFor="fb-channel" className="bo-label">
                    Kênh giao dịch (*)
                  </label>
                  <select
                    id="fb-channel"
                    className="bo-field"
                    value={form.channel}
                    onChange={(e) => setForm({ ...form, channel: e.target.value })}
                    required
                  >
                    {FEE_CHANNELS.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label htmlFor="fb-side" className="bo-label">
                    Loại lệnh (*)
                  </label>
                  <select
                    id="fb-side"
                    className="bo-field"
                    value={form.orderSide}
                    onChange={(e) => setForm({ ...form, orderSide: e.target.value })}
                    required
                  >
                    {FEE_ORDER_SIDES.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="fb-basis" className="bo-label">
                    Tính theo (*)
                  </label>
                  <select
                    id="fb-basis"
                    className="bo-field"
                    value={form.calcBasis}
                    onChange={(e) => setForm({ ...form, calcBasis: e.target.value })}
                    required
                  >
                    {FEE_CALC_BASES.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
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
                <label htmlFor="fb-reject-reason" className="bo-label">
                  Lý do từ chối (*)
                </label>
                <textarea
                  id="fb-reject-reason"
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
