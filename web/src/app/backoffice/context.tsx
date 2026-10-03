'use client';

// 09-19 — Session đăng nhập Backoffice thật (thay user cứng `user-002`).
//
// Đăng nhập qua `authApi.login` (endpoint 09-18); phiên `{user, token,
// expiresAt}` lưu trong state + `localStorage` để reload giữ phiên.
// Hết hạn theo `expires_at` ⇒ coi như chưa đăng nhập. Logout xóa cả hai.
// KHÔNG lưu password ở bất kỳ đâu.

import React, { createContext, useContext, useState } from 'react';
import {
  login as apiLogin,
  logout as apiLogout,
  getStoredSession,
  storeSession,
  type BackofficeSession,
} from '@/lib/authApi';

type Role = 'ROLE_MAKER' | 'ROLE_CHECKER' | 'ROLE_ADMIN';

interface BackofficeContextType {
  currentRole: Role;
  currentUserId: string;
  currentUserName: string;
  isAuthenticated: boolean;
  login: (username: string, password: string) => Promise<boolean>;
  logout: () => void;
}

/** Map role backend (ADMIN/RISK_MANAGER/CHECKER/MAKER) sang Role của layout.
 *  Role lạ (RISK_MANAGER, tương lai) ⇒ ROLE_CHECKER: mức hiển thị an toàn,
 *  không phải phân quyền thật (phân quyền UI theo role để plan riêng). */
function roleFromBackend(role: string): Role {
  switch (role) {
    case 'ADMIN':
      return 'ROLE_ADMIN';
    case 'CHECKER':
      return 'ROLE_CHECKER';
    case 'MAKER':
      return 'ROLE_MAKER';
    default:
      return 'ROLE_CHECKER';
  }
}

const BackofficeContext = createContext<BackofficeContextType>({
  currentRole: 'ROLE_CHECKER',
  currentUserId: '',
  currentUserName: '',
  isAuthenticated: false,
  login: async () => false,
  logout: () => {},
});

export function useBackoffice() {
  return useContext(BackofficeContext);
}

export function BackofficeProvider({ children }: { children: React.ReactNode }) {
  // Lazy init từ localStorage; getStoredSession đã bọc try/catch cho SSR
  // và tự loại session hết hạn.
  const [session, setSession] = useState<BackofficeSession | null>(() => getStoredSession());

  const login = async (username: string, password: string): Promise<boolean> => {
    // Lỗi (AuthApiError) ném thẳng cho caller hiện message — không nuốt.
    const result = await apiLogin(username, password);
    const next: BackofficeSession = {
      user: result.user,
      token: result.token,
      expiresAt: result.expires_at,
    };
    storeSession(next);
    setSession(next);
    return true;
  };

  const logout = () => {
    apiLogout();
    setSession(null);
  };

  const user = session?.user ?? null;

  return (
    <BackofficeContext.Provider value={{
      currentRole: user ? roleFromBackend(user.role) : 'ROLE_CHECKER',
      currentUserId: user?.id ?? '',
      currentUserName: user?.full_name ?? '',
      isAuthenticated: session !== null,
      login,
      logout,
    }}>
      {children}
    </BackofficeContext.Provider>
  );
}
