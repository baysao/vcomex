'use client';

import React, { useCallback, useEffect, useState } from 'react';

import { listMatches, listOrders, errText, fmtMoney } from '@/lib/ordersApi';

interface BrokerCommission {
  broker_id: string;
  matched_orders: number;
  commission: string; // chuỗi 4 chữ số thập phân — KHÔNG number (Rule #1)
  period: string;
}

/**
 * Cộng chuỗi decimal 4 chữ số bằng BigInt — tuyệt đối không qua float.
 * `a`, `b` là chuỗi canonical từ server ("25000.0000").
 */
function addMoney4(a: string, b: string): string {
  const toUnits = (s: string): bigint => {
    const neg = s.startsWith('-');
    const body = neg ? s.slice(1) : s;
    const [i, f = ''] = body.split('.');
    const units = BigInt(i + f.padEnd(4, '0').slice(0, 4));
    return neg ? -units : units;
  };
  const sum = toUnits(a) + toUnits(b);
  const neg = sum < BigInt(0);
  const abs = neg ? -sum : sum;
  const s = abs.toString().padStart(5, '0');
  return `${neg ? '-' : ''}${s.slice(0, -4)}.${s.slice(-4)}`;
}

export default function CommissionPage() {
  const [commList, setCommList] = useState<BrokerCommission[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [errorMsg, setErrorMsg] = useState('');

  // Hoa hồng gộp theo môi giới (maker) từ lệnh đã khớp — dữ liệu API thật.
  const load = useCallback(async () => {
    try {
      const [matches, { orders }] = await Promise.all([
        listMatches({ limit: 1000 }),
        listOrders({ limit: 1000, offset: 0 }),
      ]);
      const makerByOrder = new Map<string, string>(orders.map((o) => [o.order_id, o.maker_id]));
      const byMaker = new Map<string, { count: number; fee: string }>();
      for (const m of matches) {
        const maker = makerByOrder.get(m.order_id) ?? 'UNKNOWN';
        const cur = byMaker.get(maker) ?? { count: 0, fee: '0.0000' };
        byMaker.set(maker, { count: cur.count + 1, fee: addMoney4(cur.fee, m.fee) });
      }
      const period = new Date().toLocaleDateString('vi-VN', { month: '2-digit', year: 'numeric' });
      setCommList(
        Array.from(byMaker.entries())
          .map(([id, v]) => ({ broker_id: id, matched_orders: v.count, commission: v.fee, period }))
          .sort((a, b) => a.broker_id.localeCompare(b.broker_id)),
      );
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

  const totalCommission = commList.reduce((s, r) => addMoney4(s, r.commission), '0.0000');
  const totalOrders = commList.reduce((s, r) => s + r.matched_orders, 0);

  return (
    <div className="bo-page">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <span>Lệnh</span>
            <span>/</span>
            <span className="bo-sub-sm">Hoa Hồng Môi Giới</span>
          </div>
          <h1 className="bo-title">Hoa Hồng Môi Giới</h1>
          <p className="bo-micro">
            Tổng hợp hoa hồng theo môi giới (maker) từ lệnh đã khớp — nguồn: API broker-orders/matches (PG)
          </p>
        </div>
      </div>

      {errorMsg && (
        <div className="bo-card" style={{ border: '1px solid #f6465d', color: '#f6465d' }}>
          ✕ Không tải được dữ liệu hoa hồng: {errorMsg}
        </div>
      )}

      <div className="bo-grid4">
        <div className="bo-card bo-stack-xs">
          <div className="bo-sub-sm">Tổng Hoa Hồng Kỳ Này</div>
          <div className="bo-h4 tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            {fmtMoney(totalCommission)} VND
          </div>
        </div>
        <div className="bo-card bo-stack-xs">
          <div className="bo-sub-sm">Tổng Lệnh Đã Khớp</div>
          <div className="bo-h4 tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            {totalOrders.toLocaleString('vi-VN')}
          </div>
        </div>
      </div>

      <div className="bo-table-wrap">
        <table className="bo-table">
          <thead>
            <tr className="bo-table">
              <th className="py-3 px-4">Mã MG</th>
              <th className="py-3 px-4">Tên Môi Giới</th>
              <th className="py-3 px-4 text-right">Lệnh Đã Khớp</th>
              <th className="py-3 px-4 text-right">Hoa Hồng (VND)</th>
              <th className="py-3 px-4 text-center">Kỳ</th>
            </tr>
          </thead>
          <tbody className="bo-tbody">
            {isLoading ? (
              <tr><td colSpan={5} className="py-3 px-4 muted">Đang tải dữ liệu hoa hồng...</td></tr>
            ) : commList.length === 0 ? (
              <tr><td colSpan={5} className="py-3 px-4 muted">{errorMsg ? 'Không có dữ liệu' : 'Chưa có lệnh khớp nào'}</td></tr>
            ) : commList.map((r) => (
              <tr key={r.broker_id} className="">
                <td className="primary">{r.broker_id}</td>
                <td className="py-3 px-4 font-semibold">{r.broker_id}</td>
                <td className="num primary">
                  {r.matched_orders.toLocaleString('vi-VN')}
                </td>
                <td className="num up tabular-nums">
                  {fmtMoney(r.commission)} VND
                </td>
                <td className="py-3 px-4 text-center muted">{r.period}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
