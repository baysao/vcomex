'use client';

import React, { useState } from 'react';
import { Bell, Mail, Smartphone, ShieldCheck, DollarSign } from 'lucide-react';

export default function ServiceSubscription() {
  const [smsActive, setSmsActive] = useState<boolean>(true);
  const [emailStatementActive, setEmailStatementActive] = useState<boolean>(true);
  const [callMarginSmsActive, setCallMarginSmsActive] = useState<boolean>(true);

  return (
    <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl space-y-5">
      <div className="flex items-center justify-between border-b border-[#2b3139] pb-3">
        <div className="flex items-center space-x-2">
          <Bell className="w-5 h-5 text-[#fcd535]" />
          <h2 className="text-sm font-bold text-white uppercase tracking-wider">
            Đăng Ký Dịch Vụ Giá Trị Gia Tăng (HDSD 3.7.2)
          </h2>
        </div>
      </div>

      <div className="space-y-3 text-xs">
        {/* SMS Notification Service */}
        <div className="p-4 bg-[#0b0e11] border border-[#2b3139] rounded flex items-center justify-between">
          <div className="flex items-center space-x-3">
            <Smartphone className="w-5 h-5 text-[#fcd535]" />
            <div>
              <div className="font-bold text-white text-sm">Thông Báo Biến Động Số Dư &amp; Khớp Lệnh Qua SMS</div>
              <div className="text-[#707a8a] text-[11px]">
                Tự động gửi tin nhắn SMS ngay khi khớp lệnh hoặc có biến động tiền nộp/rút. (Phí 11,000 VNĐ/tháng)
              </div>
            </div>
          </div>

          <button
            type="button"
            onClick={() => setSmsActive(!smsActive)}
            className={`w-12 h-6 rounded-full p-1 transition-colors flex items-center ${
              smsActive ? 'bg-[#0ecb81] justify-end' : 'bg-[#2b3139] justify-start'
            }`}
          >
            <div className="w-4 h-4 rounded-full bg-white shadow-md" />
          </button>
        </div>

        {/* Email Daily Statement */}
        <div className="p-4 bg-[#0b0e11] border border-[#2b3139] rounded flex items-center justify-between">
          <div className="flex items-center space-x-3">
            <Mail className="w-5 h-5 text-[#0ecb81]" />
            <div>
              <div className="font-bold text-white text-sm">Gửi Sao Kê Tài Sản &amp; Giao Dịch Hàng Ngày Qua Email</div>
              <div className="text-[#707a8a] text-[11px]">
                Nhận file sao kê chi tiết tài sản, danh mục vị thế mở và bảng lãi/lỗ cuối mỗi ngày giao dịch. (Miễn phí)
              </div>
            </div>
          </div>

          <button
            type="button"
            onClick={() => setEmailStatementActive(!emailStatementActive)}
            className={`w-12 h-6 rounded-full p-1 transition-colors flex items-center ${
              emailStatementActive ? 'bg-[#0ecb81] justify-end' : 'bg-[#2b3139] justify-start'
            }`}
          >
            <div className="w-4 h-4 rounded-full bg-white shadow-md" />
          </button>
        </div>

        {/* Call Margin Urgent SMS */}
        <div className="p-4 bg-[#0b0e11] border border-[#2b3139] rounded flex items-center justify-between">
          <div className="flex items-center space-x-3">
            <ShieldCheck className="w-5 h-5 text-[#f6465d]" />
            <div>
              <div className="font-bold text-white text-sm">Cảnh Báo Vi Phạm Tỷ Lệ Ký Quỹ Urgently (Call Margin / Force Close)</div>
              <div className="text-[#707a8a] text-[11px]">
                Gửi SMS cảnh báo khẩn cấp khi tỷ lệ ký quỹ tài khoản chạm ngưỡng Cảnh báo Vi phạm. (Miễn phí)
              </div>
            </div>
          </div>

          <button
            type="button"
            onClick={() => setCallMarginSmsActive(!callMarginSmsActive)}
            className={`w-12 h-6 rounded-full p-1 transition-colors flex items-center ${
              callMarginSmsActive ? 'bg-[#0ecb81] justify-end' : 'bg-[#2b3139] justify-start'
            }`}
          >
            <div className="w-4 h-4 rounded-full bg-white shadow-md" />
          </button>
        </div>
      </div>
    </div>
  );
}
