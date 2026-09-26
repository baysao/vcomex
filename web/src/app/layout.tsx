import type { Metadata } from 'next';
import './globals.css';
import { AuthProvider } from '@/context/AuthContext';
import { LanguageProvider } from '@/context/LanguageContext';
import QuickNavigationMenu from '@/components/layout/QuickNavigationMenu';

export const metadata: Metadata = {
  title: 'FCom Pro Trading Workstation | Sàn Giao Dịch Phái Sinh Hàng Hóa',
  description: 'Nền tảng giao dịch trực tuyến phái sinh hàng hóa tốc độ siêu cao chuẩn MXV và quốc tế',
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="vi">
      <body>
        <LanguageProvider>
          <AuthProvider>
            {children}
            <QuickNavigationMenu />
          </AuthProvider>
        </LanguageProvider>
      </body>
    </html>
  );
}
