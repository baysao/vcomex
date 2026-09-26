'use client';

import React, { useState } from 'react';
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

function formatVND(n: number) {
  return n.toLocaleString('vi-VN') + ' VND';
}

export default function CashApprovalPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [filter, setFilter] = useState<TransStatus>('ALL');
  const [txns, setTxns] = useState(MOCK_TXNS);
  const [confirmModal, setConfirmModal] = useState<{ txn: CashTxn; action: 'approve' | 'reject' } | null>(null);

  const filtered = filter === 'ALL' ? txns : txns.filter((t) => t.status === filter);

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

  const statusColors: Record<string, { bg: string; fg: string }> = {
    PENDING: { bg: 'rgba(245,172,55,0.15)', fg: '#f5ac37' },
    APPROVED: { bg: 'rgba(14,203,129,0.15)', fg: '#0ecb81' },
    REJECTED: { bg: 'rgba(246,70,93,0.15)', fg: '#f6465d' },
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      {/* Filter Tabs */}
      <div style={{ display: 'flex', gap: 8 }}>
        {(['ALL', 'PENDING', 'APPROVED', 'REJECTED'] as TransStatus[]).map((s) => (
          <button key={s} onClick={() => setFilter(s)} style={{
            padding: '6px 16px', fontSize: 12, fontWeight: 500,
            border: filter === s ? '1px solid var(--primary, #fcd535)' : '1px solid var(--hairline-on-dark, #2b3139)',
            borderRadius: 'var(--radius-sm, 4px)',
            background: filter === s ? 'rgba(252,213,53,0.1)' : 'transparent',
            color: filter === s ? 'var(--primary, #fcd535)' : 'var(--text-secondary, #848e9c)',
            cursor: 'pointer',
          }}>
            {s === 'ALL' ? 'Tất cả' : s === 'PENDING' ? 'Chờ duyệt' : s === 'APPROVED' ? 'Đã duyệt' : 'Đã từ chối'}
          </button>
        ))}
      </div>

      {/* Table */}
      <div style={{
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-lg, 8px)',
        overflow: 'hidden',
      }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 12, fontVariantNumeric: 'tabular-nums' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
              {['Mã GD', 'Thời gian', 'Tiểu khoản', 'Loại GD', 'Số tiền (VND)', 'Maker', 'Checker', 'Trạng thái', 'Thao tác'].map((h) => (
                <th key={h} style={{
                  padding: '10px 12px', textAlign: 'left', fontWeight: 600,
                  color: 'var(--text-tertiary, #5e6673)', fontSize: 11,
                  textTransform: 'uppercase', letterSpacing: '0.5px',
                }}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {filtered.map((txn) => {
              const isMaker = txn.maker === currentUserId;
              const canAct = txn.status === 'PENDING' && !isMaker && (currentRole === 'ROLE_CHECKER' || currentRole === 'ROLE_ADMIN');
              const sc = statusColors[txn.status];

              return (
                <tr key={txn.id} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td style={{ padding: '10px 12px', color: 'var(--text-secondary, #848e9c)' }}>#{txn.id}</td>
                  <td style={{ padding: '10px 12px', color: 'var(--text-secondary, #848e9c)' }}>{txn.time}</td>
                  <td style={{ padding: '10px 12px', color: 'var(--text-primary, #eaecef)', fontWeight: 500 }}>{txn.subAccount}</td>
                  <td style={{ padding: '10px 12px' }}>
                    <span style={{
                      padding: '2px 8px', borderRadius: 'var(--radius-xs, 2px)',
                      fontSize: 11, fontWeight: 600,
                      background: 'rgba(252,213,53,0.1)', color: 'var(--primary, #fcd535)',
                    }}>{txn.transCode}</span>
                    <span style={{ marginLeft: 6, color: 'var(--text-tertiary, #5e6673)', fontSize: 11 }}>
                      {TRANS_CODE_LABEL[txn.transCode] || ''}
                    </span>
                  </td>
                  <td style={{ padding: '10px 12px', color: 'var(--text-primary, #eaecef)', fontWeight: 600, textAlign: 'right' }}>
                    {formatVND(txn.amount)}
                  </td>
                  <td style={{ padding: '10px 12px', color: 'var(--text-secondary, #848e9c)' }}>{txn.maker}</td>
                  <td style={{ padding: '10px 12px', color: 'var(--text-secondary, #848e9c)' }}>{txn.checker || '-'}</td>
                  <td style={{ padding: '10px 12px' }}>
                    <span style={{
                      padding: '2px 10px', borderRadius: 'var(--radius-pill, 9999px)',
                      fontSize: 11, fontWeight: 600, background: sc.bg, color: sc.fg,
                    }}>{txn.status}</span>
                  </td>
                  <td style={{ padding: '10px 12px' }}>
                    {txn.status === 'PENDING' && (
                      <div style={{ display: 'flex', gap: 6 }}>
                        <button
                          disabled={!canAct}
                          onClick={() => canAct && handleAction(txn, 'approve')}
                          title={isMaker ? 'SoD: Ban la Maker tao lenh nay, khong duoc tu duyet!' : ''}
                          style={{
                            padding: '4px 12px', fontSize: 11, fontWeight: 700, border: 'none',
                            borderRadius: 'var(--radius-sm, 4px)', cursor: canAct ? 'pointer' : 'not-allowed',
                            background: canAct ? '#0ecb81' : 'var(--hairline-on-dark, #2b3139)',
                            color: canAct ? '#fff' : 'var(--text-tertiary, #5e6673)',
                            opacity: canAct ? 1 : 0.5,
                          }}>Duyet</button>
                        <button
                          disabled={!canAct}
                          onClick={() => canAct && handleAction(txn, 'reject')}
                          style={{
                            padding: '4px 12px', fontSize: 11, fontWeight: 700, border: 'none',
                            borderRadius: 'var(--radius-sm, 4px)', cursor: canAct ? 'pointer' : 'not-allowed',
                            background: canAct ? '#f6465d' : 'var(--hairline-on-dark, #2b3139)',
                            color: canAct ? '#fff' : 'var(--text-tertiary, #5e6673)',
                            opacity: canAct ? 1 : 0.5,
                          }}>Tu choi</button>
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
        <div style={{
          position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)',
          display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 1000,
        }}>
          <div style={{
            background: 'var(--surface-card-dark, #1e2329)',
            border: '1px solid var(--hairline-on-dark, #2b3139)',
            borderRadius: 'var(--radius-lg, 8px)',
            padding: 24, width: 400,
          }}>
            <h3 style={{ margin: '0 0 16px', fontSize: 16, fontWeight: 600 }}>
              {confirmModal.action === 'approve' ? 'Xac nhan Duyet' : 'Xac nhan Tu choi'}
            </h3>
            <div style={{ fontSize: 13, color: 'var(--text-secondary, #848e9c)', marginBottom: 8 }}>
              Ma GD: <strong style={{ color: 'var(--text-primary, #eaecef)' }}>#{confirmModal.txn.id}</strong>
            </div>
            <div style={{ fontSize: 13, color: 'var(--text-secondary, #848e9c)', marginBottom: 8 }}>
              So tien: <strong style={{ color: 'var(--text-primary, #eaecef)', fontVariantNumeric: 'tabular-nums' }}>
                {formatVND(confirmModal.txn.amount)}
              </strong>
            </div>
            <div style={{ fontSize: 13, color: 'var(--text-secondary, #848e9c)', marginBottom: 20 }}>
              Tieu khoan: <strong style={{ color: 'var(--text-primary, #eaecef)' }}>{confirmModal.txn.subAccount}</strong>
            </div>
            <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
              <button onClick={() => setConfirmModal(null)} style={{
                padding: '8px 20px', fontSize: 13, fontWeight: 600, border: '1px solid var(--hairline-on-dark, #2b3139)',
                borderRadius: 'var(--radius-sm, 4px)', background: 'transparent',
                color: 'var(--text-secondary, #848e9c)', cursor: 'pointer',
              }}>Huy</button>
              <button onClick={confirmAction} style={{
                padding: '8px 20px', fontSize: 13, fontWeight: 700, border: 'none',
                borderRadius: 'var(--radius-sm, 4px)', cursor: 'pointer',
                background: confirmModal.action === 'approve' ? '#0ecb81' : '#f6465d',
                color: '#fff',
              }}>
                {confirmModal.action === 'approve' ? 'Duyet' : 'Tu choi'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
