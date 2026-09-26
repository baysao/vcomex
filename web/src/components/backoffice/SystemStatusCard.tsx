'use client';

import React from 'react';

interface SystemStatusCardProps {
  status: 'OPEN' | 'CLOSED';
  eodDate: string;
  eodStatus: 'PENDING' | 'RUNNING' | 'COMPLETED' | 'FAILED';
  lastClosedBy?: string;
  lastOpenedBy?: string;
  onToggleStatus: (newStatus: 'OPEN' | 'CLOSED') => void;
  isLoading?: boolean;
}

export const SystemStatusCard: React.FC<SystemStatusCardProps> = ({
  status,
  eodDate,
  eodStatus,
  lastClosedBy,
  lastOpenedBy,
  onToggleStatus,
  isLoading,
}) => {
  const isOpen = status === 'OPEN';

  return (
    <div style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-md, 8px)',
      padding: 24,
      marginBottom: 24,
    }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div>
          <div style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)', marginBottom: 4, textTransform: 'uppercase', letterSpacing: 0.5 }}>
            TRẠNG THÁI HỆ THỐNG GIAO DỊCH
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <span style={{
              fontSize: 22,
              fontWeight: 700,
              color: isOpen ? '#0ecb81' : '#f6465d',
              display: 'flex',
              alignItems: 'center',
              gap: 8,
            }}>
              <span style={{
                width: 12,
                height: 12,
                borderRadius: '50%',
                background: isOpen ? '#0ecb81' : '#f6465d',
                boxShadow: isOpen ? '0 0 10px #0ecb81' : '0 0 10px #f6465d',
              }} />
              {isOpen ? 'ĐANG MỞ CỬA GIAO DỊCH' : 'ĐÃ ĐÓNG CỬA HỆ THỐNG'}
            </span>
          </div>
        </div>

        <button
          onClick={() => onToggleStatus(isOpen ? 'CLOSED' : 'OPEN')}
          disabled={isLoading}
          style={{
            padding: '10px 20px',
            fontSize: 13,
            fontWeight: 600,
            borderRadius: 'var(--radius-sm, 4px)',
            border: 'none',
            background: isOpen ? '#f6465d' : '#0ecb81',
            color: '#ffffff',
            cursor: isLoading ? 'not-allowed' : 'pointer',
            transition: 'all 0.15s ease',
          }}
        >
          {isLoading ? 'Đang xử lý...' : isOpen ? '🔒 Đóng Cửa Hệ Thống' : '🔓 Mở Cửa Hệ Thống'}
        </button>
      </div>

      <div style={{
        display: 'grid',
        gridTemplateColumns: 'repeat(4, 1fr)',
        gap: 16,
        marginTop: 20,
        paddingTop: 16,
        borderTop: '1px solid var(--hairline-on-dark, #2b3139)',
        fontSize: 13,
      }}>
        <div>
          <div style={{ color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>NGÀY GIAO DỊCH EOD</div>
          <div style={{ fontWeight: 600, marginTop: 4, fontFamily: 'monospace' }}>{eodDate}</div>
        </div>
        <div>
          <div style={{ color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>TRẠNG THÁI BATCH EOD</div>
          <div style={{
            fontWeight: 600,
            marginTop: 4,
            color: eodStatus === 'COMPLETED' ? '#0ecb81' : eodStatus === 'RUNNING' ? 'var(--primary, #fcd535)' : eodStatus === 'FAILED' ? '#f6465d' : 'var(--text-secondary, #848e9c)',
          }}>{eodStatus}</div>
        </div>
        <div>
          <div style={{ color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>NGƯỜI ĐÓNG CUỐI</div>
          <div style={{ fontWeight: 500, marginTop: 4 }}>{lastClosedBy || 'N/A'}</div>
        </div>
        <div>
          <div style={{ color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>NGƯỜI MỞ CUỐI</div>
          <div style={{ fontWeight: 500, marginTop: 4 }}>{lastOpenedBy || 'N/A'}</div>
        </div>
      </div>
    </div>
  );
};
