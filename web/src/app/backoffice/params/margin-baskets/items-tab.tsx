'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listContracts,
  saveMarginBasket,
  exportMarginBasketItemsCsv,
  errText,
  UsersApiError,
  type MarginRatioBasket,
  type MarginRatioBasketItem,
  type ContractConfig,
} from '@/lib/paramsApi';

/**
 * 09-41 — tab thứ 2 "Hợp đồng ký quỹ" của `/backoffice/params/margin-baskets`.
 *
 * Dòng hợp đồng ký quỹ **thuộc rổ** ⇒ ghi **qua PUT của rổ** (D6): mỗi lần
 * lưu gửi **mảng items đầy đủ** của rổ (server thay toàn bộ trong 1 tx, bump
 * version của rổ ⇒ 2 người sửa cùng rổ thì người thứ 2 nhận 409).
 *
 * Danh sách = **flatten** `items` của mọi rổ (client-side, không API join) —
 * `ListMarginBaskets` đã nạp kèm items.
 *
 * Bộ khung house FDS v2.0: 0 hex, `.bo-table` + ô lọc dưới header, modal lưới
 * 4 cột (`.bo-grid4` + `maxWidth 960px`), 409 ⇒ banner vàng.
 */

type Row = MarginRatioBasketItem & { basketId: string; basketCode: string; basketName: string };

/** Dòng hợp đồng ký quỹ gửi lên server (id do server sinh). */
type ItemInput = {
  contract_code: string;
  individual_margin_ratio_pct: string;
  corporate_margin_ratio_pct: string;
};

type Message = { text: string; type: 'success' | 'error' | 'warn' };

type Form = {
  mode: 'create' | 'edit';
  basketId: string;
  contractCode: string;
  individualPct: string;
  corporatePct: string;
};

export default function ItemsTab({
  baskets,
  onChanged,
}: {
  baskets: MarginRatioBasket[];
  onChanged: () => void | Promise<void>;
}) {
  const [contracts, setContracts] = useState<ContractConfig[]>([]);
  const [message, setMessage] = useState<Message | null>(null);
  const [filters, setFilters] = useState({ basket: '', contract: '', individual: '', corporate: '' });
  const [form, setForm] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<{ text: string; kind: 'error' | 'warn' } | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [exporting, setExporting] = useState(false);
  const [reloading, setReloading] = useState(false);

  /** Nạp danh sách hợp đồng (dùng cho select "Mã Hợp đồng"). */
  const loadContracts = async () => {
    const list = await listContracts(undefined);
    setContracts(list);
  };

  useEffect(() => {
    let alive = true;
    void loadContracts()
      .catch((err) => {
        if (alive) setMessage({ text: errText(err), type: 'error' });
      });
    return () => {
      alive = false;
    };
  }, []);

  /** FDS §10.3 — 409 ở cấp trang ⇒ vàng, tự ẩn 3s. */
  useEffect(() => {
    if (message?.type !== 'warn') return;
    const t = setTimeout(() => setMessage(null), 3000);
    return () => clearTimeout(t);
  }, [message]);

  const rows: Row[] = baskets.flatMap((b) =>
    (b.items ?? []).map((it) => ({
      ...it,
      basketId: b.id,
      basketCode: b.basket_code,
      basketName: b.basket_name,
    })),
  );

  const basketOf = (id: string) => baskets.find((b) => b.id === id);

  const openCreate = () => {
    setFormErr(null);
    setForm({
      mode: 'create',
      basketId: baskets[0]?.id ?? '',
      contractCode: contracts[0]?.contract_code ?? '',
      individualPct: '100',
      corporatePct: '100',
    });
  };

  const openEdit = (row: Row) => {
    setFormErr(null);
    setForm({
      mode: 'edit',
      basketId: row.basketId,
      contractCode: row.contract_code,
      individualPct: row.individual_margin_ratio_pct,
      corporatePct: row.corporate_margin_ratio_pct,
    });
  };

  /** Validate client — số nguyên dương, tối đa 3 số (server vẫn là thẩm quyền). */
  const validateForm = (f: Form): string | null => {
    if (!f.basketId) return 'Mã rổ là bắt buộc.';
    if (!f.contractCode) return 'Mã Hợp đồng là bắt buộc.';
    for (const [label, val] of [
      ['Hệ số ký quỹ cá nhân', f.individualPct],
      ['Hệ số ký quỹ tổ chức', f.corporatePct],
    ] as const) {
      if (!/^[0-9]{1,3}$/.test(val.trim())) {
        return `${label} phải là số nguyên dương, tối đa 3 số (1..999).`;
      }
    }
    return null;
  };

  /** Ghi 1 dòng: thay toàn bộ items của rổ (server thay trong 1 tx). */
  const saveItems = async (basketId: string, items: ItemInput[], versionId: string) => {
    await saveMarginBasket(
      basketId,
      {
        items: items.map((it) => ({
          contract_code: it.contract_code,
          individual_margin_ratio_pct: it.individual_margin_ratio_pct,
          corporate_margin_ratio_pct: it.corporate_margin_ratio_pct,
        })),
        version_id: versionId,
      },
      undefined,
    );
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
      const basket = basketOf(form.basketId);
      if (!basket) {
        setFormErr({ text: 'Mã rổ không tồn tại.', kind: 'error' });
        return;
      }
      const current = (basket.items ?? []).filter((it) => it.contract_code !== form.contractCode);
      if (form.mode === 'create' && (basket.items ?? []).some((it) => it.contract_code === form.contractCode)) {
        setFormErr({ text: 'Mã hợp đồng đã có trong rổ này.', kind: 'error' });
        return;
      }
      const next = [
        ...current.map((it) => ({
          contract_code: it.contract_code,
          individual_margin_ratio_pct: it.individual_margin_ratio_pct,
          corporate_margin_ratio_pct: it.corporate_margin_ratio_pct,
        })),
        {
          contract_code: form.contractCode,
          individual_margin_ratio_pct: form.individualPct.trim(),
          corporate_margin_ratio_pct: form.corporatePct.trim(),
        },
      ];
      await saveItems(basket.id, next, basket.version_id);
      setForm(null);
      setMessage({ text: 'Đã lưu dòng hợp đồng ký quỹ.', type: 'success' });
      await onChanged();
    } catch (err2) {
      if (err2 instanceof UsersApiError && err2.httpStatus === 409) {
        setFormErr({ text: err2.message || 'Dữ liệu đã thay đổi, đang tải lại...', kind: 'warn' });
        await onChanged();
        return;
      }
      setFormErr({ text: errText(err2), kind: 'error' });
    } finally {
      setSubmitting(false);
    }
  };

  /** Xoá 1 dòng: bỏ khỏi mảng rồi gửi lại. */
  const handleDelete = async (row: Row) => {
    if (!window.confirm(`Xoá hợp đồng ký quỹ "${row.contract_code}" khỏi rổ ${row.basketCode}?`)) return;
    setMessage(null);
    const basket = basketOf(row.basketId);
    if (!basket) {
      setMessage({ text: 'Không tìm thấy rổ.', type: 'error' });
      return;
    }
    try {
      const next = (basket.items ?? [])
        .filter((it) => it.contract_code !== row.contract_code)
        .map((it) => ({
          contract_code: it.contract_code,
          individual_margin_ratio_pct: it.individual_margin_ratio_pct,
          corporate_margin_ratio_pct: it.corporate_margin_ratio_pct,
        }));
      await saveItems(basket.id, next, basket.version_id);
      setMessage({ text: 'Đã xoá dòng hợp đồng ký quỹ.', type: 'success' });
      await onChanged();
    } catch (err) {
      if (err instanceof UsersApiError && err.httpStatus === 409) {
        setMessage({ text: err.message || 'Dữ liệu đã thay đổi, đang tải lại...', type: 'warn' });
        await onChanged();
        return;
      }
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  /** Nút "Tải lại" — nạp lại hợp đồng + danh sách rổ (tab 1). */
  const handleReload = async () => {
    setReloading(true);
    setMessage(null);
    try {
      await loadContracts();
      await onChanged();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setReloading(false);
    }
  };

  const handleExport = async () => {
    setExporting(true);
    setMessage(null);
    try {
      const blob = await exportMarginBasketItemsCsv();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'hop-dong-ky-quy.csv';
      a.click();
      URL.revokeObjectURL(url);
      setMessage({ text: 'Đã kết xuất danh sách hợp đồng ký quỹ.', type: 'success' });
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setExporting(false);
    }
  };

  const needle = (s: string | null | undefined) => (s ?? '').trim().toLowerCase();
  const filtered = rows.filter(
    (r) =>
      needle(r.basketCode).includes(needle(filters.basket)) &&
      needle(r.contract_code).includes(needle(filters.contract)) &&
      needle(r.individual_margin_ratio_pct).includes(needle(filters.individual)) &&
      needle(r.corporate_margin_ratio_pct).includes(needle(filters.corporate)),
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
      {message && (
        <div role="alert" className={bannerClass}>
          {message.text}
        </div>
      )}

      <div className="bo-header-row">
        <div className="bo-h2">BẢNG HỢP ĐỒNG KÝ QUỸ</div>
        <div className="bo-row">
          <button onClick={openCreate} className="bo-btn is-primary is-lg" disabled={baskets.length === 0}>
            Thêm mới
          </button>
          <button
            onClick={() => void handleExport()}
            disabled={exporting}
            className="bo-btn is-ghost"
          >
            {exporting ? 'Đang kết xuất...' : 'Kết xuất'}
          </button>
          <button
            onClick={() => void handleReload()}
            disabled={reloading}
            className="bo-btn is-ghost"
          >
            {reloading ? 'Đang tải...' : 'Tải lại'}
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
              <th>Mã Hợp đồng</th>
              <th>Hệ số ký quỹ cá nhân (%)</th>
              <th>Hệ số ký quỹ tổ chức (%)</th>
            </tr>
            <tr>
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('basket', 'mã rổ')}
              {/* cột "Tên rổ" KHÔNG lọc ⇒ 1 ô rỗng để hàng ô lọc KHỚP số cột
                  (fix 09-42 phát hiện lệch 1 ô ⇒ filter lệch sang cột bên cạnh) */}
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('contract', 'mã hợp đồng')}
              {filterCell('individual', 'hệ số ký quỹ cá nhân')}
              {filterCell('corporate', 'hệ số ký quỹ tổ chức')}
            </tr>
          </thead>
          <tbody>
            {rows.length === 0 && (
              <tr>
                <td colSpan={7} className="bo-empty">
                  Chưa có hợp đồng ký quỹ nào.
                </td>
              </tr>
            )}
            {rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={7} className="bo-empty">
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {filtered.map((r) => (
              <tr key={`${r.basketId}-${r.contract_code}`}>
                <td>
                  <div className="bo-row">
                    <button
                      onClick={() => openEdit(r)}
                      aria-label={`Sửa ${r.contract_code}`}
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
                      aria-label={`Xoá ${r.contract_code}`}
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
                <td className="bo-code-primary">{r.basketCode}</td>
                <td className="muted">{r.basketName || '—'}</td>
                <td className="strong">{r.contract_code}</td>
                <td className="num">{r.individual_margin_ratio_pct}</td>
                <td className="num">{r.corporate_margin_ratio_pct}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {rows.length > 0 && (
        <div className="bo-right bo-sub-sm">Tổng: {filtered.length} hợp đồng ký quỹ</div>
      )}

      {form && (
        <div className="modal-overlay">
          <div className="modal-card" style={{ maxWidth: '960px', maxHeight: '88vh', overflowY: 'auto' }}>
            <h3 className="bo-h4">
              {form.mode === 'create' ? 'Thêm dòng hợp đồng ký quỹ' : 'Sửa dòng hợp đồng ký quỹ'}
            </h3>

            <form onSubmit={handleSubmit} className="bo-stack-sm">
              <div className="bo-grid4">
                <div>
                  <label htmlFor="mi-basket" className="bo-label">
                    Mã rổ (*)
                  </label>
                  <select
                    id="mi-basket"
                    className="bo-field"
                    value={form.basketId}
                    onChange={(e) => setForm({ ...form, basketId: e.target.value })}
                    disabled={form.mode === 'edit'}
                    required
                  >
                    {baskets.map((b) => (
                      <option key={b.id} value={b.id}>
                        {b.basket_code} - {b.basket_name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="mi-contract" className="bo-label">
                    Mã Hợp đồng (*)
                  </label>
                  <select
                    id="mi-contract"
                    className="bo-field"
                    value={form.contractCode}
                    onChange={(e) => setForm({ ...form, contractCode: e.target.value })}
                    disabled={form.mode === 'edit'}
                    required
                  >
                    {contracts.map((c) => (
                      <option key={c.contract_code} value={c.contract_code}>
                        {c.contract_code} - {c.contract_name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="mi-indi" className="bo-label">
                    Hệ số ký quỹ cá nhân (%) (*)
                  </label>
                  <input
                    id="mi-indi"
                    className="bo-field tabular-nums"
                    value={form.individualPct}
                    onChange={(e) => setForm({ ...form, individualPct: e.target.value })}
                    required
                    inputMode="numeric"
                    placeholder="VD: 15"
                  />
                </div>
                <div>
                  <label htmlFor="mi-corp" className="bo-label">
                    Hệ số ký quỹ tổ chức (%) (*)
                  </label>
                  <input
                    id="mi-corp"
                    className="bo-field tabular-nums"
                    value={form.corporatePct}
                    onChange={(e) => setForm({ ...form, corporatePct: e.target.value })}
                    required
                    inputMode="numeric"
                    placeholder="VD: 12"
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
    </div>
  );
}
