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
    <div className="space-y-6">
      <div className="flex items-center justify-between border-b border-slate-800 pb-4">
        <div>
          <div className="flex items-center gap-2 text-xs text-slate-400 mb-1">
            <Link href="/backoffice/cash/management" className="hover:text-slate-200">
              Quản trị tiền
            </Link>
            <span>/</span>
            <span className="text-yellow-400 font-medium">Chuyển tiền ngân hàng</span>
          </div>
          <h1 className="text-xl font-bold text-slate-100">Duyệt Lệnh Chuyển Tiền Ngân Hàng (DT60 / DT61 / DT62)</h1>
        </div>
        <div className="flex gap-2 text-xs font-semibold">
          <button
            disabled={selectedIds.length === 0}
            onClick={handleBatchApprove}
            className="px-3 py-1.5 bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-white rounded shadow"
          >
            ✓ Duyệt Batch DT62 ({selectedIds.length})
          </button>
          <button
            disabled={selectedIds.length === 0}
            onClick={handleBatchReject}
            className="px-3 py-1.5 bg-red-600 hover:bg-red-500 disabled:opacity-50 text-white rounded shadow"
          >
            ✗ Từ Chối Batch DT61 ({selectedIds.length})
          </button>
        </div>
      </div>

      <div className="bg-slate-900 border border-slate-800 rounded-xl overflow-x-auto">
        <table className="w-full text-left border-collapse text-xs">
          <thead>
            <tr className="border-b border-slate-800 bg-slate-950/50 text-slate-400 font-semibold">
              <th className="py-3 px-4 w-10 text-center">
                <input
                  type="checkbox"
                  checked={selectedIds.length === transList.length && transList.length > 0}
                  onChange={toggleSelectAll}
                  className="rounded border-slate-800 bg-slate-950"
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
          <tbody className="divide-y divide-slate-800 text-slate-200">
            {transList.map((t) => (
              <tr key={t.id} className="hover:bg-slate-800/30">
                <td className="py-3 px-4 text-center">
                  <input
                    type="checkbox"
                    checked={selectedIds.includes(t.id)}
                    onChange={() => toggleSelect(t.id)}
                    className="rounded border-slate-800 bg-slate-950"
                  />
                </td>
                <td className="py-3 px-4 font-mono font-bold text-yellow-400">#{t.id} ({t.trans_code})</td>
                <td className="py-3 px-4 font-mono">{t.sub_account_no}</td>
                <td className="py-3 px-4 font-semibold">{t.customer_name}</td>
                <td className="py-3 px-4 text-right font-mono font-bold text-yellow-400 tabular-nums">
                  {t.amount.toLocaleString()} VND
                </td>
                <td className="py-3 px-4 text-right font-mono tabular-nums text-slate-400">
                  {t.fee.toLocaleString()} VND ({t.fee_type})
                </td>
                <td className="py-3 px-4 font-mono text-[11px] text-slate-300">{t.bank_info}</td>
                <td className="py-3 px-4 text-center font-bold">
                  {t.status === 'PENDING_APPROVAL' && (
                    <span className="px-2 py-0.5 rounded bg-yellow-500/10 text-yellow-400 border border-yellow-500/20">
                      Chờ duyệt
                    </span>
                  )}
                  {t.status === 'COMPLETED' && (
                    <span className="px-2 py-0.5 rounded bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                      Đã duyệt DT62
                    </span>
                  )}
                  {t.status === 'REJECTED' && (
                    <span className="px-2 py-0.5 rounded bg-red-500/10 text-red-400 border border-red-500/20">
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
