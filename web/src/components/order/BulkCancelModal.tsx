'use client';

import React, { useState } from 'react';
import { Order } from '@/types/trading';
import { Trash2, X } from 'lucide-react';

interface BulkCancelModalProps {
  orders: Order[];
  onClose: () => void;
  onConfirm: (filter: 'ALL' | 'BUY' | 'SELL') => void;
}

export default function BulkCancelModal({
  orders,
  onClose,
  onConfirm,
}: BulkCancelModalProps) {
  const [filterOption, setFilterOption] = useState<'ALL' | 'BUY' | 'SELL'>('ALL');

  const workingOrders = orders.filter((o) => o.status === 'NEW' || o.status === 'PARTIALLY_FILLED');
  const buyCount = workingOrders.filter((o) => o.side === 'BUY').length;
  const sellCount = workingOrders.filter((o) => o.side === 'SELL').length;

  const targetCount =
    filterOption === 'ALL'
      ? workingOrders.length
      : filterOption === 'BUY'
      ? buyCount
      : sellCount;

  const handleExecute = () => {
    onConfirm(filterOption);
    onClose();
  };

  const optionCard = (active: boolean, activeBorder: string, activeBg: string): React.CSSProperties => ({
    padding: 12, borderRadius: 'var(--radius-md, 6px)',
    display: 'flex', alignItems: 'center', justifyContent: 'space-between',
    cursor: 'pointer',
    border: active ? `1px solid ${activeBorder}` : '1px solid var(--hairline-on-dark, #2b3139)',
    background: active ? activeBg : 'var(--canvas-dark, #0b0e11)',
  });

  return (
    <div className="modal-overlay">
      <div className="modal-card" style={{ color: 'var(--text-on-dark, #ffffff)' }}>
        <div style={{
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
          paddingBottom: 12, marginBottom: 16,
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, color: 'var(--trading-down, #f6465d)' }}>
            <Trash2 style={{ width: 20, height: 20 }} />
            <h3 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Hủy Lệnh Hàng Loạt (Bulk Order Cancel)</h3>
          </div>
          <button onClick={onClose} style={{ background: 'transparent', border: 'none', color: 'var(--text-muted, #707a8a)', cursor: 'pointer' }} aria-label="Đóng">
            <X style={{ width: 16, height: 16 }} />
          </button>
        </div>

        <p style={{ fontSize: 12, color: 'var(--text-muted-strong, #929aa5)', marginBottom: 16 }}>
          Vui lòng chọn điều kiện hủy tất cả các lệnh đang chờ khớp (Working Orders). Thao tác không thể hoàn tác.
        </p>

        <div style={{ display: 'flex', flexDirection: 'column', gap: 8, marginBottom: 20, fontSize: 12 }}>
          <div
            onClick={() => setFilterOption('ALL')}
            style={optionCard(filterOption === 'ALL', 'var(--primary, #fcd535)', 'rgba(252,213,53,0.08)')}
          >
            <div>
              <div style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Hủy Tất Cả Lệnh Chờ (ALL)</div>
              <div style={{ fontSize: 10, color: 'var(--text-muted, #707a8a)' }}>Bao gồm cả lệnh Mua và lệnh Bán</div>
            </div>
            <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--primary, #fcd535)', fontSize: 14 }}>{workingOrders.length} lệnh</span>
          </div>

          <div
            onClick={() => setFilterOption('BUY')}
            style={optionCard(filterOption === 'BUY', 'var(--trading-up, #0ecb81)', 'var(--trading-up-bg, rgba(14,203,129,0.12))')}
          >
            <div>
              <div style={{ fontWeight: 700, color: 'var(--trading-up, #0ecb81)' }}>Chỉ Hủy Tất Cả Lệnh MUA (BUY)</div>
              <div style={{ fontSize: 10, color: 'var(--text-muted, #707a8a)' }}>Giữ lại toàn bộ lệnh Bán</div>
            </div>
            <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--trading-up, #0ecb81)', fontSize: 14 }}>{buyCount} lệnh</span>
          </div>

          <div
            onClick={() => setFilterOption('SELL')}
            style={optionCard(filterOption === 'SELL', 'var(--trading-down, #f6465d)', 'var(--trading-down-bg, rgba(246,70,93,0.12))')}
          >
            <div>
              <div style={{ fontWeight: 700, color: 'var(--trading-down, #f6465d)' }}>Chỉ Hủy Tất Cả Lệnh BÁN (SELL)</div>
              <div style={{ fontSize: 10, color: 'var(--text-muted, #707a8a)' }}>Giữ lại toàn bộ lệnh Mua</div>
            </div>
            <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--trading-down, #f6465d)', fontSize: 14 }}>{sellCount} lệnh</span>
          </div>
        </div>

        <div style={{ display: 'flex', gap: 12 }}>
          <button
            type="button"
            onClick={onClose}
            style={{
              width: '33%', background: 'var(--surface-elevated-dark, #2b3139)',
              color: 'var(--text-on-dark, #ffffff)', fontWeight: 500,
              padding: '8px 0', borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
            }}
          >
            Đóng
          </button>
          <button
            type="button"
            disabled={targetCount === 0}
            onClick={handleExecute}
            style={{
              flex: 1, background: 'var(--trading-down, #f6465d)', color: '#ffffff',
              fontWeight: 700, padding: '8px 0',
              borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
              opacity: targetCount === 0 ? 0.5 : 1,
              cursor: targetCount === 0 ? 'not-allowed' : 'pointer',
            }}
          >
            Xác Nhận Hủy ({targetCount} Lệnh)
          </button>
        </div>
      </div>
    </div>
  );
}
