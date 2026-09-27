/**
 * 14-06 — Client REST cho nghiep vu Vay Ky Quy (EPC-10).
 *
 * BA DIEU PHAI GIU NGUYEN TAC:
 *
 * (1) PHAN TRANG VA TIEN RA `data` — dung mot client duy nhat cho ca 4 man
 *     hinh. Neu moi man hinh tu viet `fetch` + tu boc `data` rieng, thi mot
 *     lan doi ten khoa trong envelope se phai sua 4 cho, va 3 cho se quen.
 *
 * (2) TIEN KHONG BAO GIO LA `number` (Rule #1). Server tra chuoi 4 chu so
 *     thap phan ("100000000.0000") va client giu nguyen chuoi do. KHONG
 *     `Number(...)`, KHONG `parseFloat(...)`. Xem `fmtMoney`.
 *
 * (3) `fmtMoney` cham diem nhung, KHONG dung `Intl.NumberFormat`.
 *     `Intl.NumberFormat.format()` CHAP NHAN DONG `number` — dung no bat buoc
 *     ep chuoi thanh `number`, tuc la rut lai float64, tuc la dung lai mot lan
 *     Rule #1 cam o tang UI. (PLAN 14-06 goi y dung `Intl.NumberFormat`: goi
 *     do KHONG THIEN DIEN, vi khong ep chuoi decimal thanh `number` duoc ma
 *     van khong mat chinh xac. Xem `14-06-SUMMARY.md` §3.)
 */

import type { CSSProperties } from 'react';

/** Khoa goc cua API. qua `next.config.js` rewrite => cung origin, khong can CORS. */
export const LOAN_API = '/api/v1/backoffice/loans';

// ── Envelope (fcom-api-endpoints-v2.md §1.3) ──────────────────────────────────

export interface ApiMeta {
  page: number;
  limit: number;
  total_records: number;
  total_pages: number;
}

export interface Envelope<T> {
  code: string;
  message: string;
  data: T;
  meta?: ApiMeta;
  timestamp: string;
  trace_id: string;
}

/** LoanApiError giu ca ma loi va thong diep cua server, de man hinh hien thi
 *  dung nguyen ly do (Rule #5) thay vi mot thong bao chung chung. */
export class LoanApiError extends Error {
  readonly code: string;
  readonly httpStatus: number;
  readonly traceId: string;

  constructor(code: string, message: string, httpStatus: number, traceId: string) {
    super(message);
    this.name = 'LoanApiError';
    this.code = code;
    this.httpStatus = httpStatus;
    this.traceId = traceId;
  }
}

/**
 * loanFetch goi API va boc envelope.
 *
 * Tra ve `{ data, meta }`. Nem `LoanApiError` khi:
 *   - HTTP khac 2xx, hoac
 *   - `code` khac `SUCCESS` (server co the tra 2xx kem loi nghiep vu).
 *
 * KHONG nem khi body khong phai JSON: truong hop do la loi ha tang, thong diep
 * `malformed response` hon la noi la nguoi dung sai — tranh hieu nham.
 */
export async function loanFetch<T>(
  path: string,
  init?: { method?: string; body?: unknown; userId?: string },
): Promise<{ data: T; meta?: ApiMeta }> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  if (init?.userId) headers['X-User-ID'] = init.userId;

  let response: Response;
  try {
    response = await fetch(`${LOAN_API}${path}`, {
      method: init?.method ?? 'GET',
      headers,
      body: init?.body === undefined ? undefined : JSON.stringify(init.body),
      cache: 'no-store',
    });
  } catch {
    // Server khong chay / khong tai duoc. Day KHONG phai loi nghiep vu cua
    // nguoi dung, nen thong diep phai noi ro la gi, chua ma loi nao.
    throw new LoanApiError('NETWORK', 'Khong ket noi duoc may chu API (dev: co chay `go run ./cmd/server` chua?)', 0, '');
  }

  let env: Envelope<T>;
  try {
    env = (await response.json()) as Envelope<T>;
  } catch {
    throw new LoanApiError('MALFORMED', 'Phan hoi khong phai JSON hop le', response.status, '');
  }

  if (!response.ok || env.code !== 'SUCCESS') {
    throw new LoanApiError(env.code || 'UNKNOWN', env.message || 'Khong ro nguyen do', response.status, env.trace_id);
  }
  return { data: env.data, meta: env.meta };
}

// ── DTO (khop `internal/delivery/http/loan_handler.go`) ───────────────────────

export type LoanStatus =
  | 'DRAFT' | 'PENDING_APPROVAL' | 'APPROVED' | 'ACTIVE' | 'DEFAULTED'
  | 'SETTLED' | 'REJECTED';

export interface Facility {
  facility_id: string;
  sub_account_no: string;
  product_code: string;
  status: LoanStatus;
  approved_amount: string;
  disbursed_amount: string;
  outstanding_principal: string;
  accrued_interest: string;
  total_payable: string;
  rate_snapshot?: string;
  day_count_basis?: string;
  origination_date?: string;
  due_date?: string;
  maker_id: string;
  checker_id?: string;
  version_id: number;
  created_at: string;
  updated_at: string;
}

export interface Outstanding {
  as_of: string;
  principal_outstanding: string;
  accrued_interest: string;
  total_payable: string;
  days_past_due: number;
  dpd_bucket: number;
  dpd_bucket_label: string;
  due_date?: string;
  is_bad_debt_eligible: boolean;
}

export interface LoanDetail {
  facility: Facility;
  outstanding: Outstanding;
}

export interface RepaymentResult {
  facility_id: string;
  status: LoanStatus;
  principal_paid: string;
  interest_paid: string;
  total_paid: string;
  cash_balance_before: string;
  cash_balance_after: string;
  principal_outstanding: string;
  accrued_interest: string;
  total_payable: string;
  trade_date: string;
}

export interface ExposureItem { key: string; value: string }
export interface DpdBucketItem { key: string; label: string; value: string; count: number }

export interface ExposureReport {
  as_of: string;
  facility_count: number;
  total_outstanding: string;
  total_accrued_interest: string;
  total_exposure: string;
  by_product: ExposureItem[];
  by_sub_account: ExposureItem[];
  by_status: ExposureItem[];
  by_dpd_bucket: DpdBucketItem[];
}

export interface FacilityRisk {
  facility_id: string;
  sub_account_no: string;
  product_code: string;
  status: LoanStatus;
  days_past_due: number;
  dpd_bucket: number;
  dpd_bucket_label: string;
  is_bad_debt: boolean;
  outstanding_principal: string;
  accrued_interest: string;
  exposure: string;
}

export interface PortfolioReport {
  as_of: string;
  facility_count: number;
  total_outstanding: string;
  total_accrued_interest: string;
  total_exposure: string;
  bad_debt_count: number;
  facilities: FacilityRisk[];
}

// ── Hien thi ──────────────────────────────────────────────────────────────────

/**
 * `fmtMoney` chen dau phan cach nghin VAO CHUOI, khong ep thanh `number`.
 *
 * Chuoi server co dang chuan `"100000000.0000"` (dau cham la dau thap phan, 4
 * chu so — khop `NUMERIC(18,4)`). Ta tach phan nguyen / phan thap phan roi
 * chen `.` vao phan nguyen moi 3 chu so, roi doi dau thap phan sang `,` cho
 * dung quy uoc Viet Nam.
 *
 * Toan bo xu ly la tren CHUOI: khong co `Number`, khong co `parseFloat`, khong
 * co `toLocaleString`. Mot so tien di qua `float64` se mat chinh xac o 2^53
 * (~9.0e15) — tren 1000 ty la chuyen xay ngay trong bang Backoffice.
 */
export function fmtMoney(raw: string): string {
  if (raw === '' || raw === undefined || raw === null) return '—';
  const negative = raw.startsWith('-');
  const body = negative ? raw.slice(1) : raw;
  const dot = body.indexOf('.');
  const intPart = dot < 0 ? body : body.slice(0, dot);
  const fracPart = dot < 0 ? '' : body.slice(dot + 1);

  const grouped = intPart.replace(/\B(?=(\d{3})+(?!\d))/g, '.');
  const frac = fracPart === '' ? '' : `,${fracPart}`;
  return `${negative ? '-' : ''}${grouped}${frac}`;
}

/** `fmtRate` cho lai suat: server tra 6 chu so thap phan, hien thi giu nguyen
 *  do va them `%`. KHONG chia `* 100` — phep nhan tren `number` lai la lan ep
 *  float thu hai. */
export function fmtRate(raw?: string): string {
  if (!raw) return '—';
  return `${raw.replace('.', ',')}%`;
}

/** TABULAR — Rule #4. Moi o so tien (va moi con so) phai co khoe trich dan
 *  chu so de chu so cua hang tren va hang duoi thang hang nhau. */
export const TABULAR: CSSProperties = { fontVariantNumeric: 'tabular-nums' };

/** Mau trang thai: xanh khi chay, do khi no xau, xam khi ket thuc. */
export function statusColor(status: string): { bg: string; fg: string } {
  switch (status) {
    case 'ACTIVE':
      return { bg: 'rgba(14,203,129,0.15)', fg: '#0ecb81' };
    case 'DEFAULTED':
      return { bg: 'rgba(246,70,93,0.15)', fg: '#f6465d' };
    case 'SETTLED':
    case 'REJECTED':
      return { bg: '#2b3139', fg: '#848e9c' };
    case 'APPROVED':
    case 'PENDING_APPROVAL':
      return { bg: 'rgba(252,213,53,0.15)', fg: '#fcd535' };
    default:
      return { bg: '#2b3139', fg: '#eaecef' };
  }
}
