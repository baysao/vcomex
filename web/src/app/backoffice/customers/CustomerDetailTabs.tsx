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

import React, { useState, useCallback } from 'react';
import {
  CustomerDetail,
  CustomerSignature,
  CustomerSMSEmailReg,
  uploadDocument,
  addSignature, updateSignature, deleteSignature,
  addSMSEmailReg, updateSMSEmailReg, deleteSMSEmailReg,
  addAuthorizedPerson, updateAuthorizedPerson, deleteAuthorizedPerson,
  type AuthorizedPerson,
} from '@/lib/customersApi';
import { getStoredSession } from '@/lib/authApi';
import { errText } from '@/lib/paramsApi';
import { SubAccountsPanel } from './SubAccountsPanel';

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
  const [activeAuth, setActiveAuth] = useState<AuthorizedPerson | null>(null);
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

  // ── Người ủy quyền (09-65) ────────────────────────────────────────────────

  const doAuthSave = async () => {
    if (!activeAuth) return;
    try {
      // date input → YYYY-MM-DD; entity *time.Time cần RFC3339.
      const rfc = (v?: string) => (v && !v.includes('T') ? `${v}T00:00:00Z` : v);
      const body = {
        ...activeAuth,
        id_issue_date: rfc(activeAuth.id_issue_date),
        effective_date: rfc(activeAuth.effective_date),
        expiry_date: rfc(activeAuth.expiry_date),
      };
      if (activeAuth.id) {
        await updateAuthorizedPerson(customerId, activeAuth.id, body, userId);
      } else {
        await addAuthorizedPerson(customerId, body, userId);
      }
      show('Đã lưu người ủy quyền', 'ok');
      setActiveAuth(null);
      onChanged?.();
    } catch (e) {
      show(errText(e), 'err');
    }
  };

  const doAuthDelete = async (id: number) => {
    if (!window.confirm('Xoá người ủy quyền này?')) return;
    try {
      await deleteAuthorizedPerson(customerId, id, userId);
      show('Đã xoá người ủy quyền', 'ok');
      onChanged?.();
    } catch (e) {
      show(errText(e), 'err');
    }
  };

  const addAuthRow = () => {
    setActiveAuth({
      id: 0, customer_id: customerId, full_name: '', id_number: '',
      customer_code_ref: '', relationship: 'Ủy quyền giao dịch',
      phone_number: '', address: '', id_issue_place: '', id_issue_date: '',
      effective_date: '', expiry_date: '', version_id: 0, created_at: '',
    });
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
        <SubAccountsPanel
          customerId={customerId}
          rows={detail?.sub_accounts}
          mode="server"
          readonly={mode !== 'edit'}
          onChanged={onChanged}
        />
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
              <div className="bo-mono-muted">Họ tên, CCCD, mã KH tham chiếu, SĐT, địa chỉ, nơi cấp, ngày cấp, hiệu lực, hết hiệu lực</div>
            </div>
            {mode === 'edit' && (
              <button onClick={addAuthRow} className="bo-btn is-primary is-sm">Thêm mới</button>
            )}
          </div>
          {authPersons.length === 0 && <div className="bo-empty">Chưa có người được ủy quyền.</div>}
          {authPersons.map((p) => (
            <div key={p.id} className="bo-well bo-between">
              <div>
                <div className="bo-strong">{p.full_name}</div>
                <div className="bo-mono-muted">{p.relationship} · {p.id_number} · {p.customer_code_ref}</div>
                <div className="bo-mono-muted">{p.phone_number} · {p.address}</div>
                <div className="bo-mono-muted">{p.id_issue_date} · {p.id_issue_place} · hiệu lực {p.effective_date} → {p.expiry_date}</div>
              </div>
              {mode === 'edit' && activeAuth?.id === p.id && (
                <div className="bo-stack-xs">
                  <input className="bo-field" value={activeAuth.full_name} onChange={(e) => setActiveAuth({ ...activeAuth, full_name: e.target.value })} placeholder="Họ tên" />
                  <input className="bo-field" value={activeAuth.id_number} onChange={(e) => setActiveAuth({ ...activeAuth, id_number: e.target.value })} placeholder="CCCD/CMND" />
                  <input className="bo-field" value={activeAuth.customer_code_ref ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, customer_code_ref: e.target.value })} placeholder="Mã KH tham chiếu" />
                  <input className="bo-field" value={activeAuth.phone_number ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, phone_number: e.target.value })} placeholder="SĐT" />
                  <input className="bo-field" value={activeAuth.address ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, address: e.target.value })} placeholder="Địa chỉ" />
                  <input className="bo-field" value={activeAuth.id_issue_place ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, id_issue_place: e.target.value })} placeholder="Nơi cấp" />
                  <input type="date" className="bo-field" value={activeAuth.id_issue_date ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, id_issue_date: e.target.value })} />
                  <input type="date" className="bo-field" value={activeAuth.effective_date ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, effective_date: e.target.value })} />
                  <input type="date" className="bo-field" value={activeAuth.expiry_date ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, expiry_date: e.target.value })} />
                  <div className="bo-row">
                    <button onClick={doAuthSave} className="bo-btn is-primary is-sm">Lưu thay đổi</button>
                    <button onClick={() => setActiveAuth(null)} className="bo-btn is-ghost is-sm">Hủy</button>
                  </div>
                </div>
              )}
              {mode === 'edit' && activeAuth?.id !== p.id && (
                <div className="bo-row">
                  <button onClick={() => setActiveAuth(p)} className="bo-btn is-ghost is-sm">Sửa</button>
                  <button onClick={() => doAuthDelete(p.id)} className="bo-btn is-ghost is-sm">Xoá</button>
                </div>
              )}
            </div>
          ))}
          {mode === 'edit' && activeAuth?.id === 0 && (
            <div className="bo-well bo-stack-xs">
              <input className="bo-field" value={activeAuth.full_name} onChange={(e) => setActiveAuth({ ...activeAuth, full_name: e.target.value })} placeholder="Họ tên *" />
              <input className="bo-field" value={activeAuth.id_number} onChange={(e) => setActiveAuth({ ...activeAuth, id_number: e.target.value })} placeholder="CCCD/CMND *" />
              <input className="bo-field" value={activeAuth.customer_code_ref ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, customer_code_ref: e.target.value })} placeholder="Mã KH tham chiếu" />
              <input className="bo-field" value={activeAuth.phone_number ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, phone_number: e.target.value })} placeholder="SĐT" />
              <input className="bo-field" value={activeAuth.address ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, address: e.target.value })} placeholder="Địa chỉ" />
              <input className="bo-field" value={activeAuth.id_issue_place ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, id_issue_place: e.target.value })} placeholder="Nơi cấp *" />
              <input type="date" className="bo-field" value={activeAuth.id_issue_date ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, id_issue_date: e.target.value })} />
              <input type="date" className="bo-field" value={activeAuth.effective_date ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, effective_date: e.target.value })} />
              <input type="date" className="bo-field" value={activeAuth.expiry_date ?? ''} onChange={(e) => setActiveAuth({ ...activeAuth, expiry_date: e.target.value })} />
              <div className="bo-row">
                <button onClick={doAuthSave} className="bo-btn is-primary is-sm">Lưu thay đổi</button>
                <button onClick={() => setActiveAuth(null)} className="bo-btn is-ghost is-sm">Hủy</button>
              </div>
            </div>
          )}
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
