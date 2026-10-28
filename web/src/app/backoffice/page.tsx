'use client';

/**
 * 09-26 Task 2 (AC-3) — Dashboard tổng hợp từ dữ liệu PostgreSQL thật.
 *
 * Trước đây 4 thẻ số là **hằng cứng** (`'12'`, `'Balanced'`, `'2'`, `'0'`) và
 * bảng 13 danh mục đều `matched: 100` — tức màn hình luôn "xanh" bất kể dữ liệu.
 * Nay:
 * - `GD Chờ Duyệt`  ← `GET /params/approvals` (đếm phiếu `PENDING`)
 * - `EOD Đối Chiếu` ← `GET /operations/reconciliation` (đếm `UNBALANCED`)
 * - `Cảnh Báo Ký Quỹ` ← `GET /risk/margin-violations?status=PENDING`
 * - `SEV-1 Alerts`  ← `GET /risk/account-status` đếm `CALL_MARGIN`+`FORCE_CLOSE`
 *
 * Mỗi ô báo lỗi riêng: một miền hỏng không làm sập cả dashboard.
 *
 * Bảng 13 danh mục: **không** còn dữ liệu thật để đối chiếu (cần endpoint
 * riêng cho từng danh mục) nên hiển thị trạng thái "chưa có nguồn" thay vì bịa
 * `100%`. Xem backlog ở `09-26-SUMMARY.md`.
 */

import React, { useCallback, useEffect, useState } from 'react';

import {
  listPendingApprovals,
  approveTransaction,
  rejectTransaction,
  UsersApiError,
  type ApprovalTransaction,
} from '@/lib/paramsApi';
import { listReconciliationResults } from '@/lib/operationsApi';
import { listMarginViolations, listAccountRiskStatus, errText } from '@/lib/riskApi';
import { useBackoffice } from './context';

/** 13 danh mục đối chiếu HDSD — chỉ để hiện tên, số liệu là thật/khoảng trống. */
const CATALOG_NAMES = [
  'Lịch sử GD tiền TKGD',
  'Quản lý ký quỹ',
  'Trạng thái TKGD',
  'Quản lý hợp đồng',
  'Tỷ giá thanh toán',
  'Danh sách lệnh',
  'Danh sách TKGD',
  'Giá thanh toán',
  'Trạng thái tất toán',
  'Tỷ giá quy đổi',
  'Quản lý hàng hóa',
  'Khớp lệnh',
  'Vị thế mở',
];

type Slot = { value: string; color: string; icon: string; error?: string };

const TRANS_LABEL: Record<string, string> = {
  '9999': 'Thêm mới',
  '9998': 'Sửa',
  '9997': 'Xoá',
  DC01: 'Tạo yêu cầu mở TK lên MXV',
};

const ENTITY_LABEL: Record<string, string> = {
  CUSTOMER: 'Khách hàng',
  SUB_ACCOUNT: 'Tài khoản giao dịch',
  ACCOUNT_TYPE: 'Loại hình TK',
  FEE: 'Phí',
  CURRENCY: 'Tỷ giá',
  COMMODITY: 'Hàng hóa',
  CONTRACT: 'Hợp đồng',
  MARGIN_BASKET: 'Rổ ký quỹ',
  LIMIT_BASKET: 'Rổ hạn mức',
  SYSTEM_PARAM: 'Tham số HT',
  MEMBER: 'Thành viên',
};

type Message = { text: string; type: 'success' | 'error' | 'warn' };

export default function BackofficeDashboardPage() {
  const { currentUserId, currentRole } = useBackoffice();
  const canAct = currentRole !== 'ROLE_MAKER';
  const [loading, setLoading] = useState(true);
  const [cards, setCards] = useState<Record<string, Slot>>({});
  const [pendingList, setPendingList] = useState<ApprovalTransaction[]>([]);
  const [actingId, setActingId] = useState<string | null>(null);
  const [rejecting, setRejecting] = useState<ApprovalTransaction | null>(null);
  const [rejectReason, setRejectReason] = useState('');
  const [formErr2, setFormErr2] = useState<string | null>(null);
  const [submittingReject, setSubmittingReject] = useState(false);
  const [message, setMessage] = useState<Message | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    const next: Record<string, Slot> = {};

    // 4 miền độc lập: lỗi một cái không chặn các cái còn lại.
    const [approvals, recon, pendingViolations, riskStatuses] = await Promise.all([
      listPendingApprovals().catch((e) => e as Error),
      listReconciliationResults({}).catch((e) => e as Error),
      listMarginViolations({ status: 'PENDING' }).catch((e) => e as Error),
      listAccountRiskStatus(undefined).catch((e) => e as Error),
    ]);

    next['GD Chờ Duyệt'] = approvals instanceof Error
      ? { value: '—', color: '#707a8a', icon: '⏳', error: errText(approvals) }
      : { value: String(approvals.length), color: approvals.length > 0 ? '#f5ac37' : '#0ecb81', icon: '⏳' };
    setPendingList(approvals instanceof Error ? [] : approvals);

    if (recon instanceof Error) {
      next['EOD Đối Chiếu'] = { value: '—', color: '#707a8a', icon: '✅', error: errText(recon) };
    } else {
      const unbalanced = recon.filter((r) => r.status === 'UNBALANCED').length;
      next['EOD Đối Chiếu'] = unbalanced === 0
        ? { value: 'Balanced', color: '#0ecb81', icon: '✅' }
        : { value: `${unbalanced} lệch`, color: '#f6465d', icon: '⚠️' };
    }

    next['Cảnh Báo Ký Quỹ'] = pendingViolations instanceof Error
      ? { value: '—', color: '#707a8a', icon: '⚠️', error: errText(pendingViolations) }
      : { value: String(pendingViolations.length), color: pendingViolations.length > 0 ? '#f6465d' : '#0ecb81', icon: '⚠️' };

    if (riskStatuses instanceof Error) {
      next['SEV-1 Alerts'] = { value: '—', color: '#707a8a', icon: '🛡️', error: errText(riskStatuses) };
    } else {
      // Mức nghiêm trọng: đã gọi ký quỹ hoặc buộc đóng.
      const severe = riskStatuses.filter((s) => s.status === 'CALL_MARGIN' || s.status === 'FORCE_CLOSE').length;
      next['SEV-1 Alerts'] = { value: String(severe), color: severe > 0 ? '#f6465d' : '#0ecb81', icon: '🛡️' };
    }

    setCards(next);
    setLoading(false);
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const handleApprove = async (tx: ApprovalTransaction) => {
    if (!window.confirm(`Duyệt GD ${tx.trans_code} (${ENTITY_LABEL[tx.entity_type] ?? tx.entity_type} ${tx.entity_id})?`)) return;
    setActingId(tx.id);
    setMessage(null);
    try {
      await approveTransaction(tx.id, currentUserId || undefined);
      setMessage({ text: `Đã duyệt GD ${tx.trans_code} (${tx.entity_id}).`, type: 'success' });
      await load();
    } catch (err) {
      if (err instanceof UsersApiError && err.httpStatus === 403) {
        setMessage({ text: err.message || 'Bạn không có quyền duyệt yêu cầu này.', type: 'error' });
      } else if (err instanceof UsersApiError && err.httpStatus === 409) {
        setMessage({ text: err.message || 'Dữ liệu đã thay đổi, đang tải lại...', type: 'warn' });
        void load();
      } else {
        setMessage({ text: errText(err), type: 'error' });
      }
    } finally {
      setActingId(null);
    }
  };

  const openReject = (tx: ApprovalTransaction) => {
    setFormErr2(null);
    setRejectReason('');
    setRejecting(tx);
  };

  const submitReject = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!rejecting) return;
    if (!rejectReason.trim()) {
      setFormErr2('Lý do từ chối là bắt buộc.');
      return;
    }
    setSubmittingReject(true);
    setFormErr2(null);
    try {
      await rejectTransaction(rejecting.id, rejectReason.trim(), currentUserId || undefined);
      setMessage({ text: `Đã từ chối GD ${rejecting.trans_code} (${rejecting.entity_id}).`, type: 'success' });
      setRejecting(null);
      await load();
    } catch (err) {
      if (err instanceof UsersApiError && err.httpStatus === 409) {
        setFormErr2(err.message || 'Dữ liệu đã thay đổi, đang tải lại...');
        void load();
      } else {
        setFormErr2(errText(err));
      }
    } finally {
      setSubmittingReject(false);
    }
  };

  const cardOrder = ['GD Chờ Duyệt', 'EOD Đối Chiếu', 'Cảnh Báo Ký Quỹ', 'SEV-1 Alerts'];

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
      <div className="bo-crumb">
        <span>Backoffice</span>
        <span>/</span>
        <span className="bo-sub-sm">Dashboard</span>
      </div>
      {/* Stat Cards — số liệu từ PostgreSQL */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 12 }}>
        {cardOrder.map((label) => {
          const card = cards[label];
          return (
            <div key={label} style={{
              background: 'var(--surface-card-dark, #1e2329)',
              border: '1px solid var(--hairline-on-dark, #2b3139)',
              borderRadius: 'var(--radius-lg, 8px)',
              padding: '16px 20px',
            }}>
              <div style={{
                display: 'flex', alignItems: 'center', justifyContent: 'space-between',
                marginBottom: 8,
              }}>
                <span style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)', fontWeight: 500 }}>
                  {label}
                </span>
                <span style={{ fontSize: 18 }}>{card?.icon ?? '•'}</span>
              </div>
              <div style={{
                fontSize: 28, fontWeight: 700, color: card?.color ?? '#707a8a',
                fontVariantNumeric: 'tabular-nums',
              }}>
                {loading ? '…' : (card?.value ?? '—')}
              </div>
              {card?.error && (
                <div title={card.error} style={{ marginTop: 6, fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>
                  lỗi: {card.error}
                </div>
              )}
            </div>
          );
        })}
      </div>

      {/* GD Chờ Duyệt — Maker/Checker lane (09-53: CUSTOMER + mọi entity) */}
      <div className="bo-card">
        <div className="bo-header-row bordered">
          <h2 className="bo-h2">Giao Dịch Chờ Duyệt</h2>
          <span className="bo-sub-sm">Tổng: {pendingList.length}</span>
        </div>
        {message && (
          <div role="alert" className={`bo-banner ${message.type === 'success' ? 'is-ok' : message.type === 'warn' ? 'is-warn' : 'is-err'}`}>
            {message.text}
          </div>
        )}
        <div className="bo-table-wrap">
          <table className="bo-table">
            <thead>
              <tr>
                <th>Thao tác</th>
                <th>Mã GD</th>
                <th>Loại GD</th>
                <th>Đối tượng</th>
                <th>Mã đối tượng</th>
                <th>Người tạo</th>
                <th>Thời gian</th>
              </tr>
            </thead>
            <tbody>
              {loading && pendingList.length === 0 && (
                <tr><td colSpan={7} className="bo-empty">Đang tải...</td></tr>
              )}
              {!loading && pendingList.length === 0 && (
                <tr><td colSpan={7} className="bo-empty">Không có giao dịch chờ duyệt.</td></tr>
              )}
              {pendingList.map((tx) => (
                <tr key={tx.id}>
                  <td>
                    <div className="bo-row">
                      {canAct ? (
                        <>
                          <button
                            onClick={() => void handleApprove(tx)}
                            disabled={actingId === tx.id}
                            aria-label={`Duyệt GD ${tx.trans_code} ${tx.entity_id}`}
                            title="Duyệt"
                            className="bo-btn is-sm is-primary"
                            style={{ minHeight: 28 }}
                          >
                            Duyệt
                          </button>
                          <button
                            onClick={() => openReject(tx)}
                            disabled={actingId === tx.id}
                            aria-label={`Từ chối GD ${tx.trans_code} ${tx.entity_id}`}
                            title="Từ chối"
                            className="bo-btn is-sm down"
                            style={{ minHeight: 28 }}
                          >
                            Từ chối
                          </button>
                        </>
                      ) : (
                        <span className="bo-pill warn">Chờ duyệt</span>
                      )}
                    </div>
                  </td>
                  <td className="strong">{tx.trans_code}</td>
                  <td className="muted">{TRANS_LABEL[tx.trans_code] ?? tx.trans_code}</td>
                  <td className="muted">{ENTITY_LABEL[tx.entity_type] ?? tx.entity_type}</td>
                  <td className="bo-code-primary">{tx.entity_id}</td>
                  <td className="muted">{tx.maker_id}</td>
                  <td className="num muted">{tx.created_at}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      {/* 13 Catalog Status Table */}
      <div style={{
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-lg, 8px)',
        overflow: 'hidden',
      }}>
        <div style={{
          padding: '14px 20px',
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        }}>
          <span style={{ fontSize: 14, fontWeight: 600 }}>Tiến Độ Đối Chiếu 13 Danh Mục MXV</span>
          <span style={{
            fontSize: 11, fontWeight: 600,
            padding: '3px 10px',
            borderRadius: 'var(--radius-pill, 9999px)',
            background: 'rgba(126,138,150,0.15)',
            color: '#929aa5',
          }}>Chưa có nguồn dữ liệu</span>
        </div>
        <table style={{
          width: '100%', borderCollapse: 'collapse',
          fontSize: 12, fontVariantNumeric: 'tabular-nums',
        }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
              {['#', 'Danh Mục', 'Tỷ Lệ Khớp', 'Trạng Thái'].map((h) => (
                <th key={h} style={{
                  padding: '8px 16px', textAlign: 'left', fontWeight: 600,
                  color: 'var(--text-tertiary, #5e6673)', fontSize: 11,
                  textTransform: 'uppercase', letterSpacing: '0.5px',
                }}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {CATALOG_NAMES.map((name, idx) => (
              <tr key={name} style={{
                borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
              }}>
                <td style={{ padding: '8px 16px', color: 'var(--text-tertiary, #5e6673)' }}>{idx + 1}</td>
                <td style={{ padding: '8px 16px', color: 'var(--text-primary, #eaecef)' }}>{name}</td>
                <td style={{ padding: '8px 16px', color: 'var(--text-muted, #707a8a)' }}>—</td>
                <td style={{ padding: '8px 16px' }}>
                  <span style={{
                    padding: '2px 8px', borderRadius: 'var(--radius-pill, 9999px)',
                    fontSize: 11, fontWeight: 600,
                    background: 'rgba(126,138,150,0.15)',
                    color: '#929aa5',
                  }}>
                    Chưa đối chiếu
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {rejecting && (
        <div className="modal-overlay">
          <div className="modal-card" style={{ maxWidth: '520px' }}>
            <h3 className="bo-h4">
              Từ chối GD {rejecting.trans_code} ({rejecting.entity_id})
            </h3>
            <form onSubmit={submitReject} className="bo-stack-sm">
              <div>
                <label htmlFor="dash-reason" className="bo-label">
                  Lý do từ chối (*)
                </label>
                <textarea
                  id="dash-reason"
                  className="bo-field"
                  value={rejectReason}
                  onChange={(e) => setRejectReason(e.target.value)}
                  required
                  rows={3}
                  maxLength={500}
                  placeholder="VD: thông tin chưa chính xác"
                />
              </div>
              {formErr2 && (
                <div role="alert" className="bo-banner is-err">
                  {formErr2}
                </div>
              )}
              <div className="bo-row" style={{ justifyContent: 'flex-end' }}>
                <button
                  type="button"
                  onClick={() => setRejecting(null)}
                  disabled={submittingReject}
                  className="bo-btn is-ghost"
                >
                  Đóng
                </button>
                <button type="submit" disabled={submittingReject} className="bo-btn is-primary is-lg">
                  {submittingReject ? 'Đang từ chối...' : 'Từ chối'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
