'use client';

import React, { useState } from 'react';
import { Headphones, BookOpen, MapPin, Phone, Mail, MessageSquare, QrCode, FileText } from 'lucide-react';

interface MXVContractSpec {
  commodity: string;
  contractCode: string;
  exchange: string;
  contractSize: string;
  tickSize: string;
  tickValueUSD: number;
  initialMarginPct: number;
  tradingHours: string;
}

const MXV_SPECS: MXVContractSpec[] = [
  {
    commodity: 'Lúa mì (Wheat)',
    contractCode: 'ZWE',
    exchange: 'CBOT (Mỹ)',
    contractSize: '5,000 giạ (~136 tấn)',
    tickSize: '0.25 cent/giạ',
    tickValueUSD: 12.5,
    initialMarginPct: 10.0,
    tradingHours: '07:00 - 19:45 & 01:00 - 04:00',
  },
  {
    commodity: 'Dầu thô WTI (Crude Oil)',
    contractCode: 'CLE',
    exchange: 'NYMEX (Mỹ)',
    contractSize: '1,000 thùng (~159,000 lít)',
    tickSize: '0.01 USD/thùng',
    tickValueUSD: 10.0,
    initialMarginPct: 12.0,
    tradingHours: '05:00 - 04:00 (Hôm sau)',
  },
  {
    commodity: 'Ngô (Corn)',
    contractCode: 'ZCE',
    exchange: 'CBOT (Mỹ)',
    contractSize: '5,000 giạ (~127 tấn)',
    tickSize: '0.25 cent/giạ',
    tickValueUSD: 12.5,
    initialMarginPct: 10.0,
    tradingHours: '07:00 - 19:45 & 01:00 - 04:00',
  },
  {
    commodity: 'Đậu tương (Soybeans)',
    contractCode: 'ZSE',
    exchange: 'CBOT (Mỹ)',
    contractSize: '5,000 giạ (~136 tấn)',
    tickSize: '0.25 cent/giạ',
    tickValueUSD: 12.5,
    initialMarginPct: 10.0,
    tradingHours: '07:00 - 19:45 & 01:00 - 04:00',
  },
];

export default function SupportCenter() {
  const [activeSubTab, setActiveSubTab] = useState<'HOTLINE' | 'SPECS' | 'BRANCHES'>('HOTLINE');

  return (
    <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl space-y-6">
      <div className="flex items-center justify-between border-b border-[#2b3139] pb-3">
        <div className="flex items-center space-x-2">
          <Headphones className="w-5 h-5 text-[#fcd535]" />
          <h2 className="text-sm font-bold text-white uppercase tracking-wider">
            Trung Tâm Trợ Giúp &amp; Tư Vấn Khách Hàng (HDSD 3.6)
          </h2>
        </div>
      </div>

      {/* Sub Tabs */}
      <div className="flex border-b border-[#2b3139] space-x-2 text-xs font-bold">
        <button
          type="button"
          onClick={() => setActiveSubTab('HOTLINE')}
          className={`px-4 py-2 border-b-2 transition-colors ${
            activeSubTab === 'HOTLINE'
              ? 'border-[#fcd535] text-[#fcd535]'
              : 'border-transparent text-[#707a8a] hover:text-white'
          }`}
        >
          1. Tổng Đài 24/7 &amp; Môi Giới Phụ Trách
        </button>

        <button
          type="button"
          onClick={() => setActiveSubTab('SPECS')}
          className={`px-4 py-2 border-b-2 transition-colors ${
            activeSubTab === 'SPECS'
              ? 'border-[#fcd535] text-[#fcd535]'
              : 'border-transparent text-[#707a8a] hover:text-white'
          }`}
        >
          2. Sổ Tay Thông Số Hợp Đồng MXV
        </button>

        <button
          type="button"
          onClick={() => setActiveSubTab('BRANCHES')}
          className={`px-4 py-2 border-b-2 transition-colors ${
            activeSubTab === 'BRANCHES'
              ? 'border-[#fcd535] text-[#fcd535]'
              : 'border-transparent text-[#707a8a] hover:text-white'
          }`}
        >
          3. Mạng Lưới Chi Nhánh FCom
        </button>
      </div>

      {/* Tab 1: Hotline & Careby Broker */}
      {activeSubTab === 'HOTLINE' && (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6 text-xs">
          {/* FCom Support Hotline */}
          <div className="p-4 bg-[#0b0e11] border border-[#2b3139] rounded space-y-3">
            <div className="font-bold text-[#fcd535] flex items-center text-sm">
              <Phone className="w-4 h-4 mr-2" /> Tổng Đài Hỗ Trợ Kỹ Thuật 24/7
            </div>
            <div className="space-y-2 text-[#eaecef]">
              <div className="flex items-center justify-between p-2.5 bg-[#1e2329] rounded">
                <span>Hotline Đặt Lệnh Qua Điện Thoại:</span>
                <span className="font-mono font-bold text-[#0ecb81] text-sm">1900 6868 (Ext 1)</span>
              </div>
              <div className="flex items-center justify-between p-2.5 bg-[#1e2329] rounded">
                <span>Hỗ Trợ Nộp / Rút Tiền &amp; Kế Toán:</span>
                <span className="font-mono font-bold text-white text-sm">1900 6868 (Ext 2)</span>
              </div>
              <div className="flex items-center justify-between p-2.5 bg-[#1e2329] rounded">
                <span>Email Hỗ Trợ Khách Hàng:</span>
                <span className="font-mono text-[#fcd535]">support@fcom.vn</span>
              </div>
            </div>
          </div>

          {/* Broker Careby Information */}
          <div className="p-4 bg-[#0b0e11] border border-[#2b3139] rounded space-y-3">
            <div className="font-bold text-[#0ecb81] flex items-center text-sm">
              <MessageSquare className="w-4 h-4 mr-2" /> Chuyên Viên Tư Vấn Phụ Trách (Careby)
            </div>
            <div className="flex items-center space-x-4 p-3 bg-[#1e2329] rounded">
              <div className="w-12 h-12 rounded-full bg-[#fcd535] text-[#181a20] font-bold flex items-center justify-center text-lg">
                NV
              </div>
              <div>
                <div className="font-bold text-white text-sm">NGUYỄN VĂN HẢI</div>
                <div className="text-[11px] text-[#707a8a]">Mã TVKD: FCOM-8899 | Trưởng Phòng Tư Vấn</div>
                <div className="text-xs text-[#0ecb81] font-mono font-bold mt-0.5">SĐT: 0988.123.456</div>
              </div>
            </div>

            <div className="p-3 bg-[rgba(252,213,53,0.08)] border border-[#fcd535] rounded flex items-center justify-between">
              <div className="text-[11px] text-white">Quét mã QR để nhắn tin trực tiếp qua Zalo / Telegram</div>
              <QrCode className="w-10 h-10 text-[#fcd535]" />
            </div>
          </div>
        </div>
      )}

      {/* Tab 2: MXV Contract Specs Table */}
      {activeSubTab === 'SPECS' && (
        <div className="space-y-3">
          <div className="text-xs text-[#707a8a]">
            Bảng quy chuẩn thông số kỹ thuật các sản phẩm Hàng hóa Phái sinh đang niêm yết tại Sở Giao dịch Hàng hóa Việt Nam (MXV).
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs border-collapse">
              <thead>
                <tr className="bg-[#0b0e11] text-[#707a8a] border-b border-[#2b3139]">
                  <th className="p-2.5">SẢN PHẨM HÀNG HÓA</th>
                  <th className="p-2.5">MÃ HĐ</th>
                  <th className="p-2.5">SỞ GD LIÊN THÔNG</th>
                  <th className="p-2.5">QUY MÔ HỢP ĐỒNG</th>
                  <th className="p-2.5">TICK SIZE</th>
                  <th className="p-2.5 text-right">GIÁ TRỊ TICK (USD)</th>
                  <th className="p-2.5 text-right">KÝ QUỸ BAN ĐẦU (%)</th>
                  <th className="p-2.5">GIỜ GIAO DỊCH (VN)</th>
                </tr>
              </thead>
              <tbody>
                {MXV_SPECS.map((spec) => (
                  <tr
                    key={spec.contractCode}
                    className="border-b border-[#2b3139] hover:bg-[#2b3139] transition-colors tabular-nums"
                  >
                    <td className="p-2.5 font-bold text-white">{spec.commodity}</td>
                    <td className="p-2.5 font-mono font-bold text-[#fcd535]">{spec.contractCode}</td>
                    <td className="p-2.5 text-[#eaecef]">{spec.exchange}</td>
                    <td className="p-2.5 text-[#eaecef]">{spec.contractSize}</td>
                    <td className="p-2.5 font-mono text-[#eaecef]">{spec.tickSize}</td>
                    <td className="p-2.5 text-right font-mono font-bold text-[#0ecb81]">
                      ${spec.tickValueUSD.toFixed(2)}
                    </td>
                    <td className="p-2.5 text-right font-mono font-bold text-white">
                      {spec.initialMarginPct.toFixed(1)}%
                    </td>
                    <td className="p-2.5 text-[#707a8a] text-[11px] font-mono">{spec.tradingHours}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* Tab 3: Branch Network */}
      {activeSubTab === 'BRANCHES' && (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
          <div className="p-4 bg-[#0b0e11] border border-[#2b3139] rounded space-y-2">
            <div className="font-bold text-white text-sm flex items-center">
              <MapPin className="w-4 h-4 mr-1 text-[#fcd535]" /> Trụ Sở Chính (Hà Nội)
            </div>
            <div className="text-[#eaecef]">Tầng 15, Tòa nhà FCom Tower, 88 Lý Thường Kiệt, Q. Hoàn Kiếm, Hà Nội</div>
            <div className="text-[#707a8a] font-mono">Điện thoại: (024) 3988.8888</div>
          </div>

          <div className="p-4 bg-[#0b0e11] border border-[#2b3139] rounded space-y-2">
            <div className="font-bold text-white text-sm flex items-center">
              <MapPin className="w-4 h-4 mr-1 text-[#0ecb81]" /> Chi Nhánh TP. Hồ Chí Minh
            </div>
            <div className="text-[#eaecef]">Tầng 8, Tòa nhà Saigon Centre, 65 Lê Lợi, Quận 1, TP. Hồ Chí Minh</div>
            <div className="text-[#707a8a] font-mono">Điện thoại: (028) 3899.9999</div>
          </div>
        </div>
      )}
    </div>
  );
}
