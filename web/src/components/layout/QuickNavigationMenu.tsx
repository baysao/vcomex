'use client';

import React from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { TrendingUp, BarChart2, DollarSign, UserCheck, Wrench, HelpCircle, Settings } from 'lucide-react';

export default function QuickNavigationMenu() {
  const pathname = usePathname();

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
    <div className="fixed bottom-3 left-1/2 -translate-x-1/2 z-40 bg-[#1e2329]/95 backdrop-blur border border-[#fcd535]/40 rounded-full px-4 py-2 shadow-2xl flex items-center space-x-1 text-xs">
      {navItems.map((item) => {
        const Icon = item.icon;
        const isActive = pathname === item.path;

        return (
          <Link
            key={item.path}
            href={item.path}
            className={`flex items-center space-x-1.5 px-3 py-1.5 rounded-full transition-all ${
              isActive
                ? 'bg-[#fcd535] text-[#181a20] font-bold shadow-md'
                : 'text-[#eaecef] hover:text-[#fcd535] hover:bg-[#2b3139]'
            }`}
          >
            <Icon className="w-3.5 h-3.5" />
            <span className="hidden md:inline whitespace-nowrap">{item.label}</span>
          </Link>
        );
      })}
    </div>
  );
}
