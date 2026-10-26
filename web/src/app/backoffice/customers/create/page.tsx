'use client';

import React from 'react';
import { useRouter } from 'next/navigation';
import CustomerForm, { type CustomerFormData } from '@/app/backoffice/customers/edit/CustomerForm';
import { createCustomer, type CreateCustomerInput } from '@/lib/customersApi';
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
    };

    await createCustomer(input, userId);
    setTimeout(() => {
      router.push('/backoffice/customers');
    }, 1500);
  };

  return (
    <CustomerForm
      onSave={handleSave}
      successMessage="Tạo mới hồ sơ khách hàng thành công! Trạng thái hồ sơ: CHỜ DUYỆT KYC (Maker-Checker)."
    />
  );
}
