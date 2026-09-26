'use client';

import React, { useState } from 'react';
import { Laptop, Smartphone, Trash2, ShieldCheck, MapPin, Globe } from 'lucide-react';
import { DeviceItem } from '@/types/auth';

const initialDevices: DeviceItem[] = [
  {
    deviceId: 'DEV-001',
    deviceName: 'Windows Desktop (Chrome 128)',
    browser: 'Chrome 128.0 (Windows 11)',
    ipAddress: '113.190.23.45',
    location: 'Hà Nội, Việt Nam',
    lastLoginTime: '2026-09-26 07:30:15',
    isCurrentDevice: true,
  },
  {
    deviceId: 'DEV-002',
    deviceName: 'iPhone 15 Pro (Safari)',
    browser: 'Mobile Safari (iOS 17.5)',
    ipAddress: '14.226.12.88',
    location: 'TP. Hồ Chí Minh, Việt Nam',
    lastLoginTime: '2026-09-24 18:45:00',
    isCurrentDevice: false,
  },
  {
    deviceId: 'DEV-003',
    deviceName: 'MacBook Air M2 (Firefox)',
    browser: 'Firefox 125 (macOS)',
    ipAddress: '27.72.105.12',
    location: 'Đà Nẵng, Việt Nam',
    lastLoginTime: '2026-09-20 09:12:30',
    isCurrentDevice: false,
  },
];

export default function DeviceManagement() {
  const [devices, setDevices] = useState<DeviceItem[]>(initialDevices);

  const handleRevoke = (deviceId: string) => {
    if (confirm('Bạn có chắc chắn muốn xóa và thu hồi quyền đăng nhập của thiết bị này?')) {
      setDevices(devices.filter((d) => d.deviceId !== deviceId));
    }
  };

  return (
    <div className="p-5 bg-[#1e2329] border border-[#2b3139] rounded-lg text-white">
      <div className="flex items-center space-x-3 mb-4 text-[#fcd535] border-b border-[#2b3139] pb-3">
        <Laptop className="w-6 h-6" />
        <h3 className="text-sm font-bold text-white">Danh Sách Thiết Bị Đã Xác Minh (Verified Devices)</h3>
      </div>

      <p className="text-xs text-[#929aa5] mb-5 leading-relaxed">
        Các trình duyệt và thiết bị dưới đây đã được tin tưởng xác minh. Thu hồi thiết bị sẽ yêu cầu mã OTP khi đăng nhập lại.
      </p>

      <div className="space-y-3 text-xs">
        {devices.map((device) => (
          <div
            key={device.deviceId}
            className={`p-4 border rounded flex items-center justify-between ${
              device.isCurrentDevice
                ? 'border-[#0ecb81] bg-[rgba(14,203,129,0.05)]'
                : 'border-[#2b3139] bg-[#0b0e11]'
            }`}
          >
            <div className="flex items-start space-x-3">
              {device.deviceName.includes('iPhone') ? (
                <Smartphone className="w-6 h-6 text-[#2dbdb6] flex-shrink-0 mt-0.5" />
              ) : (
                <Laptop className="w-6 h-6 text-[#fcd535] flex-shrink-0 mt-0.5" />
              )}

              <div>
                <div className="flex items-center space-x-2">
                  <span className="font-bold text-white text-sm">{device.deviceName}</span>
                  {device.isCurrentDevice && (
                    <span className="bg-[#0ecb81] text-[#181a20] font-bold text-[10px] px-2 py-0.5 rounded">
                      Thiết bị hiện tại
                    </span>
                  )}
                </div>
                <div className="text-[#929aa5] mt-1 space-y-0.5">
                  <div className="flex items-center space-x-3">
                    <span className="flex items-center"><Globe className="w-3.5 h-3.5 mr-1" /> IP: {device.ipAddress}</span>
                    <span className="flex items-center"><MapPin className="w-3.5 h-3.5 mr-1" /> {device.location}</span>
                  </div>
                  <div>Lần đăng nhập cuối: <span className="tabular-nums text-[#eaecef]">{device.lastLoginTime}</span></div>
                </div>
              </div>
            </div>

            {!device.isCurrentDevice && (
              <button
                onClick={() => handleRevoke(device.deviceId)}
                className="p-2 text-[#f6465d] hover:bg-[rgba(246,70,93,0.15)] rounded transition-colors"
                title="Xóa / Thu hồi thiết bị"
              >
                <Trash2 className="w-4 h-4" />
              </button>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}
