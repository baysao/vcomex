/**
 * 16-19 — Right sidebar loại dca-futures: 2 tabs Phổ biến (list tĩnh theo ảnh)
 * và Thủ công (form LONG/SHORT theo ảnh). Không POST backend.
 */
'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { createBot, botAction } from '@/lib/tradingBotsApi';
import { AuthApiError } from '@/lib/authApi';
import { useAuth } from '@/context/AuthContext';

type Tab = 'popular' | 'manual';

const POPULAR = [
  { symbol: 'PENGUSDT', dir: 'Short', lev: '10x', followers: 0, pnl: 677.51, roi: 175.23, runtime: '2ngày 16giờ…', mdd: 51.95, up: true },
  { symbol: 'SUIUSDT', dir: 'Short', lev: '10x', followers: 2, pnl: 173.70, roi: 22.50, runtime: '6ngày 6giờ 15phút', mdd: 25.08, up: false },
  { symbol: 'HYPEUSDT', dir: 'Long', lev: '10x', followers: 0, pnl: 170.61, roi: 20.26, runtime: '6ngày 20giờ…', mdd: 23.28, up: true },
];

function Sparkline({ up }: { up: boolean }) {
  const pts = up ? '0,24 20,22 40,20 60,14 80,16 100,6' : '0,10 20,14 40,12 60,20 100,16';
  return (
    <svg width={100} height={28} aria-hidden>
      <polyline points={pts} fill="none"
        stroke={up ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)'} strokeWidth={1.5} />
    </svg>
  );
}

export function DcaSidebar({ symbol }: { symbol: string }) {
  const { activeSubAccount } = useAuth();
  const [tab, setTab] = useState<Tab>('manual');
  const [side, setSide] = useState<'long' | 'short'>('long');
  const [stepDown, setStepDown] = useState('0,5');
  const [profit, setProfit] = useState('1');
  const [leverage, setLeverage] = useState('10x');
  const [baseMargin, setBaseMargin] = useState('12,40');
  const [dcaMargin, setDcaMargin] = useState('12,26');
  const [maxOrders, setMaxOrders] = useState('8');
  const [autoMargin, setAutoMargin] = useState(false);
  const [advanced, setAdvanced] = useState(false);
  const [errors, setErrors] = useState<string[]>([]);
  const [toast, setToast] = useState('');

  const muted: React.CSSProperties = { fontSize: 11, color: 'var(--text-muted, #707a8a)' };
  const input: React.CSSProperties = {
    width: '100%', padding: '8px 10px', borderRadius: 8, fontSize: 13,
    border: '1px solid rgba(255,255,255,0.15)', background: 'transparent', color: 'inherit',
    fontVariantNumeric: 'tabular-nums', boxSizing: 'border-box',
  };
  const row: React.CSSProperties = { display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 };

  const reset = () => {
    setStepDown('0,5'); setProfit('1'); setBaseMargin('12,40'); setDcaMargin('12,26');
    setMaxOrders('8'); setAutoMargin(false); setErrors([]); setToast('');
  };

  const submit = () => {
    const errs: string[] = [];
    const num = (s: string) => parseFloat(s.replace(',', '.'));
    if (!(num(stepDown) > 0)) errs.push('Các bước giảm giá phải > 0 %.');
    if (!(num(profit) > 0)) errs.push('Mức chốt lời mỗi vòng phải > 0 %.');
    if (!(num(baseMargin) > 0)) errs.push('Mức ký quỹ lệnh cơ sở phải > 0.');
    if (!(num(dcaMargin) > 0)) errs.push('Ký quỹ lệnh DCA phải > 0.');
    const mo = parseInt(maxOrders, 10);
    if (!(mo >= 1 && mo <= 100)) errs.push('Số lệnh DCA tối đa phải trong 1–100.');
    setErrors(errs);
    if (errs.length > 0) { setToast(''); return; }
    const subNo = activeSubAccount?.subAccountNo ?? '';
    if (!subNo) { setErrors(['Chưa chọn tiểu khoản giao dịch.']); return; }
    // Cộng chuỗi thập phân chính xác (base + dca×max), tránh float.
    const toCents = (s: string) => Math.round(parseFloat(s.replace(',', '.')) * 100);
    const total = ((toCents(baseMargin) + toCents(dcaMargin) * mo) / 100).toFixed(2);
    const norm = (s: string) => s.replace(',', '.').trim();
    setToast('Đang tạo bot paper…');
    createBot({
      sub_account_no: subNo, type: 'dca-futures', symbol,
      direction: side === 'long' ? 'LONG' : 'SHORT',
      leverage_x: parseInt(leverage, 10) || 10,
      params: {
        side: side === 'long' ? 'LONG' : 'SHORT', stepDownPct: norm(stepDown),
        profitPct: norm(profit), leverageX: parseInt(leverage, 10) || 10,
        baseMargin: norm(baseMargin), dcaMargin: norm(dcaMargin),
        maxOrders: mo, autoMargin,
      },
      capital: total, call_pin: '',
    }).then((b) => botAction(b.id, 'start', subNo)
    ).then((b) => {
      setToast(`Đã tạo bot ${b.id} (paper) — xem ở Bot của tôi.`);
    }).catch((e) => {
      setToast('');
      setErrors([e instanceof AuthApiError ? e.message : 'Không tạo được bot.']);
    });
  };

  return (
    <div style={{ fontSize: 13 }}>
      <div style={{ display: 'flex', gap: 16, borderBottom: '1px solid rgba(255,255,255,0.08)', marginBottom: 12 }}>
        {(['popular', 'manual'] as const).map((t) => (
          <button
            key={t}
            onClick={() => { setTab(t); setToast(''); }}
            style={{
              padding: '8px 2px', fontSize: 13, background: 'none', cursor: 'pointer',
              border: 'none', borderBottom: tab === t ? '2px solid var(--primary, #fcd535)' : '2px solid transparent',
              color: 'var(--text-body, #eaecef)', fontWeight: tab === t ? 700 : 400,
            }}
          >
            {t === 'popular' ? 'Phổ biến' : 'Thủ công'}
          </button>
        ))}
      </div>

      {tab === 'popular' && (
        <div>
          <div style={{ ...row, marginBottom: 8 }}>
            <span style={muted}>Top PNL ▾ &nbsp; Mã ▾</span>
            <span style={muted}>⧩</span>
          </div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            {POPULAR.map((b) => (
              <article key={b.symbol} style={{ borderBottom: '1px solid rgba(255,255,255,0.08)', paddingBottom: 12 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <div>
                    <div style={{ fontWeight: 700 }}>{b.symbol.replace('USDT', '/U')}</div>
                    <div style={muted}>Vĩnh cửu | {b.dir} {b.lev} | 👥{b.followers}</div>
                  </div>
                  <Link href="/copy-trading" style={{ background: 'var(--primary, #fcd535)', color: 'var(--on-primary, #181a20)', borderRadius: 6, padding: '6px 12px', fontSize: 12, fontWeight: 700, textDecoration: 'none' }}>
                    Sao chép
                  </Link>
                </div>
                <div style={muted}>PNL (USD)</div>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <strong style={{ fontSize: 18, color: 'var(--trading-up, #0ecb81)', fontVariantNumeric: 'tabular-nums' }}>
                    +{b.pnl.toLocaleString('vi-VN', { minimumFractionDigits: 2 })}
                  </strong>
                  <Sparkline up={b.up} />
                </div>
                <div style={{ display: 'flex', fontSize: 11, fontVariantNumeric: 'tabular-nums' }}>
                  <span style={{ flex: 1 }}>ROI<br />+{b.roi.toLocaleString('vi-VN')}%</span>
                  <span style={{ flex: 1 }}>Thời gian hoạt động<br />{b.runtime}</span>
                  <span style={{ flex: 1, textAlign: 'right' }}>MDD trong 7 ngày<br />{b.mdd.toLocaleString('vi-VN')}%</span>
                </div>
              </article>
            ))}
          </div>
        </div>
      )}

      {tab === 'manual' && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
          <div style={{ display: 'flex', borderRadius: 8, overflow: 'hidden', border: '1px solid rgba(255,255,255,0.15)' }}>
            {(['long', 'short'] as const).map((s) => (
              <button
                key={s}
                onClick={() => setSide(s)}
                style={{
                  flex: 1, padding: 10, border: 'none', cursor: 'pointer', fontWeight: 700, fontSize: 13,
                  background: side === s
                    ? s === 'long' ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)'
                    : 'transparent',
                  color: side === s ? '#fff' : 'var(--text-muted, #707a8a)',
                }}
              >
                {s === 'long' ? 'LONG' : 'SHORT'}
              </button>
            ))}
          </div>

          <div style={row}>
            <strong>Đặt giá</strong>
            <button onClick={reset} style={{ background: 'none', border: 'none', color: 'var(--text-muted, #707a8a)', cursor: 'pointer', fontSize: 12 }}>🗑 Xoá tất cả</button>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <input aria-label="Các bước giảm giá" value={stepDown} onChange={(e) => setStepDown(e.target.value)} style={input} inputMode="decimal" />
            <span style={{ ...muted, whiteSpace: 'nowrap' }}>0,5 %</span>
          </div>
          <div style={{ ...muted }}>Các bước giảm giá</div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <input aria-label="Mức chốt lời mỗi vòng" value={profit} onChange={(e) => setProfit(e.target.value)} style={input} inputMode="decimal" />
            <span style={{ ...muted, whiteSpace: 'nowrap' }}>1 %</span>
          </div>
          <div style={{ ...muted }}>Mức chốt lời mỗi vòng</div>

          <div style={row}>
            <strong>Số tiền đầu tư</strong>
            <select aria-label="Đòn bẩy" value={leverage} onChange={(e) => setLeverage(e.target.value)} style={{ background: 'transparent', color: 'inherit', border: 'none', fontSize: 13, cursor: 'pointer' }}>
              <option>5x</option><option>10x</option><option>20x</option>
            </select>
          </div>
          <div>
            <div style={{ ...muted }}>Mức ký quỹ lệnh cơ …</div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <input aria-label="Mức ký quỹ lệnh cơ sở" value={baseMargin} onChange={(e) => setBaseMargin(e.target.value)} style={input} inputMode="decimal" />
              <span style={{ ...muted, whiteSpace: 'nowrap' }}>≥ 12,40 USDT</span>
            </div>
          </div>
          <div>
            <div style={{ ...muted }}>Ký quỹ lệnh DCA</div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <input aria-label="Ký quỹ lệnh DCA" value={dcaMargin} onChange={(e) => setDcaMargin(e.target.value)} style={input} inputMode="decimal" />
              <span style={{ ...muted, whiteSpace: 'nowrap' }}>≥ 12,26 USDT</span>
            </div>
          </div>
          <div>
            <div style={{ ...muted }}>Số lệnh DCA tối đa</div>
            <input aria-label="Số lệnh DCA tối đa" value={maxOrders} onChange={(e) => setMaxOrders(e.target.value)} style={input} inputMode="numeric" />
          </div>

          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
            <span>Mức ký quỹ đầu tư<br /><span style={muted}>Khả dụng</span><br /><span style={muted}>Giá thanh lý Giá</span></span>
            <span style={{ textAlign: 'right' }}>--<br /><span style={muted}>0,00 USDT ➕</span><br /><span style={muted}>--</span></span>
          </div>

          <label style={{ display: 'flex', gap: 8, alignItems: 'center', cursor: 'pointer' }}>
            <input type="checkbox" checked={autoMargin} onChange={(e) => setAutoMargin(e.target.checked)} />
            Tự động tăng ký quỹ
          </label>

          <button onClick={() => setAdvanced((a) => !a)} style={{ background: 'none', border: 'none', color: 'inherit', cursor: 'pointer', fontSize: 13, fontWeight: 700, textAlign: 'left', padding: 0 }}>
            Nâng cao (tùy chọn) {advanced ? '▴' : '▾'}
          </button>
          {advanced && <p style={muted}>Chưa có tùy chọn nâng cao.</p>}

          {errors.length > 0 && (
            <ul style={{ color: 'var(--trading-down, #f6465d)', fontSize: 12, margin: 0, paddingLeft: 16 }}>
              {errors.map((e) => <li key={e}>{e}</li>)}
            </ul>
          )}
          {toast && <p style={{ color: 'var(--primary, #fcd535)', fontSize: 12 }}>{toast}</p>}
          <button onClick={submit} style={{ background: 'var(--primary, #fcd535)', color: 'var(--on-primary, #181a20)', border: 'none', borderRadius: 8, padding: 12, fontWeight: 700, cursor: 'pointer', fontSize: 14 }}>
            Ký Điều khoản
          </button>
        </div>
      )}
    </div>
  );
}
