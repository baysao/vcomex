'use client';

import React, { useState, useEffect } from 'react';
import { Contract, OrderSide, OrderType, AccountSummary } from '@/types/trading';
import { ShieldAlert, CheckCircle2 } from 'lucide-react';

interface OrderEntryProps {
  contract: Contract;
  account: AccountSummary;
  selectedPrice?: number;
  onSubmitOrder: (order: {
    symbol: string;
    side: OrderSide;
    orderType: OrderType;
    price: number;
    quantity: number;
  }) => void;
  activeSide: OrderSide;
  onChangeSide: (side: OrderSide) => void;
}

export const OrderEntry: React.FC<OrderEntryProps> = ({
  contract,
  account,
  selectedPrice,
  onSubmitOrder,
  activeSide,
  onChangeSide,
}) => {
  const [orderType, setOrderType] = useState<OrderType>('LO');
  const [price, setPrice] = useState<number>(contract.lastPrice);
  const [quantity, setQuantity] = useState<number>(1);
  const [showConfirmModal, setShowConfirmModal] = useState<boolean>(false);
  const [fatFingerWarning, setFatFingerWarning] = useState<string | null>(null);

  // Sync selected price from DOM or contract change
  useEffect(() => {
    if (selectedPrice && selectedPrice > 0) {
      setPrice(selectedPrice);
    } else {
      setPrice(contract.lastPrice);
    }
  }, [selectedPrice, contract.symbol, contract.lastPrice]);

  // Initial Margin Calculation (VND)
  const imRequiredPerLot = contract.initialMarginVND;
  const totalIMRequired = imRequiredPerLot * quantity;
  const remainingUsableMargin = account.usableMarginVND - totalIMRequired;
  const isMarginExceeded = totalIMRequired > account.usableMarginVND;

  // Max lots trader can open
  const maxPossibleLots = Math.max(1, Math.floor(account.usableMarginVND / imRequiredPerLot));

  const handleQuickQty = (lots: number) => {
    setQuantity((prev) => Math.min(maxPossibleLots, Math.max(1, prev + lots)));
  };

  const handleSliderChange = (pct: number) => {
    const calculatedLots = Math.max(1, Math.floor((maxPossibleLots * pct) / 100));
    setQuantity(calculatedLots);
  };

  const handlePreSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (isMarginExceeded) {
      alert('Ký quỹ khả dụng không đủ để mở lệnh này!');
      return;
    }

    // Fat finger check: price deviates > 5% from last price
    const deviation = Math.abs(price - contract.lastPrice) / contract.lastPrice;
    if (orderType === 'LO' && deviation > 0.05) {
      setFatFingerWarning(`Cảnh báo lệch giá: Giá đặt (${price.toFixed(2)}) lệch hơn ${(deviation * 100).toFixed(1)}% so với giá thị trường (${contract.lastPrice.toFixed(2)})!`);
    } else {
      setFatFingerWarning(null);
    }

    setShowConfirmModal(true);
  };

  const handleConfirmSubmit = () => {
    onSubmitOrder({
      symbol: contract.symbol,
      side: activeSide,
      orderType,
      price: orderType === 'MKT' ? contract.lastPrice : price,
      quantity,
    });
    setShowConfirmModal(false);
  };

  const themeColor = activeSide === 'BUY' ? 'var(--trading-up)' : 'var(--trading-down)';

  return (
    <div className="panel-card" style={{ height: '50%', padding: '10px 12px', overflowY: 'auto' }}>
      {/* Side Toggle: BUY / SELL */}
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '6px', marginBottom: '10px' }}>
        <button
          type="button"
          onClick={() => onChangeSide('BUY')}
          style={{
            padding: '8px',
            fontSize: '13px',
            fontWeight: 700,
            borderRadius: 'var(--radius-sm)',
            backgroundColor: activeSide === 'BUY' ? 'var(--trading-up)' : 'var(--surface-elevated-dark)',
            color: activeSide === 'BUY' ? '#ffffff' : 'var(--text-muted)',
            boxShadow: activeSide === 'BUY' ? '0 2px 8px rgba(14, 203, 129, 0.3)' : 'none',
          }}
        >
          MUA / LONG (B)
        </button>
        <button
          type="button"
          onClick={() => onChangeSide('SELL')}
          style={{
            padding: '8px',
            fontSize: '13px',
            fontWeight: 700,
            borderRadius: 'var(--radius-sm)',
            backgroundColor: activeSide === 'SELL' ? 'var(--trading-down)' : 'var(--surface-elevated-dark)',
            color: activeSide === 'SELL' ? '#ffffff' : 'var(--text-muted)',
            boxShadow: activeSide === 'SELL' ? '0 2px 8px rgba(246, 70, 93, 0.3)' : 'none',
          }}
        >
          BÁN / SHORT (S)
        </button>
      </div>

      {/* Order Type Tabs */}
      <div style={{ display: 'flex', gap: '4px', marginBottom: '10px' }}>
        {(['LO', 'MKT', 'STP', 'STL'] as OrderType[]).map((t) => (
          <button
            key={t}
            type="button"
            onClick={() => setOrderType(t)}
            style={{
              flex: 1,
              padding: '4px',
              fontSize: '11px',
              fontWeight: orderType === t ? 600 : 400,
              backgroundColor: orderType === t ? 'var(--surface-elevated-dark)' : 'transparent',
              color: orderType === t ? 'var(--primary)' : 'var(--text-muted)',
              border: orderType === t ? '1px solid var(--primary)' : '1px solid var(--hairline-on-dark)',
              borderRadius: 'var(--radius-xs)',
            }}
          >
            {t}
          </button>
        ))}
      </div>

      <form onSubmit={handlePreSubmit}>
        {/* Price Input */}
        <div style={{ marginBottom: '8px' }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '11px', color: 'var(--text-muted)', marginBottom: '3px' }}>
            <span>Giá đặt (USD)</span>
            <span>Tick: {contract.tickSize}</span>
          </div>
          <div style={{ display: 'flex', alignItems: 'center' }}>
            <button
              type="button"
              disabled={orderType === 'MKT'}
              onClick={() => setPrice((p) => Math.max(0.01, +(p - contract.tickSize).toFixed(2)))}
              style={{
                width: '32px',
                height: '32px',
                backgroundColor: 'var(--surface-elevated-dark)',
                color: 'var(--text-on-dark)',
                borderRadius: 'var(--radius-sm) 0 0 var(--radius-sm)',
                border: '1px solid var(--hairline-on-dark)',
                borderRight: 'none',
              }}
            >
              -
            </button>
            <input
              type="number"
              step={contract.tickSize}
              disabled={orderType === 'MKT'}
              value={orderType === 'MKT' ? contract.lastPrice : price}
              onChange={(e) => setPrice(parseFloat(e.target.value) || 0)}
              style={{
                flex: 1,
                height: '32px',
                textAlign: 'center',
                fontWeight: 600,
                fontSize: '13px',
                borderRadius: 0,
              }}
              className="tabular-nums"
            />
            <button
              type="button"
              disabled={orderType === 'MKT'}
              onClick={() => setPrice((p) => +(p + contract.tickSize).toFixed(2))}
              style={{
                width: '32px',
                height: '32px',
                backgroundColor: 'var(--surface-elevated-dark)',
                color: 'var(--text-on-dark)',
                borderRadius: '0 var(--radius-sm) var(--radius-sm) 0',
                border: '1px solid var(--hairline-on-dark)',
                borderLeft: 'none',
              }}
            >
              +
            </button>
          </div>
        </div>

        {/* Quantity Input */}
        <div style={{ marginBottom: '8px' }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '11px', color: 'var(--text-muted)', marginBottom: '3px' }}>
            <span>Khối lượng (Lots)</span>
            <span>Tối đa: {maxPossibleLots} lot</span>
          </div>
          <div style={{ display: 'flex', alignItems: 'center' }}>
            <button
              type="button"
              onClick={() => setQuantity((q) => Math.max(1, q - 1))}
              style={{
                width: '32px',
                height: '32px',
                backgroundColor: 'var(--surface-elevated-dark)',
                color: 'var(--text-on-dark)',
                borderRadius: 'var(--radius-sm) 0 0 var(--radius-sm)',
                border: '1px solid var(--hairline-on-dark)',
                borderRight: 'none',
              }}
            >
              -
            </button>
            <input
              type="number"
              min={1}
              max={maxPossibleLots}
              value={quantity}
              onChange={(e) => setQuantity(Math.max(1, parseInt(e.target.value) || 1))}
              style={{
                flex: 1,
                height: '32px',
                textAlign: 'center',
                fontWeight: 600,
                fontSize: '13px',
                borderRadius: 0,
              }}
              className="tabular-nums"
            />
            <button
              type="button"
              onClick={() => setQuantity((q) => Math.min(maxPossibleLots, q + 1))}
              style={{
                width: '32px',
                height: '32px',
                backgroundColor: 'var(--surface-elevated-dark)',
                color: 'var(--text-on-dark)',
                borderRadius: '0 var(--radius-sm) var(--radius-sm) 0',
                border: '1px solid var(--hairline-on-dark)',
                borderLeft: 'none',
              }}
            >
              +
            </button>
          </div>
        </div>

        {/* Quick Quantity Buttons & Margin Percent Slider */}
        <div style={{ display: 'flex', gap: '4px', marginBottom: '8px' }}>
          {[1, 5, 10, 20].map((step) => (
            <button
              key={step}
              type="button"
              onClick={() => handleQuickQty(step)}
              style={{
                flex: 1,
                padding: '3px 0',
                fontSize: '10.5px',
                backgroundColor: 'var(--surface-elevated-dark)',
                color: 'var(--text-body)',
                borderRadius: 'var(--radius-xs)',
              }}
            >
              +{step}
            </button>
          ))}
          <button
            type="button"
            onClick={() => setQuantity(maxPossibleLots)}
            style={{
              flex: 1,
              padding: '3px 0',
              fontSize: '10.5px',
              backgroundColor: 'rgba(252, 213, 53, 0.15)',
              color: 'var(--primary)',
              borderRadius: 'var(--radius-xs)',
              fontWeight: 600,
            }}
          >
            Max
          </button>
        </div>

        {/* Margin Percent Presets */}
        <div style={{ display: 'flex', justifyContent: 'space-between', gap: '4px', marginBottom: '10px' }}>
          {[25, 50, 75, 100].map((pct) => (
            <button
              key={pct}
              type="button"
              onClick={() => handleSliderChange(pct)}
              style={{
                flex: 1,
                padding: '2px 0',
                fontSize: '10px',
                color: 'var(--text-muted)',
                backgroundColor: 'transparent',
                border: '1px dashed var(--hairline-on-dark)',
                borderRadius: 'var(--radius-xs)',
              }}
            >
              {pct}%
            </button>
          ))}
        </div>

        {/* Financial Summary */}
        <div
          style={{
            padding: '8px',
            backgroundColor: 'var(--canvas-dark)',
            borderRadius: 'var(--radius-sm)',
            fontSize: '11px',
            marginBottom: '10px',
            border: '1px solid var(--hairline-on-dark)',
          }}
        >
          <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '3px' }}>
            <span style={{ color: 'var(--text-muted)' }}>Ký quỹ ban đầu:</span>
            <span style={{ fontWeight: 600, color: isMarginExceeded ? 'var(--trading-down)' : 'var(--text-on-dark)' }} className="tabular-nums">
              {totalIMRequired.toLocaleString('vi-VN')} VND
            </span>
          </div>
          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
            <span style={{ color: 'var(--text-muted)' }}>Khả dụng còn lại:</span>
            <span style={{ fontWeight: 600, color: remainingUsableMargin < 0 ? 'var(--trading-down)' : 'var(--text-muted-strong)' }} className="tabular-nums">
              {Math.max(0, remainingUsableMargin).toLocaleString('vi-VN')} VND
            </span>
          </div>
        </div>

        {/* 07-13: Giá trần / tham chiếu / sàn dưới mã (guide §3.2.1).
            Chỉ hiện khi API đã trả đủ 3 số — thiếu thì ẨN cả dòng, không hiện
            0 hay "—" gây hiểu nhầm (hợp đồng mô phỏng chưa có 3 field này). */}
        {contract.ceilingPrice !== undefined &&
          contract.floorPrice !== undefined &&
          contract.referencePrice !== undefined && (
            <div
              style={{
                display: 'flex',
                justifyContent: 'space-between',
                fontSize: '11px',
                marginBottom: '10px',
                color: 'var(--text-muted)',
              }}
              className="tabular-nums"
            >
              <span title="Giá trần — lệnh LO vượt giá này bị sàn từ chối">
                Trần {contract.ceilingPrice.toLocaleString('vi-VN')}
              </span>
              <span title="Giá tham chiếu — mốc tính tăng/giảm và ký quỹ">
                TC {contract.referencePrice.toLocaleString('vi-VN')}
              </span>
              <span title="Giá sàn — lệnh LO dưới giá này bị sàn từ chối">
                Sàn {contract.floorPrice.toLocaleString('vi-VN')}
              </span>
            </div>
          )}

        {/* Big Submit Button */}
        <button
          type="submit"
          disabled={isMarginExceeded}
          style={{
            width: '100%',
            height: '38px',
            backgroundColor: isMarginExceeded ? 'var(--primary-disabled)' : themeColor,
            color: '#ffffff',
            fontWeight: 700,
            fontSize: '14px',
            borderRadius: 'var(--radius-md)',
            cursor: isMarginExceeded ? 'not-allowed' : 'pointer',
            boxShadow: isMarginExceeded ? 'none' : `0 4px 12px ${activeSide === 'BUY' ? 'rgba(14, 203, 129, 0.3)' : 'rgba(246, 70, 93, 0.3)'}`,
          }}
        >
          {activeSide === 'BUY' ? `MUA ${quantity} LOT ${contract.symbol}` : `BÁN ${quantity} LOT ${contract.symbol}`}
        </button>
      </form>

      {/* Confirmation Modal (Fat-Finger Protection) */}
      {showConfirmModal && (
        <div
          style={{
            position: 'fixed',
            inset: 0,
            backgroundColor: 'rgba(0, 0, 0, 0.75)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            zIndex: 1000,
          }}
        >
          <div
            style={{
              width: '360px',
              backgroundColor: 'var(--surface-card-dark)',
              border: '1px solid var(--border-strong)',
              borderRadius: 'var(--radius-lg)',
              padding: '16px',
              boxShadow: '0 12px 36px rgba(0, 0, 0, 0.5)',
            }}
          >
            <div style={{ display: 'flex', alignItems: 'center', gap: '8px', marginBottom: '12px' }}>
              <ShieldAlert size={20} color="var(--primary)" />
              <h3 style={{ fontSize: '15px', fontWeight: 700, color: 'var(--text-on-dark)' }}>
                Xác Nhận Đặt Lệnh Phái Sinh
              </h3>
            </div>

            {fatFingerWarning && (
              <div
                style={{
                  padding: '8px',
                  backgroundColor: 'rgba(246, 70, 93, 0.15)',
                  border: '1px solid var(--trading-down)',
                  borderRadius: 'var(--radius-sm)',
                  color: 'var(--trading-down)',
                  fontSize: '11px',
                  marginBottom: '10px',
                }}
              >
                {fatFingerWarning}
              </div>
            )}

            <div style={{ fontSize: '12px', display: 'flex', flexDirection: 'column', gap: '6px', marginBottom: '16px' }} className="tabular-nums">
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span style={{ color: 'var(--text-muted)' }}>Hợp đồng:</span>
                <strong style={{ color: 'var(--text-on-dark)' }}>{contract.symbol} ({contract.name})</strong>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span style={{ color: 'var(--text-muted)' }}>Chiều lệnh:</span>
                <strong style={{ color: themeColor }}>{activeSide === 'BUY' ? 'MUA / LONG' : 'BÁN / SHORT'}</strong>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span style={{ color: 'var(--text-muted)' }}>Loại lệnh:</span>
                <strong style={{ color: 'var(--text-on-dark)' }}>{orderType}</strong>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span style={{ color: 'var(--text-muted)' }}>Giá:</span>
                <strong style={{ color: 'var(--text-on-dark)' }}>{orderType === 'MKT' ? 'Thị trường' : price.toFixed(2)}</strong>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span style={{ color: 'var(--text-muted)' }}>Khối lượng:</span>
                <strong style={{ color: 'var(--text-on-dark)' }}>{quantity} Lot</strong>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span style={{ color: 'var(--text-muted)' }}>Tổng ký quỹ yêu cầu:</span>
                <strong style={{ color: 'var(--primary)' }}>{totalIMRequired.toLocaleString('vi-VN')} VND</strong>
              </div>
            </div>

            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '8px' }}>
              <button
                type="button"
                onClick={() => setShowConfirmModal(false)}
                style={{
                  padding: '8px',
                  backgroundColor: 'var(--surface-elevated-dark)',
                  color: 'var(--text-body)',
                  borderRadius: 'var(--radius-sm)',
                  fontWeight: 600,
                }}
              >
                Hủy bỏ (Esc)
              </button>
              <button
                type="button"
                onClick={handleConfirmSubmit}
                style={{
                  padding: '8px',
                  backgroundColor: themeColor,
                  color: '#ffffff',
                  borderRadius: 'var(--radius-sm)',
                  fontWeight: 700,
                }}
              >
                Xác Nhận Gửi
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
