'use client';

/**
 * 09-28 Task 2 — Màn "RBAC & Audit Trail" đọc API thật
 * `/api/v1/backoffice/security/audit`.
 *
 * BA THAY ĐỔI SO VỚI BẢN GIỮ NGUYÊN DỮ LIỆU MÔ PHỎNG (09-25):
 *
 * 1. `MOCK_AUDIT` và `simulateRBACViolation` **đã xoá**. Trước đây nút "Thử
 *    nghiệm" chỉ `setState` một dòng bịa trong React và hiện popup "403
 *    Forbidden — SEV-1 audit log has been recorded": **không có request nào được
 *    gửi**, không chặn gì, không ghi gì. Đó là dữ liệu tuân thủ giả — nguy hiểm
 *    hơn hẳn việc không có màn.
 *
 * 2. Huy hiệu "Hash Chain Verified" **tính từ server**, không phải chuỗi hằng.
 *    `chain.verified` là kết quả `HashChainService.VerifyFullChain` trên dữ liệu
 *    đọc từ PostgreSQL. Chuỗi đứt ⇒ huy hiệu đỏ kèm vị trí hỏng.
 *
 * 3. Cột "Hash" lấy `current_hash` thật (trước đây mọi dòng đều chữ "Verified"
 *    cứng, kể cả dòng không tồn tại).
 *
 * Vi phạm SoD giờ được tạo bằng cách **gọi API thật** qua các màn nghiệp vụ
 * (duyệt chi nhánh / duyệt giao dịch tiền với maker = checker) — server trả
 * 403 và tự ghi bản ghi SEV-1. Màn này không còn nút giả lập nữa.
 */

import React, { useCallback, useEffect, useState } from 'react';

import {
  listAuditTrail,
  errText,
  TABULAR,
  type AuditEntry,
  type AuditChainStatus,
} from '@/lib/securityApi';

export default function SecurityPage() {
  const [entries, setEntries] = useState<AuditEntry[]>([]);
  const [chain, setChain] = useState<AuditChainStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [search, setSearch] = useState('');

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const trail = await listAuditTrail();
      setEntries(trail.entries);
      setChain(trail.chain);
      setError(null);
    } catch (err) {
      setError(errText(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const q = search.trim().toLowerCase();
  const rows = q === ''
    ? entries
    : entries.filter((e) =>
      e.actor.toLowerCase().includes(q) ||
      e.operation.toLowerCase().includes(q) ||
      e.resource.toLowerCase().includes(q) ||
      e.resource_id.toLowerCase().includes(q) ||
      e.audit_uuid.toLowerCase().includes(q));

  // Chưa tải xong thì không kết luận gì về chuỗi — hiện "chưa kiểm tra", không
  // phải xanh cũng không phải đỏ.
  const chainTone = chain === null
    ? { label: 'Chưa kiểm tra', bg: 'rgba(133,142,156,0.12)', fg: 'var(--text-tertiary, #5e6673)' }
    : chain.verified
      ? { label: 'Hash Chain Verified', bg: 'rgba(14,203,129,0.15)', fg: '#0ecb81' }
      : {
        label: chain.broken_at >= 0 ? `Chuỗi đứt tại #${chain.broken_at}` : 'Chuỗi không hợp lệ',
        bg: 'rgba(246,70,93,0.2)',
        fg: '#f6465d',
      };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      <div className="bo-crumb">
        <span>Quản trị hệ thống</span>
        <span>/</span>
        <span className="bo-sub-sm">RBAC & Audit Trail</span>
      </div>

      {/* Vi phạm SoD giờ phát sinh từ nghiệp vụ thật — không còn nút giả lập. */}
      <div style={{
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-lg, 8px)',
        padding: 20,
      }}>
        <div style={{ fontSize: 14, fontWeight: 600, marginBottom: 12 }}>
          Kiểm soát RBAC (TC_BO_RBAC_01)
        </div>
        <div style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
          Vi phạm bất kiêm nhiệm (Maker tự duyệt) được phát hiện và ghi vào chuỗi Hash
          Chain WORM từ phía server. Để tạo vi phạm thật: tại mình <b>Duyệt chi nhánh</b>{' '}
          hoặc <b>Duyệt giao dịch tiền</b>, dùng tài khoản vừa là Maker để duyệt chính
          giao dịch của mình — API trả <b>403</b> và ghi một bản ghi SEV-1 hiện ở bảng
          bên dưới.
        </div>
      </div>

      {error && (
        <div style={{
          background: 'rgba(246,70,93,0.12)', border: '1px solid #f6465d',
          borderRadius: 'var(--radius-lg, 8px)', padding: '12px 16px',
          color: '#f6465d', fontSize: 13,
        }}>
          Không tải được audit trail: {error}
        </div>
      )}

      {/* WORM Audit Log Table */}
      <div style={{
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-lg, 8px)',
        overflow: 'hidden',
      }}>
        <div style={{
          padding: '14px 20px',
          borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
          gap: 12, flexWrap: 'wrap',
        }}>
          <span style={{ fontSize: 14, fontWeight: 600 }}>
            Immutable WORM Audit Trail
            {chain !== null && (
              <span style={{ marginLeft: 8, fontSize: 11, color: 'var(--text-tertiary, #5e6673)', fontWeight: 400 }}>
                {chain.length} bản ghi
                {chain.head && ` · đỉnh chuỗi ${chain.head.slice(0, 12)}…`}
              </span>
            )}
          </span>
          <span style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <input
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Tìm actor / operation / resource…"
              style={{
                fontSize: 12, padding: '5px 10px', borderRadius: 'var(--radius-sm, 4px)',
                background: 'var(--surface-elevated-dark, #2b3139)',
                border: '1px solid var(--hairline-on-dark, #2b3139)',
                color: 'var(--text-primary, #eaecef)', minWidth: 220,
              }}
            />
            <button onClick={() => void load()} style={{
              fontSize: 12, fontWeight: 600, padding: '5px 12px', cursor: 'pointer',
              background: 'transparent', color: 'var(--text-secondary, #848e9c)',
              border: '1px solid var(--hairline-on-dark, #2b3139)',
              borderRadius: 'var(--radius-sm, 4px)',
            }}>Tải lại</button>
            <span style={{
              fontSize: 11, fontWeight: 600, padding: '3px 10px',
              borderRadius: 'var(--radius-pill, 9999px)',
              background: chainTone.bg, color: chainTone.fg,
            }}>{chainTone.label}</span>
          </span>
        </div>

        {/* Lý do chuỗi hỏng — không được giấu, đây là cảnh báo tuân thủ. */}
        {chain !== null && !chain.verified && chain.reason && (
          <div style={{
            padding: '10px 20px', fontSize: 12, color: '#f6465d',
            background: 'rgba(246,70,93,0.08)',
            borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
          }}>
            {chain.reason}
          </div>
        )}

        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 12, ...TABULAR }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
              {['Audit ID', 'Actor', 'Role', 'Action', 'Resource', 'Timestamp', 'Severity', 'Hash'].map((h) => (
                <th key={h} style={{
                  padding: '8px 12px', textAlign: 'left', fontWeight: 600,
                  color: 'var(--text-tertiary, #5e6673)', fontSize: 11,
                  textTransform: 'uppercase', letterSpacing: '0.5px',
                }}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr><td colSpan={8} style={{ padding: 24, textAlign: 'center', color: 'var(--text-tertiary, #5e6673)' }}>
                Đang tải audit trail…
              </td></tr>
            )}
            {!loading && rows.length === 0 && (
              <tr><td colSpan={8} style={{ padding: 24, textAlign: 'center', color: 'var(--text-tertiary, #5e6673)' }}>
                {q === '' ? 'Chưa có bản ghi kiểm toán nào.' : `Không có bản ghi khớp “${q}”.`}
              </td></tr>
            )}
            {rows.map((entry) => {
              const isSev1 = entry.severity === 'SEV-1';
              return (
                <tr key={entry.log_id} style={{
                  borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
                  background: isSev1 ? 'rgba(246,70,93,0.08)' : 'transparent',
                }}>
                  <td style={{ padding: '8px 12px', color: 'var(--text-secondary, #848e9c)', fontFamily: "'JetBrains Mono', monospace", fontSize: 11 }}>{entry.audit_uuid}</td>
                  <td style={{ padding: '8px 12px', color: 'var(--text-primary, #eaecef)' }}>{entry.actor}</td>
                  <td style={{ padding: '8px 12px', color: 'var(--text-secondary, #848e9c)' }}>{entry.role}</td>
                  <td style={{ padding: '8px 12px' }}>
                    <span style={{
                      padding: '2px 8px', borderRadius: 'var(--radius-xs, 2px)',
                      fontSize: 11, fontWeight: 600,
                      background: entry.operation === 'APPROVE' ? 'rgba(14,203,129,0.15)' : entry.operation === 'REJECT' ? 'rgba(246,70,93,0.15)' : 'rgba(133,142,156,0.15)',
                      color: entry.operation === 'APPROVE' ? '#0ecb81' : entry.operation === 'REJECT' ? '#f6465d' : 'var(--text-secondary, #848e9c)',
                    }}>{entry.operation}</span>
                  </td>
                  <td style={{ padding: '8px 12px', color: 'var(--text-secondary, #848e9c)', fontFamily: "'JetBrains Mono', monospace", fontSize: 11 }}>
                    {entry.resource_id}
                  </td>
                  <td style={{ padding: '8px 12px', color: 'var(--text-secondary, #848e9c)' }}>{entry.timestamp}</td>
                  <td style={{ padding: '8px 12px' }}>
                    <span style={{
                      padding: '2px 8px', borderRadius: 'var(--radius-pill, 9999px)',
                      fontSize: 11, fontWeight: 700,
                      background: isSev1 ? 'rgba(246,70,93,0.2)' : 'rgba(133,142,156,0.1)',
                      color: isSev1 ? '#f6465d' : 'var(--text-tertiary, #5e6673)',
                    }}>{entry.severity}</span>
                  </td>
                  <td style={{ padding: '8px 12px' }}>
                    {/* Hash thật, cắt ngắn để đọc — hover hiện đầy đủ. */}
                    <span
                      title={entry.current_hash}
                      style={{
                        padding: '2px 8px', borderRadius: 'var(--radius-xs, 2px)',
                        fontSize: 10, fontWeight: 600,
                        background: 'rgba(14,203,129,0.1)', color: '#0ecb81',
                        fontFamily: "'JetBrains Mono', monospace",
                      }}
                    >{entry.current_hash.slice(0, 10)}…</span>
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