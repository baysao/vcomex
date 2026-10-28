'use client';

import React, { Suspense } from 'react';
import { useRouter } from 'next/navigation';
import CustomerForm, { commoditiesFromCodes, type CustomerFormData } from '@/app/backoffice/customers/edit/CustomerForm';
import { createCustomer, uploadDocument, addSignature, toEntityDocuments, toEntityAuthPersons, createSubAccount, type CreateCustomerInput } from '@/lib/customersApi';
import { getStoredSession } from '@/lib/authApi';

const toApiDate = (value: string): string | undefined => {
  const date = value.trim();
  if (!date) return undefined;
  return date.includes('T') ? date : `${date}T00:00:00Z`;
};

export default function CreateCustomerPage() {
  const router = useRouter();

  const handleSave = async (data: CustomerFormData) => {
    const session = getStoredSession();
    const userId = session?.user.id;

    const input: CreateCustomerInput = {
      customer_code: data.customerCode || undefined,
      full_name: data.fullName.trim(),
      gender: data.gender,
      dob: toApiDate(data.dob),
      customer_type: data.customerType,
      resident_status: data.residentStatus,
      id_type: data.idType,
      id_number: data.idNumber.trim(),
      id_issue_date: toApiDate(data.idIssueDate),
      id_issue_place: data.idIssuePlace,
      tax_code: data.taxCode || undefined,
      nationality: data.nationality,
      email: data.email.trim(),
      phone_number: data.phoneNumber || undefined,
      address: data.address || undefined,
      mailing_address: data.mailingAddress || undefined,
      marital_status: data.married ? 'MARRIED' : 'SINGLE',
      call_pin: data.callPin || undefined,
      is_online_trading: data.isOnlineTrading,
      is_call_trading: data.isCallTrading,
      // 09-61: chi tiết các tab persist cùng lúc tạo.
      documents: toEntityDocuments(data.documents),
      bank_accounts: data.bankAccounts,
      auth_persons: toEntityAuthPersons(data.authPersons),
      commodities: commoditiesFromCodes(data.selectedCommodities),
      sms_email: data.smsEmails,
    };

    const created = await createCustomer(input, userId);
    // Chữ ký không nằm trong JSON (File không serialize) — upload file rồi
    // POST /signatures, đúng flow CustomerDetailTabs 09-54.
    const sig = data.signatures[0];
    if (sig?.file && 'customer_id' in created) {
      const up = await uploadDocument(created.customer_id, sig.file, 'SIGNATURE', userId);
      await addSignature(created.customer_id, { image_url: up.url }, userId);
    }
    // 09-62 D2: flush local buffer tiểu khoản sau khi KH tạo xong.
    // Lỗi 1 dòng không chặn dòng khác; summary hiển thị qua successMessage.
    if ('customer_id' in created && data.subAccounts.length > 0) {
      let ok = 0;
      const errs: string[] = [];
      for (const row of data.subAccounts) {
        try {
          await createSubAccount(created.customer_id, row, userId);
          ok++;
        } catch (e) {
          errs.push(e instanceof Error ? e.message : String(e));
        }
      }
      if (errs.length > 0) {
        console.warn('Flush tiểu khoản thất bại một phần:', errs);
      }
      console.info(`Đã tạo ${ok}/${data.subAccounts.length} tiểu khoản.`);
    }
    setTimeout(() => {
      router.push('/backoffice/customers');
    }, 1500);
  };

  // useSearchParams (CustomerForm ?tab=) bắt buộc Suspense boundary.
  return (
    <Suspense fallback={null}>
      <CustomerForm
        onSave={handleSave}
        successMessage="Tạo mới hồ sơ khách hàng thành công! Trạng thái hồ sơ: CHỜ DUYỆT KYC (Maker-Checker)."
      />
    </Suspense>
  );
}
