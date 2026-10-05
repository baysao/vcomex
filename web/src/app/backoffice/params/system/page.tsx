'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listSystemParams,
  saveSystemParam,
  errText,
  toMoney4,
  fmtMoney,
  TABULAR,
  type SystemParameter,
} from '@/lib/paramsApi';

/**
 * 09-25 Task 4 — màn Tham số hệ thống đọc `system_parameters` trên PostgreSQL.
 *
 * Ghi tham số dùng optimistic lock: luôn gửi `version_id` của bản ghi **vừa đọc
 ***. Server trả 400 nếu thiếu, 409 nếu lệch ⇒ nếu có người khác sửa giữa lúc,
 * màn báo xung đột thay vì âm thầm ghi đè.
 */
export default function SystemParamsPage() {
  const [rows, setRows] = useState<SystemParameter[]>([]);
  const [loading, setLoading] = useState(true);
  const [savingKey, setSavingKey] = useState<string | null>(null);
  const [drafts, setDrafts] = useState<Record<string, string>>({});
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const list = await listSystemParams(undefined);
      setRows(list);
      // Mỗi lần tải lại, nạp giá trị hiện tại vào ô sửa.
      const next: Record<string, string> = {};
      for (const p of list) next[p.param_key] = p.param_value;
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

  const handleSave = async (p: SystemParameter) => {
    const raw = (drafts[p.param_key] ?? '').trim();
    if (raw === '') {
      setMessage({ text: `${p.param_key}: giá trị không được để trống.`, type: 'error' });
      return;
    }
    setSavingKey(p.param_key);
    try {
      await saveSystemParam(p.param_key, {
        param_value: raw,
        version_id: p.version_id,
      });
      setMessage({ text: `Đã cập nhật ${p.param_key}.`, type: 'success' });
      await load();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setSavingKey(null);
    }
  };

  const numeric = (t: string) => t === 'NUMBER' || t === 'PERCENT';

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Tham số hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Tham Số Hệ Thống</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>
          THAM SỐ HỆ THỐNG (HDSD 2.2.5)
        </h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Khai báo tham số chung dùng cho toàn hệ thống (thuế, kỳ hạn, mặc định…){' '}
          <b style={{ color: '#fcd535' }}>Ghi có khóa lạc quan</b> — mỗi lần lưu gửi kèm
          version của bản ghi vừa đọc.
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
          <div style={{ fontSize: 14, fontWeight: 600 }}>DANH SÁCH THAM SỐ</div>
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
              <th style={{ padding: 12 }}>MÃ THAM SỐ</th>
              <th style={{ padding: 12 }}>MÔ TẢ</th>
              <th style={{ padding: 12 }}>KIỂU DỮ LIỆU</th>
              <th style={{ padding: 12 }}>PHÂN LOẠI</th>
              <th style={{ padding: 12 }}>GIÁ TRỊ HIỆN TẠI</th>
              <th style={{ padding: 12, textAlign: 'right' }}>VERSION</th>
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
                  Chưa có tham số nào trong hệ thống.
                </td>
              </tr>
            )}
            {!loading &&
              rows.map((p) => {
                const dirty = (drafts[p.param_key] ?? '') !== p.param_value;
                return (
                  <tr key={p.param_key} style={{ borderBottom: '1px solid #2b3139' }}>
                    <td style={{ padding: 12, fontFamily: 'monospace', fontWeight: 700, color: '#fcd535' }}>
                      {p.param_key}
                    </td>
                    <td style={{ padding: 12, fontSize: 12, color: '#848e9c' }}>
                      {p.description || '—'}
                    </td>
                    <td style={{ padding: 12, fontSize: 12 }}>{p.data_type}</td>
                    <td style={{ padding: 12, fontSize: 12 }}>{p.category}</td>
                    <td style={{ padding: 12, ...TABULAR }}>
                      <input
                        value={drafts[p.param_key] ?? ''}
                        onChange={(e) =>
                          setDrafts((d) => ({ ...d, [p.param_key]: e.target.value }))
                        }
                        style={{
                          width: 140, padding: '5px 8px', fontSize: 12,
                          background: '#0b0e11', color: '#eaecef',
                          border: `1px solid ${dirty ? '#fcd535' : '#2b3139'}`, borderRadius: 4,
                          fontVariantNumeric: 'tabular-nums',
                        }}
                      />
                      {numeric(p.data_type) && (drafts[p.param_key] ?? '') !== '' ? (
                        <div style={{ fontSize: 10, color: '#5e6673', marginTop: 2 }}>
                          ≈ {fmtMoney(normalizeForDisplay(drafts[p.param_key]))}
                        </div>
                      ) : null}
                    </td>
                    <td style={{ padding: 12, textAlign: 'right', fontSize: 12, color: '#848e9c', ...TABULAR }}>
                      {p.version_id}
                    </td>
                    <td style={{ padding: 12, textAlign: 'right' }}>
                      <button
                        onClick={() => void handleSave(p)}
                        disabled={!dirty || savingKey === p.param_key}
                        title={dirty ? undefined : 'Chưa thay đổi'}
                        style={{
                          padding: '4px 10px', fontSize: 11, borderRadius: 4, border: 'none',
                          fontWeight: 600, cursor: dirty ? 'pointer' : 'not-allowed',
                          background: dirty ? '#fcd535' : '#2b3139',
                          color: dirty ? '#000000' : '#5e6673',
                        }}
                      >
                        {savingKey === p.param_key ? 'Đang lưu…' : 'Lưu'}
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

/**
 * Chuẩn hoá chuỗi người dùng gõ thành 4 chữ số thập phan để hiển thị.
 * `toMoney4` ném lỗi khi không phải số — ô nhập có thể là chuỗi bất kỳ, nên
 * hàm này nuốt lỗi và hiển thị nguyên chuỗi thay vì làm sập cả màn hình.
 * Việc chuẩn hoá thật sự diễn ra ở server khi ghi.
 */
function normalizeForDisplay(raw: string): string {
  try {
    return toMoney4(raw);
  } catch {
    return raw;
  }
}