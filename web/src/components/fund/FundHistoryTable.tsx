'use client';

import React, { useState } from 'react';
import { FundTransferRequest, FundTransferType, FundTransferStatus } from '@/types/fund';
import { History, Search } from 'lucide-react';

interface FundHistoryTableProps {
  history: FundTransferRequest[];
}

const tdStyle: React.CSSProperties = { padding: 10 };

function typeColor(type: FundTransferType): string {
  switch (type) {
    case 'BANK_WITHDRAW': return 'var(--trading-down, #f6465d)';
    case 'MXV_DEPOSIT': return 'var(--trading-up, #0ecb81)';
    case 'MXV_WITHDRAW': return 'var(--primary, #fcd535)';
    case 'INTERNAL': return 'var(--info, #3b82f6)';
    default: return 'var(--text-muted-strong, #929aa5)';
  }
}

function TypeLabel({ type }: { type: FundTransferType }) {
  const label =
    type === 'BANK_WITHDRAW' ? 'Rút Ngân Hàng'
    : type === 'MXV_DEPOSIT' ? 'Nộp MXV'
    : type === 'MXV_WITHDRAW' ? 'Rút MXV'
    : type === 'INTERNAL' ? 'Chuyển Nội Bộ'
    : type;
  return <span style={{ fontWeight: 700, color: typeColor(type) }}>{label}</span>;
}

function StatusBadge({ status }: { status: FundTransferStatus }) {
  const map: Record<string, { bg: string; fg: string; label: string }> = {
    SUCCESS: { bg: 'var(--trading-up-bg, rgba(14,203,129,0.12))', fg: 'var(--trading-up, #0ecb81)', label: 'Thành Công' },
    PENDING: { bg: 'rgba(252,213,53,0.12)', fg: 'var(--primary, #fcd535)', label: 'Chờ Duyệt' },
    REJECTED: { bg: 'var(--trading-down-bg, rgba(246,70,93,0.12))', fg: 'var(--trading-down, #f6465d)', label: 'Từ Chối' },
  };
  const s = map[status] ?? { bg: 'var(--surface-elevated-dark, #2b3139)', fg: 'var(--text-muted, #707a8a)', label: status };
  return (
    <span style={{
      display: 'inline-block', padding: '2px 8px', borderRadius: 'var(--radius-sm, 4px)',
      fontSize: 10, fontWeight: 700, background: s.bg, color: s.fg,
    }}>
      {s.label}
    </span>
  );
}

export default function FundHistoryTable({ history }: FundHistoryTableProps) {
  const [typeFilter, setTypeFilter] = useState<string>('ALL');
  const [statusFilter, setStatusFilter] = useState<string>('ALL');
  const [searchTerm, setSearchTerm] = useState<string>('');

  const filtered = history.filter((item) => {
    const matchesType = typeFilter === 'ALL' || item.transferType === typeFilter;
    const matchesStatus = statusFilter === 'ALL' || item.status === statusFilter;
    const matchesSearch =
      searchTerm === '' ||
      item.requestId.toLowerCase().includes(searchTerm.toLowerCase()) ||
      item.targetAccount.toLowerCase().includes(searchTerm.toLowerCase()) ||
      item.note.toLowerCase().includes(searchTerm.toLowerCase());

    return matchesType && matchesStatus && matchesSearch;
  });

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
    }}>
      <div style={{
        display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
        paddingBottom: 12, marginBottom: 16,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <History style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
          <h2 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
            Nhật Ký &amp; Sao Kê Giao Dịch Tiền
          </h2>
        </div>
      </div>

      {/* Filter Toolbar */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: 12, marginBottom: 16, fontSize: 12 }}>
        {/* Search */}
        <div style={{ position: 'relative' }}>
          <Search style={{
            width: 16, height: 16, position: 'absolute', left: 12, top: 10,
            color: 'var(--text-muted, #707a8a)',
          }} />
          <input
            type="text"
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            placeholder="Tìm theo Mã GD, STK, nội dung..."
            style={{ ...selectStyle, paddingLeft: 36 }}
          />
        </div>

        {/* Type Filter */}
        <div>
          <select value={typeFilter} onChange={(e) => setTypeFilter(e.target.value)} style={selectStyle}>
            <option value="ALL">Tất cả Loại Giao Dịch</option>
            <option value="BANK_WITHDRAW">Rút Tiền Ra Ngân Hàng</option>
            <option value="MXV_DEPOSIT">Nộp Tiền Sang MXV</option>
            <option value="MXV_WITHDRAW">Rút Tiền Từ MXV</option>
            <option value="INTERNAL">Chuyển Tiền Nội Bộ</option>
          </select>
        </div>

        {/* Status Filter */}
        <div>
          <select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)} style={selectStyle}>
            <option value="ALL">Tất cả Trạng Thái</option>
            <option value="SUCCESS">Thành Công</option>
            <option value="PENDING">Chờ Duyệt</option>
            <option value="REJECTED">Từ Chối</option>
          </select>
        </div>
      </div>

      {/* Table */}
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
              <th style={tdStyle}>TK NGUỒN</th>
              <th style={tdStyle}>TK ĐÍCH / THỤ HƯỞNG</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>SỐ TIỀN (VND)</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>PHÍ (VND)</th>
              <th style={{ ...tdStyle, textAlign: 'center' }}>TRẠNG THÁI</th>
            </tr>
          </thead>
          <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            {filtered.length === 0 ? (
              <tr>
                <td colSpan={8} style={{ padding: 32, textAlign: 'center', color: 'var(--text-muted, #707a8a)' }}>
                  Không có dữ liệu giao dịch tiền nào khớp với bộ lọc.
                </td>
              </tr>
            ) : (
              filtered.map((item) => (
                <tr key={item.requestId} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{item.requestId}</td>
                  <td style={{ ...tdStyle, color: 'var(--text-muted, #707a8a)', fontSize: 11 }}>{item.transactionTime}</td>
                  <td style={tdStyle}><TypeLabel type={item.transferType} /></td>
                  <td style={{ ...tdStyle, color: 'var(--text-body, #eaecef)' }}>{item.sourceAccount}</td>
                  <td style={{ ...tdStyle, color: 'var(--text-body, #eaecef)' }}>
                    {item.targetBankName ? `${item.targetBankName} - ` : ''}
                    {item.targetAccount}
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontSize: 14 }}>
                    {item.amountVND.toLocaleString('vi-VN')}
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-muted, #707a8a)' }}>
                    {item.feeVND.toLocaleString('vi-VN')}
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'center' }}><StatusBadge status={item.status} /></td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
