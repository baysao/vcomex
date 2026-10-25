'use client';

/**
 * 09-57 — tab chi tiết hồ sơ khách hàng.
 *
 * 7 tab: Tiểu khoản · Đăng ký giao dịch hàng hóa · Dịch vụ trực tuyến ·
 * Người được ủy quyền · Chữ ký · CCCD/Giấy tờ · SMS/Email.
 * Tab "Tài khoản NH" đã gỡ khỏi bar (deep-link `?tab=bank-accounts` fallback
 * về `sub-accounts` ở page.tsx). Tab "transfers" bịa ở phiên trước cũng gỡ.
 *
 * Tab "Tiểu khoản" có CRUD riêng (09-57):
 * - Listing 18 cột theo Image 1, ô lọc cột, phân trang 10 dòng.
 * - Form tạo lưới 4 dòng A/L/F/S (Image 2), POST best-effort từng dòng tick.
 * - Sửa/Xoá per-row gọi API thật, PUT full-replace + version_id optimistic lock.
 * - Nút no-op đã gỡ khỏi các tab read-only (D6/D8).
 *
 * House FDS v2.0: 0 hex, `.bo-*` class, số = `.num`, modal = `.modal-overlay`+`.modal-card`.
 */

import React, { useEffect, useState, useCallback } from 'react';
import {
  CustomerDetail,
  CustomerSignature,
  CustomerSMSEmailReg,
  SubAccount,
  uploadDocument,
  addSignature, updateSignature, deleteSignature,
  addSMSEmailReg, updateSMSEmailReg, deleteSMSEmailReg,
  createSubAccount, updateSubAccount, deleteSubAccount,
  UsersApiError,
} from '@/lib/customersApi';
import { listAccountTypes, type AccountTypeConfig } from '@/lib/paramsApi';
import { getStoredSession } from '@/lib/authApi';
import { errText } from '@/lib/paramsApi';

export const TAB_KEYS = [
  { key: 'sub-accounts', label: 'Tiểu khoản' },
  { key: 'commodity-registrations', label: 'Đăng ký hàng hóa' },
  { key: 'online-services', label: 'Dịch vụ trực tuyến' },
  { key: 'auth-persons', label: 'Người được ủy quyền' },
  { key: 'signatures', label: 'Chữ ký' },
  { key: 'documents', label: 'CCCD / Giấy tờ' },
  { key: 'sms-email-regs', label: 'SMS / Email' },
] as const;

export type CustomerTabKey = (typeof TAB_KEYS)[number]['key'];

type TabKey = CustomerTabKey;

// ── 09-57: A/L/F/S grid row state ────────────────────────────────────────────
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

// ── 09-57: editable fields for the per-row edit modal ────────────────────────
interface SubEditForm {
  sub_account_name: string;
  account_type_id: string;
  mxv_account_type_id: string;
  margin_group: string;
  limit_group: string;
  safe_ratio: string;
  warning_ratio: string;
  liquidation_ratio: string;
  mxv_safe_ratio: string;
  mxv_liquidation_ratio: string;
  mxv_warning_ratio: string;
  status: string;
}

function subToEditForm(s: SubAccount): SubEditForm {
  return {
    sub_account_name: s.sub_account_name ?? '',
    account_type_id: s.account_type_id ?? '',
    mxv_account_type_id: s.mxv_account_type_id ?? '',
    margin_group: s.margin_group ?? '',
    limit_group: s.limit_group ?? '',
    safe_ratio: s.safe_ratio ?? '',
    warning_ratio: s.warning_ratio ?? '',
    liquidation_ratio: s.liquidation_ratio ?? '',
    mxv_safe_ratio: s.mxv_safe_ratio ?? '',
    mxv_liquidation_ratio: s.mxv_liquidation_ratio ?? '',
    mxv_warning_ratio: s.mxv_warning_ratio ?? '',
    status: s.status,
  };
}

const SUB_NUMERIC_FIELDS = new Set([
  'safe_ratio', 'warning_ratio', 'liquidation_ratio',
  'mxv_safe_ratio', 'mxv_liquidation_ratio', 'mxv_warning_ratio',
]);

const SUB_TEXT_FIELDS: Array<{ key: keyof SubEditForm; label: string }> = [
  { key: 'sub_account_name', label: 'Tên tiểu khoản' },
  { key: 'margin_group', label: 'Rõ ký quỹ' },
  { key: 'limit_group', label: 'Rõ hạn mức' },
];

const SUB_NUM_FIELDS: Array<{ key: keyof SubEditForm; label: string }> = [
  { key: 'safe_ratio', label: 'TL an toàn' },
  { key: 'warning_ratio', label: 'TL cảnh báo' },
  { key: 'liquidation_ratio', label: 'TL xử lý' },
  { key: 'mxv_safe_ratio', label: 'TL an toàn MXV' },
  { key: 'mxv_liquidation_ratio', label: 'TL xử lý MXV' },
  { key: 'mxv_warning_ratio', label: 'TL cảnh báo MXV' },
];

export function CustomerDetailTabs({
  customerId,
  detail,
  mode = 'view',
  initialTab,
  tab: controlledTab,
  onTabChange,
  hideTabBar = false,
  onChanged,
}: {
  customerId: string;
  detail: CustomerDetail | null;
  mode?: 'view' | 'edit';
  initialTab?: string;
  tab?: TabKey;
  onTabChange?: (key: TabKey) => void;
  hideTabBar?: boolean;
  /** 09-57: gọi sau CRUD thành công để parent reload detail. */
  onChanged?: () => void;
}) {
  const [innerTab, setInnerTab] = useState<TabKey>(() =>
    initialTab && TAB_KEYS.some((t) => t.key === initialTab) ? (initialTab as TabKey) : 'documents',
  );
  const tab = controlledTab ?? innerTab;
  const setTab = (key: TabKey) => {
    onTabChange?.(key);
    setInnerTab(key);
  };
  const [activeSig, setActiveSig] = useState<CustomerSignature | null>(null);
  const [activeReg, setActiveReg] = useState<CustomerSMSEmailReg | null>(null);
  const [sigFile, setSigFile] = useState<File | null>(null);
  const [msg, setMsg] = useState<{ text: string; type: 'ok' | 'err' | 'warn' } | null>(null);

  const session = getStoredSession();
  const userId = session?.user?.id;

  const show = useCallback((text: string, type: 'ok' | 'err' | 'warn') => {
    setMsg({ text, type });
    setTimeout(() => setMsg(null), 3000);
  }, []);

  // ── Chữ ký ─────────────────────────────────────────────────────────────────

  const sigs = detail?.signatures ?? [];
  const regs = detail?.sms_email_regs ?? [];
  const documents = detail?.documents ?? [];
  const authPersons = detail?.auth_persons ?? [];
  const onlineServices = detail?.services ?? [];

  const handleSigUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const f = e.target.files?.[0];
    if (!f) return;
    if (!f.type.startsWith('image/')) {
      show('Chỉ chấp nhận hình ảnh', 'err');
      return;
    }
    setSigFile(f);
  };

  const doSigUpload = async () => {
    if (!sigFile) return;
    try {
      const created = await uploadDocument(customerId, sigFile, 'SIGNATURE', userId);
      await addSignature(customerId, {
        image_url: created.url,
        status: 'ACTIVE',
        version_id: 0,
      } as CustomerSignature, userId);
      setSigFile(null);
      show('Đã tải lên chữ ký', 'ok');
      onChanged?.();
    } catch (e) {
      show(errText(e), 'err');
    }
  };

  const doSigSave = async () => {
    if (!activeSig) return;
    try {
      await updateSignature(customerId, activeSig.id, activeSig, userId);
      show('Đã lưu chữ ký', 'ok');
      setActiveSig(null);
      onChanged?.();
    } catch (e) {
      show(errText(e), 'err');
    }
  };

  const doSigDelete = async (id: number) => {
    if (!window.confirm('Xoá chữ ký này?')) return;
    try {
      await deleteSignature(customerId, id, userId);
      show('Đã xoá chữ ký', 'ok');
      onChanged?.();
    } catch (e) {
      show(errText(e), 'err');
    }
  };

  // ── SMS/Email ──────────────────────────────────────────────────────────────

  const doRegSave = async () => {
    if (!activeReg) return;
    try {
      await updateSMSEmailReg(customerId, activeReg.id, activeReg, userId);
      show('Đã lưu đăng ký', 'ok');
      setActiveReg(null);
      onChanged?.();
    } catch (e) {
      show(errText(e), 'err');
    }
  };

  const doRegDelete = async (id: number) => {
    if (!window.confirm('Xoá đăng ký này?')) return;
    try {
      await deleteSMSEmailReg(customerId, id, userId);
      show('Đã xoá đăng ký', 'ok');
      onChanged?.();
    } catch (e) {
      show(errText(e), 'err');
    }
  };

  const addRegRow = () => {
    setActiveReg({
      id: 0, customer_id: customerId, template_code: '', template_name: '',
      channel: 'SMS', period: 'Thang', has_fee: false, status: 'ACTIVE',
      version_id: 0, created_at: '', updated_at: '',
    });
  };

  // ── 09-57: Tiểu khoản — account types cho form A/L/F/S ─────────────────────

  const [accountTypes, setAccountTypes] = useState<AccountTypeConfig[]>([]);

  useEffect(() => {
    listAccountTypes(userId)
      .then((types) => setAccountTypes(types.filter((t) => t.status === 'ACTIVE')))
      .catch(() => setAccountTypes([]));
  }, [userId]);

  const activeAccountTypes = accountTypes;

  const acctTypeLabel = (id: string | null | undefined) => {
    if (!id) return '—';
    const t = activeAccountTypes.find((a) => a.id === id);
    return t ? `${t.account_type_code} - ${t.account_type_name}` : id;
  };

  const acctTypeName = (id: string | null | undefined) => {
    if (!id) return '';
    const t = activeAccountTypes.find((a) => a.id === id);
    return t?.account_type_name ?? '';
  };

  const acctTypeBasket = (id: string | null | undefined) => {
    if (!id) return '';
    const t = activeAccountTypes.find((a) => a.id === id);
    return t?.margin_basket_id ?? '';
  };

  // ── 09-57: Tiểu khoản — listing 18 cột ─────────────────────────────────────

  const subAccounts = detail?.sub_accounts ?? [];

  type SubFilters = Record<string, string>;
  const [subFilters, setSubFilters] = useState<SubFilters>({});
  const [subPage, setSubPage] = useState(0);
  const SUB_PAGE_SIZE = 10;

  const needle = (v: unknown) => String(v ?? '').toLowerCase();
  const subRowMatches = (s: SubAccount, f: SubFilters): boolean =>
    needle(acctTypeLabel(s.account_type_id)).includes(needle(f.loaiHinh)) &&
    needle(acctTypeLabel(s.mxv_account_type_id)).includes(needle(f.loaiHinhMxv)) &&
    needle(acctTypeBasket(s.mxv_account_type_id)).includes(needle(f.roMxv)) &&
    needle(s.mxv_safe_ratio).includes(needle(f.tlAnToanMxv)) &&
    needle(s.mxv_liquidation_ratio).includes(needle(f.tlXuLyMxv)) &&
    needle(s.mxv_warning_ratio).includes(needle(f.tlCanhBaoMxv)) &&
    needle(s.sub_account_no).includes(needle(f.soTk)) &&
    needle(s.sub_account_name).includes(needle(f.tenTk)) &&
    needle(s.margin_group).includes(needle(f.roKyQuy)) &&
    needle(s.limit_group).includes(needle(f.roHanMuc)) &&
    needle(s.safe_ratio).includes(needle(f.tlAnToan)) &&
    needle(s.warning_ratio).includes(needle(f.tlCanhBao)) &&
    needle(s.liquidation_ratio).includes(needle(f.tlXuLy)) &&
    needle(s.created_at).includes(needle(f.ngayMo)) &&
    needle(s.closed_at).includes(needle(f.ngayDong)) &&
    needle(s.status).includes(needle(f.trangThai)) &&
    needle(s.updated_at).includes(needle(f.lanCapNhat));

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

  // ── 09-57: A/L/F/S create modal ────────────────────────────────────────────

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
          ? {
              ...r,
              accountTypeId,
              // Auto-fill MXV type to same selection when user picks Loại hình.
              mxvAccountTypeId: accountTypeId || r.mxvAccountTypeId,
            }
          : r,
      ),
    );
  };

  const handleGridConfirm = async () => {
    const ticked = subGridRows.filter((r) => r.checked);
    if (ticked.length === 0) {
      setSubGridErr('Chưa chọn dòng nào. Vui lòng tick ít nhất 1 dòng A/L/F/S.');
      return;
    }
    const missing = ticked.find((r) => !r.accountTypeId);
    if (missing) {
      setSubGridErr('Dòng đã tick chưa chọn Loại hình. Vui lòng chọnLoại hình cho mọi dòng tick.');
      return;
    }
    setSubGridErr(null);

    const results: { ok: number; fail: number; errors: string[] } = { ok: 0, fail: 0, errors: [] };
    for (const row of ticked) {
      const acctType = activeAccountTypes.find((a) => a.id === row.accountTypeId);
      const subAccountType = acctType?.applicable_subtype || 'STANDARD';
      try {
        await createSubAccount(
          customerId,
          {
            sub_account_no: '',
            account_number: '',
            customer_id: customerId,
            account_type: 'MARGIN',
            account_sub_type: 'NORMAL',
            sub_account_type: subAccountType,
            account_type_id: row.accountTypeId,
            fee_scheme_id: null,
            cash_balance_tvkd: '',
            cash_balance_mxv: '',
            pending_deposit_mxv: '',
            pending_withdraw_mxv: '',
            pending_withdraw_bank: '',
            mxv_account_type_id: row.mxvAccountTypeId || null,
            sub_account_name: '',
            margin_group: '',
            limit_group: '',
            safe_ratio: '',
            warning_ratio: '',
            liquidation_ratio: '',
            mxv_safe_ratio: '',
            mxv_liquidation_ratio: '',
            mxv_warning_ratio: '',
          } as unknown as SubAccount,
          userId,
        );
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

  // ── 09-57: per-row edit modal ──────────────────────────────────────────────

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
    try {
      // PUT is FULL-REPLACE: spread the entire loaded row, then overlay edits.
      await updateSubAccount(
        customerId,
        subEditTarget.sub_account_no,
        {
          ...subEditTarget,
          ...subEditForm,
          version_id: subEditTarget.version_id,
        } as unknown as SubAccount,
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

  // ── 09-57: per-row delete ──────────────────────────────────────────────────

  const handleSubDelete = async (s: SubAccount) => {
    if (!window.confirm(`Xoá tiểu khoản ${s.sub_account_no}?`)) return;
    try {
      await deleteSubAccount(customerId, s.sub_account_no, userId);
      show(`Đã xoá tiểu khoản ${s.sub_account_no}.`, 'ok');
      onChanged?.();
    } catch (e) {
      show(errText(e), 'err');
    }
  };

  return (
    <div className="bo-page">
      {msg && (
        <div
          role="alert"
          className={`bo-banner ${msg.type === 'ok' ? 'is-ok' : msg.type === 'warn' ? 'is-warn' : 'is-err'}`}
        >
          {msg.text}
        </div>
      )}
      {!hideTabBar && (
        <div className="bo-tabs">
          {TAB_KEYS.map((t) => (
            <button
              key={t.key}
              onClick={() => setTab(t.key)}
              className={`bo-tab ${tab === t.key ? 'active' : ''}`}
            >
              {t.label}
            </button>
          ))}
        </div>
      )}

      {tab === 'documents' && (
        <div className="bo-stack-xs">
          <div className="bo-well bo-between">
            <div>
              <div className="bo-strong">CCCD / Giấy tờ KYC</div>
              <div className="bo-mono-muted">Tải ảnh CCCD mặt trước/mặt sau + chữ ký ký tên</div>
            </div>
            {mode === 'edit' && (
              <div className="bo-row">
                <input
                  type="file"
                  accept="image/*"
                  onChange={handleSigUpload}
                  className="bo-field"
                />
                {sigFile && (
                  <button onClick={doSigUpload} className="bo-btn is-primary is-sm">
                    Tải lên
                  </button>
                )}
              </div>
            )}
          </div>
          {documents.length === 0 && <div className="bo-empty">Chưa có giấy tờ nào.</div>}
          {documents.map((d) => (
            <div key={d.id} className="bo-well bo-between">
              <div>
                <div className="bo-strong">{d.doc_type} · {d.doc_number}</div>
                <div className="bo-mono-muted">{d.issue_date} → {d.expiry_date} · {d.issue_place}</div>
              </div>
              {d.verified && <span className="bo-pill is-ok">Đã xác minh</span>}
              <img src={`/api/v1/backoffice/customers/${customerId}/documents/${d.id}/file`} alt="CCCD" className="bo-img-preview" />
            </div>
          ))}
        </div>
      )}

      {tab === 'signatures' && (
        <div className="bo-stack-xs">
          <div className="bo-well bo-between">
            <div>
              <div className="bo-strong">Chữ ký ký tên</div>
              <div className="bo-mono-muted">Tải ảnh chữ ký, gán trạng thái ACTIVE / DELETED</div>
            </div>
            {mode === 'edit' && (
              <div className="bo-row">
                <input
                  type="file"
                  accept="image/*"
                  onChange={handleSigUpload}
                  className="bo-field"
                />
                {sigFile && (
                  <button onClick={doSigUpload} className="bo-btn is-primary is-sm">
                    Tải lên chữ ký
                  </button>
                )}
              </div>
            )}
          </div>
          {sigs.length === 0 && <div className="bo-empty">Chưa có chữ ký nào.</div>}
          {sigs.map((s) => (
            <div key={s.id} className="bo-well bo-between">
              <div>
                <div className="bo-strong">{s.image_url}</div>
                <div className="bo-mono-muted">{s.status} · v{s.version_id} · {s.created_at}</div>
              </div>
              {mode === 'edit' && activeSig?.id === s.id && (
                <div className="bo-stack-xs">
                  <input
                    className="bo-field"
                    value={s.image_url}
                    onChange={(e) => setActiveSig({ ...s, image_url: e.target.value })}
                  />
                  <select
                    className="bo-field"
                    value={s.status}
                    onChange={(e) => setActiveSig({ ...s, status: e.target.value })}
                  >
                    <option value="ACTIVE">ACTIVE</option>
                    <option value="DELETED">DELETED</option>
                  </select>
                  <div className="bo-row">
                    <button onClick={doSigSave} className="bo-btn is-primary is-sm">Lưu thay đổi</button>
                    <button onClick={() => setActiveSig(null)} className="bo-btn is-ghost is-sm">Hủy</button>
                  </div>
                </div>
              )}
              {mode === 'edit' && activeSig?.id !== s.id && (
                <div className="bo-row">
                  <button onClick={() => setActiveSig(s)} className="bo-btn is-ghost is-sm">Sửa</button>
                  <button onClick={() => doSigDelete(s.id)} className="bo-btn is-ghost is-sm">Xoá</button>
                </div>
              )}
              {mode !== 'edit' && <img src={s.image_url} alt="Chữ ký" className="bo-img-preview" />}
            </div>
          ))}
        </div>
      )}

      {tab === 'sms-email-regs' && (
        <div className="bo-stack-xs">
          <div className="bo-well bo-between">
            <div>
              <div className="bo-strong">Đăng ký nhận SMS / Email</div>
              <div className="bo-mono-muted">Chọn mẫu thông báo, kênh, kỳ hạn, có phí hay không</div>
            </div>
            {mode === 'edit' && (
              <button onClick={addRegRow} className="bo-btn is-primary is-sm">Thêm mới</button>
            )}
          </div>
          {regs.length === 0 && <div className="bo-empty">Chưa đăng ký thông báo nào.</div>}
          {regs.map((r) => (
            <div key={r.id} className="bo-well bo-between">
              <div>
                <div className="bo-strong">{r.template_name} ({r.template_code})</div>
                <div className="bo-mono-muted">{r.channel} · {r.period} · phí: {r.has_fee ? 'có' : 'không'} · {r.status}</div>
              </div>
              {mode === 'edit' && activeReg?.id === r.id && (
                <div className="bo-stack-xs">
                  <input
                    className="bo-field"
                    value={r.template_code}
                    onChange={(e) => setActiveReg({ ...r, template_code: e.target.value })}
                  />
                  <input
                    className="bo-field"
                    value={r.template_name}
                    onChange={(e) => setActiveReg({ ...r, template_name: e.target.value })}
                  />
                  <select
                    className="bo-field"
                    value={r.channel}
                    onChange={(e) => setActiveReg({ ...r, channel: e.target.value })}
                  >
                    <option value="SMS">SMS</option>
                    <option value="EMAIL">EMAIL</option>
                  </select>
                  <select
                    className="bo-field"
                    value={r.period}
                    onChange={(e) => setActiveReg({ ...r, period: e.target.value })}
                  >
                    <option value="Thang">Tháng</option>
                    <option value="Quy">Quý</option>
                    <option value="Nam">Năm</option>
                  </select>
                  <div className="bo-row">
                    <button onClick={doRegSave} className="bo-btn is-primary is-sm">Lưu thay đổi</button>
                    <button onClick={() => setActiveReg(null)} className="bo-btn is-ghost is-sm">Hủy</button>
                  </div>
                </div>
              )}
              {mode === 'edit' && activeReg?.id !== r.id && (
                <div className="bo-row">
                  <button onClick={() => setActiveReg(r)} className="bo-btn is-ghost is-sm">Sửa</button>
                  <button onClick={() => doRegDelete(r.id)} className="bo-btn is-ghost is-sm">Xoá</button>
                </div>
              )}
            </div>
          ))}
        </div>
      )}

      {tab === 'sub-accounts' && (
        <div className="bo-stack-xs">
          <div className="bo-between">
            <div className="bo-h2">BẢNG TIỂU KHOẢN</div>
            <div className="bo-row">
              {mode === 'edit' && (
                <button type="button" onClick={openSubGrid} className="bo-btn is-primary is-sm">
                  + Thêm mới
                </button>
              )}
              <span className="bo-micro">Tổng: {subFiltered.length}</span>
            </div>
          </div>

          {/* ── Modal lưới A/L/F/S 4 dòng (AC-3) ─────────────────────────── */}
          {subGridOpen && (
            <div className="modal-overlay" onClick={() => setSubGridOpen(false)}>
              <div className="modal-card" onClick={(e) => e.stopPropagation()}>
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
                                {activeAccountTypes.map((t) => (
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
                                {activeAccountTypes.map((t) => (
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

          {/* ── Modal sửa per-row (AC-4) ─────────────────────────────────── */}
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
                    {activeAccountTypes.map((t) => (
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
                    {activeAccountTypes.map((t) => (
                      <option key={t.id} value={t.id}>
                        {t.account_type_code} - {t.account_type_name}
                      </option>
                    ))}
                  </select>
                  {SUB_TEXT_FIELDS.map((f) => (
                    <React.Fragment key={f.key}>
                      <label className="bo-field-label">{f.label}</label>
                      <input
                        className="bo-field"
                        value={subEditForm[f.key]}
                        onChange={(e) => setEditField(f.key, e.target.value)}
                        aria-label={f.label}
                      />
                    </React.Fragment>
                  ))}
                  {SUB_NUM_FIELDS.map((f) => (
                    <React.Fragment key={f.key}>
                      <label className="bo-field-label">{f.label}</label>
                      <input
                        className="bo-field num"
                        value={subEditForm[f.key]}
                        onChange={(e) => setEditField(f.key, e.target.value)}
                        aria-label={f.label}
                      />
                    </React.Fragment>
                  ))}
                  <label className="bo-field-label">Trạng thái</label>
                  <select
                    className="bo-field"
                    value={subEditForm.status}
                    onChange={(e) => setEditField('status', e.target.value)}
                    aria-label="Trạng thái"
                  >
                    <option value="ACTIVE">ACTIVE</option>
                    <option value="LOCKED">LOCKED</option>
                    <option value="CLOSED">CLOSED</option>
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

          {/* ── Listing 18 cột (AC-2) ────────────────────────────────────── */}
          <div className="bo-table-wrap">
            <table className="bo-table">
              <thead>
                <tr>
                  <th style={{ width: 120 }}>Thao tác</th>
                  <th>Loại hình</th>
                  <th>Loại hình MXV</th>
                  <th>Rõ MXV</th>
                  <th>TL an toàn MXV</th>
                  <th>TL xử lý MXV</th>
                  <th>TL cảnh báo MXV</th>
                  <th>Số tiểu khoản</th>
                  <th>Tên tiểu khoản</th>
                  <th>Rõ ký quỹ</th>
                  <th>Rõ hạn mức</th>
                  <th>TL an toàn</th>
                  <th>TL cảnh báo</th>
                  <th>TL xử lý</th>
                  <th>Ngày mở</th>
                  <th>Ngày đóng</th>
                  <th>Trạng thái</th>
                  <th>Lần cập nhật</th>
                </tr>
                <tr>
                  <th style={{ padding: '0 16px 8px' }} />
                  {filterCell('loaiHinh', 'loại hình')}
                  {filterCell('loaiHinhMxv', 'loại hình MXV')}
                  {filterCell('roMxv', 'rõ MXV')}
                  {filterCell('tlAnToanMxv', 'TL an toàn MXV')}
                  {filterCell('tlXuLyMxv', 'TL xử lý MXV')}
                  {filterCell('tlCanhBaoMxv', 'TL cảnh báo MXV')}
                  {filterCell('soTk', 'số tiểu khoản')}
                  {filterCell('tenTk', 'tên tiểu khoản')}
                  {filterCell('roKyQuy', 'rõ ký quỹ')}
                  {filterCell('roHanMuc', 'rõ hạn mức')}
                  {filterCell('tlAnToan', 'TL an toàn')}
                  {filterCell('tlCanhBao', 'TL cảnh báo')}
                  {filterCell('tlXuLy', 'TL xử lý')}
                  {filterCell('ngayMo', 'ngày mở')}
                  {filterCell('ngayDong', 'ngày đóng')}
                  {filterCell('trangThai', 'trạng thái')}
                  {filterCell('lanCapNhat', 'lần cập nhật')}
                </tr>
              </thead>
              <tbody>
                {subVisible.length === 0 && (
                  <tr>
                    <td colSpan={18} className="bo-empty">
                      {subAccounts.length === 0 ? 'Chưa có tiểu khoản nào.' : 'Không có tiểu khoản khớp bộ lọc.'}
                    </td>
                  </tr>
                )}
                {subVisible.map((s) => (
                  <tr key={s.sub_account_no}>
                    <td>
                      {mode === 'edit' ? (
                        <div className="bo-row">
                          <button type="button" onClick={() => openSubEdit(s)} className="bo-btn is-ghost is-sm">
                            Sửa
                          </button>
                          <button type="button" onClick={() => handleSubDelete(s)} className="bo-btn is-ghost is-sm">
                            Xoá
                          </button>
                        </div>
                      ) : (
                        <span className="bo-micro">—</span>
                      )}
                    </td>
                    <td>{acctTypeLabel(s.account_type_id)}</td>
                    <td>{acctTypeLabel(s.mxv_account_type_id)}</td>
                    <td>{acctTypeBasket(s.mxv_account_type_id) || '—'}</td>
                    <td className="num">{s.mxv_safe_ratio || '—'}</td>
                    <td className="num">{s.mxv_liquidation_ratio || '—'}</td>
                    <td className="num">{s.mxv_warning_ratio || '—'}</td>
                    <td className="bo-strong">{s.sub_account_no}</td>
                    <td>{s.sub_account_name || '—'}</td>
                    <td>{s.margin_group || '—'}</td>
                    <td>{s.limit_group || '—'}</td>
                    <td className="num">{s.safe_ratio || '—'}</td>
                    <td className="num">{s.warning_ratio || '—'}</td>
                    <td className="num">{s.liquidation_ratio || '—'}</td>
                    <td>{s.created_at || '—'}</td>
                    <td>{s.closed_at || '—'}</td>
                    <td>
                      <span className={`bo-pill ${s.status === 'ACTIVE' ? 'is-ok' : s.status === 'CLOSED' ? 'is-warn' : 'is-info'}`}>
                        {s.status}
                      </span>
                    </td>
                    <td>{s.updated_at || '—'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {/* ── Phân trang ────────────────────────────────────────────────── */}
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
      )}

      {tab === 'commodity-registrations' && (
        <div className="bo-stack-xs">
          <div className="bo-well bo-between">
            <div>
              <div className="bo-strong">Đăng ký GD hàng hóa</div>
              <div className="bo-mono-muted">Cây cha-con từ bảng commodities, tick cha = tick mọi con</div>
            </div>
          </div>
          {detail?.commodities.length === 0 && <div className="bo-empty">Chưa đăng ký mặt hàng nào.</div>}
          <div className="bo-tree">
            {detail?.commodities.map((g) => (
              <div key={g.commodity_group} className="bo-tree-group">
                <div className="bo-tree-header">
                  {g.commodity_group} ({detail?.commodities.length})
                </div>
                <div className="bo-tree-children">
                  {detail?.commodities.map((r) => (
                    <div key={r.commodity_code} className="bo-tree-item">
                      <span>•</span> {r.commodity_code}
                    </div>
                  ))}
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {tab === 'auth-persons' && (
        <div className="bo-stack-xs">
          <div className="bo-well bo-between">
            <div>
              <div className="bo-strong">Người được ủy quyền</div>
              <div className="bo-mono-muted">Họ tên, quan hệ, CMND/CCCD, ngày cấp, nơi cấp, hiệu lực</div>
            </div>
          </div>
          {authPersons.length === 0 && <div className="bo-empty">Chưa có người được ủy quyền.</div>}
          {authPersons.map((p) => (
            <div key={p.id} className="bo-well bo-between">
              <div>
                <div className="bo-strong">{p.full_name}</div>
                <div className="bo-mono-muted">{p.relationship} · {p.id_number}</div>
                <div className="bo-mono-muted">{p.id_issue_date} · {p.id_issue_place} · hiệu lực {p.effective_date} → {p.expiry_date}</div>
              </div>
            </div>
          ))}
        </div>
      )}

      {tab === 'online-services' && (
        <div className="bo-stack-xs">
          <div className="bo-well bo-between">
            <div>
              <div className="bo-strong">Dịch vụ trực tuyến</div>
              <div className="bo-mono-muted">Loại dịch vụ, phương thức xác thực, trạng thái</div>
            </div>
          </div>
          {onlineServices.length === 0 && <div className="bo-empty">Chưa đăng ký dịch vụ online.</div>}
          {onlineServices.map((s) => (
            <div key={s.id} className="bo-well bo-between">
              <div>
                <div className="bo-strong">{s.service_type}</div>
                <div className="bo-mono-muted">{s.auth_method}</div>
              </div>
              <span className={`bo-pill ${s.status === 'ACTIVE' ? 'is-ok' : 'is-info'}`}>{s.status}</span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
