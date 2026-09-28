'use client';

import React, { useState } from 'react';
import { CashLedgerEntry } from '@/types/report';
import { FileText, Download, Search } from 'lucide-react';

interface CashStatementTableProps {
  entries: CashLedgerEntry[];
}

const tdStyle: React.CSSProperties = { padding: 10 };

export default function CashStatementTable({ entries }: CashStatementTableProps) {
  const [dateRange, setDateRange] = useState<string>('30_DAYS');
  const [searchTerm, setSearchTerm] = useState<string>('');

  const filtered = entries.filter((entry) => {
    const matchesSearch =
      searchTerm === '' ||
      entry.transactionId.toLowerCase().includes(searchTerm.toLowerCase()) ||
      entry.description.toLowerCase().includes(searchTerm.toLowerCase()) ||
      (entry.referenceNo && entry.referenceNo.toLowerCase().includes(searchTerm.toLowerCase()));
    return matchesSearch;
  });

  const handleExportCSV = () => {
    const headers = 'Ma GD,Thoi Gian,Loai GD,Dien Giai,So Tien (VND),So Du Cuoi (VND)\n';
    const rows = filtered
      .map(
        (e) =>
          `"${e.transactionId}","${e.timestamp}","${e.transactionType}","${e.description}",${e.amountVND},${e.runningBalanceVND}`
      )
      .join('\n');

    const blob = new Blob([headers + rows], { type: 'text/csv;charset=utf-8;' });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.setAttribute('download', `Sao_Ke_Tien_${new Date().toISOString().substring(0, 10)}.csv`);
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
  };

  const selectStyle: React.CSSProperties = {
    width: '100%', padding: '8px 12px', fontSize: 13,
    color: 'var(--text-on-dark, #ffffff)',
    background: 'var(--canvas-dark, #0b0e11)',
    border: '1px solid var(--hairline-on-dark, #2b3139)',
    borderRadius: 'var(--radius-md, 6px)',
  };

  return (
    <div style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-lg, 8px)', padding: 20,
      color: 'var(--text-on-dark, #ffffff)',
      display: 'flex', flexDirection: 'column', gap: 16,
    }}>
      <div style={{
        display: 'flex', justifyContent: 'space-between', alignItems: 'center',
        gap: 12, flexWrap: 'wrap',
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <FileText style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
          <h2 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
            Sao Kê Biến Động Số Dư Tiền (Cash Ledger Audit Trail - HDSD 3.5.2)
          </h2>
        </div>

        <button
          type="button"
          onClick={handleExportCSV}
          style={{
            padding: '6px 12px', background: 'var(--surface-elevated-dark, #2b3139)',
            color: 'var(--text-on-dark, #ffffff)', fontSize: 12, fontWeight: 700,
            borderRadius: 'var(--radius-md, 6px)',
            display: 'flex', alignItems: 'center', gap: 6,
          }}
        >
          <Download style={{ width: 16, height: 16, color: 'var(--primary, #fcd535)' }} />
          <span>Xuất Báo Cáo CSV</span>
        </button>
      </div>

      {/* Filters */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: 12, fontSize: 12 }}>
        <div style={{ position: 'relative' }}>
          <Search style={{
            width: 16, height: 16, position: 'absolute', left: 12, top: 10,
            color: 'var(--text-muted, #707a8a)',
          }} />
          <input
            type="text"
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            placeholder="Tìm theo Mã GD, diễn giải..."
            style={{ ...selectStyle, paddingLeft: 36 }}
          />
        </div>

        <div>
          <select value={dateRange} onChange={(e) => setDateRange(e.target.value)} style={selectStyle}>
            <option value="TODAY">Hôm Nay</option>
            <option value="7_DAYS">7 Ngày Gần Nhất</option>
            <option value="30_DAYS">30 Ngày Gần Nhất</option>
            <option value="THIS_MONTH">Tháng Này</option>
          </select>
        </div>
      </div>

      {/* Ledger Table */}
      <div style={{ overflowX: 'auto' }}>
        <table style={{ width: '100%', textAlign: 'left', fontSize: 12, borderCollapse: 'collapse' }}>
          <thead>
            <tr style={{
              background: 'var(--canvas-dark, #0b0e11)',
              color: 'var(--text-muted, #707a8a)',
              borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
            }}>
              <th style={tdStyle}>MÃ GD</th>
              <th style={tdStyle}>THỜI GIAN</th>
              <th style={tdStyle}>LOẠI GD</th>
              <th style={tdStyle}>DIỄN GIẢI / NỘI DUNG</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>PHÁT SINH (VND)</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>SỐ DƯ CUỐI (VND)</th>
            </tr>
          </thead>
          <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            {filtered.length === 0 ? (
              <tr>
                <td colSpan={6} style={{ padding: 32, textAlign: 'center', color: 'var(--text-muted, #707a8a)' }}>
                  Không tìm thấy dữ liệu sao kê tiền nào.
                </td>
              </tr>
            ) : (
              filtered.map((item) => {
                const positive = item.amountVND >= 0;
                return (
                  <tr key={item.transactionId} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                    <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{item.transactionId}</td>
                    <td style={{ ...tdStyle, color: 'var(--text-muted, #707a8a)', fontSize: 11 }}>{item.timestamp}</td>
                    <td style={{ ...tdStyle, fontWeight: 600, color: 'var(--primary, #fcd535)' }}>{item.transactionType}</td>
                    <td style={{ ...tdStyle, color: 'var(--text-body, #eaecef)' }}>{item.description}</td>
                    <td style={{
                      ...tdStyle, textAlign: 'right', fontWeight: 700,
                      color: positive ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)',
                    }}>
                      {positive ? '+' : ''}
                      {item.amountVND.toLocaleString('vi-VN')}
                    </td>
                    <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>
                      {item.runningBalanceVND.toLocaleString('vi-VN')}
                    </td>
                  </tr>
                );
              })
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
