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
    <div style={{
      padding: 20, background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-lg, 8px)', color: 'var(--text-on-dark, #ffffff)',
    }}>
      <div style={{
        display: 'flex', alignItems: 'center', gap: 12, marginBottom: 16,
        color: 'var(--primary, #fcd535)',
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
      }}>
        <Laptop style={{ width: 24, height: 24 }} />
        <h3 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>Danh Sách Thiết Bị Đã Xác Minh (Verified Devices)</h3>
      </div>

      <p style={{ fontSize: 12, color: 'var(--text-muted-strong, #929aa5)', marginBottom: 20, lineHeight: 1.6 }}>
        Các trình duyệt và thiết bị dưới đây đã được tin tưởng xác minh. Thu hồi thiết bị sẽ yêu cầu mã OTP khi đăng nhập lại.
      </p>

      <div style={{ display: 'flex', flexDirection: 'column', gap: 12, fontSize: 12 }}>
        {devices.map((device) => (
          <div
            key={device.deviceId}
            style={{
              padding: 16, borderRadius: 'var(--radius-md, 6px)',
              display: 'flex', alignItems: 'center', justifyContent: 'space-between',
              border: device.isCurrentDevice
                ? '1px solid var(--trading-up, #0ecb81)'
                : '1px solid var(--hairline-on-dark, #2b3139)',
              background: device.isCurrentDevice
                ? 'var(--trading-up-bg, rgba(14,203,129,0.12))'
                : 'var(--canvas-dark, #0b0e11)',
            }}
          >
            <div style={{ display: 'flex', alignItems: 'flex-start', gap: 12 }}>
              {device.deviceName.includes('iPhone') ? (
                <Smartphone style={{ width: 24, height: 24, color: 'var(--color-floor, #2dbdb6)', flexShrink: 0, marginTop: 2 }} />
              ) : (
                <Laptop style={{ width: 24, height: 24, color: 'var(--primary, #fcd535)', flexShrink: 0, marginTop: 2 }} />
              )}

              <div>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                  <span style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontSize: 14 }}>{device.deviceName}</span>
                  {device.isCurrentDevice && (
                    <span style={{
                      background: 'var(--trading-up, #0ecb81)', color: 'var(--on-primary, #181a20)',
                      fontWeight: 700, fontSize: 10, padding: '2px 8px',
                      borderRadius: 'var(--radius-sm, 4px)',
                    }}>
                      Thiết bị hiện tại
                    </span>
                  )}
                </div>
                <div style={{ color: 'var(--text-muted-strong, #929aa5)', marginTop: 4, display: 'flex', flexDirection: 'column', gap: 2 }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                    <span style={{ display: 'flex', alignItems: 'center' }}><Globe style={{ width: 14, height: 14, marginRight: 4 }} /> IP: {device.ipAddress}</span>
                    <span style={{ display: 'flex', alignItems: 'center' }}><MapPin style={{ width: 14, height: 14, marginRight: 4 }} /> {device.location}</span>
                  </div>
                  <div>Lần đăng nhập cuối: <span className="tabular-nums" style={{ color: 'var(--text-body, #eaecef)' }}>{device.lastLoginTime}</span></div>
                </div>
              </div>
            </div>

            {!device.isCurrentDevice && (
              <button
                onClick={() => handleRevoke(device.deviceId)}
                style={{
                  padding: 8, color: 'var(--trading-down, #f6465d)',
                  background: 'transparent', borderRadius: 'var(--radius-sm, 4px)',
                }}
                title="Xóa / Thu hồi thiết bị"
              >
                <Trash2 style={{ width: 16, height: 16 }} />
              </button>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}
