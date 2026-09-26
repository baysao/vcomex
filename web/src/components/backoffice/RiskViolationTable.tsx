'use client';

import React from 'react';

export interface ViolationItem {
  id: string;
  sub_account_id: string;
  customer_name: string;
  violation_type: 'MXV_CALL_MARGIN' | 'TVKD_CALL_MARGIN' | 'MXV_FORCE_CLOSE' | 'TVKD_FORCE_CLOSE';
  af_ratio_at_violation: number;
  status: 'PENDING' | 'ACTION_TAKEN' | 'RESOLVED';
  action_taken?: string;
  action_by?: string;
  action_at?: string;
  detected_at: string;
}

interface RiskViolationTableProps {
  violations: ViolationItem[];
  onCancelOrders?: (violation: ViolationItem) => void;
  onForceClose?: (violation: ViolationItem) => void;
}

export const RiskViolationTable: React.FC<RiskViolationTableProps> = ({
  violations,
  onCancelOrders,
  onForceClose,
}) => {
  const getViolationBadge = (type: string) => {
    switch (type) {
      case 'MXV_CALL_MARGIN':
        return <span className="px-2.5 py-0.5 rounded text-xs font-semibold bg-amber-900/40 text-amber-300 border border-amber-500/30">MXV Call Margin</span>;
      case 'TVKD_CALL_MARGIN':
        return <span className="px-2.5 py-0.5 rounded text-xs font-semibold bg-orange-900/40 text-orange-300 border border-orange-500/30">TVKD Call Margin</span>;
      case 'MXV_FORCE_CLOSE':
        return <span className="px-2.5 py-0.5 rounded text-xs font-semibold bg-red-900/50 text-red-400 border border-red-500/40 animate-pulse">MXV Force Close</span>;
      case 'TVKD_FORCE_CLOSE':
        return <span className="px-2.5 py-0.5 rounded text-xs font-semibold bg-rose-900/50 text-rose-400 border border-rose-500/40 animate-pulse">TVKD Force Close</span>;
      default:
        return <span className="px-2.5 py-0.5 rounded text-xs font-semibold bg-gray-800 text-gray-300">{type}</span>;
    }
  };

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'PENDING':
        return <span className="px-2 py-0.5 rounded text-xs font-medium bg-yellow-900/30 text-yellow-400 border border-yellow-500/20">Chờ xử lý</span>;
      case 'ACTION_TAKEN':
        return <span className="px-2 py-0.5 rounded text-xs font-medium bg-emerald-900/30 text-emerald-400 border border-emerald-500/20">Đã xử lý</span>;
      case 'RESOLVED':
        return <span className="px-2 py-0.5 rounded text-xs font-medium bg-blue-900/30 text-blue-400 border border-blue-500/20">Đã giải quyết</span>;
      default:
        return <span className="px-2 py-0.5 rounded text-xs font-medium bg-gray-800 text-gray-300">{status}</span>;
    }
  };

  return (
    <div className="overflow-x-auto rounded-lg border border-gray-800 bg-gray-900/50">
      <table className="w-full text-left text-sm text-gray-300">
        <thead className="bg-gray-800/80 text-xs uppercase text-gray-400 border-b border-gray-700">
          <tr>
            <th className="px-4 py-3">Mã vi phạm</th>
            <th className="px-4 py-3">Tài khoản / Khách hàng</th>
            <th className="px-4 py-3">Loại vi phạm</th>
            <th className="px-4 py-3 text-right">Tỷ lệ AF</th>
            <th className="px-4 py-3 text-center">Trạng thái</th>
            <th className="px-4 py-3">Thời gian phát hiện</th>
            <th className="px-4 py-3 text-right">Thao tác</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-gray-800">
          {violations.length === 0 ? (
            <tr>
              <td colSpan={7} className="px-4 py-8 text-center text-gray-500">
                Không có dữ liệu vi phạm ký quỹ.
              </td>
            </tr>
          ) : (
            violations.map((v) => (
              <tr key={v.id} className="hover:bg-gray-800/40 transition-colors">
                <td className="px-4 py-3 font-mono text-xs text-gray-400">{v.id}</td>
                <td className="px-4 py-3">
                  <div className="font-semibold text-white">{v.sub_account_id}</div>
                  <div className="text-xs text-gray-400">{v.customer_name}</div>
                </td>
                <td className="px-4 py-3">{getViolationBadge(v.violation_type)}</td>
                <td className="px-4 py-3 text-right font-mono font-bold tabular-nums text-red-400">
                  {v.af_ratio_at_violation.toFixed(2)}%
                </td>
                <td className="px-4 py-3 text-center">{getStatusBadge(v.status)}</td>
                <td className="px-4 py-3 text-xs text-gray-400 font-mono">
                  {new Date(v.detected_at).toLocaleString('vi-VN')}
                </td>
                <td className="px-4 py-3 text-right space-x-2">
                  {v.status === 'PENDING' && (
                    <>
                      {(v.violation_type === 'MXV_CALL_MARGIN' || v.violation_type === 'TVKD_CALL_MARGIN') && onCancelOrders && (
                        <button
                          onClick={() => onCancelOrders(v)}
                          className="px-3 py-1 bg-amber-600 hover:bg-amber-500 text-white rounded text-xs font-medium transition-colors"
                        >
                          Hủy lệnh chờ
                        </button>
                      )}
                      {(v.violation_type === 'MXV_FORCE_CLOSE' || v.violation_type === 'TVKD_FORCE_CLOSE') && onForceClose && (
                        <button
                          onClick={() => onForceClose(v)}
                          className="px-3 py-1 bg-red-600 hover:bg-red-500 text-white rounded text-xs font-medium transition-colors animate-pulse"
                        >
                          Ép đóng vị thế
                        </button>
                      )}
                    </>
                  )}
                  {v.status === 'ACTION_TAKEN' && (
                    <span className="text-xs text-emerald-400 font-medium">Đã thực thi</span>
                  )}
                </td>
              </tr>
            ))
          )}
        </tbody>
      </table>
    </div>
  );
};
