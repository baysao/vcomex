'use client';

import React from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { TrendingUp, BarChart2, DollarSign, UserCheck, Wrench, HelpCircle, Settings } from 'lucide-react';

export default function QuickNavigationMenu() {
  const pathname = usePathname();

  // Dock chỉ phục vụ investor workspace. Backoffice có sidebar riêng —
  // render dock ở /backoffice/* sẽ nổi đè nội dung tác nghiệp (UAT Phase 9).
  if (pathname === null || pathname.startsWith('/backoffice')) {
    return null;
  }

  const navItems = [
    { label: 'Giao Dịch', path: '/', icon: TrendingUp },
    { label: 'Bảng Giá', path: '/trading/depth', icon: BarChart2 },
    { label: 'Nộp/Rút Tiền', path: '/fund', icon: DollarSign },
    { label: 'Tài Sản & Báo Cáo', path: '/account', icon: UserCheck },
    { label: 'Tiện Ích', path: '/utilities', icon: Wrench },
    { label: 'Hỗ Trợ 24/7', path: '/support', icon: HelpCircle },
    { label: 'Cài Đặt', path: '/settings', icon: Settings },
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
        const isActive = pathname === item.path;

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
            <span>{item.label}</span>
          </Link>
        );
      })}
    </div>
  );
}
