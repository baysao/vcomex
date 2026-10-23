'use client';

import React, { useCallback, useEffect, useState } from 'react';
import { useBackoffice } from '../../context';
import {
  listContracts,
  getContract,
  saveContract,
  deleteContract,
  exportContractsCsv,
  approveTransaction,
  rejectTransaction,
  listPendingApprovals,
  errText,
  fmtMoney,
  UsersApiError,
  type ContractConfig,
  type CommodityConfig,
  type ApprovalTransaction,
} from '@/lib/paramsApi';

/**
 * 09-39 — tab thứ 2 "Hợp đồng" (`/backoffice/params/commodities`).
 *
 * Bộ khung **house 09-37** (giống tab "Hàng hóa" của 09-38): `.bo-header-row`
 * · `.bo-table-wrap` + `.bo-table` (ô lọc dưới mỗi header) · nút `.bo-btn`
 * (+ `.is-primary` = **vàng `--primary`**) · input `.bo-field` (+ `.is-search`) ·
 * modal `.modal-overlay` + `.modal-card` · banner `.bo-banner` (409 ⇒ `is-warn`).
 *
 * Mã HĐ = **3 ký tự đầu mã hàng hóa** (khoá, không gõ) + **1 ký tự tháng**
 * (F G H J K M N Q U V X Z) + **2 số cuối năm** ⇒ 6 ký tự. Tháng/Năm đến hạn
 * **read-only, diễn giải từ mã** (D1/D2). Lô / Độ lớn HĐ / Bước giá
 * **read-only, load theo hàng hóa** (D4).
 *
 * Mọi field số giữ **chuỗi** (Rule #1 — không `Number()`/`parseFloat`); so sánh
 * giá cũng bằng **chuỗi** (`cmpDecimal`) để không ép float. Validate client chỉ
 * để báo sớm; **server mới là nguồn sự thật** (validate đủ + kiểm bội số bước giá).
 */

/** 3 trạng thái CK (đặc tả). */
const CONTRACT_STATUSES = [
  { value: 'PENDING_TRADING', label: 'Chờ giao dịch' },
  { value: 'TRADING', label: 'Giao dịch' },
  { value: 'EXPIRED', label: 'Đáo hạn' },
] as const;

/**
 * Ký tự tháng đáo hạn (bảng mã futures chuẩn): F=1, G=2, H=3, J=4, K=5, M=6,
 * N=7, Q=8, U=9, V=10, X=11, Z=12. Khớp `contractMonthCodes` bên Go (guard test
 * `params_enum_guard_test.go` đối chiếu cả tập ký tự lẫn số tháng).
 */
const CONTRACT_MONTH_BY_CODE: Record<string, number> = {
  F: 1, G: 2, H: 3, J: 4, K: 5, M: 6,
  N: 7, Q: 8, U: 9, V: 10, X: 11, Z: 12,
};

/** Mã HĐ hợp lệ: 3 ký tự + ký tự tháng + 2 số. */
const CONTRACT_CODE_RE = /^[A-Za-z0-9]{3}[FGHJKMNQUVXZ]\d{2}$/;

/** Số thập phân dạng chuỗi (không dấu phẩy, không dấu mũ). */
const DECIMAL_RE = /^\d+(\.\d+)?$/;

type Message = { text: string; type: 'success' | 'error' | 'warn' };

/** 09-52 — nhãn TransCode cho badge "Chờ duyệt". */
const TRANS_LABEL: Record<string, string> = {
  '9999': 'Thêm mới',
  '9998': 'Sửa',
  '9997': 'Xoá',
};

type Form = {
  mode: 'create' | 'edit';
  commodityCode: string;
  /** 3 ký tự đầu = 3 ký tự đầu mã hàng hóa (khoá). */
  prefix: string;
  /** 3 ký tự đuôi: ký tự tháng + 2 số năm (nhập tay). */
  suffix: string;
  contractName: string;
  firstNoticeDay: string;
  lastTradingDay: string;
  expiryMonth: string;
  expiryYear: string;
  floorPrice: string;
  ceilingPrice: string;
  referencePrice: string;
  settlementPrice: string;
  status: string;
  versionId?: string;
};

/**
 * Ngày dạng `YYYY-MM-DD` từ giá trị server.
 *
 * Server trả `*time.Time` ⇒ JSON là **RFC3339** ("2026-10-22T00:00:00Z") ⇒
 * `<input type="date">` **không nhận** ⇒ bị clear ⇒ field `required` chặn
 * submit (bug thật, bắt được khi verify browser). Cắt 10 ký tự đầu.
 */
function dateOnly(v: string | null | undefined): string {
  return v ? v.slice(0, 10) : '';
}

/** Ngày hôm nay dạng YYYY-MM-DD (giờ máy client — chỉ để prefill). */
function todayISO(): string {
  const d = new Date();
  const p = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

/** Ngày hôm nay + N ngày dạng YYYY-MM-DD. */
function todayPlusDaysISO(days: number): string {
  const d = new Date();
  d.setDate(d.getDate() + days);
  const p = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

/**
 * So sánh 2 số thập phân dạng **chuỗi** (không ép float: Rule #1, và số tiền
 * vượt 2^53 sẽ sai khi dùng `Number()`).
 */
function cmpDecimal(a: string, b: string): number {
  const norm = (v: string) => {
    const t = (v ?? '').trim();
    const [i, f = ''] = t.split('.');
    return { int: (i || '0').replace(/^0+(?=\d)/, ''), frac: f };
  };
  const x = norm(a);
  const y = norm(b);
  if (x.int.length !== y.int.length) return x.int.length < y.int.length ? -1 : 1;
  if (x.int !== y.int) return x.int < y.int ? -1 : 1;
  const n = Math.max(x.frac.length, y.frac.length);
  const fx = x.frac.padEnd(n, '0');
  const fy = y.frac.padEnd(n, '0');
  if (fx === fy) return 0;
  return fx < fy ? -1 : 1;
}

/** Số > 0 — kiểm bằng chuỗi. */
function isPositiveNum(v: string): boolean {
  const t = v.trim();
  if (!DECIMAL_RE.test(t)) return false;
  const [int, frac = ''] = t.split('.');
  return int.replace(/^0+/, '') !== '' || frac.replace(/0/g, '') !== '';
}

function statusLabel(v: string): string {
  return CONTRACT_STATUSES.find((s) => s.value === v)?.label ?? v;
}

export default function ContractsTab({ commodities }: { commodities: CommodityConfig[] }) {
  const { currentUserId, currentRole } = useBackoffice();
  // 09-52 — Maker submit được nhưng KHÔNG tự duyệt (SoD): chỉ CHECKER/ADMIN thấy nút Duyệt/Từ chối.
  const canAct = currentRole !== 'ROLE_MAKER';
  const [rows, setRows] = useState<ContractConfig[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<Message | null>(null);
  const [filters, setFilters] = useState({
    code: '',
    commodity: '',
    commodityName: '',
    name: '',
    firstNotice: '',
    lastTrading: '',
    expiry: '',
    floor: '',
    ceiling: '',
    reference: '',
    settlement: '',
    status: '',
  });

  const [form, setForm] = useState<Form | null>(null);
  // `initial` = giá trị lúc mở modal. Khi SỬA, chỉ validate field **đã đổi**
  // ⇒ dòng legacy (`ZLEK25`: `status='ACTIVE'`, `expiry_year=2026` lệch mã
  // "25") vẫn sửa được khi chỉ đổi một field khác.
  const [initial, setInitial] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<{ text: string; kind: 'error' | 'warn' } | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [deletingCode, setDeletingCode] = useState<string | null>(null);
  const [exporting, setExporting] = useState(false);
  // 09-52 — GD đang PENDING theo contract_code (client-side badge + nút Duyệt/Từ chối).
  const [pendingTx, setPendingTx] = useState<Map<string, ApprovalTransaction>>(new Map());
  const [actingId, setActingId] = useState<string | null>(null);
  const [rejecting, setRejecting] = useState<ApprovalTransaction | null>(null);
  const [rejectReason, setRejectReason] = useState('');
  const [formErr2, setFormErr2] = useState<string | null>(null);
  const [submittingReject, setSubmittingReject] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      // KHÔNG setMessage(null) (09-32): load chạy sau MỌI thao tác ⇒ tự xoá
      // message sẽ làm banner thành công biến mất ngay.
      setRows(await listContracts(undefined));
      const txList = await listPendingApprovals(currentUserId || undefined);
      const map = new Map<string, ApprovalTransaction>();
      for (const tx of txList) {
        if (tx.entity_type === 'CONTRACT') map.set(tx.entity_id, tx);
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

  /** Hàng hóa theo mã (dùng cho tên + 3 field read-only). */
  const commodityOf = useCallback(
    (code: string): CommodityConfig | undefined => commodities.find((c) => c.commodity_code === code),
    [commodities],
  );

  const openCreate = () => {
    setFormErr(null);
    const first = commodities[0];
    const prefix = (first?.commodity_code ?? '').slice(0, 3);
    setForm({
      mode: 'create',
      commodityCode: first?.commodity_code ?? '',
      prefix,
      suffix: '',
      contractName: '',
      // Mặc định: thông báo hôm nay, GDCC +30 ngày ⇒ thoả D6 (> thông báo) và
      // D7 (GDCC ≠ hôm nay ⇒ trạng thái PENDING_TRADING hợp lệ).
      firstNoticeDay: todayISO(),
      lastTradingDay: todayPlusDaysISO(30),
      expiryMonth: '1',
      expiryYear: String(new Date().getFullYear()),
      floorPrice: '',
      ceilingPrice: '',
      referencePrice: '',
      settlementPrice: '',
      status: 'PENDING_TRADING',
    });
    setInitial(null);
  };

  const openEdit = (c: ContractConfig) => {
    setFormErr(null);
    const next: Form = {
      mode: 'edit',
      commodityCode: c.commodity_code,
      prefix: c.contract_code.slice(0, 3),
      suffix: c.contract_code.slice(3),
      contractName: c.contract_name ?? '',
      firstNoticeDay: dateOnly(c.first_notice_day),
      lastTradingDay: dateOnly(c.last_trading_day),
      // Sửa: lấy tháng/năm **đã lưu** (không diễn giải lại từ mã) ⇒ dòng legacy
      // lệch năm vẫn giữ nguyên và vẫn sửa được.
      expiryMonth: String(c.expiry_month ?? ''),
      expiryYear: String(c.expiry_year ?? ''),
      floorPrice: c.floor_price ?? '',
      ceilingPrice: c.ceiling_price ?? '',
      referencePrice: c.reference_price ?? '',
      settlementPrice: c.settlement_price ?? '',
      status: c.status ?? 'PENDING_TRADING',
      versionId: c.version_id,
    };
    setForm(next);
    setInitial(next);
  };

  /** Validate client — báo sớm, chặn trước khi gửi (server vẫn validate lại). */
  const validateForm = (f: Form): string | null => {
    const changed = (k: keyof Form): boolean => !initial || initial[k] !== f[k];
    const full = f.prefix + f.suffix;
    if (changed('suffix') && !CONTRACT_CODE_RE.test(full)) {
      return 'Mã hợp đồng: 3 ký tự mã hàng hóa + 1 ký tự tháng (F G H J K M N Q U V X Z) + 2 số cuối năm.';
    }
    if (changed('contractName') && !f.contractName.trim()) return 'Tên hợp đồng là bắt buộc.';
    if (
      (changed('firstNoticeDay') || changed('lastTradingDay')) &&
      f.lastTradingDay &&
      f.firstNoticeDay &&
      f.lastTradingDay <= f.firstNoticeDay
    ) {
      return 'Ngày giao dịch cuối cùng phải sau ngày thông báo đầu tiên.';
    }
    if (changed('floorPrice') && !isPositiveNum(f.floorPrice)) return 'Giá sàn phải là số lớn hơn 0.';
    if (changed('ceilingPrice') && !isPositiveNum(f.ceilingPrice)) return 'Giá trần phải là số lớn hơn 0.';
    if (changed('settlementPrice') && !isPositiveNum(f.settlementPrice)) {
      return 'Giá thanh toán phải là số lớn hơn 0.';
    }
    if (changed('floorPrice') || changed('ceilingPrice')) {
      if (cmpDecimal(f.floorPrice, f.ceilingPrice) > 0) {
        return 'Giá sàn không được lớn hơn giá trần.';
      }
    }
    if (changed('referencePrice') && f.referencePrice.trim()) {
      if (
        cmpDecimal(f.referencePrice, f.floorPrice) < 0 ||
        cmpDecimal(f.referencePrice, f.ceilingPrice) > 0
      ) {
        return 'Giá tham chiếu phải nằm trong khoảng [giá sàn, giá trần].';
      }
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
      const code = form.prefix + form.suffix;
      const payload = {
        commodity_code: form.commodityCode,
        contract_name: form.contractName.trim(),
        last_trading_day: form.lastTradingDay,
        first_notice_day: form.firstNoticeDay,
        expiry_month: Number(form.expiryMonth),
        expiry_year: Number(form.expiryYear),
        floor_price: form.floorPrice.trim(),
        ceiling_price: form.ceilingPrice.trim(),
        reference_price: form.referencePrice.trim(),
        settlement_price: form.settlementPrice.trim(),
        status: form.status,
      };
      if (form.mode === 'create') {
        // KHÔNG gửi version_id ⇒ server tạo GD 9999 chờ duyệt (không ghi bảng).
        const tx = await saveContract(code, payload, undefined);
        setForm(null);
        setMessage({
          text: `Đã gửi GD ${tx.trans_code} khai báo hợp đồng ${code} — chờ CHECKER duyệt inline.`,
          type: 'success',
        });
      } else {
        const tx = await saveContract(code, { ...payload, version_id: form.versionId! }, undefined);
        setForm(null);
        setMessage({
          text: `Đã gửi GD ${tx.trans_code} sửa hợp đồng ${code} — chờ CHECKER duyệt inline.`,
          type: 'success',
        });
      }
      await load();
    } catch (err2) {
      if (err2 instanceof UsersApiError && err2.httpStatus === 409) {
        // FDS §10.3: 409 ở modal là trạng thái CHẶN ⇒ banner vàng, modal giữ mở.
        setFormErr({
          text: err2.message || 'Dữ liệu đã thay đổi, đang tải lại...',
          kind: 'warn',
        });
        if (form.mode === 'edit') void refreshVersion(form.prefix + form.suffix);
        return;
      }
      setFormErr({ text: errText(err2), kind: 'error' });
    } finally {
      setSubmitting(false);
    }
  };

  /** Sau 409 (chế độ SỬA): nạp lại `version_id` để lần bấm "Chấp nhận" sau dùng version MỚI. */
  const refreshVersion = async (code: string) => {
    try {
      const fresh = await getContract(code, undefined);
      setForm((f) => (f && f.mode === 'edit' && f.prefix + f.suffix === code ? { ...f, versionId: fresh.version_id } : f));
    } catch {
      /* dòng đã bị xoá ⇒ để người dùng tự xử lý */
    }
    void load();
  };

  const handleDelete = async (c: ContractConfig) => {
    if (!window.confirm(`Gửi yêu cầu XOÁ hợp đồng "${c.contract_code}" (GD 9997, chờ duyệt)?`)) return;
    setDeletingCode(c.contract_code);
    setMessage(null);
    try {
      const tx = await deleteContract(c.contract_code, c.version_id, undefined);
      setMessage({
        text: `Đã gửi GD ${tx.trans_code} xoá hợp đồng ${c.contract_code} — chờ CHECKER duyệt inline (duyệt xong chuyển EXPIRED).`,
        type: 'success',
      });
      await load();
    } catch (err) {
      reportError(err);
    } finally {
      setDeletingCode(null);
    }
  };

  // ── 09-52 — Duyệt/Từ chối inline trên dòng có GD PENDING (chỉ CHECKER/ADMIN) ──
  const handleApprove = async (tx: ApprovalTransaction) => {
    if (!window.confirm(`Duyệt GD ${tx.trans_code} cho hợp đồng "${tx.entity_id}"?`)) return;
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

  const handleExport = async () => {
    setExporting(true);
    setMessage(null);
    try {
      const blob = await exportContractsCsv();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'hop-dong.csv';
      a.click();
      URL.revokeObjectURL(url);
      setMessage({ text: 'Đã kết xuất danh sách hợp đồng.', type: 'success' });
    } catch (err) {
      reportError(err);
    } finally {
      setExporting(false);
    }
  };

  const needle = (s: string | null | undefined) => (s ?? '').trim().toLowerCase();
  const filtered = rows.filter(
    (c) =>
      needle(c.contract_code).includes(needle(filters.code)) &&
      needle(c.commodity_code).includes(needle(filters.commodity)) &&
      needle(commodityOf(c.commodity_code)?.commodity_name).includes(needle(filters.commodityName)) &&
      needle(c.contract_name).includes(needle(filters.name)) &&
      needle(dateOnly(c.first_notice_day)).includes(needle(filters.firstNotice)) &&
      needle(dateOnly(c.last_trading_day)).includes(needle(filters.lastTrading)) &&
      needle(`${c.expiry_month}/${c.expiry_year}`).includes(needle(filters.expiry)) &&
      needle(c.floor_price).includes(needle(filters.floor)) &&
      needle(c.ceiling_price).includes(needle(filters.ceiling)) &&
      needle(c.reference_price).includes(needle(filters.reference)) &&
      needle(c.settlement_price).includes(needle(filters.settlement)) &&
      statusLabel(c.status).toLowerCase().includes(needle(filters.status)),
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

  const sel = form ? commodityOf(form.commodityCode) : undefined;

  return (
    <div className="bo-page">
      {message && (
        <div role="alert" className={bannerClass}>
          {message.text}
        </div>
      )}

      <div className="bo-header-row">
        <div className="bo-h2">BẢNG HỢP ĐỒNG</div>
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
              <th>Mã HĐ</th>
              <th>Mã hàng hóa</th>
              <th>Tên hàng hóa</th>
              <th>Tên hợp đồng</th>
              <th>Ngày thông báo</th>
              <th>Ngày GDCC</th>
              <th>Tháng/Năm</th>
              <th>Giá sàn</th>
              <th>Giá trần</th>
              <th>Giá tham chiếu</th>
              <th>Giá thanh toán</th>
              <th>Trạng thái</th>
            </tr>
            <tr>
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('code', 'mã hợp đồng')}
              {filterCell('commodity', 'mã hàng hóa')}
              {filterCell('commodityName', 'tên hàng hóa')}
              {filterCell('name', 'tên hợp đồng')}
              {filterCell('firstNotice', 'ngày thông báo')}
              {filterCell('lastTrading', 'ngày giao dịch cuối cùng')}
              {filterCell('expiry', 'tháng/năm đến hạn')}
              {filterCell('floor', 'giá sàn')}
              {filterCell('ceiling', 'giá trần')}
              {filterCell('reference', 'giá tham chiếu')}
              {filterCell('settlement', 'giá thanh toán')}
              {filterCell('status', 'trạng thái')}
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={13} className="bo-empty">
                  Đang tải dữ liệu từ máy chủ...
                </td>
              </tr>
            )}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={13} className="bo-empty">
                  Chưa khai báo hợp đồng nào.
                </td>
              </tr>
            )}
            {!loading && rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={13} className="bo-empty">
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {!loading &&
              filtered.map((c) => {
                const tx = pendingTx.get(c.contract_code);
                return (
                <tr key={c.contract_code}>
                  <td>
                    <div className="bo-row">
                      <button
                        onClick={() => openEdit(c)}
                        disabled={!!tx}
                        aria-label={`Sửa ${c.contract_code}`}
                        title={tx ? 'Đang có GD chờ duyệt' : 'Sửa (GD 9998)'}
                        className="bo-btn is-sm"
                        style={{ minHeight: 28 }}
                      >
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                          <path d="M12 20h9" />
                          <path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z" />
                        </svg>
                      </button>
                      <button
                        onClick={() => void handleDelete(c)}
                        disabled={deletingCode === c.contract_code || !!tx}
                        aria-label={`Xoá ${c.contract_code}`}
                        title={tx ? 'Đang có GD chờ duyệt' : 'Xoá (GD 9997)'}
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
                  <td className="bo-code-primary">{c.contract_code}</td>
                  <td className="muted">{c.commodity_code || '—'}</td>
                  <td className="muted">{commodityOf(c.commodity_code)?.commodity_name || '—'}</td>
                  <td className="strong">{c.contract_name || '—'}</td>
                  <td className="muted">{dateOnly(c.first_notice_day) || '—'}</td>
                  <td className="muted">{dateOnly(c.last_trading_day) || '—'}</td>
                  <td className="muted">
                    {c.expiry_month}/{c.expiry_year}
                  </td>
                  <td className="num">{fmtMoney(c.floor_price)}</td>
                  <td className="num">{fmtMoney(c.ceiling_price)}</td>
                  <td className="num">{fmtMoney(c.reference_price)}</td>
                  <td className="num">{fmtMoney(c.settlement_price)}</td>
                  <td className="muted">
                    {statusLabel(c.status)}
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
        <div className="bo-right bo-sub-sm">Tổng: {filtered.length} hợp đồng</div>
      )}

      {form && (
        <div className="modal-overlay">
          {/* 15+ ô lưới 4 cột: `.modal-card` mặc định 28rem ⇒ chỉ 2 cột ⇒
              mở rộng (layout, không phải màu) + cuộn nội bộ cho form cao. */}
          <div className="modal-card" style={{ maxWidth: '960px', maxHeight: '88vh', overflowY: 'auto' }}>
            <h3 className="bo-h4">
              {form.mode === 'create'
                ? 'GD 9999 - Thêm mới hợp đồng'
                : `GD 9998 - Sửa hợp đồng ${form.prefix + form.suffix}`}
            </h3>

            <form onSubmit={handleSubmit} className="bo-stack-sm">
              <div className="bo-grid4">
                <div>
                  <label htmlFor="ct-comm" className="bo-label">
                    Mã hàng hóa (*)
                  </label>
                  <select
                    id="ct-comm"
                    className="bo-field"
                    value={form.commodityCode}
                    onChange={(e) => {
                      const code = e.target.value;
                      setForm({
                        ...form,
                        commodityCode: code,
                        prefix: code.slice(0, 3),
                        // Tạo mới: tháng/năm diễn giải từ ký tự tháng trong mã.
                        ...(form.mode === 'create'
                          ? { expiryMonth: String(CONTRACT_MONTH_BY_CODE[form.suffix[0]] ?? 1) }
                          : {}),
                      });
                    }}
                    disabled={form.mode === 'edit'}
                    required
                  >
                    {commodities.map((c) => (
                      <option key={c.commodity_code} value={c.commodity_code}>
                        {c.commodity_code} - {c.commodity_name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="ct-prefix" className="bo-label">
                    Mã HĐ - tiền tố
                  </label>
                  <input
                    id="ct-prefix"
                    className="bo-field"
                    value={form.prefix}
                    readOnly
                    disabled
                    title="3 ký tự đầu = 3 ký tự đầu mã hàng hóa"
                  />
                </div>
                <div>
                  <label htmlFor="ct-suffix" className="bo-label">
                    Mã HĐ - ký tự tháng + năm (*)
                  </label>
                  <input
                    id="ct-suffix"
                    className="bo-field"
                    value={form.suffix}
                    onChange={(e) => {
                      const suffix = e.target.value.toUpperCase().slice(0, 3);
                      setForm({
                        ...form,
                        suffix,
                        ...(form.mode === 'create'
                          ? {
                              expiryMonth: String(CONTRACT_MONTH_BY_CODE[suffix[0]] ?? form.expiryMonth),
                              expiryYear: suffix.length >= 3 ? String(2000 + Number(suffix.slice(1))) : form.expiryYear,
                            }
                          : {}),
                      });
                    }}
                    disabled={form.mode === 'edit'}
                    maxLength={3}
                    required
                    placeholder="VD: K25"
                  />
                </div>
                <div>
                  <label htmlFor="ct-name" className="bo-label">
                    Tên hợp đồng (*)
                  </label>
                  <input
                    id="ct-name"
                    className="bo-field"
                    value={form.contractName}
                    onChange={(e) => setForm({ ...form, contractName: e.target.value })}
                    required
                    maxLength={255}
                    placeholder="VD: Dầu đậu tương tháng 5/2025"
                  />
                </div>

                <div>
                  <label htmlFor="ct-fnd" className="bo-label">
                    Ngày thông báo đầu tiên
                  </label>
                  <input
                    id="ct-fnd"
                    type="date"
                    className="bo-field"
                    value={form.firstNoticeDay}
                    onChange={(e) => setForm({ ...form, firstNoticeDay: e.target.value })}
                  />
                </div>
                <div>
                  <label htmlFor="ct-ltd" className="bo-label">
                    Ngày giao dịch cuối cùng (*)
                  </label>
                  <input
                    id="ct-ltd"
                    type="date"
                    className="bo-field"
                    value={form.lastTradingDay}
                    onChange={(e) => setForm({ ...form, lastTradingDay: e.target.value })}
                    required
                  />
                </div>
                <div>
                  <label htmlFor="ct-em" className="bo-label">
                    Tháng đến hạn
                  </label>
                  <input
                    id="ct-em"
                    className="bo-field tabular-nums"
                    value={form.expiryMonth}
                    readOnly
                    disabled
                    title="Diễn giải từ ký tự tháng trong mã hợp đồng"
                  />
                </div>
                <div>
                  <label htmlFor="ct-ey" className="bo-label">
                    Năm đến hạn
                  </label>
                  <input
                    id="ct-ey"
                    className="bo-field tabular-nums"
                    value={form.expiryYear}
                    readOnly
                    disabled
                    title="Diễn giải từ 2 số cuối trong mã hợp đồng"
                  />
                </div>

                <div>
                  <label htmlFor="ct-floor" className="bo-label">
                    Giá sàn (*)
                  </label>
                  <input
                    id="ct-floor"
                    className="bo-field tabular-nums"
                    value={form.floorPrice}
                    onChange={(e) => setForm({ ...form, floorPrice: e.target.value })}
                    required
                    placeholder="650.0000"
                  />
                </div>
                <div>
                  <label htmlFor="ct-ceil" className="bo-label">
                    Giá trần (*)
                  </label>
                  <input
                    id="ct-ceil"
                    className="bo-field tabular-nums"
                    value={form.ceilingPrice}
                    onChange={(e) => setForm({ ...form, ceilingPrice: e.target.value })}
                    required
                    placeholder="1450.0000"
                  />
                </div>
                <div>
                  <label htmlFor="ct-ref" className="bo-label">
                    Giá tham chiếu
                  </label>
                  <input
                    id="ct-ref"
                    className="bo-field tabular-nums"
                    value={form.referencePrice}
                    onChange={(e) => setForm({ ...form, referencePrice: e.target.value })}
                    placeholder="1040.5000"
                  />
                </div>
                <div>
                  <label htmlFor="ct-settle" className="bo-label">
                    Giá thanh toán (*)
                  </label>
                  <input
                    id="ct-settle"
                    className="bo-field tabular-nums"
                    value={form.settlementPrice}
                    onChange={(e) => setForm({ ...form, settlementPrice: e.target.value })}
                    required
                    placeholder="1040.5000"
                  />
                </div>

                <div>
                  <label htmlFor="ct-status" className="bo-label">
                    Trạng thái CK (*)
                  </label>
                  <select
                    id="ct-status"
                    className="bo-field"
                    value={form.status}
                    onChange={(e) => setForm({ ...form, status: e.target.value })}
                    required
                  >
                    {CONTRACT_STATUSES.map((s) => (
                      <option key={s.value} value={s.value}>
                        {s.label}
                      </option>
                    ))}
                    {/* Dòng legacy `status='ACTIVE'` (ngoài enum đặc tả) ⇒ cho
                        giữ nguyên, không ép người dùng đổi. */}
                    {!CONTRACT_STATUSES.some((s) => s.value === form.status) && (
                      <option value={form.status}>{form.status} (giá trị cũ)</option>
                    )}
                  </select>
                </div>
                <div>
                  <label htmlFor="ct-lot" className="bo-label">
                    Lô
                  </label>
                  <input
                    id="ct-lot"
                    className="bo-field tabular-nums"
                    value={sel?.lot ?? ''}
                    readOnly
                    disabled
                    title="Lấy theo hàng hóa"
                  />
                </div>
                <div>
                  <label htmlFor="ct-size" className="bo-label">
                    Độ lớn hợp đồng
                  </label>
                  <input
                    id="ct-size"
                    className="bo-field"
                    value={sel?.contract_size ?? ''}
                    readOnly
                    disabled
                    title="Lấy theo hàng hóa"
                  />
                </div>
                <div>
                  <label htmlFor="ct-tick" className="bo-label">
                    Bước giá
                  </label>
                  <input
                    id="ct-tick"
                    className="bo-field tabular-nums"
                    value={sel?.min_tick_step ?? ''}
                    readOnly
                    disabled
                    title="Lấy theo hàng hóa"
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
                  placeholder="VD: giá trần phải lớn hơn giá sàn"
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
