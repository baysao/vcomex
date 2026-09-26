'use client';

import React from 'react';

interface OrderListProps {
  orders: any[];
  onApprove?: (orderId: string) => void;
  onReject?: (orderId: string) => void;
  onCancel?: (orderId: string) => void;
  currentUserId?: string;
}

export default function OrderList({ orders, onApprove, onReject, onCancel, currentUserId = '1002' }: OrderListProps) {
  return (
    <div className="bg-slate-900 border border-slate-800 rounded-lg overflow-hidden">
      <div className="overflow-x-auto">
        <table className="w-full text-left text-xs text-slate-300">
          <thead className="bg-slate-800/80 text-slate-400 font-semibold uppercase tracking-wider border-b border-slate-700/50">
            <tr>
              <th className="p-3">Mã Lệnh</th>
              <th className="p-3">Tiểu Khoản</th>
              <th className="p-3">Mã CK</th>
              <th className="p-3">Chiều</th>
              <th className="p-3">Loại</th>
              <th className="p-3 text-right">Khối Lượng</th>
              <th className="p-3 text-right">Giá Đặt</th>
              <th className="p-3 text-center">Trạng Thái</th>
              <th className="p-3">Maker</th>
              <th className="p-3 text-center">Thao Tác</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-800/60 font-mono">
            {orders.length === 0 ? (
              <tr>
                <td colSpan={10} className="p-8 text-center text-slate-500 italic">
                  Không có lệnh nào trong danh sách
                </td>
              </tr>
            ) : (
              orders.map((o) => {
                const isSelf = o.maker_id === currentUserId;
                return (
                  <tr key={o.order_id} className="hover:bg-slate-800/40 transition-colors">
                    <td className="p-3 font-medium text-white">{o.order_id}</td>
                    <td className="p-3">{o.sub_account_no}</td>
                    <td className="p-3 font-semibold text-amber-400">{o.contract_code}</td>
                    <td className="p-3">
                      <span
                        className={`px-2 py-0.5 rounded text-[10px] font-bold ${
                          o.side === 'BUY' ? 'bg-emerald-500/20 text-emerald-400 border border-emerald-500/30' : 'bg-rose-500/20 text-rose-400 border border-rose-500/30'
                        }`}
                      >
                        {o.side}
                      </span>
                    </td>
                    <td className="p-3 text-slate-400">{o.order_type}</td>
                    <td className="p-3 text-right tabular-nums font-semibold text-white">{o.quantity}</td>
                    <td className="p-3 text-right tabular-nums text-slate-200">
                      {o.order_type === 'MKT' ? 'MKT' : o.price?.toFixed(2)}
                    </td>
                    <td className="p-3 text-center">
                      <span
                        className={`px-2 py-0.5 rounded text-[10px] font-medium ${
                          o.status === 'PENDING'
                            ? 'bg-amber-500/20 text-amber-400 border border-amber-500/30'
                            : o.status === 'APPROVED' || o.status === 'SENT'
                            ? 'bg-blue-500/20 text-blue-400 border border-blue-500/30'
                            : o.status === 'FILLED'
                            ? 'bg-emerald-500/20 text-emerald-400 border border-emerald-500/30'
                            : 'bg-rose-500/20 text-rose-400 border border-rose-500/30'
                        }`}
                      >
                        {o.status}
                      </span>
                    </td>
                    <td className="p-3 text-slate-400">{o.maker_id}</td>
                    <td className="p-3 text-center space-x-2">
                      {o.status === 'PENDING' && onApprove && (
                        <button
                          disabled={isSelf}
                          onClick={() => onApprove(o.order_id)}
                          title={isSelf ? 'Không thể tự duyệt lệnh chính mình tạo (SoD)' : 'Duyệt Lệnh'}
                          className={`px-2 py-1 rounded text-[11px] font-medium transition-colors ${
                            isSelf
                              ? 'bg-slate-800 text-slate-600 cursor-not-allowed border border-slate-700'
                              : 'bg-emerald-600 hover:bg-emerald-500 text-white'
                          }`}
                        >
                          Duyệt
                        </button>
                      )}
                      {o.status === 'PENDING' && onReject && (
                        <button
                          disabled={isSelf}
                          onClick={() => onReject(o.order_id)}
                          title={isSelf ? 'Không thể tự từ chối lệnh chính mình tạo (SoD)' : 'Từ Chối'}
                          className={`px-2 py-1 rounded text-[11px] font-medium transition-colors ${
                            isSelf
                              ? 'bg-slate-800 text-slate-600 cursor-not-allowed border border-slate-700'
                              : 'bg-rose-600 hover:bg-rose-500 text-white'
                          }`}
                        >
                          Từ Chối
                        </button>
                      )}
                      {(o.status === 'SENT' || o.status === 'PARTIAL') && onCancel && (
                        <button
                          onClick={() => onCancel(o.order_id)}
                          className="px-2 py-1 rounded text-[11px] font-medium bg-amber-600 hover:bg-amber-500 text-white transition-colors"
                        >
                          Hủy Lệnh
                        </button>
                      )}
                    </td>
                  </tr>
                );
              })
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
