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
  user_id: string;
  full_name: string;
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
  address?: string;
  mailing_address?: string;
  nationality?: string;
  marital_status?: string;
  tax_code?: string;
  status: CustomerStatus;
  is_online_trading: boolean;
  is_call_trading: boolean;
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

/** Khớp `CustomerDetailResponse` (customer + 5 nhóm phụ). */
export interface CustomerDetail {
  customer: Customer;
  documents: KYCDocument[];
  bank_accounts: CustomerBankAccount[];
  auth_persons: AuthorizedPerson[];
  services: OnlineService[];
  commodities: CommodityRegistration[];
}

// ── Input (khớp `CreateCustomerRequest` / entity) ────────────────────────────

export interface CreateCustomerInput {
  customer_code?: string;
  full_name: string;
  gender?: string;
  dob?: string;
  customer_type: CustomerType;
  resident_status?: string;
  id_type?: string;
  id_number: string;
  id_issue_date?: string;
  id_issue_place?: string;
  tax_code?: string;
  nationality?: string;
  email: string;
  phone_number?: string;
  address?: string;
  mailing_address?: string;
  marital_status?: string;
  call_pin?: string;
  is_online_trading?: boolean;
  is_call_trading?: boolean;
}

export interface UpdateCustomerInput {
  customer_code?: string;
  full_name?: string;
  gender?: string;
  dob?: string;
  customer_type?: CustomerType;
  resident_status?: string;
  id_type?: string;
  id_number?: string;
  id_issue_date?: string;
  id_issue_place?: string;
  tax_code?: string;
  nationality?: string;
  email?: string;
  phone_number?: string;
  address?: string;
  mailing_address?: string;
  marital_status?: string;
  is_online_trading?: boolean;
  is_call_trading?: boolean;
  /** Nhóm dữ liệu chi tiết (5 tab phụ) — backend bỏ qua cho đến 09-61 wire persist. */
  documents?: FormKYCDocument[];
  bank_accounts?: FormBankAccount[];
  sub_accounts?: { acct_type: string; acc_kind: string; mxv_kind: string }[];
  auth_persons?: FormAuthPerson[];
  selected_commodities?: string[];
}

// ── Input tab mới (09-60) — capture client-side; backend persist = 09-61 ─────

export interface TradingTermsInput {
  agreed_terms: boolean;
  agreed_privacy: boolean;
  agreed_mxv_sharing: boolean;
  effective_date: string;
  expiry_date: string;
}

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

export async function getCustomerDetail(id: string, userId?: string): Promise<CustomerDetail> {
  const { data } = await usersFetch<CustomerDetail>(`/${encodeURIComponent(id)}`, { userId, base: CUSTOMERS_API });
  return data;
}

export async function createCustomer(input: CreateCustomerInput, userId?: string): Promise<Customer> {
  const { data } = await usersFetch<Customer>('', { method: 'POST', body: input, userId, base: CUSTOMERS_API });
  return data;
}

export async function updateCustomer(id: string, input: UpdateCustomerInput, userId?: string): Promise<Customer> {
  const { data } = await usersFetch<Customer>(`/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: input,
    userId,
    base: CUSTOMERS_API,
  });
  return data;
}

export async function submitToMxv(id: string, userId?: string): Promise<Customer> {
  const { data } = await usersFetch<Customer>(`/${encodeURIComponent(id)}/submit`, {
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
  };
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
