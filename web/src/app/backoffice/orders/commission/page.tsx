'use client';

import React, { useState } from 'react';
import Link from 'next/link';

interface BrokerCommission {
  broker_id: string;
  broker_name: string;
  matched_orders: number;
  commission_vnd: number;
  period: string;
}

const initialList: BrokerCommission[] = [
  {
    broker_id: 'MG001', broker_name: 'Nguyễn Văn Môi Giới',
    matched_orders: 128, commission_vnd: 38400000, period: '09/2026',
  },
  {
    broker_id: 'MG002', broker_name: 'Trần Thị Hoa Hồng',
    matched_orders: 86, commission_vnd: 25800000, period: '09/2026',
  },
];

export default function CommissionPage() {
  const [commList] = useState(initialList);
  const totalCommission = commList.reduce((s, r) => s + r.commission_vnd, 0);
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
            Tổng hợp hoa hồng theo môi giới từ lệnh đã khớp — số liệu demo, chờ spec/engine thật
          </p>
        </div>
      </div>

      <div className="bo-grid4">
        <div className="bo-card bo-stack-xs">
          <div className="bo-sub-sm">Tổng Hoa Hồng Kỳ Này</div>
          <div className="bo-h4 tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            {totalCommission.toLocaleString('vi-VN')} VND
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
            {commList.map((r) => (
              <tr key={r.broker_id} className="">
                <td className="primary">{r.broker_id}</td>
                <td className="py-3 px-4 font-semibold">{r.broker_name}</td>
                <td className="num primary">
                  {r.matched_orders.toLocaleString('vi-VN')}
                </td>
                <td className="num up">
                  {r.commission_vnd.toLocaleString('vi-VN')} VND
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
