'use client';

import React, { useState } from 'react';
import { ViolationItem } from './RiskViolationTable';

interface ForceCloseModalProps {
  isOpen: boolean;
  violation: ViolationItem | null;
  onClose: () => void;
  onConfirm: (violationId: string, reason: string) => Promise<void>;
}

export const ForceCloseModal: React.FC<ForceCloseModalProps> = ({
  isOpen,
  violation,
  onClose,
  onConfirm,
}) => {
  const [reason, setReason] = useState('Ép đóng vị thế tự động do vi phạm ngưỡng Force Close (AF < 70%)');
  const [submitting, setSubmitting] = useState(false);

  if (!isOpen || !violation) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      setSubmitting(true);
      await onConfirm(violation.id, reason);
      onClose();
    } catch (err) {
      console.error(err);
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-sm p-4">
      <div className="w-full max-w-lg rounded-xl border border-red-500/40 bg-gray-900 p-6 shadow-2xl">
        <div className="flex items-center space-x-3 text-red-400 mb-4 border-b border-gray-800 pb-3">
          <svg className="w-7 h-7 flex-shrink-0 animate-bounce" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
          </svg>
          <div>
            <h3 className="text-lg font-bold text-white">Xác nhận Ép Đóng Vị Thế (Force Close)</h3>
            <p className="text-xs text-red-400">Yêu cầu quyền Quản lý rủi ro / Admin (SoD Enforcement)</p>
          </div>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="grid grid-cols-2 gap-3 text-sm bg-gray-800/60 p-3 rounded-lg border border-gray-700">
            <div>
              <span className="text-xs text-gray-400 block">Tài khoản vi phạm</span>
              <span className="font-bold text-white font-mono">{violation.sub_account_id}</span>
            </div>
            <div>
              <span className="text-xs text-gray-400 block">Khách hàng</span>
              <span className="font-semibold text-gray-200">{violation.customer_name}</span>
            </div>
            <div>
              <span className="text-xs text-gray-400 block">Tỷ lệ AF hiện tại</span>
              <span className="font-bold text-red-400 font-mono tabular-nums text-base">
                {violation.af_ratio_at_violation.toFixed(2)}%
              </span>
            </div>
            <div>
              <span className="text-xs text-gray-400 block">Loại vi phạm</span>
              <span className="font-semibold text-amber-300">{violation.violation_type}</span>
            </div>
          </div>

          <div>
            <label className="block text-xs text-gray-400 mb-1">Lý do xử lý cưỡng chế</label>
            <textarea
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              required
              rows={3}
              className="w-full bg-gray-800 border border-gray-700 rounded-lg p-2.5 text-sm text-gray-200 focus:outline-none focus:border-red-500"
            />
          </div>

          <div className="p-3 bg-red-950/40 border border-red-800/40 rounded-lg text-xs text-red-300">
            <strong>Cảnh báo:</strong> Thao tác này sẽ đẩy lệnh MKT đối ứng lên MXV để thanh lý toàn bộ vị thế mở của tài khoản này ngay lập tức.
          </div>

          <div className="flex justify-end space-x-3 pt-2">
            <button
              type="button"
              onClick={onClose}
              disabled={submitting}
              className="px-4 py-2 bg-gray-800 hover:bg-gray-700 text-gray-300 rounded-lg text-sm font-medium transition-colors"
            >
              Hủy bỏ
            </button>
            <button
              type="submit"
              disabled={submitting}
              className="px-5 py-2 bg-red-600 hover:bg-red-500 text-white rounded-lg text-sm font-bold transition-colors shadow-lg shadow-red-600/30 flex items-center space-x-2"
            >
              {submitting ? 'Đang thực thi...' : 'Xác nhận Ép Đóng'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
