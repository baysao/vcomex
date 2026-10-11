'use client';

import React, { useState, useEffect } from 'react';
import { Contract, OrderSide, OrderType, AccountSummary } from '@/types/trading';
import { ShieldAlert } from 'lucide-react';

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
  const [buyPrice, setBuyPrice] = useState<number>(contract.lastPrice);
  const [sellPrice, setSellPrice] = useState<number>(contract.lastPrice);
  const [buyQuantity, setBuyQuantity] = useState<number>(1);
  const [sellQuantity, setSellQuantity] = useState<number>(1);
  const [showConfirmModal, setShowConfirmModal] = useState<boolean>(false);
  const [pendingSide, setPendingSide] = useState<OrderSide>('BUY');
  const [fatFingerWarning, setFatFingerWarning] = useState<string | null>(null);

  // Sync selected price from DOM or contract change
  useEffect(() => {
    const nextPrice = selectedPrice && selectedPrice > 0 ? selectedPrice : contract.lastPrice;
    setBuyPrice(nextPrice);
    setSellPrice(nextPrice);
  }, [selectedPrice, contract.symbol, contract.lastPrice]);

  // Initial Margin Calculation (VND)
  const imRequiredPerLot = contract.initialMarginVND;
  const maxPossibleLots = Math.max(1, Math.floor(account.usableMarginVND / imRequiredPerLot));

  const buyTotalIM = imRequiredPerLot * buyQuantity;
  const buyRemainingUsable = account.usableMarginVND - buyTotalIM;
  const isBuyMarginExceeded = buyTotalIM > account.usableMarginVND;

  const sellTotalIM = imRequiredPerLot * sellQuantity;
  const sellRemainingUsable = account.usableMarginVND - sellTotalIM;
  const isSellMarginExceeded = sellTotalIM > account.usableMarginVND;

  const handleQuickQty = (side: OrderSide, step: number) => {
    if (side === 'BUY') {
      setBuyQuantity((prev) => Math.min(maxPossibleLots, Math.max(1, prev + step)));
    } else {
      setSellQuantity((prev) => Math.min(maxPossibleLots, Math.max(1, prev + step)));
    }
  };

  const handleSliderChange = (side: OrderSide, pct: number) => {
    const calculatedLots = Math.max(1, Math.floor((maxPossibleLots * pct) / 100));
    if (side === 'BUY') {
      setBuyQuantity(calculatedLots);
    } else {
      setSellQuantity(calculatedLots);
    }
  };

  const handlePreSubmit = (side: OrderSide) => {
    setPendingSide(side);
    onChangeSide(side);

    const targetPrice = side === 'BUY' ? buyPrice : sellPrice;
    const targetQty = side === 'BUY' ? buyQuantity : sellQuantity;
    const isExceeded = side === 'BUY' ? isBuyMarginExceeded : isSellMarginExceeded;

    if (isExceeded) {
      alert('Ký quỹ khả dụng không đủ để mở lệnh này!');
      return;
    }

    // Fat finger check: price deviates > 5% from last price
    const deviation = Math.abs(targetPrice - contract.lastPrice) / contract.lastPrice;
    if (orderType === 'LO' && deviation > 0.05) {
      setFatFingerWarning(
        `Cảnh báo lệch giá: Giá đặt (${targetPrice.toFixed(2)}) lệch hơn ${(deviation * 100).toFixed(1)}% so với giá thị trường (${contract.lastPrice.toFixed(2)})!`
      );
    } else {
      setFatFingerWarning(null);
    }

    setShowConfirmModal(true);
  };

  const handleConfirmSubmit = () => {
    const targetPrice = pendingSide === 'BUY' ? buyPrice : sellPrice;
    const targetQty = pendingSide === 'BUY' ? buyQuantity : sellQuantity;

    onSubmitOrder({
      symbol: contract.symbol,
      side: pendingSide,
      orderType,
      price: orderType === 'MKT' ? contract.lastPrice : targetPrice,
      quantity: targetQty,
    });
    setShowConfirmModal(false);
  };

  const activePrice = pendingSide === 'BUY' ? buyPrice : sellPrice;
  const activeQty = pendingSide === 'BUY' ? buyQuantity : sellQuantity;
  const activeTotalIM = pendingSide === 'BUY' ? buyTotalIM : sellTotalIM;
  const modalThemeColor = pendingSide === 'BUY' ? 'var(--trading-up)' : 'var(--trading-down)';

  return (
    <div style={{ display: 'flex', flexDirection: 'column', backgroundColor: 'var(--surface-card-dark)', padding: '4px 8px', overflowY: 'auto' }}>
      {/* Top Bar: Order Type Tabs & Contract Ceiling/Floor Price */}
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', borderBottom: '1px solid var(--hairline-on-dark)', paddingBottom: '3px', marginBottom: '3px', flexWrap: 'wrap', gap: '4px' }}>
        {/* Order Type Tabs */}
        <div style={{ display: 'flex', gap: '3px' }}>
          {(['LO', 'MKT', 'STP', 'STL'] as OrderType[]).map((t) => (
            <button
              key={t}
              type="button"
              onClick={() => setOrderType(t)}
              style={{
                padding: '2px 6px',
                fontSize: '10px',
                fontWeight: orderType === t ? 700 : 500,
                backgroundColor: orderType === t ? 'var(--surface-elevated-dark)' : 'transparent',
                color: orderType === t ? 'var(--primary)' : 'var(--text-muted)',
                border: orderType === t ? '1px solid var(--primary)' : '1px solid transparent',
                borderRadius: 'var(--radius-xs)',
                cursor: 'pointer',
              }}
            >
              {t === 'LO' ? 'Giới hạn (LO)' : t === 'MKT' ? 'Thị trường (MKT)' : t === 'STP' ? 'Dừng (STP)' : 'Dừng-GH (STL)'}
            </button>
          ))}
        </div>

        {/* Ceiling / Reference / Floor price indicator */}
        {contract.ceilingPrice !== undefined && contract.floorPrice !== undefined && contract.referencePrice !== undefined && (
          <div style={{ display: 'flex', gap: '6px', fontSize: '10px', color: 'var(--text-muted)' }} className="tabular-nums">
            <span style={{ color: 'var(--trading-up)' }}>Trần: {contract.ceilingPrice.toLocaleString('vi-VN')}</span>
            <span style={{ color: 'var(--primary)' }}>TC: {contract.referencePrice.toLocaleString('vi-VN')}</span>
            <span style={{ color: 'var(--trading-down)' }}>Sàn: {contract.floorPrice.toLocaleString('vi-VN')}</span>
          </div>
        )}
      </div>

      {/* Binance Dual Columns: MUA (Left) and BÁN (Right) side-by-side */}
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '8px', minHeight: 0 }}>
        {/* ================= LEFT COLUMN: MUA / LONG ================= */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: '4px' }}>
          {/* Price Input */}
          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '10.5px', color: 'var(--text-muted)', marginBottom: '2px' }}>
              <span>Giá mua (USD)</span>
              <span>Tick: {contract.tickSize}</span>
            </div>
            <div style={{ display: 'flex', alignItems: 'center' }}>
              <button
                type="button"
                disabled={orderType === 'MKT'}
                onClick={() => setBuyPrice((p) => Math.max(0.01, +(p - contract.tickSize).toFixed(2)))}
                style={{
                  width: '24px',
                  height: '24px',
                  backgroundColor: 'var(--surface-elevated-dark)',
                  color: 'var(--text-on-dark)',
                  borderRadius: 'var(--radius-sm) 0 0 var(--radius-sm)',
                  border: '1px solid var(--hairline-on-dark)',
                  borderRight: 'none',
                  cursor: 'pointer',
                }}
              >
                -
              </button>
              <input
                type="number"
                step={contract.tickSize}
                disabled={orderType === 'MKT'}
                value={orderType === 'MKT' ? contract.lastPrice : buyPrice}
                onChange={(e) => setBuyPrice(parseFloat(e.target.value) || 0)}
                style={{
                  flex: 1,
                  height: '24px',
                  textAlign: 'center',
                  fontWeight: 600,
                  fontSize: '11.5px',
                  borderRadius: 0,
                  border: '1px solid var(--hairline-on-dark)',
                  backgroundColor: 'var(--canvas-dark)',
                  color: 'var(--text-on-dark)',
                }}
                className="tabular-nums"
              />
              <button
                type="button"
                disabled={orderType === 'MKT'}
                onClick={() => setBuyPrice((p) => +(p + contract.tickSize).toFixed(2))}
                style={{
                  width: '24px',
                  height: '24px',
                  backgroundColor: 'var(--surface-elevated-dark)',
                  color: 'var(--text-on-dark)',
                  borderRadius: '0 var(--radius-sm) var(--radius-sm) 0',
                  border: '1px solid var(--hairline-on-dark)',
                  borderLeft: 'none',
                  cursor: 'pointer',
                }}
              >
                +
              </button>
            </div>
          </div>

          {/* Quantity Input */}
          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '10.5px', color: 'var(--text-muted)', marginBottom: '2px' }}>
              <span>Số lượng (Lots)</span>
              <span>Tối đa: {maxPossibleLots}</span>
            </div>
            <div style={{ display: 'flex', alignItems: 'center' }}>
              <button
                type="button"
                onClick={() => setBuyQuantity((q) => Math.max(1, q - 1))}
                style={{
                  width: '24px',
                  height: '24px',
                  backgroundColor: 'var(--surface-elevated-dark)',
                  color: 'var(--text-on-dark)',
                  borderRadius: 'var(--radius-sm) 0 0 var(--radius-sm)',
                  border: '1px solid var(--hairline-on-dark)',
                  borderRight: 'none',
                  cursor: 'pointer',
                }}
              >
                -
              </button>
              <input
                type="number"
                min={1}
                max={maxPossibleLots}
                value={buyQuantity}
                onChange={(e) => setBuyQuantity(Math.max(1, parseInt(e.target.value) || 1))}
                style={{
                  flex: 1,
                  height: '24px',
                  textAlign: 'center',
                  fontWeight: 600,
                  fontSize: '11.5px',
                  borderRadius: 0,
                  border: '1px solid var(--hairline-on-dark)',
                  backgroundColor: 'var(--canvas-dark)',
                  color: 'var(--text-on-dark)',
                }}
                className="tabular-nums"
              />
              <button
                type="button"
                onClick={() => setBuyQuantity((q) => Math.min(maxPossibleLots, q + 1))}
                style={{
                  width: '24px',
                  height: '24px',
                  backgroundColor: 'var(--surface-elevated-dark)',
                  color: 'var(--text-on-dark)',
                  borderRadius: '0 var(--radius-sm) var(--radius-sm) 0',
                  border: '1px solid var(--hairline-on-dark)',
                  borderLeft: 'none',
                  cursor: 'pointer',
                }}
              >
                +
              </button>
            </div>
          </div>

          {/* Quick Quantity Buttons & Presets */}
          <div style={{ display: 'flex', gap: '3px' }}>
            {[25, 50, 75, 100].map((pct) => (
              <button
                key={pct}
                type="button"
                onClick={() => handleSliderChange('BUY', pct)}
                style={{
                  flex: 1,
                  padding: '2px 0',
                  fontSize: '9px',
                  color: 'var(--text-muted)',
                  backgroundColor: 'var(--surface-elevated-dark)',
                  border: '1px solid var(--hairline-on-dark)',
                  borderRadius: 'var(--radius-xs)',
                  cursor: 'pointer',
                }}
              >
                {pct}%
              </button>
            ))}
            <button
              type="button"
              onClick={() => handleQuickQty('BUY', 1)}
              style={{
                padding: '2px 6px',
                fontSize: '9px',
                backgroundColor: 'var(--surface-elevated-dark)',
                color: 'var(--text-body)',
                border: '1px solid var(--hairline-on-dark)',
                borderRadius: 'var(--radius-xs)',
                cursor: 'pointer',
              }}
            >
              +1
            </button>
          </div>

          {/* Margin info */}
          <div style={{ fontSize: '10px', color: 'var(--text-muted)', display: 'flex', justifyContent: 'space-between' }} className="tabular-nums">
            <span>Ký quỹ: <strong style={{ color: isBuyMarginExceeded ? 'var(--trading-down)' : 'var(--text-on-dark)' }}>{buyTotalIM.toLocaleString('vi-VN')} VND</strong></span>
            <span>Khả dụng: <strong>{Math.max(0, buyRemainingUsable).toLocaleString('vi-VN')}</strong></span>
          </div>

          {/* Big Green BUY Button */}
          <button
            type="button"
            disabled={isBuyMarginExceeded}
            onClick={() => handlePreSubmit('BUY')}
            style={{
              width: '100%',
              height: '30px',
              backgroundColor: isBuyMarginExceeded ? 'var(--primary-disabled)' : 'var(--trading-up)',
              color: '#ffffff',
              fontWeight: 700,
              fontSize: '12px',
              borderRadius: 'var(--radius-sm)',
              cursor: isBuyMarginExceeded ? 'not-allowed' : 'pointer',
              border: 'none',
              boxShadow: isBuyMarginExceeded ? 'none' : '0 2px 8px rgba(14, 203, 129, 0.3)',
              marginTop: 'auto',
            }}
          >
            MUA / LONG {contract.symbol}
          </button>
        </div>

        {/* ================= RIGHT COLUMN: BÁN / SHORT ================= */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: '4px' }}>
          {/* Price Input */}
          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '10.5px', color: 'var(--text-muted)', marginBottom: '2px' }}>
              <span>Giá bán (USD)</span>
              <span>Tick: {contract.tickSize}</span>
            </div>
            <div style={{ display: 'flex', alignItems: 'center' }}>
              <button
                type="button"
                disabled={orderType === 'MKT'}
                onClick={() => setSellPrice((p) => Math.max(0.01, +(p - contract.tickSize).toFixed(2)))}
                style={{
                  width: '24px',
                  height: '24px',
                  backgroundColor: 'var(--surface-elevated-dark)',
                  color: 'var(--text-on-dark)',
                  borderRadius: 'var(--radius-sm) 0 0 var(--radius-sm)',
                  border: '1px solid var(--hairline-on-dark)',
                  borderRight: 'none',
                  cursor: 'pointer',
                }}
              >
                -
              </button>
              <input
                type="number"
                step={contract.tickSize}
                disabled={orderType === 'MKT'}
                value={orderType === 'MKT' ? contract.lastPrice : sellPrice}
                onChange={(e) => setSellPrice(parseFloat(e.target.value) || 0)}
                style={{
                  flex: 1,
                  height: '24px',
                  textAlign: 'center',
                  fontWeight: 600,
                  fontSize: '11.5px',
                  borderRadius: 0,
                  border: '1px solid var(--hairline-on-dark)',
                  backgroundColor: 'var(--canvas-dark)',
                  color: 'var(--text-on-dark)',
                }}
                className="tabular-nums"
              />
              <button
                type="button"
                disabled={orderType === 'MKT'}
                onClick={() => setSellPrice((p) => +(p + contract.tickSize).toFixed(2))}
                style={{
                  width: '24px',
                  height: '24px',
                  backgroundColor: 'var(--surface-elevated-dark)',
                  color: 'var(--text-on-dark)',
                  borderRadius: '0 var(--radius-sm) var(--radius-sm) 0',
                  border: '1px solid var(--hairline-on-dark)',
                  borderLeft: 'none',
                  cursor: 'pointer',
                }}
              >
                +
              </button>
            </div>
          </div>

          {/* Quantity Input */}
          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '10.5px', color: 'var(--text-muted)', marginBottom: '2px' }}>
              <span>Số lượng (Lots)</span>
              <span>Tối đa: {maxPossibleLots}</span>
            </div>
            <div style={{ display: 'flex', alignItems: 'center' }}>
              <button
                type="button"
                onClick={() => setSellQuantity((q) => Math.max(1, q - 1))}
                style={{
                  width: '24px',
                  height: '24px',
                  backgroundColor: 'var(--surface-elevated-dark)',
                  color: 'var(--text-on-dark)',
                  borderRadius: 'var(--radius-sm) 0 0 var(--radius-sm)',
                  border: '1px solid var(--hairline-on-dark)',
                  borderRight: 'none',
                  cursor: 'pointer',
                }}
              >
                -
              </button>
              <input
                type="number"
                min={1}
                max={maxPossibleLots}
                value={sellQuantity}
                onChange={(e) => setSellQuantity(Math.max(1, parseInt(e.target.value) || 1))}
                style={{
                  flex: 1,
                  height: '24px',
                  textAlign: 'center',
                  fontWeight: 600,
                  fontSize: '11.5px',
                  borderRadius: 0,
                  border: '1px solid var(--hairline-on-dark)',
                  backgroundColor: 'var(--canvas-dark)',
                  color: 'var(--text-on-dark)',
                }}
                className="tabular-nums"
              />
              <button
                type="button"
                onClick={() => setSellQuantity((q) => Math.min(maxPossibleLots, q + 1))}
                style={{
                  width: '24px',
                  height: '24px',
                  backgroundColor: 'var(--surface-elevated-dark)',
                  color: 'var(--text-on-dark)',
                  borderRadius: '0 var(--radius-sm) var(--radius-sm) 0',
                  border: '1px solid var(--hairline-on-dark)',
                  borderLeft: 'none',
                  cursor: 'pointer',
                }}
              >
                +
              </button>
            </div>
          </div>

          {/* Quick Quantity Buttons & Presets */}
          <div style={{ display: 'flex', gap: '3px' }}>
            {[25, 50, 75, 100].map((pct) => (
              <button
                key={pct}
                type="button"
                onClick={() => handleSliderChange('SELL', pct)}
                style={{
                  flex: 1,
                  padding: '2px 0',
                  fontSize: '9px',
                  color: 'var(--text-muted)',
                  backgroundColor: 'var(--surface-elevated-dark)',
                  border: '1px solid var(--hairline-on-dark)',
                  borderRadius: 'var(--radius-xs)',
                  cursor: 'pointer',
                }}
              >
                {pct}%
              </button>
            ))}
            <button
              type="button"
              onClick={() => handleQuickQty('SELL', 1)}
              style={{
                padding: '2px 6px',
                fontSize: '9px',
                backgroundColor: 'var(--surface-elevated-dark)',
                color: 'var(--text-body)',
                border: '1px solid var(--hairline-on-dark)',
                borderRadius: 'var(--radius-xs)',
                cursor: 'pointer',
              }}
            >
              +1
            </button>
          </div>

          {/* Margin info */}
          <div style={{ fontSize: '10px', color: 'var(--text-muted)', display: 'flex', justifyContent: 'space-between' }} className="tabular-nums">
            <span>Ký quỹ: <strong style={{ color: isSellMarginExceeded ? 'var(--trading-down)' : 'var(--text-on-dark)' }}>{sellTotalIM.toLocaleString('vi-VN')} VND</strong></span>
            <span>Khả dụng: <strong>{Math.max(0, sellRemainingUsable).toLocaleString('vi-VN')}</strong></span>
          </div>

          {/* Big Red SELL Button */}
          <button
            type="button"
            disabled={isSellMarginExceeded}
            onClick={() => handlePreSubmit('SELL')}
            style={{
              width: '100%',
              height: '30px',
              backgroundColor: isSellMarginExceeded ? 'var(--primary-disabled)' : 'var(--trading-down)',
              color: '#ffffff',
              fontWeight: 700,
              fontSize: '12px',
              borderRadius: 'var(--radius-sm)',
              cursor: isSellMarginExceeded ? 'not-allowed' : 'pointer',
              border: 'none',
              boxShadow: isSellMarginExceeded ? 'none' : '0 2px 8px rgba(246, 70, 93, 0.3)',
              marginTop: 'auto',
            }}
          >
            BÁN / SHORT {contract.symbol}
          </button>
        </div>
      </div>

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
                <strong style={{ color: modalThemeColor }}>{pendingSide === 'BUY' ? 'MUA / LONG' : 'BÁN / SHORT'}</strong>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span style={{ color: 'var(--text-muted)' }}>Loại lệnh:</span>
                <strong style={{ color: 'var(--text-on-dark)' }}>{orderType}</strong>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span style={{ color: 'var(--text-muted)' }}>Giá:</span>
                <strong style={{ color: 'var(--text-on-dark)' }}>{orderType === 'MKT' ? 'Thị trường' : activePrice.toFixed(2)}</strong>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span style={{ color: 'var(--text-muted)' }}>Khối lượng:</span>
                <strong style={{ color: 'var(--text-on-dark)' }}>{activeQty} Lot</strong>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span style={{ color: 'var(--text-muted)' }}>Tổng ký quỹ yêu cầu:</span>
                <strong style={{ color: 'var(--primary)' }}>{activeTotalIM.toLocaleString('vi-VN')} VND</strong>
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
                  cursor: 'pointer',
                  border: 'none',
                }}
              >
                Hủy bỏ (Esc)
              </button>
              <button
                type="button"
                onClick={handleConfirmSubmit}
                style={{
                  padding: '8px',
                  backgroundColor: modalThemeColor,
                  color: '#ffffff',
                  borderRadius: 'var(--radius-sm)',
                  fontWeight: 700,
                  cursor: 'pointer',
                  border: 'none',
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
