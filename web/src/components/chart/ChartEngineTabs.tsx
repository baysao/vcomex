'use client';

import React, { useState } from 'react';
import { ContractInfoTab } from './ContractInfoTab';
import type { Contract } from '@/types/trading';

// 07-44-FIX6: hàng tab mirror Gốc cho engine OpenAlgo/Vela (vốn chỉ có toolbar).
// Nội dung đúng luật Gốc: chart thật / Thông tin thật / còn lại placeholder.

type EngineTab = 'chart' | 'info' | 'data' | 'analysis' | 'square';

const TABS: { id: EngineTab; label: string }[] = [
  { id: 'chart', label: 'Đồ thị' },
  { id: 'info', label: 'Thông tin' },
  { id: 'data', label: 'Dữ liệu' },
  { id: 'analysis', label: 'Phân tích giao dịch' },
  { id: 'square', label: 'Square' },
];

interface ChartEngineTabsProps {
  contract: Contract;
  /** Hàng toolbar sẵn của page (render dưới tab, trên nội dung — đúng thứ tự Gốc). */
  toolbar: React.ReactNode;
  /** Pane engine + panel soạn (hiện khi tab Đồ thị). */
  chart: React.ReactNode;
  /** 07-44-FIX7: zoom mirror gọi expand-in-page của page (như TradingChart). */
  isExpanded?: boolean;
  onToggleExpand?: () => void;
}

export const ChartEngineTabs: React.FC<ChartEngineTabsProps> = ({ contract, toolbar, chart, isExpanded, onToggleExpand }) => {
  const [tab, setTab] = useState<EngineTab>('chart');
  return (
    <>
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          height: '36px',
          padding: '0 12px',
          borderBottom: '1px solid var(--hairline-on-dark)',
          backgroundColor: '#181a20',
          gap: '8px',
          userSelect: 'none',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', height: '100%', gap: '16px' }}>
          {TABS.map((t) => {
            const isActive = tab === t.id;
            return (
              <button
                key={t.id}
                onClick={() => setTab(t.id)}
                style={{
                  height: '100%',
                  background: 'none',
                  border: 'none',
                  borderBottom: isActive ? '2px solid #F0B90B' : '2px solid transparent',
                  padding: '0 4px',
                  fontSize: '13px',
                  fontWeight: isActive ? 600 : 400,
                  color: isActive ? '#eaecef' : '#848e9c',
                  cursor: 'pointer',
                  display: 'flex',
                  alignItems: 'center',
                  transition: 'color 0.15s ease, border-color 0.15s ease',
                  boxSizing: 'border-box',
                }}
              >
                {t.label}
              </button>
            );
          })}
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
          <span
            style={{
              padding: '2px 6px',
              fontSize: '10px',
              fontWeight: 700,
              borderRadius: '4px',
              background: 'linear-gradient(135deg, #7c3aed 0%, #3b82f6 100%)',
              color: '#ffffff',
              cursor: 'pointer',
            }}
            title="Trợ lý AI Phân tích"
          >
            Ai
          </span>
          {/* 07-44-FIX7: 🔔 decorative y hệt Gốc (không handler) + zoom gọi expand page. */}
          <button
            style={{
              background: 'none',
              border: 'none',
              color: '#848e9c',
              fontSize: '13px',
              cursor: 'pointer',
              padding: '2px',
            }}
            title="Cảnh báo giá"
          >
            🔔
          </button>
          {onToggleExpand && (
            <button
              onClick={onToggleExpand}
              style={{
                background: 'none',
                border: 'none',
                color: '#848e9c',
                fontSize: '13px',
                cursor: 'pointer',
                padding: '2px',
              }}
              title={isExpanded ? 'Thu nhỏ' : 'Phóng to biểu đồ'}
            >
              {isExpanded ? '⤦' : '⤢'}
            </button>
          )}
        </div>
      </div>
      {toolbar}
      {/* 07-44-FIX7: khung content khóa chiều cao (minHeight 480 = cao chart) — tab nào cũng bằng nhau, dài thì scroll trong. */}
      <div style={{ flex: 1, minHeight: 480, minWidth: 0, display: 'flex', flexDirection: 'column' }}>
      {tab === 'chart' ? (
        chart
      ) : tab === 'info' ? (
        <div style={{ flex: 1, minHeight: 0, width: '100%', overflowY: 'auto' }}>
          <ContractInfoTab contract={contract} />
        </div>
      ) : (
        <div
          style={{
            flex: 1,
            minHeight: 0,
            overflowY: 'auto',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            color: '#848e9c',
            fontSize: '13px',
          }}
        >
          Tính năng đang được cập nhật…
        </div>
      )}
      </div>
    </>
  );
};
