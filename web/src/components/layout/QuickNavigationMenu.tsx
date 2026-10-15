'use client';

import React from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { TrendingUp, Users, Bot, DollarSign, UserCheck, Wrench, HelpCircle, Settings, ShieldCheck } from 'lucide-react';
import { useAuth } from '@/context/AuthContext';

export default function QuickNavigationMenu() {
  const pathname = usePathname();
  const { isAuthenticated } = useAuth();

  // Dock chỉ phục vụ vùng authenticated. Backoffice có sidebar riêng —
  // render dock ở /backoffice/* sẽ nổi đè nội dung tác nghiệp (UAT Phase 9).
  if (pathname === null || pathname.startsWith('/backoffice')) {
    return null;
  }

  // Trang công khai (landing, login, forgot, open-account) không có dock (UAT-002).
  if (!isAuthenticated) {
    return null;
  }

// 07-45-FIX — revert 07-10-FIX F4: xóa mục "Đồ Thị Kỹ Thuật" (`/trading/chart`
  // đã xóa) vì trùng workspace `/` — cả hai đều render TradingChart.
// 16-10 — mục Sao chép giao dịch (2 dòng) sau Giao Dịch → /copy-trading.
  const navItems: { label: string; sub?: string; path: string; icon: typeof TrendingUp }[] = [
      { label: 'Giao Dịch', path: '/', icon: TrendingUp },
      { label: 'Sao chép giao dịch', sub: 'Theo dõi các nhà giao dịch nổi tiếng nhất', path: '/copy-trading', icon: Users },
      { label: 'Trading Bots', sub: 'Bot giao dịch tự động', path: '/trading-bots', icon: Bot },
      { label: 'Nộp/Rút Tiền', path: '/fund', icon: DollarSign },
      { label: 'Tài Sản & Báo Cáo', path: '/account', icon: UserCheck },
      { label: 'Tiện Ích', path: '/utilities', icon: Wrench },
      { label: 'Hỗ Trợ 24/7', path: '/support', icon: HelpCircle },
      { label: 'Cài Đặt', path: '/settings', icon: Settings },
      { label: 'Bảo Mật', path: '/security', icon: ShieldCheck },
    ];

  return (
    <div style={{
      position: 'fixed', bottom: 12, left: '50%', transform: 'translateX(-50%)',
      zIndex: 40, background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid rgba(252,213,53,0.4)',
      borderRadius: 'var(--radius-pill, 9999px)',
      padding: '8px 16px',
      display: 'flex', alignItems: 'center', gap: 4, fontSize: 12,
    }}>
      {navItems.map((item) => {
        const Icon = item.icon;
        // 16-10: active cả cây con (trang be-leader/management/setting vẫn vàng
        // mục Sao chép); mục cũ không có path con nên startsWith vô hại.
        const isActive = pathname === item.path || pathname.startsWith(item.path + '/');

        return (
          <Link
            key={item.path}
            href={item.path}
            style={{
              display: 'flex', alignItems: 'center', gap: 6,
              padding: '6px 12px', borderRadius: 'var(--radius-pill, 9999px)',
              textDecoration: 'none',
              background: isActive ? 'var(--primary, #fcd535)' : 'transparent',
              color: isActive ? 'var(--on-primary, #181a20)' : 'var(--text-body, #eaecef)',
              fontWeight: isActive ? 700 : 400,
              whiteSpace: 'nowrap',
            }}
          >
            <Icon style={{ width: 14, height: 14 }} />
            {item.sub === undefined ? (
              <span>{item.label}</span>
            ) : (
              <span style={{ display: 'flex', flexDirection: 'column', lineHeight: 1.25 }}>
                <span>{item.label}</span>
                <span style={{
                  fontSize: 10, fontWeight: 400,
                  color: isActive ? 'var(--on-primary, #181a20)' : 'var(--text-muted, #707a8a)',
                }}>{item.sub}</span>
              </span>
            )}
          </Link>
        );
      })}
    </div>
  );
}
