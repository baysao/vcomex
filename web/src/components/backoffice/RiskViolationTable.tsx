'use client';

/**
 * 09-26 Task 2 — `af_ratio_at_violation` là **string** decimal từ server
 * (Rule #1: tuyệt đối không float). Trước đây là `number` và hiển thị bằng
 * `.toFixed(2)` — đã bỏ, nay hiển thị nguyên chuỗi.
 */

import React from 'react';

/** Trùng khớp `MarginViolation` trong `@/lib/riskApi` (nguồn: entity Go). */
export type ViolationItem = {
  id: string;
  sub_account_id: string;
  /** Không có cột trong bảng — adapter JOIN `customers.full_name`. Có thể rỗng. */
  customer_name?: string;
  violation_type: 'MXV_CALL_MARGIN' | 'TVKD_CALL_MARGIN' | 'MXV_FORCE_CLOSE' | 'TVKD_FORCE_CLOSE';
  af_ratio_at_violation: string;
  status: 'PENDING' | 'ACTION_TAKEN' | 'RESOLVED';
  action_taken?: string | null;
  action_by?: string | null;
  action_at?: string | null;
  detected_at: string;
};

interface RiskViolationTableProps {
  violations: ViolationItem[];
  onCancelOrders?: (violation: ViolationItem) => void;
  onForceClose?: (violation: ViolationItem) => void;
}

const tdStyle: React.CSSProperties = { padding: '12px 16px' };

function badgeStyle(bg: string, fg: string, border: string): React.CSSProperties {
  return {
    display: 'inline-block', padding: '2px 10px', borderRadius: 'var(--radius-sm, 4px)',
    fontSize: 12, fontWeight: 600, background: bg, color: fg, border: `1px solid ${border}`,
  };
}

export const RiskViolationTable: React.FC<RiskViolationTableProps> = ({
  violations,
  onCancelOrders,
  onForceClose,
}) => {
  const getViolationBadge = (type: string) => {
    switch (type) {
      case 'MXV_CALL_MARGIN':
        return <span style={badgeStyle('rgba(252,213,53,0.12)', 'var(--primary, #fcd535)', 'rgba(252,213,53,0.3)')}>MXV Call Margin</span>;
      case 'TVKD_CALL_MARGIN':
        return <span style={badgeStyle('rgba(245,172,55,0.12)', 'var(--trading-ref, #f5ac37)', 'rgba(245,172,55,0.3)')}>TVKD Call Margin</span>;
      case 'MXV_FORCE_CLOSE':
        return <span className="pulse-status" style={badgeStyle('var(--trading-down-bg, rgba(246,70,93,0.12))', 'var(--trading-down, #f6465d)', 'rgba(246,70,93,0.4)')}>MXV Force Close</span>;
      case 'TVKD_FORCE_CLOSE':
        return <span className="pulse-status" style={badgeStyle('var(--trading-down-bg, rgba(246,70,93,0.12))', 'var(--trading-down, #f6465d)', 'rgba(246,70,93,0.4)')}>TVKD Force Close</span>;
      default:
        return <span style={badgeStyle('var(--surface-elevated-dark, #2b3139)', 'var(--text-muted-strong, #929aa5)', 'var(--hairline-on-dark, #2b3139)')}>{type}</span>;
    }
  };

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'PENDING':
        return <span style={badgeStyle('rgba(252,213,53,0.12)', 'var(--primary, #fcd535)', 'rgba(252,213,53,0.2)')}>Chờ xử lý</span>;
      case 'ACTION_TAKEN':
        return <span style={badgeStyle('var(--trading-up-bg, rgba(14,203,129,0.12))', 'var(--trading-up, #0ecb81)', 'rgba(14,203,129,0.2)')}>Đã xử lý</span>;
      case 'RESOLVED':
        return <span style={badgeStyle('rgba(59,130,246,0.12)', 'var(--info, #3b82f6)', 'rgba(59,130,246,0.2)')}>Đã giải quyết</span>;
      default:
        return <span style={badgeStyle('var(--surface-elevated-dark, #2b3139)', 'var(--text-muted, #707a8a)', 'var(--hairline-on-dark, #2b3139)')}>{status}</span>;
    }
  };

  const smallBtn = (bg: string): React.CSSProperties => ({
    padding: '4px 12px', background: bg, color: '#ffffff',
    borderRadius: 'var(--radius-sm, 4px)', fontSize: 12, fontWeight: 500,
  });

  return (
    <div style={{ overflowX: 'auto', borderRadius: 'var(--radius-lg, 8px)', border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--surface-card-dark, #1e2329)' }}>
      <table style={{ width: '100%', textAlign: 'left', fontSize: 14, color: 'var(--text-body, #eaecef)', borderCollapse: 'collapse' }}>
        <thead style={{
          background: 'var(--surface-elevated-dark, #2b3139)',
          fontSize: 12, textTransform: 'uppercase', color: 'var(--text-muted-strong, #929aa5)',
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
        }}>
          <tr>
            <th style={tdStyle}>Mã vi phạm</th>
            <th style={tdStyle}>Tài khoản / Khách hàng</th>
            <th style={tdStyle}>Loại vi phạm</th>
            <th style={{ ...tdStyle, textAlign: 'right' }}>Tỷ lệ AF</th>
            <th style={{ ...tdStyle, textAlign: 'center' }}>Trạng thái</th>
            <th style={tdStyle}>Thời gian phát hiện</th>
            <th style={{ ...tdStyle, textAlign: 'right' }}>Thao tác</th>
          </tr>
        </thead>
        <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
          {violations.length === 0 ? (
            <tr>
              <td colSpan={7} style={{ padding: '32px 16px', textAlign: 'center', color: 'var(--text-muted, #707a8a)' }}>
                Không có dữ liệu vi phạm ký quỹ.
              </td>
            </tr>
          ) : (
            violations.map((v) => (
              <tr key={v.id} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                <td style={{ ...tdStyle, fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>{v.id}</td>
                <td style={tdStyle}>
                  <div style={{ fontWeight: 600, color: 'var(--text-on-dark, #ffffff)' }}>{v.sub_account_id}</div>
                  <div style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>{v.customer_name || '—'}</div>
                </td>
                <td style={tdStyle}>{getViolationBadge(v.violation_type)}</td>
                <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 700, color: 'var(--trading-down, #f6465d)' }}>
                  {/* Giữ nguyên chuỗi decimal — không `.toFixed` (sẽ ép float). */}
                  {v.af_ratio_at_violation}%
                </td>
                <td style={{ ...tdStyle, textAlign: 'center' }}>{getStatusBadge(v.status)}</td>
                <td style={{ ...tdStyle, fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                  {new Date(v.detected_at).toLocaleString('vi-VN')}
                </td>
                <td style={{ ...tdStyle, textAlign: 'right' }}>
                  <span style={{ display: 'inline-flex', gap: 8 }}>
                    {v.status === 'PENDING' && (
                      <>
                        {(v.violation_type === 'MXV_CALL_MARGIN' || v.violation_type === 'TVKD_CALL_MARGIN') && onCancelOrders && (
                          <button
                            onClick={() => onCancelOrders(v)}
                            style={smallBtn('#b45309')}
                          >
                            Hủy lệnh chờ
                          </button>
                        )}
                        {(v.violation_type === 'MXV_FORCE_CLOSE' || v.violation_type === 'TVKD_FORCE_CLOSE') && onForceClose && (
                          <button
                            onClick={() => onForceClose(v)}
                            className="pulse-status"
                            style={smallBtn('var(--trading-down, #f6465d)')}
                          >
                            Ép đóng vị thế
                          </button>
                        )}
                      </>
                    )}
                    {v.status === 'ACTION_TAKEN' && (
                      <span style={{ fontSize: 12, color: 'var(--trading-up, #0ecb81)', fontWeight: 500 }}>Đã thực thi</span>
                    )}
                  </span>
                </td>
              </tr>
            ))
          )}
        </tbody>
      </table>
    </div>
  );
};
