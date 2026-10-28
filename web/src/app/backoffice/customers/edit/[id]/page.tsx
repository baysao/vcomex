'use client';

import React, { Suspense, useEffect, useState } from 'react';
import { useParams, useRouter } from 'next/navigation';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import {
  getCustomerDetail,
  updateCustomer,
  mapToUpdateCustomerInput,
  toEntityDocuments,
  toEntityAuthPersons,
  uploadDocument,
  addSignature,
  UsersApiError,
  type CustomerDetail,
} from '@/lib/customersApi';
import CustomerForm, { commoditiesFromCodes, type CustomerFormData } from '@/app/backoffice/customers/edit/CustomerForm';
import { customerInitialData } from '@/app/backoffice/customers/customerPrefill';

function errText(err: unknown): string {
  if (err instanceof UsersApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}

export default function EditCustomerPage() {
  const params = useParams<{ id: string }>();
  const id = decodeURIComponent(params.id);
  const router = useRouter();
  const [detail, setDetail] = useState<CustomerDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = React.useCallback(async () => {
    setLoading(true);
    try {
      const session = getStoredSession();
      const d = await getCustomerDetail(id, session?.user.id);
      setDetail(d);
    } catch (e) {
      setError(errText(e));
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    void load();
  }, [load]);

  // Lỗi được CustomerForm hiển thị (bọc try/catch tại component cha — ném lỗi lên).
  const handleSave = async (formData: CustomerFormData) => {
    const session = getStoredSession();
    const input = mapToUpdateCustomerInput(formData);

    // 09-61: chi tiết tab — slice trong body → backend xóa-all + chèn lại.
    input.documents = toEntityDocuments(formData.documents);
    input.bank_accounts = formData.bankAccounts;
    input.auth_persons = toEntityAuthPersons(formData.authPersons);
    input.commodities = commoditiesFromCodes(formData.selectedCommodities);
    input.is_online_trading = formData.isOnlineTrading;
    input.is_call_trading = formData.isCallTrading;
    // sub_accounts KHÔNG gửi trong PUT: tab SUBACCT dùng SubAccountsPanel
    // mode server (CRUD thật qua API create/update/deleteSubAccount).

    const updated = await updateCustomer(id, input, session?.user.id);
    // updateCustomer nhận cả luồng 9998 (ApprovalTransaction) — chỉ patch
    // detail khi server trả Customer thật.
    if ('customer_id' in updated) {
      // Chữ ký mới: upload file rồi POST /signatures (File không nằm trong PUT).
      const sig = formData.signatures[0];
      if (sig?.file) {
        const up = await uploadDocument(id, sig.file, 'SIGNATURE', session?.user.id);
        await addSignature(id, { image_url: up.url }, session?.user.id);
      }
      await load(); // nạp lại detail để thấy chữ ký/tab mới
    } else {
      await load();
    }
    setTimeout(() => {
      router.push('/backoffice/customers');
    }, 1500);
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

  // useSearchParams (CustomerForm ?tab=) bắt buộc Suspense boundary.
  return (
    <Suspense fallback={null}>
      <CustomerForm
        topSlot={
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
        }
        initialData={customerInitialData(detail)}
        onSave={handleSave}
        submitLabel="Lưu thay đổi"
        successMessage="Cập nhật thông tin khách hàng thành công!"
        customerId={id}
        onSubAccountsChanged={() => void load()}
      />
    </Suspense>
  );
}