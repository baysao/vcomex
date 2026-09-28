'use client';

import React, { useState } from 'react';
import { CalendarForm, CalendarData } from '@/components/backoffice/CalendarForm';

interface CalendarItem extends CalendarData {
  id: string;
  makerId: string;
}

const INITIAL_CALENDAR: CalendarItem[] = [
  {
    id: 'cal-01',
    calendarDate: '2026-01-01',
    isHoliday: true,
    holidayName: 'Tết Dương Lịch 2026',
    cbotHours: 'Đóng cửa',
    cmeHours: 'Đóng cửa',
    iceHours: 'Đóng cửa',
    makerId: 'ADMIN01',
  },
  {
    id: 'cal-02',
    calendarDate: '2026-04-30',
    isHoliday: true,
    holidayName: 'Ngày Giải phóng Miền Nam 30/4',
    cbotHours: 'Đóng cửa',
    cmeHours: 'Đóng cửa',
    iceHours: 'Đóng cửa',
    makerId: 'ADMIN01',
  },
  {
    id: 'cal-03',
    calendarDate: '2026-09-02',
    isHoliday: true,
    holidayName: 'Quốc khánh Việt Nam 2/9',
    cbotHours: 'Đóng cửa',
    cmeHours: 'Đóng cửa',
    iceHours: 'Đóng cửa',
    makerId: 'ADMIN01',
  },
  {
    id: 'cal-04',
    calendarDate: '2026-09-25',
    isHoliday: false,
    holidayName: '',
    cbotHours: '07:00 - 17:00',
    cmeHours: '07:00 - 17:00',
    iceHours: '08:00 - 18:00',
    makerId: 'ADMIN01',
  },
];

export default function CalendarPage() {
  const [calendarList, setCalendarList] = useState<CalendarItem[]>(INITIAL_CALENDAR);
  const [isFormOpen, setIsFormOpen] = useState(false);

  const handleSaveCalendar = (data: CalendarData) => {
    const newCal: CalendarItem = {
      ...data,
      id: `cal-${data.calendarDate}`,
      makerId: 'ADMIN01',
    };
    setCalendarList([newCal, ...calendarList.filter((c) => c.calendarDate !== data.calendarDate)]);
    setIsFormOpen(false);
    alert('Đã cập nhật lịch làm việc thành công!');
  };

  const handleImportCSV = () => {
    alert('Đã nạp file lịch giao dịch 2026 (CSV/Excel) thành công! Đã cập nhật 12 ngày nghỉ lễ quốc tế.');
  };

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Quản trị hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Lịch Làm Việc & Giờ GD</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>CẤU HÌNH LỊCH LÀM VIỆC & GIỜ GIAO DỊCH (HDSD 2.7.2)</h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Quản lý lịch ngày nghỉ lễ, ngày nghỉ giao dịch quốc tế và giờ mở/đóng cửa từng sàn (CBOT, CME, ICE, LME, SGX)
        </p>
      </div>

      <div style={{
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-md, 8px)',
        padding: 20,
      }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <div style={{ fontSize: 14, fontWeight: 600 }}>DỮ LIỆU LỊCH GIAO DỊCH QUỐC TẾ</div>

          <div style={{ display: 'flex', gap: 10 }}>
            <button
              onClick={handleImportCSV}
              style={{
                padding: '8px 16px', fontSize: 12, fontWeight: 600, borderRadius: 4,
                border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'transparent',
                color: 'var(--text-primary, #eaecef)', cursor: 'pointer',
              }}
            >📥 Nạp Lịch Từ File Excel/CSV</button>
            <button
              onClick={() => setIsFormOpen(true)}
              style={{
                padding: '8px 16px', fontSize: 13, fontWeight: 600, borderRadius: 4, border: 'none',
                background: 'var(--primary, #fcd535)', color: '#000000', cursor: 'pointer',
              }}
            >+ Thêm / Sửa Lịch Ngày</button>
          </div>
        </div>

        {isFormOpen && (
          <div style={{ background: 'var(--canvas-dark, #0b0e11)', padding: 20, borderRadius: 6, marginBottom: 20 }}>
            <CalendarForm
              onSubmit={handleSaveCalendar}
              onCancel={() => setIsFormOpen(false)}
            />
          </div>
        )}

        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, textAlign: 'left' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>
              <th style={{ padding: 10 }}>NGÀY ÁP DỤNG</th>
              <th style={{ padding: 10 }}>TRẠNG THÁI NGHỈ</th>
              <th style={{ padding: 10 }}>TÊN NGÀY LỄ / NGHỈ</th>
              <th style={{ padding: 10 }}>GIỜ GD CBOT</th>
              <th style={{ padding: 10 }}>GIỜ GD CME</th>
              <th style={{ padding: 10 }}>GIỜ GD ICE</th>
              <th style={{ padding: 10 }}>NGƯỜI LẬP (MAKER)</th>
            </tr>
          </thead>
          <tbody>
            {calendarList.map((c) => (
              <tr key={c.id} style={{
                borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
                background: c.isHoliday ? 'rgba(246,70,93,0.05)' : 'transparent',
              }}>
                <td style={{ padding: 10, fontWeight: 700, fontFamily: 'monospace' }}>{c.calendarDate}</td>
                <td style={{ padding: 10 }}>
                  <span style={{
                    padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
                    background: c.isHoliday ? 'rgba(246,70,93,0.15)' : 'rgba(14,203,129,0.15)',
                    color: c.isHoliday ? '#f6465d' : '#0ecb81',
                  }}>
                    {c.isHoliday ? '🛑 NGÀY NGHỈ' : '🟢 MỞ CỬA GD'}
                  </span>
                </td>
                <td style={{ padding: 10, fontWeight: c.isHoliday ? 600 : 400, color: c.isHoliday ? '#f6465d' : 'inherit' }}>
                  {c.holidayName || 'Ngày giao dịch bình thường'}
                </td>
                <td style={{ padding: 10, fontSize: 12, fontFamily: 'monospace' }}>{c.cbotHours}</td>
                <td style={{ padding: 10, fontSize: 12, fontFamily: 'monospace' }}>{c.cmeHours}</td>
                <td style={{ padding: 10, fontSize: 12, fontFamily: 'monospace' }}>{c.iceHours}</td>
                <td style={{ padding: 10, fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>{c.makerId}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
