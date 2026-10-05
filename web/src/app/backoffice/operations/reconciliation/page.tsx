'use client';

import React, { useCallback, useEffect, useState, Suspense } from 'react';
import { useSearchParams } from 'next/navigation';
import { notifyNav } from '@/lib/navSync';
import { listReconciliationResults, errText, fmtMoney, type ReconType } from '@/lib/operationsApi';

type TabType = ReconType;

interface ReconItem {
  id: string;
  subAccountNo: string;
  accountName: string;
  fcomValue: string; // chuỗi NUMERIC(18,4) từ server — KHÔNG number (Rule #1)
  mxvValue: string;
  difference: string;
  status: 'BALANCED' | 'UNBALANCED';
  unit: string;
}

/** Tiền (CASH) dùng `fmtMoney`; lô (POSITION/ORDER) bỏ phần thập phân rỗng. */
function fmtValue(raw: string, unit: string): string {
  if (unit === 'VND') return fmtMoney(raw);
  return raw.includes('.') ? raw.replace(/\.?0+$/, '') : raw;
}

const TAB_CRUMB: Record<TabType, string> = {
  CASH: 'Đối Chiếu Số Dư Tiền',
  POSITION: 'Đối Chiếu Số Dư Hợp Đồng',
  ORDER: 'Đối Chiếu Lệnh',
};

function ReconciliationContent() {
  const [activeTab, setActiveTab] = useState<TabType>('CASH');
  const [searchTerm, setSearchTerm] = useState('');
  const [rows, setRows] = useState<ReconItem[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [errorMsg, setErrorMsg] = useState('');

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

  // Kết quả đối chiếu đọc từ PG theo tab — GET /operations/reconciliation?recon_type=
  const load = useCallback(async (tab: TabType) => {
    setIsLoading(true);
    try {
      const list = await listReconciliationResults({ recon_type: tab });
      const unit = tab === 'CASH' ? 'VND' : 'Lô';
      setRows(
        list.map((r) => ({
          id: String(r.id),
          subAccountNo: r.sub_account_no,
          accountName: `Kỳ ${r.batch_date} · ${r.reconciliation_type}`,
          fcomValue: r.fcom_value,
          mxvValue: r.mxv_value,
          difference: r.difference,
          status: r.status,
          unit,
        })),
      );
      setErrorMsg('');
    } catch (err) {
      setErrorMsg(errText(err));
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    load(activeTab);
  }, [activeTab, load]);

  const filteredData = rows.filter((item) =>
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
        {errorMsg && (
          <div style={{
            marginBottom: 12, padding: 12, borderRadius: 4, fontSize: 13,
            background: 'rgba(246,70,93,0.12)', border: '1px solid #f6465d', color: '#f6465d',
          }}>
            ✕ Không tải được kết quả đối chiếu: {errorMsg}
          </div>
        )}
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
            {isLoading ? (
              <tr><td colSpan={6} style={{ padding: 24, textAlign: 'center', color: 'var(--text-secondary, #848e9c)' }}>Đang tải kết quả đối chiếu...</td></tr>
            ) : filteredData.length === 0 ? (
              <tr><td colSpan={6} style={{ padding: 24, textAlign: 'center', color: 'var(--text-secondary, #848e9c)' }}>{errorMsg ? 'Không có dữ liệu' : 'Chưa có kết quả đối chiếu cho tab này'}</td></tr>
            ) : filteredData.map((item) => {
              const isUnbalanced = item.status === 'UNBALANCED';
              return (
                <tr key={item.id} style={{
                  borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
                  background: isUnbalanced ? 'rgba(246,70,93,0.08)' : 'transparent',
                }}>
                  <td style={{ padding: 10, fontWeight: 600, fontFamily: 'monospace' }}>{item.subAccountNo}</td>
                  <td style={{ padding: 10 }}>{item.accountName}</td>
                  <td style={{ padding: 10, textAlign: 'right', fontVariantNumeric: 'tabular-nums', fontWeight: 600 }}>
                    {fmtValue(item.fcomValue, item.unit)} {item.unit}
                  </td>
                  <td style={{ padding: 10, textAlign: 'right', fontVariantNumeric: 'tabular-nums', fontWeight: 600 }}>
                    {fmtValue(item.mxvValue, item.unit)} {item.unit}
                  </td>
                  <td style={{
                    padding: 10, textAlign: 'right', fontVariantNumeric: 'tabular-nums', fontWeight: 700,
                    color: isUnbalanced ? '#f6465d' : '#0ecb81',
                  }}>
                    {fmtValue(item.difference, item.unit)} {item.unit}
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
