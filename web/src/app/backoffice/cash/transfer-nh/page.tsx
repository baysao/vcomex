'use client';

import React, { useState } from 'react';
import Link from 'next/link';

export default function TransferNHPage() {
  const [selectedIds, setSelectedIds] = useState<number[]>([]);
  const [transList, setTransList] = useState([
    {
      id: 101,
      trans_code: 'DT60',
      sub_account_no: '045C000123-1',
      customer_name: 'Nguyễn Văn An',
      amount: 10000000,
      fee: 11000,
      fee_type: 'OUT',
      bank_info: 'TCB - 1903123456 - NGUYEN VAN AN',
      status: 'PENDING_APPROVAL',
      maker_id: '1001',
      created_at: '2026-09-25 14:20:00',
    },
    {
      id: 102,
      trans_code: 'DT60',
      sub_account_no: '045C000124-1',
      customer_name: 'Công ty CP Nông Sản Việt',
      amount: 50000000,
      fee: 22000,
      fee_type: 'OUT',
      bank_info: 'VCB - 0011001234567 - CTY CP NONG SAN VIET',
      status: 'PENDING_APPROVAL',
      maker_id: '1001',
      created_at: '2026-09-25 14:25:00',
    },
  ]);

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
        selectedIds.includes(t.id) ? { ...t, status: 'COMPLETED' } : t
      )
    );
    setSelectedIds([]);
  };

  const handleBatchReject = () => {
    setTransList(
      transList.map((t) =>
        selectedIds.includes(t.id) ? { ...t, status: 'REJECTED' } : t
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
            <span className="bo-sub-sm">Chuyển tiền ngân hàng</span>
          </div>
          <h1 className="bo-title">Duyệt Lệnh Chuyển Tiền Ngân Hàng (DT60 / DT61 / DT62)</h1>
        </div>
        <div className="bo-row">
          <button
            disabled={selectedIds.length === 0}
            onClick={handleBatchApprove}
            className="bo-btn is-sm is-ok"
          >
            ✓ Duyệt Batch DT62 ({selectedIds.length})
          </button>
          <button
            disabled={selectedIds.length === 0}
            onClick={handleBatchReject}
            className="bo-btn is-sm is-danger"
          >
            ✗ Từ Chối Batch DT61 ({selectedIds.length})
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
              <th className="py-3 px-4 text-right">Phí</th>
              <th className="py-3 px-4">Thông Tin Thụ Hưởng</th>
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
                  {t.amount.toLocaleString()} VND
                </td>
                <td className="num muted">
                  {t.fee.toLocaleString()} VND ({t.fee_type})
                </td>
                <td className="num muted">{t.bank_info}</td>
                <td className="py-3 px-4 text-center font-bold">
                  {t.status === 'PENDING_APPROVAL' && (
                    <span className="bo-pill is-warn">
                      Chờ duyệt
                    </span>
                  )}
                  {t.status === 'COMPLETED' && (
                    <span className="bo-pill is-ok">
                      Đã duyệt DT62
                    </span>
                  )}
                  {t.status === 'REJECTED' && (
                    <span className="bo-pill is-err">
                      Từ chối DT61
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
