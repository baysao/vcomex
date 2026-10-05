'use client';

import React, { useCallback, useEffect, useState } from 'react';
import { CalendarForm, CalendarData } from '@/components/backoffice/CalendarForm';
import {
  listCalendar,
  saveCalendarDate,
  errText,
  toCalendarFormData,
  marketHoursFromForm,
  CLOSED_LABEL,
  type TradingCalendar,
} from '@/lib/adminApi';

export default function CalendarPage() {
  const [calendarList, setCalendarList] = useState<TradingCalendar[]>([]);
  const [isFormOpen, setIsFormOpen] = useState(false);
  const [editing, setEditing] = useState<TradingCalendar | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  // 09-25 Task 4: đọc từ API thật.
  const load = useCallback(async () => {
    setLoading(true);
    try {
      setCalendarList(await listCalendar(undefined, undefined));
      setMessage(null);
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const handleSaveCalendar = async (data: CalendarData) => {
    // Ngày lấy từ form khi tạo mới; khi sửa thì giữ ngày đang sửa (server lấy
    // `calendar_date` từ PATH, không nhận từ body).
    const date = editing ? editing.calendar_date : data.calendarDate;
    setBusy(true);
    try {
      await saveCalendarDate(
        date,
        {
          is_holiday: data.isHoliday,
          holiday_name: data.holidayName,
          market_hours: marketHoursFromForm(data),
        },
        undefined,
      );
      setIsFormOpen(false);
      setEditing(null);
      setMessage({ text: `Đã lưu lịch giao dịch ngày ${date}.`, type: 'success' });
      await load();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setBusy(false);
    }
  };

  const hoursOf = (c: TradingCalendar, code: string): string => {
    const h = (c.market_hours ?? []).find((x) => x.exchange_code === code);
    if (!h || !h.is_open) return CLOSED_LABEL;
    return `${h.open_time} - ${h.close_time}`;
  };

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Quản trị hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Lịch Giao Dịch</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>
          LỊCH GIAO DỊCH &amp; NGÀY NGHỈ LỄ (HDSD 2.7.2)
        </h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Khai báo ngày làm việc / ngày nghỉ và giờ mở cửa theo từng sàn
        </p>
      </div>

      {message && (
        <div
          role="alert"
          style={{
            marginBottom: 12, padding: '8px 12px', borderRadius: 4, fontSize: 13,
            background: message.type === 'error' ? 'rgba(246,70,93,0.12)' : 'rgba(14,203,129,0.12)',
            color: message.type === 'error' ? '#f6465d' : '#0ecb81',
          }}
        >
          {message.text}
        </div>
      )}

      <div
        style={{
          background: 'var(--surface-card-dark, #1e2329)',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
          borderRadius: 'var(--radius-md, 8px)',
          padding: 20,
        }}
      >
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <div style={{ fontSize: 14, fontWeight: 600 }}>DANH SÁCH NGÀY GIAO DỊCH</div>
          <div style={{ display: 'flex', gap: 8 }}>
            <button
              onClick={() => void load()}
              disabled={loading}
              style={{
                padding: '8px 12px', fontSize: 13, borderRadius: 4, cursor: 'pointer',
                background: 'transparent', color: '#eaecef', border: '1px solid #2b3139',
              }}
            >
              {loading ? 'Đang tải…' : 'Tải lại'}
            </button>
            <button
              onClick={() => { setEditing(null); setIsFormOpen(true); }}
              style={{
                padding: '8px 16px', fontSize: 13, fontWeight: 600, borderRadius: 4, border: 'none',
                background: 'var(--primary, #fcd535)', color: '#000000', cursor: 'pointer',
              }}
            >
              + Khai Báo Ngày
            </button>
          </div>
        </div>

        {isFormOpen ? (
          <div style={{ background: 'var(--canvas-dark, #0b0e11)', padding: 20, borderRadius: 6, marginBottom: 20 }}>
            <CalendarForm
              initialData={editing ? toCalendarFormData(editing) : undefined}
              onSubmit={(d) => void handleSaveCalendar(d)}
              onCancel={() => { setIsFormOpen(false); setEditing(null); }}
            />
          </div>
        ) : null}

        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, textAlign: 'left' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>
              <th style={{ padding: 10 }}>NGÀY</th>
              <th style={{ padding: 10 }}>LOẠI</th>
              <th style={{ padding: 10 }}>TÊN NGÀY LỄ</th>
              <th style={{ padding: 10 }}>CBOT</th>
              <th style={{ padding: 10 }}>CME</th>
              <th style={{ padding: 10 }}>ICE</th>
              <th style={{ padding: 10, textAlign: 'center' }}>THAO TÁC</th>
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Đang tải dữ liệu từ máy chủ…
                </td>
              </tr>
            )}
            {!loading && calendarList.length === 0 && (
              <tr>
                <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Chưa khai báo ngày giao dịch nào.
                </td>
              </tr>
            )}
            {!loading &&
              calendarList.map((c) => (
                <tr key={c.calendar_date} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td style={{ padding: 10, fontFamily: 'monospace', color: 'var(--primary, #fcd535)', fontWeight: 700 }}>
                    {c.calendar_date}
                  </td>
                  <td style={{ padding: 10 }}>
                    <span
                      style={{
                        padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
                        background: c.is_holiday ? 'rgba(246,70,93,0.15)' : 'rgba(14,203,129,0.15)',
                        color: c.is_holiday ? '#f6465d' : '#0ecb81',
                      }}
                    >
                      {c.is_holiday ? 'Nghỉ lễ' : 'Làm việc'}
                    </span>
                  </td>
                  <td style={{ padding: 10 }}>{c.holiday_name || '—'}</td>
                  <td style={{ padding: 10, fontSize: 12 }}>{hoursOf(c, 'CBOT')}</td>
                  <td style={{ padding: 10, fontSize: 12 }}>{hoursOf(c, 'CME')}</td>
                  <td style={{ padding: 10, fontSize: 12 }}>{hoursOf(c, 'ICE_EU')}</td>
                  <td style={{ padding: 10, textAlign: 'center' }}>
                    <button
                      onClick={() => { setEditing(c); setIsFormOpen(true); }}
                      disabled={busy}
                      style={{
                        padding: '4px 8px', fontSize: 11, borderRadius: 4, cursor: 'pointer',
                        background: 'rgba(252,213,53,0.15)', color: '#fcd535', border: 'none', fontWeight: 600,
                      }}
                    >
                      Sửa
                    </button>
                  </td>
                </tr>
              ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}