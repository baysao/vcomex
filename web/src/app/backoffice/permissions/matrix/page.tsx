'use client';

import React, { useState } from 'react';
import { PermissionMatrix } from '@/components/backoffice/PermissionMatrix';

const MOCK_USERS_LIST = [
  { id: 'usr_01', name: 'gdv_an - Nguyễn Văn An (Maker)' },
  { id: 'usr_02', name: 'ksv_binh - Trần Văn Bình (Checker)' },
  { id: 'usr_03', name: 'risk_cuong - Lê Văn Cường (Risk Manager)' },
  { id: 'usr_admin', name: 'admin_sys - Administrator (Admin)' },
];

const MOCK_GROUPS_LIST = [
  { id: 'fg_01', name: 'GRP_TRADING_OPS - Nhóm Vận Hành Giao Dịch' },
  { id: 'fg_02', name: 'GRP_CASH_OPS - Nhóm Kế Toán Nộp Rút Tiền' },
  { id: 'fg_03', name: 'GRP_RISK_MGT - Nhóm Quản Trị Rủi Ro' },
];

const SAMPLE_EFFECTIVE_MATRIX: Record<string, any> = {
  CUSTOMER_MGMT: {
    function_code: 'CUSTOMER_MGMT',
    actions: {
      VIEW: { allowed: true, source: 'GROUP' },
      CREATE: { allowed: true, source: 'GROUP' },
      EDIT: { allowed: true, source: 'GROUP' },
      DELETE: { allowed: false, source: 'GROUP' },
      APPROVE: { allowed: false, source: 'GROUP' },
      REJECT: { allowed: false, source: 'GROUP' },
      EXPORT: { allowed: true, source: 'OVERRIDE' },
    },
  },
  CASH_MGMT: {
    function_code: 'CASH_MGMT',
    actions: {
      VIEW: { allowed: true, source: 'GROUP' },
      CREATE: { allowed: true, source: 'GROUP' },
      EDIT: { allowed: false, source: 'GROUP' },
      DELETE: { allowed: false, source: 'GROUP' },
      APPROVE: { allowed: true, source: 'OVERRIDE' },
      REJECT: { allowed: true, source: 'OVERRIDE' },
      EXPORT: { allowed: true, source: 'GROUP' },
    },
  },
  ORDER_MGMT: {
    function_code: 'ORDER_MGMT',
    actions: {
      VIEW: { allowed: true, source: 'GROUP' },
      CREATE: { allowed: true, source: 'GROUP' },
      EDIT: { allowed: true, source: 'GROUP' },
      DELETE: { allowed: true, source: 'GROUP' },
      APPROVE: { allowed: true, source: 'GROUP' },
      REJECT: { allowed: true, source: 'GROUP' },
      EXPORT: { allowed: true, source: 'GROUP' },
    },
  },
  RISK_MGMT: {
    function_code: 'RISK_MGMT',
    actions: {
      VIEW: { allowed: true, source: 'GROUP' },
      CREATE: { allowed: false, source: 'GROUP' },
      EDIT: { allowed: false, source: 'GROUP' },
      DELETE: { allowed: false, source: 'GROUP' },
      APPROVE: { allowed: false, source: 'GROUP' },
      REJECT: { allowed: false, source: 'GROUP' },
      EXPORT: { allowed: false, source: 'GROUP' },
    },
  },
  ADMIN: {
    function_code: 'ADMIN',
    actions: {
      VIEW: { allowed: false, source: 'GROUP' },
      CREATE: { allowed: false, source: 'GROUP' },
      EDIT: { allowed: false, source: 'GROUP' },
      DELETE: { allowed: false, source: 'GROUP' },
      APPROVE: { allowed: false, source: 'GROUP' },
      REJECT: { allowed: false, source: 'GROUP' },
      EXPORT: { allowed: false, source: 'GROUP' },
    },
  },
};

export default function PermissionMatrixPage() {
  const [targetType, setTargetType] = useState<'USER' | 'GROUP'>('USER');
  const [selectedTargetId, setSelectedTargetId] = useState<string>('usr_01');

  const selectedTargetName =
    targetType === 'USER'
      ? MOCK_USERS_LIST.find((u) => u.id === selectedTargetId)?.name
      : MOCK_GROUPS_LIST.find((g) => g.id === selectedTargetId)?.name;

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
      {/* Header */}
      <div>
        <div className="bo-crumb">
          <span>Phân quyền</span>
          <span>/</span>
          <span className="bo-sub-sm">Tra Cứu Phân Quyền</span>
        </div>
        <h2 style={{ margin: 0, fontSize: 18, color: '#fcd535' }}>Tra Cứu Phân Quyền (Permission Matrix)</h2>
        <p style={{ margin: '4px 0 0', fontSize: 12, color: '#848e9c' }}>
          Tra cứu ma trận quyền hiệu lực của Người sử dụng hoặc Nhóm quyền chức năng (HDSD Section 2.9.4)
        </p>
      </div>

      {/* Lookup Controls */}
      <div style={{
        background: '#1e2329',
        border: '1px solid #2b3139',
        borderRadius: 8,
        padding: 16,
        display: 'flex',
        alignItems: 'center',
        gap: 16,
        flexWrap: 'wrap',
      }}>
        <div>
          <label style={{ display: 'block', fontSize: 11, color: '#848e9c', marginBottom: 4 }}>Đối Tượng Tra Cứu</label>
          <div style={{ display: 'flex', gap: 8 }}>
            <button
              onClick={() => { setTargetType('USER'); setSelectedTargetId('usr_01'); }}
              style={{
                padding: '6px 12px',
                borderRadius: 4,
                border: targetType === 'USER' ? '1px solid #fcd535' : '1px solid #2b3139',
                background: targetType === 'USER' ? 'rgba(252,213,53,0.1)' : 'transparent',
                color: targetType === 'USER' ? '#fcd535' : '#848e9c',
                cursor: 'pointer',
                fontSize: 12,
                fontWeight: 600,
              }}
            >
              👤 Người Sử Dụng
            </button>
            <button
              onClick={() => { setTargetType('GROUP'); setSelectedTargetId('fg_01'); }}
              style={{
                padding: '6px 12px',
                borderRadius: 4,
                border: targetType === 'GROUP' ? '1px solid #fcd535' : '1px solid #2b3139',
                background: targetType === 'GROUP' ? 'rgba(252,213,53,0.1)' : 'transparent',
                color: targetType === 'GROUP' ? '#fcd535' : '#848e9c',
                cursor: 'pointer',
                fontSize: 12,
                fontWeight: 600,
              }}
            >
              🔑 Nhóm Quyền
            </button>
          </div>
        </div>

        <div style={{ flex: 1, minWidth: 280 }}>
          <label style={{ display: 'block', fontSize: 11, color: '#848e9c', marginBottom: 4 }}>
            {targetType === 'USER' ? 'Chọn Người Sử Dụng' : 'Chọn Nhóm Quyền Chức Năng'}
          </label>
          <select
            value={selectedTargetId}
            onChange={(e) => setSelectedTargetId(e.target.value)}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: '#0b0e11',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#eaecef',
              fontSize: 13,
            }}
          >
            {targetType === 'USER'
              ? MOCK_USERS_LIST.map((u) => <option key={u.id} value={u.id}>{u.name}</option>)
              : MOCK_GROUPS_LIST.map((g) => <option key={g.id} value={g.id}>{g.name}</option>)}
          </select>
        </div>
      </div>

      {/* Permission Matrix Display */}
      <PermissionMatrix
        targetName={selectedTargetName}
        rows={SAMPLE_EFFECTIVE_MATRIX}
        editable={false}
      />
    </div>
  );
}
