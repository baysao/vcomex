'use client';

import React, { useState } from 'react';

interface PositionCloseFormProps {
  onClosePosition: (data: any) => void;
  onReversePosition: (data: any) => void;
  position: {
    sub_account_no: string;
    contract_code: string;
    long_qty: number;
    short_qty: number;
  };
}

export default function PositionCloseForm({ onClosePosition, onReversePosition, position }: PositionCloseFormProps) {
  const [confirming, setConfirming] = useState<null | 'CLOSE' | 'REVERSE'>(null);

  const askConfirm = (action: 'CLOSE' | 'REVERSE') => {
    setConfirming(action);
  };

  const doConfirm = () => {
    if (!confirming) return;
    if (confirming === 'CLOSE') {
      onClosePosition(position);
    } else {
      onReversePosition(position);
    }
    setConfirming(null);
  };

  return (
    <div style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-lg, 8px)', padding: 20, color: '#ffffff',
      display: 'flex', flexDirection: 'column', gap: 16,
    }}>
      <h3 style={{
        fontSize: 14, fontWeight: 600, color: 'var(--text-body, #eaecef)',
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 8,
      }}>
        Xử Lý Vị Thế Khách Hàng (HDSD 2.5.3 & 2.5.4)
      </h3>

      <div style={{
        display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, fontSize: 12,
        fontFamily: 'var(--font-mono)', background: 'var(--canvas-dark, #0b0e11)',
        padding: 12, borderRadius: 'var(--radius-md, 6px)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
      }}>
        <div>
          <span style={{ color: 'var(--text-muted, #707a8a)' }}>Tiểu khoản:</span>{' '}
          <span style={{ color: 'var(--primary, #fcd535)', fontWeight: 700 }}>{position.sub_account_no}</span>
        </div>
        <div>
          <span style={{ color: 'var(--text-muted, #707a8a)' }}>Mã CK:</span>{' '}
          <span style={{ color: 'var(--primary, #fcd535)', fontWeight: 700 }}>{position.contract_code}</span>
        </div>
        <div>
          <span style={{ color: 'var(--text-muted, #707a8a)' }}>Vị thế Long:</span>{' '}
          <span style={{ color: 'var(--trading-up, #0ecb81)', fontWeight: 600 }}>{position.long_qty} lô</span>
        </div>
        <div>
          <span style={{ color: 'var(--text-muted, #707a8a)' }}>Vị thế Short:</span>{' '}
          <span style={{ color: 'var(--trading-down, #f6465d)', fontWeight: 600 }}>{position.short_qty} lô</span>
        </div>
      </div>

      <div style={{ display: 'flex', gap: 12, paddingTop: 8 }}>
        <button
          onClick={() => askConfirm('CLOSE')}
          style={{
            flex: 1, background: '#b45309', color: '#ffffff',
            padding: '8px 16px', borderRadius: 'var(--radius-md, 6px)',
            fontSize: 12, fontWeight: 500, cursor: 'pointer',
          }}
        >
          Tất Toán Vị Thế (Close)
        </button>

        <button
          onClick={() => askConfirm('REVERSE')}
          style={{
            flex: 1, background: '#7c3aad', color: '#ffffff',
            padding: '8px 16px', borderRadius: 'var(--radius-md, 6px)',
            fontSize: 12, fontWeight: 500, cursor: 'pointer',
          }}
        >
          Đảo Chiều Vị Thế (Reverse)
        </button>
      </div>

      {confirming && (
        <div className="modal-overlay" onClick={() => setConfirming(null)}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <h3 className="bo-title">
              Xác nhận {confirming === 'CLOSE' ? 'Tất Toán Vị Thế' : 'Đảo Chiều Vị Thế'}
            </h3>
            <div className="bo-stack-2xs">
              <div className="bo-micro">
                Tiểu khoản: <strong className="bo-strong">{position.sub_account_no}</strong>
              </div>
              <div className="bo-micro">
                Mã HĐ: <strong className="bo-strong">{position.contract_code}</strong>
              </div>
              <div className="bo-micro">
                Vị thế: <strong className="bo-strong tabular-nums">
                  Long {position.long_qty} lô / Short {position.short_qty} lô
                </strong>
              </div>
              <div className="bo-micro">
                {confirming === 'CLOSE'
                  ? 'Tất toán sẽ đóng toàn bộ vị thế mở của tiểu khoản.'
                  : 'Đảo chiều sẽ đóng vị thế hiện tại và mở vị thế ngược lại.'}
              </div>
            </div>
            <div className="bo-row">
              <button onClick={() => setConfirming(null)} className="bo-btn is-sm is-ghost">Hủy</button>
              <button
                onClick={doConfirm}
                className={confirming === 'CLOSE' ? 'bo-btn is-sm is-ok' : 'bo-btn is-sm is-info'}
              >
                Xác nhận
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
