'use client';

import { useSyncExternalStore } from 'react';

/**
 * 09-10-FIX UAT-001 — mock store DÙNG CHUNG cho 3 màn MXV
 * (mxv-submit, mxv-complete, summary).
 *
 * Lý do tồn tại: trước đây mỗi màn một mock độc lập nên duyệt DC03 ở màn này,
 * 2 màn kia không đổi — "không tự động cập nhật" đúng nghĩa đen. Store này giữ
 * MỘT nguồn sự thật trong session (không backend, không persist).
 *
 * Mọi rule nghiệp vụ (SoD, lý do bắt buộc) nằm ở đây NGUYÊN VĂN message như UI cũ.
 */

export type MxvStatus = 'CHUA_GUI' | 'DA_GUI' | 'HOAT_DONG' | 'TU_CHOI';
export type DcType = 'DC01' | 'DC02' | 'DC03';
export type DcStatus = 'PENDING' | 'APPROVED' | 'REJECTED';

export interface MxvAccount {
  sub_account_no: string;
  customer_name: string;
  account_type: 'FUTURE' | 'NANO';
  mxv_status: MxvStatus;
  sent_at: string | null;
}

export interface MxvTxn {
  dc_id: string;
  dc_type: DcType;
  sub_account_no: string;
  customer_name: string;
  status: DcStatus;
  maker_id: string;
  reason?: string;
  created_at: string;
}

interface MxvState {
  accounts: MxvAccount[];
  txns: MxvTxn[];
}

function nowStamp(): string {
  return new Date().toISOString().replace('T', ' ').substring(0, 19);
}

const initialState: MxvState = {
  accounts: [
    { sub_account_no: '045C000123-1', customer_name: 'Nguyễn Văn An', account_type: 'FUTURE', mxv_status: 'CHUA_GUI', sent_at: null },
    { sub_account_no: '045C000124-1', customer_name: 'Công ty Cổ phần Nông sản Nông Việt', account_type: 'FUTURE', mxv_status: 'CHUA_GUI', sent_at: null },
    { sub_account_no: '045C000123-2', customer_name: 'Nguyễn Văn An', account_type: 'NANO', mxv_status: 'CHUA_GUI', sent_at: null },
    { sub_account_no: '045C000125-1', customer_name: 'Trần Thị Bình', account_type: 'FUTURE', mxv_status: 'DA_GUI', sent_at: '2026-09-27 10:15:00' },
    { sub_account_no: '045C000101-1', customer_name: 'Lê Hoàng Cường', account_type: 'FUTURE', mxv_status: 'HOAT_DONG', sent_at: '2026-09-20 10:30:00' },
  ],
  txns: [
    { dc_id: 'DC01-900101', dc_type: 'DC01', sub_account_no: '045C000125-1', customer_name: 'Trần Thị Bình', status: 'PENDING', maker_id: '1001', created_at: '2026-09-27 10:15:00' },
    { dc_id: 'DC01-900102', dc_type: 'DC01', sub_account_no: '045C000123-2', customer_name: 'Nguyễn Văn An', status: 'PENDING', maker_id: '1001', created_at: '2026-09-27 11:02:00' },
  ],
};

let state: MxvState = initialState;
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((l) => l());
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function getSnapshot(): MxvState {
  return state;
}

export function useMxvStore(): MxvState {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
}

/** Root tiểu khoản (phần trước dấu '-' cuối): NANO `X-2` thuộc về FUTURE `X-1`. */
export function futureRootOf(subNo: string): string {
  const i = subNo.lastIndexOf('-');
  return i > 0 ? subNo.slice(0, i) : subNo;
}

/** HDSD: NANO chỉ được gửi sau khi FUTURE cùng root đã HOAT_DONG. */
export function nanoSendBlockReason(subNo: string): string | null {
  const acc = state.accounts.find((a) => a.sub_account_no === subNo);
  if (!acc || acc.account_type !== 'NANO' || acc.mxv_status !== 'CHUA_GUI') return null;
  const root = futureRootOf(subNo);
  const ok = state.accounts.some(
    (a) => a.account_type === 'FUTURE' && futureRootOf(a.sub_account_no) === root && a.mxv_status === 'HOAT_DONG'
  );
  return ok
    ? null
    : `Phải gửi và xác nhận tài khoản FUTURE (${root}-1) trước khi gửi NANO (HDSD 2.3.2).`;
}

export type StoreResult = { ok: true } | { ok: false; error: string };

function uid(prefix: string): string {
  return `${prefix}-${Date.now().toString().slice(-6)}`;
}

export const AUTO_CLOSE_KEY = 'sact_mxv_auto_close';

/** Toggle (a) ở màn Tự động đóng xử lý. Mặc định BẬT khi chưa set (giữ hành vi đã duyệt). */
export function isAutoCloseEnabled(): boolean {
  try {
    const v = localStorage.getItem(AUTO_CLOSE_KEY);
    return v === null ? true : v === '1';
  } catch {
    return true;
  }
}

/** Gửi yêu cầu mở TKGD lên MXV: sinh DC01 PENDING + lật tài khoản sang ĐÃ_GỬI. */
export function sendToMxv(subNo: string, makerId = '1001'): StoreResult & { dc_id?: string } {
  const acc = state.accounts.find((a) => a.sub_account_no === subNo);
  if (!acc || acc.mxv_status !== 'CHUA_GUI') {
    return { ok: false, error: 'Tài khoản không ở trạng thái chờ gửi.' };
  }
  const block = nanoSendBlockReason(subNo);
  if (block) {
    return { ok: false, error: block };
  }
  const now = nowStamp();
  const dcId = uid('DC01');
  state = {
    accounts: state.accounts.map((a) =>
      a.sub_account_no === subNo ? { ...a, mxv_status: 'DA_GUI' as const, sent_at: now } : a
    ),
    txns: [
      ...state.txns,
      { dc_id: dcId, dc_type: 'DC01', sub_account_no: subNo, customer_name: acc.customer_name, status: 'PENDING', maker_id: makerId, created_at: now },
    ],
  };
  emit();
  return { ok: true, dc_id: dcId };
}

/** Tạo GD hoàn tất (DC03) / từ chối (DC02). Từ chối bắt buộc lý do. */
export function createDecision(
  subNo: string, kind: 'DC03' | 'DC02', makerId: string, reason?: string
): StoreResult & { dc_id?: string } {
  const acc = state.accounts.find((a) => a.sub_account_no === subNo);
  if (!acc) return { ok: false, error: 'Không tìm thấy tài khoản.' };
  if (kind === 'DC02' && !reason?.trim()) {
    return { ok: false, error: 'Từ chối mở tài khoản bắt buộc nhập lý do.' };
  }
  const dcId = uid(kind);
  const now = nowStamp();
  state = {
    ...state,
    txns: [
      ...state.txns,
      {
        dc_id: dcId, dc_type: kind, sub_account_no: subNo, customer_name: acc.customer_name,
        status: 'PENDING', maker_id: makerId, reason: reason?.trim() || undefined, created_at: now,
      },
    ],
  };
  emit();
  return { ok: true, dc_id: dcId };
}

/**
 * Duyệt / Từ chối GD. SoD: cấm maker tự duyệt (message GIỮ NGUYÊN câu chữ cũ).
 * Hiệu ứng sau duyệt lan vào tài khoản — đây chính là "tự động cập nhật".
 */
export function reviewTxn(
  dcId: string, approve: boolean, actorId: string, reason?: string
): StoreResult {
  const txn = state.txns.find((t) => t.dc_id === dcId);
  if (!txn || txn.status !== 'PENDING') {
    return { ok: false, error: 'Giao dịch không còn ở trạng thái chờ duyệt.' };
  }
  if (txn.maker_id === actorId) {
    return {
      ok: false,
      error: `[SOD BREACH SEV-1]: Người duyệt (ID: ${actorId}) trùng với Người tạo (Maker ID: ${txn.maker_id}). Vi phạm nguyên tắc Bất kiêm nhiệm!`,
    };
  }
  if (!approve && !reason?.trim()) {
    return { ok: false, error: 'Từ chối giao dịch bắt buộc nhập lý do.' };
  }
  const next: DcStatus = approve ? 'APPROVED' : 'REJECTED';
  let accounts = state.accounts;
  let txns = state.txns.map((t) =>
    t.dc_id === dcId
      ? { ...t, status: next, reason: reason?.trim() || t.reason }
      : t
  );
  // UAT-002/Round-3: auto-close tuân toggle (a) — TẮT thì chỉ duyệt, không đóng gì thêm.
  const autoClose = isAutoCloseEnabled();
  if (approve && txn.dc_type === 'DC03') {
    accounts = accounts.map((a) =>
      a.sub_account_no === txn.sub_account_no ? { ...a, mxv_status: 'HOAT_DONG' as const } : a
    );
    if (autoClose) {
      txns = txns.map((t) =>
        t.dc_type === 'DC01' &&
        t.sub_account_no === txn.sub_account_no &&
        t.status === 'PENDING'
          ? { ...t, status: 'APPROVED' as const, reason: `Tự động đóng sau duyệt ${dcId}` }
          : t
      );
    }
  }
  if (approve && txn.dc_type === 'DC02') {
    accounts = accounts.map((a) =>
      a.sub_account_no === txn.sub_account_no
        ? { ...a, mxv_status: 'CHUA_GUI' as const, sent_at: null }
        : a
    );
    if (autoClose) {
      txns = txns.map((t) =>
        t.dc_type === 'DC01' &&
        t.sub_account_no === txn.sub_account_no &&
        t.status === 'PENDING'
          ? { ...t, status: 'APPROVED' as const, reason: `Tự động đóng sau duyệt ${dcId}` }
          : t
      );
    }
  }
  state = { accounts, txns };
  emit();
  return { ok: true };
}
