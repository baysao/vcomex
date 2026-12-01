/**
 * 09-22 — Client REST cho miền Khách hàng (customers, EPC-06, HDSD 2.3).
 *
 * Tái dùng `usersFetch`/`UsersApiError`/`ApiMeta` của `usersApi.ts` (truyền
 * `base`) — KHÔNG viết fetch/envelope mới. Một pattern duy nhất cho phân hệ
 * backoffice (giống `groupsApi.ts`).
 *
 * Kỷ luật: KHÔNG serialize/đọc `call_pin` (entity đánh dấu `json:"-"`), KHÔNG
 * log `id_number`/`phone_number`/`email` đầy đủ. Tiền không có ở màn này.
 */

import { usersFetch, UsersApiError, type ApiMeta } from './usersApi';
import { getStoredToken } from './authApi';
import type {
  KYCDocument as FormKYCDocument,
  CustomerBankAccount as FormBankAccount,
  AuthorizedPerson as FormAuthPerson,
} from '@/types/customer';

export const CUSTOMERS_API = '/api/v1/backoffice/customers';

// Re-export để các màn bắt lỗi bằng một class duy nhất, nhất quán với users/groups.
export { UsersApiError };
export type { ApiMeta };

// ── DTO (khớp `internal/delivery/http/customer_handler.go` + entity) ─────────

export type CustomerType = 'INDIVIDUAL' | 'CORPORATE' | 'ORGANIZATION';
export type CustomerStatus = 'PENDING_KYC' | 'PENDING' | 'ACTIVE' | 'REJECTED' | 'CLOSED';

export interface Customer {
  customer_id: string;
  customer_code: string;
  custody_account?: string;
  user_id: string;
  full_name: string;
  intl_name?: string;
  customer_type: CustomerType;
  resident_status: string;
  id_type: string;
  id_number: string;
  id_issue_date?: string;
  id_issue_place?: string;
  dob?: string;
  gender: string;
  email: string;
  phone_number: string;
  phone_number2?: string;
  address?: string;
  mailing_address?: string;
  nationality?: string;
  marital_status?: string;
  province?: string;
  tax_code?: string;
  tax_withholding?: boolean;
  careby_group_id?: string;
  description?: string;
  status: CustomerStatus;
  is_online_trading: boolean;
  is_call_trading: boolean;
  call_pin?: string;
  maker_id?: number;
  checker_id?: number;
  approved_at?: string;
  rejected_at?: string;
  reject_reason?: string;
  created_at: string;
  updated_at: string;
  version_id: number;
}

export interface KYCDocument {
  id: number;
  customer_id: string;
  doc_type: string;
  doc_number: string;
  issue_date: string;
  issue_place: string;
  expiry_date: string;
  file_path: string;
  verified: boolean;
  created_at: string;
}

export interface CustomerBankAccount {
  id: number;
  customer_id: string;
  account_number: string;
  account_holder: string;
  bank_code: string;
  bank_name: string;
  is_default: boolean;
  created_at: string;
}

export interface AuthorizedPerson {
  id: number;
  customer_id: string;
  id_number: string;
  customer_code_ref?: string;
  full_name: string;
  relationship: string;
  // 09-54: 6 field mới + version_id (09_38).
  phone_number?: string;
  address?: string;
  id_issue_place?: string;
  id_issue_date?: string;
  effective_date?: string;
  expiry_date?: string;
  version_id: number;
  created_at: string;
}

export interface OnlineService {
  id: number;
  customer_id: string;
  service_type: string;
  auth_method: string;
  status: string;
  registered_at: string;
}

export interface CommodityRegistration {
  id: number;
  customer_id: string;
  commodity_group: string;
  commodity_code: string;
  registered_at: string;
}

/** 09-54: tiểu khoản giao dịch (sub_accounts). */
export interface SubAccount {
  sub_account_no: string;
  account_number: string;
  customer_id: string;
  account_type: string;        // MARGIN, TRADING
  account_sub_type: string;    // NORMAL, LME, SPREAD, NANO
  sub_account_type: string;    // STANDARD, NANO, LME, SPREAD
  account_type_id: string;
  fee_scheme_id: string | null;
  cash_balance_tvkd: string;
  cash_balance_mxv: string;
  pending_deposit_mxv: string;
  pending_withdraw_mxv: string;
  pending_withdraw_bank: string;
  version_id: number;
  status: string;              // ACTIVE, LOCKED, CLOSED
  created_at: string;
  updated_at: string;
  // 09-57: 11 cột mới cho listing 18 cột (Image 1) + form lưới A/L/F/S (Image 2).
  mxv_account_type_id?: string | null;
  mxv_safe_ratio?: string | null;
  mxv_liquidation_ratio?: string | null;
  mxv_warning_ratio?: string | null;
  sub_account_name?: string | null;
  margin_group?: string | null;
  limit_group?: string | null;
  safe_ratio?: string | null;
  warning_ratio?: string | null;
  liquidation_ratio?: string | null;
  closed_at?: string | null;
}

/** Khớp `CustomerDetailResponse` (customer + 8 nhóm phụ — 09-54 thêm 3). */
export interface CustomerDetail {
  customer: Customer;
  documents: KYCDocument[];
  bank_accounts: CustomerBankAccount[];
  auth_persons: AuthorizedPerson[];
  services: OnlineService[];
  commodities: CommodityRegistration[];
  signatures: CustomerSignature[];
  sms_email_regs: CustomerSMSEmailReg[];
  sms_email: SmsEmail[];
  sub_accounts: SubAccount[];
}

/** 09-54: ảnh chữ ký upload lên disk (customer_signatures). */
export interface CustomerSignature {
  id: number;
  customer_id: string;
  image_url: string;
  status: string; // ACTIVE, DELETED (soft-delete)
  version_id: number;
  created_at: string;
  updated_at: string;
}

/** 09-54: đăng ký nhận SMS/Email theo message_templates. */
export interface CustomerSMSEmailReg {
  id: number;
  customer_id: string;
  template_code: string;
  template_name: string;
  channel: string; // SMS, EMAIL
  period: string; // Thang, Quy, Nam
  has_fee: boolean;
  status: string; // ACTIVE, DELETED
  version_id: number;
  created_at: string;
  updated_at: string;
}

/** 09-61: Đăng ký nhận SMS/Email. */
export interface SmsEmail {
  id: string;
  customer_id: string;
  channel: 'SMS' | 'EMAIL';
  template_code: string;
  recipient: string;
  content: string;
  is_active: boolean;
  version_id: number;
  created_at: string;
  updated_at: string;
}

// ── Input (khớp `CreateCustomerRequest` / entity) ────────────────────────────

export interface CreateCustomerInput {
  customer_code?: string;
  custody_account?: string;
  full_name: string;
  intl_name?: string;
  gender?: string;
  dob?: string;
  customer_type: CustomerType;
  resident_status?: string;
  id_type?: string;
  id_number: string;
  id_issue_date?: string;
  id_issue_place?: string;
  tax_code?: string;
  tax_withholding?: boolean;
  nationality?: string;
  email: string;
  phone_number?: string;
  phone_number2?: string;
  address?: string;
  mailing_address?: string;
  marital_status?: string;
  province?: string;
  careby_group_id?: string;
  description?: string;
  call_pin?: string;
  is_online_trading?: boolean;
  is_call_trading?: boolean;
  /** 09-61: tab chi tiết — persist cùng lúc tạo KH (chữ ký upload tách flow). */
  documents?: FormKYCDocument[];
  bank_accounts?: FormBankAccount[];
  auth_persons?: FormAuthPerson[];
  commodities?: { commodity_group: string; commodity_code: string }[];
  sms_email?: SmsEmailInput[];
  /** 09-53: true → sinh GD 9999 chờ CHECKER (không thì lưu thẳng). */
  submit_gd?: boolean;
}

/**
 * 09-56 — PUT full-replace entity (repo ghi cả 35 cột), nên form gửi đủ trường
 * nghiệp vụ của 29 ô "Thông tin chung". Cột hệ thống (status, maker_id,
 * customer_code khi rỗng, call_pin…) do handler giữ lại từ bản ghi hiện tại —
 * client không gửi và không được phép đặt.
 */
export interface UpdateCustomerInput {
  customer_code?: string;
  custody_account?: string;
  full_name?: string;
  intl_name?: string;
  gender?: string;
  dob?: string;
  customer_type?: CustomerType;
  resident_status?: string;
  id_type?: string;
  id_number?: string;
  id_issue_date?: string;
  id_issue_place?: string;
  tax_code?: string;
  tax_withholding?: boolean;
  nationality?: string;
  email?: string;
  phone_number?: string;
  phone_number2?: string;
  address?: string;
  mailing_address?: string;
  marital_status?: string;
  province?: string;
  careby_group_id?: string;
  description?: string;
  is_online_trading?: boolean;
  is_call_trading?: boolean;
  /**
   * 09-61: tab chi tiết — PUT partial. Slice có trong body → xóa-all + chèn
   * lại (ReplaceCustomerDetail); key vắng → giữ nguyên. Chữ ký đi flow upload
   * riêng (multipart), không nằm trong body PUT.
   */
  documents?: FormKYCDocument[];
  bank_accounts?: FormBankAccount[];
  auth_persons?: FormAuthPerson[];
  commodities?: { commodity_group: string; commodity_code: string }[];
  sms_email?: SmsEmailInput[];
}

// ── Input tab mới (09-60) — capture client-side; backend persist = 09-61 ─────

export interface SignatureInput {
  file?: File;
  previewUrl?: string;
  uploaded_at?: string;
}

export interface SmsEmailInput {
  channel: 'SMS' | 'EMAIL';
  template_code: string;
  recipient: string;
  content: string;
  is_active: boolean;
}

// ── API funcs ────────────────────────────────────────────────────────────────

export interface ListCustomersParams {
  status?: string;
  type?: string;
  q?: string;
  limit?: number;
  offset?: number;
}

export async function listCustomers(
  params: ListCustomersParams = {},
  userId?: string,
): Promise<{ customers: Customer[]; meta?: ApiMeta }> {
  const qs = new URLSearchParams();
  if (params.status) qs.set('status', params.status);
  if (params.type) qs.set('type', params.type);
  if (params.q) qs.set('q', params.q);
  qs.set('limit', String(params.limit ?? 20));
  qs.set('offset', String(params.offset ?? 0));
  const { data, meta } = await usersFetch<Customer[]>(`?${qs.toString()}`, { userId, base: CUSTOMERS_API });
  return { customers: data, meta };
}

// ── 09-69: Listing tiểu khoản kèm khách hàng (trang Nộp Sở MXV) ─────────────

export type SubAccountType = 'STANDARD' | 'NANO' | 'LME' | 'SPREAD';

export interface SubAccountWithCustomer {
  sub_account_no: string;
  account_number: string;
  customer_id?: string;
  account_type?: string;
  account_sub_type?: string;
  sub_account_type: SubAccountType;
  account_type_id: string;
  fee_scheme_id?: string;
  cash_balance_tvkd: string;
  cash_balance_mxv: string;
  pending_deposit_mxv: string;
  pending_withdraw_mxv: string;
  pending_withdraw_bank: string;
  version_id: number;
  status: string;
  created_at: string;
  updated_at: string;
  sub_account_name?: string;
  customer_code: string;
  full_name: string;
  customer_type: string;
  customer_status: string;
  id_number: string;
}

export interface ListSubAccountsParams {
  sub_account_type?: string;
  status?: string;
  q?: string;
  limit?: number;
  offset?: number;
}

export async function listSubAccounts(
  params: ListSubAccountsParams = {},
  userId?: string,
): Promise<{ items: SubAccountWithCustomer[]; meta?: ApiMeta }> {
  const qs = new URLSearchParams();
  if (params.sub_account_type) qs.set('sub_account_type', params.sub_account_type);
  if (params.status) qs.set('status', params.status);
  if (params.q) qs.set('q', params.q);
  qs.set('limit', String(params.limit ?? 20));
  qs.set('offset', String(params.offset ?? 0));
  const { data, meta } = await usersFetch<SubAccountWithCustomer[]>(`/sub-accounts?${qs.toString()}`, { userId, base: CUSTOMERS_API });
  return { items: data, meta };
}

export async function getCustomerDetail(id: string, userId?: string): Promise<CustomerDetail> {
  const { data } = await usersFetch<CustomerDetail>(`/${encodeURIComponent(id)}`, { userId, base: CUSTOMERS_API });
  return data;
}

/** ApprovalTransaction — payload lane 9999/9998/9997 (09-53). */
export interface ApprovalTransaction {
  id: string;
  trans_code: string;
  entity_type: string;
  entity_id: string;
  old_data?: string;
  new_data: string;
  status: string;
  maker_id: string;
  checker_id?: string;
  reject_reason?: string;
  created_at: string;
  approved_at?: string;
}

/** GET /customers/next-code → mã KH%06d kế tiếp (@ button trên form). */
export async function nextCustomerCode(userId?: string): Promise<string> {
  const { data } = await usersFetch<{ customer_code: string }>('/next-code', { userId, base: CUSTOMERS_API });
  return data.customer_code;
}

/** GET /customers/next-custody-account → số TK%06d kế tiếp (@ button). */
export async function nextCustodyAccount(userId?: string): Promise<string> {
  const { data } = await usersFetch<{ custody_account: string }>('/next-custody-account', { userId, base: CUSTOMERS_API });
  return data.custody_account;
}

/**
 * POST /customers — create. Khi `input.submit_gd=true` server trả ApprovalTransaction
 * (9999 PENDING); ngược lại trả Customer.
 */
export async function createCustomer(
  input: CreateCustomerInput,
  userId?: string,
): Promise<Customer | ApprovalTransaction> {
  const { data } = await usersFetch<Customer | ApprovalTransaction>('', { method: 'POST', body: input, userId, base: CUSTOMERS_API });
  return data;
}

/**
 * PUT /customers/{id} — update. `submitGd=true` → ?submit_gd=true, server trả
 * ApprovalTransaction 9998 (row chưa đổi); ngược lại full-replace như cũ.
 */
export async function updateCustomer(
  id: string,
  input: UpdateCustomerInput,
  userId?: string,
  submitGd?: boolean,
): Promise<Customer | ApprovalTransaction> {
  const qs = submitGd ? '?submit_gd=true' : '';
  const { data } = await usersFetch<Customer | ApprovalTransaction>(`/${encodeURIComponent(id)}${qs}`, {
    method: 'PUT',
    body: input,
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

/** DELETE /customers/{id} — sinh GD 9997 (soft-close khi Checker duyệt). */
export async function deleteCustomer(id: string, userId?: string): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function submitToMxv(id: string, userId?: string): Promise<ApprovalTransaction> {
  const { data } = await usersFetch<ApprovalTransaction>(`/${encodeURIComponent(id)}/submit`, {
    method: 'POST',
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function approveCustomer(id: string, note?: string, userId?: string): Promise<Customer> {
  const { data } = await usersFetch<Customer>(`/${encodeURIComponent(id)}/approve`, {
    method: 'POST',
    body: { note },
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function rejectCustomer(id: string, reason?: string, userId?: string): Promise<Customer> {
  const { data } = await usersFetch<Customer>(`/${encodeURIComponent(id)}/reject`, {
    method: 'POST',
    body: { reason },
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function completeAccountOpening(id: string, userId?: string): Promise<Customer> {
  const { data } = await usersFetch<Customer>(`/${encodeURIComponent(id)}/complete`, {
    method: 'POST',
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

// ── Mapping helper ───────────────────────────────────────────────────────────

const toApiDate = (value: string): string | undefined => {
  const date = value.trim();
  if (!date) return undefined;
  return date.includes('T') ? date : `${date}T00:00:00Z`;
};

export function mapToUpdateCustomerInput(formData: any): UpdateCustomerInput {
  return {
    customer_code: formData.customerCode || undefined,
    full_name: formData.fullName,
    gender: formData.gender,
    dob: toApiDate(formData.dob),
    customer_type: formData.customerType,
    resident_status: formData.residentStatus,
    id_type: formData.idType,
    id_number: formData.idNumber,
    id_issue_date: toApiDate(formData.idIssueDate),
    id_issue_place: formData.idIssuePlace,
    tax_code: formData.taxCode,
    nationality: formData.nationality,
    email: formData.email,
    phone_number: formData.phoneNumber,
    address: formData.address,
    mailing_address: formData.mailingAddress,
    marital_status: formData.married ? 'MARRIED' : 'SINGLE',
    is_online_trading: formData.isOnlineTrading,
    is_call_trading: formData.isCallTrading,
    sms_email: formData.smsEmails,
  };
}

/** 09-61: form KYC (front/back image) → entity KYCDocument (file_path). */
export function toEntityDocuments(docs: FormKYCDocument[]): {
  doc_type: string;
  doc_number: string;
  issue_place: string;
  file_path: string;
}[] {
  return (docs || []).map((d) => ({
    doc_type: d.doc_type,
    doc_number: d.doc_number,
    issue_place: d.issue_place || '',
    file_path: d.front_image_url || d.back_image_url || '',
  }));
}

// 09-65: form auth_persons (date input → YYYY-MM-DD) → RFC3339 cho *time.Time.
export function toEntityAuthPersons(persons: FormAuthPerson[]): FormAuthPerson[] {
  return (persons || []).map((p) => ({
    ...p,
    id_issue_date: toApiDate(p.id_issue_date || ''),
    effective_date: toApiDate(p.effective_date || ''),
    expiry_date: toApiDate(p.expiry_date || ''),
  }));
}

// ── 5 nhóm phụ (sub-resources) ───────────────────────────────────────────────

export async function getDocuments(id: string, userId?: string): Promise<KYCDocument[]> {
  const { data } = await usersFetch<KYCDocument[]>(`/${encodeURIComponent(id)}/documents`, { userId, base: CUSTOMERS_API });
  return data;
}

export async function addDocument(id: string, doc: Omit<KYCDocument, 'id' | 'created_at'>, userId?: string): Promise<KYCDocument> {
  const { data } = await usersFetch<KYCDocument>(`/${encodeURIComponent(id)}/documents`, {
    method: 'POST',
    body: doc,
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function getBankAccounts(id: string, userId?: string): Promise<CustomerBankAccount[]> {
  const { data } = await usersFetch<CustomerBankAccount[]>(`/${encodeURIComponent(id)}/bank-accounts`, { userId, base: CUSTOMERS_API });
  return data;
}

export async function addBankAccount(id: string, bank: Omit<CustomerBankAccount, 'id' | 'created_at'>, userId?: string): Promise<CustomerBankAccount> {
  const { data } = await usersFetch<CustomerBankAccount>(`/${encodeURIComponent(id)}/bank-accounts`, {
    method: 'POST',
    body: bank,
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function getAuthorizedPersons(id: string, userId?: string): Promise<AuthorizedPerson[]> {
  const { data } = await usersFetch<AuthorizedPerson[]>(`/${encodeURIComponent(id)}/authorized-persons`, { userId, base: CUSTOMERS_API });
  return data;
}

// 09-65: lookup hệ thống theo CCCD/CMND (ACTIVE) để auto-fill form ủy quyền.
export interface CustomerLookup {
  customer_code_ref?: string;
  full_name?: string;
  phone_number?: string;
  address?: string;
  id_issue_place?: string;
  id_issue_date?: string;
}

export async function lookupCustomerByIdNumber(idNumber: string): Promise<CustomerLookup | null> {
  try {
    const { data } = await usersFetch<CustomerLookup>(
      `/lookup-by-id-number?id_number=${encodeURIComponent(idNumber)}`,
      { base: CUSTOMERS_API },
    );
    return data;
  } catch {
    // 404 = không có KH ACTIVE → form chỉ cần hiển thị empty.
    return null;
  }
}

export async function addAuthorizedPerson(id: string, person: Omit<AuthorizedPerson, 'id' | 'created_at'>, userId?: string): Promise<AuthorizedPerson> {
  const { data } = await usersFetch<AuthorizedPerson>(`/${encodeURIComponent(id)}/authorized-persons`, {
    method: 'POST',
    body: person,
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function getOnlineServices(id: string, userId?: string): Promise<OnlineService[]> {
  const { data } = await usersFetch<OnlineService[]>(`/${encodeURIComponent(id)}/online-services`, { userId, base: CUSTOMERS_API });
  return data;
}

export async function registerOnlineService(id: string, svc: Omit<OnlineService, 'id' | 'registered_at'>, userId?: string): Promise<OnlineService> {
  const { data } = await usersFetch<OnlineService>(`/${encodeURIComponent(id)}/online-services`, {
    method: 'POST',
    body: svc,
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function getCommodityRegistrations(id: string, userId?: string): Promise<CommodityRegistration[]> {
  const { data } = await usersFetch<CommodityRegistration[]>(`/${encodeURIComponent(id)}/commodity-registrations`, { userId, base: CUSTOMERS_API });
  return data;
}

export async function registerCommodity(id: string, reg: Omit<CommodityRegistration, 'id' | 'registered_at'>, userId?: string): Promise<CommodityRegistration> {
  const { data } = await usersFetch<CommodityRegistration>(`/${encodeURIComponent(id)}/commodity-registrations`, {
    method: 'POST',
    body: reg,
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

// ── 09-54: PUT/DELETE mở rộng sub-resource cũ ────────────────────────────────

export async function updateBankAccount(
  id: string,
  bankId: number,
  bank: Omit<CustomerBankAccount, 'id' | 'customer_id' | 'created_at'>,
  userId?: string,
): Promise<CustomerBankAccount> {
  const { data } = await usersFetch<CustomerBankAccount>(
    `/${encodeURIComponent(id)}/bank-accounts/${bankId}`,
    { method: 'PUT', body: bank, userId, base: CUSTOMERS_API },
  );
  return data;
}

export async function deleteBankAccount(id: string, bankId: number, userId?: string): Promise<void> {
  await usersFetch<{ deleted: boolean }>(`/${encodeURIComponent(id)}/bank-accounts/${bankId}`, {
    method: 'DELETE',
    userId,
    base: CUSTOMERS_API,
  });
}

export async function updateAuthorizedPerson(
  id: string,
  authId: number,
  person: Omit<AuthorizedPerson, 'id' | 'customer_id' | 'created_at'>,
  userId?: string,
): Promise<AuthorizedPerson> {
  const { data } = await usersFetch<AuthorizedPerson>(
    `/${encodeURIComponent(id)}/authorized-persons/${authId}`,
    { method: 'PUT', body: person, userId, base: CUSTOMERS_API },
  );
  return data;
}

export async function deleteAuthorizedPerson(id: string, authId: number, userId?: string): Promise<void> {
  await usersFetch<{ deleted: boolean }>(`/${encodeURIComponent(id)}/authorized-persons/${authId}`, {
    method: 'DELETE',
    userId,
    base: CUSTOMERS_API,
  });
}

export async function updateOnlineService(
  id: string,
  svcId: number,
  svc: Omit<OnlineService, 'id' | 'customer_id' | 'registered_at'>,
  userId?: string,
): Promise<OnlineService> {
  const { data } = await usersFetch<OnlineService>(
    `/${encodeURIComponent(id)}/online-services/${svcId}`,
    { method: 'PUT', body: svc, userId, base: CUSTOMERS_API },
  );
  return data;
}

export async function deleteOnlineService(id: string, svcId: number, userId?: string): Promise<void> {
  await usersFetch<{ deleted: boolean }>(`/${encodeURIComponent(id)}/online-services/${svcId}`, {
    method: 'DELETE',
    userId,
    base: CUSTOMERS_API,
  });
}

export async function updateCommodityRegistration(
  id: string,
  regId: number,
  reg: Omit<CommodityRegistration, 'id' | 'customer_id' | 'registered_at'>,
  userId?: string,
): Promise<CommodityRegistration> {
  const { data } = await usersFetch<CommodityRegistration>(
    `/${encodeURIComponent(id)}/commodity-registrations/${regId}`,
    { method: 'PUT', body: reg, userId, base: CUSTOMERS_API },
  );
  return data;
}

export async function deleteCommodityRegistration(id: string, regId: number, userId?: string): Promise<void> {
  await usersFetch<{ deleted: boolean }>(`/${encodeURIComponent(id)}/commodity-registrations/${regId}`, {
    method: 'DELETE',
    userId,
    base: CUSTOMERS_API,
  });
}

// ── 09-54: chữ ký CRUD ───────────────────────────────────────────────────────

export async function getSignatures(id: string, userId?: string): Promise<CustomerSignature[]> {
  const { data } = await usersFetch<CustomerSignature[]>(`/${encodeURIComponent(id)}/signatures`, { userId, base: CUSTOMERS_API });
  return data;
}

export async function addSignature(id: string, sig: { image_url: string }, userId?: string): Promise<CustomerSignature> {
  const { data } = await usersFetch<CustomerSignature>(`/${encodeURIComponent(id)}/signatures`, {
    method: 'POST',
    body: sig,
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function updateSignature(
  id: string,
  sigId: number,
  sig: { image_url: string; version_id: number },
  userId?: string,
): Promise<CustomerSignature> {
  const { data } = await usersFetch<CustomerSignature>(`/${encodeURIComponent(id)}/signatures/${sigId}`, {
    method: 'PUT',
    body: sig,
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function deleteSignature(id: string, sigId: number, userId?: string): Promise<void> {
  await usersFetch<{ deleted: boolean }>(`/${encodeURIComponent(id)}/signatures/${sigId}`, {
    method: 'DELETE',
    userId,
    base: CUSTOMERS_API,
  });
}

// ── 09-54: SMS/Email CRUD ────────────────────────────────────────────────────

export async function getSMSEmailRegs(id: string, userId?: string): Promise<CustomerSMSEmailReg[]> {
  const { data } = await usersFetch<CustomerSMSEmailReg[]>(`/${encodeURIComponent(id)}/sms-email-regs`, { userId, base: CUSTOMERS_API });
  return data;
}

export async function addSMSEmailReg(
  id: string,
  reg: { template_code: string; template_name: string; channel: string; period?: string; has_fee?: boolean },
  userId?: string,
): Promise<CustomerSMSEmailReg> {
  const { data } = await usersFetch<CustomerSMSEmailReg>(`/${encodeURIComponent(id)}/sms-email-regs`, {
    method: 'POST',
    body: reg,
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function updateSMSEmailReg(
  id: string,
  regId: number,
  reg: { template_code: string; template_name: string; channel: string; period: string; has_fee: boolean; version_id: number },
  userId?: string,
): Promise<CustomerSMSEmailReg> {
  const { data } = await usersFetch<CustomerSMSEmailReg>(`/${encodeURIComponent(id)}/sms-email-regs/${regId}`, {
    method: 'PUT',
    body: reg,
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function deleteSMSEmailReg(id: string, regId: number, userId?: string): Promise<void> {
  await usersFetch<{ deleted: boolean }>(`/${encodeURIComponent(id)}/sms-email-regs/${regId}`, {
    method: 'DELETE',
    userId,
    base: CUSTOMERS_API,
  });
}

// ── 09-57: CRUD tiểu khoản (sub-accounts) — tab "Tiểu khoản" ─────────────────

export async function createSubAccount(
  id: string,
  sub: Omit<SubAccount, 'id' | 'created_at' | 'updated_at' | 'version_id' | 'status'> & {
    version_id?: number;
  },
  userId?: string,
): Promise<SubAccount> {
  const { data } = await usersFetch<SubAccount>(`/${encodeURIComponent(id)}/sub-accounts`, {
    method: 'POST',
    body: sub,
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function updateSubAccount(
  id: string,
  subAccountNo: string,
  sub: Omit<SubAccount, 'id' | 'created_at' | 'updated_at' | 'version_id' | 'status'> & {
    version_id?: number;
  },
  userId?: string,
): Promise<SubAccount> {
  const { data } = await usersFetch<SubAccount>(`/${encodeURIComponent(id)}/sub-accounts/${encodeURIComponent(subAccountNo)}`, {
    method: 'PUT',
    body: sub,
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function deleteSubAccount(id: string, subAccountNo: string, userId?: string): Promise<void> {
  await usersFetch<{ deleted: boolean }>(`/${encodeURIComponent(id)}/sub-accounts/${encodeURIComponent(subAccountNo)}`, {
    method: 'DELETE',
    userId,
    base: CUSTOMERS_API,
  });
}

// ── 09-54: multipart upload (FormData → disk) ────────────────────────────────

/**
 * POST /customers/{id}/documents/upload — multipart FormData. KHÔNG dùng
 * `usersFetch` (nó luôn JSON.stringify body); tự fetch như `exportSystemParamsCsv`
 * nhưng với FormData (browser tự set Content-Type + boundary).
 */
export async function uploadDocument(
  id: string,
  file: File,
  docType: string,
  userId?: string,
): Promise<{ document_id: number; url: string; file_path: string }> {
  const fd = new FormData();
  fd.append('file', file);
  fd.append('doc_type', docType);
  const headers: Record<string, string> = {};
  if (userId) headers['X-User-ID'] = userId;
  const token = getStoredToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;

  let res: Response;
  try {
    res = await fetch(`${CUSTOMERS_API}/${encodeURIComponent(id)}/documents/upload`, {
      method: 'POST',
      headers,
      body: fd,
      cache: 'no-store',
    });
  } catch {
    throw new UsersApiError('NETWORK', 'Không kết nối được máy chủ API', 0, '');
  }
  const env = (await res.json().catch(() => null)) as
    | { code?: string; message?: string; data?: { document_id: number; url: string; file_path: string } }
    | null;
  if (!res.ok || !env?.data) {
    throw new UsersApiError(env?.code ?? String(res.status), env?.message ?? 'Upload thất bại', res.status, '');
  }
  return env.data;
}
