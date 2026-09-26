'use client';

import React, { createContext, useContext, useState, useEffect } from 'react';
import { UserProfile, SubAccountInfo } from '@/types/auth';

interface AuthContextType {
  user: UserProfile | null;
  subAccounts: SubAccountInfo[];
  activeSubAccount: SubAccountInfo | null;
  isAuthenticated: boolean;
  isFirstLogin: boolean;
  login: (username: string, pass: string) => Promise<boolean>;
  logout: () => void;
  changeFirstTimePassword: (newPass: string, newPin: string) => Promise<boolean>;
  switchSubAccount: (subAccountNo: string) => void;
}

const initialSubAccounts: SubAccountInfo[] = [
  { subAccountNo: '045C000123-1', accountType: 'MARGIN', status: 'ACTIVE', currency: 'VND', isDefault: true },
  { subAccountNo: '045C000123-2', accountType: 'NORMAL', status: 'ACTIVE', currency: 'VND', isDefault: false },
];

const mockUser: UserProfile = {
  userId: 'USR-8829',
  username: '045C000123',
  fullName: 'Nguyn Vn A',
  email: 'nguyenvana@fcom.vn',
  phone: '0988123456',
  identityNo: '001092008899',
  isFirstLogin: false,
  twoFactorEnabled: true,
  twoFactorMethod: 'TOTP',
};

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<UserProfile | null>(mockUser);
  const [subAccounts, setSubAccounts] = useState<SubAccountInfo[]>(initialSubAccounts);
  const [activeSubAccount, setActiveSubAccount] = useState<SubAccountInfo | null>(initialSubAccounts[0]);
  const [isAuthenticated, setIsAuthenticated] = useState<boolean>(true);
  const [isFirstLogin, setIsFirstLogin] = useState<boolean>(false);

  const login = async (username: string, pass: string): Promise<boolean> => {
    // Giả lập logic đăng nhập thành công
    const loggedUser: UserProfile = {
      ...mockUser,
      username,
      isFirstLogin: pass === '123456', // nếu MK là 123456 -> Đổi mật khẩu lần đầu
    };
    setUser(loggedUser);
    setIsAuthenticated(true);
    setIsFirstLogin(loggedUser.isFirstLogin);
    return true;
  };

  const logout = () => {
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
