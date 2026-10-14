/**
 * 15-04 — Trang Spread Trading (EPC-11).
 *
 * Đọc GET /pairs thật (ACTIVE). Xem offset cặp + đặt cặp paper. Số giữ string,
 * tabular-nums (Rule #4). Không metric bịa.
 */
'use client';

import React, { useCallback, useEffect, useState } from 'react';
import { useAuth } from '@/context/AuthContext';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';
import { listPairs, offsetPreview, placeSpread, SpreadPair } from '@/lib/spreadApi';
import { AuthApiError } from '@/lib/authApi';

type LoadStatus = 'idle' | 'loading' | 'error';
const tabular = { fontVariantNumeric: 'tabular-nums' as const };

export default function SpreadPage() {
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  const { activeSubAccount } = useAuth();
  const subNo = activeSubAccount?.subAccountNo ?? '';

  const [pairs, setPairs] = useState<SpreadPair[]>([]);
  const [status, setStatus] = useState<LoadStatus>('idle');
  const [err, setErr] = useState('');

  const load = useCallback(async () => {
    setStatus('loading'); setErr('');
    try {
      setPairs(await listPairs());
      setStatus('idle');
    } catch (e) {
      setErr(e instanceof AuthApiError ? e.message : 'Không tải được danh sách cặp');
      setStatus('error');
    }
  }, []);
  useEffect(() => { void load(); }, [load]);

  return (
    <div className="min-h-screen bg-[var(--bg-dark,#0b0e11)] text-[var(--text-body,#eaecef)]">
      <AccountHeader
        account={account}
        wsLatencyMs={wsLatencyMs}
        wsConnected={wsConnected}
        onOpenHotkeysModal={() => {}}
      />
      <main style={{ padding: 20, maxWidth: 1080, margin: '0 auto' }}>
        <h1 style={{ fontSize: 22, fontWeight: 700, marginBottom: 4 }}>Spread Trading</h1>
        <p style={{ fontSize: 13, color: 'var(--text-muted,#929aa5)', marginBottom: 16 }}>
          Giao dịch cặp tương quan — paper-only. Ký quỹ ưu đãi theo hệ số tương quan (offset).
        </p>

        {status === 'error' && (
          <div role="alert" style={{ padding: 12, background: '#3b1d1d', borderRadius: 8, marginBottom: 12 }}>
            {err} <button onClick={load} style={{ marginLeft: 8, color: '#f6465d' }}>Thử lại</button>
          </div>
        )}
        {status === 'loading' && <p>Đang tải…</p>}
        {status === 'idle' && pairs.length === 0 && (
          <p style={{ color: 'var(--text-muted,#929aa5)' }}>Chưa có cặp spread nào đang hoạt động.</p>
        )}

        <div style={{ display: 'grid', gap: 12, gridTemplateColumns: 'repeat(auto-fill,minmax(300px,1fr))' }}>
          {pairs.map((p) => (
            <PairCard key={p.pair_id} pair={p} subNo={subNo} />
          ))}
        </div>

        <p style={{ marginTop: 24, fontSize: 12, color: 'var(--text-muted,#929aa5)' }}>
          Giao dịch lô lớn liên thông quốc tế (Block Trade) chưa mở — cần counterparty MXV + leased line.
        </p>
      </main>
    </div>
  );
}

function PairCard({ pair, subNo }: { pair: SpreadPair; subNo: string }) {
  const [imA, setImA] = useState('500.0000');
  const [imB, setImB] = useState('300.0000');
  const [off, setOff] = useState('');
  const [msg, setMsg] = useState('');
  const [ordering, setOrdering] = useState(false);

  async function onOffset() {
    setMsg('');
    try { setOff((await offsetPreview(pair.pair_id, imA, imB)).required_margin); }
    catch (e) { setMsg(e instanceof AuthApiError ? e.message : 'Lỗi tính offset'); }
  }
  async function onOrder() {
    setMsg(''); setOrdering(true);
    try {
      const r = await placeSpread({
        pair_id: pair.pair_id, sub_account_no: subNo,
        leg_a: { contract_code: pair.leg_a_contract, side: 'BUY', price: '1400', quantity: 2 },
        leg_b: { contract_code: pair.leg_b_contract, side: 'SELL', price: '1410', quantity: 2 },
      });
      setMsg(`Đã đặt cặp ${r.group_id} (${r.status})`);
    } catch (e) { setMsg(e instanceof AuthApiError ? e.message : 'Lỗi đặt cặp'); }
    setOrdering(false);
  }

  return (
    <section style={{ background: 'var(--surface-card-dark,#1e2329)', borderRadius: 10, padding: 14 }}>
      <div style={{ fontWeight: 700, marginBottom: 4 }}>{pair.pair_id}</div>
      <div style={{ fontSize: 13, color: 'var(--text-muted,#929aa5)', marginBottom: 8 }}>
        {pair.leg_a_contract} / {pair.leg_b_contract} · {pair.status}
      </div>
      <div style={{ fontSize: 13, display: 'grid', gap: 2 }}>
        <span>ρ: <b style={tabular}>{pair.correlation_ratio}</b></span>
        <span>Phương pháp: <b>{pair.offset_method}</b></span>
      </div>

      <div style={{ marginTop: 10, display: 'flex', gap: 6, alignItems: 'center' }}>
        <input value={imA} onChange={(e) => setImA(e.target.value)} style={{ width: 90, ...tabular }} aria-label="IM chân A" />
        <input value={imB} onChange={(e) => setImB(e.target.value)} style={{ width: 90, ...tabular }} aria-label="IM chân B" />
        <button onClick={onOffset}>Xem offset</button>
      </div>
      {off && <div style={{ marginTop: 6, fontSize: 13 }}>Ký quỹ cặp: <b style={tabular}>{off}</b></div>}

      <button onClick={onOrder} disabled={ordering || !subNo} style={{ marginTop: 10 }}>
        {ordering ? 'Đang đặt…' : 'Đặt cặp (paper)'}
      </button>
      {msg && <div style={{ marginTop: 6, fontSize: 12 }}>{msg}</div>}
    </section>
  );
}
