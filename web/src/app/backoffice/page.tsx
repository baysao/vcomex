'use client';

import React from 'react';

const STAT_CARDS = [
  { label: 'GD Chờ Duyệt', value: '12', color: '#f5ac37', icon: '⏳' },
  { label: 'EOD Đối Chiếu', value: 'Balanced', color: '#0ecb81', icon: '✅' },
  { label: 'Cảnh Báo Ký Quỹ', value: '2', color: '#f6465d', icon: '⚠️' },
  { label: 'SEV-1 Alerts', value: '0', color: '#0ecb81', icon: '🛡️' },
];

const CATALOG_STATUS = [
  { id: 1, name: 'Lịch sử GD tiền TKGD', matched: 100 },
  { id: 2, name: 'Quản lý ký quỹ', matched: 100 },
  { id: 3, name: 'Trạng thái TKGD', matched: 100 },
  { id: 4, name: 'Quản lý hợp đồng', matched: 100 },
  { id: 5, name: 'Tỷ giá thanh toán', matched: 100 },
  { id: 6, name: 'Danh sách lệnh', matched: 100 },
  { id: 7, name: 'Danh sách TKGD', matched: 100 },
  { id: 8, name: 'Giá thanh toán', matched: 100 },
  { id: 9, name: 'Trạng thái tất toán', matched: 100 },
  { id: 10, name: 'Tỷ giá quy đổi', matched: 100 },
  { id: 11, name: 'Quản lý hàng hóa', matched: 100 },
  { id: 12, name: 'Khớp lệnh', matched: 100 },
  { id: 13, name: 'Vị thế mở', matched: 100 },
];

export default function BackofficeDashboardPage() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
      <div className="bo-crumb">
        <span>Backoffice</span>
        <span>/</span>
        <span className="bo-sub-sm">Dashboard</span>
      </div>
      {/* Stat Cards */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 12 }}>
        {STAT_CARDS.map((card) => (
          <div key={card.label} style={{
            background: 'var(--surface-card-dark, #1e2329)',
            border: '1px solid var(--hairline-on-dark, #2b3139)',
            borderRadius: 'var(--radius-lg, 8px)',
            padding: '16px 20px',
          }}>
            <div style={{
              display: 'flex', alignItems: 'center', justifyContent: 'space-between',
              marginBottom: 8,
            }}>
              <span style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)', fontWeight: 500 }}>
                {card.label}
              </span>
              <span style={{ fontSize: 18 }}>{card.icon}</span>
            </div>
            <div style={{
              fontSize: 28, fontWeight: 700, color: card.color,
              fontVariantNumeric: 'tabular-nums',
            }}>{card.value}</div>
          </div>
        ))}
      </div>

      {/* 13 Catalog Status Table */}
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
          <span style={{ fontSize: 14, fontWeight: 600 }}>Tiến Độ Đối Chiếu 13 Danh Mục MXV</span>
          <span style={{
            fontSize: 11, fontWeight: 600,
            padding: '3px 10px',
            borderRadius: 'var(--radius-pill, 9999px)',
            background: 'rgba(14,203,129,0.15)',
            color: '#0ecb81',
          }}>13/13 Balanced</span>
        </div>
        <table style={{
          width: '100%', borderCollapse: 'collapse',
          fontSize: 12, fontVariantNumeric: 'tabular-nums',
        }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
              {['#', 'Danh Mục', 'Tỷ Lệ Khớp', 'Trạng Thái'].map((h) => (
                <th key={h} style={{
                  padding: '8px 16px', textAlign: 'left', fontWeight: 600,
                  color: 'var(--text-tertiary, #5e6673)', fontSize: 11,
                  textTransform: 'uppercase', letterSpacing: '0.5px',
                }}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {CATALOG_STATUS.map((cat) => (
              <tr key={cat.id} style={{
                borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
              }}>
                <td style={{ padding: '8px 16px', color: 'var(--text-tertiary, #5e6673)' }}>{cat.id}</td>
                <td style={{ padding: '8px 16px', color: 'var(--text-primary, #eaecef)' }}>{cat.name}</td>
                <td style={{ padding: '8px 16px' }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    <div style={{
                      width: 80, height: 4, borderRadius: 2,
                      background: 'var(--hairline-on-dark, #2b3139)',
                    }}>
                      <div style={{
                        width: `${cat.matched}%`, height: '100%', borderRadius: 2,
                        background: cat.matched === 100 ? '#0ecb81' : '#f6465d',
                      }} />
                    </div>
                    <span style={{ color: cat.matched === 100 ? '#0ecb81' : '#f6465d', fontWeight: 500 }}>
                      {cat.matched}%
                    </span>
                  </div>
                </td>
                <td style={{ padding: '8px 16px' }}>
                  <span style={{
                    padding: '2px 8px', borderRadius: 'var(--radius-pill, 9999px)',
                    fontSize: 11, fontWeight: 600,
                    background: cat.matched === 100 ? 'rgba(14,203,129,0.15)' : 'rgba(246,70,93,0.15)',
                    color: cat.matched === 100 ? '#0ecb81' : '#f6465d',
                  }}>
                    {cat.matched === 100 ? 'Balanced' : 'Unbalanced'}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
