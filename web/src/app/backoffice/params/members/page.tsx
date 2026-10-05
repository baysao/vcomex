'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listTradingMembers,
  saveTradingMember,
  errText,
  type TradingMember as MemberDto,
} from '@/lib/paramsApi';

/**
 * 09-25 Task 4 — màn Thành viên kinh doanh – môi giới đọc `trading_members`.
 *
 * Không có trường tiền ở màn này (chỉ thông tin tổ chức), nên không cần
 * `fmtMoney`/`tabular-nums` cho tiền. Ghi vẫn kèm `version_id` như các tham số
 * khác vì đây là danh mục có người dùng thật.
 */
export default function MembersPage() {
  const [rows, setRows] = useState<MemberDto[]>([]);
  const [drafts, setDrafts] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(true);
  const [savingId, setSavingId] = useState<string | null>(null);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const list = await listTradingMembers(undefined);
      setRows(list);
      const next: Record<string, string> = {};
      for (const m of list) next[m.id] = m.status;
      setDrafts(next);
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

  const handleSaveStatus = async (m: MemberDto) => {
    const status = drafts[m.id] ?? m.status;
    if (status === m.status) return;
    setSavingId(m.id);
    try {
      await saveTradingMember(m.id, { status, version_id: m.version_id }, undefined);
      setMessage({ text: `Đã cập nhật trạng thái ${m.member_code}.`, type: 'success' });
      await load();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setSavingId(null);
    }
  };

  const statusChip = (s: string) => (
    <span
      style={{
        padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
        background: s === 'ACTIVE' ? 'rgba(14,203,129,0.15)'
          : s === 'STOPPED' ? 'rgba(246,70,93,0.15)'
          : s === 'PAUSED' ? 'rgba(252,213,53,0.15)' : 'rgba(132,142,156,0.15)',
        color: s === 'ACTIVE' ? '#0ecb81' : s === 'STOPPED' ? '#f6465d'
          : s === 'PAUSED' ? '#fcd535' : '#848e9c',
      }}
    >
      {s}
    </span>
  );

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Tham số hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Thành Viên Kinh Doanh</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>
          THÀNH VIÊN KINH DOANH – MÔI GIỚI (HDSD 2.2.7)
        </h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Danh sách thành viên kinh doanh và công ty môi giới được phép tham gia thị trường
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

      <div style={{ background: '#1e2329', border: '1px solid #2b3139', borderRadius: 8, padding: 20 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <div style={{ fontSize: 14, fontWeight: 600 }}>DANH SÁCH THÀNH VIÊN</div>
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
        </div>

        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, textAlign: 'left' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid #2b3139', color: '#848e9c', fontSize: 11 }}>
              <th style={{ padding: 12 }}>MÃ THÀNH VIÊN</th>
              <th style={{ padding: 12 }}>TÊN CÔNG TY</th>
              <th style={{ padding: 12 }}>LOẠI</th>
              <th style={{ padding: 12 }}>ĐIỆN THOẠI</th>
              <th style={{ padding: 12 }}>TRẠNG THÁI</th>
              <th style={{ padding: 12, textAlign: 'right' }}>VER</th>
              <th style={{ padding: 12, textAlign: 'right' }}>THAO TÁC</th>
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
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Chưa khai báo thành viên nào.
                </td>
              </tr>
            )}
            {!loading &&
              rows.map((m) => {
                const dirty = (drafts[m.id] ?? '') !== m.status;
                return (
                  <tr key={m.id} style={{ borderBottom: '1px solid #2b3139' }}>
                    <td style={{ padding: 12, fontFamily: 'monospace', fontWeight: 700, color: '#fcd535' }}>
                      {m.member_code}
                    </td>
                    <td style={{ padding: 12, fontWeight: 600 }}>{m.company_name}</td>
                    <td style={{ padding: 12, fontSize: 12, color: '#848e9c' }}>
                      {m.member_type === 'BROKERAGE_MEMBER' ? 'Môi giới' : 'Kinh doanh'}
                    </td>
                    <td style={{ padding: 12, fontSize: 12 }}>{m.phone || '—'}</td>
                    <td style={{ padding: 12 }}>
                      <div>{statusChip(m.status)}</div>
                      <select
                        aria-label={`Trạng thái thành viên ${m.member_code}`}
                        value={drafts[m.id] ?? m.status}
                        onChange={(e) => setDrafts((d) => ({ ...d, [m.id]: e.target.value }))}
                        style={{
                          marginTop: 4, padding: '3px 6px', fontSize: 11,
                          background: '#0b0e11', color: '#eaecef',
                          border: `1px solid ${dirty ? '#fcd535' : '#2b3139'}`, borderRadius: 4,
                        }}
                      >
                        <option value="ACTIVE">ACTIVE</option>
                        <option value="PAUSED">PAUSED</option>
                        <option value="STOPPED">STOPPED</option>
                        <option value="TERMINATED">TERMINATED</option>
                      </select>
                    </td>
                    <td style={{ padding: 12, textAlign: 'right', fontSize: 12, color: '#848e9c' }}>
                      {m.version_id}
                    </td>
                    <td style={{ padding: 12, textAlign: 'right' }}>
                      <button
                        onClick={() => void handleSaveStatus(m)}
                        disabled={!dirty || savingId === m.id}
                        title={dirty ? undefined : 'Chưa thay đổi'}
                        style={{
                          padding: '4px 10px', fontSize: 11, borderRadius: 4, border: 'none', fontWeight: 600,
                          cursor: dirty ? 'pointer' : 'not-allowed',
                          background: dirty ? '#fcd535' : '#2b3139', color: dirty ? '#000000' : '#5e6673',
                        }}
                      >
                        {savingId === m.id ? 'Đang lưu…' : 'Lưu'}
                      </button>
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