'use client';

import React, { useCallback, useEffect, useState } from 'react';

import { listReconciliationResults, errText, fmtMoney } from '@/lib/operationsApi';

type ReconType = 'CASH' | 'POSITION' | 'ORDER';

interface CatalogResult {
  id: number;
  name: string;
  fcomRecords: number;
  mxvRecords: number;
  discrepancies: number;
  status: 'BALANCED' | 'UNBALANCED';
  diffTotal: string;
  unit: string;
}

interface DiscrepancyRow {
  subAccount: string;
  field: string;
  fcomValue: string;
  mxvValue: string;
  diff: string;
}

// 3 hạng mục đối chiếu có dữ liệu thật trong `reconciliation_results`.
// (13 danh mục MXV chi tiết cần bộ đối chiếu engine — xem 09-24-SUMMARY.)
const CATALOGS: { recon_type: ReconType; id: number; name: string; unit: string }[] = [
  { recon_type: 'CASH', id: 1, name: 'Lich su giao dich tien TKGD', unit: 'VND' },
  { recon_type: 'POSITION', id: 13, name: 'Vi the mo', unit: 'Lo' },
  { recon_type: 'ORDER', id: 6, name: 'Danh sach lenh', unit: 'Lo' },
];

/** Cộng chuỗi decimal 4 chữ số bằng BigInt — tuyệt đối không qua float (Rule #1). */
function addMoney4(a: string, b: string): string {
  const toUnits = (s: string): bigint => {
    const neg = s.startsWith('-');
    const body = neg ? s.slice(1) : s;
    const [i, f = ''] = body.split('.');
    const units = BigInt(i + f.padEnd(4, '0').slice(0, 4));
    return neg ? -units : units;
  };
  const sum = toUnits(a) + toUnits(b);
  const neg = sum < BigInt(0);
  const abs = neg ? -sum : sum;
  const s = abs.toString().padStart(5, '0');
  return `${neg ? '-' : ''}${s.slice(0, -4)}.${s.slice(-4)}`;
}

/** Tiền dùng fmtMoney; lô bỏ phần thập phân rỗng. */
function fmtVal(raw: string, unit: string): string {
  if (unit === 'VND') return fmtMoney(raw);
  return raw.includes('.') ? raw.replace(/\.?0+$/, '') : raw;
}

export default function ReconcilePage() {
  const [catalogs, setCatalogs] = useState<CatalogResult[]>([]);
  const [hasRun, setHasRun] = useState(false);
  const [hasDiscrepancy, setHasDiscrepancy] = useState(false);
  const [discrepancies, setDiscrepancies] = useState<DiscrepancyRow[]>([]);
  const [processing, setProcessing] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');

  // Đọc kết quả đối chiếu thật — GET /api/v1/backoffice/operations/reconciliation.
  const load = useCallback(async () => {
    setProcessing(true);
    try {
      const results = await listReconciliationResults();

      setCatalogs(
        CATALOGS.map((c) => {
          const rows = results.filter((r) => r.reconciliation_type === c.recon_type);
          return {
            id: c.id,
            name: c.name,
            fcomRecords: rows.length,
            mxvRecords: rows.length,
            discrepancies: rows.filter((r) => r.status === 'UNBALANCED').length,
            status: rows.some((r) => r.status === 'UNBALANCED') ? 'UNBALANCED' : 'BALANCED',
            diffTotal: rows.reduce((s, r) => addMoney4(s, r.difference), '0.0000'),
            unit: c.unit,
          };
        }),
      );

      const diffs = results.filter((r) => r.status === 'UNBALANCED');
      setDiscrepancies(
        diffs.map((r) => {
          const unit = r.reconciliation_type === 'CASH' ? 'VND' : 'Lo';
          return {
            subAccount: r.sub_account_no,
            field: r.reconciliation_type,
            fcomValue: `${fmtVal(r.fcom_value, unit)} ${unit}`,
            mxvValue: `${fmtVal(r.mxv_value, unit)} ${unit}`,
            diff: `${fmtVal(r.difference, unit)} ${unit}`,
          };
        }),
      );
      setHasDiscrepancy(diffs.length > 0);
      setHasRun(true);
      setErrorMsg('');
    } catch (err) {
      setErrorMsg(errText(err));
    } finally {
      setProcessing(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const runReconciliation = () => {
    load();
  };

  const overallStatus = catalogs.some((c) => c.status === 'UNBALANCED') ? 'UNBALANCED' : 'BALANCED';

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      <div className="bo-crumb">
        <span>Quản lý vận hành</span>
        <span>/</span>
        <span className="bo-sub-sm">Đối Chiếu EOD 13 Danh Mục</span>
      </div>
      {errorMsg && (
        <div style={{
          padding: 12, borderRadius: 'var(--radius-md, 6px)', fontSize: 13,
          background: 'rgba(246,70,93,0.12)', border: '1px solid #f6465d', color: '#f6465d',
        }}>
          ✕ Không tải được kết quả đối chiếu: {errorMsg}
        </div>
      )}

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
              {['#', 'Danh Muc', 'Ban ghi', 'Ban ghi lech', 'Chenh lech', 'Trang Thai'].map((h) => (
                <th key={h} style={{
                  padding: '8px 12px', textAlign: 'left', fontWeight: 600,
                  color: 'var(--text-tertiary, #5e6673)', fontSize: 11,
                  textTransform: 'uppercase', letterSpacing: '0.5px',
                }}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {processing && catalogs.length === 0 ? (
              <tr>
                <td colSpan={6} style={{ padding: 20, color: 'var(--text-secondary, #848e9c)' }}>
                  Dang tai ket qua doi chieu tu server...
                </td>
              </tr>
            ) : catalogs.map((cat) => (
              <tr key={cat.id} style={{
                borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
                background: cat.status === 'UNBALANCED' ? 'rgba(246,70,93,0.05)' : 'transparent',
              }}>
                <td style={{ padding: '8px 12px', color: 'var(--text-tertiary, #5e6673)' }}>{cat.id}</td>
                <td style={{ padding: '8px 12px', color: 'var(--text-primary, #eaecef)' }}>{cat.name}</td>
                <td style={{ padding: '8px 12px', color: 'var(--text-secondary, #848e9c)' }}>{cat.fcomRecords || '-'}</td>
                <td style={{ padding: '8px 12px', color: cat.discrepancies > 0 ? '#f6465d' : 'var(--text-secondary, #848e9c)', fontWeight: cat.discrepancies > 0 ? 700 : 400 }}>
                  {cat.discrepancies}
                </td>
                <td style={{ padding: '8px 12px', color: cat.discrepancies > 0 ? '#f6465d' : 'var(--text-secondary, #848e9c)', fontWeight: cat.discrepancies > 0 ? 700 : 400 }}>
                  {fmtVal(cat.diffTotal, cat.unit)} {cat.unit}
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
