/**
 * 16-06/16-14 — Copy-trade discovery: 4 sections rank metric thật + cards
 * sparkline + FAQ (mẫu Binance, số 100% từ engine 16-13, PNL đơn vị ĐIỂM).
 */
'use client';

import React, { useCallback, useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import { useAuth } from '@/context/AuthContext';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import { fetchLeaderboard, parseSpark, numOf, CopyMaster } from '@/lib/copyApi';
import { AuthApiError } from '@/lib/authApi';
import { Copy as CopyIcon, Users } from 'lucide-react';
import { CopySetupModal } from '@/components/copy/CopySetupModal';

type LoadStatus = 'idle' | 'loading' | 'error';

// Sparkline SVG từ points (hình học only — xem parseSpark).
function Sparkline({ values }: { values: number[] }) {
  if (values.length === 0) {
    return <p style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>Chưa đủ lịch sử</p>;
  }
  const w = 100;
  const h = 28;
  if (values.length === 1) {
    return (
      <svg width={w} height={h} aria-hidden>
        <line x1={0} y1={h / 2} x2={w} y2={h / 2} stroke="var(--trading-up, #0ecb81)" strokeWidth={1.5} />
      </svg>
    );
  }
  const min = Math.min(...values);
  const max = Math.max(...values);
  const span = max - min || 1;
  const pts = values.map((v, i) =>
    `${((i / (values.length - 1)) * w).toFixed(1)},${(h - 2 - ((v - min) / span) * (h - 4)).toFixed(1)}`,
  ).join(' ');
  const up = values[values.length - 1] >= values[0];
  return (
    <svg width={w} height={h} aria-hidden>
      <polyline points={pts} fill="none"
        stroke={up ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)'}
        strokeWidth={1.5} />
    </svg>
  );
}

const FAQS: { q: string; a: string }[] = [
  { q: 'Sao chép giao dịch là gì?', a: 'Lệnh của master fill thì hệ thống nở ra lệnh tương ứng cho follower theo tỉ lệ (RATIO) hoặc số tiền cố định (FIXED). Paper-only: lệnh follower không ra sàn thật.' },
  { q: 'RATIO và FIXED khác nhau thế nào?', a: 'RATIO nhân lots master theo tỉ lệ equity của bạn; FIXED đặt đúng số tiền bạn khai mỗi lệnh master. Cả hai làm tròn xuống theo lot-step.' },
  { q: 'Giá trượt thì sao?', a: 'Fill follower lệch quá max_slippage_bps thì leg đó bị skip (không đuổi giá). Skip 3 lần liên tiếp thì tự pause bản sao và báo.' },
  { q: 'CSL là gì?', a: 'Copy Stop-Loss: equity bản sao rơi quá csl% dưới HWM thì flatten toàn bộ legs và detach (không mở mới). 0 = tắt.' },
  { q: 'Chia lợi nhuận tính thế nào?', a: 'HWM 10% chỉ-khi-lãi, trần 30% (mức hệ thống 16-05, không cấu hình theo master).' },
  { q: 'Master Riêng tư là gì?', a: 'Giấu khỏi discovery; follower bám trực tiếp bằng mã master (mã chính là lời mời).' },
];

type TabId = 'points' | 'winrate' | 'followers' | 'aum';

const TABS: { id: TabId; title: string }[] = [
  { id: 'points', title: 'Điểm realized cao' },
  { id: 'winrate', title: 'Win-rate cao' },
  { id: 'followers', title: 'Sao chép nhiều nhất' },
  { id: 'aum', title: 'AUM lớn nhất' },
];

export default function CopyTradingPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const { activeSubAccount } = useAuth();
  const [masters, setMasters] = useState<CopyMaster[]>([]);
  const [status, setStatus] = useState<LoadStatus>('idle');
  const [error, setError] = useState<string>('');
  const [symbolFilter, setSymbolFilter] = useState<string>('');
  const [selected, setSelected] = useState<CopyMaster | null>(null);
  const [modalOpen, setModalOpen] = useState<boolean>(false);
  const [toast, setToast] = useState<string>('');
  const [faqOpen, setFaqOpen] = useState<number | null>(null);
  const [activeTab, setActiveTab] = useState<TabId>('points');

  const load = useCallback(async () => {
    setStatus('loading');
    setError('');
    try {
      setMasters(await fetchLeaderboard());
      setStatus('idle');
    } catch (e) {
      setError(e instanceof AuthApiError ? e.message : 'Không rõ nguyên do');
      setStatus('error');
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const symbols = useMemo(
    () => Array.from(new Set(masters.map((m) => m.symbol))).sort(),
    [masters],
  );

  const pool = useMemo(
    () => (symbolFilter ? masters.filter((m) => m.symbol === symbolFilter) : masters),
    [masters, symbolFilter],
  );

  const top = useMemo(() => {
    const by = (f: (m: CopyMaster) => number) => [...pool].sort((a, b) => f(b) - f(a)).slice(0, 4);
    return {
      points: by((m) => numOf(m.realized_points_30d)),
      winrate: by((m) => numOf(m.win_rate_30d)).filter((m) => (m.legs_30d ?? 0) > 0),
      followers: by((m) => m.followers ?? 0),
      aum: by((m) => numOf(m.aum)),
    };
  }, [pool]);

  const openSubscribe = (m: CopyMaster) => {
    setSelected(m);
    setToast('');
    setModalOpen(true);
  };

  const card = (m: CopyMaster, secKey?: string) => {
    const name = m.nickname || m.master_id;
    return (
      <div key={m.master_id} className="panel-card" style={{ padding: 12, display: 'flex', flexDirection: 'column', gap: 8, minWidth: 0 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <span style={{
            width: 32, height: 32, borderRadius: '50%', flexShrink: 0,
            background: 'var(--hairline-on-dark, #2b3139)', color: 'var(--primary, #fcd535)',
            display: 'flex', alignItems: 'center', justifyContent: 'center', fontWeight: 700, fontSize: 14,
          }}>
            {(name.trim()[0] || '?').toUpperCase()}
          </span>
          <div style={{ minWidth: 0 }}>
            <button
              type="button"
              onClick={() => setSelected(selected?.master_id === m.master_id ? null : m)}
              aria-expanded={selected?.master_id === m.master_id}
              aria-controls={`master-panel-${secKey}-${m.master_id}`}
              title="Giới thiệu và trạng thái"
              style={{ display: 'block', width: '100%', margin: 0, padding: 0, background: 'none', border: 'none', color: 'inherit', font: 'inherit', textAlign: 'left', cursor: 'pointer', fontSize: 13, fontWeight: 700, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
            >
              {name}
            </button>
            <p style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>{m.symbol} · {m.followers ?? 0} sao chép</p>
          </div>
        </div>
        <Sparkline values={parseSpark(m.spark)} />
        <div style={{ fontSize: 12, fontVariantNumeric: 'tabular-nums', display: 'flex', flexDirection: 'column', gap: 2 }}>
          <p>Điểm 30D: <strong>{m.realized_points_30d ?? '—'}</strong></p>
          <p>Win-rate: {m.win_rate_30d ?? '—'}% · MDD: {m.mdd_points_30d ?? '—'} điểm</p>
          <p>AUM: {m.aum ?? '—'} · {m.active_days_30d ?? 0} ngày</p>
        </div>
        <div style={{ display: 'flex', gap: 8 }}>
          <Link
            href={`/copy-trading/lead-details/${encodeURIComponent(m.master_id)}`}
            style={{ flex: 1, background: 'transparent', border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 6, padding: '6px 0', color: 'inherit', fontSize: 12, textDecoration: 'none', textAlign: 'center', cursor: 'pointer' }}
          >
            Chi tiết
          </Link>
          <button
            onClick={() => openSubscribe(m)}
            style={{ flex: 1, background: 'var(--primary, #fcd535)', color: '#181a20', border: 'none', borderRadius: 6, padding: '6px 0', fontSize: 12, fontWeight: 700, cursor: 'pointer' }}
          >
            <CopyIcon style={{ width: 12, height: 12, verticalAlign: -1 }} /> Sao chép
          </button>
        </div>
        {selected?.master_id === m.master_id && (
          <div id={`master-panel-${secKey}-${m.master_id}`} style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', display: 'flex', flexDirection: 'column', gap: 4 }}>
            <p>Strategy {m.strategy_id || '—'} · Trạng thái {m.status} · Score {m.score ?? '—'}.</p>
            {m.intro && <p>Giới thiệu: {m.intro.length > 200 ? m.intro.slice(0, 200) + '…' : m.intro}</p>}
            <Link href={`/copy-trading/copy-setting?masterId=${encodeURIComponent(m.master_id)}`} style={{ color: 'var(--primary, #fcd535)' }}>Cài đặt chi tiết →</Link>
          </div>
        )}
      </div>
    );
  };

  const section = (title: string, rows: CopyMaster[], emptyNote: string) => (
    <section style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
      <h2 style={{ fontSize: 15, fontWeight: 700 }}>{title}</h2>
      {rows.length === 0 ? (
        <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>{emptyNote}</p>
      ) : (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(260px, 1fr))', gap: 12 }}>
          {rows.map((m) => card(m, title.replace(/\s+/g, '-')))}
        </div>
      )}
    </section>
  );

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
          display: 'flex', alignItems: 'center', gap: 12,
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 16,
        }}>
          <Users style={{ width: 28, height: 28, color: 'var(--primary, #fcd535)' }} />
          <div style={{ flex: 1 }}>
            <h1 style={{ fontSize: 20, fontWeight: 700 }}>Sao Chép Giao Dịch (Copy Trade)</h1>
            <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
              Theo dõi master đã được duyệt — paper-only, PNL đơn vị điểm (chưa có hệ số quy tiền)
            </p>
          </div>
          <Link href="/copy-trading/be-leader" style={{ fontSize: 13, color: 'var(--primary, #fcd535)', whiteSpace: 'nowrap' }}>Trở thành Lead trader</Link>
          <Link href="/copy-trading/copy-management" style={{ fontSize: 13, color: 'var(--primary, #fcd535)', whiteSpace: 'nowrap' }}>Sao chép của tôi</Link>
        </div>

        {toast && (
          <p style={{ fontSize: 13, color: 'var(--trading-up, #0ecb81)' }}>{toast}</p>
        )}

        <div style={{ display: 'flex', gap: 8, alignItems: 'center', flexWrap: 'wrap' }}>
          <label style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
            Symbol{' '}
            <select
              value={symbolFilter}
              onChange={(e) => setSymbolFilter(e.target.value)}
              style={{ background: 'var(--canvas-dark, #0b0e11)', color: 'inherit', border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 6, padding: '6px 8px', fontSize: 13 }}
            >
              <option value="">Tất cả</option>
              {symbols.map((s) => (
                <option key={s} value={s}>{s}</option>
              ))}
            </select>
          </label>
          <button
            onClick={load}
            style={{ background: 'transparent', border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 6, padding: '6px 10px', color: 'inherit', fontSize: 12, cursor: 'pointer' }}
          >
            Tải lại
          </button>
        </div>
        <p style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>
          Xếp hạng bằng số thật 30 ngày; curve từ lúc deploy (không backfill).
        </p>

        {status === 'loading' && <p style={{ fontSize: 13 }}>Đang tải masters…</p>}
        {status === 'error' && (
          <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
            <p style={{ fontSize: 13, color: 'var(--trading-down, #f6465d)' }}>{error}</p>
            <button
              onClick={load}
              style={{ background: 'var(--primary, #fcd535)', color: '#181a20', border: 'none', borderRadius: 6, padding: '6px 12px', fontSize: 12, fontWeight: 700, cursor: 'pointer' }}
            >
              Thử lại
            </button>
          </div>
        )}
        {status === 'idle' && pool.length === 0 && (
          <p style={{ fontSize: 13, color: 'var(--text-muted, #707a8a)' }}>
            Chưa có master nào được duyệt — danh sách chỉ hiện master APPROVED.
          </p>
        )}
        {status === 'idle' && (
          <>
            <div role="tablist" aria-label="Xếp hạng copy trade" style={{ display: 'flex', gap: 16, borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
              {TABS.map((t) => (
                <button
                  key={t.id}
                  role="tab"
                  aria-selected={activeTab === t.id}
                  onClick={() => setActiveTab(t.id)}
                  style={{
                    background: 'transparent', border: 'none', cursor: 'pointer',
                    padding: '8px 4px', fontSize: 13, fontWeight: activeTab === t.id ? 700 : 400,
                    color: activeTab === t.id ? 'var(--primary, #fcd535)' : 'inherit',
                    borderBottom: activeTab === t.id ? '2px solid var(--primary, #fcd535)' : '2px solid transparent',
                    marginBottom: -1,
                  }}
                >
                  {t.title}
                </button>
              ))}
            </div>
            {activeTab === 'points' && section(TABS[0].title, top.points, 'Chưa có master nào.')}
            {activeTab === 'winrate' && section(TABS[1].title, top.winrate, 'Chưa đủ dữ liệu khớp lệnh.')}
            {activeTab === 'followers' && section(TABS[2].title, top.followers, 'Chưa có lượt sao chép.')}
            {activeTab === 'aum' && section(TABS[3].title, top.aum, 'Chưa có equity cam kết.')}
          </>
        )}

        <section style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
          <h2 style={{ fontSize: 15, fontWeight: 700 }}>Câu hỏi thường gặp</h2>
          {FAQS.map((f, i) => (
            <div key={i} className="panel-card" style={{ padding: '10px 12px' }}>
              <button
                onClick={() => setFaqOpen(faqOpen === i ? null : i)}
                style={{ background: 'transparent', border: 'none', color: 'inherit', fontSize: 13, fontWeight: 700, cursor: 'pointer', width: '100%', textAlign: 'left', display: 'flex', justifyContent: 'space-between' }}
              >
                <span>{i + 1}. {f.q}</span>
                <span>{faqOpen === i ? '−' : '+'}</span>
              </button>
              {faqOpen === i && <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', marginTop: 6 }}>{f.a}</p>}
            </div>
          ))}
        </section>
      </main>

      {modalOpen && selected && (
        <CopySetupModal
          master={selected}
          followerSubNo={activeSubAccount?.subAccountNo ?? ''}
          onClose={() => setModalOpen(false)}
          onDone={(subId) => {
            setModalOpen(false);
            setToast(`Đã đăng ký sao chép ${selected.master_id} — mã ${subId} (paper-only).`);
          }}
        />
      )}
    </div>
  );
}
