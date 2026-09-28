'use client';

import React, { useState } from 'react';
import { Position } from '@/types/trading';
import { Target, X, TrendingUp, TrendingDown } from 'lucide-react';

interface PositionTPSLModalProps {
  position: Position;
  onClose: () => void;
  onConfirm: (positionId: string, tpPrice?: number, slPrice?: number) => void;
}

const USD_TO_VND = 25400;

const numInput: React.CSSProperties = {
  width: '100%', padding: '8px 12px', fontSize: 13,
  color: 'var(--text-on-dark, #ffffff)',
  background: 'var(--canvas-dark, #0b0e11)',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-md, 6px)',
  fontFamily: 'var(--font-mono)', fontWeight: 700,
};

export default function PositionTPSLModal({
  position,
  onClose,
  onConfirm,
}: PositionTPSLModalProps) {
  const [tpPrice, setTpPrice] = useState<string>(
    position.takeProfitPrice ? String(position.takeProfitPrice) : ''
  );
  const [slPrice, setSlPrice] = useState<string>(
    position.stopLossPrice ? String(position.stopLossPrice) : ''
  );

  const tpNum = parseFloat(tpPrice) || 0;
  const slNum = parseFloat(slPrice) || 0;

  // Expected TP PnL
  let expectedTPUSD = 0;
  if (tpNum > 0) {
    const diff = position.side === 'LONG' ? tpNum - position.avgCostPrice : position.avgCostPrice - tpNum;
    expectedTPUSD = +(diff * position.multiplier * position.quantity).toFixed(2);
  }

  // Expected SL PnL
  let expectedSLUSD = 0;
  if (slNum > 0) {
    const diff = position.side === 'LONG' ? slNum - position.avgCostPrice : position.avgCostPrice - slNum;
    expectedSLUSD = +(diff * position.multiplier * position.quantity).toFixed(2);
  }

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onConfirm(position.positionId, tpNum || undefined, slNum || undefined);
    onClose();
  };

  const isLong = position.side === 'LONG';

  return (
    <div className="modal-overlay">
      <div className="modal-card" style={{ color: 'var(--text-on-dark, #ffffff)' }}>
        <div style={{
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
          paddingBottom: 12, marginBottom: 16,
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, color: 'var(--primary, #fcd535)' }}>
            <Target style={{ width: 20, height: 20 }} />
            <h3 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Gắn Lệnh Chốt Lời (TP) &amp; Cắt Lỗ (SL)</h3>
          </div>
          <button onClick={onClose} style={{ background: 'transparent', border: 'none', color: 'var(--text-muted, #707a8a)', cursor: 'pointer' }} aria-label="Đóng">
            <X style={{ width: 16, height: 16 }} />
          </button>
        </div>

        {/* Position Summary */}
        <div style={{
          padding: 12, background: 'var(--canvas-dark, #0b0e11)',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
          borderRadius: 'var(--radius-md, 6px)', marginBottom: 16, fontSize: 12,
          display: 'flex', flexDirection: 'column', gap: 4,
        }}>
          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
            <span style={{ color: 'var(--text-muted-strong, #929aa5)' }}>Hợp Đồng / Hướng:</span>
            <span style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>
              {position.symbol} (
              <span style={{ color: isLong ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)' }}>
                {position.side} {position.quantity} lot
              </span>
              )
            </span>
          </div>
          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
            <span style={{ color: 'var(--text-muted-strong, #929aa5)' }}>Giá Vốn Trung Bình:</span>
            <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{position.avgCostPrice}</span>
          </div>
          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
            <span style={{ color: 'var(--text-muted-strong, #929aa5)' }}>Giá Thị Trường Hiện Tại:</span>
            <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--primary, #fcd535)' }}>{position.marketPrice}</span>
          </div>
        </div>

        <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 16, fontSize: 12 }}>
          {/* Take Profit (TP) */}
          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 4 }}>
              <label style={{ color: 'var(--trading-up, #0ecb81)', fontWeight: 700, display: 'flex', alignItems: 'center' }}>
                <TrendingUp style={{ width: 16, height: 16, marginRight: 4 }} /> Giá Chốt Lời (Take Profit - TP)
              </label>
              {expectedTPUSD !== 0 && (
                <span className="tabular-nums" style={{ color: 'var(--trading-up, #0ecb81)', fontFamily: 'var(--font-mono)', fontWeight: 700 }}>
                  +${expectedTPUSD.toLocaleString('vi-VN')} (+{Math.round(expectedTPUSD * USD_TO_VND).toLocaleString('vi-VN')} VND)
                </span>
              )}
            </div>
            <input
              type="number"
              step="any"
              value={tpPrice}
              onChange={(e) => setTpPrice(e.target.value)}
              placeholder="Nhập giá chốt lời mong muốn"
              className="tabular-nums"
              style={numInput}
            />
          </div>

          {/* Stop Loss (SL) */}
          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 4 }}>
              <label style={{ color: 'var(--trading-down, #f6465d)', fontWeight: 700, display: 'flex', alignItems: 'center' }}>
                <TrendingDown style={{ width: 16, height: 16, marginRight: 4 }} /> Giá Cắt Lỗ (Stop Loss - SL)
              </label>
              {expectedSLUSD !== 0 && (
                <span className="tabular-nums" style={{ color: 'var(--trading-down, #f6465d)', fontFamily: 'var(--font-mono)', fontWeight: 700 }}>
                  ${expectedSLUSD.toLocaleString('vi-VN')} ({Math.round(expectedSLUSD * USD_TO_VND).toLocaleString('vi-VN')} VND)
                </span>
              )}
            </div>
            <input
              type="number"
              step="any"
              value={slPrice}
              onChange={(e) => setSlPrice(e.target.value)}
              placeholder="Nhập giá cắt lỗ kích hoạt"
              className="tabular-nums"
              style={numInput}
            />
          </div>

          <div style={{ display: 'flex', gap: 12, paddingTop: 8 }}>
            <button
              type="button"
              onClick={onClose}
              style={{
                width: '33%', background: 'var(--surface-elevated-dark, #2b3139)',
                color: 'var(--text-on-dark, #ffffff)', fontWeight: 500,
                padding: '8px 0', borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
              }}
            >
              Bỏ qua
            </button>
            <button
              type="submit"
              style={{
                flex: 1, background: 'var(--primary, #fcd535)',
                color: 'var(--on-primary, #181a20)', fontWeight: 700,
                padding: '8px 0', borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
              }}
            >
              Lưu Cài Đặt TP/SL
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
