'use client';

/**
 * 09-54 — màn chi tiết KH: 8 tab con (chữ ký, SMS/Email, tiểu khoản, hàng hóa,
 * tài khoản NH, người ủy quyền, dịch vụ online, CCCD/giấy tờ).
 *
 * 09-56 — thiết kế lại dạng TAB: tab "Thông tin chung" dùng đúng form 29 trường
 * của màn tạo (`CustomerGeneralInfoForm`, một component chung), theo sau là 8 tab
 * chi tiết. Khối sửa 4 trường cũ bị gỡ vì PUT là full-replace entity: body thiếu
 * `customer_type`/`id_number` luôn 400, còn nếu qua được validate thì xoá trắng
 * cột hệ thống (handler 09-56 merge lại các cột đó).
 *
 * `?edit=1` từ listing mở CHẾ ĐỘ SỬA; không có param ⇒ chế độ XEM (read-only, 0 nút ghi).
 * `?tab=<key>` mở đúng tab; mặc định là "general". Lưu xong bỏ `?edit=1` để về chế độ xem.
 * House FDS v2.0, 0 hex, 0 inline-style màu (guard `web_style_guard_test.go`).
 */

import React, { useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import { useParams, useRouter, useSearchParams } from 'next/navigation';
import { getStoredSession } from '@/lib/authApi';
import {
  getCustomerDetail,
  updateCustomer,
  UsersApiError,
  type CustomerDetail,
} from '@/lib/customersApi';
import { CustomerDetailTabs, TAB_KEYS, type CustomerTabKey } from '../CustomerDetailTabs';
import {
  CustomerGeneralInfoForm,
  EMPTY_FORM,
  customerToForm,
  formToUpdateInput,
  validateCustomerForm,
  type CustomerFormValues,
} from '../CustomerGeneralInfoForm';

function errText(err: unknown): string {
  if (err instanceof UsersApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}

type TabId = 'general' | CustomerTabKey;

export default function CustomerDetailPage() {
  const params = useParams<{ id: string }>();
  const router = useRouter();
  const searchParams = useSearchParams();
  const id = decodeURIComponent(params.id);
  // 09-56-FIX: chỉ nút "Sửa" ở listing (`?edit=1`) mở chế độ ghi; mặc định là chế độ xem.
  const isEditing = searchParams.get('edit') === '1';
  const [tab, setTab] = useState<TabId>(() => {
    // 09-56 D4: `?edit=1` (nút Sửa ở listing) rơi về tab "Thông tin chung" —
    // không còn toggle "sửa toàn trang", mỗi tab tự có nút ghi của nó.
    // 09-57: deep-link `?tab=bank-accounts` fallback về `sub-accounts` (tab đã gỡ khỏi bar).
    const q = searchParams.get('tab');
    const valid = TAB_KEYS.some((t) => t.key === q);
    if (!valid && q === 'bank-accounts') return 'sub-accounts' as CustomerTabKey;
    return valid ? (q as CustomerTabKey) : 'general';
  });
  const [detail, setDetail] = useState<CustomerDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [values, setValues] = useState<CustomerFormValues>(EMPTY_FORM);
  const [baseline, setBaseline] = useState<CustomerFormValues>(EMPTY_FORM);
  const [msg, setMsg] = useState<{ text: string; type: 'ok' | 'err' } | null>(null);
  const [saving, setSaving] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const session = getStoredSession();
      const d = await getCustomerDetail(id, session?.user.id);
      setDetail(d);
      const form = customerToForm(d.customer);
      setValues(form);
      setBaseline(form);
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

  const patch = (p: Partial<CustomerFormValues>) => setValues((v) => ({ ...v, ...p }));

  const resetGeneral = () => {
    setValues(baseline);
    setMsg(null);
  };

  const saveGeneral = async () => {
    const invalid = validateCustomerForm(values, 'edit');
    if (invalid) {
      setMsg({ text: invalid, type: 'err' });
      return;
    }
    setSaving(true);
    setMsg(null);
    try {
      const session = getStoredSession();
      const updated = await updateCustomer(id, formToUpdateInput(values), session?.user.id);
      if ('customer_id' in updated) {
        const form = customerToForm(updated);
        setValues(form);
        setBaseline(form);
        setDetail((prev) => (prev ? { ...prev, customer: updated } : prev));
      } else {
        // Lane 9998 chưa nối ở màn này (D6) — nếu server trả transaction thì nạp lại.
        await load();
      }
      setMsg({ text: 'Đã lưu thông tin khách hàng.', type: 'ok' });
      // Về chế độ xem: bỏ `?edit=1`, giữ `?tab=` nếu có.
      const q = new URLSearchParams(searchParams.toString());
      q.delete('edit');
      const qs = q.toString();
      router.replace(`/backoffice/customers/${encodeURIComponent(id)}${qs ? `?${qs}` : ''}`);
    } catch (e) {
      setMsg({ text: errText(e), type: 'err' });
    } finally {
      setSaving(false);
    }
  };

  if (loading) return <div className="bo-page"><div className="bo-empty">Đang tải hồ sơ…</div></div>;
  if (error || !detail) {
    return (
      <div className="bo-page">
        <div className="bo-banner is-err">{error ?? 'Không tìm thấy hồ sơ.'}</div>
        <div className="bo-row">
          <button onClick={() => void load()} className="bo-btn is-sm is-primary">Thử lại</button>
          <Link href="/backoffice/customers" className="bo-btn is-ghost">Quay lại danh sách</Link>
        </div>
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
        <Link href="/backoffice/customers" className="bo-btn is-ghost">Quay lại danh sách</Link>
      </div>

      {msg && (
        <div role="alert" className={`bo-banner ${msg.type === 'ok' ? 'is-ok' : 'is-err'}`}>{msg.text}</div>
      )}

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

      <div className="bo-tabs">
        <button
          type="button"
          onClick={() => setTab('general')}
          className={`bo-tab ${tab === 'general' ? 'active' : ''}`}
        >
          Thông tin chung
        </button>
        {TAB_KEYS.map((t) => (
          <button
            key={t.key}
            type="button"
            onClick={() => setTab(t.key)}
            className={`bo-tab ${tab === t.key ? 'active' : ''}`}
          >
            {t.label}
          </button>
        ))}
      </div>

      {tab === 'general' ? (
        <>
          <div className="bo-card bo-stack-sm">
            <div className="bo-h2">THÔNG TIN CHUNG</div>
            <CustomerGeneralInfoForm
              values={values}
              onChange={patch}
              mode={isEditing ? 'edit' : 'view'}
              statusLabel={c.status}
              mxvLabel="—"
            />
            {isEditing ? (
              <div className="bo-between">
                <span className="bo-micro">Mã PIN chỉ khai ở màn tạo mới.</span>
                <div className="bo-row">
                  <button type="button" onClick={resetGeneral} disabled={saving} className="bo-btn is-ghost">
                    Hủy thay đổi
                  </button>
                  <button type="button" onClick={() => void saveGeneral()} disabled={saving} className="bo-btn is-primary">
                    {saving ? 'Đang lưu...' : 'Lưu thay đổi'}
                  </button>
                </div>
              </div>
            ) : (
              <div className="bo-between">
                <span className="bo-micro">Chế độ xem. Bấm &quot;Sửa&quot; ở danh sách để chỉnh sửa.</span>
              </div>
            )}
          </div>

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
        </>
      ) : (
        <div className="bo-card bo-stack-sm">
          <CustomerDetailTabs
            customerId={id}
            detail={detail}
            mode={isEditing ? 'edit' : 'view'}
            hideTabBar
            tab={tab}
            onTabChange={(k) => setTab(k)}
            onChanged={() => void load()}
          />
        </div>
      )}
    </div>
  );
}
