'use client';

import React, { useState, useEffect, Suspense } from 'react';
import { useSearchParams } from 'next/navigation';
import { notifyNav } from '@/lib/navSync';

type TabType = 'CASH' | 'POSITION' | 'ORDER';

interface ReconItem {
  id: string;
  subAccountNo: string;
  accountName: string;
  fcomValue: number;
  mxvValue: number;
  difference: number;
  status: 'BALANCED' | 'UNBALANCED';
  unit: string;
}

const CASH_DATA: ReconItem[] = [
  { id: '1', subAccountNo: '00010001-01', accountName: 'Nguyen Van A', fcomValue: 1500000000, mxvValue: 1500000000, difference: 0, status: 'BALANCED', unit: 'VND' },
  { id: '2', subAccountNo: '00010002-01', accountName: 'Tran Thi B', fcomValue: 850000000, mxvValue: 850000000, difference: 0, status: 'BALANCED', unit: 'VND' },
  { id: '3', subAccountNo: '00010003-01', accountName: 'Le Van C', fcomValue: 1200000000, mxvValue: 1205000000, difference: -5000000, status: 'UNBALANCED', unit: 'VND' },
];

const POSITION_DATA: ReconItem[] = [
  { id: '1', subAccountNo: '00010001-01', accountName: 'Nguyen Van A (ZCEZ26)', fcomValue: 10, mxvValue: 10, difference: 0, status: 'BALANCED', unit: 'Lô' },
  { id: '2', subAccountNo: '00010002-01', accountName: 'Tran Thi B (CLEZ26)', fcomValue: 5, mxvValue: 5, difference: 0, status: 'BALANCED', unit: 'Lô' },
  { id: '3', subAccountNo: '00010004-01', accountName: 'Pham Van D (ZCEZ26)', fcomValue: 15, mxvValue: 12, difference: 3, status: 'UNBALANCED', unit: 'Lô' },
];

const ORDER_DATA: ReconItem[] = [
  { id: '1', subAccountNo: '00010001-01', accountName: 'Lệnh ORD-1001 (LO)', fcomValue: 5, mxvValue: 5, difference: 0, status: 'BALANCED', unit: 'Lô' },
  { id: '2', subAccountNo: '00010002-01', accountName: 'Lệnh ORD-1002 (MKT)', fcomValue: 2, mxvValue: 2, difference: 0, status: 'BALANCED', unit: 'Lô' },
];

const TAB_CRUMB: Record<TabType, string> = {
  CASH: 'Đối Chiếu Số Dư Tiền',
  POSITION: 'Đối Chiếu Số Dư Hợp Đồng',
  ORDER: 'Đối Chiếu Lệnh',
};

function ReconciliationContent() {
  const [activeTab, setActiveTab] = useState<TabType>('CASH');
  const [searchTerm, setSearchTerm] = useState('');

  // Deep-link từ submenu (?tab=): preset tab + notify sidebar (UAT-004 09-05).
  const searchParams = useSearchParams();
  useEffect(() => {
    const tab = searchParams.get('tab');
    if (tab === 'CASH' || tab === 'POSITION' || tab === 'ORDER') {
      setActiveTab(tab);
    } else {
      setActiveTab('CASH');
    }
    notifyNav();
  }, [searchParams]);

  const getDataForTab = (): ReconItem[] => {
    switch (activeTab) {
      case 'CASH': return CASH_DATA;
      case 'POSITION': return POSITION_DATA;
      case 'ORDER': return ORDER_DATA;
    }
  };

  const filteredData = getDataForTab().filter((item) =>
    item.subAccountNo.toLowerCase().includes(searchTerm.toLowerCase()) ||
    item.accountName.toLowerCase().includes(searchTerm.toLowerCase())
  );

  const unbalancedCount = filteredData.filter((i) => i.status === 'UNBALANCED').length;

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Quản lý vận hành</span>
          <span>/</span>
          <span className="bo-sub-sm">{TAB_CRUMB[activeTab]}</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>ĐỐI CHIẾU 3-TAB EOD (TIỀN / HỢP ĐỒNG / LỆNH) (HDSD 2.6.6)</h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Đối chiếu tự động giữa dữ liệu SACT và Sở Giao dịch Hàng hóa Việt Nam (MXV). Cảnh báo tức thì sai lệch &quot;Không cân&quot;
        </p>
      </div>

      {/* Tabs */}
      <div style={{ display: 'flex', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', marginBottom: 20 }}>
        <button
          onClick={() => setActiveTab('CASH')}
          style={{
            padding: '12px 24px', fontSize: 14, fontWeight: 600, border: 'none', borderBottom: activeTab === 'CASH' ? '2px solid var(--primary, #fcd535)' : 'none',
            background: 'transparent', color: activeTab === 'CASH' ? 'var(--primary, #fcd535)' : 'var(--text-secondary, #848e9c)', cursor: 'pointer',
          }}
        >💰 TAB 1: ĐỐI CHIẾU TIỀN</button>
        <button
          onClick={() => setActiveTab('POSITION')}
          style={{
            padding: '12px 24px', fontSize: 14, fontWeight: 600, border: 'none', borderBottom: activeTab === 'POSITION' ? '2px solid var(--primary, #fcd535)' : 'none',
            background: 'transparent', color: activeTab === 'POSITION' ? 'var(--primary, #fcd535)' : 'var(--text-secondary, #848e9c)', cursor: 'pointer',
          }}
        >📈 TAB 2: ĐỐI CHIẾU HỢP ĐỒNG / VỊ THẾ</button>
        <button
          onClick={() => setActiveTab('ORDER')}
          style={{
            padding: '12px 24px', fontSize: 14, fontWeight: 600, border: 'none', borderBottom: activeTab === 'ORDER' ? '2px solid var(--primary, #fcd535)' : 'none',
            background: 'transparent', color: activeTab === 'ORDER' ? 'var(--primary, #fcd535)' : 'var(--text-secondary, #848e9c)', cursor: 'pointer',
          }}
        >📋 TAB 3: ĐỐI CHIẾU SỔ LỆNH</button>
      </div>

      <div style={{
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-md, 8px)',
        padding: 20,
      }}>
        {/* Search & Status Summary */}
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <input
            type="text"
            placeholder="Tìm kiếm số tiểu khoản, tên NĐT..."
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            style={{
              width: 300, padding: '8px 12px', borderRadius: 4,
              border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
              color: '#ffffff', fontSize: 13,
            }}
          />

          <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
            {unbalancedCount > 0 && (
              <span style={{
                padding: '4px 12px', borderRadius: 4, background: 'rgba(246,70,93,0.15)',
                color: '#f6465d', fontWeight: 700, fontSize: 12, border: '1px solid #f6465d',
              }}>
                ⚠️ PHÁT HIỆN {unbalancedCount} BẢN GHI KHÔNG CÂN!
              </span>
            )}

            <button
              onClick={() => alert(`Đã xuất báo cáo Đối chiếu Tab ${activeTab} ra tệp Excel (.xlsx)`)}
              style={{
                padding: '8px 16px', fontSize: 12, fontWeight: 600, borderRadius: 4,
                border: '1px solid #0ecb81', background: 'rgba(14,203,129,0.1)', color: '#0ecb81', cursor: 'pointer',
              }}
            >📥 Kết Xuất Báo Cáo Excel</button>
          </div>
        </div>

        {/* Table */}
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, textAlign: 'left' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>
              <th style={{ padding: 10 }}>TIỂU KHOẢN</th>
              <th style={{ padding: 10 }}>TÊN NHÀ ĐẦU TƯ / MÔ TẢ</th>
              <th style={{ padding: 10, textAlign: 'right' }}>GIÁ TRỊ SACT</th>
              <th style={{ padding: 10, textAlign: 'right' }}>GIÁ TRỊ SỞ MXV</th>
              <th style={{ padding: 10, textAlign: 'right' }}>CHÊNH LỆCH (SACT - MXV)</th>
              <th style={{ padding: 10, textAlign: 'center' }}>TRẠNG THÁI ĐỐI CHIẾU</th>
            </tr>
          </thead>
          <tbody>
            {filteredData.map((item) => {
              const isUnbalanced = item.status === 'UNBALANCED';
              return (
                <tr key={item.id} style={{
                  borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
                  background: isUnbalanced ? 'rgba(246,70,93,0.08)' : 'transparent',
                }}>
                  <td style={{ padding: 10, fontWeight: 600, fontFamily: 'monospace' }}>{item.subAccountNo}</td>
                  <td style={{ padding: 10 }}>{item.accountName}</td>
                  <td style={{ padding: 10, textAlign: 'right', fontVariantNumeric: 'tabular-nums', fontWeight: 600 }}>
                    {item.fcomValue.toLocaleString()} {item.unit}
                  </td>
                  <td style={{ padding: 10, textAlign: 'right', fontVariantNumeric: 'tabular-nums', fontWeight: 600 }}>
                    {item.mxvValue.toLocaleString()} {item.unit}
                  </td>
                  <td style={{
                    padding: 10, textAlign: 'right', fontVariantNumeric: 'tabular-nums', fontWeight: 700,
                    color: isUnbalanced ? '#f6465d' : '#0ecb81',
                  }}>
                    {item.difference.toLocaleString()} {item.unit}
                  </td>
                  <td style={{ padding: 10, textAlign: 'center' }}>
                    <span style={{
                      padding: '3px 10px', borderRadius: 4,
                      background: isUnbalanced ? 'rgba(246,70,93,0.2)' : 'rgba(14,203,129,0.15)',
                      color: isUnbalanced ? '#f6465d' : '#0ecb81',
                      fontWeight: 700, fontSize: 11, border: isUnbalanced ? '1px solid #f6465d' : 'none',
                    }}>
                      {isUnbalanced ? '❌ KHÔNG CÂN' : '✅ CÂN ĐỐI'}
                    </span>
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

// useSearchParams bắt buộc Suspense boundary ở trang prerender static.
export default function Reconciliation3TabPage() {
  return (
    <Suspense fallback={null}>
      <ReconciliationContent />
    </Suspense>
  );
}
