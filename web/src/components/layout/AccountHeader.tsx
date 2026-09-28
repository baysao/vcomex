'use client';

import React, { useState } from 'react';
import { AccountSummary, MarginStatus } from '@/types/trading';
import { ShieldCheck, AlertTriangle, Radio, Keyboard, ChevronDown, LogOut, User, Globe, Sun, Moon } from 'lucide-react';
import { useAuth } from '@/context/AuthContext';
import { useLanguage } from '@/context/LanguageContext';
import { applyTheme, getStoredTheme, type AppTheme } from '@/lib/theme';

interface AccountHeaderProps {
  account: AccountSummary;
  wsLatencyMs: number;
  wsConnected: boolean;
  onOpenHotkeysModal: () => void;
}

export const AccountHeader: React.FC<AccountHeaderProps> = ({
  account,
  wsLatencyMs,
  wsConnected,
  onOpenHotkeysModal,
}) => {
  const { user, subAccounts, activeSubAccount, switchSubAccount, logout } = useAuth();
  const { language, setLanguage, t } = useLanguage();
  const [showSubMenu, setShowSubMenu] = useState(false);
  const [showUserMenu, setShowUserMenu] = useState(false);
  const [theme, setTheme] = useState<AppTheme>('dark');

  // Đồng bộ với theme đã persisted sau mount (SSR luôn dark → tránh lệch hydration).
  React.useEffect(() => {
    setTheme(getStoredTheme());
  }, []);

  const toggleTheme = () => {
    const next: AppTheme = theme === 'dark' ? 'light' : 'dark';
    setTheme(next);
    applyTheme(next);
  };

  const getMarginBadge = (status: MarginStatus) => {
    switch (status) {
      case 'SAFE':
        return {
          label: 'AN TOÀN',
          bg: 'rgba(14, 203, 129, 0.15)',
          color: 'var(--trading-up)',
          border: '1px solid var(--trading-up)',
        };
      case 'WARNING':
        return {
          label: 'CẢNH BÁO',
          bg: 'rgba(252, 213, 53, 0.15)',
          color: 'var(--primary)',
          border: '1px solid var(--primary)',
        };
      case 'CALL_MARGIN':
        return {
          label: 'CALL MARGIN',
          bg: 'rgba(245, 172, 55, 0.2)',
          color: 'var(--trading-ref)',
          border: '1px solid var(--trading-ref)',
        };
      case 'FORCE_CLOSE':
        return {
          label: 'FORCE CLOSE',
          bg: 'rgba(246, 70, 93, 0.25)',
          color: 'var(--trading-down)',
          border: '1px solid var(--trading-down)',
        };
    }
  };

  const badge = getMarginBadge(account.marginStatus);

  return (
    <header
      style={{
        height: '50px',
        backgroundColor: 'var(--surface-card-dark)',
        borderBottom: '1px solid var(--hairline-on-dark)',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        padding: '0 16px',
        userSelect: 'none',
        position: 'relative',
        zIndex: 40,
      }}
    >
      {/* Brand & Account Selector */}
      <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
          <div
            style={{
              width: '28px',
              height: '28px',
              backgroundColor: 'var(--primary)',
              borderRadius: 'var(--radius-sm)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              fontWeight: 900,
              fontSize: '16px',
              color: 'var(--on-primary)',
            }}
          >
            F
          </div>
          <div>
            <div style={{ fontWeight: 800, fontSize: '15px', color: 'var(--text-on-dark)', letterSpacing: '-0.3px' }}>
              SACT <span style={{ color: 'var(--primary)', fontSize: '11px', fontWeight: 600 }}>PRO</span>
            </div>
          </div>
        </div>

        {/* Sub-account picker */}
        <div style={{ position: 'relative' }}>
          <button
            type="button"
            onClick={() => setShowSubMenu(!showSubMenu)}
            style={{
              display: 'flex',
              alignItems: 'center',
              gap: '6px',
              backgroundColor: 'var(--canvas-dark)',
              padding: '4px 10px',
              borderRadius: 'var(--radius-sm)',
              border: '1px solid var(--hairline-on-dark)',
              fontSize: '12px',
              cursor: 'pointer',
              color: 'var(--text-on-dark)',
            }}
          >
            <span style={{ color: 'var(--text-muted)' }}>{t('subAccount')}:</span>
            <strong>{activeSubAccount?.subAccountNo || account.subAccountNo}</strong>
            <span style={{ fontSize: '10px', color: 'var(--primary)', backgroundColor: 'var(--surface-card-dark)', padding: '1px 4px', borderRadius: '2px' }}>
              {activeSubAccount?.accountType || 'MXV'}
            </span>
            <ChevronDown size={14} color="var(--text-muted)" />
          </button>

          {showSubMenu && (
            <div
              style={{
                position: 'absolute',
                top: '100%',
                left: 0,
                marginTop: '4px',
                width: '180px',
                backgroundColor: 'var(--surface-card-dark, #1e2329)',
                border: '1px solid var(--hairline-on-dark, #2b3139)',
                borderRadius: '4px',
                boxShadow: '0 8px 16px rgba(0,0,0,0.5)',
                overflow: 'hidden',
                zIndex: 50,
              }}
            >
              {subAccounts.map((sa) => (
                <div
                  key={sa.subAccountNo}
                  onClick={() => {
                    switchSubAccount(sa.subAccountNo);
                    setShowSubMenu(false);
                  }}
                  style={{
                    padding: '8px 12px',
                    fontSize: '12px',
                    color: sa.subAccountNo === activeSubAccount?.subAccountNo ? 'var(--primary, #fcd535)' : 'var(--text-body, #eaecef)',
                    cursor: 'pointer',
                    backgroundColor: sa.subAccountNo === activeSubAccount?.subAccountNo ? 'var(--canvas-dark, #0b0e11)' : 'transparent',
                    display: 'flex',
                    justifyContent: 'space-between',
                  }}
                >
                  <span>{sa.subAccountNo}</span>
                  <span style={{ fontSize: '10px', color: 'var(--text-muted, #707a8a)' }}>{sa.accountType}</span>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* Financial Metrics Dashboard */}
      <div style={{ display: 'flex', alignItems: 'center', gap: '20px' }}>
        <div>
          <div style={{ fontSize: '10.5px', color: 'var(--text-muted)' }}>Tài Sản Ròng (NAV)</div>
          <div style={{ fontSize: '13px', fontWeight: 700, color: 'var(--text-on-dark)' }} className="tabular-nums">
            {account.totalEquityVND.toLocaleString('vi-VN')} <span style={{ fontSize: '10px', color: 'var(--text-muted)' }}>VND</span>
          </div>
        </div>

        <div>
          <div style={{ fontSize: '10.5px', color: 'var(--text-muted)' }}>Ký Quỹ Khả Dụng</div>
          <div style={{ fontSize: '13px', fontWeight: 700, color: 'var(--trading-up)' }} className="tabular-nums">
            {account.usableMarginVND.toLocaleString('vi-VN')} <span style={{ fontSize: '10px', color: 'var(--text-muted)' }}>VND</span>
          </div>
        </div>

        <div>
          <div style={{ fontSize: '10.5px', color: 'var(--text-muted)' }}>Tiền Mặt MXV</div>
          <div style={{ fontSize: '13px', fontWeight: 600, color: 'var(--text-body)' }} className="tabular-nums">
            {account.cashMXV.toLocaleString('vi-VN')} <span style={{ fontSize: '10px', color: 'var(--text-muted)' }}>VND</span>
          </div>
        </div>

        {/* Margin Ratio Gauge */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '8px', paddingLeft: '8px', borderLeft: '1px solid var(--hairline-on-dark)' }}>
          <div>
            <div style={{ fontSize: '10.5px', color: 'var(--text-muted)' }}>Tỷ Lệ Ký Quỹ</div>
            <div style={{ fontSize: '14px', fontWeight: 800, color: badge.color }} className="tabular-nums">
              {account.marginRatio.toFixed(1)}%
            </div>
          </div>
          <div
            style={{
              padding: '3px 8px',
              borderRadius: 'var(--radius-pill)',
              backgroundColor: badge.bg,
              color: badge.color,
              border: badge.border,
              fontSize: '10px',
              fontWeight: 700,
            }}
            className="pulse-status"
          >
            {badge.label}
          </div>
        </div>
      </div>

      {/* Latency, Language, User Status & Logout */}
      <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
        {/* Language switch */}
        <button
          type="button"
          onClick={() => setLanguage(language === 'vi' ? 'en' : 'vi')}
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: '4px',
            padding: '4px 8px',
            backgroundColor: 'var(--canvas-dark)',
            border: '1px solid var(--hairline-on-dark)',
            borderRadius: 'var(--radius-sm)',
            color: 'var(--primary, #fcd535)',
            fontSize: '11px',
            fontWeight: 700,
            cursor: 'pointer',
          }}
        >
          <Globe size={13} />
          <span>{language.toUpperCase()}</span>
        </button>

        {/* Hotkeys Cheatsheet trigger */}
        <button
          type="button"
          onClick={onOpenHotkeysModal}
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: '4px',
            padding: '4px 8px',
            backgroundColor: 'var(--canvas-dark)',
            border: '1px solid var(--hairline-on-dark)',
            borderRadius: 'var(--radius-sm)',
            color: 'var(--text-body)',
            fontSize: '11px',
            cursor: 'pointer',
          }}
          title="Bảng phím tắt giao dịch nhanh"
        >
          <Keyboard size={13} color="var(--primary)" />
          <span>Phím tắt</span>
        </button>

        {/* Theme toggle Sáng/Tối (UAT-004) */}
        <button
          type="button"
          onClick={toggleTheme}
          title={theme === 'dark' ? 'Chuyển sang giao diện Sáng' : 'Chuyển sang giao diện Tối'}
          aria-label={theme === 'dark' ? 'Chuyển sang giao diện Sáng' : 'Chuyển sang giao diện Tối'}
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: '4px',
            padding: '4px 8px',
            backgroundColor: 'var(--canvas-dark)',
            border: '1px solid var(--hairline-on-dark)',
            borderRadius: 'var(--radius-sm)',
            color: 'var(--primary, #fcd535)',
            fontSize: '11px',
            cursor: 'pointer',
          }}
        >
          {theme === 'dark' ? <Sun size={13} /> : <Moon size={13} />}
        </button>

        {/* WebSocket Connection indicator */}
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: '5px',
            fontSize: '11px',
            color: wsConnected ? 'var(--trading-up)' : 'var(--trading-down)',
          }}
          className="tabular-nums"
        >
          <Radio size={12} />
          <span>{wsConnected ? `${wsLatencyMs}ms` : 'Mất kết nối'}</span>
        </div>

        {/* User Account & Logout Menu */}
        <div style={{ position: 'relative' }}>
          <button
            type="button"
            onClick={() => setShowUserMenu(!showUserMenu)}
            style={{
              display: 'flex',
              alignItems: 'center',
              gap: '6px',
              padding: '4px 8px',
              backgroundColor: 'var(--surface-card-dark, #1e2329)',
              border: '1px solid var(--hairline-on-dark, #2b3139)',
              borderRadius: '4px',
              color: 'var(--text-on-dark, #ffffff)',
              fontSize: '11px',
              cursor: 'pointer',
            }}
          >
            <User size={13} color="var(--primary, #fcd535)" />
            <span style={{ fontWeight: 600, color: 'var(--text-on-dark, #ffffff)' }}>{user?.fullName || 'NĐT'}</span>
            <ChevronDown size={12} color="var(--text-muted, #707a8a)" />
          </button>

          {showUserMenu && (
            <div
              style={{
                position: 'absolute',
                top: '100%',
                right: 0,
                marginTop: '4px',
                width: '160px',
                backgroundColor: 'var(--surface-card-dark, #1e2329)',
                border: '1px solid var(--hairline-on-dark, #2b3139)',
                borderRadius: '4px',
                boxShadow: '0 8px 16px rgba(0,0,0,0.5)',
                overflow: 'hidden',
                zIndex: 50,
              }}
            >
              <div
                onClick={() => {
                  logout();
                  setShowUserMenu(false);
                }}
                style={{
                  padding: '10px 12px',
                  fontSize: '12px',
                  color: 'var(--trading-down, #f6465d)',
                  cursor: 'pointer',
                  display: 'flex',
                  alignItems: 'center',
                  gap: '8px',
                }}
              >
                <LogOut size={14} />
                <span>{t('logout')}</span>
              </div>
            </div>
          )}
        </div>
      </div>
    </header>
  );
};
