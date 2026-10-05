'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../context';

interface AuditEntry {
  id: string;
  actor: string;
  role: string;
  action: string;
  resource: string;
  timestamp: string;
  severity: string;
  hashVerified: boolean;
}

const MOCK_AUDIT: AuditEntry[] = [
  { id: 'AUD-00001', actor: 'checker01', role: 'ROLE_CHECKER', action: 'APPROVE', resource: 'cash_transactions/10004', timestamp: '2026-09-24 08:00:15', severity: 'INFO', hashVerified: true },
  { id: 'AUD-00002', actor: 'checker01', role: 'ROLE_CHECKER', action: 'REJECT', resource: 'cash_transactions/10005', timestamp: '2026-09-24 08:10:22', severity: 'INFO', hashVerified: true },
  { id: 'AUD-00003', actor: 'admin01', role: 'ROLE_ADMIN', action: 'MANAGE', resource: 'users/user-005', timestamp: '2026-09-24 09:00:00', severity: 'INFO', hashVerified: true },
];

export default function SecurityPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [auditLogs, setAuditLogs] = useState(MOCK_AUDIT);
  const [showViolation, setShowViolation] = useState(false);

  const simulateRBACViolation = () => {
    const newEntry: AuditEntry = {
      id: `AUD-${String(auditLogs.length + 1).padStart(5, '0')}`,
      actor: currentUserId,
      role: currentRole,
      action: 'APPROVE',
      resource: 'cash_transactions/SIMULATED',
      timestamp: new Date().toISOString().replace('T', ' ').slice(0, 19),
      severity: 'SEV-1',
      hashVerified: true,
    };
    setAuditLogs((prev) => [newEntry, ...prev]);
    setShowViolation(true);
    setTimeout(() => setShowViolation(false), 4000);
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      <div className="bo-crumb">
        <span>Quản trị hệ thống</span>
        <span>/</span>
        <span className="bo-sub-sm">RBAC & Audit Trail</span>
      </div>
      {/* RBAC Test Panel */}
      <div style={{
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-lg, 8px)',
        padding: 20,
      }}>
        <div style={{ fontSize: 14, fontWeight: 600, marginBottom: 12 }}>
          Dien Tap An Ninh RBAC (TC_BO_RBAC_01)
        </div>
        <div style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)', marginBottom: 16 }}>
          Nhan nut ben duoi de mo phong Maker co tinh duyet tien. He thong se chan lai voi HTTP 403
          va ghi nhan SEV-1 SECURITY ALERT vao chuoi Hash Chain WORM.
        </div>
        <button onClick={simulateRBACViolation} style={{
          padding: '8px 20px', fontSize: 13, fontWeight: 700, border: 'none',
          borderRadius: 'var(--radius-sm, 4px)', cursor: 'pointer',
          background: '#f6465d', color: '#fff',
        }}>Thu nghiem: Maker co duyet tien</button>
      </div>

      {/* 403 Violation Popup */}
      {showViolation && (
        <div style={{
          position: 'fixed', top: 20, right: 20, zIndex: 9999,
          background: 'rgba(246,70,93,0.15)',
          border: '2px solid #f6465d',
          borderRadius: 'var(--radius-lg, 8px)',
          padding: '16px 24px', maxWidth: 420,
          animation: 'fadeIn 0.3s ease',
        }}>
          <div style={{ fontSize: 14, fontWeight: 700, color: '#f6465d', marginBottom: 6 }}>
            403 Forbidden - ERR_FORBIDDEN
          </div>
          <div style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
            SECURITY ALERT: {currentUserId} ({currentRole}) attempted unauthorized APPROVE.
            SEV-1 audit log has been recorded to WORM Hash Chain.
          </div>
        </div>
      )}

      {/* WORM Audit Log Table */}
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
          <span style={{ fontSize: 14, fontWeight: 600 }}>Immutable WORM Audit Trail</span>
          <span style={{
            fontSize: 11, fontWeight: 600, padding: '3px 10px',
            borderRadius: 'var(--radius-pill, 9999px)',
            background: 'rgba(14,203,129,0.15)', color: '#0ecb81',
          }}>Hash Chain Verified</span>
        </div>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 12, fontVariantNumeric: 'tabular-nums' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
              {['Audit ID', 'Actor', 'Role', 'Action', 'Resource', 'Timestamp', 'Severity', 'Hash'].map((h) => (
                <th key={h} style={{
                  padding: '8px 12px', textAlign: 'left', fontWeight: 600,
                  color: 'var(--text-tertiary, #5e6673)', fontSize: 11,
                  textTransform: 'uppercase', letterSpacing: '0.5px',
                }}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {auditLogs.map((entry) => {
              const isSev1 = entry.severity === 'SEV-1';
              return (
                <tr key={entry.id} style={{
                  borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
                  background: isSev1 ? 'rgba(246,70,93,0.08)' : 'transparent',
                }}>
                  <td style={{ padding: '8px 12px', color: 'var(--text-secondary, #848e9c)', fontFamily: "'JetBrains Mono', monospace", fontSize: 11 }}>{entry.id}</td>
                  <td style={{ padding: '8px 12px', color: 'var(--text-primary, #eaecef)' }}>{entry.actor}</td>
                  <td style={{ padding: '8px 12px', color: 'var(--text-secondary, #848e9c)' }}>{entry.role}</td>
                  <td style={{ padding: '8px 12px' }}>
                    <span style={{
                      padding: '2px 8px', borderRadius: 'var(--radius-xs, 2px)',
                      fontSize: 11, fontWeight: 600,
                      background: entry.action === 'APPROVE' ? 'rgba(14,203,129,0.15)' : entry.action === 'REJECT' ? 'rgba(246,70,93,0.15)' : 'rgba(133,142,156,0.15)',
                      color: entry.action === 'APPROVE' ? '#0ecb81' : entry.action === 'REJECT' ? '#f6465d' : 'var(--text-secondary, #848e9c)',
                    }}>{entry.action}</span>
                  </td>
                  <td style={{ padding: '8px 12px', color: 'var(--text-secondary, #848e9c)', fontFamily: "'JetBrains Mono', monospace", fontSize: 11 }}>{entry.resource}</td>
                  <td style={{ padding: '8px 12px', color: 'var(--text-secondary, #848e9c)' }}>{entry.timestamp}</td>
                  <td style={{ padding: '8px 12px' }}>
                    <span style={{
                      padding: '2px 8px', borderRadius: 'var(--radius-pill, 9999px)',
                      fontSize: 11, fontWeight: 700,
                      background: isSev1 ? 'rgba(246,70,93,0.2)' : 'rgba(133,142,156,0.1)',
                      color: isSev1 ? '#f6465d' : 'var(--text-tertiary, #5e6673)',
                    }}>{entry.severity}</span>
                  </td>
                  <td style={{ padding: '8px 12px' }}>
                    <span style={{
                      padding: '2px 8px', borderRadius: 'var(--radius-xs, 2px)',
                      fontSize: 10, fontWeight: 600,
                      background: 'rgba(14,203,129,0.1)', color: '#0ecb81',
                    }}>Verified</span>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
}

/*
 * 09-25 Task 4 - COI Y GIU NGUYEN DU LIEU MO PHONG (DONOTWIRE)
 *
 * Aggregate cua man nay CHUA duoc noi PostgreSQL: adapter tra `errSchemaDrift`
 * (HTTP 501 / `ERR_PARAMS_004`) vi `09_09` bi `CREATE TABLE IF NOT EXISTS` bo qua
 * am tham cho bang da do `000001_core_and_accounts`. Xem `09-27-PLAN.md`.
 *
 * KHONG sua man nay thanh API that khi giu chung du lieu gia - UI se nhan du lieu sai
 * am tham ma khong bao gio bi phat hien. Hay go `09-27` truoc.
 */