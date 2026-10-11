'use client';

import React from 'react';
import { OrderBookData } from '@/types/trading';

interface OrderBookDOMProps {
  orderBook: OrderBookData;
  onSelectPrice: (price: number) => void;
}

// 07-28: chế độ hiển thị khớp SACT (4 nút): full / asks-only / bids-only /
// compact (top-5 mỗi bên). Lọc mảng client-side — không đụng fetch.
type BookMode = 'full' | 'asks' | 'bids' | 'compact';

export const OrderBookDOM: React.FC<OrderBookDOMProps> = ({ orderBook, onSelectPrice }) => {
  const { bids, asks, spread } = orderBook;
  // Mid thật khi book live 1-level; mock thì giữ hành vi cũ (best bid).
  const midLabel = orderBook.midPrice ?? (bids[0] ? bids[0].price : null);

  // Hướng tick cho mũi tên giá khớp: so mid hiện tại với mid render trước.
  // State + effect (KHÔNG ref-write trong render: StrictMode render 2 lần sẽ
  // nuốt mất mũi tên ở dev). Render đầu → flat, không đoán hướng.
  const [tick, setTick] = React.useState<{ dir: 'up' | 'down' | 'flat' }>({ dir: 'flat' });
  const prevMidRef = React.useRef<number | null>(null);
  React.useEffect(() => {
    const prev = prevMidRef.current;
    prevMidRef.current = midLabel;
    if (midLabel === null || prev === null || midLabel === prev) {
      setTick((t) => (t.dir === 'flat' ? t : { dir: 'flat' }));
    } else {
      const dir = midLabel > prev ? 'up' : 'down';
      setTick((t) => (t.dir === dir ? t : { dir }));
    }
  }, [midLabel]);
  const tickDir = tick.dir;

  const [mode, setMode] = React.useState<BookMode>('full');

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

  // 07-28: compact = top-5 mỗi bên (ít dòng, cùng data). Mode chỉ cắt mảng.
  const win = mode === 'compact' ? 5 : undefined;
  const showAsks = mode === 'full' || mode === 'asks' || mode === 'compact' ? asks.slice(0, win) : [];
  const showBids = mode === 'full' || mode === 'bids' || mode === 'compact' ? bids.slice(0, win) : [];

  // Thanh % bid/offer dưới cùng (tổng size 2 bên, đúng SACT container-total).
  const bidTotal = bids.reduce((s, l) => s + l.quantity, 0);
  const askTotal = asks.reduce((s, l) => s + l.quantity, 0);
  const grandTotal = bidTotal + askTotal;
  const bidPct = grandTotal > 0 ? (bidTotal / grandTotal) * 100 : 50;

  const row = (
    level: { price: number; quantity: number; percentage: number },
    key: string,
    up: boolean
  ) => (
    <div
      // Key theo index, KHÔNG theo giá: giá làm tròn (toFixed) hoặc dư
      // float có thể trùng nhau giữa 2 mức (đã dính `ask-59.16` ×2 với
      // tick nhỏ) → React duplicate/omit rows. Thứ tự levels ổn định nên
      // index là identity đúng ở đây.
      key={key}
      onClick={() => onSelectPrice(level.price)}
      style={{
        position: 'relative',
        display: 'grid',
        // 07-28: 2 cột Giá/Khối lượng như SACT (bỏ Tổng tích lũy; percentage
        // vẫn giữ cho depth bars).
        gridTemplateColumns: '1fr 1fr',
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
          backgroundColor: up ? 'rgba(14, 203, 129, 0.15)' : 'rgba(246, 70, 93, 0.15)',
          pointerEvents: 'none',
        }}
      />
      <div
        style={{ color: up ? 'var(--trading-up)' : 'var(--trading-down)', fontWeight: 600, zIndex: 1 }}
        className="tabular-nums"
      >
        {level.price.toFixed(priceDecimals)}
      </div>
      <div style={{ textAlign: 'right', color: 'var(--text-body)', zIndex: 1 }} className="tabular-nums">
        {level.quantity > 0 ? level.quantity : '—'}
      </div>
    </div>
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

      {/* 07-28: nút đổi chế độ hiển thị như SACT (full/asks/bids/compact). */}
      <div style={{ display: 'flex', gap: '4px', padding: '4px 10px', borderBottom: '1px solid var(--hairline-on-dark)' }}>
        {(['full', 'asks', 'bids', 'compact'] as BookMode[]).map((m) => (
          <button
            key={m}
            onClick={() => setMode(m)}
            title={m === 'full' ? 'Toàn sổ' : m === 'asks' ? 'Chỉ bán' : m === 'bids' ? 'Chỉ mua' : 'Gọn'}
            style={{
              fontSize: '10px',
              padding: '2px 8px',
              borderRadius: '3px',
              border: '1px solid var(--hairline-on-dark)',
              backgroundColor: mode === m ? 'var(--surface-elevated-dark)' : 'transparent',
              color: mode === m ? 'var(--text-body)' : 'var(--text-muted)',
              cursor: 'pointer',
            }}
          >
            {m === 'full' ? '∑' : m === 'asks' ? '▼' : m === 'bids' ? '▲' : '≡'}
          </button>
        ))}
      </div>

      {/* Table Header */}
      <div
        style={{
          display: 'grid',
          gridTemplateColumns: '1fr 1fr',
          padding: '4px 10px',
          fontSize: '11px',
          color: 'var(--text-muted)',
          borderBottom: '1px solid var(--hairline-on-dark)',
          backgroundColor: 'var(--surface-card-dark)',
        }}
      >
        <div>Giá</div>
        <div style={{ textAlign: 'right' }}>Khối lượng</div>
      </div>

      {/* Asks (Bán - Red) - Reversed order so highest is on top */}
      {/* 07-27: render hết mảng data (depth 10-20 mức/bên từ endpoint), không
          còn slice(0,6) cứng — overflow auto để giữ scroll khi sổ dài. */}
      {(mode === 'full' || mode === 'asks' || mode === 'compact') && (
        <div style={{ flex: 1, display: 'flex', flexDirection: 'column-reverse', overflowY: 'auto' }}>
          {showAsks.map((level, i) => row(level, `ask-${i}`, false))}
        </div>
      )}

      {/* 07-28: giá khớp giữa + mũi tên hướng tick (SACT matched-price). */}
      <div
        style={{
          padding: '5px 10px',
          borderTop: '1px solid var(--hairline-on-dark)',
          borderBottom: '1px solid var(--hairline-on-dark)',
          backgroundColor: 'var(--surface-elevated-dark)',
          display: 'flex',
          justifyContent: 'center',
          alignItems: 'center',
          gap: '6px',
          fontSize: '11px',
        }}
      >
        <span
          style={{
            fontSize: '13px',
            fontWeight: 700,
            color: tickDir === 'down' ? 'var(--trading-down)' : tickDir === 'up' ? 'var(--trading-up)' : 'var(--text-on-dark)',
          }}
          className="tabular-nums"
        >
          {midLabel !== null ? midLabel.toFixed(priceDecimals) : '---'}
        </span>
        {tickDir !== 'flat' && midLabel !== null && (
          <span style={{ color: tickDir === 'up' ? 'var(--trading-up)' : 'var(--trading-down)', fontSize: '11px' }}>
            {tickDir === 'up' ? '▲' : '▼'}
          </span>
        )}
      </div>

      {/* Bids (Mua - Green) — 07-27: render hết mảng + scroll như asks. */}
      {(mode === 'full' || mode === 'bids' || mode === 'compact') && (
        <div style={{ flex: 1, overflowY: 'auto' }}>
          {showBids.map((level, i) => row(level, `bid-${i}`, true))}
        </div>
      )}

      {/* 07-28: thanh % bid/offer (SACT container-total). Ẩn khi chưa có size
          thật (mock quantity 0 cả 2 bên → 50/50 là khẳng định sai nên ẩn). */}
      {grandTotal > 0 && (
        <div style={{ display: 'flex', alignItems: 'center', gap: '6px', padding: '4px 10px', borderTop: '1px solid var(--hairline-on-dark)', fontSize: '10px' }}>
          <span style={{ color: 'var(--trading-up)' }} className="tabular-nums">{bidPct.toFixed(0)}%</span>
          <div style={{ flex: 1, display: 'flex', height: '5px', borderRadius: '2px', overflow: 'hidden', backgroundColor: 'rgba(246, 70, 93, 0.35)' }}>
            <div style={{ width: `${bidPct}%`, backgroundColor: 'var(--trading-up)' }} />
          </div>
          <span style={{ color: 'var(--trading-down)' }} className="tabular-nums">{(100 - bidPct).toFixed(0)}%</span>
        </div>
      )}
    </div>
  );
};
