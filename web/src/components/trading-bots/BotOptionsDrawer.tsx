/**
 * 16-18 — Drawer "Cài đặt Bot giao dịch" (mở từ option "Tùy chọn bot").
 * 2 tabs: Chung (toggles + mốc tính biến động) | Cài đặt xếp hạng (2 pills + empty).
 * State persist localStorage, không gọi backend.
 */
'use client';

import React, { useEffect, useState } from 'react';
import { X } from 'lucide-react';

type MainTab = 'general' | 'ranking';
type RankTab = 'futures-grid' | 'dca-futures';

interface Toggles { [key: string]: boolean }

const GENERAL_GROUPS: { title?: string; items: { key: string; label: string }[] }[] = [
  {
    title: 'Chung',
    items: [{ key: 'program', label: 'Chương trình và hoạt động' }],
  },
  {
    title: 'Thông báo lưới giao ngay',
    items: [
      { key: 'spot-trigger', label: 'Giá kích hoạt' },
      { key: 'spot-out', label: 'Nằm ngoài vùng giá' },
      { key: 'spot-trailing', label: 'Trailing Stop' },
      { key: 'spot-stopped', label: 'Đã dừng' },
    ],
  },
  {
    title: 'Thông báo về lưới Futures',
    items: [
      { key: 'fut-trigger', label: 'Giá kích hoạt' },
      { key: 'fut-out', label: 'Nằm ngoài vùng giá' },
      { key: 'fut-ceiling', label: 'Giá trần trailing' },
      { key: 'fut-stopped', label: 'Đã dừng' },
      { key: 'fut-margin', label: 'Gọi ký quỹ' },
      { key: 'fut-liq', label: 'Gọi thanh lý' },
      { key: 'fut-risk', label: 'Gọi tỷ lệ rủi ro của bot' },
    ],
  },
  {
    title: 'Thông báo kinh doanh chênh lệch giá',
    items: [
      { key: 'arb-create', label: 'Tạo kinh doanh chênh lệch giá' },
      { key: 'arb-closed', label: 'Đã đóng kinh doanh chênh lệch giá' },
      { key: 'arb-funding', label: 'Thanh toán phí funding' },
    ],
  },
];

const DEFAULT_ON = new Set([
  'spot-trigger', 'spot-out', 'spot-trailing', 'spot-stopped',
  'fut-trigger', 'fut-out', 'fut-ceiling', 'fut-stopped', 'fut-margin', 'fut-liq', 'fut-risk',
  'arb-create', 'arb-closed', 'arb-funding',
]);

const TZ_OFFSETS = [12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0, -1, -2, -3, -4, -5, -6, -7, -8, -9, -10, -11, -12];

function tzLabel(off: number): string {
  return off === 0 ? 'UTC+0, 00:00' : `UTC${off > 0 ? '+' : ''}${off}, 00:00`;
}

function load<T>(key: string, fallback: T): T {
  try {
    const raw = localStorage.getItem(key);
    return raw === null ? fallback : (JSON.parse(raw) as T);
  } catch {
    return fallback;
  }
}

export function BotOptionsDrawer({ open, onClose }: { open: boolean; onClose: () => void }) {
  const [tab, setTab] = useState<MainTab>('general');
  const [toggles, setToggles] = useState<Toggles>({});
  const [tz, setTz] = useState<number>(7);
  const [tzOpen, setTzOpen] = useState(false);
  const [rankTab, setRankTab] = useState<RankTab>('futures-grid');
  const [autoRank, setAutoRank] = useState(true);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    if (!open) return;
    const init: Toggles = {};
    GENERAL_GROUPS.forEach((g) => g.items.forEach((i) => { init[i.key] = DEFAULT_ON.has(i.key); }));
    const saved = load<Toggles>('fcom-bot-toggles', init);
    setToggles({ ...init, ...saved });
    setTz(load<number>('fcom-bot-tz', 7));
    setAutoRank(load<boolean>('fcom-bot-autorank', true));
    setTzOpen(false);
    setTab('general');
    setReady(true);
  }, [open ]);

  useEffect(() => {
    if (!ready) return;
    try {
      localStorage.setItem('fcom-bot-toggles', JSON.stringify(toggles));
      localStorage.setItem('fcom-bot-tz', JSON.stringify(tz));
      localStorage.setItem('fcom-bot-autorank', JSON.stringify(autoRank));
    } catch {
      /* private mode — bỏ qua */
    }
  }, [toggles, tz, autoRank, ready]);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') { if (tzOpen) setTzOpen(false); else onClose(); } };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, tzOpen, onClose]);

  if (!open) return null;

  const toggleStyle = (on: boolean): React.CSSProperties => ({
    width: 36, height: 20, borderRadius: 9999, border: 'none', cursor: 'pointer', position: 'relative',
    background: on ? 'var(--primary, #fcd535)' : 'rgba(255,255,255,0.2)',
  });

  return (
    <div style={{ position: 'fixed', inset: 0, zIndex: 60 }} role="dialog" aria-modal aria-label="Cài đặt Bot giao dịch">
      <div style={{ position: 'absolute', inset: 0, background: 'rgba(0,0,0,0.5)' }} onClick={onClose} />
      <aside
        style={{
          position: 'absolute', top: 0, right: 0, bottom: 0, width: 340, maxWidth: '90vw',
          background: 'var(--surface-card-dark, #1e2329)', color: 'var(--text-body, #eaecef)',
          display: 'flex', flexDirection: 'column',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '12px 16px' }}>
          <strong style={{ fontSize: 14 }}>Cài đặt Bot giao dịch</strong>
          <button onClick={onClose} aria-label="Đóng" style={{ background: 'none', border: 'none', color: 'inherit', cursor: 'pointer' }}>
            <X style={{ width: 18, height: 18 }} />
          </button>
        </div>
        <div style={{ display: 'flex', gap: 16, padding: '0 16px', borderBottom: '1px solid rgba(255,255,255,0.08)' }}>
          {(['general', 'ranking'] as const).map((t) => (
            <button
              key={t}
              onClick={() => setTab(t)}
              style={{
                padding: '8px 2px', fontSize: 13, background: 'none', cursor: 'pointer',
                border: 'none', borderBottom: tab === t ? '2px solid var(--primary, #fcd535)' : '2px solid transparent',
                color: 'var(--text-body, #eaecef)', fontWeight: tab === t ? 700 : 400,
              }}
            >
              {t === 'general' ? 'Chung' : 'Cài đặt xếp hạng'}
            </button>
          ))}
        </div>

        {tab === 'general' && !tzOpen && (
          <div style={{ flex: 1, overflowY: 'auto', padding: 16, display: 'flex', flexDirection: 'column', gap: 12 }}>
            <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', margin: 0 }}>
              Bạn có thể bật hoặc tắt các cảnh báo thông báo. Sau khi bật thông báo, bạn sẽ nhận được
              thông báo qua email, tin nhắn đẩy qua ứng dụng và hệ thống In-mail.
            </p>
            <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', margin: 0 }}>
              Đối với những trường hợp không hiển thị trên trang, để bạn nắm rõ hơn thông tin tài sản
              của mình, chúng tôi sẽ gửi cho bạn thông báo.
            </p>
            {GENERAL_GROUPS.map((g) => (
              <section key={g.title}>
                <h3 style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', margin: '8px 0 4px' }}>{g.title}</h3>
                {g.items.map((i) => {
                  const on = toggles[i.key] ?? false;
                  return (
                    <div key={i.key} style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '6px 0' }}>
                      <span style={{ fontSize: 13 }}>{i.label}</span>
                      <button
                        role="switch"
                        aria-checked={on}
                        aria-label={i.label}
                        onClick={() => setToggles((t) => ({ ...t, [i.key]: !t[i.key] }))}
                        style={toggleStyle(on)}
                      >
                        <span style={{
                          position: 'absolute', top: 2, left: on ? 18 : 2, width: 16, height: 16,
                          borderRadius: '50%', background: '#fff',
                        }} />
                      </button>
                    </div>
                  );
                })}
              </section>
            ))}
            <section>
              <h3 style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', margin: '8px 0 4px' }}>Cài đặt giao dịch</h3>
              <button
                onClick={() => setTzOpen(true)}
                style={{
                  width: '100%', display: 'flex', justifyContent: 'space-between', alignItems: 'center',
                  background: 'none', border: 'none', color: 'inherit', cursor: 'pointer', padding: '6px 0', fontSize: 13,
                }}
              >
                <span>Mốc tính biến động</span>
                <span style={{ color: 'var(--text-muted, #707a8a)' }}>{tzLabel(tz)} ›</span>
              </button>
            </section>
          </div>
        )}

        {tab === 'general' && tzOpen && (
          <div style={{ flex: 1, overflowY: 'auto', padding: 16 }}>
            <button
              onClick={() => setTzOpen(false)}
              style={{ background: 'none', border: 'none', color: 'inherit', cursor: 'pointer', fontSize: 13, padding: '0 0 8px' }}
            >
              ‹ Cơ sở tỷ lệ biến động (%)
            </button>
            <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
              Sau khi chuyển đổi, tỷ lệ biến động (%) của Giao ngay, Ký quỹ, Quyền chọn và Hợp đồng
              Tương lai được tính toán lại theo múi giờ mới. Điều đó không ảnh hưởng. Không được hỗ trợ trên Alpha.
            </p>
            <p style={{ fontSize: 13, margin: '8px 0' }}>24 giờ gần nhất</p>
            {TZ_OFFSETS.map((off) => (
              <button
                key={off}
                onClick={() => { setTz(off); setTzOpen(false); }}
                style={{
                  display: 'flex', justifyContent: 'space-between', width: '100%', background: 'none',
                  border: 'none', color: 'inherit', cursor: 'pointer', padding: '8px 0', fontSize: 13,
                }}
              >
                <span>{tzLabel(off)}{off === 7 ? ' (Múi giờ của thiết bị)' : ''}</span>
                {tz === off && <span>✓</span>}
              </button>
            ))}
          </div>
        )}

        {tab === 'ranking' && (
          <div style={{ flex: 1, overflowY: 'auto', padding: 16 }}>
            <div style={{ display: 'flex', gap: 8, marginBottom: 12 }}>
              {(['futures-grid', 'dca-futures'] as const).map((r) => (
                <button
                  key={r}
                  onClick={() => setRankTab(r)}
                  style={{
                    padding: '6px 12px', borderRadius: 6, fontSize: 12, cursor: 'pointer',
                    border: '1px solid transparent',
                    background: rankTab === r ? 'rgba(255,255,255,0.1)' : 'transparent',
                    color: 'var(--text-body, #eaecef)', fontWeight: rankTab === r ? 700 : 400,
                  }}
                >
                  {r === 'futures-grid' ? 'Lưới Hợp đồng tương lai' : 'DCA Futures'}
                </button>
              ))}
            </div>
            <label style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 13, cursor: 'pointer' }}>
              <input type="checkbox" checked={autoRank} onChange={(e) => setAutoRank(e.target.checked)} />
              Xếp hạng tự động
            </label>
            <div style={{ textAlign: 'center', padding: '64px 16px', color: 'var(--text-muted, #707a8a)' }}>
              <div style={{ fontSize: 40 }}>🗋</div>
              <p style={{ fontSize: 13 }}>Không có kết quả</p>
            </div>
          </div>
        )}
      </aside>
    </div>
  );
}
