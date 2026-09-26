'use client';

import React, { useState } from 'react';

export default function OrderBookPage() {
  const [contractCode, setContractCode] = useState('ZCEU26');

  const bids = [
    { price: 650.0, qty: 15, orders: 3 },
    { price: 649.75, qty: 22, orders: 5 },
    { price: 649.5, qty: 40, orders: 8 },
    { price: 649.25, qty: 10, orders: 2 },
    { price: 649.0, qty: 65, orders: 12 },
  ];

  const asks = [
    { price: 650.25, qty: 18, orders: 4 },
    { price: 650.5, qty: 30, orders: 6 },
    { price: 650.75, qty: 25, orders: 4 },
    { price: 651.0, qty: 50, orders: 9 },
    { price: 651.25, qty: 80, orders: 14 },
  ];

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-bold text-white tracking-tight">Sổ Lệnh Thị Trường (Order Book - DOM L2)</h1>
          <p className="text-xs text-slate-400 mt-1">HDSD Section 2.5.6 - Xem độ sâu thị trường chi tiết cho hợp đồng</p>
        </div>
        <div>
          <input
            type="text"
            value={contractCode}
            onChange={(e) => setContractCode(e.target.value.toUpperCase())}
            className="bg-slate-900 border border-slate-800 rounded px-3 py-1.5 text-xs text-amber-400 font-mono font-bold focus:outline-none focus:border-amber-500"
          />
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        {/* Bids */}
        <div className="bg-slate-900 border border-slate-800 rounded-lg p-5">
          <h2 className="text-xs font-semibold text-emerald-400 uppercase tracking-wider mb-3 flex items-center justify-between">
            <span>Dư Mua (Bids)</span>
            <span className="text-[10px] text-slate-500">Tổng: 152 lô</span>
          </h2>
          <table className="w-full text-left text-xs text-slate-300">
            <thead className="bg-slate-800/60 text-slate-400 font-semibold border-b border-slate-700/50">
              <tr>
                <th className="p-2">Giá Mua</th>
                <th className="p-2 text-right">Khối Lượng</th>
                <th className="p-2 text-right">Số Lệnh</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/40 font-mono">
              {bids.map((b, idx) => (
                <tr key={idx} className="hover:bg-emerald-500/10 transition-colors">
                  <td className="p-2 font-bold text-emerald-400 tabular-nums">{b.price.toFixed(2)}</td>
                  <td className="p-2 text-right tabular-nums font-semibold text-white">{b.qty}</td>
                  <td className="p-2 text-right tabular-nums text-slate-400">{b.orders}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {/* Asks */}
        <div className="bg-slate-900 border border-slate-800 rounded-lg p-5">
          <h2 className="text-xs font-semibold text-rose-400 uppercase tracking-wider mb-3 flex items-center justify-between">
            <span>Dư Bán (Asks)</span>
            <span className="text-[10px] text-slate-500">Tổng: 203 lô</span>
          </h2>
          <table className="w-full text-left text-xs text-slate-300">
            <thead className="bg-slate-800/60 text-slate-400 font-semibold border-b border-slate-700/50">
              <tr>
                <th className="p-2">Giá Bán</th>
                <th className="p-2 text-right">Khối Lượng</th>
                <th className="p-2 text-right">Số Lệnh</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/40 font-mono">
              {asks.map((a, idx) => (
                <tr key={idx} className="hover:bg-rose-500/10 transition-colors">
                  <td className="p-2 font-bold text-rose-400 tabular-nums">{a.price.toFixed(2)}</td>
                  <td className="p-2 text-right tabular-nums font-semibold text-white">{a.qty}</td>
                  <td className="p-2 text-right tabular-nums text-slate-400">{a.orders}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
