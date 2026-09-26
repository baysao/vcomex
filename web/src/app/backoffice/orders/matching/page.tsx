'use client';

import React, { useState } from 'react';

export default function RealtimeMatchingPage() {
  const [isStreaming, setIsStreaming] = useState(true);

  const matches = [
    {
      match_id: 'M-990123',
      order_id: 'ORD-1002',
      sub_account_no: '045C000123-1',
      contract_code: 'ZLEK26',
      side: 'SELL',
      quantity: 2,
      price: 62.5,
      fee: 25000,
      matched_at: '2026-09-25 14:15:30',
    },
    {
      match_id: 'M-990122',
      order_id: 'ORD-1000',
      sub_account_no: '045C000456-1',
      contract_code: 'ZCEU26',
      side: 'BUY',
      quantity: 5,
      price: 650.0,
      fee: 62500,
      matched_at: '2026-09-25 14:12:05',
    },
  ];

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-bold text-white tracking-tight">Khớp Lệnh Real-time (Matching Stream)</h1>
          <p className="text-xs text-slate-400 mt-1">HDSD Section 2.5.5 - Theo dõi luồng khớp lệnh trực tiếp từ MXV Engine</p>
        </div>
        <div className="flex items-center space-x-3">
          <button
            onClick={() => setIsStreaming(!isStreaming)}
            className={`px-3 py-1.5 rounded text-xs font-medium border transition-colors ${
              isStreaming
                ? 'bg-emerald-500/20 text-emerald-400 border-emerald-500/30'
                : 'bg-slate-800 text-slate-400 border-slate-700'
            }`}
          >
            {isStreaming ? '● WebSocket Active' : '○ Stream Paused'}
          </button>
        </div>
      </div>

      <div className="bg-slate-900 border border-slate-800 rounded-lg overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs text-slate-300">
            <thead className="bg-slate-800/80 text-slate-400 font-semibold uppercase tracking-wider border-b border-slate-700/50">
              <tr>
                <th className="p-3">Mã Khớp (Match ID)</th>
                <th className="p-3">Thời Gian</th>
                <th className="p-3">Mã Lệnh</th>
                <th className="p-3">Tiểu Khoản</th>
                <th className="p-3">Mã CK</th>
                <th className="p-3">Chiều</th>
                <th className="p-3 text-right">Khối Lượng</th>
                <th className="p-3 text-right">Giá Khớp</th>
                <th className="p-3 text-right">Phí Khớp</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60 font-mono">
              {matches.map((m) => (
                <tr key={m.match_id} className="hover:bg-slate-800/40 transition-colors">
                  <td className="p-3 font-medium text-amber-400">{m.match_id}</td>
                  <td className="p-3 text-slate-400">{m.matched_at}</td>
                  <td className="p-3 text-slate-300">{m.order_id}</td>
                  <td className="p-3">{m.sub_account_no}</td>
                  <td className="p-3 font-semibold text-white">{m.contract_code}</td>
                  <td className="p-3">
                    <span
                      className={`px-2 py-0.5 rounded text-[10px] font-bold ${
                        m.side === 'BUY'
                          ? 'bg-emerald-500/20 text-emerald-400 border border-emerald-500/30'
                          : 'bg-rose-500/20 text-rose-400 border border-rose-500/30'
                      }`}
                    >
                      {m.side}
                    </span>
                  </td>
                  <td className="p-3 text-right tabular-nums font-semibold text-white">{m.quantity}</td>
                  <td className="p-3 text-right tabular-nums text-emerald-400">{m.price.toFixed(2)}</td>
                  <td className="p-3 text-right tabular-nums text-slate-400">{m.fee.toLocaleString()} VND</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
