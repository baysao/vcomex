'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';

interface SessionItem {
  id: string;
  sessionId: string;
  userId: string;
  userRole: string;
  ipAddress: string;
  userAgent: string;
  loginAt: string;
  lastActivityAt: string;
  status: 'ACTIVE' | 'EXPIRED' | 'KILLED';
}

const INITIAL_SESSIONS: SessionItem[] = [
  {
    id: 's-1',
    sessionId: 'sess-889123-abc',
    userId: 'BROKER01',
    userRole: 'ROLE_BROKER',
    ipAddress: '113.161.45.12',
    userAgent: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/128.0',
    loginAt: '2026-09-25 08:30:15',
    lastActivityAt: '2026-09-25 14:55:10',
    status: 'ACTIVE',
  },
  {
    id: 's-2',
    sessionId: 'sess-889124-def',
    userId: 'MAKER01',
    userRole: 'ROLE_MAKER',
    ipAddress: '14.232.18.90',
    userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5)',
    loginAt: '2026-09-25 09:00:00',
    lastActivityAt: '2026-09-25 14:50:22',
    status: 'ACTIVE',
  },
  {
    id: 's-3',
    sessionId: 'sess-889125-ghi',
    userId: 'USER1009',
    userRole: 'ROLE_USER',
    ipAddress: '27.72.102.4',
    userAgent: 'SACTApp/1.1 (iPhone; iOS 17.5)',
    loginAt: '2026-09-25 11:20:00',
    lastActivityAt: '2026-09-25 13:10:00',
    status: 'ACTIVE',
  },
];

export default function SessionsPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [sessions, setSessions] = useState<SessionItem[]>(INITIAL_SESSIONS);
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState('ALL');

  const handleKillSession = (sessionId: string) => {
    if (currentRole !== 'ROLE_ADMIN') {
      alert('Chỉ Admin mới có quyền Ngắt Session hệ thống!');
      return;
    }
    setSessions((prev) => prev.map((s) => s.sessionId === sessionId ? { ...s, status: 'KILLED' } : s));
    alert(`🛑 Đã ngắt thành công Session [${sessionId}]! User sẽ bị log out tức thì.`);
  };

  const handleKillAllUserSessions = (userId: string) => {
    if (currentRole !== 'ROLE_ADMIN') {
      alert('Chỉ Admin mới có quyền Ngắt tất cả Session!');
      return;
    }
    setSessions((prev) => prev.map((s) => s.userId === userId ? { ...s, status: 'KILLED' } : s));
    alert(`🛑 Đã ngắt TOÀN BỘ phiên làm việc của User [${userId}]!`);
  };

  const filteredSessions = sessions.filter((s) => {
    const matchesSearch = s.userId.toLowerCase().includes(searchTerm.toLowerCase()) ||
      s.sessionId.toLowerCase().includes(searchTerm.toLowerCase()) ||
      s.ipAddress.includes(searchTerm);
    const matchesStatus = statusFilter === 'ALL' || s.status === statusFilter;
    return matchesSearch && matchesStatus;
  });

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Quản trị hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Quản Lý Session Hệ Thống</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>QUẢN LÝ SESSION & PHIÊN TRUY CẬP (HDSD 2.7.4)</h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Theo dõi tất cả kết nối người dùng đang hoạt động thời gian thực và ngắt session khẩn cấp (Kill Session) khi phát hiện nghi vấn an ninh
        </p>
      </div>

      <div style={{
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-md, 8px)',
        padding: 20,
      }}>
        {/* Filters */}
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <div style={{ display: 'flex', gap: 12 }}>
            <input
              type="text"
              placeholder="Tìm theo User ID, Session ID, IP..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              style={{
                width: 280, padding: '8px 12px', borderRadius: 4,
                border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
                color: '#ffffff', fontSize: 13,
              }}
            />

            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              style={{
                padding: '8px 12px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)',
                background: 'var(--canvas-dark, #0b0e11)', color: '#ffffff', fontSize: 13, cursor: 'pointer',
              }}
            >
              <option value="ALL">Tất cả trạng thái</option>
              <option value="ACTIVE">ACTIVE (Đang online)</option>
              <option value="KILLED">KILLED (Đã ngắt)</option>
              <option value="EXPIRED">EXPIRED (Hết hạn)</option>
            </select>
          </div>

          <div style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
            Phiên active: <b style={{ color: '#0ecb81' }}>{sessions.filter((s) => s.status === 'ACTIVE').length}</b>
          </div>
        </div>

        {/* Table */}
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, textAlign: 'left' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>
              <th style={{ padding: 10 }}>USER ID / ROLE</th>
              <th style={{ padding: 10 }}>SESSION ID</th>
              <th style={{ padding: 10 }}>ĐỊA CHỈ IP</th>
              <th style={{ padding: 10 }}>THIẾT BỊ / USER AGENT</th>
              <th style={{ padding: 10 }}>ĐĂNG NHẬP / HOẠT ĐỘNG CUỐI</th>
              <th style={{ padding: 10 }}>TRẠNG THÁI</th>
              <th style={{ padding: 10, textAlign: 'center' }}>THAO TÁC</th>
            </tr>
          </thead>
          <tbody>
            {filteredSessions.map((s) => (
              <tr key={s.id} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                <td style={{ padding: 10 }}>
                  <div style={{ fontWeight: 700, color: '#ffffff' }}>{s.userId}</div>
                  <div style={{ fontSize: 11, color: 'var(--primary, #fcd535)' }}>{s.userRole}</div>
                </td>
                <td style={{ padding: 10, fontFamily: 'monospace', fontSize: 12 }}>{s.sessionId}</td>
                <td style={{ padding: 10, fontFamily: 'monospace' }}>{s.ipAddress}</td>
                <td style={{ padding: 10, fontSize: 11, color: 'var(--text-secondary, #848e9c)', maxWidth: 220, whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
                  {s.userAgent}
                </td>
                <td style={{ padding: 10, fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
                  In: {s.loginAt}<br />
                  Act: {s.lastActivityAt}
                </td>
                <td style={{ padding: 10 }}>
                  <span style={{
                    padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
                    background: s.status === 'ACTIVE' ? 'rgba(14,203,129,0.15)' : 'rgba(246,70,93,0.15)',
                    color: s.status === 'ACTIVE' ? '#0ecb81' : '#f6465d',
                  }}>{s.status}</span>
                </td>
                <td style={{ padding: 10, textAlign: 'center' }}>
                  {s.status === 'ACTIVE' ? (
                    <div style={{ display: 'flex', gap: 6, justifyContent: 'center' }}>
                      <button
                        onClick={() => handleKillSession(s.sessionId)}
                        style={{
                          padding: '4px 8px', fontSize: 11, borderRadius: 4, border: 'none',
                          background: '#f6465d', color: '#ffffff', fontWeight: 600, cursor: 'pointer',
                        }}
                      >🛑 Kill Session</button>
                      <button
                        onClick={() => handleKillAllUserSessions(s.userId)}
                        style={{
                          padding: '4px 8px', fontSize: 11, borderRadius: 4, border: '1px solid #f6465d',
                          background: 'rgba(246,70,93,0.1)', color: '#f6465d', fontWeight: 600, cursor: 'pointer',
                        }}
                      >Kill User All</button>
                    </div>
                  ) : (
                    <span style={{ color: 'var(--text-tertiary, #5e6673)', fontSize: 12 }}>Đã kết thúc</span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
