/**
 * 16-19 — Right sidebar loại futures-grid: 3 tabs AI / Phổ Biến / Thủ Công.
 * AI params tĩnh theo ảnh; Phổ Biến tái dùng BOT_LISTINGS; Thủ Công validate + toast.
 */
'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { BOT_LISTINGS, fmtUsd } from '@/lib/tradingBots';
import { createBot, botAction } from '@/lib/tradingBotsApi';
import { AuthApiError } from '@/lib/authApi';
import { useAuth } from '@/context/AuthContext';

type Tab = 'ai' | 'popular' | 'manual';

const AI_BLOCKS = [
  {
    title: 'Đi ngang ngắn hạn', range: '3 đến 7 ngày',
    price: '79.446,72 – 83.396,89', grids: 13, profit: '0,16% – 0,18%',
  },
  {
    title: 'Đi ngang ngắn hạn đến trung hạn', range: '7 đến 30 ngày',
    price: '73.634,08 – 83.645,96', grids: 37, profit: '0,16% – 0,18%',
  },
];

function Sparkline({ values }: { values: number[] }) {
  const w = 100;
  const h = 28;
  if (values.length < 2) return null;
  const min = Math.min(...values);
  const max = Math.max(...values);
  const span = max - min || 1;
  const pts = values
    .map((v, i) => `${((i / (values.length - 1)) * w).toFixed(1)},${(h - 2 - ((v - min) / span) * (h - 4)).toFixed(1)}`)
    .join(' ');
  const up = values[values.length - 1] >= values[0];
  return (
    <svg width={w} height={h} aria-hidden>
      <polyline points={pts} fill="none"
        stroke={up ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)'} strokeWidth={1.5} />
    </svg>
  );
}

export function FuturesGridSidebar({ lastPrice, symbol }: { lastPrice: number | null; symbol: string }) {
  const { activeSubAccount } = useAuth();
  const [tab, setTab] = useState<Tab>('ai');
  const [low, setLow] = useState('');
  const [high, setHigh] = useState('');
  const [grids, setGrids] = useState('2–500');
  const [amount, setAmount] = useState('');
  const [trailing, setTrailing] = useState(false);
  const [activate, setActivate] = useState(false);
  const [tpsl, setTpsl] = useState(false);
  const [sellAll, setSellAll] = useState(true);
  const [errors, setErrors] = useState<string[]>([]);
  const [toast, setToast] = useState('');

  const muted: React.CSSProperties = { fontSize: 11, color: 'var(--text-muted, #707a8a)' };
  const input: React.CSSProperties = {
    width: '100%', padding: '8px 10px', borderRadius: 8, fontSize: 13,
    border: '1px solid rgba(255,255,255,0.15)', background: 'transparent', color: 'inherit',
    fontVariantNumeric: 'tabular-nums',
  };

  const autofill = () => {
    if (lastPrice === null || lastPrice <= 0) {
      setErrors(['Chưa có giá live để tự động điền.']);
      return;
    }
    setLow((lastPrice * 0.98).toFixed(2));
    setHigh((lastPrice * 1.02).toFixed(2));
    setErrors([]);
  };

  const submit = () => {
    const errs: string[] = [];
    const lo = parseFloat(low.replace(',', '.'));
    const hi = parseFloat(high.replace(',', '.'));
    const g = parseInt(grids.replace(/\D/g, ''), 10);
    const amt = parseFloat(amount.replace(',', '.'));
    if (!(lo > 0) || !(hi > 0) || !(lo < hi)) errs.push('Khung giá: cần Sàn < Trần, cả hai > 0.');
    if (!(g >= 2 && g <= 500)) errs.push('Số lượng lưới phải trong 2–500.');
    if (!(amt > 0)) errs.push('Đầu tư phải > 0 USDT.');
    setErrors(errs);
    if (errs.length > 0) { setToast(''); return; }
    const subNo = activeSubAccount?.subAccountNo ?? '';
    if (!subNo) { setErrors(['Chưa chọn tiểu khoản giao dịch.']); return; }
    const norm = (s: string) => s.replace(',', '.').trim();
    setToast('Đang tạo bot paper…');
    createBot({
      sub_account_no: subNo, type: 'futures-grid', symbol,
      direction: 'Neutral', leverage_x: 5,
      params: {
        lower: norm(low), upper: norm(high), n: g, arithmetic: true,
        capital: norm(amount), trailingUp: trailing,
        takeProfitPct: '0', stopLossPct: '0', sellAllAtStop: sellAll,
      },
      capital: norm(amount), call_pin: '',
    }).then((b) => botAction(b.id, 'start', subNo, lastPrice !== null && lastPrice > 0 ? lastPrice.toFixed(2) : '')
    ).then((b) => {
      setToast(`Đã tạo bot ${b.id} (paper) — xem ở Bot của tôi.`);
    }).catch((e) => {
      setToast('');
      setErrors([e instanceof AuthApiError ? e.message : 'Không tạo được bot.']);
    });
  };

  const popular = BOT_LISTINGS.filter((b) => b.market === 'futures');

  return (
    <div>
      <div style={{ display: 'flex', gap: 16, borderBottom: '1px solid rgba(255,255,255,0.08)', marginBottom: 12 }}>
        {(['ai', 'popular', 'manual'] as const).map((t) => (
          <button
            key={t}
            onClick={() => { setTab(t); setToast(''); }}
            style={{
              padding: '8px 2px', fontSize: 13, background: 'none', cursor: 'pointer',
              border: 'none', borderBottom: tab === t ? '2px solid var(--primary, #fcd535)' : '2px solid transparent',
              color: 'var(--text-body, #eaecef)', fontWeight: tab === t ? 700 : 400,
            }}
          >
            {t === 'ai' ? 'AI' : t === 'popular' ? 'Phổ Biến' : 'Thủ Công'}
          </button>
        ))}
      </div>

      {tab === 'ai' && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
          {AI_BLOCKS.map((b) => (
            <section key={b.title}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <strong style={{ fontSize: 13 }}>{b.title}</strong>
                <Link href="/copy-trading" style={{ background: 'var(--primary, #fcd535)', color: 'var(--on-primary, #181a20)', borderRadius: 6, padding: '6px 12px', fontSize: 12, fontWeight: 700, textDecoration: 'none' }}>
                  Sao chép
                </Link>
              </div>
              <div style={{ ...muted, background: 'rgba(255,255,255,0.08)', borderRadius: 4, padding: '2px 6px', display: 'inline-block', margin: '4px 0' }}>{b.range}</div>
              <dl style={{ fontSize: 12, margin: 0, display: 'flex', flexDirection: 'column', gap: 4, fontVariantNumeric: 'tabular-nums' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between' }}><dt style={muted}>Vùng giá (USDT)</dt><dd style={{ margin: 0 }}>{b.price}</dd></div>
                <div style={{ display: 'flex', justifyContent: 'space-between' }}><dt style={muted}>Số lượng lưới</dt><dd style={{ margin: 0 }}>{b.grids}</dd></div>
                <div style={{ display: 'flex', justifyContent: 'space-between' }}><dt style={muted}>Lợi nhuận/Lưới (Đã khấu trừ phí)</dt><dd style={{ margin: 0 }}>{b.profit}</dd></div>
              </dl>
              <button onClick={() => setTab('manual')} style={{ background: 'none', border: 'none', color: 'var(--primary, #fcd535)', cursor: 'pointer', fontSize: 12, padding: '4px 0' }}>
                Tùy chỉnh thông số
              </button>
            </section>
          ))}
        </div>
      )}

      {tab === 'popular' && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
          {popular.map((b) => (
            <article key={b.id} style={{ borderBottom: '1px solid rgba(255,255,255,0.08)', paddingBottom: 12 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div>
                  <div style={{ fontWeight: 700, fontSize: 13 }}>{b.symbol.replace('USDT', '/U')}</div>
                  <div style={muted}>Trailing Up | 👥{b.followers}</div>
                </div>
                <Link href="/copy-trading" style={{ background: 'var(--primary, #fcd535)', color: 'var(--on-primary, #181a20)', borderRadius: 6, padding: '6px 12px', fontSize: 12, fontWeight: 700, textDecoration: 'none' }}>
                  Sao chép
                </Link>
              </div>
              <div style={muted}>PNL (USD)</div>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <strong style={{ fontSize: 18, color: 'var(--trading-up, #0ecb81)', fontVariantNumeric: 'tabular-nums' }}>{fmtUsd(b.pnlUsd)}</strong>
                <Sparkline values={b.spark} />
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 11, fontVariantNumeric: 'tabular-nums' }}>
                <span>ROI +{b.roiPct.toLocaleString('vi-VN')}%</span>
                <span style={muted}>{b.runtimeLabel}</span>
                <span style={muted}>{b.minInvestUsdt.toLocaleString('vi-VN')} U</span>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 11 }}>
                <span style={muted}>Khớp {b.winTradesLabel}</span>
                <span style={muted}>MDD {b.mdd7dPct.toLocaleString('vi-VN')}%</span>
              </div>
            </article>
          ))}
        </div>
      )}

      {tab === 'manual' && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 10, fontSize: 13 }}>
          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 4 }}>
              <strong>1. Khung giá</strong>
              <button onClick={autofill} style={{ background: 'none', border: 'none', color: 'var(--primary, #fcd535)', cursor: 'pointer', fontSize: 12 }}>✎ Tự động điền</button>
            </div>
            <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
              <input aria-label="Giá sàn" placeholder="Sàn" value={low} onChange={(e) => setLow(e.target.value)} style={input} inputMode="decimal" />
              <span style={muted}>–</span>
              <input aria-label="Giá trần" placeholder="Trần" value={high} onChange={(e) => setHigh(e.target.value)} style={input} inputMode="decimal" />
            </div>
          </div>
          <div>
            <strong>2. Số lượng lưới (2–500)</strong>
            <div style={{ display: 'flex', gap: 8, marginTop: 4 }}>
              <input aria-label="Số lượng lưới" value={grids} onChange={(e) => setGrids(e.target.value)} style={input} inputMode="numeric" />
              <select aria-label="Kiểu lưới" style={{ ...input, width: 110 }}>
                <option>Số học</option>
                <option>Hình học</option>
              </select>
            </div>
            <div style={{ display: 'flex', justifyContent: 'space-between', ...muted, marginTop: 2 }}>
              <span>Lợi nhuận/Lưới (Đã khấu trừ phí)</span><span>--</span>
            </div>
          </div>
          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
              <strong>3. Đầu tư</strong><span style={muted}>USDT ▾</span>
            </div>
            <input aria-label="Số tiền đầu tư" placeholder="USDT" value={amount} onChange={(e) => setAmount(e.target.value)} style={input} inputMode="decimal" />
            <div style={{ display: 'flex', justifyContent: 'space-between', ...muted, marginTop: 2 }}>
              <span>Khả dụng ▾</span><span>0,00 USDT ➕</span>
            </div>
          </div>
          <div>
            <strong>Nâng cao (tùy chọn)</strong>
            {([
              ['Trailing Up', trailing, setTrailing],
              ['Kích hoạt lưới', activate, setActivate],
              ['TP/SL', tpsl, setTpsl],
              ['Bán tất cả BTC ở điểm dừng', sellAll, setSellAll],
            ] as const).map(([label, val, set]) => (
              <label key={label} style={{ display: 'flex', gap: 8, alignItems: 'center', padding: '4px 0', cursor: 'pointer' }}>
                <input type="checkbox" checked={val} onChange={(e) => set(e.target.checked)} />
                {label}
              </label>
            ))}
          </div>
          {errors.length > 0 && (
            <ul style={{ color: 'var(--trading-down, #f6465d)', fontSize: 12, margin: 0, paddingLeft: 16 }}>
              {errors.map((e) => <li key={e}>{e}</li>)}
            </ul>
          )}
          {toast && <p style={{ color: 'var(--primary, #fcd535)', fontSize: 12 }}>{toast}</p>}
          <button onClick={submit} style={{ background: 'var(--primary, #fcd535)', color: 'var(--on-primary, #181a20)', border: 'none', borderRadius: 8, padding: 12, fontWeight: 700, cursor: 'pointer', fontSize: 14 }}>
            Tạo
          </button>
        </div>
      )}
    </div>
  );
}
