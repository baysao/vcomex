'use client';

/**
 * 09-53 — màn Thêm mới KH theo HDSD 2.4.1 (image22): FORM TỔNG chỉ gồm
 * Thông tin chung 29 trường. Tab "giữ màn hình khai chi tiết" (image24) rơi vào
 * 09-54 (chưa có màn chi tiết) nên nút này không hiển thị — chỉ còn 2 nút:
 *   • image32 Lưu & sinh GD 9999 (submit_gd=true) → Trang chủ Checker duyệt
 *   • image37 Lưu không sinh GD (submit_gd=false) → lưu thẳng, status PENDING_KYC
 *     (route create chỉ sinh, không duyệt — SoD bắt buộc Checker ở lane)
 *
 * 09-56 — 29 trường chuyển sang `CustomerGeneralInfoForm` (dùng CHUNG với tab
 * "Thông tin chung" của màn chi tiết). File này chỉ còn state + submit; thêm/bớt
 * trường thì sửa component chung, không sửa ở đây.
 *
 * House FDS v2.0, 0 hex, 0 inline-style màu (guard `web_style_guard_test.go`).
 */

import React, { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import {
  createCustomer,
  nextCustomerCode,
  nextCustodyAccount,
  getCustomerDetail,
  UsersApiError,
  type Customer,
  type ApprovalTransaction,
  type CustomerDetail,
} from '@/lib/customersApi';
import { errText } from '@/lib/paramsApi';
import { getStoredSession } from '@/lib/authApi';
import { CustomerDetailTabs } from '../CustomerDetailTabs';
import {
  CustomerGeneralInfoForm,
  EMPTY_FORM,
  formToCreateInput,
  validateCustomerForm,
  type CustomerFormValues,
} from '../CustomerGeneralInfoForm';

export default function CreateCustomerPage() {
  const router = useRouter();
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);
  const [createdDetail, setCreatedDetail] = useState<CustomerDetail | null>(null);
  const [values, setValues] = useState<CustomerFormValues>(EMPTY_FORM);

  const patch = (p: Partial<CustomerFormValues>) => setValues((v) => ({ ...v, ...p }));

  const generateCode = async () => {
    setMessage(null);
    try {
      const session = getStoredSession();
      patch({ customerCode: await nextCustomerCode(session?.user.id) });
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  const generateCustody = async () => {
    setMessage(null);
    try {
      const session = getStoredSession();
      patch({ custodyAccount: await nextCustodyAccount(session?.user.id) });
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  const submit = async (submitGd: boolean) => {
    const invalid = validateCustomerForm(values, 'create');
    if (invalid) {
      setMessage({ text: invalid, type: 'error' });
      return;
    }
    setIsSubmitting(true);
    setMessage(null);
    try {
      const session = getStoredSession();
      const result = await createCustomer(formToCreateInput(values, submitGd), session?.user.id);
      if ('trans_code' in result) {
        const tx = result as ApprovalTransaction;
        setMessage({
          text: `Đã sinh GD ${tx.trans_code} (id ${tx.id}). Hồ sơ ${values.customerCode || '(mã tự sinh)'} chờ Checker duyệt tại Trang chủ.`,
          type: 'success',
        });
      } else {
        const cust = result as Customer;
        setMessage({
          text: `Đã lưu hồ sơ ${cust.customer_code} (status ${cust.status}). Chưa sinh GD duyệt.`,
          type: 'success',
        });
      }
      // 09-54 D8: best-effort — nạp chi tiết để nhập 8 tab liên sau (chữ ký, SMS/Email, tiểu khoản…)
      try {
        const session = getStoredSession();
        const custId = 'customer_id' in result ? (result as Customer).customer_id : '';
        if (custId) {
          const d = await getCustomerDetail(custId, session?.user.id);
          setCreatedDetail(d);
        }
      } catch {
        /* best-effort: tab hiển thị rỗng, user tự thêm sau */
      }
      setTimeout(() => router.push('/backoffice/customers'), 1500);
    } catch (err) {
      if (err instanceof UsersApiError) {
        const detail = err.code === 'ERR_CUST_001' ? `Dữ liệu không hợp lệ: ${err.message}` : err.message;
        setMessage({ text: err.traceId ? `${detail} (trace ${err.traceId})` : detail, type: 'error' });
      } else {
        setMessage({ text: errText(err), type: 'error' });
      }
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleSubmitGD = (e: React.FormEvent) => {
    e.preventDefault();
    void submit(true);
  };

  const handleSaveOnly = () => {
    void submit(false);
  };

  return (
    <div className="bo-page">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/customers">Quản lý Khách hàng</Link>
            <span>/</span>
            <span className="bo-sub-sm">Mở hồ sơ mới</span>
          </div>
          <h1 className="bo-title">HDSD 2.4.1 - Thêm mới Khách hàng</h1>
          <p className="bo-micro">
            Form tổng gồm Thông tin chung. Thông tin chi tiết (tiểu khoản, hàng hóa, ngân hàng…)
            khai sau khi mở hồ sơ.<span className="bo-cur"> Lưu &amp; sinh GD 9999 cần Checker duyệt.</span>
          </p>
        </div>
        <Link href="/backoffice/customers" className="bo-btn is-ghost">
          Quay lại danh sách
        </Link>
      </div>

      {message && (
        <div role="alert" className={message.type === 'error' ? 'bo-banner is-err' : 'bo-banner is-ok'}>
          {message.text}
        </div>
      )}

      <form onSubmit={handleSubmitGD} className="bo-card bo-stack-sm">
        <div className="bo-h2">THÔNG TIN CHUNG</div>
        <CustomerGeneralInfoForm
          values={values}
          onChange={patch}
          mode="create"
          onGenerateCode={() => void generateCode()}
          onGenerateCustody={() => void generateCustody()}
          statusLabel="Mới tạo"
          mxvLabel="Chưa có"
        />

        <div className="bo-between">
          <Link href="/backoffice/customers" className="bo-btn is-ghost">
            Hủy bỏ
          </Link>
          <div className="bo-row">
            <button type="button" onClick={handleSaveOnly} disabled={isSubmitting} className="bo-btn is-ghost">
              {isSubmitting ? 'Đang lưu...' : 'Lưu không sinh GD'}
            </button>
            <button type="submit" disabled={isSubmitting} className="bo-btn is-primary">
              {isSubmitting ? 'Đang xử lý...' : 'Lưu & sinh GD 9999 duyệt'}
            </button>
          </div>
        </div>
      </form>

      {createdDetail && (
        <div className="bo-card bo-stack-sm" style={{ marginTop: 24 }}>
          <div className="bo-h2">THÔNG TIN CHI TIẾT</div>
          <CustomerDetailTabs
            customerId={createdDetail.customer.customer_id}
            detail={createdDetail}
            mode="edit"
          />
        </div>
      )}
    </div>
  );
}
