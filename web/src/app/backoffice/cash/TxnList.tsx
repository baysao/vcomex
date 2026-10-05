'use client';

import React, { useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import {
  listTransactions, updateTransactionStatus, fmtMoney, TABULAR, errText, type CashTransaction,
} from '@/lib/cashApi';

function isPending(s: string): boolean {
  return s === 'PENDING' || s === 'PENDING_APPROVAL';
}

export default function TxnListPage({ title, crumb, transCode }: { title: string; crumb: string; transCode?: string }) {
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [transList, setTransList] = useState<CashTransaction[]>([]);
  const [loading, setLoading] = useState(true);
  const [acting, setActing] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    const session = getStoredSession();
    setLoading(true);
    try {
      const res = await listTransactions({ trans_code: transCode, limit: 100, offset: 0 }, session?.user.id);
      setTransList(res.transactions);
      setError(null);
    } catch (e) {
      setError(errText(e));
    } finally {
      setLoading(false);
    }
  }, [transCode]);

  useEffect(() => {
    void load();
  }, [load]);

  const toggleSelect = (id: string) => {
    setSelectedIds((prev) => (prev.includes(id) ? prev.filter((i) => i !== id) : [...prev, id]));
  };

  const toggleSelectAll = () => {
    setSelectedIds((prev) => (prev.length === transList.length ? [] : transList.map((t) => t.trans_id)));
  };

  const batch = async (status: 'APPROVED' | 'REJECTED') => {
    const session = getStoredSession();
    setActing(true);
    try {
      const updated = await Promise.all(
        selectedIds.map((id) => updateTransactionStatus(id, { status, checker_id: session?.user.id }, session?.user.id)),
      );
      const map = new Map(updated.map((u) => [u.trans_id, u]));
      setTransList((prev) => prev.map((t) => map.get(t.trans_id) ?? t));
      setSelectedIds([]);
      setError(null);
    } catch (e) {
      setError(errText(e));
    } finally {
      setActing(false);
    }
  };

  return (
    <div className="bo-page">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/cash/management" className="bo-crumb">Quản trị tiền</Link>
            <span>/</span>
            <span className="bo-sub-sm">{crumb}</span>
          </div>
          <h1 className="bo-title">{title}</h1>
        </div>
        <div className="bo-row">
          <button disabled={selectedIds.length === 0 || acting} onClick={() => void batch('APPROVED')} className="bo-btn is-sm is-ok">
            ✓ Duyệt ({selectedIds.length})
          </button>
          <button disabled={selectedIds.length === 0 || acting} onClick={() => void batch('REJECTED')} className="bo-btn is-sm is-danger">
            ✗ Từ chối ({selectedIds.length})
          </button>
          <button onClick={() => void load()} disabled={loading} className="bo-btn is-sm is-ghost">Tải lại</button>
        </div>
      </div>

      {loading && <div className="bo-card bo-sub-sm">Đang tải giao dịch…</div>}
      {error && <div className="bo-card bo-stack-xs"><div className="bo-pill is-err">Lỗi</div><div className="bo-sub-sm">{error}</div></div>}

      {!loading && !error && (
      <div className="bo-table-wrap">
        <table className="bo-table">
          <thead>
            <tr className="bo-table">
              <th className="ctr">
                <input type="checkbox" checked={selectedIds.length === transList.length && transList.length > 0} onChange={toggleSelectAll} className="bo-check" />
              </th>
              <th className="py-3 px-4">Mã GD</th>
              <th className="py-3 px-4">Sub Account</th>
              <th className="py-3 px-4 text-right">Số Tiền</th>
              <th className="py-3 px-4">Ngày Lập</th>
              <th className="py-3 px-4 text-center">Trạng Thái</th>
            </tr>
          </thead>
          <tbody className="bo-tbody">
            {transList.map((t) => (
              <tr key={t.trans_id} className="">
                <td className="py-3 px-4 text-center">
                  <input type="checkbox" checked={selectedIds.includes(t.trans_id)} onChange={() => toggleSelect(t.trans_id)} className="bo-check" />
                </td>
                <td className="primary">#{t.trans_id} ({t.trans_code})</td>
                <td className="py-3 px-4 font-mono">{t.sub_account_no}</td>
                <td className="num primary" style={TABULAR}>{fmtMoney(t.amount)} VND</td>
                <td className="py-3 px-4 muted">{t.created_at}</td>
                <td className="py-3 px-4 text-center font-bold">
                  {isPending(t.status) && <span className="bo-pill is-warn">Chờ duyệt</span>}
                  {(t.status === 'COMPLETED' || t.status === 'APPROVED') && <span className="bo-pill is-ok">Đã duyệt</span>}
                  {t.status === 'REJECTED' && <span className="bo-pill is-err">Từ chối</span>}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {transList.length === 0 && <div className="bo-sub-sm bo-center-text">Không có giao dịch nào.</div>}
      </div>
      )}
    </div>
  );
}
