'use client';

import React, { useState } from 'react';
import { RiskViolationTable, ViolationItem } from '@/components/backoffice/RiskViolationTable';
import { ForceCloseModal } from '@/components/backoffice/ForceCloseModal';

const initialViolations: ViolationItem[] = [
  {
    id: 'vio-001',
    sub_account_id: '045C000103-1',
    customer_name: 'Lê Hoàng Cường',
    violation_type: 'MXV_CALL_MARGIN',
    af_ratio_at_violation: 76.92,
    status: 'PENDING',
    detected_at: new Date(Date.now() - 15 * 60000).toISOString(),
  },
  {
    id: 'vio-002',
    sub_account_id: '045C000104-1',
    customer_name: 'Phạm Minh Đức',
    violation_type: 'MXV_FORCE_CLOSE',
    af_ratio_at_violation: 58.82,
    status: 'PENDING',
    detected_at: new Date(Date.now() - 5 * 60000).toISOString(),
  },
  {
    id: 'vio-003',
    sub_account_id: '045C000105-1',
    customer_name: 'Đỗ Thị Giang',
    violation_type: 'TVKD_CALL_MARGIN',
    af_ratio_at_violation: 78.50,
    status: 'ACTION_TAKEN',
    action_taken: 'Cancelled 2 pending orders via Call Margin Risk Engine',
    action_by: 'RISK_MGR_01',
    action_at: new Date(Date.now() - 60 * 60000).toISOString(),
    detected_at: new Date(Date.now() - 75 * 60000).toISOString(),
  },
];

export default function MarginViolationsPage() {
  const [violations, setViolations] = useState<ViolationItem[]>(initialViolations);
  const [activeTab, setActiveTab] = useState<string>('ALL');
  const [selectedViolation, setSelectedViolation] = useState<ViolationItem | null>(null);
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [notification, setNotification] = useState<string | null>(null);

  const filteredViolations = violations.filter((v) => {
    if (activeTab === 'ALL') return true;
    return v.violation_type === activeTab;
  });

  const handleCancelOrders = (violation: ViolationItem) => {
    setViolations((prev) =>
      prev.map((item) =>
        item.id === violation.id
          ? {
              ...item,
              status: 'ACTION_TAKEN',
              action_taken: 'Đã gửi lệnh hủy tất cả các lệnh chờ của tiểu khoản',
              action_by: 'RISK_MANAGER',
              action_at: new Date().toISOString(),
            }
          : item
      )
    );
    showNotification(`Đã thực thi Hủy lệnh chờ cho tài khoản ${violation.sub_account_id}`);
  };

  const handleOpenForceCloseModal = (violation: ViolationItem) => {
    setSelectedViolation(violation);
    setIsModalOpen(true);
  };

  const handleConfirmForceClose = async (violationId: string, reason: string) => {
    setViolations((prev) =>
      prev.map((item) =>
        item.id === violationId
          ? {
              ...item,
              status: 'ACTION_TAKEN',
              action_taken: `Dispatched Market Force Close orders: ${reason}`,
              action_by: 'RISK_ADMIN',
              action_at: new Date().toISOString(),
            }
          : item
      )
    );
    showNotification(`Đã kích hoạt Ép đóng vị thế cho danh sách vi phạm ${violationId}`);
  };

  const showNotification = (msg: string) => {
    setNotification(msg);
    setTimeout(() => setNotification(null), 4000);
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <div>
          <h1 style={{ fontSize: 24, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', letterSpacing: '-0.3px' }}>Xử Lý Vi Phạm Ký Quỹ</h1>
          <p style={{ fontSize: 14, color: 'var(--text-muted, #707a8a)' }}>
            Giám sát danh sách vi phạm Call Margin (AF &lt; 80%) và Force Close (AF &lt; 70%) theo quy định HDSD Section 2.8.2 - 2.8.5
          </p>
        </div>
      </div>

      {notification && (
        <div style={{
          padding: 16, borderRadius: 'var(--radius-xl, 12px)',
          background: 'var(--trading-up-bg, rgba(14,203,129,0.12))',
          border: '1px solid rgba(14,203,129,0.5)',
          color: 'var(--trading-up, #0ecb81)', fontWeight: 500, fontSize: 14,
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        }}>
          <span>{notification}</span>
          <button onClick={() => setNotification(null)} style={{ background: 'transparent', border: 'none', color: 'var(--trading-up, #0ecb81)', cursor: 'pointer', fontSize: 14 }} aria-label="Đóng thông báo">✕</button>
        </div>
      )}

      {/* Tabs */}
      <div style={{ display: 'flex', gap: 8, borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 8 }}>
        {[
          { key: 'ALL', label: 'Tất cả vi phạm' },
          { key: 'MXV_CALL_MARGIN', label: 'MXV Call Margin' },
          { key: 'TVKD_CALL_MARGIN', label: 'TVKD Call Margin' },
          { key: 'MXV_FORCE_CLOSE', label: 'MXV Force Close' },
          { key: 'TVKD_FORCE_CLOSE', label: 'TVKD Force Close' },
        ].map((tab) => {
          const active = activeTab === tab.key;
          return (
            <button
              key={tab.key}
              onClick={() => setActiveTab(tab.key)}
              style={{
                padding: '8px 16px', borderRadius: 'var(--radius-md, 6px) var(--radius-md, 6px) 0 0',
                fontSize: 14, fontWeight: 600,
                background: active ? 'var(--surface-elevated-dark, #2b3139)' : 'transparent',
                color: active ? 'var(--info, #3b82f6)' : 'var(--text-muted, #707a8a)',
                border: 'none',
                borderBottom: active ? '2px solid var(--info, #3b82f6)' : '2px solid transparent',
                cursor: 'pointer',
              }}
            >
              {tab.label}
            </button>
          );
        })}
      </div>

      {/* Risk Violation Table */}
      <RiskViolationTable
        violations={filteredViolations}
        onCancelOrders={handleCancelOrders}
        onForceClose={handleOpenForceCloseModal}
      />

      {/* Force Close Confirm Modal */}
      <ForceCloseModal
        isOpen={isModalOpen}
        violation={selectedViolation}
        onClose={() => setIsModalOpen(false)}
        onConfirm={handleConfirmForceClose}
      />
    </div>
  );
}
