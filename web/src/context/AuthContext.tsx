'use client';

import React, { createContext, useContext, useState, useEffect } from 'react';
import { UserProfile, SubAccountInfo } from '@/types/auth';
import { getStoredTradingSession, investorLogin, investorLogout, sactLogin, storeTradingSession, InvestorUser } from '@/lib/tradingAuth';

interface AuthContextType {
  user: UserProfile | null;
  subAccounts: SubAccountInfo[];
  activeSubAccount: SubAccountInfo | null;
  isAuthenticated: boolean;
  sessionReady: boolean;
  isFirstLogin: boolean;
  login: (username: string, pass: string, opts?: { forceChange?: boolean; mode?: 'fcom' | 'sact' }) => Promise<boolean>;
  logout: () => void;
  changeFirstTimePassword: (newPass: string, newPin: string) => Promise<boolean>;
  switchSubAccount: (subAccountNo: string) => void;
}

const initialSubAccounts: SubAccountInfo[] = [
  // 07-13: hai số này PHẢI khớp `seedSubs` của server (`devSubPrefix 045C10000`
  // + số thứ tự + `-1`), vì WS gateway chỉ mở cho sub trong `knownSubs` (lạ là
  // 403). Đây là dữ liệu dev ở cả hai đầu — tiểu khoản thật của investor sẽ do
  // API trả về ở 07-16, lúc đó xoá hằng này.
  { subAccountNo: '045C100001-1', accountType: 'MARGIN', status: 'ACTIVE', currency: 'VND', isDefault: true },
  { subAccountNo: '045C100002-1', accountType: 'NORMAL', status: 'ACTIVE', currency: 'VND', isDefault: false },
];

// 07-14: hằng `mockUser` đã xoá — đăng nhập so bằng API thật, không còn so
// `pass === '123456'` trong trình duyệt (UAT-002). API `users` không trả
// `fullName`/`identityNo` (bảng `users` không có 2 cột đó) nên map rỗng;
// không component investor nào đọc 2 field này (đã grep 2026-10-05).

const AuthContext = createContext<AuthContextType | undefined>(undefined);

const toUserProfile = (apiUser: InvestorUser): UserProfile => ({
  userId: String(apiUser.user_id),
  username: apiUser.username,
  fullName: '',
  email: apiUser.email ?? '',
  phone: apiUser.phone_number ?? '',
  identityNo: '',
  isFirstLogin: false,
  twoFactorEnabled: apiUser.is_two_factor_enabled === true,
  twoFactorMethod: 'TOTP',
});

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  // 07-02-FIX UAT-001: khởi đầu CHƯA đăng nhập để `/` hiện landing page.
  // Demo đăng nhập qua login form (mockUser bên dưới) như trước.
  const [user, setUser] = useState<UserProfile | null>(null);
  const [subAccounts, setSubAccounts] = useState<SubAccountInfo[]>(initialSubAccounts);
  const [activeSubAccount, setActiveSubAccount] = useState<SubAccountInfo | null>(initialSubAccounts[0]);
  const [isAuthenticated, setIsAuthenticated] = useState<boolean>(false);
  const [sessionReady, setSessionReady] = useState<boolean>(false);
  const [isFirstLogin, setIsFirstLogin] = useState<boolean>(false);

  useEffect(() => {
    const session = getStoredTradingSession();
    if (session) {
      setUser(toUserProfile(session.user));
      setIsAuthenticated(true);
    }
    setSessionReady(true);
  }, []);

  const login = async (username: string, pass: string, opts?: { forceChange?: boolean; mode?: 'fcom' | 'sact' }): Promise<boolean> => {
    // 07-14: đăng nhập bằng API thật (`POST /api/v1/trading/auth/login`).
    // 07-08: handoff quên-pass qua sessionStorage (forgot step 3 đặt cờ trước
    // khi về /login); opts.forceChange là API cho đổi-bắt-buộc (server hiện
    // chưa trả cờ này — chỉ client quyết từ 2 nguồn dưới).
    let forceChange = opts?.forceChange === true;
    try {
      if (sessionStorage.getItem('sact_force_change') === '1') {
        forceChange = true;
        sessionStorage.removeItem('sact_force_change');
      }
    } catch {
      /* SSR/storage không khả dụng — bỏ qua cờ */
    }
    // Lỗi server hiện nguyên văn (không map lại), đăng nhập thất bại ⇒ false
    // chứ không throw — giữ đúng hợp đồng cũ của hook.
    // 07-35: mode SACT verify qua gateway ở server, nhận cùng phiên INVESTOR.
    let result;
    try {
      result = opts?.mode === 'sact' ? await sactLogin(username, pass) : await investorLogin(username, pass);
    } catch {
      return false;
    }
    storeTradingSession({ user: result.user, token: result.token, expiresAt: result.expires_at });
    const loggedUser: UserProfile = { ...toUserProfile(result.user), isFirstLogin: forceChange };
    setUser(loggedUser);
    setIsAuthenticated(true);
    setIsFirstLogin(loggedUser.isFirstLogin);
    return true;
  };

  const logout = () => {
    // 07-14: investor chưa có endpoint thu hồi token phía server nên logout chỉ
    // xoá phiên local (xem `investorLogout`). Token tự hết hạn theo expires_at.
    // `void` vì `logout` của hook là sync còn xoá session là async fire-and-forget.
    void investorLogout();
    setUser(null);
    setIsAuthenticated(false);
    setIsFirstLogin(false);
  };

  const changeFirstTimePassword = async (newPass: string, newPin: string): Promise<boolean> => {
    if (user) {
      setUser({ ...user, isFirstLogin: false });
      setIsFirstLogin(false);
    }
    return true;
  };

  const switchSubAccount = (subAccountNo: string) => {
    const found = subAccounts.find((sa) => sa.subAccountNo === subAccountNo);
    if (found) {
      setActiveSubAccount(found);
    }
  };

  return (
    <AuthContext.Provider
      value={{
        user,
        subAccounts,
        activeSubAccount,
        isAuthenticated,
        sessionReady,
        isFirstLogin,
        login,
        logout,
        changeFirstTimePassword,
        switchSubAccount,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = (): AuthContextType => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};
