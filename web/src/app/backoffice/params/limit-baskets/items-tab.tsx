'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listCommodities,
  listContracts,
  saveLimitBasket,
  exportLimitBasketItemsCsv,
  errText,
  UsersApiError,
  type PositionLimitBasket,
  type PositionLimitBasketItem,
  type CommodityConfig,
  type ContractConfig,
} from '@/lib/paramsApi';

/**
 * 09-42 — tab thứ 2 "Hợp đồng hạn mức" của `/backoffice/params/limit-baskets`.
 *
 * Dòng hạn mức **thuộc rổ** ⇒ ghi **qua PUT của rổ** (D6 của plan 09-42): mỗi
 * lần lưu gửi **mảng items đầy đủ** của rổ (server thay toàn bộ trong 1 tx, bump
 * version của rổ ⇒ 2 người sửa cùng rổ thì người thứ 2 nhận 409).
 *
 * Danh sách = **flatten** `items` của mọi rổ (client-side, không API join) —
 * `ListLimitBaskets` đã nạp kèm items.
 *
 * "Mã tham chiếu" **nạp theo loại tham chiếu**: `COMMODITY` ⇒ danh sách hàng
 * hóa, `CONTRACT` ⇒ danh sách hợp đồng.
 *
 * Bộ khung house FDS v2.0: 0 hex, `.bo-table` + ô lọc dưới header, modal lưới
 * 4 cột (`.bo-grid4` + `maxWidth 960px`), 409 ⇒ banner vàng.
 */

/** 2 loại tham chiếu (đặc tả). */
const REF_TYPES = [
  { value: 'COMMODITY', label: 'Theo Hàng hóa' },
  { value: 'CONTRACT', label: 'Theo Hợp đồng' },
] as const;

type RefType = (typeof REF_TYPES)[number]['value'];

const REF_TYPE_LABEL: Record<string, string> = Object.fromEntries(
  REF_TYPES.map((t) => [t.value, t.label]),
);

type Row = PositionLimitBasketItem & {
  basketId: string;
  basketCode: string;
  basketName: string;
};

/** Dòng hạn mức gửi lên server (id do server sinh, hạn mức gửi chuỗi). */
type ItemInput = {
  ref_type: RefType;
  ref_code: string;
  individual_limit: string;
  corporate_limit: string;
};

type Message = { text: string; type: 'success' | 'error' | 'warn' };

type Form = {
  mode: 'create' | 'edit';
  basketId: string;
  refType: RefType;
  refCode: string;
  individualLimit: string;
  corporateLimit: string;
};

export default function ItemsTab({
  baskets,
  onChanged,
}: {
  baskets: PositionLimitBasket[];
  onChanged: () => void | Promise<void>;
}) {
  const [commodities, setCommodities] = useState<CommodityConfig[]>([]);
  const [contracts, setContracts] = useState<ContractConfig[]>([]);
  const [message, setMessage] = useState<Message | null>(null);
  const [filters, setFilters] = useState({
    basket: '',
    refType: '',
    refCode: '',
    individual: '',
    corporate: '',
  });
  const [form, setForm] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<{ text: string; kind: 'error' | 'warn' } | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [exporting, setExporting] = useState(false);
  const [reloading, setReloading] = useState(false);

  /** Nạp danh sách hàng hóa + hợp đồng (nguồn cho select "Mã tham chiếu"). */
  const loadRefs = useCallback(async () => {
    const [comms, cts] = await Promise.all([
      listCommodities(undefined),
      listContracts(undefined),
    ]);
    setCommodities(comms);
    setContracts(cts);
  }, []);

  useEffect(() => {
    let alive = true;
    void loadRefs()
      .catch((err) => {
        if (alive) setMessage({ text: errText(err), type: 'error' });
      });
    return () => {
      alive = false;
    };
  }, [loadRefs]);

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

  /** Danh sách mã tham chiếu theo loại (COMMODITY ⇒ hàng hóa, CONTRACT ⇒ hợp đồng). */
  const refOptions = (refType: RefType): { value: string; label: string }[] =>
    refType === 'COMMODITY'
      ? commodities.map((c) => ({
          value: c.commodity_code,
          label: `${c.commodity_code} - ${c.commodity_name ?? ''}`.trim(),
        }))
      : contracts.map((c) => ({
          value: c.contract_code,
          label: `${c.contract_code} - ${c.contract_name ?? ''}`.trim(),
        }));

  const openCreate = () => {
    setFormErr(null);
    const refType: RefType = 'COMMODITY';
    setForm({
      mode: 'create',
      basketId: baskets[0]?.id ?? '',
      refType,
      refCode: refOptions(refType)[0]?.value ?? '',
      individualLimit: '100',
      corporateLimit: '500',
    });
  };

  const openEdit = (row: Row) => {
    setFormErr(null);
    setForm({
      mode: 'edit',
      basketId: row.basketId,
      refType: row.ref_type,
      refCode: row.ref_code,
      individualLimit: String(row.individual_limit),
      corporateLimit: String(row.corporate_limit),
    });
  };

  /** Nút "Xem" — mở modal read-only. */
  /** Validate client — số nguyên dương (server vẫn là thẩm quyền). */
  const validateForm = (f: Form): string | null => {
    if (!f.basketId) return 'Mã rổ là bắt buộc.';
    if (!f.refCode) return 'Mã tham chiếu là bắt buộc.';
    for (const [label, val] of [
      ['Hạn mức cá nhân', f.individualLimit],
      ['Hạn mức tổ chức', f.corporateLimit],
    ] as const) {
      if (!/^[0-9]{1,10}$/.test(val.trim())) {
        return `${label} phải là số nguyên dương.`;
      }
    }
    return null;
  };

  /** Ghi 1 dòng: thay toàn bộ items của rổ (server thay trong 1 tx). */
  const saveItems = async (basketId: string, items: ItemInput[], versionId: string) => {
    await saveLimitBasket(basketId, { items, version_id: versionId }, undefined);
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
      const current = (basket.items ?? []).filter(
        (it) => !(it.ref_type === form.refType && it.ref_code === form.refCode),
      );
      if (
        form.mode === 'create' &&
        (basket.items ?? []).some(
          (it) => it.ref_type === form.refType && it.ref_code === form.refCode,
        )
      ) {
        setFormErr({ text: 'Mã tham chiếu đã có trong rổ này.', kind: 'error' });
        return;
      }
      const next: ItemInput[] = [
        ...current.map((it) => ({
          ref_type: it.ref_type,
          ref_code: it.ref_code,
          individual_limit: String(it.individual_limit),
          corporate_limit: String(it.corporate_limit),
        })),
        {
          ref_type: form.refType,
          ref_code: form.refCode,
          individual_limit: form.individualLimit.trim(),
          corporate_limit: form.corporateLimit.trim(),
        },
      ];
      await saveItems(basket.id, next, basket.version_id);
      setForm(null);
      setMessage({ text: 'Đã lưu dòng hạn mức.', type: 'success' });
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
    if (!window.confirm(`Xoá hạn mức "${row.ref_code}" khỏi rổ ${row.basketCode}?`)) return;
    setMessage(null);
    const basket = basketOf(row.basketId);
    if (!basket) {
      setMessage({ text: 'Không tìm thấy rổ.', type: 'error' });
      return;
    }
    try {
      const next: ItemInput[] = (basket.items ?? [])
        .filter((it) => !(it.ref_type === row.ref_type && it.ref_code === row.ref_code))
        .map((it) => ({
          ref_type: it.ref_type,
          ref_code: it.ref_code,
          individual_limit: String(it.individual_limit),
          corporate_limit: String(it.corporate_limit),
        }));
      await saveItems(basket.id, next, basket.version_id);
      setMessage({ text: 'Đã xoá dòng hạn mức.', type: 'success' });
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

  /** Nút "Tải lại" — nạp lại hàng hóa + hợp đồng + danh sách rổ (tab 1). */
  const handleReload = async () => {
    setReloading(true);
    setMessage(null);
    try {
      await loadRefs();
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
      const blob = await exportLimitBasketItemsCsv();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'hop-dong-han-muc.csv';
      a.click();
      URL.revokeObjectURL(url);
      setMessage({ text: 'Đã kết xuất danh sách hợp đồng hạn mức.', type: 'success' });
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
      (REF_TYPE_LABEL[r.ref_type] ?? r.ref_type).toLowerCase().includes(needle(filters.refType)) &&
      needle(r.ref_code).includes(needle(filters.refCode)) &&
      String(r.individual_limit).includes(needle(filters.individual)) &&
      String(r.corporate_limit).includes(needle(filters.corporate)),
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
        <div className="bo-h2">BẢNG HỢP ĐỒNG HẠN MỨC</div>
        <div className="bo-row">
          <button onClick={openCreate} className="bo-btn is-primary is-lg" disabled={baskets.length === 0}>
            Thêm mới
          </button>
          <button onClick={() => void handleExport()} disabled={exporting} className="bo-btn is-ghost">
            {exporting ? 'Đang kết xuất...' : 'Kết xuất'}
          </button>
          <button onClick={() => void handleReload()} disabled={reloading} className="bo-btn is-ghost">
            {reloading ? 'Đang tải...' : 'Tải lại'}
          </button>
        </div>
      </div>

      <div className="bo-table-wrap">
        <table className="bo-table">
          <thead>
            <tr>
              <th style={{ width: 150 }}>Thao tác</th>
              <th>Mã rổ</th>
              <th>Tên rổ</th>
              <th>Loại tham chiếu</th>
              <th>Mã tham chiếu</th>
              <th>Hạn mức cá nhân</th>
              <th>Hạn mức tổ chức</th>
            </tr>
            <tr>
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('basket', 'mã rổ')}
              {/* cột "Tên rổ" KHÔNG lọc ⇒ cần 1 ô rỗng để hàng ô lọc KHỚP số cột */}
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('refType', 'loại tham chiếu')}
              {filterCell('refCode', 'mã tham chiếu')}
              {filterCell('individual', 'hạn mức cá nhân')}
              {filterCell('corporate', 'hạn mức tổ chức')}
            </tr>
          </thead>
          <tbody>
            {rows.length === 0 && (
              <tr>
                <td colSpan={8} className="bo-empty">
                  Chưa có dòng hạn mức nào.
                </td>
              </tr>
            )}
            {rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={8} className="bo-empty">
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {filtered.map((r) => (
              <tr key={`${r.basketId}-${r.ref_type}-${r.ref_code}`}>
                <td>
                  <div className="bo-row">
                    <button
                      onClick={() => openEdit(r)}
                      aria-label={`Sửa ${r.ref_code}`}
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
                      aria-label={`Xoá ${r.ref_code}`}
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
                <td className="muted">{r.basketName || '-'}</td>
                <td className="muted">{REF_TYPE_LABEL[r.ref_type] ?? r.ref_type}</td>
                <td className="strong">{r.ref_code}</td>
                <td className="num">{r.individual_limit}</td>
                <td className="num">{r.corporate_limit}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {rows.length > 0 && (
        <div className="bo-right bo-sub-sm">Tổng: {filtered.length} dòng hạn mức</div>
      )}

      {form && (
        <div className="modal-overlay">
          <div className="modal-card" style={{ maxWidth: '960px', maxHeight: '88vh', overflowY: 'auto' }}>
            <h3 className="bo-h4">
              {form.mode === 'create' ? 'Thêm dòng hợp đồng hạn mức' : 'Sửa dòng hợp đồng hạn mức'}
            </h3>

            <form onSubmit={handleSubmit} className="bo-stack-sm">
              <div className="bo-grid4">
                <div>
                  <label htmlFor="li-basket" className="bo-label">
                    Mã rổ (*)
                  </label>
                  <select
                    id="li-basket"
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
                  <label htmlFor="li-reftype" className="bo-label">
                    Loại tham chiếu (*)
                  </label>
                  <select
                    id="li-reftype"
                    className="bo-field"
                    value={form.refType}
                    onChange={(e) => {
                      const refType = e.target.value as RefType;
                      setForm({
                        ...form,
                        refType,
                        refCode: refOptions(refType)[0]?.value ?? '',
                      });
                    }}
                    disabled={form.mode === 'edit'}
                    required
                  >
                    {REF_TYPES.map((t) => (
                      <option key={t.value} value={t.value}>
                        {t.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="li-refcode" className="bo-label">
                    Mã tham chiếu (*)
                  </label>
                  <select
                    id="li-refcode"
                    className="bo-field"
                    value={form.refCode}
                    onChange={(e) => setForm({ ...form, refCode: e.target.value })}
                    required
                  >
                    {refOptions(form.refType).map((o) => (
                      <option key={o.value} value={o.value}>
                        {o.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="li-indi" className="bo-label">
                    Hạn mức cho mỗi NĐT cá nhân (*)
                  </label>
                  <input
                    id="li-indi"
                    className="bo-field tabular-nums"
                    value={form.individualLimit}
                    onChange={(e) => setForm({ ...form, individualLimit: e.target.value })}
                    required
                    inputMode="numeric"
                    placeholder="VD: 100"
                  />
                </div>
                <div>
                  <label htmlFor="li-corp" className="bo-label">
                    Hạn mức cho mỗi NĐT tổ chức (*)
                  </label>
                  <input
                    id="li-corp"
                    className="bo-field tabular-nums"
                    value={form.corporateLimit}
                    onChange={(e) => setForm({ ...form, corporateLimit: e.target.value })}
                    required
                    inputMode="numeric"
                    placeholder="VD: 500"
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
