'use client';

import React, { useState } from 'react';
import { ViolationItem } from './RiskViolationTable';

interface ForceCloseModalProps {
  isOpen: boolean;
  violation: ViolationItem | null;
  onClose: () => void;
  onConfirm: (violationId: string, reason: string) => Promise<void>;
}

export const ForceCloseModal: React.FC<ForceCloseModalProps> = ({
  isOpen,
  violation,
  onClose,
  onConfirm,
}) => {
  const [reason, setReason] = useState('Ép đóng vị thế tự động do vi phạm ngưỡng Force Close (AF < 70%)');
  const [submitting, setSubmitting] = useState(false);

  if (!isOpen || !violation) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      setSubmitting(true);
      await onConfirm(violation.id, reason);
      onClose();
    } catch (err) {
      console.error(err);
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div style={{
      position: 'fixed', inset: 0, zIndex: 50,
      display: 'flex', alignItems: 'center', justifyContent: 'center',
      backgroundColor: 'rgba(0,0,0,0.7)', padding: 16, overflowY: 'auto',
    }}>
      <div style={{
        width: '100%', maxWidth: 512, borderRadius: 'var(--radius-xl, 12px)',
        border: '1px solid rgba(246,70,93,0.4)',
        background: 'var(--surface-card-dark, #1e2329)', padding: 24,
      }}>
        <div style={{
          display: 'flex', alignItems: 'center', gap: 12,
          color: 'var(--trading-down, #f6465d)', marginBottom: 16,
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
        }}>
          <svg style={{ width: 28, height: 28, flexShrink: 0 }} fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
          </svg>
          <div>
            <h3 style={{ fontSize: 18, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Xác nhận Ép Đóng Vị Thế (Force Close)</h3>
            <p style={{ fontSize: 12, color: 'var(--trading-down, #f6465d)' }}>Yêu cầu quyền Quản lý rủi ro / Admin (SoD Enforcement)</p>
          </div>
        </div>

        <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
          <div style={{
            display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, fontSize: 14,
            background: 'var(--surface-elevated-dark, #2b3139)', padding: 12,
            borderRadius: 'var(--radius-lg, 8px)',
            border: '1px solid var(--hairline-on-dark, #2b3139)',
          }}>
            <div>
              <span style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', display: 'block' }}>Tài khoản vi phạm</span>
              <span className="tabular-nums" style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontFamily: 'var(--font-mono)' }}>{violation.sub_account_id}</span>
            </div>
            <div>
              <span style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', display: 'block' }}>Khách hàng</span>
              <span style={{ fontWeight: 600, color: 'var(--text-body, #eaecef)' }}>{violation.customer_name || '—'}</span>
            </div>
            <div>
              <span style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', display: 'block' }}>Tỷ lệ AF hiện tại</span>
              <span className="tabular-nums" style={{ fontWeight: 700, color: 'var(--trading-down, #f6465d)', fontFamily: 'var(--font-mono)', fontSize: 16 }}>
                {/* Giữ nguyên chuỗi decimal — không `.toFixed` (Rule #1). */}
                  {violation.af_ratio_at_violation}%
              </span>
            </div>
            <div>
              <span style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', display: 'block' }}>Loại vi phạm</span>
              <span style={{ fontWeight: 600, color: 'var(--primary, #fcd535)' }}>{violation.violation_type}</span>
            </div>
          </div>

          <div>
            <label style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>Lý do xử lý cưỡng chế</label>
            <textarea
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              required
              rows={3}
              style={{
                width: '100%', padding: '10px 12px', fontSize: 14,
                color: 'var(--text-body, #eaecef)',
                background: 'var(--surface-elevated-dark, #2b3139)',
                border: '1px solid var(--hairline-on-dark, #2b3139)',
                borderRadius: 'var(--radius-lg, 8px)', fontFamily: 'inherit',
              }}
            />
          </div>

          <div style={{
            padding: 12, background: 'var(--trading-down-bg, rgba(246,70,93,0.12))',
            border: '1px solid rgba(246,70,93,0.4)',
            borderRadius: 'var(--radius-lg, 8px)', fontSize: 12,
            color: 'var(--trading-down, #f6465d)',
          }}>
            <strong>Cảnh báo:</strong> Thao tác này sẽ đẩy lệnh MKT đối ứng lên MXV để thanh lý toàn bộ vị thế mở của tài khoản này ngay lập tức.
          </div>

          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 12, paddingTop: 8 }}>
            <button
              type="button"
              onClick={onClose}
              disabled={submitting}
              style={{
                padding: '8px 16px', background: 'var(--surface-elevated-dark, #2b3139)',
                color: 'var(--text-muted-strong, #929aa5)', fontWeight: 500,
                borderRadius: 'var(--radius-lg, 8px)', fontSize: 14,
                opacity: submitting ? 0.6 : 1, cursor: submitting ? 'not-allowed' : 'pointer',
              }}
            >
              Hủy bỏ
            </button>
            <button
              type="submit"
              disabled={submitting}
              style={{
                padding: '8px 20px', background: 'var(--trading-down, #f6465d)',
                color: '#ffffff', fontWeight: 700,
                borderRadius: 'var(--radius-lg, 8px)', fontSize: 14,
                display: 'flex', alignItems: 'center', gap: 8,
                opacity: submitting ? 0.7 : 1, cursor: submitting ? 'wait' : 'pointer',
              }}
            >
              {submitting ? 'Đang thực thi...' : 'Xác nhận Ép Đóng'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
