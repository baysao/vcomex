'use client';

/**
 * 09-62 — extract từ CustomerDetailTabs.tsx (09-57) thành component chung.
 *
 * Props:
 * - mode='server' (edit, customerId có): CRUD qua API thật (create/update/deleteSubAccount).
 * - mode='local'  (create, customerId null): CRUD trên local array, onLocalChange đẩy parent.
 *
 * House FDS v2.0: 0 hex, `.bo-*` class, số = `.num`, modal = `.modal-overlay`+`.modal-card`.
 */

import { useEffect, useState, useCallback } from 'react';
import {
  SubAccount,
  createSubAccount, updateSubAccount, deleteSubAccount,
  UsersApiError,
} from '@/lib/customersApi';
import { listAccountTypes, type AccountTypeConfig, errText } from '@/lib/paramsApi';
import { getStoredSession } from '@/lib/authApi';

// ── A/L/F/S grid row state ───────────────────────────────────────────────────
interface SubGridRow {
  checked: boolean;
  accountTypeId: string;
  mxvAccountTypeId: string;
}

const EMPTY_GRID_ROWS: SubGridRow[] = [
  { checked: false, accountTypeId: '', mxvAccountTypeId: '' },
  { checked: false, accountTypeId: '', mxvAccountTypeId: '' },
  { checked: false, accountTypeId: '', mxvAccountTypeId: '' },
  { checked: false, accountTypeId: '', mxvAccountTypeId: '' },
];

// ── editable fields for the per-row edit modal (09-63: form A/L/F/S — 2 field) ──
interface SubEditForm {
  account_type_id: string;
  mxv_account_type_id: string;
}

function subToEditForm(s: SubAccount): SubEditForm {
  return {
    account_type_id: s.account_type_id ?? '',
    mxv_account_type_id: s.mxv_account_type_id ?? '',
  };
}

// ── Panel component ──────────────────────────────────────────────────────────

export function SubAccountsPanel({
  customerId,
  rows,
  mode,
  readonly = false,
  onChanged,
  onLocalChange,
}: {
  /** server mode: customerId để gọi API. local mode: null. */
  customerId?: string | null;
  /** Local buffer rows (local mode) hoặc ignore (server mode dùng detail.sub_accounts). */
  rows?: SubAccount[];
  mode: 'server' | 'local';
  /** true = ẩn Sửa/Xoá/Thêm mới (view mode). */
  readonly?: boolean;
  /** server mode: gọi sau CRUD thành công để parent reload detail. */
  onChanged?: () => void;
  /** local mode: đẩy local rows lên parent (create page buffer). */
  onLocalChange?: (rows: SubAccount[]) => void;
}) {
  const session = getStoredSession();
  const userId = session?.user?.id;
  const [msg, setMsg] = useState<{ text: string; type: 'ok' | 'err' | 'warn' } | null>(null);

  const show = useCallback((text: string, type: 'ok' | 'err' | 'warn') => {
    setMsg({ text, type });
    setTimeout(() => setMsg(null), 3000);
  }, []);

  // ── account types ──────────────────────────────────────────────────────────
  const [accountTypes, setAccountTypes] = useState<AccountTypeConfig[]>([]);

  useEffect(() => {
    listAccountTypes(userId)
      .then((types) => setAccountTypes(types.filter((t) => t.status === 'ACTIVE')))
      .catch(() => setAccountTypes([]));
  }, [userId]);

  const acctTypeLabel = (id: string | null | undefined) => {
    if (!id) return '—';
    const t = accountTypes.find((a) => a.id === id);
    return t ? `${t.account_type_code} - ${t.account_type_name}` : id;
  };

  const acctTypeName = (id: string | null | undefined) => {
    if (!id) return '';
    const t = accountTypes.find((a) => a.id === id);
    return t?.account_type_name ?? '';
  };

  // ── rows source ────────────────────────────────────────────────────────────
  const subAccounts: SubAccount[] = mode === 'server' ? (rows ?? []) : (rows ?? []);

  // ── listing filters + pagination ───────────────────────────────────────────
  type SubFilters = Record<string, string>;
  const [subFilters, setSubFilters] = useState<SubFilters>({});
  const [subPage, setSubPage] = useState(0);
  const SUB_PAGE_SIZE = 10;

  const needle = (v: unknown) => String(v ?? '').toLowerCase();
  const subRowMatches = (s: SubAccount, f: SubFilters): boolean =>
    needle(acctTypeLabel(s.account_type_id)).includes(needle(f.loaiHinh)) &&
    needle(acctTypeLabel(s.mxv_account_type_id)).includes(needle(f.loaiHinhMxv)) &&
    needle(s.sub_account_no).includes(needle(f.soTk)) &&
    needle(s.status).includes(needle(f.trangThai));

  const subFiltered = subAccounts.filter((s) => subRowMatches(s, subFilters));
  const subTotalPages = Math.max(1, Math.ceil(subFiltered.length / SUB_PAGE_SIZE));
  const subSafePage = Math.min(subPage, subTotalPages - 1);
  const subStart = subSafePage * SUB_PAGE_SIZE;
  const subVisible = subFiltered.slice(subStart, subStart + SUB_PAGE_SIZE);

  const filterCell = (field: string, label: string) => (
    <th style={{ padding: '0 16px 8px' }}>
      <input
        className="bo-field is-search"
        value={subFilters[field] ?? ''}
        onChange={(e) => setSubFilters((s) => ({ ...s, [field]: e.target.value }))}
        placeholder="Tìm…"
        aria-label={`Tìm theo ${label}`}
        style={{ textTransform: 'none' }}
      />
    </th>
  );

  // ── A/L/F/S create modal ───────────────────────────────────────────────────
  const [subGridOpen, setSubGridOpen] = useState(false);
  const [subGridRows, setSubGridRows] = useState<SubGridRow[]>(EMPTY_GRID_ROWS);
  const [subGridErr, setSubGridErr] = useState<string | null>(null);

  const openSubGrid = () => {
    setSubGridRows(EMPTY_GRID_ROWS.map((r) => ({ ...r })));
    setSubGridErr(null);
    setSubGridOpen(true);
  };

  const setGridRow = (idx: number, patch: Partial<SubGridRow>) => {
    setSubGridRows((rows) => rows.map((r, i) => (i === idx ? { ...r, ...patch } : r)));
  };

  const handleGridAccountTypeChange = (idx: number, accountTypeId: string) => {
    setSubGridRows((rows) =>
      rows.map((r, i) =>
        i === idx
          ? { ...r, accountTypeId, mxvAccountTypeId: accountTypeId || r.mxvAccountTypeId }
          : r,
      ),
    );
  };

  const buildSubAccountPayload = (row: SubGridRow): SubAccount => {
    const acctType = accountTypes.find((a) => a.id === row.accountTypeId);
    const subAccountType = acctType?.applicable_subtype || 'STANDARD';
    return {
      sub_account_no: '',
      account_number: '',
      customer_id: customerId ?? '',
      account_type: 'MARGIN',
      account_sub_type: 'NORMAL',
      sub_account_type: subAccountType,
      account_type_id: row.accountTypeId,
      fee_scheme_id: null,
      cash_balance_tvkd: '0',
      cash_balance_mxv: '0',
      pending_deposit_mxv: '0',
      pending_withdraw_mxv: '0',
      pending_withdraw_bank: '0',
      mxv_account_type_id: row.mxvAccountTypeId || null,
      sub_account_name: null,
      margin_group: null,
      limit_group: null,
      safe_ratio: null,
      warning_ratio: null,
      liquidation_ratio: null,
      mxv_safe_ratio: null,
      mxv_liquidation_ratio: null,
      mxv_warning_ratio: null,
    } as unknown as SubAccount;
  };

  const handleGridConfirm = async () => {
    const ticked = subGridRows.filter((r) => r.checked);
    if (ticked.length === 0) {
      setSubGridErr('Chưa chọn dòng nào. Vui lòng tick ít nhất 1 dòng A/L/F/S.');
      return;
    }
    const missing = ticked.find((r) => !r.accountTypeId);
    if (missing) {
      setSubGridErr('Dòng đã tick chưa chọn Loại hình. Vui lòng chọn Loại hình cho mọi dòng tick.');
      return;
    }
    setSubGridErr(null);

    if (mode === 'local') {
      // Local buffer: thêm rows vào local array, đẩy lên parent.
      const newRows = ticked.map((row) => buildSubAccountPayload(row));
      const merged = [...subAccounts, ...newRows];
      onLocalChange?.(merged);
      show(`Đã thêm ${newRows.length} tiểu khoản (chưa lưu — bấm Lưu form để tạo KH).`, 'ok');
      setSubGridOpen(false);
      return;
    }

    // Server mode: POST từng dòng.
    if (!customerId) return;
    const results: { ok: number; fail: number; errors: string[] } = { ok: 0, fail: 0, errors: [] };
    for (const row of ticked) {
      try {
        await createSubAccount(customerId, buildSubAccountPayload(row), userId);
        results.ok++;
      } catch (e) {
        results.fail++;
        results.errors.push(errText(e));
      }
    }
    if (results.fail === 0) {
      show(`Đã tạo ${results.ok} tiểu khoản.`, 'ok');
    } else if (results.ok === 0) {
      setSubGridErr(`Tạo thất bại: ${results.errors.join('; ')}`);
      return;
    } else {
      show(`Đã tạo ${results.ok}, thất bại ${results.fail}: ${results.errors.join('; ')}`, 'warn');
    }
    setSubGridOpen(false);
    onChanged?.();
  };

  // ── per-row edit modal ─────────────────────────────────────────────────────
  const [subEditOpen, setSubEditOpen] = useState(false);
  const [subEditTarget, setSubEditTarget] = useState<SubAccount | null>(null);
  const [subEditForm, setSubEditForm] = useState<SubEditForm | null>(null);
  const [subEditErr, setSubEditErr] = useState<string | null>(null);

  const openSubEdit = (s: SubAccount) => {
    setSubEditTarget(s);
    setSubEditForm(subToEditForm(s));
    setSubEditErr(null);
    setSubEditOpen(true);
  };

  const setEditField = (key: keyof SubEditForm, value: string) => {
    setSubEditForm((f) => (f ? { ...f, [key]: value } : f));
  };

  const handleSubEditSave = async () => {
    if (!subEditTarget || !subEditForm) return;

    if (mode === 'local') {
      const updated = subAccounts.map((s) =>
        s.sub_account_no === subEditTarget.sub_account_no
          ? ({ ...s, ...subEditForm } as SubAccount)
          : s,
      );
      onLocalChange?.(updated);
      show('Đã cập nhật tiểu khoản (local).', 'ok');
      setSubEditOpen(false);
      setSubEditTarget(null);
      setSubEditForm(null);
      return;
    }

    if (!customerId) return;
     try {
       const payload = { ...subEditTarget, ...subEditForm, version_id: subEditTarget.version_id } as Record<string, unknown>;
       await updateSubAccount(
         customerId,
         subEditTarget.sub_account_no,
         payload as unknown as SubAccount,
         userId,
       );
      show('Đã lưu tiểu khoản.', 'ok');
      setSubEditOpen(false);
      setSubEditTarget(null);
      setSubEditForm(null);
      onChanged?.();
    } catch (e) {
      if (e instanceof UsersApiError && e.httpStatus === 409) {
        setSubEditErr(`${e.message}. Vui lòng tải lại danh sách và thử lại.`);
      } else {
        setSubEditErr(errText(e));
      }
    }
  };

  // ── per-row delete ─────────────────────────────────────────────────────────
  const handleSubDelete = async (s: SubAccount) => {
    if (!window.confirm(`Xoá tiểu khoản ${s.sub_account_no}?`)) return;

    if (mode === 'local') {
      const filtered = subAccounts.filter((x) => x.sub_account_no !== s.sub_account_no);
      onLocalChange?.(filtered);
      show(`Đã xoá tiểu khoản ${s.sub_account_no} (local).`, 'ok');
      return;
    }

    if (!customerId) return;
    try {
      await deleteSubAccount(customerId, s.sub_account_no, userId);
      show(`Đã xoá tiểu khoản ${s.sub_account_no}.`, 'ok');
      onChanged?.();
    } catch (e) {
      show(errText(e), 'err');
    }
  };

  return (
    <div className="bo-stack-xs">
      {msg && (
        <div
          role="alert"
          className={`bo-banner ${msg.type === 'ok' ? 'is-ok' : msg.type === 'warn' ? 'is-warn' : 'is-err'}`}
        >
          {msg.text}
        </div>
      )}

      <div className="bo-between">
        <div className="bo-h2">BẢNG TIỂU KHOẢN</div>
        <div className="bo-row">
          {!readonly && (
            <button type="button" onClick={openSubGrid} className="bo-btn is-primary is-sm">
              + Thêm mới
            </button>
          )}
          <span className="bo-micro">Tổng: {subFiltered.length}</span>
        </div>
      </div>

      {/* ── Modal lưới A/L/F/S 4 dòng ──────────────────────────────────── */}
      {subGridOpen && (
        <div className="modal-overlay" onClick={() => setSubGridOpen(false)}>
          {/* 5 cột lưới Tick/Dòng/Loại hình/Tên/Loại hình MXV: `.modal-card` mặc định 28rem ⇒
              bảng bóp nghẹt ⇒ full-width theo house pattern (~10 màn params đã dùng 960px). */}
          <div className="modal-card" style={{ maxWidth: '960px', maxHeight: '88vh', overflowY: 'auto' }} onClick={(e) => e.stopPropagation()}>
            <div className="bo-modal-header">
              <span className="bo-h2">Thêm mới tiểu khoản giao dịch</span>
              <button type="button" onClick={() => setSubGridOpen(false)} className="bo-btn is-ghost is-sm">
                ✕
              </button>
            </div>
            <div className="bo-modal-body">
              {subGridErr && <div className="bo-banner is-err">{subGridErr}</div>}
              <div className="bo-table-wrap">
                <table className="bo-table">
                  <thead>
                    <tr>
                      <th style={{ width: 40 }}>Tick</th>
                      <th style={{ width: 40 }}>Dòng</th>
                      <th>Loại hình</th>
                      <th>Tên sản phẩm</th>
                      <th>Loại hình MXV</th>
                    </tr>
                  </thead>
                  <tbody>
                    {subGridRows.map((row, idx) => (
                      <tr key={idx}>
                        <td>
                          <input
                            type="checkbox"
                            checked={row.checked}
                            onChange={(e) => setGridRow(idx, { checked: e.target.checked })}
                            aria-label={`Tick dòng ${idx + 1}`}
                          />
                        </td>
                        <td className="bo-strong">{['A', 'L', 'F', 'S'][idx]}</td>
                        <td>
                          <select
                            className="bo-field"
                            value={row.accountTypeId}
                            onChange={(e) => handleGridAccountTypeChange(idx, e.target.value)}
                            aria-label={`Loại hình dòng ${['A', 'L', 'F', 'S'][idx]}`}
                          >
                            <option value="">-- Chọn loại hình --</option>
                            {accountTypes.map((t) => (
                              <option key={t.id} value={t.id}>
                                {t.account_type_code} - {t.account_type_name}
                              </option>
                            ))}
                          </select>
                        </td>
                        <td className="bo-mono-muted">
                          {acctTypeName(row.accountTypeId) || '—'}
                        </td>
                        <td>
                          <select
                            className="bo-field"
                            value={row.mxvAccountTypeId}
                            onChange={(e) => setGridRow(idx, { mxvAccountTypeId: e.target.value })}
                            aria-label={`Loại hình MXV dòng ${['A', 'L', 'F', 'S'][idx]}`}
                          >
                            <option value="">-- Chọn loại hình MXV --</option>
                            {accountTypes.map((t) => (
                              <option key={t.id} value={t.id}>
                                {t.account_type_code} - {t.account_type_name}
                              </option>
                            ))}
                          </select>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
            <div className="bo-modal-footer bo-row">
              <button type="button" onClick={() => setSubGridOpen(false)} className="bo-btn is-ghost">
                Đóng
              </button>
              <button type="button" onClick={handleGridConfirm} className="bo-btn is-primary">
                Chấp nhận
              </button>
            </div>
          </div>
        </div>
      )}

      {/* ── Modal sửa per-row ───────────────────────────────────────────── */}
      {subEditOpen && subEditTarget && subEditForm && (
        <div className="modal-overlay" onClick={() => setSubEditOpen(false)}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <div className="bo-modal-header">
              <span className="bo-h2">Sửa tiểu khoản {subEditTarget.sub_account_no}</span>
              <button type="button" onClick={() => setSubEditOpen(false)} className="bo-btn is-ghost is-sm">
                ✕
              </button>
            </div>
            <div className="bo-modal-body bo-stack-xs">
              {subEditErr && <div className="bo-banner is-warn">{subEditErr}</div>}
              <div className="bo-mono-muted">Số tiểu khoản: {subEditTarget.sub_account_no} (không sửa được)</div>
              <label className="bo-field-label">Loại hình</label>
              <select
                className="bo-field"
                value={subEditForm.account_type_id}
                onChange={(e) => setEditField('account_type_id', e.target.value)}
                aria-label="Loại hình"
              >
                <option value="">-- Chọn loại hình --</option>
                {accountTypes.map((t) => (
                  <option key={t.id} value={t.id}>
                    {t.account_type_code} - {t.account_type_name}
                  </option>
                ))}
              </select>
              <label className="bo-field-label">Loại hình MXV</label>
              <select
                className="bo-field"
                value={subEditForm.mxv_account_type_id}
                onChange={(e) => setEditField('mxv_account_type_id', e.target.value)}
                aria-label="Loại hình MXV"
              >
                <option value="">-- Chọn loại hình MXV --</option>
                {accountTypes.map((t) => (
                  <option key={t.id} value={t.id}>
                    {t.account_type_code} - {t.account_type_name}
                  </option>
                ))}
              </select>
              <div className="bo-micro">Version: {subEditTarget.version_id}</div>
            </div>
            <div className="bo-modal-footer bo-row">
              <button type="button" onClick={() => setSubEditOpen(false)} className="bo-btn is-ghost">
                Đóng
              </button>
              <button type="button" onClick={handleSubEditSave} className="bo-btn is-primary">
                Chấp nhận
              </button>
            </div>
          </div>
        </div>
      )}

      {/* ── Listing 5 cột (09-63) ──────────────────────────────────────── */}
      <div className="bo-table-wrap">
        <table className="bo-table">
          <thead>
            <tr>
              <th style={{ width: 120 }}>Thao tác</th>
              <th>Số tiểu khoản</th>
              <th>Loại hình</th>
              <th>Loại hình MXV</th>
              <th>Trạng thái</th>
            </tr>
            <tr>
              <th style={{ padding: '0 16px 8px' }} />
              {filterCell('soTk', 'số tiểu khoản')}
              {filterCell('loaiHinh', 'loại hình')}
              {filterCell('loaiHinhMxv', 'loại hình MXV')}
              {filterCell('trangThai', 'trạng thái')}
            </tr>
          </thead>
          <tbody>
            {subVisible.length === 0 && (
              <tr>
                <td colSpan={5} className="bo-empty">
                  {subAccounts.length === 0 ? 'Chưa có tiểu khoản nào.' : 'Không có tiểu khoản khớp bộ lọc.'}
                </td>
              </tr>
            )}
            {subVisible.map((s) => (
              <tr key={s.sub_account_no}>
                <td>
                  {readonly ? (
                    <span className="bo-micro">—</span>
                  ) : (
                    <div className="bo-row">
                      <button type="button" onClick={() => openSubEdit(s)} className="bo-btn is-ghost is-sm">
                        Sửa
                      </button>
                      <button type="button" onClick={() => handleSubDelete(s)} className="bo-btn is-ghost is-sm">
                        Xoá
                      </button>
                    </div>
                  )}
                </td>
                <td className="bo-strong">{s.sub_account_no}</td>
                <td>{acctTypeLabel(s.account_type_id)}</td>
                <td>{acctTypeLabel(s.mxv_account_type_id)}</td>
                <td>
                  <span className={`bo-pill ${s.status === 'ACTIVE' ? 'is-ok' : s.status === 'CLOSED' ? 'is-warn' : 'is-info'}`}>
                    {s.status}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* ── Phân trang ──────────────────────────────────────────────────── */}
      {subFiltered.length > 0 && (
        <div className="bo-between">
          <span className="bo-micro">
            Trang {subSafePage + 1}/{subTotalPages} (Tổng: {subFiltered.length})
          </span>
          <div className="bo-row">
            <button
              type="button"
              onClick={() => setSubPage((p) => Math.max(0, p - 1))}
              disabled={subSafePage === 0}
              className="bo-btn is-ghost is-sm"
            >
              ← Trước
            </button>
            <button
              type="button"
              onClick={() => setSubPage((p) => Math.min(subTotalPages - 1, p + 1))}
              disabled={subSafePage >= subTotalPages - 1}
              className="bo-btn is-ghost is-sm"
            >
              Sau →
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
