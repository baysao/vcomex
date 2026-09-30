'use client';

import React, { useState } from 'react';

interface AccountRiskItem {
  id: string;
  sub_account_id: string;
  customer_name: string;
  tvkd_balance: number;
  mxv_balance: number;
  total_equity: number;
  required_margin: number;
  af_ratio: number;
  status: 'SAFE' | 'WARNING' | 'CALL_MARGIN' | 'FORCE_CLOSE';
  updated_at: string;
}

const mockAccountRiskList: AccountRiskItem[] = [
  {
    id: 'ars-001',
    sub_account_id: '045C000101-1',
    customer_name: 'Nguyễn Văn An',
    tvkd_balance: 150000000,
    mxv_balance: 350000000,
    total_equity: 500000000,
    required_margin: 400000000,
    af_ratio: 125.00,
    status: 'SAFE',
    updated_at: '2026-09-28T10:50:00.000Z',
  },
  {
    id: 'ars-002',
    sub_account_id: '045C000102-1',
    customer_name: 'Trần Thị Bình',
    tvkd_balance: 50000000,
    mxv_balance: 150000000,
    total_equity: 200000000,
    required_margin: 220000000,
    af_ratio: 90.91,
    status: 'WARNING',
    updated_at: '2026-09-28T10:50:00.000Z',
  },
  {
    id: 'ars-003',
    sub_account_id: '045C000103-1',
    customer_name: 'Lê Hoàng Cường',
    tvkd_balance: 20000000,
    mxv_balance: 80000000,
    total_equity: 100000000,
    required_margin: 130000000,
    af_ratio: 76.92,
    status: 'CALL_MARGIN',
    updated_at: '2026-09-28T10:50:00.000Z',
  },
  {
    id: 'ars-004',
    sub_account_id: '045C000104-1',
    customer_name: 'Pham Minh Đức',
    tvkd_balance: 10000000,
    mxv_balance: 40000000,
    total_equity: 50000000,
    required_margin: 85000000,
    af_ratio: 58.82,
    status: 'FORCE_CLOSE',
    updated_at: '2026-09-28T10:50:00.000Z',
  },
];

const tdStyle: React.CSSProperties = { padding: '12px 16px' };

function pillStyle(bg: string, fg: string, border: string): React.CSSProperties {
  return {
    display: 'inline-block', padding: '4px 10px', borderRadius: 'var(--radius-pill, 9999px)',
    fontSize: 12, fontWeight: 700, background: bg, color: fg, border: `1px solid ${border}`,
  };
}

export default function AccountStatusPage() {
  const [filterLevel, setFilterLevel] = useState<string>('ALL');
  const [searchQuery, setSearchQuery] = useState<string>('');

  const filteredAccounts = mockAccountRiskList.filter((acc) => {
    const matchesFilter = filterLevel === 'ALL' || acc.status === filterLevel;
    const matchesSearch =
      acc.sub_account_id.toLowerCase().includes(searchQuery.toLowerCase()) ||
      acc.customer_name.toLowerCase().includes(searchQuery.toLowerCase());
    return matchesFilter && matchesSearch;
  });

  const getRiskStatusBadge = (status: string) => {
    switch (status) {
      case 'SAFE':
        return <span style={pillStyle('var(--trading-up-bg, rgba(14,203,129,0.12))', 'var(--trading-up, #0ecb81)', 'rgba(14,203,129,0.3)')}>An toàn (SAFE)</span>;
      case 'WARNING':
        return <span style={pillStyle('rgba(252,213,53,0.12)', 'var(--primary, #fcd535)', 'rgba(252,213,53,0.3)')}>Cảnh báo (80-100%)</span>;
      case 'CALL_MARGIN':
        return <span style={pillStyle('rgba(245,172,55,0.12)', 'var(--trading-ref, #f5ac37)', 'rgba(245,172,55,0.3)')}>Call Margin (70-80%)</span>;
      case 'FORCE_CLOSE':
        return <span className="pulse-status" style={pillStyle('var(--trading-down-bg, rgba(246,70,93,0.12))', 'var(--trading-down, #f6465d)', 'rgba(246,70,93,0.4)')}>Force Close (&lt;70%)</span>;
      default:
        return <span style={pillStyle('var(--surface-elevated-dark, #2b3139)', 'var(--text-muted-strong, #929aa5)', 'var(--hairline-on-dark, #2b3139)')}>{status}</span>;
    }
  };

  const legendPill = (bg: string, fg: string, border: string, text: string) => (
    <span className="tabular-nums" style={{
      ...pillStyle(bg, fg, border), borderRadius: 'var(--radius-lg, 8px)',
      fontFamily: 'var(--font-mono)', fontWeight: 400,
    }}>{text}</span>
  );

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: 12 }}>
        <div>
          <div className="bo-crumb">
            <span>Quản trị rủi ro</span>
            <span>/</span>
            <span className="bo-sub-sm">Danh Sách Trạng Thái Tài Khoản</span>
          </div>
          <h1 style={{ fontSize: 24, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', letterSpacing: '-0.3px' }}>Trạng Thái Rủi Ro Tài Khoản</h1>
          <p style={{ fontSize: 14, color: 'var(--text-muted, #707a8a)' }}>
            Theo dõi thời gian thực tỷ lệ AF (Tài sản thực có / Ký quỹ duy trì) theo quy định HDSD Section 2.8
          </p>
        </div>
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
          {legendPill('var(--trading-up-bg, rgba(14,203,129,0.12))', 'var(--trading-up, #0ecb81)', 'rgba(14,203,129,0.4)', 'AF ≥ 100%: Safe')}
          {legendPill('rgba(245,172,55,0.12)', 'var(--trading-ref, #f5ac37)', 'rgba(245,172,55,0.4)', '70% ≤ AF < 80%: Call Margin')}
          {legendPill('var(--trading-down-bg, rgba(246,70,93,0.12))', 'var(--trading-down, #f6465d)', 'rgba(246,70,93,0.4)', 'AF < 70%: Force Close')}
        </div>
      </div>

      {/* Filter Toolbar */}
      <div style={{
        display: 'flex', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between',
        gap: 16, background: 'var(--surface-card-dark, #1e2329)', padding: 16,
        borderRadius: 'var(--radius-xl, 12px)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
          {['ALL', 'SAFE', 'WARNING', 'CALL_MARGIN', 'FORCE_CLOSE'].map((level) => {
            const active = filterLevel === level;
            return (
              <button
                key={level}
                onClick={() => setFilterLevel(level)}
                style={{
                  padding: '6px 12px', borderRadius: 'var(--radius-lg, 8px)',
                  fontSize: 12, fontWeight: 600,
                  background: active ? 'var(--info, #3b82f6)' : 'var(--surface-elevated-dark, #2b3139)',
                  color: active ? '#ffffff' : 'var(--text-muted, #707a8a)',
                  border: 'none', cursor: 'pointer',
                }}
              >
                {level === 'ALL' ? 'Tất cả' : level}
              </button>
            );
          })}
        </div>

        <div style={{ display: 'flex', gap: 12, alignItems: 'center' }}>
        <div style={{ width: 288 }}>
          <input
            type="text"
            placeholder="Tìm theo Mã TK / Tên khách hàng..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            style={{
              width: '100%', padding: '6px 12px', fontSize: 14,
              color: 'var(--text-on-dark, #ffffff)',
              background: 'var(--surface-elevated-dark, #2b3139)',
              border: '1px solid var(--hairline-on-dark, #2b3139)',
              borderRadius: 'var(--radius-lg, 8px)',
            }}
          />
        </div>
        <div>
          <button onClick={() => {
            const csv = ['TieuKhoan,TenKH,TVDK,MXV,NAV,KyQuyDuyTri,AF,TrangThai',
              ...filteredAccounts.map((a) => [a.sub_account_id, a.customer_name, a.tvkd_balance, a.mxv_balance, a.total_equity, a.required_margin, a.af_ratio, a.status].join(','))].join('\n');
            const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
            const link = document.createElement('a');
            link.href = url;
            link.download = 'trang-thai-rui-ro.csv';
            link.click();
            URL.revokeObjectURL(url);
          }} style={{
            padding: '6px 12px', fontSize: 12, fontWeight: 600,
            border: '1px solid #0ecb81', background: 'rgba(14,203,129,0.1)',
            color: '#0ecb81', borderRadius: 'var(--radius-lg, 8px)', cursor: 'pointer',
          }}>
            Kết xuất CSV
          </button>
        </div>
        </div>
      </div>

      {/* Account Risk Directory Table */}
      <div style={{ overflowX: 'auto', borderRadius: 'var(--radius-xl, 12px)', border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--surface-card-dark, #1e2329)' }}>
        <table style={{ width: '100%', textAlign: 'left', fontSize: 14, color: 'var(--text-body, #eaecef)', borderCollapse: 'collapse' }}>
          <thead style={{
            background: 'var(--surface-elevated-dark, #2b3139)',
            fontSize: 12, textTransform: 'uppercase', color: 'var(--text-muted, #707a8a)',
            borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
          }}>
            <tr>
              <th style={tdStyle}>Tiểu khoản</th>
              <th style={tdStyle}>Tên khách hàng</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>Số dư TVKD</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>Số dư MXV</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>Tổng tài sản (NAV)</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>Ký quỹ duy trì</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>Tỷ lệ AF</th>
              <th style={{ ...tdStyle, textAlign: 'center' }}>Trạng thái rủi ro</th>
            </tr>
          </thead>
          <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            {filteredAccounts.map((acc) => {
              const afColor =
                acc.af_ratio < 70
                  ? 'var(--trading-down, #f6465d)'
                  : acc.af_ratio < 80
                  ? 'var(--trading-ref, #f5ac37)'
                  : acc.af_ratio < 100
                  ? 'var(--primary, #fcd535)'
                  : 'var(--trading-up, #0ecb81)';
              return (
                <tr key={acc.id} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{acc.sub_account_id}</td>
                  <td style={{ ...tdStyle, color: 'var(--text-body, #eaecef)' }}>{acc.customer_name}</td>
                  <td style={{ ...tdStyle, textAlign: 'right' }}>
                    {acc.tvkd_balance.toLocaleString('vi-VN')} ₫
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'right' }}>
                    {acc.mxv_balance.toLocaleString('vi-VN')} ₫
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>
                    {acc.total_equity.toLocaleString('vi-VN')} ₫
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-muted, #707a8a)' }}>
                    {acc.required_margin.toLocaleString('vi-VN')} ₫
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 800, fontSize: 16 }}>
                    <span style={{ color: afColor }}>
                      {acc.af_ratio.toFixed(2)}%
                    </span>
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'center' }}>{getRiskStatusBadge(acc.status)}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
}
