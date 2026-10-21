'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listCommodities,
  getCommodity,
  saveCommodity,
  deleteCommodity,
  exportCommoditiesCsv,
  errText,
  fmtMoney,
  UsersApiError,
  type CommodityConfig,
} from '@/lib/paramsApi';
import ContractsTab from './contracts-tab';

/**
 * 09-38 — màn "Hàng hóa" (`/backoffice/params/commodities`).
 *
 * Dựng lại theo **FDS v2.0** (`docs/fcom-design-system-guidelines.md`) + bộ khung
 * house 09-37: `.bo-page` · `.bo-header-row.bordered` · `.bo-table-wrap` + `.bo-table`
 * (ô lọc dưới mỗi header) · nút `.bo-btn` (+ `.is-primary` = **vàng `--primary`**,
 * `.is-ghost`) · input `.bo-field` (+ `.is-search` cho ô lọc) · modal `.modal-overlay`
 * + `.modal-card` (không band, không hex) · banner `.bo-banner` (409 ⇒ `is-warn`).
 *
 * Form **22 field** theo đặc tả nghiệp vụ, xếp lưới **4 cột** (`.bo-grid4`).
 * Mọi field số giữ **chuỗi** (Rule #1 — không `Number()`/`parseFloat`); validate
 * client chỉ để báo sớm, **server mới là nguồn sự thật** (validate đủ 22 field).
 *
 * Mã hàng hóa là khoá tự nhiên (`commodity_code` UNIQUE) ⇒ khoá khi sửa.
 * `margin_vnd` **read-only**: server tính = ký quỹ gốc × tỷ giá `currency_code`.
 */

/** 4 nhóm hàng hóa (đặc tả nghiệp vụ). */
const COMMODITY_GROUPS = [
  { value: 'AGRICULTURE', label: 'Nông sản' },
  { value: 'METALS', label: 'Kim loại' },
  // Giá trị theo quy ước DB (`09_09`: "AGRICULTURE, METALS, INDUSTRIAL_RAW, ENERGY").
  { value: 'INDUSTRIAL_RAW', label: 'Nguyên liệu công nghiệp' },
  { value: 'ENERGY', label: 'Năng lượng' },
] as const;

/** 10 sở giao dịch (đặc tả nghiệp vụ). */
const COMMODITY_EXCHANGES = [
  'CBOT', 'ICE EU', 'ICE SGX', 'NYMEX', 'COMEX', 'SGX', 'LME', 'ICE US', 'TOCOM', 'BMDX',
] as const;

/** 4 loại tiền gốc (đặc tả nghiệp vụ). */
const COMMODITY_CURRENCIES = [
  { value: 'USD', label: 'USD - US Dollar' },
  { value: 'JPY', label: 'JPY - Japanese Yen' },
  { value: 'MYR', label: 'MYR - Malaysian Ringgit' },
  // Đặc tả ghi "CYN" nhưng bảng tỷ giá dùng "CNY" (ISO 4217) ⇒ nhận cả hai,
  // server fallback CYN → CNY khi tra tỷ giá.
  { value: 'CNY', label: 'CNY - Chinese Yuan' },
  { value: 'CYN', label: 'CYN - Chinese Yuan' },
] as const;

/** Trạng thái hàng hóa. */
const COMMODITY_STATUSES = [
  { value: 'ACTIVE', label: 'Hoạt động' },
  { value: 'INACTIVE', label: 'Không hoạt động' },
] as const;

/** Loại biên độ. */
const PRICE_LIMIT_TYPES = [
  { value: 'ABSOLUTE', label: 'Tuyệt đối' },
  { value: 'RELATIVE', label: 'Tương đối' },
] as const;

/** Mã hàng hóa: chữ/số/gạch dưới/gạch ngang, tối đa 20 ký tự (cột DB VARCHAR(20)). */
const COMMODITY_CODE_RE = /^[A-Za-z0-9_-]{1,20}$/;

/** Số thập phân dạng chuỗi (không dấu phẩy, không dấu mũ). */
const DECIMAL_RE = /^\d+(\.\d+)?$/;

/** Khung giờ giao dịch: "HH:MM-HH:MM" ngăn cách bằng ";". */
const TRADING_HOURS_RE = /^\d{1,2}:\d{2}\s*[-–]\s*\d{1,2}:\d{2}(\s*;\s*\d{1,2}:\d{2}\s*[-–]\s*\d{1,2}:\d{2})*$/;

/** "3,6,9,12" — danh sách tháng 1..12. */
const EXPIRY_MONTHS_RE = /^\s*\d{1,2}(\s*,\s*\d{1,2})*\s*$/;

/**
 * Số > 0 — kiểm bằng **chuỗi** (không ép float: Rule #1, và số tiền vượt 2^53
 * sẽ sai khi dùng `Number()`).
 */
function isPositiveNum(v: string): boolean {
  const t = v.trim();
  if (!DECIMAL_RE.test(t)) return false;
  const [int, frac = ''] = t.split('.');
  return int.replace(/^0+/, '') !== '' || frac.replace(/0/g, '') !== '';
}

/** Số nguyên dương (không có phần thập phân). */
function isPositiveInt(v: string): boolean {
  return isPositiveNum(v) && !v.trim().includes('.');
}

function groupLabel(v: string): string {
  return COMMODITY_GROUPS.find((g) => g.value === v)?.label ?? v;
}

function statusLabel(v: string): string {
  return COMMODITY_STATUSES.find((s) => s.value === v)?.label ?? v;
}

type Message = { text: string; type: 'success' | 'error' | 'warn' };

type Form = {
  mode: 'create' | 'edit';
  code: string;
  name: string;
  group: string;
  exchange: string;
  countryCode: string;
  minTickStep: string;
  contractSize: string;
  contractUnit: string;
  lot: string;
  minQty: string;
  priceQuoteDesc: string;
  priceQuoteUnit: string;
  expirationMonths: string;
  marginOrig: string;
  marginVnd: string;
  currencyCode: string;
  commodityFee: string;
  status: string;
  priceLimitType: string;
  priceLimitValue: string;
  tradingHours: string;
  notes: string;
  versionId?: string;
};

function emptyForm(): Form {
  return {
    mode: 'create',
    code: '',
    name: '',
    group: COMMODITY_GROUPS[0].value,
    exchange: COMMODITY_EXCHANGES[0],
    countryCode: '',
    minTickStep: '0.0001',
    contractSize: '',
    contractUnit: '',
    lot: '1',
    minQty: '1',
    priceQuoteDesc: '',
    priceQuoteUnit: '1.0000',
    expirationMonths: '3,6,9,12',
    marginOrig: '',
    marginVnd: '',
    currencyCode: COMMODITY_CURRENCIES[0].value,
    commodityFee: '0.0000',
    status: COMMODITY_STATUSES[0].value,
    priceLimitType: PRICE_LIMIT_TYPES[0].value,
    priceLimitValue: '',
    tradingHours: '',
    notes: '',
  };
}

export default function CommoditiesPage() {
  const [rows, setRows] = useState<CommodityConfig[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<Message | null>(null);
  const [filters, setFilters] = useState({
    code: '',
    name: '',
    group: '',
    exchange: '',
    country: '',
    tick: '',
    size: '',
    unit: '',
    lot: '',
    minQty: '',
    quoteDesc: '',
    quoteUnit: '',
    months: '',
    margin: '',
    marginVnd: '',
    currency: '',
    fee: '',
    status: '',
  });

  const [form, setForm] = useState<Form | null>(null);
  // `initial` = giá trị lúc mở modal. Khi SỬA, chỉ validate field **đã đổi**
  // ⇒ dòng legacy (dev seed `ZLE`: `exchange=''`, `lot=0`, `min_qty=0`) vẫn sửa
  // được khi chỉ đổi một field khác.
  const [initial, setInitial] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<{ text: string; kind: 'error' | 'warn' } | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [deletingCode, setDeletingCode] = useState<string | null>(null);
  const [exporting, setExporting] = useState(false);
  // 09-39: 1 trang = 2 tab ("Hàng hóa" | "Hợp đồng") — nav vẫn 1 mục.
  const [tab, setTab] = useState<'commodities' | 'contracts'>('commodities');

  const load = useCallback(async () => {
    setLoading(true);
    try {
      // KHÔNG setMessage(null) (09-32): load chạy sau MỌI thao tác ⇒ tự xoá
      // message sẽ làm banner thành công biến mất ngay.
      setRows(await listCommodities(undefined));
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
   * (vàng), không đỏ; tự ẩn sau 3s. Copy lấy từ message của server.
   */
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
    setInitial(null);
  };

  const openEdit = (c: CommodityConfig) => {
    setFormErr(null);
    const next: Form = {
      mode: 'edit',
      code: c.commodity_code,
      name: c.commodity_name ?? '',
      group: c.commodity_group ?? '',
      exchange: c.exchange ?? '',
      countryCode: c.country_code ?? '',
      minTickStep: c.min_tick_step ?? '',
      contractSize: c.contract_size ?? '',
      contractUnit: c.contract_unit ?? '',
      lot: String(c.lot ?? 0),
      minQty: String(c.min_qty ?? 0),
      priceQuoteDesc: c.price_quote_desc ?? '',
      priceQuoteUnit: c.price_quote_unit ?? '',
      expirationMonths: c.expiration_months ?? '',
      marginOrig: c.margin_original_currency ?? '',
      marginVnd: c.margin_vnd ?? '',
      currencyCode: c.currency_code ?? '',
      commodityFee: c.commodity_fee ?? '',
      status: c.status ?? 'ACTIVE',
      priceLimitType: c.price_limit_type ?? 'ABSOLUTE',
      priceLimitValue: c.price_limit_value ?? '',
      tradingHours: c.trading_hours ?? '',
      notes: c.notes ?? '',
      versionId: c.version_id,
    };
    setForm(next);
    setInitial(next);
  };

  /**
   * Validate client — báo sớm, chặn trước khi gửi (server vẫn validate lại).
   *
   * Khi SỬA: chỉ validate field **đã đổi** so với lúc mở modal ⇒ dòng legacy
   * (`ZLE`: `exchange=''`, `lot=0`) không bị chặn oan khi sửa field khác.
   */
  const validateForm = (f: Form): string | null => {
    const changed = (k: keyof Form): boolean =>
      !initial || initial[k] !== f[k];
    if (!COMMODITY_CODE_RE.test(f.code.trim())) {
      return 'Mã hàng hóa: chữ/số/gạch dưới/gạch ngang, tối đa 20 ký tự.';
    }
    if (!f.name.trim()) return 'Tên hàng hóa là bắt buộc.';
    if (f.name.trim().length > 255) return 'Tên hàng hóa tối đa 255 ký tự.';
    if (changed('minTickStep') && !isPositiveNum(f.minTickStep)) {
      return 'Bước giá tối thiểu phải là số lớn hơn 0.';
    }
    if (changed('priceQuoteUnit') && !isPositiveNum(f.priceQuoteUnit)) {
      return 'Đơn vị yết giá phải là số lớn hơn 0.';
    }
    if (changed('marginOrig') && !isPositiveNum(f.marginOrig)) {
      return 'Ký quỹ (nguyên tệ) phải là số lớn hơn 0.';
    }
    if (changed('lot') && !isPositiveInt(f.lot)) return 'Lô phải là số nguyên dương.';
    if (changed('minQty') && !isPositiveInt(f.minQty)) return 'KL tối thiểu phải là số nguyên dương.';
    if (changed('commodityFee') && f.commodityFee.trim() && !isPositiveNum(f.commodityFee)) {
      return 'Phí hàng hóa phải là số lớn hơn 0.';
    }
    if (changed('priceLimitType') || changed('priceLimitValue')) {
      if (f.priceLimitType === 'ABSOLUTE') {
        if (!isPositiveInt(f.priceLimitValue)) {
          return 'Giá trị biên độ tuyệt đối phải là số nguyên dương.';
        }
      } else if (!isPositiveNum(f.priceLimitValue) || f.priceLimitValue.split('.')[1]?.length > 1) {
        return 'Giá trị biên độ tương đối phải lớn hơn 0 và tối đa 1 chữ số thập phân (ví dụ 0.05).';
      }
    }
    if (changed('expirationMonths') && f.expirationMonths.trim() && !EXPIRY_MONTHS_RE.test(f.expirationMonths)) {
      return 'Các tháng đến hạn phải là danh sách số 1..12 ngăn cách bằng dấu "," (ví dụ 3,6,9,12).';
    }
    if (changed('tradingHours') && f.tradingHours.trim() && !TRADING_HOURS_RE.test(f.tradingHours)) {
      return 'Giờ giao dịch sai định dạng HH:MM-HH:MM;HH:MM-HH:MM.';
    }
    if (changed('notes') && f.notes.length > 4000) return 'Ghi chú tối đa 4000 ký tự.';
    if (changed('countryCode') && f.countryCode.trim().length > 10) {
      return 'Mã quốc gia tối đa 10 ký tự (ví dụ VN-HN).';
    }
    return null;
  };

  /**
   * Sau 409 (chế độ SỬA): nạp lại `version_id` của dòng để lần bấm "Chấp nhận" sau
   * dùng version MỚI — nếu không, modal kẹt 409 mãi (lesson 09-37).
   */
  const refreshVersion = async (code: string) => {
    try {
      const fresh = await getCommodity(code, undefined);
      setForm((f) => (f && f.mode === 'edit' && f.code === code ? { ...f, versionId: fresh.version_id } : f));
    } catch {
      /* dòng đã bị xoá ⇒ để người dùng tự xử lý */
    }
    void load();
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
      const payload = {
        commodity_name: form.name.trim(),
        commodity_group: form.group,
        exchange: form.exchange,
        country_code: form.countryCode.trim(),
        min_tick_step: form.minTickStep.trim(),
        contract_size: form.contractSize.trim(),
        contract_unit: form.contractUnit.trim(),
        lot: Number(form.lot),
        min_qty: Number(form.minQty),
        price_quote_desc: form.priceQuoteDesc.trim(),
        price_quote_unit: form.priceQuoteUnit.trim(),
        expiration_months: form.expirationMonths.trim(),
        margin_original_currency: form.marginOrig.trim(),
        currency_code: form.currencyCode,
        commodity_fee: form.commodityFee.trim(),
        status: form.status,
        price_limit_type: form.priceLimitType,
        price_limit_value: form.priceLimitValue.trim(),
        trading_hours: form.tradingHours.trim(),
        notes: form.notes.trim(),
      };
      const code = form.code.trim();
      if (form.mode === 'create') {
        // KHÔNG gửi version_id ⇒ server tạo dòng mới ⇒ 201.
        await saveCommodity(code, payload, undefined);
        setForm(null);
        setMessage({ text: `Đã tạo hàng hóa ${code}.`, type: 'success' });
      } else {
        await saveCommodity(code, { ...payload, version_id: form.versionId! }, undefined);
        setForm(null);
        setMessage({ text: `Đã cập nhật hàng hóa ${code}.`, type: 'success' });
      }
      await load();
    } catch (err2) {
      if (err2 instanceof UsersApiError && err2.httpStatus === 409) {
        // FDS §10.3: 409 ở modal là trạng thái CHẶN (không phải lỗi người dùng)
        // ⇒ banner vàng, không đỏ; modal giữ mở để user thấy lý do.
        setFormErr({
          text: err2.message || 'Dữ liệu đã thay đổi, đang tải lại...',
          kind: 'warn',
        });
        if (form.mode === 'edit') void refreshVersion(form.code.trim());
        return;
      }
      setFormErr({ text: errText(err2), kind: 'error' });
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (c: CommodityConfig) => {
    if (!window.confirm(`Xoá hàng hóa "${c.commodity_code}"?`)) return;
    setDeletingCode(c.commodity_code);
    setMessage(null);
    try {
      await deleteCommodity(c.commodity_code, c.version_id, undefined);
      setMessage({ text: `Đã xoá hàng hóa ${c.commodity_code}.`, type: 'success' });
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
      const blob = await exportCommoditiesCsv();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'hang-hoa.csv';
      a.click();
      URL.revokeObjectURL(url);
      setMessage({ text: 'Đã kết xuất danh sách hàng hóa.', type: 'success' });
    } catch (err) {
      reportError(err);
    } finally {
      setExporting(false);
    }
  };

  const needle = (s: string) => (s ?? '').trim().toLowerCase();
  const filtered = rows.filter(
    (c) =>
      needle(c.commodity_code).includes(needle(filters.code)) &&
      needle(c.commodity_name).includes(needle(filters.name)) &&
      groupLabel(c.commodity_group).toLowerCase().includes(needle(filters.group)) &&
      needle(c.exchange).includes(needle(filters.exchange)) &&
      needle(c.country_code).includes(needle(filters.country)) &&
      needle(c.min_tick_step).includes(needle(filters.tick)) &&
      needle(c.contract_size).includes(needle(filters.size)) &&
      needle(c.contract_unit).includes(needle(filters.unit)) &&
      needle(String(c.lot)).includes(needle(filters.lot)) &&
      needle(String(c.min_qty)).includes(needle(filters.minQty)) &&
      needle(c.price_quote_desc).includes(needle(filters.quoteDesc)) &&
      needle(c.price_quote_unit).includes(needle(filters.quoteUnit)) &&
      needle(c.expiration_months).includes(needle(filters.months)) &&
      needle(c.margin_original_currency).includes(needle(filters.margin)) &&
      needle(c.margin_vnd).includes(needle(filters.marginVnd)) &&
      needle(c.currency_code).includes(needle(filters.currency)) &&
      needle(c.commodity_fee).includes(needle(filters.fee)) &&
      statusLabel(c.status).toLowerCase().includes(needle(filters.status)),
  );

  const filterCell = (
    field: keyof typeof filters,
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
            <span className="bo-sub-sm">Thông Tin Hàng Hóa - Hợp Đồng</span>
          </div>
          <h1 className="bo-title">HÀNG HÓA (HDSD 2.2.8)</h1>
          <p className="bo-sub-sm">
            Danh mục hàng hóa niêm yết.{' '}
            <span className="bo-cur">Ký quỹ VND do hệ thống tính</span> theo tỷ giá quy đổi, có khóa lạc quan khi lưu.
          </p>
        </div>
      </div>

      <div className="bo-tabs">
        <button
          type="button"
          onClick={() => setTab('commodities')}
          className={tab === 'commodities' ? 'bo-tab active' : 'bo-tab'}
        >
          Hàng hóa
        </button>
        <button
          type="button"
          onClick={() => setTab('contracts')}
          className={tab === 'contracts' ? 'bo-tab active' : 'bo-tab'}
        >
          Hợp đồng
        </button>
      </div>

      {tab === 'contracts' ? (
        <ContractsTab commodities={rows} />
      ) : (
        <>
      {message && (
        <div role="alert" className={bannerClass}>
          {message.text}
        </div>
      )}

      <div className="bo-header-row">
        <div className="bo-h2">BẢNG HÀNG HÓA</div>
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
              <th>Tên hàng hóa</th>
              <th>Nhóm</th>
              <th>Sở GD</th>
              <th>Mã quốc gia</th>
              <th>Bước giá</th>
              <th>Độ lớn HĐ</th>
              <th>ĐV HĐ</th>
              <th>Lô</th>
              <th>KL tối thiểu</th>
              <th>Diễn giải ĐV giá</th>
              <th>ĐV yết giá</th>
              <th>Tháng đến hạn</th>
              <th>Ký quỹ gốc</th>
              <th>Ký quỹ VND</th>
              <th>Tiền tệ</th>
              <th>Phí</th>
              <th>Trạng thái</th>
            </tr>
            <tr>
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('code', 'mã')}
              {filterCell('name', 'tên hàng hóa')}
              {filterCell('group', 'nhóm hàng hóa')}
              {filterCell('exchange', 'sở giao dịch')}
              {filterCell('country', 'mã quốc gia')}
              {filterCell('tick', 'bước giá')}
              {filterCell('size', 'độ lớn hợp đồng')}
              {filterCell('unit', 'đơn vị hợp đồng')}
              {filterCell('lot', 'lô')}
              {filterCell('minQty', 'KL tối thiểu')}
              {filterCell('quoteDesc', 'diễn giải đơn vị yết giá')}
              {filterCell('quoteUnit', 'đơn vị yết giá')}
              {filterCell('months', 'các tháng đến hạn')}
              {filterCell('margin', 'ký quỹ nguyên tệ')}
              {filterCell('marginVnd', 'ký quỹ VND')}
              {filterCell('currency', 'tiền tệ')}
              {filterCell('fee', 'phí hàng hóa')}
              {filterCell('status', 'trạng thái')}
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={19} className="bo-empty">
                  Đang tải dữ liệu từ máy chủ...
                </td>
              </tr>
            )}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={19} className="bo-empty">
                  Chưa khai báo hàng hóa nào.
                </td>
              </tr>
            )}
            {!loading && rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={19} className="bo-empty">
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {!loading &&
              filtered.map((c) => (
                <tr key={c.commodity_code}>
                  <td>
                    <div className="bo-row">
                      <button
                        onClick={() => openEdit(c)}
                        aria-label={`Sửa ${c.commodity_code}`}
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
                        onClick={() => void handleDelete(c)}
                        disabled={deletingCode === c.commodity_code}
                        aria-label={`Xoá ${c.commodity_code}`}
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
                  <td className="bo-code-primary">{c.commodity_code}</td>
                  <td className="strong">{c.commodity_name || '—'}</td>
                  <td className="muted">{groupLabel(c.commodity_group)}</td>
                  <td className="muted">{c.exchange || '—'}</td>
                  <td className="muted">{c.country_code || '—'}</td>
                  <td className="num">{c.min_tick_step}</td>
                  <td className="muted">{c.contract_size || '—'}</td>
                  <td className="muted">{c.contract_unit || '—'}</td>
                  <td className="num">{c.lot}</td>
                  <td className="num">{c.min_qty}</td>
                  <td className="muted">{c.price_quote_desc || '—'}</td>
                  <td className="num">{c.price_quote_unit}</td>
                  <td className="muted">{c.expiration_months || '—'}</td>
                  <td className="num">{fmtMoney(c.margin_original_currency)}</td>
                  <td className="num">{fmtMoney(c.margin_vnd)}</td>
                  <td className="muted">{c.currency_code || '—'}</td>
                  <td className="num">{fmtMoney(c.commodity_fee)}</td>
                  <td className="muted">{statusLabel(c.status)}</td>
                </tr>
              ))}
          </tbody>
        </table>
      </div>

      {!loading && rows.length > 0 && (
        <div className="bo-right bo-sub-sm">Tổng: {filtered.length} hàng hóa</div>
      )}

      {form && (
        <div className="modal-overlay">
          {/* 22 field lưới 4 cột: `.modal-card` mặc định 28rem ⇒ chỉ 2 cột ⇒
              mở rộng (layout, không phải màu) + cuộn nội bộ cho form cao. */}
          <div className="modal-card" style={{ maxWidth: '960px', maxHeight: '88vh', overflowY: 'auto' }}>
            <h3 className="bo-h4">
              {form.mode === 'create' ? 'Thêm mới thông tin hàng hóa' : 'Sửa thông tin hàng hóa'}
            </h3>

            <form onSubmit={handleSubmit} className="bo-stack-sm">
              <div className="bo-grid4">
                <div>
                  <label htmlFor="cg-code" className="bo-label">
                    Mã hàng hóa (*)
                  </label>
                  <input
                    id="cg-code"
                    className="bo-field"
                    value={form.code}
                    onChange={(e) => setForm({ ...form, code: e.target.value })}
                    disabled={form.mode === 'edit'}
                    autoFocus={form.mode === 'create'}
                    required
                    placeholder="VD: ZLE"
                  />
                </div>
                <div>
                  <label htmlFor="cg-name" className="bo-label">
                    Tên hàng hóa (*)
                  </label>
                  <input
                    id="cg-name"
                    className="bo-field"
                    value={form.name}
                    onChange={(e) => setForm({ ...form, name: e.target.value })}
                    required
                    maxLength={255}
                    placeholder="VD: Dầu đậu tương"
                  />
                </div>
                <div>
                  <label htmlFor="cg-group" className="bo-label">
                    Nhóm hàng hóá (*)
                  </label>
                  <select
                    id="cg-group"
                    className="bo-field"
                    value={form.group}
                    onChange={(e) => setForm({ ...form, group: e.target.value })}
                    required
                  >
                    {COMMODITY_GROUPS.map((g) => (
                      <option key={g.value} value={g.value}>
                        {g.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="cg-exchange" className="bo-label">
                    Sở giao dịch (*)
                  </label>
                  <select
                    id="cg-exchange"
                    className="bo-field"
                    value={form.exchange}
                    onChange={(e) => setForm({ ...form, exchange: e.target.value })}
                    required
                  >
                    {COMMODITY_EXCHANGES.map((x) => (
                      <option key={x} value={x}>
                        {x}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label htmlFor="cg-country" className="bo-label">
                    Mã quốc gia
                  </label>
                  <input
                    id="cg-country"
                    className="bo-field"
                    value={form.countryCode}
                    onChange={(e) => setForm({ ...form, countryCode: e.target.value })}
                    maxLength={10}
                    placeholder="VD: VN-HN"
                  />
                </div>
                <div>
                  <label htmlFor="cg-tick" className="bo-label">
                    Bước giá tối thiểu (*)
                  </label>
                  <input
                    id="cg-tick"
                    className="bo-field tabular-nums"
                    value={form.minTickStep}
                    onChange={(e) => setForm({ ...form, minTickStep: e.target.value })}
                    required
                    placeholder="0.0001"
                  />
                </div>
                <div>
                  <label htmlFor="cg-size" className="bo-label">
                    Độ lớn hợp đồng
                  </label>
                  <input
                    id="cg-size"
                    className="bo-field"
                    value={form.contractSize}
                    onChange={(e) => setForm({ ...form, contractSize: e.target.value })}
                    maxLength={100}
                    placeholder="VD: 5000 giạ/Lot"
                  />
                </div>
                <div>
                  <label htmlFor="cg-unit" className="bo-label">
                    Đơn vị hợp đồng
                  </label>
                  <input
                    id="cg-unit"
                    className="bo-field"
                    value={form.contractUnit}
                    onChange={(e) => setForm({ ...form, contractUnit: e.target.value })}
                    maxLength={50}
                    placeholder="VD: Ton"
                  />
                </div>

                <div>
                  <label htmlFor="cg-lot" className="bo-label">
                    Lô (*)
                  </label>
                  <input
                    id="cg-lot"
                    className="bo-field tabular-nums"
                    value={form.lot}
                    onChange={(e) => setForm({ ...form, lot: e.target.value })}
                    required
                    inputMode="numeric"
                  />
                </div>
                <div>
                  <label htmlFor="cg-minqty" className="bo-label">
                    KL tối thiểu (*)
                  </label>
                  <input
                    id="cg-minqty"
                    className="bo-field tabular-nums"
                    value={form.minQty}
                    onChange={(e) => setForm({ ...form, minQty: e.target.value })}
                    required
                    inputMode="numeric"
                  />
                </div>
                <div>
                  <label htmlFor="cg-qdesc" className="bo-label">
                    Diễn giải đơn vị yết giá
                  </label>
                  <input
                    id="cg-qdesc"
                    className="bo-field"
                    value={form.priceQuoteDesc}
                    onChange={(e) => setForm({ ...form, priceQuoteDesc: e.target.value })}
                    placeholder="VD: Cent/giạ"
                  />
                </div>
                <div>
                  <label htmlFor="cg-qunit" className="bo-label">
                    Đơn vị yết giá (*)
                  </label>
                  <input
                    id="cg-qunit"
                    className="bo-field tabular-nums"
                    value={form.priceQuoteUnit}
                    onChange={(e) => setForm({ ...form, priceQuoteUnit: e.target.value })}
                    required
                    placeholder="1.0000"
                  />
                </div>

                <div>
                  <label htmlFor="cg-months" className="bo-label">
                    Các tháng đến hạn
                  </label>
                  <input
                    id="cg-months"
                    className="bo-field"
                    value={form.expirationMonths}
                    onChange={(e) => setForm({ ...form, expirationMonths: e.target.value })}
                    placeholder="3,6,9,12"
                  />
                </div>
                <div>
                  <label htmlFor="cg-margin" className="bo-label">
                    Ký quỹ (nguyên tệ) (*)
                  </label>
                  <input
                    id="cg-margin"
                    className="bo-field tabular-nums"
                    value={form.marginOrig}
                    onChange={(e) => setForm({ ...form, marginOrig: e.target.value })}
                    required
                    placeholder="100.0000"
                  />
                </div>
                <div>
                  <label htmlFor="cg-marginvnd" className="bo-label">
                    Ký quỹ (VND)
                  </label>
                  <input
                    id="cg-marginvnd"
                    className="bo-field tabular-nums"
                    value={form.marginVnd}
                    onChange={() => undefined}
                    readOnly
                    disabled
                    title="Hệ thống tính = ký quỹ nguyên tệ × tỷ giá quy đổi"
                  />
                </div>
                <div>
                  <label htmlFor="cg-currency" className="bo-label">
                    Tiền tệ (*)
                  </label>
                  <select
                    id="cg-currency"
                    className="bo-field"
                    value={form.currencyCode}
                    onChange={(e) => setForm({ ...form, currencyCode: e.target.value })}
                    required
                  >
                    {COMMODITY_CURRENCIES.map((c) => (
                      <option key={c.value} value={c.value}>
                        {c.label}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label htmlFor="cg-fee" className="bo-label">
                    Phí hàng hóa
                  </label>
                  <input
                    id="cg-fee"
                    className="bo-field tabular-nums"
                    value={form.commodityFee}
                    onChange={(e) => setForm({ ...form, commodityFee: e.target.value })}
                    placeholder="0.0000"
                  />
                </div>
                <div>
                  <label htmlFor="cg-status" className="bo-label">
                    Trạng thái hàng hóa (*)
                  </label>
                  <select
                    id="cg-status"
                    className="bo-field"
                    value={form.status}
                    onChange={(e) => setForm({ ...form, status: e.target.value })}
                    required
                  >
                    {COMMODITY_STATUSES.map((s) => (
                      <option key={s.value} value={s.value}>
                        {s.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="cg-limittype" className="bo-label">
                    Loại biên độ (*)
                  </label>
                  <select
                    id="cg-limittype"
                    className="bo-field"
                    value={form.priceLimitType}
                    onChange={(e) => setForm({ ...form, priceLimitType: e.target.value })}
                    required
                  >
                    {PRICE_LIMIT_TYPES.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="cg-limitvalue" className="bo-label">
                    Giá trị biên độ (*)
                  </label>
                  <input
                    id="cg-limitvalue"
                    className="bo-field tabular-nums"
                    value={form.priceLimitValue}
                    onChange={(e) => setForm({ ...form, priceLimitValue: e.target.value })}
                    required
                    placeholder="500 (tuyệt đối) hoặc 0.05 (tương đối)"
                  />
                </div>

                <div>
                  <label htmlFor="cg-hours" className="bo-label">
                    Giờ giao dịch
                  </label>
                  <input
                    id="cg-hours"
                    className="bo-field"
                    value={form.tradingHours}
                    onChange={(e) => setForm({ ...form, tradingHours: e.target.value })}
                    placeholder="08:30-15:00;16:00-17:00"
                  />
                </div>
                <div className="span-all">
                  <label htmlFor="cg-notes" className="bo-label">
                    Ghi chú
                  </label>
                  <textarea
                    id="cg-notes"
                    className="bo-field"
                    value={form.notes}
                    onChange={(e) => setForm({ ...form, notes: e.target.value })}
                    rows={3}
                    maxLength={4000}
                    style={{ resize: 'vertical' }}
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
        </>
      )}
    </div>
  );
}
