'use client';

import React from 'react';
import { OrderBookData } from '@/types/trading';

interface OrderBookDOMProps {
  orderBook: OrderBookData;
  onSelectPrice: (price: number) => void;
}

export const OrderBookDOM: React.FC<OrderBookDOMProps> = ({ orderBook, onSelectPrice }) => {
  const { bids, asks, spread } = orderBook;
  // Mid thật khi book live 1-level; mock thì giữ hành vi cũ (best bid).
  const midLabel = orderBook.midPrice ?? (bids[0] ? bids[0].price : null);

  // Số chữ số hiển thị suy từ data (không prop mới): tick 0.001 mà toFixed(2)
  // cứng thì giá bị cắt — đúng bug vừa thấy ở generateOrderBook.
  const decimalsOf = (v: number): number => {
    const s = String(v);
    const dot = s.indexOf('.');
    return dot < 0 ? 0 : Math.min(6, s.length - dot - 1);
  };
  const priceDecimals = Math.max(
    2,
    ...bids.map((l) => decimalsOf(l.price)),
    ...asks.map((l) => decimalsOf(l.price)),
    decimalsOf(spread)
  );

  return (
    <div className="panel-card" style={{ height: '100%', display: 'flex', flexDirection: 'column', borderBottom: '1px solid var(--hairline-on-dark)' }}>
      {/* Panel Header */}
      <div className="panel-header">
        <span>SỔ LỆNH ĐỘ SÂU (DOM L2)</span>
        <span style={{ fontSize: '11px', color: 'var(--text-muted)' }}>
          Spread: <strong style={{ color: 'var(--text-body)' }} className="tabular-nums">{spread.toFixed(priceDecimals)}</strong>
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
      {/* 07-27: render hết mảng data (depth 10-20 mức/bên từ endpoint), không
          còn slice(0,6) cứng — overflow auto để giữ scroll khi sổ dài. */}
      <div style={{ flex: 1, display: 'flex', flexDirection: 'column-reverse', overflowY: 'auto' }}>
        {asks.map((level, i) => (
          <div
            // Key theo index, KHÔNG theo giá: giá làm tròn (toFixed) hoặc dư
            // float có thể trùng nhau giữa 2 mức (đã dính `ask-59.16` ×2 với
            // tick nhỏ) → React duplicate/omit rows. Thứ tự levels ổn định nên
            // index là identity đúng ở đây.
            key={`ask-${i}`}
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
              {level.price.toFixed(priceDecimals)}
            </div>
            <div style={{ textAlign: 'right', color: 'var(--text-body)', zIndex: 1 }} className="tabular-nums">
              {level.quantity > 0 ? level.quantity : '—'}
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
          {midLabel !== null ? midLabel.toFixed(priceDecimals) : '---'}
        </span>
      </div>

      {/* Bids (Mua - Green) — 07-27: render hết mảng + scroll như asks. */}
      <div style={{ flex: 1, overflowY: 'auto' }}>
        {bids.map((level, i) => (
          <div
            // Như asks ở trên: key theo index để miễn nhiễm giá trùng.
            key={`bid-${i}`}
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
              {level.price.toFixed(priceDecimals)}
            </div>
            <div style={{ textAlign: 'right', color: 'var(--text-body)', zIndex: 1 }} className="tabular-nums">
              {level.quantity > 0 ? level.quantity : '—'}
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
