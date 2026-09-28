'use client';

import React, { useState } from 'react';
import Link from 'next/link';

interface MxvWithdrawReq {
  id: number;
  trans_code: string;
  sub_account_no: string;
  customer_name: string;
  amount: number;
  status: 'PENDING_APPROVAL' | 'COMPLETED' | 'REJECTED';
  maker_id: string;
  created_at: string;
}

const initialList: MxvWithdrawReq[] = [
  {
    id: 301, trans_code: 'DT31', sub_account_no: '045C000123-1',
    customer_name: 'Nguyễn Văn An', amount: 50000000,
    status: 'PENDING_APPROVAL', maker_id: '1001', created_at: '2026-09-27 13:20:00',
  },
  {
    id: 302, trans_code: 'DT31', sub_account_no: '045C000125-1',
    customer_name: 'Trần Thị Bình', amount: 30000000,
    status: 'PENDING_APPROVAL', maker_id: '1003', created_at: '2026-09-27 14:02:00',
  },
];

export default function WithdrawListPage() {
  const [selectedIds, setSelectedIds] = useState<number[]>([]);
  const [transList, setTransList] = useState(initialList);

  const toggleSelect = (id: number) => {
    if (selectedIds.includes(id)) {
      setSelectedIds(selectedIds.filter((i) => i !== id));
    } else {
      setSelectedIds([...selectedIds, id]);
    }
  };

  const toggleSelectAll = () => {
    if (selectedIds.length === transList.length) {
      setSelectedIds([]);
    } else {
      setSelectedIds(transList.map((t) => t.id));
    }
  };

  const handleBatchApprove = () => {
    setTransList(
      transList.map((t) =>
        selectedIds.includes(t.id) ? { ...t, status: 'COMPLETED' as const } : t
      )
    );
    setSelectedIds([]);
  };

  const handleBatchReject = () => {
    setTransList(
      transList.map((t) =>
        selectedIds.includes(t.id) ? { ...t, status: 'REJECTED' as const } : t
      )
    );
    setSelectedIds([]);
  };

  return (
    <div className="bo-page">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/cash/management" className="bo-crumb">
              Quản trị tiền
            </Link>
            <span>/</span>
            <span className="bo-sub-sm">Danh sách rút MXV</span>
          </div>
          <h1 className="bo-title">Duyệt Lệnh Rút Ký Quỹ MXV (DT31)</h1>
        </div>
        <div className="bo-row">
          <button
            disabled={selectedIds.length === 0}
            onClick={handleBatchApprove}
            className="bo-btn is-sm is-ok"
          >
            ✓ Duyệt ({selectedIds.length})
          </button>
          <button
            disabled={selectedIds.length === 0}
            onClick={handleBatchReject}
            className="bo-btn is-sm is-danger"
          >
            ✗ Từ chối ({selectedIds.length})
          </button>
        </div>
      </div>

      <div className="bo-table-wrap">
        <table className="bo-table">
          <thead>
            <tr className="bo-table">
              <th className="ctr">
                <input
                  type="checkbox"
                  checked={selectedIds.length === transList.length && transList.length > 0}
                  onChange={toggleSelectAll}
                  className="bo-check"
                />
              </th>
              <th className="py-3 px-4">Mã GD</th>
              <th className="py-3 px-4">Sub Account</th>
              <th className="py-3 px-4">Tên KH</th>
              <th className="py-3 px-4 text-right">Số Tiền Rút</th>
              <th className="py-3 px-4">Ngày Lập</th>
              <th className="py-3 px-4 text-center">Trạng Thái</th>
            </tr>
          </thead>
          <tbody className="bo-tbody">
            {transList.map((t) => (
              <tr key={t.id} className="">
                <td className="py-3 px-4 text-center">
                  <input
                    type="checkbox"
                    checked={selectedIds.includes(t.id)}
                    onChange={() => toggleSelect(t.id)}
                    className="bo-check"
                  />
                </td>
                <td className="primary">#{t.id} ({t.trans_code})</td>
                <td className="py-3 px-4 font-mono">{t.sub_account_no}</td>
                <td className="py-3 px-4 font-semibold">{t.customer_name}</td>
                <td className="num primary">
                  {t.amount.toLocaleString('vi-VN')} VND
                </td>
                <td className="py-3 px-4 muted">{t.created_at}</td>
                <td className="py-3 px-4 text-center font-bold">
                  {t.status === 'PENDING_APPROVAL' && (
                    <span className="bo-pill is-warn">
                      Chờ duyệt
                    </span>
                  )}
                  {t.status === 'COMPLETED' && (
                    <span className="bo-pill is-ok">
                      Đã duyệt
                    </span>
                  )}
                  {t.status === 'REJECTED' && (
                    <span className="bo-pill is-err">
                      Từ chối
                    </span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
