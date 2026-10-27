'use client';

import React, { useEffect, useState } from 'react';
import { useParams, useRouter } from 'next/navigation';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import {
  getCustomerDetail,
  updateCustomer,
  mapToUpdateCustomerInput,
  toEntityDocuments,
  uploadDocument,
  addSignature,
  UsersApiError,
  type CustomerDetail,
} from '@/lib/customersApi';
import CustomerForm, { commoditiesFromCodes, type CustomerFormData } from '@/app/backoffice/customers/edit/CustomerForm';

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
    input.auth_persons = formData.authPersons;
    input.commodities = commoditiesFromCodes(formData.selectedCommodities);
    input.is_online_trading = formData.isOnlineTrading;
    input.is_call_trading = formData.isCallTrading;
    // sub_accounts KHÔNG gửi: lưới form {acct_type,acc_kind,mxv_kind} không đủ
    // trường entity.SubAccount (cần account_type_id hợp lệ) — mở tiểu khoản
    // qua tab "Tiểu khoản" ở màn chi tiết (CRUD 09-57).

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
        // 09-61: prefill 3 tab mới từ detail để edit → Lưu không mất dữ liệu.
        selectedCommodities: (detail.commodities || []).map((r) => r.commodity_code),
        terms: detail.trading_terms?.[0]
          ? {
              agreed_terms: detail.trading_terms[0].agreed_terms,
              agreed_privacy: detail.trading_terms[0].agreed_privacy,
              agreed_mxv_sharing: detail.trading_terms[0].agreed_mxv_sharing,
              effective_date: (detail.trading_terms[0].effective_date || '').slice(0, 10),
              expiry_date: (detail.trading_terms[0].expiry_date || '').slice(0, 10),
            }
          : undefined,
        signaturePreviewUrl: (detail.signatures || []).find((s) => s.status === 'ACTIVE')?.image_url,
        smsEmail: detail.sms_email?.[0]
          ? {
              channel: detail.sms_email[0].channel,
              template_code: detail.sms_email[0].template_code,
              recipient: detail.sms_email[0].recipient,
              content: detail.sms_email[0].content,
              is_active: detail.sms_email[0].is_active,
            }
          : undefined,
      }}
      onSave={handleSave}
      submitLabel="Lưu thay đổi"
      successMessage="Cập nhật thông tin khách hàng thành công!"
    />
  );
}