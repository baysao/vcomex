'use client';

import React from 'react';
import { OrderBookData } from '@/types/trading';

interface OrderBookDOMProps {
  orderBook: OrderBookData;
  onSelectPrice: (price: number) => void;
}

export const OrderBookDOM: React.FC<OrderBookDOMProps> = ({ orderBook, onSelectPrice }) => {
  const { bids, asks, spread } = orderBook;

  return (
    <div className="panel-card" style={{ height: '50%', borderBottom: '1px solid var(--hairline-on-dark)' }}>
      {/* Panel Header */}
      <div className="panel-header">
        <span>SỔ LỆNH ĐỘ SÂU (DOM L2)</span>
        <span style={{ fontSize: '11px', color: 'var(--text-muted)' }}>
          Spread: <strong style={{ color: 'var(--text-body)' }} className="tabular-nums">{spread.toFixed(2)}</strong>
        </span>
      </div>

      {/* Table Header */}
      <div
        style={{
          display: 'grid',
          gridTemplateColumns: '1fr 1fr 1fr',
          padding: '4px 10px',
          fontSize: '11px',
          color: 'var(--text-muted)',
          borderBottom: '1px solid var(--hairline-on-dark)',
          backgroundColor: 'var(--surface-card-dark)',
        }}
      >
        <div>Giá (USD)</div>
        <div style={{ textAlign: 'right' }}>Khối lượng</div>
        <div style={{ textAlign: 'right' }}>Tổng tích lũy</div>
      </div>

      {/* Asks (Bán - Red) - Reversed order so highest is on top */}
      <div style={{ flex: 1, display: 'flex', flexDirection: 'column-reverse', overflowY: 'hidden' }}>
        {asks.slice(0, 6).map((level) => (
          <div
            key={`ask-${level.price}`}
            onClick={() => onSelectPrice(level.price)}
            style={{
              position: 'relative',
              display: 'grid',
              gridTemplateColumns: '1fr 1fr 1fr',
              padding: '3px 10px',
              fontSize: '11.5px',
              cursor: 'pointer',
              userSelect: 'none',
            }}
          >
            {/* Depth bar indicator */}
            <div
              style={{
                position: 'absolute',
                top: 0,
                right: 0,
                bottom: 0,
                width: `${Math.min(100, level.percentage)}%`,
                backgroundColor: 'rgba(246, 70, 93, 0.15)',
                pointerEvents: 'none',
              }}
            />
            <div style={{ color: 'var(--trading-down)', fontWeight: 600, zIndex: 1 }} className="tabular-nums">
              {level.price.toFixed(2)}
            </div>
            <div style={{ textAlign: 'right', color: 'var(--text-body)', zIndex: 1 }} className="tabular-nums">
              {level.quantity}
            </div>
            <div style={{ textAlign: 'right', color: 'var(--text-muted)', zIndex: 1 }} className="tabular-nums">
              {level.accumulatedQuantity}
            </div>
          </div>
        ))}
      </div>

      {/* Mid Market Spread Bar */}
      <div
        style={{
          padding: '5px 10px',
          borderTop: '1px solid var(--hairline-on-dark)',
          borderBottom: '1px solid var(--hairline-on-dark)',
          backgroundColor: 'var(--surface-elevated-dark)',
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          fontSize: '11px',
        }}
      >
        <span style={{ color: 'var(--text-muted)' }}>Giá Khớp Gần Nhất:</span>
        <span
          style={{
            fontSize: '13px',
            fontWeight: 700,
            color: bids[0] ? 'var(--trading-up)' : 'var(--text-on-dark)',
          }}
          className="tabular-nums"
        >
          {bids[0] ? bids[0].price.toFixed(2) : '---'}
        </span>
      </div>

      {/* Bids (Mua - Green) */}
      <div style={{ flex: 1, overflowY: 'hidden' }}>
        {bids.slice(0, 6).map((level) => (
          <div
            key={`bid-${level.price}`}
            onClick={() => onSelectPrice(level.price)}
            style={{
              position: 'relative',
              display: 'grid',
              gridTemplateColumns: '1fr 1fr 1fr',
              padding: '3px 10px',
              fontSize: '11.5px',
              cursor: 'pointer',
              userSelect: 'none',
            }}
          >
            {/* Depth bar indicator */}
            <div
              style={{
                position: 'absolute',
                top: 0,
                right: 0,
                bottom: 0,
                width: `${Math.min(100, level.percentage)}%`,
                backgroundColor: 'rgba(14, 203, 129, 0.15)',
                pointerEvents: 'none',
              }}
            />
            <div style={{ color: 'var(--trading-up)', fontWeight: 600, zIndex: 1 }} className="tabular-nums">
              {level.price.toFixed(2)}
            </div>
            <div style={{ textAlign: 'right', color: 'var(--text-body)', zIndex: 1 }} className="tabular-nums">
              {level.quantity}
            </div>
            <div style={{ textAlign: 'right', color: 'var(--text-muted)', zIndex: 1 }} className="tabular-nums">
              {level.accumulatedQuantity}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
