export type CustomerType = 'INDIVIDUAL' | 'CORPORATE';
export type CustomerStatus = 'PENDING_KYC' | 'PENDING' | 'ACTIVE' | 'REJECTED' | 'CLOSED';
export type ResidentStatus = 'DOMESTIC' | 'FOREIGN';
export type IDType = 'CCCD' | 'CMND' | 'PASSPORT' | 'TAX_CODE';

export interface KYCDocument {
  id?: number;
  customer_id?: string;
  doc_type: string;
  doc_number: string;
  issue_date?: string;
  issue_place?: string;
  front_image_url?: string;
  back_image_url?: string;
  verified?: boolean;
}

export interface CustomerBankAccount {
  id?: number;
  customer_id?: string;
  account_number: string;
  account_holder: string;
  bank_code: string;
  bank_name: string;
  bank_branch?: string;
  is_default?: boolean;
}

export interface AuthorizedPerson {
  id?: number;
  customer_id?: string;
  full_name: string;
  id_number: string;
  id_type: string;
  relationship: string;
  // 09-65: mở rộng 3 → 9 field theo HDSD (bỏ authorization_scope khỏi form).
  customer_code_ref?: string;
  phone_number?: string;
  address?: string;
  id_issue_place?: string;
  id_issue_date?: string;
  effective_date?: string;
  expiry_date?: string;
  version_id?: number;
}

export interface OnlineService {
  id?: number;
  customer_id?: string;
  service_code: string;
  service_name: string;
  is_active: boolean;
}

export interface CommodityRegistration {
  id?: number;
  customer_id?: string;
  commodity_group: string;
  commodity_code: string;
  is_active: boolean;
}

export interface Customer {
  customer_id: string;
  customer_code: string;
  user_id?: number;
  full_name: string;
  customer_type: CustomerType;
  resident_status: ResidentStatus;
  id_type: IDType;
  id_number: string;
  id_issue_date?: string;
  id_issue_place?: string;
  dob?: string;
  gender?: string;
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

export interface CustomerDetailResponse {
  customer: Customer;
  documents: KYCDocument[];
  bank_accounts: CustomerBankAccount[];
  auth_persons: AuthorizedPerson[];
  services: OnlineService[];
  commodities: CommodityRegistration[];
}
