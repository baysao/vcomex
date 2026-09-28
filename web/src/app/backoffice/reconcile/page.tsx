'use client';

import React, { useState } from 'react';

interface CatalogResult {
  id: number;
  name: string;
  fcomRecords: number;
  mxvRecords: number;
  discrepancies: number;
  status: 'BALANCED' | 'UNBALANCED';
}

interface DiscrepancyRow {
  subAccount: string;
  field: string;
  fcomValue: string;
  mxvValue: string;
  diff: string;
}

const INITIAL_CATALOGS: CatalogResult[] = [
  { id: 1, name: 'Lich su giao dich tien TKGD', fcomRecords: 0, mxvRecords: 0, discrepancies: 0, status: 'BALANCED' },
  { id: 2, name: 'Quan ly ky quy', fcomRecords: 0, mxvRecords: 0, discrepancies: 0, status: 'BALANCED' },
  { id: 3, name: 'Trang thai TKGD', fcomRecords: 0, mxvRecords: 0, discrepancies: 0, status: 'BALANCED' },
  { id: 4, name: 'Quan ly hop dong', fcomRecords: 0, mxvRecords: 0, discrepancies: 0, status: 'BALANCED' },
  { id: 5, name: 'Ty gia thanh toan', fcomRecords: 0, mxvRecords: 0, discrepancies: 0, status: 'BALANCED' },
  { id: 6, name: 'Danh sach lenh', fcomRecords: 0, mxvRecords: 0, discrepancies: 0, status: 'BALANCED' },
  { id: 7, name: 'Danh sach TKGD', fcomRecords: 0, mxvRecords: 0, discrepancies: 0, status: 'BALANCED' },
  { id: 8, name: 'Gia thanh toan', fcomRecords: 0, mxvRecords: 0, discrepancies: 0, status: 'BALANCED' },
  { id: 9, name: 'Trang thai tat toan', fcomRecords: 0, mxvRecords: 0, discrepancies: 0, status: 'BALANCED' },
  { id: 10, name: 'Ty gia quy doi', fcomRecords: 0, mxvRecords: 0, discrepancies: 0, status: 'BALANCED' },
  { id: 11, name: 'Quan ly hang hoa', fcomRecords: 0, mxvRecords: 0, discrepancies: 0, status: 'BALANCED' },
  { id: 12, name: 'Khop lenh', fcomRecords: 0, mxvRecords: 0, discrepancies: 0, status: 'BALANCED' },
  { id: 13, name: 'Vi the mo', fcomRecords: 0, mxvRecords: 0, discrepancies: 0, status: 'BALANCED' },
];

export default function ReconcilePage() {
  const [catalogs, setCatalogs] = useState(INITIAL_CATALOGS);
  const [hasRun, setHasRun] = useState(false);
  const [hasDiscrepancy, setHasDiscrepancy] = useState(false);
  const [discrepancies, setDiscrepancies] = useState<DiscrepancyRow[]>([]);
  const [processing, setProcessing] = useState(false);

  const runReconciliation = () => {
    setProcessing(true);
    setTimeout(() => {
      const simulated = INITIAL_CATALOGS.map((cat) => ({
        ...cat,
        fcomRecords: Math.floor(Math.random() * 500) + 100,
        mxvRecords: Math.floor(Math.random() * 500) + 100,
      }));

      // Simulate discrepancy on catalog 1 (Cash) - TC_RISK_004
      simulated[0] = { ...simulated[0], fcomRecords: 245, mxvRecords: 245, discrepancies: 1, status: 'UNBALANCED' };

      const simDisc: DiscrepancyRow[] = [
        { subAccount: '045C000123-1', field: 'cash_mxv', fcomValue: '200,000,000 VND', mxvValue: '150,000,000 VND', diff: '50,000,000 VND' },
      ];

      setCatalogs(simulated);
      setDiscrepancies(simDisc);
      setHasDiscrepancy(true);
      setHasRun(true);
      setProcessing(false);
    }, 800);
  };

  const overallStatus = catalogs.some((c) => c.status === 'UNBALANCED') ? 'UNBALANCED' : 'BALANCED';

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      <div className="bo-crumb">
        <span>Quản lý vận hành</span>
        <span>/</span>
        <span className="bo-sub-sm">Đối Chiếu EOD 13 Danh Mục</span>
      </div>
      {/* Action Bar */}
      <div style={{ display: 'flex', gap: 8 }}>
        <button onClick={runReconciliation} disabled={processing} style={{
          padding: '8px 20px', fontSize: 13, fontWeight: 700, border: 'none',
          borderRadius: 'var(--radius-sm, 4px)', cursor: processing ? 'wait' : 'pointer',
          background: 'var(--primary, #fcd535)', color: 'var(--on-primary, #181a20)',
        }}>{processing ? 'Dang xu ly...' : 'Chay Doi Chieu EOD'}</button>
        <button style={{
          padding: '8px 20px', fontSize: 13, fontWeight: 600,
          border: '1px solid var(--hairline-on-dark, #2b3139)',
          borderRadius: 'var(--radius-sm, 4px)', background: 'transparent',
          color: 'var(--text-secondary, #848e9c)', cursor: 'pointer',
        }}>Xuat Bao Cao CSV</button>
      </div>

      {/* TC_RISK_004 Alert Banner */}
      {hasRun && hasDiscrepancy && (
        <div style={{
          background: 'rgba(246,70,93,0.12)',
          border: '2px solid #f6465d',
          borderRadius: 'var(--radius-lg, 8px)',
          padding: '16px 20px',
        }}>
          <div style={{
            fontSize: 14, fontWeight: 700, color: '#f6465d',
            letterSpacing: '0.5px', marginBottom: 8,
          }}>
            [CANH BAO: LECH SO DU - PHAT HIEN SAI LECH VOI DU LIEU SO MXV]
          </div>
          <div style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
            He thong phat hien sai lech du lieu giua so cai noi bo SACT va bao cao So MXV.
            Vui long kiem tra chi tiet ben duoi va tao phieu dieu chinh DC04/DC05.
          </div>
        </div>
      )}

      {/* 13 Catalog Table */}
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
          <span style={{ fontSize: 14, fontWeight: 600 }}>Trang Thai 13 Danh Muc MXV</span>
          {hasRun && (
            <span style={{
              fontSize: 11, fontWeight: 600, padding: '3px 10px',
              borderRadius: 'var(--radius-pill, 9999px)',
              background: overallStatus === 'BALANCED' ? 'rgba(14,203,129,0.15)' : 'rgba(246,70,93,0.15)',
              color: overallStatus === 'BALANCED' ? '#0ecb81' : '#f6465d',
            }}>{overallStatus}</span>
          )}
        </div>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 12, fontVariantNumeric: 'tabular-nums' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
              {['#', 'Danh Muc', 'Ban ghi SACT', 'Ban ghi MXV', 'Chenh lech', 'Trang Thai'].map((h) => (
                <th key={h} style={{
                  padding: '8px 12px', textAlign: 'left', fontWeight: 600,
                  color: 'var(--text-tertiary, #5e6673)', fontSize: 11,
                  textTransform: 'uppercase', letterSpacing: '0.5px',
                }}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {catalogs.map((cat) => (
              <tr key={cat.id} style={{
                borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
                background: cat.status === 'UNBALANCED' ? 'rgba(246,70,93,0.05)' : 'transparent',
              }}>
                <td style={{ padding: '8px 12px', color: 'var(--text-tertiary, #5e6673)' }}>{cat.id}</td>
                <td style={{ padding: '8px 12px', color: 'var(--text-primary, #eaecef)' }}>{cat.name}</td>
                <td style={{ padding: '8px 12px', color: 'var(--text-secondary, #848e9c)' }}>{cat.fcomRecords || '-'}</td>
                <td style={{ padding: '8px 12px', color: 'var(--text-secondary, #848e9c)' }}>{cat.mxvRecords || '-'}</td>
                <td style={{ padding: '8px 12px', color: cat.discrepancies > 0 ? '#f6465d' : 'var(--text-secondary, #848e9c)', fontWeight: cat.discrepancies > 0 ? 700 : 400 }}>
                  {cat.discrepancies}
                </td>
                <td style={{ padding: '8px 12px' }}>
                  <span style={{
                    padding: '2px 10px', borderRadius: 'var(--radius-pill, 9999px)',
                    fontSize: 11, fontWeight: 600,
                    background: cat.status === 'BALANCED' ? 'rgba(14,203,129,0.15)' : 'rgba(246,70,93,0.15)',
                    color: cat.status === 'BALANCED' ? '#0ecb81' : '#f6465d',
                  }}>{cat.status === 'BALANCED' ? 'Khop' : 'Lech'}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* Discrepancy Details */}
      {hasRun && discrepancies.length > 0 && (
        <div style={{
          background: 'var(--surface-card-dark, #1e2329)',
          border: '1px solid #f6465d',
          borderRadius: 'var(--radius-lg, 8px)',
          overflow: 'hidden',
        }}>
          <div style={{ padding: '14px 20px', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
            <span style={{ fontSize: 14, fontWeight: 600, color: '#f6465d' }}>Chi Tiet Chenh Lech</span>
          </div>
          <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 12, fontVariantNumeric: 'tabular-nums' }}>
            <thead>
              <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                {['Tieu khoan', 'Truong', 'Gia tri SACT', 'Gia tri MXV', 'Do chenh lech', 'Thao tac'].map((h) => (
                  <th key={h} style={{
                    padding: '8px 12px', textAlign: 'left', fontWeight: 600,
                    color: 'var(--text-tertiary, #5e6673)', fontSize: 11,
                    textTransform: 'uppercase',
                  }}>{h}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {discrepancies.map((d, i) => (
                <tr key={i} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td style={{ padding: '8px 12px', color: 'var(--text-primary, #eaecef)', fontWeight: 600 }}>{d.subAccount}</td>
                  <td style={{ padding: '8px 12px', color: 'var(--text-secondary, #848e9c)' }}>{d.field}</td>
                  <td style={{ padding: '8px 12px', color: 'var(--text-primary, #eaecef)' }}>{d.fcomValue}</td>
                  <td style={{ padding: '8px 12px', color: 'var(--text-primary, #eaecef)' }}>{d.mxvValue}</td>
                  <td style={{ padding: '8px 12px', color: '#f6465d', fontWeight: 700 }}>{d.diff}</td>
                  <td style={{ padding: '8px 12px' }}>
                    <button style={{
                      padding: '4px 12px', fontSize: 11, fontWeight: 600, border: 'none',
                      borderRadius: 'var(--radius-sm, 4px)', cursor: 'pointer',
                      background: 'rgba(252,213,53,0.15)', color: 'var(--primary, #fcd535)',
                    }}>Tao DC04</button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
