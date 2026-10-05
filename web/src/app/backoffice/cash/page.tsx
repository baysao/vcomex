'use client';

import React, { useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import { useBackoffice } from '../context';
import { getStoredSession } from '@/lib/authApi';
import {
  listTransactions,
  updateTransactionStatus,
  fmtMoney,
  TABULAR,
  errText,
  UsersApiError,
  type CashTransaction,
} from '@/lib/cashApi';

type TransStatus = 'ALL' | 'PENDING' | 'APPROVED' | 'REJECTED';

const TRANS_CODE_LABEL: Record<string, string> = {
  DT01: 'Nộp KQ MXV', DT02: 'Duyệt nộp MXV', DT31: 'Rút KQ MXV',
  DT33: 'Duyệt rút MXV', DT60: 'Rút tiền NH', DT62: 'Duyệt rút NH',
};

const FILTER_LABEL: Record<TransStatus, string> = {
  ALL: 'Tất cả',
  PENDING: 'Chờ duyệt',
  APPROVED: 'Đã duyệt',
  REJECTED: 'Đã từ chối',
};

const STATUS_PILL: Record<string, { cls: string; label: string }> = {
  PENDING: { cls: 'bo-pill is-warn', label: 'Chờ duyệt' },
  PENDING_APPROVAL: { cls: 'bo-pill is-warn', label: 'Chờ duyệt' },
  APPROVED: { cls: 'bo-pill is-ok', label: 'Đã duyệt' },
  COMPLETED: { cls: 'bo-pill is-ok', label: 'Đã duyệt' },
  REJECTED: { cls: 'bo-pill is-err', label: 'Từ chối' },
};

function isPending(s: string): boolean {
  return s === 'PENDING' || s === 'PENDING_APPROVAL';
}

export default function CashApprovalPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [filter, setFilter] = useState<TransStatus>('ALL');
  const [txns, setTxns] = useState<CashTransaction[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [acting, setActing] = useState(false);
  const [confirmModal, setConfirmModal] = useState<{ txn: CashTransaction; action: 'approve' | 'reject' } | null>(null);
  const [rejectReason, setRejectReason] = useState('');

  const load = useCallback(async () => {
    const session = getStoredSession();
    setLoading(true);
    try {
      const res = await listTransactions({ limit: 100, offset: 0 }, session?.user.id);
      setTxns(res.transactions);
      setError(null);
    } catch (e) {
      setError(errText(e));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const filtered = filter === 'ALL' ? txns : txns.filter((t) => {
    if (filter === 'PENDING') return isPending(t.status);
    if (filter === 'APPROVED') return t.status === 'APPROVED' || t.status === 'COMPLETED';
    return t.status === 'REJECTED';
  });
  const pendingCount = txns.filter((t) => isPending(t.status)).length;

  const confirmAction = async () => {
    if (!confirmModal) return;
    setActing(true);
    try {
      const session = getStoredSession();
      const updated = await updateTransactionStatus(
        confirmModal.txn.trans_id,
        confirmModal.action === 'approve'
          ? { status: 'APPROVED', checker_id: currentUserId }
          : { status: 'REJECTED', checker_id: currentUserId, reject_reason: rejectReason || undefined },
        session?.user.id,
      );
      setTxns((prev) => prev.map((t) => (t.trans_id === updated.trans_id ? updated : t)));
      setConfirmModal(null);
      setRejectReason('');
      setError(null);
    } catch (e) {
      setError(e instanceof UsersApiError && e.traceId ? `${e.message} (trace ${e.traceId})` : e instanceof Error ? e.message : 'Lỗi không xác định');
    } finally {
      setActing(false);
    }
  };

  return (
    <div className="bo-page">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/cash/management" className="bo-crumb">
              Quản trị tiền
            </Link>
            <span>/</span>
            <span className="bo-sub-sm">Duyệt Tiền</span>
          </div>
          <h1 className="bo-title">Duyệt Tiền Maker-Checker (SoD)</h1>
          <p className="bo-micro">
            Maker tạo lệnh, Checker phê duyệt — maker không được tự duyệt lệnh của mình (HDSD 2.4)
          </p>
        </div>
        <div className="bo-row">
          <span className="bo-pill is-warn">Chờ duyệt: {pendingCount}</span>
          <button onClick={() => void load()} disabled={loading} className="bo-btn is-sm is-ghost">Tải lại</button>
        </div>
      </div>

      <div className="bo-tabs">
        {(['ALL', 'PENDING', 'APPROVED', 'REJECTED'] as TransStatus[]).map((s) => (
          <button
            key={s}
            onClick={() => setFilter(s)}
            className={filter === s ? 'bo-tab active' : 'bo-tab'}
          >
            {FILTER_LABEL[s]}
          </button>
        ))}
      </div>

      {loading && <div className="bo-card bo-sub-sm">Đang tải giao dịch…</div>}
      {error && <div className="bo-card bo-stack-xs"><div className="bo-pill is-err">Lỗi</div><div className="bo-sub-sm">{error}</div></div>}

      {!loading && !error && (
      <div className="bo-table-wrap">
        <table className="bo-table">
          <thead>
            <tr className="bo-table">
              {['Mã GD', 'Thời gian', 'Tiểu khoản', 'Loại GD', 'Số tiền (VND)', 'Maker', 'Checker', 'Trạng thái', 'Thao tác'].map((h) => (
                <th key={h} className={h === 'Số tiền (VND)' ? 'py-3 px-4 text-right' : 'py-3 px-4'}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody className="bo-tbody">
            {filtered.map((txn) => {
              const isMaker = txn.maker_id === currentUserId;
              const canAct = isPending(txn.status) && !isMaker && (currentRole === 'ROLE_CHECKER' || currentRole === 'ROLE_ADMIN');
              const sc = STATUS_PILL[txn.status] ?? STATUS_PILL.PENDING;

              return (
                <tr key={txn.trans_id} className="">
                  <td className="primary nowrap">#{txn.trans_id}</td>
                  <td className="py-3 px-4 muted nowrap">{txn.created_at}</td>
                  <td className="py-3 px-4 font-mono">{txn.sub_account_no}</td>
                  <td className="py-3 px-4">
                    <span className="bo-pill is-info">{txn.trans_code}</span>
                    <span className="bo-micro"> {TRANS_CODE_LABEL[txn.trans_code] || ''}</span>
                  </td>
                  <td className="num primary" style={TABULAR}>
                    {fmtMoney(txn.amount)} VND
                  </td>
                  <td className="py-3 px-4 muted">{txn.maker_id}</td>
                  <td className="py-3 px-4 muted">{txn.checker_id || '-'}</td>
                  <td className="py-3 px-4 text-center">
                    <span className={sc.cls}>{sc.label}</span>
                  </td>
                  <td className="py-3 px-4">
                    {isPending(txn.status) && (
                      <div className="bo-row">
                        <button
                          disabled={!canAct || acting}
                          onClick={() => canAct && setConfirmModal({ txn, action: 'approve' })}
                          title={isMaker ? 'SoD: Bạn là Maker tạo lệnh này, không được tự duyệt!' : ''}
                          className="bo-btn is-sm is-ok"
                        >Duyệt</button>
                        <button
                          disabled={!canAct || acting}
                          onClick={() => canAct && setConfirmModal({ txn, action: 'reject' })}
                          className="bo-btn is-sm is-danger"
                        >Từ chối</button>
                      </div>
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
        {filtered.length === 0 && <div className="bo-sub-sm bo-center-text">Không có giao dịch nào.</div>}
      </div>
      )}

      {confirmModal && (
        <div className="modal-overlay" onClick={() => setConfirmModal(null)}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <h3 className="bo-title">
              {confirmModal.action === 'approve' ? 'Xác nhận Duyệt' : 'Xác nhận Từ chối'}
            </h3>
            <div className="bo-stack-2xs">
              <div className="bo-micro">
                Mã GD: <strong className="bo-strong">#{confirmModal.txn.trans_id}</strong>
              </div>
              <div className="bo-micro">
                Số tiền: <strong className="bo-strong" style={TABULAR}>
                  {fmtMoney(confirmModal.txn.amount)} VND
                </strong>
              </div>
              <div className="bo-micro">
                Tiểu khoản: <strong className="bo-strong">{confirmModal.txn.sub_account_no}</strong>
              </div>
              {confirmModal.action === 'reject' && (
                <div>
                  <label className="bo-label">Lý do từ chối:</label>
                  <textarea rows={2} value={rejectReason} onChange={(e) => setRejectReason(e.target.value)} className="bo-field" />
                </div>
              )}
            </div>
            <div className="bo-row">
              <button onClick={() => setConfirmModal(null)} className="bo-btn is-sm is-ghost">Hủy</button>
              <button
                onClick={() => void confirmAction()}
                disabled={acting}
                className={confirmModal.action === 'approve' ? 'bo-btn is-sm is-ok' : 'bo-btn is-sm is-danger'}
              >
                {confirmModal.action === 'approve' ? 'Duyệt' : 'Từ chối'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
