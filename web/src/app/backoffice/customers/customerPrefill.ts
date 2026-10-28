import type { CustomerDetail } from '@/lib/customersApi';
import type { CustomerFormProps } from './edit/CustomerForm';

type InitialData = NonNullable<CustomerFormProps['initialData']>;

/**
 * 09-66: map CustomerDetail → CustomerForm initialData.
 * Dùng chung cho màn Sửa (edit/[id]) và màn Xem (view readOnly) —
 * trước đây map inline tại edit page nên view không prefill đủ tab.
 */
export function customerInitialData(detail: CustomerDetail): InitialData {
  const c = detail.customer;
  return {
    customerType: c.customer_type === 'ORGANIZATION' ? 'CORPORATE' : c.customer_type,
    fullName: c.full_name,
    gender: c.gender,
    dob: c.dob,
    residentStatus: c.resident_status === 'FOREIGN' ? 'FOREIGN' : 'DOMESTIC',
    idType: (c.id_type as 'CCCD' | 'CMND' | 'PASSPORT' | 'TAX_CODE') || 'CCCD',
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
    subAccounts: detail.sub_accounts || [],
    authPersons: (detail.auth_persons || []).map((p) => ({
      id: p.id,
      customer_id: p.customer_id,
      full_name: p.full_name,
      id_number: p.id_number,
      id_type: 'CCCD',
      relationship: p.relationship,
      customer_code_ref: p.customer_code_ref,
      phone_number: p.phone_number,
      address: p.address,
      id_issue_place: p.id_issue_place,
      id_issue_date: p.id_issue_date,
      effective_date: p.effective_date,
      expiry_date: p.expiry_date,
      version_id: p.version_id,
    })),
    isOnlineTrading: c.is_online_trading,
    isCallTrading: c.is_call_trading,
    selectedCommodities: (detail.commodities || []).map((r) => r.commodity_code),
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
  };
}
