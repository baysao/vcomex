'use client';

import React, { useState } from 'react';
import { Contract } from '@/types/trading';

interface MarketTickerBarProps {
  contract: Contract;
  onOpenContractDetail?: () => void;
}

export const MarketTickerBar: React.FC<MarketTickerBarProps> = ({
  contract,
  onOpenContractDetail,
}) => {
  const [isFavorite, setIsFavorite] = useState(true);

  const isUp = contract.change >= 0;
  const priceColor = isUp ? 'var(--trading-up)' : 'var(--trading-down)';
  const changeSign = isUp ? '+' : '';

  // Ước tính giá trị quy đổi VND (26,000 VND / USD hoặc VND trực tiếp)
  const exchangeRate = contract.currency === 'USD' ? 26000 : 1;
  const convertedPrice = contract.currency === 'USD'
    ? `$${contract.lastPrice.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
    : `₫${contract.lastPrice.toLocaleString('vi-VN')}`;

  const volumeTotalVND = contract.volume * contract.lastPrice * (contract.multiplier || 1) * exchangeRate;

  return (
    <div
      style={{
        display: 'flex',
        alignItems: 'center',
        height: '52px',
        backgroundColor: '#181a20',
        borderBottom: '1px solid var(--hairline-on-dark)',
        padding: '0 16px',
        gap: '24px',
        overflowX: 'auto',
        whiteSpace: 'nowrap',
        width: '100%',
        zIndex: 10,
        boxSizing: 'border-box',
      }}
      className="custom-scrollbar"
    >
      {/* 1. Star Favorite + Icon + Symbol */}
      <div style={{ display: 'flex', alignItems: 'center', gap: '10px', flexShrink: 0 }}>
        {/* Star */}
        <button
          onClick={() => setIsFavorite((prev) => !prev)}
          style={{
            background: 'none',
            border: 'none',
            cursor: 'pointer',
            padding: '2px',
            color: isFavorite ? '#F0B90B' : '#707a8a',
            fontSize: '15px',
            lineHeight: 1,
            transition: 'color 0.15s ease',
          }}
          title={isFavorite ? 'Bỏ yêu thích' : 'Thêm vào yêu thích'}
        >
          {isFavorite ? '★' : '☆'}
        </button>

        {/* Commodity / Coin Icon badge */}
        <div
          style={{
            width: '24px',
            height: '24px',
            borderRadius: '50%',
            backgroundColor: '#F0B90B',
            color: '#181a20',
            fontWeight: 800,
            fontSize: '12px',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            flexShrink: 0,
          }}
        >
          {contract.symbol.slice(0, 2)}
        </div>

        {/* Symbol name & sub-label link */}
        <div style={{ display: 'flex', flexDirection: 'column' }}>
          <div style={{ fontSize: '15px', fontWeight: 700, color: '#eaecef', lineHeight: 1.2 }}>
            {contract.symbol}
          </div>
          <button
            onClick={onOpenContractDetail}
            style={{
              background: 'none',
              border: 'none',
              padding: 0,
              fontSize: '11px',
              color: '#F0B90B',
              cursor: 'pointer',
              textAlign: 'left',
              textDecoration: 'none',
              lineHeight: 1.2,
            }}
            title="Xem chi tiết hợp đồng"
          >
            {contract.name} ↗
          </button>
        </div>
      </div>

      {/* 2. Last Price & Converted Currency */}
      <div style={{ display: 'flex', flexDirection: 'column', flexShrink: 0 }}>
        <div
          style={{
            fontSize: '18px',
            fontWeight: 700,
            color: priceColor,
            lineHeight: 1.2,
          }}
          className="tabular-nums"
        >
          {contract.lastPrice.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 4 })}
        </div>
        <div style={{ fontSize: '11px', color: '#848e9c', lineHeight: 1.2 }} className="tabular-nums">
          {convertedPrice}
        </div>
      </div>

      <div style={{ width: '1px', height: '24px', backgroundColor: '#2b3139', flexShrink: 0 }} />

      {/* 3. Biến động trong 24 giờ */}
      <div style={{ display: 'flex', flexDirection: 'column', flexShrink: 0, gap: '2px' }}>
        <div style={{ fontSize: '11px', color: '#848e9c', lineHeight: 1 }}>Biến động trong 24 giờ</div>
        <div style={{ fontSize: '12px', fontWeight: 600, color: priceColor, lineHeight: 1.2 }} className="tabular-nums">
          {changeSign}{contract.change.toFixed(2)} {changeSign}{contract.changePercent.toFixed(2)}%
        </div>
      </div>

      {/* 4. Giá cao nhất 24h */}
      <div style={{ display: 'flex', flexDirection: 'column', flexShrink: 0, gap: '2px' }}>
        <div style={{ fontSize: '11px', color: '#848e9c', lineHeight: 1 }}>Giá cao nhất 24h</div>
        <div style={{ fontSize: '12px', fontWeight: 600, color: '#eaecef', lineHeight: 1.2 }} className="tabular-nums">
          {contract.high.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
        </div>
      </div>

      {/* 5. Giá thấp nhất 24h */}
      <div style={{ display: 'flex', flexDirection: 'column', flexShrink: 0, gap: '2px' }}>
        <div style={{ fontSize: '11px', color: '#848e9c', lineHeight: 1 }}>Giá thấp nhất 24h</div>
        <div style={{ fontSize: '12px', fontWeight: 600, color: '#eaecef', lineHeight: 1.2 }} className="tabular-nums">
          {contract.low.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
        </div>
      </div>

      {/* 6. Khối lượng 24h ({symbol}) */}
      <div style={{ display: 'flex', flexDirection: 'column', flexShrink: 0, gap: '2px' }}>
        <div style={{ fontSize: '11px', color: '#848e9c', lineHeight: 1 }}>
          Khối lượng 24h({contract.symbol})
        </div>
        <div style={{ fontSize: '12px', fontWeight: 600, color: '#eaecef', lineHeight: 1.2 }} className="tabular-nums">
          {contract.volume.toLocaleString('vi-VN')}
        </div>
      </div>

      {/* 7. Khối lượng 24h ({currency/VND}) */}
      <div style={{ display: 'flex', flexDirection: 'column', flexShrink: 0, gap: '2px' }}>
        <div style={{ fontSize: '11px', color: '#848e9c', lineHeight: 1 }}>
          Khối lượng 24h(VND)
        </div>
        <div style={{ fontSize: '12px', fontWeight: 600, color: '#eaecef', lineHeight: 1.2 }} className="tabular-nums">
          {Math.round(volumeTotalVND).toLocaleString('vi-VN')}
        </div>
      </div>

      {/* 8. Mạng lưới / Sàn */}
      <div style={{ display: 'flex', flexDirection: 'column', flexShrink: 0, gap: '2px' }}>
        <div style={{ fontSize: '11px', color: '#848e9c', lineHeight: 1 }}>Mạng lưới</div>
        <div style={{ fontSize: '12px', fontWeight: 600, color: '#eaecef', lineHeight: 1.2, textDecoration: 'underline dotted' }}>
          {contract.exchange || 'COMEX'} (5)
        </div>
      </div>

      {/* 9. Thẻ token */}
      <div style={{ display: 'flex', flexDirection: 'column', flexShrink: 0, gap: '2px' }}>
        <div style={{ fontSize: '11px', color: '#848e9c', lineHeight: 1 }}>Thẻ token</div>
        <div style={{ fontSize: '12px', fontWeight: 500, color: '#F0B90B', lineHeight: 1.2 }}>
          <span>Thanh toán</span> <span style={{ color: '#474d57' }}>|</span> <span>Khối lượng</span> <span style={{ color: '#474d57' }}>|</span> <span>Phổ biến</span> <span style={{ color: '#474d57' }}>|</span> <span>Price Protection</span>
        </div>
      </div>
    </div>
  );
};
