'use client';

import React from 'react';

export interface MatrixCellData {
  function_code: string;
  action: string;
  allowed: boolean;
  source?: string;
  group_id?: string;
}

export interface MatrixRowData {
  function_code: string;
  actions: Record<string, MatrixCellData>;
}

export interface PermissionMatrixProps {
  rows: Record<string, MatrixRowData>;
  editable?: boolean;
  onToggleCell?: (funcCode: string, action: string, allowed: boolean) => void;
  targetName?: string;
}

const FUNCTION_LABELS: Record<string, string> = {
  CUSTOMER_MGMT: 'Quản Lý Khách Hàng',
  CASH_MGMT: 'Quản Lý Dòng Tiền & Nộp/Rút',
  ORDER_MGMT: 'Quản Lý Lệnh Môi Giới',
  RISK_MGMT: 'Quản Trị Rủi Ro & Cưỡng Chế',
  ADMIN: 'Quản Trị Hệ Thống & Chi Nhánh',
  RECONCILIATION: 'Đối Chiếu EOD & MXV',
  SYSTEM: 'Cấu Hình Hệ Thống',
};

const ACTION_LABELS: Record<string, string> = {
  VIEW: 'Xem (View)',
  CREATE: 'Tạo (Create)',
  EDIT: 'Sửa (Edit)',
  DELETE: 'Xóa (Delete)',
  APPROVE: 'Duyệt (Approve)',
  REJECT: 'Từ Chối (Reject)',
  EXPORT: 'Xuất File (Export)',
};

const ACTIONS_LIST = ['VIEW', 'CREATE', 'EDIT', 'DELETE', 'APPROVE', 'REJECT', 'EXPORT'];

export const PermissionMatrix: React.FC<PermissionMatrixProps> = ({
  rows,
  editable = false,
  onToggleCell,
  targetName,
}) => {
  return (
    <div style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-md, 8px)',
      padding: 16,
      overflowX: 'auto',
    }}>
      {targetName && (
        <div style={{ marginBottom: 12, fontSize: 14, fontWeight: 600, color: 'var(--primary, #fcd535)' }}>
          Ma Trận Phân Quyền Hiệu Lực: <span style={{ color: '#eaecef' }}>{targetName}</span>
        </div>
      )}

      <table style={{
        width: '100%',
        borderCollapse: 'collapse',
        fontSize: 12,
        fontVariantNumeric: 'tabular-nums',
      }}>
        <thead>
          <tr style={{ borderBottom: '1px solid #2b3139', background: '#14181d' }}>
            <th style={{ padding: '10px 12px', textAlign: 'left', minWidth: 200, color: '#848e9c' }}>Chức Năng Nghiệp Vụ</th>
            {ACTIONS_LIST.map((act) => (
              <th key={act} style={{ padding: '10px 8px', textAlign: 'center', color: '#848e9c', minWidth: 100 }}>
                {ACTION_LABELS[act] || act}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {Object.keys(FUNCTION_LABELS).map((fnCode) => {
            const rowData = rows[fnCode];
            return (
              <tr key={fnCode} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: '12px', fontWeight: 500, color: '#eaecef' }}>
                  <div>{FUNCTION_LABELS[fnCode]}</div>
                  <div style={{ fontSize: 10, color: '#848e9c' }}>{fnCode}</div>
                </td>
                {ACTIONS_LIST.map((act) => {
                  const cell = rowData?.actions?.[act];
                  const isAllowed = cell?.allowed ?? false;
                  const source = cell?.source;

                  return (
                    <td key={act} style={{ padding: '8px', textAlign: 'center' }}>
                      {editable ? (
                        <input
                          type="checkbox"
                          checked={isAllowed}
                          onChange={(e) => onToggleCell && onToggleCell(fnCode, act, e.target.checked)}
                          style={{ accentColor: '#fcd535', transform: 'scale(1.2)', cursor: 'pointer' }}
                        />
                      ) : (
                        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 2 }}>
                          <span style={{
                            fontSize: 14,
                            fontWeight: 700,
                            color: isAllowed ? '#0ecb81' : '#f6465d',
                          }}>
                            {isAllowed ? '✓' : '✗'}
                          </span>
                          {source && (
                            <span style={{
                              fontSize: 9,
                              padding: '1px 4px',
                              borderRadius: 3,
                              background: source === 'OVERRIDE' ? 'rgba(246,70,93,0.15)' : 'rgba(14,203,129,0.15)',
                              color: source === 'OVERRIDE' ? '#f6465d' : '#0ecb81',
                              fontWeight: 600,
                            }}>
                              {source === 'OVERRIDE' ? 'Cá nhân' : 'Nhóm'}
                            </span>
                          )}
                        </div>
                      )}
                    </td>
                  );
                })}
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
};
