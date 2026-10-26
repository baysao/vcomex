'use client';

import React, { useState, useEffect } from 'react';
import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';
import { subscribeNav } from '@/lib/navSync';
import { Sun, Moon, LogOut } from 'lucide-react';
import { BackofficeProvider, useBackoffice } from './context';
import { applyTheme, getStoredTheme, type AppTheme } from '@/lib/theme';

const NAV_ITEMS = [
  { href: '/backoffice', label: 'Dashboard', icon: '📊' },
  { href: '/backoffice/cash', label: 'Duyệt Tiền Maker-Checker', icon: '💰' },
  { href: '/backoffice/cash/management', label: 'Thông tin quản trị tiền', icon: '💰' },
  { href: '/backoffice/cash/transfer-nh', label: 'Danh sách chuyển tiền NH', icon: '🏦' },
  { href: '/backoffice/cash/deposit-list', label: 'Danh sách nộp MXV', icon: '📥' },
  { href: '/backoffice/cash/withdraw-list', label: 'Danh sách rút MXV', icon: '📤' },
  { href: '/backoffice/cash/adjust-balance', label: 'Thay đổi thông tin số dư tài sản', icon: '✏️' },
  { href: '/backoffice/customers', label: 'Quản lý khách hàng', icon: '👥' },
  // 09-55: entry này KHÔNG còn trong NAV_GROUPS (bỏ khỏi sidebar) nhưng phải GIỮ ở đây —
  // NAV_LABEL + top-bar title (dòng ~398) đọc từ NAV_ITEMS. Xóa hẳn thì trang create hiện
  // "Backoffice" ở top-bar. Đường vào duy nhất: nút header trên listing.
  { href: '/backoffice/customers/create', label: 'Mở Hồ Sơ Mới', icon: '➕' },
  { href: '/backoffice/customers/mxv-submit', label: 'Gửi thông tin mở TKGD lên MXV', icon: '📤' },
  { href: '/backoffice/customers/mxv-complete', label: 'Hoàn tất/Từ chối mở tài khoản', icon: '✅' },
  { href: '/backoffice/customers/summary', label: 'Tổng hợp tài khoản', icon: '📊' },
  { href: '/backoffice/customers/auto-process', label: 'Tự động đóng xử lý', icon: '⚙️' },
  { href: '/backoffice/orders/place', label: 'Đặt Lệnh Môi Giới', icon: '✍️' },
  { href: '/backoffice/orders/cancel-modify', label: 'Đẩy Lệnh Hủy/Sửa', icon: '📑' },
  { href: '/backoffice/orders/matching', label: 'Khớp Lệnh', icon: '⚡' },
  { href: '/backoffice/orders/book', label: 'Sổ Lệnh', icon: '📈' },
  { href: '/backoffice/orders/commission', label: 'Hoa Hồng Môi Giới', icon: '💰' },
  { href: '/backoffice/operations/system-status?action=close', label: 'Đóng Cửa Hệ Thống', icon: '🔒' },
  { href: '/backoffice/operations/system-status?action=open', label: 'Mở Cửa Hệ Thống', icon: '🔓' },
  { href: '/backoffice/operations/after-hours', label: 'Xử Lý Lệnh Sau Giờ Giao Dịch', icon: '🌙' },
  { href: '/backoffice/operations/eod', label: 'Xử Lý Cuối Ngày', icon: '🔄' },
  { href: '/backoffice/operations/mxv-query', label: 'Truy Vấn Thông Tin MXV', icon: '🔍' },
  { href: '/backoffice/operations/reconciliation?tab=CASH', label: 'Đối Chiếu Số Dư Tiền', icon: '💰' },
  { href: '/backoffice/operations/reconciliation?tab=POSITION', label: 'Đối Chiếu Số Dư Hợp Đồng', icon: '📈' },
  { href: '/backoffice/operations/reconciliation?tab=ORDER', label: 'Đối Chiếu Lệnh', icon: '📋' },
  { href: '/backoffice/operations/mxv-requests', label: 'Tra Cứu Yêu Cầu Gửi MXV', icon: '📜' },
  { href: '/backoffice/admin/branches', label: 'Quản Lý Chi Nhánh', icon: '🏢' },
  { href: '/backoffice/admin/calendar', label: 'Lịch Làm Việc & Giờ GD', icon: '📅' },
  { href: '/backoffice/admin/templates', label: 'Mẫu SMS / Email', icon: '✉️' },
  { href: '/backoffice/admin/sessions', label: 'Quản Lý Session Hệ Thống', icon: '💻' },
  { href: '/backoffice/risk/account-status', label: 'Danh Sách Trạng Thái Tài Khoản', icon: '🚨' },
  { href: '/backoffice/risk/margin-violations?tab=MXV_CALL_MARGIN', label: 'DS Vi Phạm Mức Hủy Lệnh Chờ (MXV)', icon: '⚠️' },
  { href: '/backoffice/risk/margin-violations?tab=TVKD_CALL_MARGIN', label: 'DS Vi Phạm Mức Hủy Lệnh Chờ (TVKD)', icon: '⚠️' },
  { href: '/backoffice/risk/margin-violations?tab=MXV_FORCE_CLOSE', label: 'DS Vi Phạm Mức Ép Đóng Vị Thế (MXV)', icon: '⚠️' },
  { href: '/backoffice/risk/margin-violations?tab=TVKD_FORCE_CLOSE', label: 'DS Vi Phạm Mức Ép Đóng Vị Thế (TVKD)', icon: '⚠️' },
  { href: '/backoffice/permissions/functional-groups', label: 'Nhóm Quyền Chức Năng', icon: '🔑' },
  { href: '/backoffice/permissions/careby-groups', label: 'Nhóm Careby', icon: '👥' },
  { href: '/backoffice/permissions/users', label: 'Quản Lý Người Sử Dụng', icon: '👤' },
  { href: '/backoffice/permissions/matrix', label: 'Tra Cứu Phân Quyền', icon: '🌐' },
  { href: '/backoffice/params/system', label: 'Tham Số Hệ Thống', icon: '⚙️' },
  { href: '/backoffice/params/currency', label: 'Tỷ Giá Nguyên Tệ', icon: '🔱' },
  { href: '/backoffice/params/members', label: 'TV Kinh Doanh - Môi Giới', icon: '🏛️' },
  { href: '/backoffice/params/commodities', label: 'Thông Tin Hàng Hóa - Hợp Đồng', icon: '📦' },
  { href: '/backoffice/params/margin-baskets', label: 'Rổ Hệ Số Ký Quỹ', icon: '📊' },
  { href: '/backoffice/params/limit-baskets', label: 'Rổ Hạn Mức', icon: '🎯' },
  { href: '/backoffice/params/fees', label: 'Quản Lý Biểu Phí Giao Dịch', icon: '💳' },
  { href: '/backoffice/params/loan-products', label: 'Sản Phẩm Vay Ký Quỹ (EPC-10)', icon: '🏦' },
  { href: '/backoffice/params/account-types', label: 'Quản Lý Loại Hình Tài Khoản', icon: '📋' },
  { href: '/backoffice/loans/applications', label: 'Hồ Sơ Vay Ký Quỹ Chờ Duyệt', icon: '📝' },
  { href: '/backoffice/loans/active', label: 'Khoản Vay Đang Chạy', icon: '💳' },
  { href: '/backoffice/loans/risk', label: 'Rủi Ro Tín Dụng Vay Ký Quỹ', icon: '📉' },
  { href: '/backoffice/security', label: 'RBAC & Audit Trail', icon: '🛡️' },
];

const NAV_LABEL: Record<string, { label: string; icon: string }> = Object.fromEntries(
  NAV_ITEMS.map((i) => [i.href, { label: i.label, icon: i.icon }])
);

interface NavGroup {
  label: string;
  icon: string;
  hrefs: string[];
}

// 09-01-FIX UAT-002: tree menu — groups existing routes only, no routes added/removed.
const NAV_GROUPS: NavGroup[] = [
  { label: 'Tham số hệ thống', icon: '⚙️', hrefs: [
    '/backoffice/params/system', '/backoffice/params/currency', '/backoffice/params/members',
    '/backoffice/params/commodities', '/backoffice/params/margin-baskets', '/backoffice/params/limit-baskets',
    '/backoffice/params/fees', '/backoffice/params/loan-products', '/backoffice/params/account-types',
  ] },
  // 09-55: "Mở Hồ Sơ Mới" gỡ khỏi nhóm này (sidebar) — giải thích ở NAV_ITEMS.
  { label: 'Khách hàng', icon: '👥', hrefs: ['/backoffice/customers', '/backoffice/customers/mxv-submit', '/backoffice/customers/mxv-complete', '/backoffice/customers/summary', '/backoffice/customers/auto-process'] },
  { label: 'Quản trị giao dịch tiền', icon: '💰', hrefs: ['/backoffice/cash/management', '/backoffice/cash', '/backoffice/cash/transfer-nh', '/backoffice/cash/deposit-list', '/backoffice/cash/withdraw-list', '/backoffice/cash/adjust-balance'] },
  { label: 'Lệnh', icon: '📑', hrefs: [
    '/backoffice/orders/place', '/backoffice/orders/cancel-modify',
    '/backoffice/orders/matching', '/backoffice/orders/book',
    '/backoffice/orders/commission',
  ] },
  { label: 'Quản lý vận hành', icon: '🔄', hrefs: [
    '/backoffice/operations/system-status?action=close', '/backoffice/operations/system-status?action=open',
    '/backoffice/operations/after-hours',
    '/backoffice/operations/eod', '/backoffice/operations/mxv-query',
    '/backoffice/operations/reconciliation?tab=CASH',
    '/backoffice/operations/reconciliation?tab=POSITION',
    '/backoffice/operations/reconciliation?tab=ORDER',
    '/backoffice/operations/mxv-requests',
  ] },
  { label: 'Quản trị hệ thống', icon: '🏢', hrefs: [
    '/backoffice/admin/branches', '/backoffice/admin/calendar', '/backoffice/admin/templates',
    '/backoffice/admin/sessions',
    '/backoffice/security',
  ] },
  { label: 'Quản trị rủi ro', icon: '🚨', hrefs: [
    '/backoffice/risk/account-status',
    '/backoffice/risk/margin-violations?tab=MXV_CALL_MARGIN',
    '/backoffice/risk/margin-violations?tab=TVKD_CALL_MARGIN',
    '/backoffice/risk/margin-violations?tab=MXV_FORCE_CLOSE',
    '/backoffice/risk/margin-violations?tab=TVKD_FORCE_CLOSE',
  ] },
  { label: 'Vay ký quỹ', icon: '🏦', hrefs: [
    '/backoffice/loans/applications', '/backoffice/loans/active', '/backoffice/loans/risk',
  ] },
  { label: 'Phân quyền', icon: '🔑', hrefs: [
    '/backoffice/permissions/functional-groups', '/backoffice/permissions/careby-groups',
    '/backoffice/permissions/users', '/backoffice/permissions/matrix',
  ] },
];

const HOME_HREF = '/backoffice';

function groupContains(group: NavGroup, pathname: string | null): boolean {
  if (!pathname) return false;
  // Strip query (?action=...) so query nav items still match their route.
  return group.hrefs.some((h) => {
    const base = h.split('?')[0];
    return pathname === base || pathname.startsWith(base + '/');
  });
}

// Active-state query-aware (UAT-007): path phải khớp phần trước `?`, mọi
// query param trong href phải khớp searchParams hiện tại. Href không query →
// hành vi cũ (pathname === href).
function isActiveLink(
  pathname: string | null,
  searchParams: { get: (k: string) => string | null },
  href: string,
): boolean {
  if (!pathname) return false;
  const qmark = href.indexOf('?');
  if (qmark < 0) return pathname === href;
  if (pathname !== href.slice(0, qmark)) return false;
  const want = new URLSearchParams(href.slice(qmark + 1));
  let match = true;
  want.forEach((v, k) => {
    if (searchParams.get(k) !== v) match = false;
  });
  return match;
}

// So khớp trên navKey đầy đủ (pathname + query) — dùng khi layout subtree
// không re-render theo query (UAT-008).
function isActiveKey(navKey: string, href: string): boolean {
  const qmark = navKey.indexOf('?');
  const path = qmark < 0 ? navKey : navKey.slice(0, qmark);
  const params = new URLSearchParams(qmark < 0 ? '' : navKey.slice(qmark + 1));
  return isActiveLink(path, params, href);
}

const ROLE_LABELS: Record<string, string> = {
  ROLE_MAKER: 'Maker (GDV)',
  ROLE_CHECKER: 'Checker (KSV)',
  ROLE_ADMIN: 'Admin',
};

// Pure style helper — module scope để ChildLinks dùng chung với shell.
const itemStyle = (active: boolean): React.CSSProperties => ({
  display: 'flex', alignItems: 'center', gap: 10,
  padding: '10px 16px', margin: '2px 8px',
  borderRadius: 'var(--radius-sm, 4px)',
  color: active ? 'var(--primary, #fcd535)' : 'var(--text-secondary, #848e9c)',
  background: active ? 'rgba(252,213,53,0.08)' : 'transparent',
  textDecoration: 'none', fontSize: 13, fontWeight: active ? 600 : 400,
  transition: 'all 0.15s ease',
});

// Links con tự sync active từ 3 nguồn độc lập (UAT-008) vì layout subtree
// không re-render khi điều hướng cùng-pathname-khác-query:
// (1) mount + pathname đổi → đọc window.location trong effect (không
// hydration mismatch vì prerender giữ navKey=null = inactive);
// (2) event notifyNav() do các trang query bắn ra; (3) popstate.
// Không dùng useSearchParams → không cần Suspense, links prerender lại.
function ChildLinks({ hrefs }: { hrefs: string[] }) {
  const pathname = usePathname();
  const [navKey, setNavKey] = useState<string | null>(null);

  useEffect(() => {
    const sync = () => {
      setNavKey(window.location.pathname + window.location.search);
    };
    sync();
    window.addEventListener('popstate', sync);
    const off = subscribeNav(sync);
    return () => {
      window.removeEventListener('popstate', sync);
      off();
    };
  }, [pathname]);

  return (
    <>
      {hrefs.map((href) => {
        const meta = NAV_LABEL[href];
        if (!meta) return null;
        const active = navKey !== null && isActiveKey(navKey, href);
        return (
          <Link
            key={href}
            href={href}
            style={{
              ...itemStyle(active),
              paddingLeft: 42,
            }}
          >
            {meta.label}
          </Link>
        );
      })}
    </>
  );
}

function BackofficeShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const { currentRole, currentUserId, currentUserName, isAuthenticated, sessionReady, logout } = useBackoffice();

  // 09-19-FIX: TẤT CẢ hooks nằm trên mọi early return — render đi đường nào
  // cũng chạy cùng số hooks (hết lỗi rendered-more-hooks). Thứ tự hooks cố
  // định, không phụ thuộc auth/pathname.
  const [theme, setTheme] = useState<AppTheme>('dark');

  // Đồng bộ với theme đã persisted sau mount (SSR luôn dark → tránh lệch hydration).
  useEffect(() => {
    setTheme(getStoredTheme());
  }, []);

  // 09-01-FIX UAT-002: tree menu expanded state. Default: group containing
  // current route open; user toggles preserved afterwards.
  const [expanded, setExpanded] = useState<Record<string, boolean>>({});
  React.useEffect(() => {
    const hit = NAV_GROUPS.find((g) => groupContains(g, pathname));
    if (hit) {
      setExpanded((prev) => (prev[hit.label] ? prev : { ...prev, [hit.label]: true }));
    }
  }, [pathname]);

  // 09-19(-FIX): guard đăng nhập. Chưa auth mà vào trang con ⇒ về login;
  // đã auth mà ở login ⇒ về dashboard. Chỉ redirect khi session đã ready để
  // không đá nhầm trong nhịp blank đầu. Trang login render trần (không
  // sidebar) để không flash nội dung vận hành trước redirect.
  const isLoginPage = pathname === '/backoffice/login';
  useEffect(() => {
    if (!sessionReady) return;
    if (!isAuthenticated && !isLoginPage) {
      router.replace('/backoffice/login');
    } else if (isAuthenticated && isLoginPage) {
      router.replace('/backoffice');
    }
  }, [sessionReady, isAuthenticated, isLoginPage, router]);

  // Render sau khi mọi hooks đã chạy xong ở trên.
  if (!sessionReady) {
    return null;
  }
  if (isLoginPage) {
    return <>{children}</>;
  }
  if (!isAuthenticated) {
    return null;
  }

  const toggleTheme = () => {
    const next: AppTheme = theme === 'dark' ? 'light' : 'dark';
    setTheme(next);
    applyTheme(next);
  };

  const toggleGroup = (label: string) => {
    setExpanded((prev) => ({ ...prev, [label]: !prev[label] }));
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
          <div style={{
            padding: '8px 24px 4px', fontSize: 11, fontWeight: 700,
            letterSpacing: '1px', color: 'var(--text-muted, #707a8a)',
          }}>
            MENU NHANH
          </div>

          {/* Trang chủ — direct link */}
          <Link key={HOME_HREF} href={HOME_HREF} style={itemStyle(pathname === HOME_HREF)}>
            <span style={{ fontSize: 16 }}>📊</span>
            Trang chủ
          </Link>

          <div style={{
            padding: '12px 24px 4px', fontSize: 11, fontWeight: 700,
            letterSpacing: '1px', color: 'var(--text-muted, #707a8a)',
          }}>
            QUẢN LÝ
          </div>

          {NAV_GROUPS.map((group) => {
            const isOpen = !!expanded[group.label];
            const containsActive = groupContains(group, pathname);
            return (
              <div key={group.label}>
                <button
                  type="button"
                  onClick={() => toggleGroup(group.label)}
                  aria-expanded={isOpen}
                  style={{
                    display: 'flex', alignItems: 'center', gap: 10,
                    padding: '10px 16px', margin: '2px 8px',
                    width: 'calc(100% - 16px)',
                    borderRadius: 'var(--radius-sm, 4px)',
                    background: containsActive ? 'rgba(252,213,53,0.08)' : 'transparent',
                    color: containsActive ? 'var(--primary, #fcd535)' : 'var(--text-secondary, #848e9c)',
                    fontSize: 13, fontWeight: containsActive ? 600 : 400,
                    cursor: 'pointer', border: 'none', textAlign: 'left',
                    transition: 'all 0.15s ease',
                  }}
                >
                  <span style={{ fontSize: 16 }}>{group.icon}</span>
                  <span style={{ flex: 1 }}>{group.label}</span>
                  <span style={{ fontSize: 10 }}>{isOpen ? '▾' : '▸'}</span>
                </button>
                {isOpen && <ChildLinks hrefs={group.hrefs} />}
              </div>
            );
          })}
        </nav>

        {/* Session thật (09-19): identity từ login, nút đăng xuất.
            Role Switcher demo đã gỡ — role lấy từ phiên đăng nhập. */}
        <div style={{ padding: '12px 16px', borderTop: '1px solid var(--hairline-on-dark, #2b3139)', fontSize: 12 }}>
          <div style={{ color: 'var(--text-primary, #eaecef)', fontWeight: 500 }}>{currentUserName}</div>
          <div style={{ color: 'var(--text-tertiary, #5e6673)', fontSize: 11, marginTop: 2 }}>
            {ROLE_LABELS[currentRole]} | {currentUserId}
          </div>
          <button
            type="button"
            onClick={() => { logout(); router.replace('/backoffice/login'); }}
            style={{
              display: 'flex', alignItems: 'center', gap: 6,
              marginTop: 8, padding: '6px 10px', fontSize: 12, fontWeight: 500,
              border: '1px solid var(--hairline-on-dark, #2b3139)',
              borderRadius: 'var(--radius-sm, 4px)',
              background: 'transparent',
              color: 'var(--text-secondary, #848e9c)', cursor: 'pointer', width: '100%',
            }}
          >
            <LogOut size={14} /> Đăng xuất
          </button>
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
            {NAV_ITEMS.find((n) => n.href.split('?')[0] === pathname)?.label || 'Backoffice'}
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
