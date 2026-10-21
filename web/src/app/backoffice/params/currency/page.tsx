'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  getFXRate,
  listFXRates,
  saveFXRate,
  deleteFXRate,
  exportFXRatesCsv,
  errText,
  fmtMoney,
  toMoney4,
  UsersApiError,
  type CurrencyExchangeRate,
} from '@/lib/paramsApi';

/**
 * 09-33 — màn Tỷ giá quy đổi đọc `currency_exchange_rates` trên PostgreSQL.
 * 09-37 — **chuẩn hoá style theo FDS v2.0**: bỏ hết inline style/hex ⇒ dùng
 * class house `.bo-*` + token của `web/src/app/globals.css` (spec:
 * `docs/fcom-design-system-guidelines.md`; xem `LRN-2026-0024`).
 *
 * Dựng lại theo hình: 6 cột (`Thao tác | Nguyên tệ | Tỷ giá quy đổi | Tỷ giá
 * mua | Tỷ giá bán | Trạng thái`), ô tìm kiếm dưới mỗi header (lọc client),
 * nút **Tạo mới** + **Kết xuất**, sửa qua modal 4 trường, xoá qua icon thùng rác.
 *
 * Kỷ luật tiền (Rule #1): tỷ giá là **tiền** ⇒ ô nhập giữ **chuỗi**, không ép
 * kiểu số; hiển thị qua `fmtMoney`; chuẩn hoá 4 chữ số bằng `toMoney4` trước khi
 * gửi. KHÔNG có `Number(...)`/`parseFloat(...)` ở đây. Cột số dùng class `.num`
 * (font mono + `tabular-nums` theo FDS §4.1/§10.1).
 */

/** Khớp `appsec.ValidateID` + cột `currency_code VARCHAR(10)` phía server. */
const CURRENCY_CODE_RE = /^[A-Za-z0-9_-]{1,10}$/;

/** "0" / "0.0000" ⇒ bằng 0 — so khớp chuỗi, KHÔNG ép Number (Rule #1). */
const ZERO_RE = /^0+(?:\.0+)?$/;

/** Nhãn trạng thái thật của `currency_exchange_rates.status` (ACTIVE/INACTIVE). */
function statusLabel(status: string): string {
  if (status === 'ACTIVE') return 'Đang áp dụng';
  if (status === 'INACTIVE') return 'Ngừng áp dụng';
  return status || '—';
}

function pillClass(status: string): string {
  return status === 'ACTIVE' ? 'is-ok' : 'is-muted';
}

type Message = { text: string; type: 'success' | 'error' | 'warn' };

type Form = {
  mode: 'create' | 'edit';
  code: string;
  exchange: string;
  buy: string;
  sell: string;
  versionId?: string;
};

export default function CurrencyPage() {
  const [rows, setRows] = useState<CurrencyExchangeRate[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<Message | null>(null);
  const [filters, setFilters] = useState({ code: '', exchange: '', buy: '', sell: '', status: '' });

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
      setRows(await listFXRates(undefined));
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
      const fresh = await getFXRate(code, undefined);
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
    setForm({ mode: 'create', code: '', exchange: '', buy: '', sell: '' });
  };

  const openEdit = (r: CurrencyExchangeRate) => {
    setFormErr(null);
    setForm({
      mode: 'edit',
      code: r.currency_code,
      exchange: r.exchange_rate,
      buy: r.buy_rate,
      sell: r.sell_rate,
      versionId: r.version_id,
    });
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form) return;

    const code = form.code.trim().toUpperCase();
    if (!CURRENCY_CODE_RE.test(code)) {
      setFormErr({ text: 'Mã nguyên tệ chỉ gồm chữ/số/gạch dưới/gạch ngang, tối đa 10 ký tự.', kind: 'error' });
      return;
    }
    if (form.mode === 'create' && rows.some((r) => r.currency_code === code)) {
      setFormErr({ text: 'Nguyên tệ đã tồn tại', kind: 'error' });
      return;
    }

    // Chuẩn hoá 4 chữ số bằng thao tác chuỗi; `toMoney4` ném lỗi nếu sai
    // định dạng ⇒ báo lỗi ngay, không gửi chuỗi bậy lên server.
    let exchange: string;
    let buy: string;
    let sell: string;
    try {
      exchange = toMoney4(form.exchange);
      buy = toMoney4(form.buy);
      sell = toMoney4(form.sell);
    } catch (err) {
      setFormErr({ text: errText(err), kind: 'error' });
      return;
    }
    for (const [label, v] of [
      ['Tỷ giá quy đổi', exchange],
      ['Tỷ giá mua', buy],
      ['Tỷ giá bán', sell],
    ] as const) {
      if (ZERO_RE.test(v)) {
        setFormErr({ text: `${label} phải lớn hơn 0.`, kind: 'error' });
        return;
      }
    }

    setSubmitting(true);
    setFormErr(null);
    try {
      const payload = { exchange_rate: exchange, buy_rate: buy, sell_rate: sell };
      if (form.mode === 'create') {
        // KHÔNG gửi version_id ⇒ server tạo dòng mới ⇒ 201.
        await saveFXRate(code, payload, undefined);
        setForm(null);
        setMessage({ text: `Đã tạo tỷ giá ${code}.`, type: 'success' });
      } else {
        await saveFXRate(code, { ...payload, version_id: form.versionId! }, undefined);
        setForm(null);
        setMessage({ text: `Đã cập nhật tỷ giá ${code}.`, type: 'success' });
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

  const handleDelete = async (r: CurrencyExchangeRate) => {
    if (!window.confirm(`Xoá tỷ giá "${r.currency_code}"?`)) return;
    setDeletingCode(r.currency_code);
    setMessage(null);
    try {
      await deleteFXRate(r.currency_code, r.version_id, undefined);
      setMessage({ text: `Đã xoá tỷ giá ${r.currency_code}.`, type: 'success' });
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
      const blob = await exportFXRatesCsv();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'ty-gia-nguyen-te.csv';
      a.click();
      URL.revokeObjectURL(url);
      setMessage({ text: 'Đã kết xuất tỷ giá.', type: 'success' });
    } catch (err) {
      reportError(err);
    } finally {
      setExporting(false);
    }
  };

  const needle = (s: string) => s.trim().toLowerCase();
  /** Khớp cả chuỗi thô ("25400.0000") lẫn chuỗi hiển thị ("25.400,0000"). */
  const matchesRate = (raw: string, q: string) =>
    !q || raw.toLowerCase().includes(q) || fmtMoney(raw).toLowerCase().includes(q);

  const filtered = rows.filter(
    (r) =>
      r.currency_code.toLowerCase().includes(needle(filters.code)) &&
      matchesRate(r.exchange_rate, needle(filters.exchange)) &&
      matchesRate(r.buy_rate, needle(filters.buy)) &&
      matchesRate(r.sell_rate, needle(filters.sell)) &&
      statusLabel(r.status).toLowerCase().includes(needle(filters.status)),
  );

  const filterCell = (
    field: 'code' | 'exchange' | 'buy' | 'sell' | 'status',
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
            <span className="bo-sub-sm">Tỷ Giá Quy Đổi</span>
          </div>
          <h1 className="bo-title">TỶ GIÁ QUY ĐỔI NGOẠI TỆ (HDSD 2.2.6)</h1>
          <p className="bo-sub-sm">
            Tỷ giá quy đổi sang VND dùng cho ký quỹ và báo cáo.{' '}
            <span className="bo-cur">Tiền: nhập và hiển thị dạng chuỗi 4 chữ số</span>, có khóa lạc quan
            khi lưu.
          </p>
        </div>
      </div>

      {message && (
        <div role="alert" className={bannerClass}>
          {message.text}
        </div>
      )}

      <div className="bo-header-row">
        <div className="bo-h2">BẢNG TỶ GIÁ</div>
        <div className="bo-row">
          <button onClick={openCreate} className="bo-btn is-primary is-lg">
            Tạo mới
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
              <th>Nguyên tệ</th>
              <th>Tỷ giá quy đổi</th>
              <th>Tỷ giá mua</th>
              <th>Tỷ giá bán</th>
              <th>Trạng thái</th>
            </tr>
            <tr>
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('code', 'nguyên tệ')}
              {filterCell('exchange', 'tỷ giá quy đổi')}
              {filterCell('buy', 'tỷ giá mua')}
              {filterCell('sell', 'tỷ giá bán')}
              {filterCell('status', 'trạng thái')}
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={6} className="bo-empty">
                  Đang tải dữ liệu từ máy chủ...
                </td>
              </tr>
            )}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={6} className="bo-empty">
                  Chưa khai báo tỷ giá nào.
                </td>
              </tr>
            )}
            {!loading && rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={6} className="bo-empty">
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {!loading &&
              filtered.map((r) => (
                <tr key={r.currency_code}>
                  <td>
                    <div className="bo-row">
                      <button
                        onClick={() => openEdit(r)}
                        aria-label={`Sửa ${r.currency_code}`}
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
                        disabled={deletingCode === r.currency_code}
                        aria-label={`Xoá ${r.currency_code}`}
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
                  <td className="bo-code-primary">{r.currency_code}</td>
                  <td className="num">{fmtMoney(r.exchange_rate)}</td>
                  <td className="num">{fmtMoney(r.buy_rate)}</td>
                  <td className="num">{fmtMoney(r.sell_rate)}</td>
                  <td>
                    <span className={`bo-pill ${pillClass(r.status)}`}>{statusLabel(r.status)}</span>
                  </td>
                </tr>
              ))}
          </tbody>
        </table>
      </div>

      {!loading && rows.length > 0 && (
        <div className="bo-right bo-sub-sm">Tổng: {filtered.length} tỷ giá</div>
      )}

      {form && (
        <div className="modal-overlay">
          <div className="modal-card">
            <h3 className="bo-h4">
              {form.mode === 'create' ? 'Tạo tỷ giá nguyên tệ' : 'Sửa tỷ giá nguyên tệ'}
            </h3>

            <form onSubmit={handleSubmit} className="bo-stack-sm">
              <div>
                <label htmlFor="fx-code" className="bo-label">
                  Nguyên tệ (*)
                </label>
                <input
                  id="fx-code"
                  className="bo-field"
                  value={form.code}
                  onChange={(e) => setForm({ ...form, code: e.target.value })}
                  disabled={form.mode === 'edit'}
                  autoFocus={form.mode === 'create'}
                  required
                  placeholder="VD: USD"
                />
              </div>

              <div>
                <label htmlFor="fx-exchange" className="bo-label">
                  Tỷ giá quy đổi (*)
                </label>
                <input
                  id="fx-exchange"
                  className="bo-field tabular-nums"
                  value={form.exchange}
                  onChange={(e) => setForm({ ...form, exchange: e.target.value })}
                  autoFocus={form.mode === 'edit'}
                  required
                  placeholder="25400.0000"
                />
              </div>

              <div>
                <label htmlFor="fx-buy" className="bo-label">
                  Tỷ giá mua (*)
                </label>
                <input
                  id="fx-buy"
                  className="bo-field tabular-nums"
                  value={form.buy}
                  onChange={(e) => setForm({ ...form, buy: e.target.value })}
                  required
                  placeholder="25350.0000"
                />
              </div>

              <div>
                <label htmlFor="fx-sell" className="bo-label">
                  Tỷ giá bán (*)
                </label>
                <input
                  id="fx-sell"
                  className="bo-field tabular-nums"
                  value={form.sell}
                  onChange={(e) => setForm({ ...form, sell: e.target.value })}
                  required
                  placeholder="25450.0000"
                />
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
