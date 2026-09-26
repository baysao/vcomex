'use client';

import React, { useState } from 'react';

export interface CalendarData {
  calendarDate: string;
  isHoliday: boolean;
  holidayName: string;
  cbotHours: string;
  cmeHours: string;
  iceHours: string;
}

interface CalendarFormProps {
  initialData?: CalendarData;
  onSubmit: (data: CalendarData) => void;
  onCancel: () => void;
}

export const CalendarForm: React.FC<CalendarFormProps> = ({
  initialData,
  onSubmit,
  onCancel,
}) => {
  const [calendarDate, setCalendarDate] = useState(initialData?.calendarDate || new Date().toISOString().split('T')[0]);
  const [isHoliday, setIsHoliday] = useState(initialData?.isHoliday || false);
  const [holidayName, setHolidayName] = useState(initialData?.holidayName || '');
  const [cbotHours, setCbotHours] = useState(initialData?.cbotHours || '07:00 - 17:00');
  const [cmeHours, setCmeHours] = useState(initialData?.cmeHours || '07:00 - 17:00');
  const [iceHours, setIceHours] = useState(initialData?.iceHours || '08:00 - 18:00');

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onSubmit({ calendarDate, isHoliday, holidayName, cbotHours, cmeHours, iceHours });
  };

  return (
    <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
      <h3 style={{ margin: '0 0 12px', fontSize: 16 }}>CẤU HÌNH LỊCH GIAO DỊCH / NGÀY NGHĨ</h3>

      <div>
        <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Ngày áp dụng *</label>
        <input
          type="date"
          value={calendarDate}
          onChange={(e) => setCalendarDate(e.target.value)}
          style={{
            width: '100%', padding: '8px 12px', marginTop: 4, borderRadius: 4,
            border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
            color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
          }}
        />
      </div>

      <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
        <input
          type="checkbox"
          id="isHolidayCheck"
          checked={isHoliday}
          onChange={(e) => setIsHoliday(e.target.checked)}
          style={{ cursor: 'pointer', width: 16, height: 16 }}
        />
        <label htmlFor="isHolidayCheck" style={{ fontSize: 13, fontWeight: 600, color: isHoliday ? '#f6465d' : '#ffffff', cursor: 'pointer' }}>
          Đóng cửa toàn hệ thống (Ngày Nghỉ / Lễ)
        </label>
      </div>

      {isHoliday && (
        <div>
          <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Tên ngày nghỉ lễ</label>
          <input
            type="text"
            value={holidayName}
            onChange={(e) => setHolidayName(e.target.value)}
            placeholder="VD: Quốc khánh 2/9, Thanksgiving..."
            style={{
              width: '100%', padding: '8px 12px', marginTop: 4, borderRadius: 4,
              border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
              color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
            }}
          />
        </div>
      )}

      {!isHoliday && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 10, background: 'var(--canvas-dark, #0b0e11)', padding: 12, borderRadius: 4 }}>
          <div style={{ fontSize: 12, fontWeight: 600, color: 'var(--primary, #fcd535)' }}>Giờ mở cửa theo sàn giao dịch (Market Hours)</div>
          <div>
            <label style={{ fontSize: 11, color: 'var(--text-secondary, #848e9c)' }}>CBOT (Chicago Board of Trade)</label>
            <input
              type="text"
              value={cbotHours}
              onChange={(e) => setCbotHours(e.target.value)}
              style={{
                width: '100%', padding: '6px 10px', marginTop: 2, borderRadius: 4,
                border: '1px solid var(--hairline-on-dark, #2b3139)', background: '#1e2329',
                color: '#ffffff', fontSize: 12, boxSizing: 'border-box',
              }}
            />
          </div>
          <div>
            <label style={{ fontSize: 11, color: 'var(--text-secondary, #848e9c)' }}>CME (Chicago Mercantile Exchange)</label>
            <input
              type="text"
              value={cmeHours}
              onChange={(e) => setCmeHours(e.target.value)}
              style={{
                width: '100%', padding: '6px 10px', marginTop: 2, borderRadius: 4,
                border: '1px solid var(--hairline-on-dark, #2b3139)', background: '#1e2329',
                color: '#ffffff', fontSize: 12, boxSizing: 'border-box',
              }}
            />
          </div>
          <div>
            <label style={{ fontSize: 11, color: 'var(--text-secondary, #848e9c)' }}>ICE (Intercontinental Exchange)</label>
            <input
              type="text"
              value={iceHours}
              onChange={(e) => setIceHours(e.target.value)}
              style={{
                width: '100%', padding: '6px 10px', marginTop: 2, borderRadius: 4,
                border: '1px solid var(--hairline-on-dark, #2b3139)', background: '#1e2329',
                color: '#ffffff', fontSize: 12, boxSizing: 'border-box',
              }}
            />
          </div>
        </div>
      )}

      <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10, marginTop: 12 }}>
        <button
          type="button"
          onClick={onCancel}
          style={{
            padding: '8px 16px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)',
            background: 'transparent', color: 'var(--text-secondary, #848e9c)', cursor: 'pointer', fontSize: 13,
          }}
        >Hủy</button>
        <button
          type="submit"
          style={{
            padding: '8px 16px', borderRadius: 4, border: 'none',
            background: 'var(--primary, #fcd535)', color: '#000000', cursor: 'pointer', fontSize: 13, fontWeight: 600,
          }}
        >Lưu Cấu Hình Lịch</button>
      </div>
    </form>
  );
};
