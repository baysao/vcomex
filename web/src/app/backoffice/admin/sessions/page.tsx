'use client';

import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { useBackoffice } from '../../context';
import {
  listSessions,
  killSession,
  killUserSessions,
  errText,
  type SessionStatus,
  type SystemSession,
} from '@/lib/adminApi';

const STATUS_FILTERS: Array<{ label: string; value: '' | SessionStatus }> = [
  { label: 'Tất cả', value: '' },
  { label: 'Đang hoạt động', value: 'ACTIVE' },
  { label: 'Đã kết thúc', value: 'KILLED' },
  { label: 'Hết hạn', value: 'EXPIRED' },
];

/** Rút gọn ISO timestamp cho bảng: "2026-09-25T08:30:15Z" → "2026-09-25 08:30:15". */
function fmtTs(iso?: string): string {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  const p = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`;
}

export default function SessionsPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [sessions, setSessions] = useState<SystemSession[]>([]);
  const [status, setStatus] = useState<'' | SessionStatus>('');
  const [loading, setLoading] = useState(true);
  const [busyKey, setBusyKey] = useState<string | null>(null);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  // 09-25 Task 4: đọc từ API thật, nguồn là `system_sessions` trên PostgreSQL.
  const load = useCallback(async (filter: '' | SessionStatus) => {
    setLoading(true);
    try {
      setSessions(await listSessions(filter === '' ? undefined : filter, currentUserId));
      setMessage(null);
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setLoading(false);
    }
  }, [currentUserId]);

  useEffect(() => {
    void load(status);
  }, [load, status]);

  const handleKillOne = async (s: SystemSession) => {
    if (currentRole !== 'ROLE_ADMIN') {
      setMessage({ text: 'Chỉ Admin mới có quyền kết thúc phiên.', type: 'error' });
      return;
    }
    setBusyKey(s.session_id);
    try {
      await killSession(s.session_id, currentUserId);
      setMessage({ text: `Đã kết thúc phiên ${s.session_id}.`, type: 'success' });
      await load(status);
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setBusyKey(null);
    }
  };

  /**
   * Kết thúc MỌI phiên ACTIVE của một người dùng.
   *
   * Response không chứa số phiên bị kết thúc (port `KillUserSessions` chỉ trả
   * `error` — xem PLAN 09-25 AC-5), nên số lượng được **đếm ở client** từ danh
   * sách đang tải, trước khi gọi. Chỉ đúng khi bộ lọc đang là "Tất cả" hoặc
   * "Đang hoạt động" — nếu lọc KILLED/EXPIRED thì con số sẽ là 0 và thông báo
   * sẽ gây hiểu nhầm, nên ta nêu rõ giới hạn thay vì bịa số.
   */
  const handleKillAllForUser = async (userId: string) => {
    if (currentRole !== 'ROLE_ADMIN') {
      setMessage({ text: 'Chỉ Admin mới có quyền kết thúc phiên.', type: 'error' });
      return;
    }
    const activeForUser = sessions.filter((s) => s.user_id === userId && s.status === 'ACTIVE').length;
    setBusyKey(`user:${userId}`);
    try {
      await killUserSessions(userId, currentUserId);
      const tail =
        status === '' || status === 'ACTIVE'
          ? ` (${activeForUser} phiên đang hoạt động bị kết thúc)`
          : ' — hãy chuyển bộ lọc về "Tất cả" để thấy các phiên vừa kết thúc';
      setMessage({ text: `Đã kết thúc toàn bộ phiên của ${userId}${tail}`, type: 'success' });
      await load(status);
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setBusyKey(null);
    }
  };

  // Nhóm theo user để hiện nút "kết thúc tất cả phiên của user này".
  const byUser = useMemo(() => {
    const m = new Map<string, SystemSession[]>();
    for (const s of sessions) {
      const arr = m.get(s.user_id) ?? [];
      arr.push(s);
      m.set(s.user_id, arr);
    }
    return m;
  }, [sessions]);

  const statusChip = (s: string) => (
    <span
      style={{
        padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
        background: s === 'ACTIVE' ? 'rgba(14,203,129,0.15)'
          : s === 'KILLED' ? 'rgba(246,70,93,0.15)' : 'rgba(132,142,156,0.15)',
        color: s === 'ACTIVE' ? '#0ecb81' : s === 'KILLED' ? '#f6465d' : '#848e9c',
      }}
    >
      {s}
    </span>
  );

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Quản trị hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Quản Lý Phiên Đăng Nhập</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>
          QUẢN LÝ PHIÊN ĐĂNG NHẬP (HDSD 2.7.3)
        </h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Theo dõi và kết thúc phiên làm việc của người dùng trên hệ thống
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

      <div style={{ display: 'flex', gap: 8, marginBottom: 16, alignItems: 'center' }}>
        {STATUS_FILTERS.map((f) => (
          <button
            key={f.value || 'all'}
            onClick={() => setStatus(f.value)}
            style={{
              padding: '6px 12px', fontSize: 12, borderRadius: 4, cursor: 'pointer',
              background: status === f.value ? '#fcd535' : 'transparent',
              color: status === f.value ? '#000000' : '#eaecef',
              border: '1px solid #2b3139', fontWeight: status === f.value ? 700 : 400,
            }}
          >
            {f.label}
          </button>
        ))}
        <button
          onClick={() => void load(status)}
          disabled={loading}
          style={{
            marginLeft: 'auto', padding: '6px 12px', fontSize: 12, borderRadius: 4, cursor: 'pointer',
            background: 'transparent', color: '#eaecef', border: '1px solid #2b3139',
          }}
        >
          {loading ? 'Đang tải…' : 'Tải lại'}
        </button>
      </div>

      <div
        style={{
          background: 'var(--surface-card-dark, #1e2329)',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
          borderRadius: 'var(--radius-md, 8px)',
          padding: 20,
        }}
      >
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, textAlign: 'left' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>
              <th style={{ padding: 10 }}>NGƯỜI DÙNG</th>
              <th style={{ padding: 10 }}>PHIÊN</th>
              <th style={{ padding: 10 }}>IP / THIẾT BỊ</th>
              <th style={{ padding: 10 }}>ĐĂNG NHẬP</th>
              <th style={{ padding: 10 }}>HOẠT ĐỘNG CUỐI</th>
              <th style={{ padding: 10 }}>TRẠNG THÁI</th>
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
            {!loading && sessions.length === 0 && (
              <tr>
                <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Không có phiên nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {!loading &&
              sessions.map((s) => {
                const activeForUser = (byUser.get(s.user_id) ?? []).filter((x) => x.status === 'ACTIVE').length;
                return (
                  <tr key={s.session_id} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                    <td style={{ padding: 10 }}>
                      <b style={{ color: '#eaecef' }}>{s.user_id}</b>
                      <br />
                      <span style={{ fontSize: 11, color: '#848e9c' }}>{s.user_role}</span>
                    </td>
                    <td style={{ padding: 10, fontFamily: 'monospace', fontSize: 11, color: '#848e9c' }}>
                      {s.session_id}
                    </td>
                    <td style={{ padding: 10, fontSize: 11, color: '#848e9c' }}>
                      {s.ip_address || '—'}
                      <br />
                      <span style={{ maxWidth: 220, display: 'inline-block', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                        {s.user_agent || '—'}
                      </span>
                    </td>
                    <td style={{ padding: 10, fontSize: 12 }}>{fmtTs(s.login_at)}</td>
                    <td style={{ padding: 10, fontSize: 12 }}>{fmtTs(s.last_activity_at)}</td>
                    <td style={{ padding: 10 }}>
                      {statusChip(s.status)}
                      {s.killed_by ? (
                        <div style={{ fontSize: 10, color: '#848e9c', marginTop: 2 }}>
                          bởi {s.killed_by}
                        </div>
                      ) : null}
                    </td>
                    <td style={{ padding: 10, textAlign: 'center', whiteSpace: 'nowrap' }}>
                      {s.status === 'ACTIVE' ? (
                        <div style={{ display: 'flex', gap: 6, justifyContent: 'center' }}>
                          <button
                            onClick={() => void handleKillOne(s)}
                            disabled={busyKey === s.session_id}
                            style={{
                              padding: '4px 8px', fontSize: 11, borderRadius: 4, border: 'none', cursor: 'pointer',
                              background: '#f6465d', color: '#ffffff', fontWeight: 600,
                              opacity: busyKey === s.session_id ? 0.5 : 1,
                            }}
                          >
                            Kết thúc
                          </button>
                          {activeForUser > 1 && (
                            <button
                              onClick={() => void handleKillAllForUser(s.user_id)}
                              disabled={busyKey === `user:${s.user_id}`}
                              title={`Còn ${activeForUser} phiên ACTIVE của ${s.user_id}`}
                              style={{
                                padding: '4px 8px', fontSize: 11, borderRadius: 4, cursor: 'pointer',
                                background: 'transparent', color: '#f6465d', border: '1px solid #f6465d', fontWeight: 600,
                                opacity: busyKey === `user:${s.user_id}` ? 0.5 : 1,
                              }}
                            >
                              Kết thúc tất cả ({activeForUser})
                            </button>
                          )}
                        </div>
                      ) : (
                        <span style={{ color: 'var(--text-tertiary, #5e6673)', fontSize: 12 }}>N/A</span>
                      )}
                    </td>
                  </tr>
                );
              })}
          </tbody>
        </table>
      </div>
    </div>
  );
}