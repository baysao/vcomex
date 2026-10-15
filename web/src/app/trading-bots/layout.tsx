/**
 * 16-18 — Sidebar trading-bots theo mẫu user (checkpoint fix):
 * label "Bot Giao Dịch" + 3 options + section "Danh sách bot" (6 items có mô tả).
 * "Tùy chọn bot" mở drawer cài đặt → client component.
 */
'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { BotOptionsDrawer } from '@/components/trading-bots/BotOptionsDrawer';
import {
  Store, Users, Settings2, LayoutGrid, Snowflake, RefreshCw, Scale, Timer,
} from 'lucide-react';
import type { BotCategory } from '@/lib/tradingBots';
import { botDetailHref, type BotDetailSlug } from '@/lib/tradingBots';
import { AccountHeader } from '@/components/layout/AccountHeader';
import { useTradingState } from '@/hooks/useTradingState';

const OPTIONS: { title: string; href?: string; drawer?: boolean; icon: typeof Store; active?: boolean }[] = [
  { title: 'Thị trường giao dịch', href: '/trading-bots/marketplace', icon: Store },
  { title: 'Bot của tôi', href: '/trading-bots/my-bots', icon: Users },
  { title: 'Tùy chọn bot', drawer: true, icon: Settings2 },
];

const BOT_LIST: { id: BotCategory; slug: BotDetailSlug; title: string; desc: string; icon: typeof Store }[] = [
  { id: 'futures-grid', slug: 'futures', title: 'Lưới Hợp đồng Tương lai', desc: 'Tự động hóa lệnh long và short của bạn', icon: LayoutGrid },
  { id: 'snowball', slug: 'snowball', title: 'Vị thế Snowball', desc: 'Tăng trưởng kép với lợi nhuận thả nổi.', icon: Snowflake },
  { id: 'dca-futures', slug: 'dca-bot', title: 'DCA Futures', desc: 'Tự động điều chỉnh quy mô vị thế, biến lỗ thành lãi.', icon: RefreshCw },
  { id: 'arbitrage', slug: 'arbitrage', title: 'Bot KD chênh lệch giá', desc: 'Chiến lược trung lập delta để dễ dàng kiếm Phí funding', icon: Scale },
  { id: 'twap-futures', slug: 'twap', title: 'Twap Hợp đồng tương lai', desc: 'Giảm chi phí thực hiện bằng cách chia nhỏ lệnh', icon: Timer },
];

export default function TradingBotsLayout({ children }: { children: React.ReactNode }) {
  const [drawerOpen, setDrawerOpen] = useState(false);
  const { account, wsLatencyMs, wsConnected } = useTradingState();
  return (
    <div style={{ display: 'flex', flexDirection: 'column', minHeight: '100vh', background: 'var(--bg, #0b0e11)', color: 'var(--text-body, #eaecef)' }}>
      <AccountHeader
        account={account}
        wsLatencyMs={wsLatencyMs}
        wsConnected={wsConnected}
        onOpenHotkeysModal={() => {}}
      />
      <div style={{ display: 'flex', flex: 1, minHeight: 0 }}>
      <BotOptionsDrawer open={drawerOpen} onClose={() => setDrawerOpen(false)} />
      <aside
        aria-label="Bot Giao Dịch"
        style={{
          width: 248, flexShrink: 0, padding: '16px 12px',
          borderRight: '1px solid rgba(255,255,255,0.08)',
          background: 'var(--surface-card-dark, #161a1e)',
        }}
      >
        <h2 style={{ fontSize: 15, fontWeight: 700, margin: '0 0 4px 8px' }}>Bot Giao Dịch</h2>
        <div style={{ height: 1, background: 'rgba(255,255,255,0.08)', margin: '0 8px 8px' }} />
        <nav aria-label="Tùy chọn" style={{ display: 'flex', flexDirection: 'column', gap: 2, marginBottom: 16 }}>
          {OPTIONS.map((o) => {
            const Icon = o.icon;
            const row: React.CSSProperties = {
              display: 'flex', alignItems: 'center', gap: 10, padding: '10px 12px',
              borderRadius: 10, fontSize: 13, fontWeight: 600,
              background: o.active ? 'rgba(255,255,255,0.08)' : 'transparent',
              color: 'var(--text-body, #eaecef)',
              textDecoration: 'none', cursor: 'pointer',
            };
            const inner = (
              <>
                <Icon style={{ width: 16, height: 16 }} />
                <span>{o.title}</span>
              </>
            );
            return o.href ? (
              <Link key={o.title} href={o.href} style={row}>{inner}</Link>
            ) : (
              <button key={o.title} onClick={() => setDrawerOpen(true)} style={{ ...row, border: 'none', width: '100%', textAlign: 'left', font: 'inherit' }}>{inner}</button>
            );
          })}
        </nav>
        <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', margin: '0 0 8px 8px' }}>Danh sách bot</p>
        <nav aria-label="Danh sách bot" style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
          {BOT_LIST.map((b) => {
            const Icon = b.icon;
            return (
              <Link
                key={b.id}
                href={botDetailHref(b.slug)}
                style={{ padding: '8px 12px', borderRadius: 8, textDecoration: 'none', color: 'var(--text-body, #eaecef)' }}
              >
                <span style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 13, fontWeight: 600 }}>
                  <Icon style={{ width: 15, height: 15 }} />
                  {b.title}
                </span>
                <span style={{ display: 'block', fontSize: 11, color: 'var(--text-muted, #707a8a)', marginTop: 2, paddingLeft: 23 }}>
                  {b.desc}
                </span>
              </Link>
            );
          })}
        </nav>
      </aside>
      <main style={{ flex: 1, minWidth: 0, padding: 16 }}>{children}</main>
      </div>
    </div>
  );
}
