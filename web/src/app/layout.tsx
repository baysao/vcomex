import type { Metadata } from 'next';
import './globals.css';
import { AuthProvider } from '@/context/AuthContext';
import { LanguageProvider } from '@/context/LanguageContext';
import QuickNavigationMenu from '@/components/layout/QuickNavigationMenu';

export const metadata: Metadata = {
  title: 'SACT Pro Trading Workstation | Sàn Giao Dịch Phái Sinh Hàng Hóa',
  description: 'Nền tảng giao dịch trực tuyến phái sinh hàng hóa tốc độ siêu cao chuẩn MXV và quốc tế',
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="vi" suppressHydrationWarning>
      <head>
        {/* No-flash theme: áp data-theme đã lưu trước first paint (xem lib/theme.ts).
            suppressHydrationWarning vì attribute chỉ tồn tại ở client. */}
        <script
          dangerouslySetInnerHTML={{
            __html: `(function(){try{var t=localStorage.getItem('fcom-theme');if(t==='light'){document.documentElement.setAttribute('data-theme','light');document.documentElement.classList.add('light-mode');}}catch(e){}})();`,
          }}
        />
      </head>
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
