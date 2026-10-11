'use client';

import React, { useState } from 'react';
import { useTradingState } from '@/hooks/useTradingState';
import { useAuth } from '@/context/AuthContext';
import { getStoredTradingToken, placeSactOrder } from '@/lib/tradingAuth';
import { AuthApiError } from '@/lib/authApi';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { MarketWatch } from '@/components/market/MarketWatch';
import { TradingChart } from '@/components/chart/TradingChart';
import { LineChart } from 'lucide-react';

/**
 * 07-36 — Panel đặt lệnh SACT thật (LIMIT/MARKET, DAY) cho symbol đang xem.
 * Panel cục bộ của page này (không đụng `components/order/OrderEntry.tsx` của
 * workspace chính — form đó mô phỏng RAM, chưa nối SACT).
 */
function SactOrderPanel({ symbol }: { symbol: string }) {
  const { activeSubAccount } = useAuth();
  const [side, setSide] = useState<'BUY' | 'SELL'>('BUY');
  const [orderType, setOrderType] = useState<'LIMIT' | 'MARKET'>('LIMIT');
  const [qty, setQty] = useState('1');
  const [limitPrice, setLimitPrice] = useState('');
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const loggedIn = getStoredTradingToken() !== null;
  const subNo = activeSubAccount?.subAccountNo ?? '';
  const canSubmit = loggedIn && subNo !== '' && !loading &&
    Number(qty) >= 1 && (orderType === 'MARKET' || limitPrice.trim() !== '');

  const submit = async () => {
    setLoading(true);
    setResult(null);
    setError(null);
    try {
      const data = await placeSactOrder({
        sub_account_no: subNo,
        symbol,
        side,
        type: orderType,
        qty: Number(qty),
        ...(orderType === 'LIMIT' ? { limit_price: limitPrice.trim() } : {}),
      });
      setResult(`Đã đặt lệnh ${data.order_id} (${data.status})`);
    } catch (e) {
      setError(e instanceof AuthApiError ? e.message : 'Không rõ nguyên do');
    } finally {
      setLoading(false);
    }
  };

  const inputStyle: React.CSSProperties = {
    width: '100%', padding: '8px 10px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)',
    backgroundColor: 'var(--canvas-dark, #0b0e11)', color: 'var(--text-on-dark, #ffffff)', fontSize: 13,
  };

  return (
    <section className="panel-card" style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 12 }}>
      <h2 style={{ fontSize: 14, fontWeight: 700 }}>Đặt Lệnh SACT — {symbol}</h2>
      {!loggedIn && <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>Hãy đăng nhập (FCom hoặc SACT) trước khi đặt lệnh.</p>}
      {loggedIn && subNo === '' && <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>Chưa có tiểu khoản hoạt động.</p>}
      <div style={{ display: 'flex', gap: 8 }}>
        {(['BUY', 'SELL'] as const).map((s) => (
          <button key={s} onClick={() => setSide(s)}
            style={{
              flex: 1, padding: '8px 0', borderRadius: 6, border: 'none', cursor: 'pointer',
              fontWeight: 700, fontSize: 13, color: '#fff',
              backgroundColor: side === s
                ? (s === 'BUY' ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)')
                : 'var(--hairline-on-dark, #2b3139)',
            }}>
            {s === 'BUY' ? 'Mua' : 'Bán'}
          </button>
        ))}
      </div>
      <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
        Loại lệnh
        <select value={orderType} onChange={(e) => setOrderType(e.target.value as 'LIMIT' | 'MARKET')} style={inputStyle}>
          <option value="LIMIT">LIMIT</option>
          <option value="MARKET">MARKET</option>
        </select>
      </label>
      <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
        Khối lượng (lot)
        <input value={qty} onChange={(e) => setQty(e.target.value)} inputMode="numeric" min={1} style={inputStyle} />
      </label>
      {orderType === 'LIMIT' && (
        <label style={{ fontSize: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
          Giá giới hạn (decimal)
          <input value={limitPrice} onChange={(e) => setLimitPrice(e.target.value)} inputMode="decimal" placeholder="vd 72500" style={inputStyle} />
        </label>
      )}
      <button onClick={submit} disabled={!canSubmit}
        style={{
          padding: '10px 0', borderRadius: 6, border: 'none', fontWeight: 700, fontSize: 14,
          cursor: canSubmit ? 'pointer' : 'not-allowed', color: '#fff',
          backgroundColor: canSubmit ? (side === 'BUY' ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)') : 'var(--hairline-on-dark, #2b3139)',
        }}>
        {loading ? 'Đang đặt lệnh…' : side === 'BUY' ? 'Mua' : 'Bán'}
      </button>
      {result && <p style={{ fontSize: 12, color: 'var(--trading-up, #0ecb81)' }}>{result}</p>}
      {error && <p style={{ fontSize: 12, color: 'var(--trading-down, #f6465d)' }}>{error}</p>}
    </section>
  );
}

/**
 * Đồ thị kỹ thuật (07-10-FIX F4 — UAT-011, AC-F4 "có mục Đồ thị kỹ thuật riêng").
 *
 * Thin page giống `trading/depth`: chỉ compose component sẵn có qua
 * `useTradingState`. Không component mới, không fetch mới, không dependency mới.
 *
 * Vì sao cần route riêng: trước F4 chỉ có chart nằm trong workspace `/`, nên
 * menu không thể có mục "Đồ thị kỹ thuật" mà không trỏ nhầm. `/trading/depth`
 * là DOM + bảng giá, KHÔNG có chart — không dùng làm đích của mục này.
 */
export default function TradingChartPage() {
  const {
    contracts,
    selectedContract,
    selectedSymbol,
    candles,
    activeTimeframe,
    setActiveTimeframe,
    candlesStatus,
    // 07-34: lazy-load chunk cũ khi cuộn chart về trái.
    loadOlderCandles,
    priceFlashMap,
    account,
    wsLatencyMs,
    wsConnected,
    handleSelectContract,
  } = useTradingState();

  return (
    <div style={{
      minHeight: '100vh', background: 'var(--canvas-dark, #0b0e11)',
      color: 'var(--text-on-dark, #ffffff)', display: 'flex', flexDirection: 'column',
      fontFamily: 'var(--font-text)',
    }}>
      <AccountHeader
        account={account}
        wsLatencyMs={wsLatencyMs}
        wsConnected={wsConnected}
        onOpenHotkeysModal={() => {}}
      />

      <main style={{ flex: 1, padding: 24, paddingBottom: 76, maxWidth: 1280, width: '100%', margin: '0 auto', display: 'flex', flexDirection: 'column', gap: 24 }}>
        <div style={{
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 16,
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <LineChart style={{ width: 28, height: 28, color: 'var(--primary, #fcd535)' }} />
            <div>
              <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Đồ Thị Kỹ Thuật (Technical Chart)</h1>
              <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                Nến n, giá hiện tại và tick realtime của hợp đồng đang chọn
              </p>
            </div>
          </div>
        </div>

        <div style={{ display: 'grid', gridTemplateColumns: '320px 1fr', gap: 1, backgroundColor: 'var(--hairline-on-dark, #2b3139)', border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 'var(--radius-lg, 8px)', overflow: 'hidden' }}>
          <section style={{ backgroundColor: 'var(--surface-card-dark, #1e2329)', minHeight: 480 }}>
            <MarketWatch
              contracts={contracts}
              selectedSymbol={selectedSymbol}
              onSelectContract={handleSelectContract}
              priceFlashMap={priceFlashMap}
            />
          </section>
          <section className="panel-card" style={{ position: 'relative', minHeight: 480 }}>
            {/* Như page.tsx: chỉ hiện khi nến KHÔNG live (mock/fallback). */}
            {candlesStatus !== 'live' && (
            <span
              title="Nến hiển thị được sinh bằng dữ liệu mô phỏng trong trình duyệt, không phải giá sàn. Giá hiện tại (tick) đã đọc thật."
              style={{
                position: 'absolute', top: 8, right: 8, zIndex: 5,
                fontSize: '10px', fontWeight: 700, padding: '2px 8px',
                borderRadius: '4px', backgroundColor: 'var(--trading-down)', color: '#ffffff',
              }}
            >
              MÔ PHỎNG
            </span>
            )}
            <TradingChart
              contract={selectedContract}
              candles={candles}
              activeTimeframe={activeTimeframe}
              onTimeframeChange={setActiveTimeframe}
              candlesStatus={candlesStatus}
            onNeedOlder={loadOlderCandles}
          />
          </section>
        </div>

        {/* 07-36: đặt lệnh SACT thật cho symbol đang xem (AC-6). */}
        <SactOrderPanel symbol={selectedSymbol} />
      </main>
    </div>
  );
}