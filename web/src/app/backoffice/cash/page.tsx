'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useBackoffice } from '../context';

type TransStatus = 'ALL' | 'PENDING' | 'APPROVED' | 'REJECTED';

interface CashTxn {
  id: number;
  time: string;
  subAccount: string;
  transCode: string;
  amount: number;
  maker: string;
  checker: string | null;
  status: 'PENDING' | 'APPROVED' | 'REJECTED';
}

const MOCK_TXNS: CashTxn[] = [
  { id: 10001, time: '2026-09-24 09:15:00', subAccount: '045C000123-1', transCode: 'DT01', amount: 100000000, maker: 'user-001', checker: null, status: 'PENDING' },
  { id: 10002, time: '2026-09-24 09:20:00', subAccount: '045C000456-1', transCode: 'DT31', amount: 50000000, maker: 'user-003', checker: null, status: 'PENDING' },
  { id: 10003, time: '2026-09-24 09:30:00', subAccount: '045C000789-1', transCode: 'DT60', amount: 200000000, maker: 'user-001', checker: null, status: 'PENDING' },
  { id: 10004, time: '2026-09-24 08:00:00', subAccount: '045C000123-1', transCode: 'DT01', amount: 75000000, maker: 'user-003', checker: 'user-002', status: 'APPROVED' },
  { id: 10005, time: '2026-09-24 08:10:00', subAccount: '045C000456-1', transCode: 'DT60', amount: 30000000, maker: 'user-001', checker: 'user-002', status: 'REJECTED' },
];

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

const STATUS_PILL: Record<CashTxn['status'], { cls: string; label: string }> = {
  PENDING: { cls: 'bo-pill is-warn', label: 'Chờ duyệt' },
  APPROVED: { cls: 'bo-pill is-ok', label: 'Đã duyệt' },
  REJECTED: { cls: 'bo-pill is-err', label: 'Từ chối' },
};

function formatVND(n: number) {
  return n.toLocaleString('vi-VN') + ' VND';
}

export default function CashApprovalPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [filter, setFilter] = useState<TransStatus>('ALL');
  const [txns, setTxns] = useState(MOCK_TXNS);
  const [confirmModal, setConfirmModal] = useState<{ txn: CashTxn; action: 'approve' | 'reject' } | null>(null);

  const filtered = filter === 'ALL' ? txns : txns.filter((t) => t.status === filter);
  const pendingCount = txns.filter((t) => t.status === 'PENDING').length;

  const handleAction = (txn: CashTxn, action: 'approve' | 'reject') => {
    setConfirmModal({ txn, action });
  };

  const confirmAction = () => {
    if (!confirmModal) return;
    setTxns((prev) =>
      prev.map((t) =>
        t.id === confirmModal.txn.id
          ? { ...t, status: confirmModal.action === 'approve' ? 'APPROVED' as const : 'REJECTED' as const, checker: currentUserId }
          : t
      )
    );
    setConfirmModal(null);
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
        </div>
      </div>

      {/* Filter Tabs */}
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

      {/* Table */}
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
              const isMaker = txn.maker === currentUserId;
              const canAct = txn.status === 'PENDING' && !isMaker && (currentRole === 'ROLE_CHECKER' || currentRole === 'ROLE_ADMIN');
              const sc = STATUS_PILL[txn.status];

              return (
                <tr key={txn.id} className="">
                  <td className="primary nowrap">#{txn.id}</td>
                  <td className="py-3 px-4 muted nowrap">{txn.time}</td>
                  <td className="py-3 px-4 font-mono">{txn.subAccount}</td>
                  <td className="py-3 px-4">
                    <span className="bo-pill is-info">{txn.transCode}</span>
                    <span className="bo-micro"> {TRANS_CODE_LABEL[txn.transCode] || ''}</span>
                  </td>
                  <td className="num primary">
                    {formatVND(txn.amount)}
                  </td>
                  <td className="py-3 px-4 muted">{txn.maker}</td>
                  <td className="py-3 px-4 muted">{txn.checker || '-'}</td>
                  <td className="py-3 px-4 text-center">
                    <span className={sc.cls}>{sc.label}</span>
                  </td>
                  <td className="py-3 px-4">
                    {txn.status === 'PENDING' && (
                      <div className="bo-row">
                        <button
                          disabled={!canAct}
                          onClick={() => canAct && handleAction(txn, 'approve')}
                          title={isMaker ? 'SoD: Bạn là Maker tạo lệnh này, không được tự duyệt!' : ''}
                          className="bo-btn is-sm is-ok"
                        >Duyệt</button>
                        <button
                          disabled={!canAct}
                          onClick={() => canAct && handleAction(txn, 'reject')}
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
      </div>

      {/* Confirm Modal */}
      {confirmModal && (
        <div className="modal-overlay" onClick={() => setConfirmModal(null)}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <h3 className="bo-title">
              {confirmModal.action === 'approve' ? 'Xác nhận Duyệt' : 'Xác nhận Từ chối'}
            </h3>
            <div className="bo-stack-2xs">
              <div className="bo-micro">
                Mã GD: <strong className="bo-strong">#{confirmModal.txn.id}</strong>
              </div>
              <div className="bo-micro">
                Số tiền: <strong className="bo-strong tabular-nums">
                  {formatVND(confirmModal.txn.amount)}
                </strong>
              </div>
              <div className="bo-micro">
                Tiểu khoản: <strong className="bo-strong">{confirmModal.txn.subAccount}</strong>
              </div>
            </div>
            <div className="bo-row">
              <button onClick={() => setConfirmModal(null)} className="bo-btn is-sm is-ghost">Hủy</button>
              <button
                onClick={confirmAction}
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
