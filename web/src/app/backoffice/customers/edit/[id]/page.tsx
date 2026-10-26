'use client';

import React, { useEffect, useState } from 'react';
import { useParams, useRouter } from 'next/navigation';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import {
  getCustomerDetail,
  updateCustomer,
  mapToUpdateCustomerInput,
  UsersApiError,
  type CustomerDetail,
} from '@/lib/customersApi';
import CustomerForm, { type CustomerFormData } from '@/app/backoffice/customers/edit/CustomerForm';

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

    // 5 nhóm dữ liệu chi tiết
    input.documents = formData.documents;
    input.bank_accounts = formData.bankAccounts;
    input.sub_accounts = formData.subAccounts;
    input.auth_persons = formData.authPersons;
    input.is_online_trading = formData.isOnlineTrading;
    input.is_call_trading = formData.isCallTrading;
    input.selected_commodities = formData.selectedCommodities;

    const updated = await updateCustomer(id, input, session?.user.id);
    // updateCustomer nhận cả luồng 9998 (ApprovalTransaction) — chỉ patch
    // detail khi server trả Customer thật.
    if ('customer_id' in updated) {
      setDetail((prev) => (prev ? { ...prev, customer: updated } : prev));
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

  return (
    <CustomerForm
      initialData={{
        customerType:
          c.customer_type === 'ORGANIZATION' ? 'CORPORATE' : c.customer_type,
        fullName: c.full_name,
        gender: c.gender,
        dob: c.dob,
        residentStatus: c.resident_status === 'FOREIGN' ? 'FOREIGN' : 'DOMESTIC',
        idType:
          (c.id_type as 'CCCD' | 'CMND' | 'PASSPORT' | 'TAX_CODE') || 'CCCD',
        idNumber: c.id_number,
        idIssueDate: c.id_issue_date,
        idIssuePlace: c.id_issue_place,
        taxCode: c.tax_code,
        nationality: c.nationality,
        email: c.email,
        phoneNumber: c.phone_number,
        address: c.address ?? '',
        mailingAddress: c.mailing_address,
        married: c.marital_status === 'MARRIED',
        documents: (detail.documents || []).map((d) => ({
          id: d.id,
          customer_id: d.customer_id,
          doc_type: d.doc_type,
          doc_number: d.doc_number,
          issue_place: d.issue_place,
          front_image_url: d.doc_type === 'CCCD_FRONT' ? d.file_path : '',
          back_image_url: d.doc_type === 'CCCD_BACK' ? d.file_path : '',
        })),
        bankAccounts: detail.bank_accounts || [],
        authPersons: (detail.auth_persons || []).map((p) => ({
          id: p.id,
          customer_id: p.customer_id,
          full_name: p.full_name,
          id_number: p.id_number,
          id_type: 'CCCD',
          relationship: p.relationship,
          authorization_scope: 'Toàn phần',
        })),
        isOnlineTrading: c.is_online_trading,
        isCallTrading: c.is_call_trading,
      }}
      onSave={handleSave}
      submitLabel="Lưu thay đổi"
      successMessage="Cập nhật thông tin khách hàng thành công!"
    />
  );
}