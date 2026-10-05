'use client';

import React, { useCallback, useEffect, useState } from 'react';

import { listMXVRequests, errText, fmtMoney, type MXVRequest } from '@/lib/operationsApi';

export default function MXVRequestsPage() {
  const [requests, setRequests] = useState<MXVRequest[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [errorMsg, setErrorMsg] = useState('');
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('ALL');

  // Lịch sử yêu cầu gửi MXV đọc từ PG — GET /operations/mxv/requests.
  const load = useCallback(async () => {
    try {
      const list = await listMXVRequests();
      setRequests(list);
      setErrorMsg('');
    } catch (err) {
      setErrorMsg(errText(err));
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const filteredRequests = requests.filter((r) => {
    const matchesSearch =
      r.request_code.toLowerCase().includes(searchTerm.toLowerCase()) ||
      r.sub_account_no.toLowerCase().includes(searchTerm.toLowerCase()) ||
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
        {errorMsg && (
          <div style={{
            marginBottom: 12, padding: 12, borderRadius: 4, fontSize: 13,
            background: 'rgba(246,70,93,0.12)', border: '1px solid #f6465d', color: '#f6465d',
          }}>
            ✕ Không tải được danh sách yêu cầu MXV: {errorMsg}
          </div>
        )}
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
            {isLoading ? (
              <tr><td colSpan={8} style={{ padding: 20, textAlign: 'center', color: 'var(--text-secondary, #848e9c)' }}>Đang tải danh sách yêu cầu MXV...</td></tr>
            ) : filteredRequests.length === 0 ? (
              <tr><td colSpan={8} style={{ padding: 20, textAlign: 'center', color: 'var(--text-secondary, #848e9c)' }}>Không có yêu cầu MXV nào khớp bộ lọc</td></tr>
            ) : filteredRequests.map((r) => (
              <tr key={r.id} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                <td style={{ padding: 10, fontWeight: 600, fontFamily: 'monospace', color: 'var(--primary, #fcd535)' }}>
                  {r.request_code}
                </td>
                <td style={{ padding: 10, fontFamily: 'monospace' }}>{r.generated_transaction ?? '—'}</td>
                <td style={{ padding: 10, fontWeight: 600 }}>{r.sub_account_no}</td>
                <td style={{ padding: 10, textAlign: 'right', fontVariantNumeric: 'tabular-nums', fontWeight: 600 }}>
                  {fmtMoney(r.quantity_amount)} VND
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
                <td style={{ padding: 10, fontSize: 12, color: r.mxv_reject_reason ? '#f6465d' : 'var(--text-tertiary, #5e6673)' }}>
                  {r.mxv_reject_reason || '-'}
                </td>
                <td style={{ padding: 10, fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
                  {r.created_at.replace('T', ' ').slice(0, 19)}<br />
                  <span style={{ fontSize: 11, color: 'var(--text-tertiary, #5e6673)' }}>by {r.created_by}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
