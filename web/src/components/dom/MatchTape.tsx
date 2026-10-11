'use client';

import React from 'react';
import type { TradeTickView } from '@/lib/marketApi';

interface MatchTapeProps {
  ticks: TradeTickView[];
}

// 07-28: khối "Lịch sử khớp lệnh" khớp SACT (tabs + bảng Thời gian/Giá/+/-/KL).
// Tab "Khối lượng khớp" tổng hợp đơn giản từ cùng data tape (không endpoint
// riêng — đúng scope plan). Rỗng ⇒ hiện placeholder, KHÔNG bịa dòng.
export const MatchTape: React.FC<MatchTapeProps> = ({ ticks }) => {
  const [tab, setTab] = React.useState<'trades' | 'volume'>('trades');

  const fmtTime = (unix: number): string => {
    if (unix <= 0) return '--:--:--';
    const d = new Date(unix * 1000);
    const p = (n: number) => String(n).padStart(2, '0');
    return `${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`;
  };
  const decimalsOf = (v: number): number => {
    const s = String(v);
    const dot = s.indexOf('.');
    return dot < 0 ? 0 : Math.min(6, s.length - dot - 1);
  };
  const priceDecimals = Math.max(2, ...ticks.map((t) => decimalsOf(t.price)));

  // Tab volume: gộp KL theo side từ cùng data (up/down/flat).
  const volBySide = ticks.reduce(
    (acc, t) => {
      acc[t.side] += t.size;
      return acc;
    },
    { up: 0, down: 0, flat: 0 } as Record<'up' | 'down' | 'flat', number>
  );

  return (
    <div style={{ display: 'flex', flexDirection: 'column', minHeight: 0 }}>
      {/* Tabs */}
      <div style={{ display: 'flex', gap: '12px', padding: '4px 10px', borderBottom: '1px solid var(--hairline-on-dark)' }}>
        {(['trades', 'volume'] as const).map((k) => (
          <button
            key={k}
            onClick={() => setTab(k)}
            style={{
              fontSize: '11px',
              fontWeight: tab === k ? 700 : 400,
              color: tab === k ? 'var(--text-body)' : 'var(--text-muted)',
              background: 'none',
              border: 'none',
              borderBottom: tab === k ? '2px solid var(--text-body)' : '2px solid transparent',
              padding: '2px 0',
              cursor: 'pointer',
            }}
          >
            {k === 'trades' ? 'Lịch sử khớp lệnh' : 'Khối lượng khớp'}
          </button>
        ))}
      </div>

      {tab === 'trades' ? (
        <>
          <div
            style={{
              display: 'grid',
              gridTemplateColumns: '1fr 1fr 1fr 1fr',
              padding: '4px 10px',
              fontSize: '11px',
              color: 'var(--text-muted)',
              borderBottom: '1px solid var(--hairline-on-dark)',
            }}
          >
            <div>Thời gian</div>
            <div style={{ textAlign: 'center' }}>Giá</div>
            <div style={{ textAlign: 'right' }}>+/−</div>
            <div style={{ textAlign: 'right' }}>KL</div>
          </div>
          <div style={{ overflowY: 'auto', maxHeight: '220px' }}>
            {ticks.length === 0 && (
              <div style={{ padding: '8px 10px', fontSize: '11px', color: 'var(--text-muted)' }}>
                Chưa có lịch sử khớp lệnh cho mã này.
              </div>
            )}
            {ticks.map((t, i) => {
              const color = t.side === 'up' ? 'var(--trading-up)' : t.side === 'down' ? 'var(--trading-down)' : 'var(--text-muted)';
              return (
                <div
                  // Tape prepend realtime có thể trùng giá/size — key theo index
                  // (thứ tự newest-first ổn định như book 07-27).
                  key={`tick-${i}`}
                  style={{
                    display: 'grid',
                    gridTemplateColumns: '1fr 1fr 1fr 1fr',
                    padding: '3px 10px',
                    fontSize: '11.5px',
                  }}
                >
                  <div style={{ color: 'var(--text-muted)' }} className="tabular-nums">{fmtTime(t.time)}</div>
                  <div style={{ textAlign: 'center', color, fontWeight: 600 }} className="tabular-nums">
                    {t.price.toFixed(priceDecimals)}
                  </div>
                  <div style={{ textAlign: 'right', color }} className="tabular-nums">
                    {t.change > 0 ? `+${t.change}` : `${t.change}`}
                  </div>
                  <div style={{ textAlign: 'right', color: 'var(--text-body)' }} className="tabular-nums">{t.size}</div>
                </div>
              );
            })}
          </div>
        </>
      ) : (
        <div style={{ display: 'flex', gap: '12px', padding: '8px 10px', fontSize: '11.5px' }}>
          <span style={{ color: 'var(--trading-up)' }} className="tabular-nums">Mua: {volBySide.up}</span>
          <span style={{ color: 'var(--trading-down)' }} className="tabular-nums">Bán: {volBySide.down}</span>
          <span style={{ color: 'var(--text-muted)' }} className="tabular-nums">Tham chiếu: {volBySide.flat}</span>
        </div>
      )}
    </div>
  );
};
