'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { useParams } from 'next/navigation';
import { getStoredSession } from '@/lib/authApi';
import {
  getCustomerDetail,
  updateCustomer,
  UsersApiError,
  type CustomerDetail,
} from '@/lib/customersApi';

function errText(err: unknown): string {
  if (err instanceof UsersApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}

type Tab = 'documents' | 'bank-accounts' | 'authorized-persons' | 'online-services' | 'commodity-registrations';

const TABS: { key: Tab; label: string }[] = [
  { key: 'documents', label: 'Giấy tờ (KYC)' },
  { key: 'bank-accounts', label: 'Tài khoản NH' },
  { key: 'authorized-persons', label: 'Người được ủy quyền' },
  { key: 'online-services', label: 'Dịch vụ online' },
  { key: 'commodity-registrations', label: 'Đăng ký hàng hóa' },
];

export default function CustomerDetailPage() {
  const params = useParams<{ id: string }>();
  const id = decodeURIComponent(params.id);
  const [detail, setDetail] = useState<CustomerDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [tab, setTab] = useState<Tab>('documents');
  const [editing, setEditing] = useState(false);
  const [fullName, setFullName] = useState('');
  const [email, setEmail] = useState('');
  const [phone, setPhone] = useState('');
  const [address, setAddress] = useState('');
  const [saveMsg, setSaveMsg] = useState('');
  const [saving, setSaving] = useState(false);

  const load = React.useCallback(async () => {
    setLoading(true);
    try {
      const session = getStoredSession();
      const d = await getCustomerDetail(id, session?.user.id);
      setDetail(d);
      setFullName(d.customer.full_name);
      setEmail(d.customer.email);
      setPhone(d.customer.phone_number);
      setAddress(d.customer.address ?? '');
      setError(null);
    } catch (e) {
      setError(errText(e));
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    void load();
  }, [load]);

  const saveEdit = async () => {
    if (!fullName.trim() || !email.includes('@')) {
      setSaveMsg('Tên và email hợp lệ là bắt buộc.');
      return;
    }
    setSaving(true);
    try {
      const session = getStoredSession();
      const updated = await updateCustomer(
        id,
        { full_name: fullName.trim(), email: email.trim(), phone_number: phone.trim(), address: address.trim() || undefined },
        session?.user.id,
      );
      setDetail((prev) => (prev ? { ...prev, customer: updated } : prev));
      setEditing(false);
      setSaveMsg('Đã lưu thông tin khách hàng.');
    } catch (e) {
      setSaveMsg(errText(e));
    } finally {
      setSaving(false);
    }
  };

  if (loading) return <div className="bo-page"><div className="bo-empty">Đang tải hồ sơ…</div></div>;
  if (error || !detail) {
    return (
      <div className="bo-page">
        <div className="bo-banner is-err">{error ?? 'Không tìm thấy hồ sơ.'}</div>
        <button onClick={() => void load()} className="bo-btn is-sm is-primary">Thử lại</button>
        <Link href="/backoffice/customers" className="bo-btn is-ghost">Quay lại danh sách</Link>
      </div>
    );
  }

  const c = detail.customer;

  return (
    <div className="bo-page bo-page-xl">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/customers">Quản lý Khách hàng</Link>
            <span>/</span>
            <span className="bo-cur">Hồ sơ #{c.customer_code}</span>
          </div>
          <h1 className="bo-h1">{c.full_name}</h1>
        </div>
        <div className="bo-row">
          {!editing ? (
            <button onClick={() => { setEditing(true); setSaveMsg(''); }} className="bo-btn is-sm is-primary">Sửa thông tin</button>
          ) : (
            <>
              <button onClick={() => void saveEdit()} disabled={saving} className="bo-btn is-sm is-ok">{saving ? 'Đang lưu…' : 'Lưu'}</button>
              <button onClick={() => setEditing(false)} className="bo-btn is-sm is-ghost">Hủy</button>
            </>
          )}
          <Link href="/backoffice/customers" className="bo-btn is-ghost">Quay lại danh sách</Link>
        </div>
      </div>

      {saveMsg && <div className="bo-banner is-ok">{saveMsg}</div>}

      <div className="bo-detail-grid">
        <div className="bo-detail-main">
          <div className="bo-card bo-between">
            <div>
              <span className="bo-label">Trạng thái Hồ sơ</span>
              <span className="bo-ok-text">{c.status}</span>
            </div>
            <div className="bo-right">
              <span className="bo-label">Mã Lưu Ký TVKD</span>
              <span className="bo-code-primary">{c.customer_code}</span>
            </div>
          </div>

          <div className="bo-card bo-stack-sm">
            <h3 className="bo-card-title">Thông Tin Định Danh Khách Hàng</h3>
            {!editing ? (
              <div className="bo-grid2">
                <div><span className="bo-label">Họ và tên:</span><span className="bo-strong">{c.full_name}</span></div>
                <div><span className="bo-label">Loại khách hàng:</span><span className="bo-strong">{c.customer_type}</span></div>
                <div><span className="bo-label">Số CCCD/CMND:</span><span className="bo-mono-strong">{c.id_number || '—'}</span></div>
                <div><span className="bo-label">Ngày cấp / Nơi cấp:</span><span className="bo-body">{c.id_issue_date ?? '—'} - {c.id_issue_place ?? '—'}</span></div>
                <div><span className="bo-label">Email:</span><span className="bo-body">{c.email}</span></div>
                <div><span className="bo-label">Số điện thoại:</span><span className="bo-body">{c.phone_number}</span></div>
                <div className="span-all"><span className="bo-label">Địa chỉ đăng ký:</span><span className="bo-body">{c.address ?? '—'}</span></div>
              </div>
            ) : (
              <div className="bo-grid2">
                <div><label className="bo-label">Họ và tên (*)</label><input type="text" value={fullName} onChange={(e) => setFullName(e.target.value)} className="bo-field" /></div>
                <div><label className="bo-label">Email (*)</label><input type="email" value={email} onChange={(e) => setEmail(e.target.value)} className="bo-field" /></div>
                <div><label className="bo-label">Số điện thoại</label><input type="text" value={phone} onChange={(e) => setPhone(e.target.value)} className="bo-field" /></div>
                <div><label className="bo-label">Địa chỉ đăng ký</label><input type="text" value={address} onChange={(e) => setAddress(e.target.value)} className="bo-field" /></div>
              </div>
            )}
          </div>

          <div className="bo-tabs">
            {TABS.map((t) => (
              <button key={t.key} onClick={() => setTab(t.key)} className={tab === t.key ? 'bo-tab active' : 'bo-tab'}>{t.label}</button>
            ))}
          </div>

          <div className="bo-card bo-stack-sm">
            {tab === 'documents' && (
              <div className="bo-stack-xs">
                {detail.documents.length === 0 && <div className="bo-empty">Chưa có giấy tờ KYC.</div>}
                {detail.documents.map((d) => (
                  <div key={d.id} className="bo-well bo-between">
                    <div><div className="bo-strong">{d.doc_type}</div><div className="bo-mono-muted">Số: {d.doc_number}</div></div>
                    <span className={d.verified ? 'bo-pill is-ok' : 'bo-pill is-muted'}>{d.verified ? 'Đã xác minh' : 'Chưa xác minh'}</span>
                  </div>
                ))}
              </div>
            )}
            {tab === 'bank-accounts' && (
              <div className="bo-stack-xs">
                {detail.bank_accounts.length === 0 && <div className="bo-empty">Chưa có tài khoản ngân hàng.</div>}
                {detail.bank_accounts.map((b) => (
                  <div key={b.id} className="bo-well bo-between">
                    <div><div className="bo-strong">{b.bank_name} ({b.bank_code})</div><div className="bo-mono-muted">STK: {b.account_number} - Chủ TK: {b.account_holder}</div></div>
                    {b.is_default && <span className="bo-pill is-warn">Mặc định</span>}
                  </div>
                ))}
              </div>
            )}
            {tab === 'authorized-persons' && (
              <div className="bo-stack-xs">
                {detail.auth_persons.length === 0 && <div className="bo-empty">Chưa có người được ủy quyền.</div>}
                {detail.auth_persons.map((p) => (
                  <div key={p.id} className="bo-well bo-between">
                    <div><div className="bo-strong">{p.full_name}</div><div className="bo-mono-muted">{p.relationship} · {p.id_number}</div></div>
                  </div>
                ))}
              </div>
            )}
            {tab === 'online-services' && (
              <div className="bo-stack-xs">
                {detail.services.length === 0 && <div className="bo-empty">Chưa đăng ký dịch vụ online.</div>}
                {detail.services.map((s) => (
                  <div key={s.id} className="bo-well bo-between">
                    <div><div className="bo-strong">{s.service_type}</div><div className="bo-mono-muted">{s.auth_method}</div></div>
                    <span className="bo-pill is-info">{s.status}</span>
                  </div>
                ))}
              </div>
            )}
            {tab === 'commodity-registrations' && (
              <div className="bo-stack-xs">
                {detail.commodities.length === 0 && <div className="bo-empty">Chưa đăng ký mặt hàng.</div>}
                {detail.commodities.map((r) => (
                  <div key={r.id} className="bo-well bo-between">
                    <div><div className="bo-strong">{r.commodity_code}</div><div className="bo-mono-muted">{r.commodity_group}</div></div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>

        <div className="bo-detail-side">
          <div className="bo-card bo-stack-sm">
            <h3 className="bo-card-title">Lịch Sử Duyệt (Maker-Checker Audit)</h3>
            <div className="bo-stack-xs bo-xs">
              {c.approved_at && (
                <div className="bo-timeline">
                  <div className="bo-timeline-dot is-ok" />
                  <div className="bo-strong">Đã Phê Duyệt Hồ Sơ</div>
                  <div className="bo-sub-sm">Checker ID: #{c.checker_id ?? '—'}</div>
                  <div className="bo-sub-sm">{c.approved_at}</div>
                </div>
              )}
              <div className="bo-timeline">
                <div className="bo-timeline-dot is-warn" />
                <div className="bo-strong">Tạo Mới Hồ Sơ</div>
                <div className="bo-sub-sm">Maker ID: #{c.maker_id ?? '—'}</div>
                <div className="bo-sub-sm">{c.created_at}</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
