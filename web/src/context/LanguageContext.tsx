'use client';

import React, { createContext, useContext, useState, useEffect } from 'react';

export type Language = 'vi' | 'en';

interface Translations {
  [key: string]: {
    vi: string;
    en: string;
  };
}

const translations: Translations = {
  // Navigation & General
  login: { vi: 'Đăng nhập', en: 'Login' },
  logout: { vi: 'Đăng xuất', en: 'Logout' },
  username: { vi: 'Tên đăng nhập / Số TK', en: 'Username / Account No' },
  password: { vi: 'Mật khẩu', en: 'Password' },
  forgotPassword: { vi: 'Quên mật khẩu?', en: 'Forgot Password?' },
  openAccount: { vi: 'Mở tài khoản mới', en: 'Open New Account' },
  marketWatch: { vi: 'Bảng Giá Hàng Hóa', en: 'Market Watch' },
  tradingChart: { vi: 'Biểu Đồ Kỹ Thuật', en: 'Trading Chart' },
  orderBookDOM: { vi: 'Sổ Lệnh Độ Sâu (DOM L2)', en: 'DOM L2 Order Book' },
  orderEntry: { vi: 'Đặt Lệnh Phái Sinh', en: 'Order Entry' },
  portfolio: { vi: 'Quản Lý Danh Mục', en: 'Portfolio Management' },
  assets: { vi: 'Tổng Quan Tài Sản', en: 'Asset Summary' },
  security: { vi: 'Trung Tâm Bảo Mật', en: 'Security Center' },
  subAccount: { vi: 'Tiểu khoản', en: 'Sub-Account' },
  
  // Actions
  buyLong: { vi: 'MUA / LONG', en: 'BUY / LONG' },
  sellShort: { vi: 'BÁN / SHORT', en: 'SELL / SHORT' },
  confirm: { vi: 'Xác nhận', en: 'Confirm' },
  cancel: { vi: 'Hủy', en: 'Cancel' },
  save: { vi: 'Lưu thay đổi', en: 'Save Changes' },
  closePosition: { vi: 'Đóng vị thế', en: 'Close Position' },
  modifyOrder: { vi: 'Sửa lệnh', en: 'Modify Order' },
  cancelOrder: { vi: 'Hủy lệnh', en: 'Cancel Order' },
  
  // First-time password modal
  firstTimeLoginTitle: { vi: 'Thiết Lập Mật Khẩu Lần Đầu', en: 'First-Time Password Setup' },
  firstTimeLoginNotice: { vi: 'Vì mục đích bảo mật, Quý khách vui lòng đổi Mật khẩu Đăng nhập và Mật khẩu Giao dịch (PIN) trong lần đăng nhập đầu tiên.', en: 'For security purposes, please update your Login Password and Trading PIN on your first login.' },
  newPassword: { vi: 'Mật khẩu đăng nhập mới', en: 'New Login Password' },
  confirmNewPassword: { vi: 'Nhập lại Mật khẩu mới', en: 'Confirm New Password' },
  newPin: { vi: 'Mật khẩu giao dịch (PIN) mới', en: 'New Trading PIN' },
  confirmNewPin: { vi: 'Nhập lại PIN mới', en: 'Confirm New PIN' },
};

interface LanguageContextType {
  language: Language;
  setLanguage: (lang: Language) => void;
  t: (key: string) => string;
}

const LanguageContext = createContext<LanguageContextType | undefined>(undefined);

export const LanguageProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [language, setLanguageState] = useState<Language>('vi');

  useEffect(() => {
    const savedLang = localStorage.getItem('fcom_language') as Language;
    if (savedLang === 'vi' || savedLang === 'en') {
      setLanguageState(savedLang);
    }
  }, []);

  const setLanguage = (lang: Language) => {
    setLanguageState(lang);
    localStorage.setItem('fcom_language', lang);
  };

  const t = (key: string): string => {
    if (translations[key]) {
      return translations[key][language];
    }
    return key;
  };

  return (
    <LanguageContext.Provider value={{ language, setLanguage, t }}>
      {children}
    </LanguageContext.Provider>
  );
};

export const useLanguage = (): LanguageContextType => {
  const context = useContext(LanguageContext);
  if (!context) {
    throw new Error('useLanguage must be used within a LanguageProvider');
  }
  return context;
};
