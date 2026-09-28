'use client';

import React, { useState } from 'react';

interface MXVRequest {
  id: string;
  requestCode: string;
  generatedTransaction: string;
  subAccountNo: string;
  accountNumber: string;
  quantityAmount: number;
  description: string;
  status: 'PENDING' | 'PENDING_MXV' | 'COMPLETED' | 'REJECTED';
  mxvRejectReason?: string;
  createdAt: string;
  createdBy: string;
}

const INITIAL_REQUESTS: MXVRequest[] = [
  {
    id: 'REQ-001',
    requestCode: 'REQ-20260925-001',
    generatedTransaction: 'TX-MXV-88912',
    subAccountNo: '00010001-01',
    accountNumber: '00010001',
    quantityAmount: 500000000,
    description: 'Yêu cầu chuyển tiền nộp ký quỹ bổ sung MXV',
    status: 'COMPLETED',
    createdAt: '2026-09-25 09:15:30',
    createdBy: 'GDV_LEVA',
  },
  {
    id: 'REQ-002',
    requestCode: 'REQ-20260925-002',
    generatedTransaction: 'TX-MXV-88913',
    subAccountNo: '00010002-01',
    accountNumber: '00010002',
    quantityAmount: 200000000,
    description: 'Yêu cầu rút tiền ký quỹ dư thừa MXV',
    status: 'REJECTED',
    mxvRejectReason: 'Số dư ký quỹ khả dụng không đủ sau khi tính rổ rủi ro',
    createdAt: '2026-09-25 10:45:12',
    createdBy: 'GDV_TRANB',
  },
  {
    id: 'REQ-003',
    requestCode: 'REQ-20260925-003',
    generatedTransaction: 'TX-MXV-88914',
    subAccountNo: '00010003-01',
    accountNumber: '00010003',
    quantityAmount: 1000000000,
    description: 'Yêu cầu nộp tiền đầu ngày',
    status: 'PENDING_MXV',
    createdAt: '2026-09-25 14:20:00',
    createdBy: 'GDV_NGUYENC',
  },
];

export default function MXVRequestsPage() {
  const [requests, setRequests] = useState<MXVRequest[]>(INITIAL_REQUESTS);
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('ALL');

  const filteredRequests = requests.filter((r) => {
    const matchesSearch =
      r.requestCode.toLowerCase().includes(searchTerm.toLowerCase()) ||
      r.subAccountNo.toLowerCase().includes(searchTerm.toLowerCase()) ||
      r.description.toLowerCase().includes(searchTerm.toLowerCase());
    const matchesStatus = statusFilter === 'ALL' || r.status === statusFilter;
    return matchesSearch && matchesStatus;
  });

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Quản lý vận hành</span>
          <span>/</span>
          <span className="bo-sub-sm">Tra Cứu Yêu Cầu Gửi MXV</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>TRA CỨU YÊU CẦU GỬI SỞ MXV (HDSD 2.6.7)</h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Tra cứu toàn bộ lịch sử các yêu cầu nộp/rút tiền và giao dịch điều chỉnh gửi sang Sở MXV kèm lý do từ chối (nếu có)
        </p>
      </div>

      <div style={{
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-md, 8px)',
        padding: 20,
      }}>
        {/* Filters */}
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <div style={{ display: 'flex', gap: 12 }}>
            <input
              type="text"
              placeholder="Tìm theo Mã yêu cầu, Số tiểu khoản..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              style={{
                width: 280, padding: '8px 12px', borderRadius: 4,
                border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
                color: '#ffffff', fontSize: 13,
              }}
            />

            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              style={{
                padding: '8px 12px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)',
                background: 'var(--canvas-dark, #0b0e11)', color: '#ffffff', fontSize: 13, cursor: 'pointer',
              }}
            >
              <option value="ALL">Tất cả trạng thái</option>
              <option value="PENDING">PENDING (Chờ xử lý)</option>
              <option value="PENDING_MXV">PENDING_MXV (Đang gửi MXV)</option>
              <option value="COMPLETED">COMPLETED (Thành công)</option>
              <option value="REJECTED">REJECTED (Bị từ chối)</option>
            </select>
          </div>

          <button
            onClick={() => alert('Đã kết xuất danh sách Yêu cầu MXV ra tệp CSV!')}
            style={{
              padding: '8px 16px', fontSize: 12, fontWeight: 600, borderRadius: 4,
              border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'transparent',
              color: 'var(--text-primary, #eaecef)', cursor: 'pointer',
            }}
          >📥 Export CSV</button>
        </div>

        {/* Table */}
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, textAlign: 'left' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>
              <th style={{ padding: 10 }}>MÃ YÊU CẦU</th>
              <th style={{ padding: 10 }}>GIAO DỊCH PHÁT SINH</th>
              <th style={{ padding: 10 }}>TIỂU KHOẢN</th>
              <th style={{ padding: 10, textAlign: 'right' }}>SỐ TIỀN</th>
              <th style={{ padding: 10 }}>DIỄN GIẢI</th>
              <th style={{ padding: 10 }}>TRẠNG THÁI</th>
              <th style={{ padding: 10 }}>LÝ DO TỪ CHỐI (MXV)</th>
              <th style={{ padding: 10 }}>NGÀY TẠO / NGƯỜI TẠO</th>
            </tr>
          </thead>
          <tbody>
            {filteredRequests.map((r) => (
              <tr key={r.id} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                <td style={{ padding: 10, fontWeight: 600, fontFamily: 'monospace', color: 'var(--primary, #fcd535)' }}>
                  {r.requestCode}
                </td>
                <td style={{ padding: 10, fontFamily: 'monospace' }}>{r.generatedTransaction}</td>
                <td style={{ padding: 10, fontWeight: 600 }}>{r.subAccountNo}</td>
                <td style={{ padding: 10, textAlign: 'right', fontVariantNumeric: 'tabular-nums', fontWeight: 600 }}>
                  {r.quantityAmount.toLocaleString()} VND
                </td>
                <td style={{ padding: 10, fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>{r.description}</td>
                <td style={{ padding: 10 }}>
                  <span style={{
                    padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
                    background: r.status === 'COMPLETED' ? 'rgba(14,203,129,0.15)' :
                      r.status === 'REJECTED' ? 'rgba(246,70,93,0.15)' : 'rgba(252,213,53,0.15)',
                    color: r.status === 'COMPLETED' ? '#0ecb81' :
                      r.status === 'REJECTED' ? '#f6465d' : 'var(--primary, #fcd535)',
                  }}>{r.status}</span>
                </td>
                <td style={{ padding: 10, fontSize: 12, color: r.mxvRejectReason ? '#f6465d' : 'var(--text-tertiary, #5e6673)' }}>
                  {r.mxvRejectReason || '-'}
                </td>
                <td style={{ padding: 10, fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
                  {r.createdAt}<br />
                  <span style={{ fontSize: 11, color: 'var(--text-tertiary, #5e6673)' }}>by {r.createdBy}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
