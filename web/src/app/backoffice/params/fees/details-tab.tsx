'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listCommodities,
  listContracts,
  saveFeeSchedule,
  exportFeeDetailsCsv,
  errText,
  UsersApiError,
  type FeeSchedule,
  type FeeScheduleItem,
  type CommodityConfig,
  type ContractConfig,
} from '@/lib/paramsApi';

/**
 * 09-44 — tab thứ 2 "Thông tin chi tiết biểu phí" của `/backoffice/params/fees`.
 *
 * Dòng chi tiết **thuộc biểu phí** ⇒ ghi **qua PUT của biểu phí** (mảng
 * `details` đầy đủ) — pattern 09-41/09-42. `details` KHÔNG gửi ⇒ server giữ
 * nguyên; `details: []` ⇒ xoá hết.
 *
 * "Mã tham chiếu" **nạp theo Phạm vi áp dụng** của biểu phí cha:
 * `COMMODITY` ⇒ danh sách hàng hóa, `CONTRACT` ⇒ danh sách hợp đồng.
 *
 * Đặc tả: tab này **chỉ khai báo với "Phí giao dịch"** (fee_type = TRADING_FEE)
 * và **Phạm vi ≠ Toàn bộ** ⇒ còn lại thì tab bị disable kèm dòng giải thích.
 */

/** 2 loại tham chiếu (đặc tả). */
const FEE_REF_TYPES = [
  { value: 'COMMODITY', label: 'Theo Hàng hóa' },
  { value: 'CONTRACT', label: 'Theo Hợp đồng' },
] as const;

type RefType = (typeof FEE_REF_TYPES)[number]['value'];

const REF_TYPE_LABEL: Record<string, string> = Object.fromEntries(
  FEE_REF_TYPES.map((t) => [t.value, t.label]),
);

type Row = FeeScheduleItem & { feeId: string; feeCode: string; feeName: string };

type Message = { text: string; type: 'success' | 'error' | 'warn' };

type Form = {
  mode: 'create' | 'edit';
  feeId: string;
  /** 09-45: nhiều mã tham chiếu (multi-select) — mỗi mã = 1 dòng chi tiết. */
  refCodes: string[];
  feeValue: string;
};

export default function DetailsTab({
  fees,
  onChanged,
}: {
  fees: FeeSchedule[];
  onChanged: () => void | Promise<void>;
}) {
  const [commodities, setCommodities] = useState<CommodityConfig[]>([]);
  const [contracts, setContracts] = useState<ContractConfig[]>([]);
  const [message, setMessage] = useState<Message | null>(null);
  const [filters, setFilters] = useState({
    fee: '',
    refType: '',
    refCode: '',
    value: '',
  });
  const [form, setForm] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<{ text: string; kind: 'error' | 'warn' } | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [exporting, setExporting] = useState(false);
  const [reloading, setReloading] = useState(false);

  /** Nạp danh sách hàng hóa + hợp đồng (tên + nguồn cho select "Mã tham chiếu"). */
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

  const rows: Row[] = fees.flatMap((f) =>
    (f.details ?? []).map((d) => ({
      ...d,
      feeId: f.id,
      feeCode: f.fee_code,
      feeName: f.fee_name,
    })),
  );

  const feeOf = (id: string) => fees.find((f) => f.id === id);

  /** Biểu phí được phép khai chi tiết: "Phí giao dịch" + Phạm vi ≠ Toàn bộ. */
  const eligibleFees = fees.filter((f) => f.fee_type === 'TRADING_FEE' && f.scope !== 'ALL');

  /** Danh sách mã tham chiếu theo namespace của Phạm vi áp dụng (biểu phí cha). */
  const refOptions = (fee: FeeSchedule | undefined): { value: string; label: string }[] => {
    if (!fee) return [];
    if (fee.scope === 'CONTRACT') {
      return contracts.map((c) => ({
        value: c.contract_code,
        label: `${c.contract_code} - ${c.contract_name ?? ''}`.trim(),
      }));
    }
    if (fee.scope === 'COMMODITY') {
      return commodities.map((c) => ({
        value: c.commodity_code,
        label: `${c.commodity_code} - ${c.commodity_name ?? ''}`.trim(),
      }));
    }
    return [];
  };

  const refTypeOf = (fee: FeeSchedule | undefined): RefType =>
    fee?.scope === 'CONTRACT' ? 'CONTRACT' : 'COMMODITY';

  /** Tên tham số (dẫn xuất client-side từ danh sách hàng hóa/hợp đồng). */
  const refName = (row: Row) =>
    row.ref_type === 'CONTRACT'
      ? (contracts.find((c) => c.contract_code === row.ref_code)?.contract_name ?? '')
      : (commodities.find((c) => c.commodity_code === row.ref_code)?.commodity_name ?? '');

  /** Giải thích (dẫn xuất) — mô tả dòng chi tiết cho người dùng. */
  const refExplain = (row: Row) =>
    `${row.ref_type === 'CONTRACT' ? 'Hợp đồng' : 'Hàng hóa'} ${row.ref_code} áp dụng trong biểu phí ${row.feeCode}`;

  const openCreate = () => {
    setFormErr(null);
    const fee = eligibleFees[0];
    setForm({
      mode: 'create',
      feeId: fee?.id ?? '',
      refCodes: [],
      feeValue: '',
    });
  };

  const openEdit = (row: Row) => {
    setFormErr(null);
    setForm({
      mode: 'edit',
      feeId: row.feeId,
      // 09-45: preselect ma cua dong dang sua => luu khong nhan ban.
      refCodes: [row.ref_code],
      feeValue: row.fee_value,
    });
  };

  /** Validate client — số nguyên dương (server vẫn là thẩm quyền). */
  const validateForm = (f: Form): string | null => {
    if (!f.feeId) return 'Biểu phí là bắt buộc.';
    if (!f.refCodes.length) return 'Mã tham chiếu là bắt buộc — chọn ít nhất 1 mã.';
    if (!/^\d+$/.test(f.feeValue.trim())) return 'Giá trị phải là số nguyên dương.';
    return null;
  };

  /** Ghi 1 dòng: thay toàn bộ details của biểu phí (server thay trong 1 tx). */
  const saveDetails = async (
    fee: FeeSchedule,
    details: { ref_type: RefType; ref_code: string; fee_value: string }[],
  ) => {
    await saveFeeSchedule(fee.id, { details, version_id: fee.version_id }, undefined);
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
      const fee = feeOf(form.feeId);
      if (!fee) {
        setFormErr({ text: 'Biểu phí không tồn tại.', kind: 'error' });
        return;
      }
      const refType = refTypeOf(fee);
      // 09-45: gỡ **mọi** mã vừa chọn (mã cũ của dòng đang sửa nằm trong
      // `refCodes` vì nó được preselect ⇒ tự gỡ luôn ⇒ không nhân bản dòng).
      const current = (fee.details ?? []).filter(
        (d) => !(d.ref_type === refType && form.refCodes.includes(d.ref_code)),
      );
      // 1 lần lưu ⇒ N dòng chi tiết (mỗi mã 1 dòng, cùng giá trị đã nhập).
      const next = [
        ...current.map((d) => ({
          ref_type: d.ref_type,
          ref_code: d.ref_code,
          fee_value: d.fee_value,
        })),
        ...form.refCodes.map((code) => ({
          ref_type: refType,
          ref_code: code,
          fee_value: form.feeValue.trim(),
        })),
      ];
      await saveDetails(fee, next);
      setForm(null);
      setMessage({ text: 'Đã lưu dòng chi tiết biểu phí.', type: 'success' });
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
    if (!window.confirm(`Xoá dòng chi tiết "${row.ref_code}" khỏi biểu phí ${row.feeCode}?`)) return;
    setMessage(null);
    const fee = feeOf(row.feeId);
    if (!fee) {
      setMessage({ text: 'Không tìm thấy biểu phí.', type: 'error' });
      return;
    }
    try {
      const next = (fee.details ?? [])
        .filter((d) => !(d.ref_type === row.ref_type && d.ref_code === row.ref_code))
        .map((d) => ({
          ref_type: d.ref_type,
          ref_code: d.ref_code,
          fee_value: d.fee_value,
        }));
      await saveDetails(fee, next);
      setMessage({ text: 'Đã xoá dòng chi tiết biểu phí.', type: 'success' });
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

  /** Nút "Tải lại" — nạp lại hàng hóa + hợp đồng + danh sách biểu phí (tab 1). */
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
      const blob = await exportFeeDetailsCsv();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'chi-tiet-bieu-phi.csv';
      a.click();
      URL.revokeObjectURL(url);
      setMessage({ text: 'Đã kết xuất danh sách chi tiết biểu phí.', type: 'success' });
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setExporting(false);
    }
  };

  const needle = (s: string | null | undefined) => (s ?? '').trim().toLowerCase();
  const filtered = rows.filter(
    (r) =>
      needle(r.feeCode).includes(needle(filters.fee)) &&
      (REF_TYPE_LABEL[r.ref_type] ?? r.ref_type).toLowerCase().includes(needle(filters.refType)) &&
      needle(r.ref_code).includes(needle(filters.refCode)) &&
      needle(r.fee_value).includes(needle(filters.value)),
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

  const disabled = eligibleFees.length === 0;
  const editingFee = form ? feeOf(form.feeId) : undefined;

  return (
    <div className="bo-page">
      {message && (
        <div role="alert" className={bannerClass}>
          {message.text}
        </div>
      )}

      {disabled && (
        <div className="bo-banner is-warn">
          Chi tiết biểu phí chỉ khai báo cho biểu phí loại <b>Phí giao dịch</b> và có{' '}
          <b>Phạm vi áp dụng</b> khác <b>Toàn bộ</b>. Hiện chưa có biểu phí nào thỏa điều kiện.
        </div>
      )}

      <div className="bo-header-row">
        <div className="bo-h2">BẢNG THÔNG TIN CHI TIẾT BIỂU PHÍ</div>
        <div className="bo-row">
          <button onClick={openCreate} className="bo-btn is-primary is-lg" disabled={disabled}>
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
              <th style={{ width: 100 }}>Thao tác</th>
              <th>Mã biểu</th>
              <th>Tên biểu phí</th>
              <th style={{ width: 70 }}>STT</th>
              <th>Tên tham số</th>
              <th>Giải thích</th>
              <th>Loại tham chiếu</th>
              <th>Mã tham chiếu</th>
              <th>Giá trị</th>
            </tr>
            <tr>
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('fee', 'mã biểu')}
              <th style={{ padding: '0 16px 8px' }} />
              <th style={{ padding: '0 16px 8px' }} />
              <th style={{ padding: '0 16px 8px' }} />
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('refType', 'loại tham chiếu')}
              {filterCell('refCode', 'mã tham chiếu')}
              {filterCell('value', 'giá trị')}
            </tr>
          </thead>
          <tbody>
            {rows.length === 0 && (
              <tr>
                <td colSpan={9} className="bo-empty">
                  Chưa có dòng chi tiết biểu phí nào.
                </td>
              </tr>
            )}
            {rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={9} className="bo-empty">
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {filtered.map((r, i) => (
              <tr key={`${r.feeId}-${r.ref_type}-${r.ref_code}`}>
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
                <td className="bo-code-primary">{r.feeCode}</td>
                <td className="muted">{r.feeName || '-'}</td>
                <td className="num">{i + 1}</td>
                <td>{refName(r) || '-'}</td>
                <td className="muted">{refExplain(r)}</td>
                <td className="muted">{REF_TYPE_LABEL[r.ref_type] ?? r.ref_type}</td>
                <td className="strong">{r.ref_code}</td>
                <td className="num">{r.fee_value}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {rows.length > 0 && (
        <div className="bo-right bo-sub-sm">Tổng: {filtered.length} dòng chi tiết</div>
      )}

      {form && (
        <div className="modal-overlay">
          <div className="modal-card" style={{ maxWidth: '960px', maxHeight: '88vh', overflowY: 'auto' }}>
            <h3 className="bo-h4">
              {form.mode === 'create' ? 'Thêm mới dòng chi tiết biểu phí' : 'Sửa dòng chi tiết biểu phí'}
            </h3>

            <form onSubmit={handleSubmit} className="bo-stack-sm">
              <div className="bo-grid4">
                <div>
                  <label htmlFor="fd-fee" className="bo-label">
                    Biểu phí (*)
                  </label>
                  <select
                    id="fd-fee"
                    className="bo-field"
                    value={form.feeId}
                    onChange={(e) => {
                      const feeId = e.target.value;
                      const fee = feeOf(feeId);
                      // 09-45: đổi biểu phí ⇒ nạp lại danh sách mã của namespace
                      // mới và bỏ chọn cũ (mã thuộc namespace khác không hợp lệ).
                      setForm({
                        ...form,
                        feeId,
                        refCodes: [],
                      });
                    }}
                    disabled={form.mode === 'edit'}
                    required
                  >
                    {eligibleFees.map((f) => (
                      <option key={f.id} value={f.id}>
                        {f.fee_code} - {f.fee_name}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label htmlFor="fd-reftype" className="bo-label">
                    Loại tham chiếu (*)
                  </label>
                  <input
                    id="fd-reftype"
                    className="bo-field"
                    value={REF_TYPE_LABEL[refTypeOf(editingFee)] ?? '-'}
                    readOnly
                    disabled
                    title="Theo Phạm vi áp dụng của biểu phí"
                  />
                </div>
                <div>
                  <label htmlFor="fd-refcode" className="bo-label">
                    Mã tham chiếu (*)
                  </label>
                  {/* 09-45: multi-select — chọn N mã tham chiếu ⇒ 1 lần lưu tạo
                      N dòng chi tiết. `size` là thuộc tính HTML (không phải màu)
                      ⇒ không vi phạm guard style. */}
                  <select
                    id="fd-refcode"
                    className="bo-field"
                    multiple
                    size={4}
                    value={form.refCodes}
                    onChange={(e) =>
                      setForm({
                        ...form,
                        refCodes: Array.from(e.target.selectedOptions).map((o) => o.value),
                      })
                    }
                    required
                  >
                    {refOptions(editingFee).map((o) => (
                      <option key={o.value} value={o.value}>
                        {o.label}
                      </option>
                    ))}
                  </select>
                  <div className="bo-sub-sm">
                    Giữ <b>Ctrl</b> (Windows) / <b>Cmd</b> (macOS) để chọn nhiều mã — mỗi
                    mã được chọn tạo <b>1 dòng chi tiết</b> với cùng giá trị đã nhập.
                  </div>
                </div>
                <div>
                  <label htmlFor="fd-value" className="bo-label">
                    Giá trị (*)
                  </label>
                  <input
                    id="fd-value"
                    className="bo-field tabular-nums"
                    value={form.feeValue}
                    onChange={(e) => setForm({ ...form, feeValue: e.target.value })}
                    required
                    inputMode="numeric"
                    placeholder="VD: 350000"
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
