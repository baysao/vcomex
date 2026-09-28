'use client';

import React, { useState, useEffect } from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { Sun, Moon } from 'lucide-react';
import { BackofficeProvider, useBackoffice } from './context';
import { applyTheme, getStoredTheme, type AppTheme } from '@/lib/theme';

const NAV_ITEMS = [
  { href: '/backoffice', label: 'Dashboard', icon: '📊' },
  { href: '/backoffice/cash', label: 'Duyệt Tiền Maker-Checker', icon: '💰' },
  { href: '/backoffice/orders/place', label: 'Đặt Lệnh Môi Giới', icon: '✍️' },
  { href: '/backoffice/orders/cancel-modify', label: 'Sổ Lệnh & Duyệt Lệnh', icon: '📑' },
  { href: '/backoffice/orders/matching', label: 'Luồng Khớp Lệnh', icon: '⚡' },
  { href: '/backoffice/orders/book', label: 'Sổ Lệnh Độ Sâu DOM', icon: '📈' },
  { href: '/backoffice/operations/system-status', label: 'Đóng/Mở Hệ Thống', icon: '⚙️' },
  { href: '/backoffice/operations/after-hours', label: 'Lệnh Sau Giờ', icon: '🌙' },
  { href: '/backoffice/operations/eod', label: 'Xử Lý Cuối Ngày EOD', icon: '🔄' },
  { href: '/backoffice/operations/mxv-query', label: 'Truy Vấn MXV 13 DM', icon: '🔍' },
  { href: '/backoffice/operations/reconciliation', label: 'Đối Chiếu 3-Tab EOD', icon: '⚖️' },
  { href: '/backoffice/operations/mxv-requests', label: 'Tra Cứu Yêu Cầu MXV', icon: '📜' },
  { href: '/backoffice/admin/branches', label: 'Quản Lý Chi Nhánh', icon: '🏢' },
  { href: '/backoffice/admin/calendar', label: 'Lịch Làm Việc & Giờ GD', icon: '📅' },
  { href: '/backoffice/admin/templates', label: 'Mẫu SMS / Email', icon: '✉️' },
  { href: '/backoffice/risk/account-status', label: 'Trạng Thái Rủi Ro TK', icon: '🚨' },
  { href: '/backoffice/risk/margin-violations', label: 'Vi Phạm Ký Quỹ & Cưỡng Chế', icon: '⚠️' },
  { href: '/backoffice/permissions/functional-groups', label: 'Nhóm Quyền Chức Năng', icon: '🔑' },
  { href: '/backoffice/permissions/careby-groups', label: 'Nhóm Careby', icon: '👥' },
  { href: '/backoffice/permissions/users', label: 'Quản Lý Người Sử Dụng', icon: '👤' },
  { href: '/backoffice/permissions/matrix', label: 'Tra Cứu Phân Quyền', icon: '🌐' },
  { href: '/backoffice/params/system', label: 'Tham Số Hệ Thống (2.2.5)', icon: '⚙️' },
  { href: '/backoffice/params/currency', label: 'Tỷ Giá Nguyên Tệ (2.2.6)', icon: '🔱' },
  { href: '/backoffice/params/members', label: 'Thành Viên KD - MG (2.2.7)', icon: '🏛️' },
  { href: '/backoffice/params/commodities', label: 'Hàng Hóa & Hợp Đồng (2.2.8)', icon: '📦' },
  { href: '/backoffice/params/margin-baskets', label: 'Rổ Hệ Số Ký Quỹ (2.2.9)', icon: '📊' },
  { href: '/backoffice/params/limit-baskets', label: 'Rổ Hạn Mức Vị Thế (2.2.10)', icon: '🎯' },
  { href: '/backoffice/params/fees', label: 'Biểu Phí & Lãi Suất (2.2.11)', icon: '💳' },
  { href: '/backoffice/params/loan-products', label: 'Sản Phẩm Vay Ký Quỹ (EPC-10)', icon: '🏦' },
  { href: '/backoffice/params/account-types', label: 'Loại Hình Tài Khoản (2.2.12)', icon: '📋' },
  { href: '/backoffice/loans/applications', label: 'Hồ Sơ Vay Ký Quỹ Chờ Duyệt', icon: '📝' },
  { href: '/backoffice/loans/active', label: 'Khoản Vay Đang Chạy', icon: '💳' },
  { href: '/backoffice/loans/risk', label: 'Rủi Ro Tín Dụng Vay Ký Quỹ', icon: '📉' },
  { href: '/backoffice/security', label: 'RBAC & Audit Trail', icon: '🛡️' },
];

const ROLES = ['ROLE_MAKER', 'ROLE_CHECKER', 'ROLE_ADMIN'] as const;

const ROLE_LABELS: Record<string, string> = {
  ROLE_MAKER: 'Maker (GDV)',
  ROLE_CHECKER: 'Checker (KSV)',
  ROLE_ADMIN: 'Admin',
};

function BackofficeShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const { currentRole, setCurrentRole, currentUserId, currentUserName } = useBackoffice();
  const [theme, setTheme] = useState<AppTheme>('dark');

  // Đồng bộ với theme đã persisted sau mount (SSR luôn dark → tránh lệch hydration).
  useEffect(() => {
    setTheme(getStoredTheme());
  }, []);

  const toggleTheme = () => {
    const next: AppTheme = theme === 'dark' ? 'light' : 'dark';
    setTheme(next);
    applyTheme(next);
  };

  return (
    <div style={{
      display: 'flex',
      height: '100dvh',
      background: 'var(--canvas-dark, #0b0e11)',
      color: 'var(--text-primary, #eaecef)',
      fontFamily: "'Inter', 'Segoe UI', sans-serif",
      overflow: 'hidden',
    }}>
      {/* Sidebar */}
      <aside style={{
        width: 260, minWidth: 260,
        background: 'var(--surface-card-dark, #1e2329)',
        borderRight: '1px solid var(--hairline-on-dark, #2b3139)',
        display: 'flex', flexDirection: 'column',
      }}>
        <div style={{ padding: '20px 16px 16px', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <span style={{ fontSize: 24, fontWeight: 700, color: 'var(--primary, #fcd535)', letterSpacing: '-0.5px' }}>SACT</span>
            <span style={{
              fontSize: 11, fontWeight: 600, color: 'var(--text-secondary, #848e9c)',
              background: 'var(--canvas-dark, #0b0e11)', padding: '2px 8px',
              borderRadius: 'var(--radius-sm, 4px)', letterSpacing: '0.5px',
            }}>BACKOFFICE 9999</span>
          </div>
        </div>

        <nav style={{ flex: 1, padding: '8px 0', overflowY: 'auto' }}>
          {NAV_ITEMS.map((item) => {
            const isActive = pathname === item.href;
            return (
              <Link key={item.href} href={item.href} style={{
                display: 'flex', alignItems: 'center', gap: 10,
                padding: '10px 16px', margin: '2px 8px',
                borderRadius: 'var(--radius-sm, 4px)',
                color: isActive ? 'var(--primary, #fcd535)' : 'var(--text-secondary, #848e9c)',
                background: isActive ? 'rgba(252,213,53,0.08)' : 'transparent',
                textDecoration: 'none', fontSize: 13, fontWeight: isActive ? 600 : 400,
                transition: 'all 0.15s ease',
              }}>
                <span style={{ fontSize: 16 }}>{item.icon}</span>
                {item.label}
              </Link>
            );
          })}
        </nav>

        {/* Role Switcher */}
        <div style={{ padding: '12px 16px', borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
          <div style={{
            fontSize: 10, fontWeight: 600, letterSpacing: '0.5px',
            color: 'var(--text-tertiary, #5e6673)', marginBottom: 8, textTransform: 'uppercase',
          }}>Role Switcher (Demo)</div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
            {ROLES.map((role) => (
              <button key={role} onClick={() => setCurrentRole(role)} style={{
                padding: '6px 10px', fontSize: 12, fontWeight: 500,
                border: currentRole === role ? '1px solid var(--primary, #fcd535)' : '1px solid var(--hairline-on-dark, #2b3139)',
                borderRadius: 'var(--radius-sm, 4px)',
                background: currentRole === role ? 'rgba(252,213,53,0.1)' : 'transparent',
                color: currentRole === role ? 'var(--primary, #fcd535)' : 'var(--text-secondary, #848e9c)',
                cursor: 'pointer', textAlign: 'left', transition: 'all 0.15s ease',
              }}>{ROLE_LABELS[role]}</button>
            ))}
          </div>
        </div>

        <div style={{ padding: '12px 16px', borderTop: '1px solid var(--hairline-on-dark, #2b3139)', fontSize: 12 }}>
          <div style={{ color: 'var(--text-primary, #eaecef)', fontWeight: 500 }}>{currentUserName}</div>
          <div style={{ color: 'var(--text-tertiary, #5e6673)', fontSize: 11, marginTop: 2 }}>
            {ROLE_LABELS[currentRole]} | {currentUserId}
          </div>
        </div>
      </aside>

      {/* Main */}
      <main style={{ flex: 1, display: 'flex', flexDirection: 'column', overflow: 'hidden', minHeight: 0 }}>
        <header style={{
          height: 48, minHeight: 48, display: 'flex', alignItems: 'center', justifyContent: 'space-between',
          padding: '0 20px', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
          background: 'var(--surface-card-dark, #1e2329)',
        }}>
          <div style={{ fontSize: 14, fontWeight: 600 }}>
            {NAV_ITEMS.find((n) => n.href === pathname)?.label || 'Backoffice'}
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12, fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
            <button
              type="button"
              onClick={toggleTheme}
              title={theme === 'dark' ? 'Chuyển sang giao diện Sáng' : 'Chuyển sang giao diện Tối'}
              aria-label={theme === 'dark' ? 'Chuyển sang giao diện Sáng' : 'Chuyển sang giao diện Tối'}
              style={{
                display: 'flex', alignItems: 'center', padding: 6,
                background: 'transparent',
                border: '1px solid var(--hairline-on-dark, #2b3139)',
                borderRadius: 'var(--radius-sm, 4px)',
                color: 'var(--primary, #fcd535)', cursor: 'pointer',
              }}
            >
              {theme === 'dark' ? <Sun size={14} /> : <Moon size={14} />}
            </button>
            <span style={{
              padding: '3px 10px', borderRadius: 'var(--radius-pill, 9999px)',
              background: currentRole === 'ROLE_ADMIN' ? 'rgba(252,213,53,0.15)' :
                currentRole === 'ROLE_CHECKER' ? 'rgba(14,203,129,0.15)' : 'rgba(133,142,156,0.15)',
              color: currentRole === 'ROLE_ADMIN' ? 'var(--primary, #fcd535)' :
                currentRole === 'ROLE_CHECKER' ? '#0ecb81' : 'var(--text-secondary, #848e9c)',
              fontWeight: 600, fontSize: 11,
            }}>{ROLE_LABELS[currentRole]}</span>
            <span>🟢 Online</span>
          </div>
        </header>
        <div style={{ flex: 1, minHeight: 0, overflow: 'auto', padding: 20 }}>{children}</div>
      </main>
    </div>
  );
}

export default function BackofficeLayout({ children }: { children: React.ReactNode }) {
  return (
    <BackofficeProvider>
      <BackofficeShell>{children}</BackofficeShell>
    </BackofficeProvider>
  );
}
