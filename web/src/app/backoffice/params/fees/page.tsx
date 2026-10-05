'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listFeeSchedules,
  saveFeeSchedule,
  errText,
  fmtMoney,
  toMoney4,
  TABULAR,
  type FeeSchedule,
} from '@/lib/paramsApi';

/**
 * 09-25 Task 4 — màn Biểu phí đọc `fee_schedules` + `fee_schedule_details`.
 *
 * Đây là màn **quan trọng nhất** của nhóm tham số: biểu phí quyết định tiền thực
 * thu. Vì vậy:
 * - `fee_value` là TIỀN ⇒ giữ **chuỗi**, `fmtMoney` + `tabular-nums`, không
 *   `Number()`/`parseFloat()` (Rule #1).
 * - Ghi luôn kèm `version_id` của bản ghi vừa đọc (khóa lạc quan). Hai người
 *   mở cùng một biểu phí thì người sau nhận 409 thay vì ghi đè.
 * - `details` chỉ được gửi khi người dùng bấm "Lưu chi tiết"; bỏ trống nghĩa là
 *   giữ nguyên danh sách cũ (server phân biệt `null` = giữ, `[]` = xoá hết).
 */
export default function FeesPage() {
  const [rows, setRows] = useState<FeeSchedule[]>([]);
  const [drafts, setDrafts] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(true);
  const [savingId, setSavingId] = useState<string | null>(null);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const list = await listFeeSchedules(undefined);
      setRows(list);
      const next: Record<string, string> = {};
      for (const f of list) next[f.id] = f.fee_value;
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

  const handleSave = async (f: FeeSchedule) => {
    const raw = (drafts[f.id] ?? '').trim();
    if (raw === '') {
      setMessage({ text: `${f.fee_code}: giá trị biểu phí không được để trống.`, type: 'error' });
      return;
    }
    setSavingId(f.id);
    try {
      // `toMoney4` ném lỗi khi chuỗi không phải số ⇒ báo lỗi tại ô, không gửi
      // dữ liệu bậy lên máy chủ.
      await saveFeeSchedule(
        f.id,
        { fee_value: toMoney4(raw), version_id: f.version_id },
        undefined,
      );
      setMessage({ text: `Đã cập nhật biểu phí ${f.fee_code}.`, type: 'success' });
      await load();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setSavingId(null);
    }
  };

  const calcLabel = (f: FeeSchedule) => {
    const value = f.calc_type === 'PERCENTAGE' ? `${f.fee_value}%` : fmtMoney(f.fee_value);
    const basis = f.calc_basis === 'TRANSACTION_QTY' ? 'theo số lượng' : 'theo giá trị GD';
    return `${value} / ${basis}`;
  };

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Tham số hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Biểu Phí</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>
          BIỂU PHÍ GIAO DỊCH &amp; LÃI (HDSD 2.2.11)
        </h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Khai báo biểu phí theo phạm vi và cách tính.{' '}
          <b style={{ color: '#fcd535' }}>Tiền — giữ chuỗi 4 chữ số</b>, có khóa lạc quan khi lưu.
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
          <div style={{ fontSize: 14, fontWeight: 600 }}>DANH SÁCH BIỂU PHÍ</div>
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
              <th style={{ padding: 12 }}>MÃ BIỂU PHÍ</th>
              <th style={{ padding: 12 }}>TÊN BIỂU PHÍ</th>
              <th style={{ padding: 12 }}>PHÂN LOẠI</th>
              <th style={{ padding: 12 }}>CÁCH TÍNH</th>
              <th style={{ padding: 12 }}>GIÁ TRỊ ÁP DỤNG</th>
              <th style={{ padding: 12 }}>KHOẢNG</th>
              <th style={{ padding: 12 }}>CHI TIẾT</th>
              <th style={{ padding: 12 }}>TRẠNG THÁI</th>
              <th style={{ padding: 12, textAlign: 'right' }}>VER</th>
              <th style={{ padding: 12, textAlign: 'right' }}>THAO TÁC</th>
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={10} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Đang tải dữ liệu từ máy chủ…
                </td>
              </tr>
            )}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={10} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Chưa khai báo biểu phí nào.
                </td>
              </tr>
            )}
            {!loading &&
              rows.map((f) => {
                const dirty = (drafts[f.id] ?? '') !== f.fee_value;
                return (
                  <tr key={f.id} style={{ borderBottom: '1px solid #2b3139' }}>
                    <td style={{ padding: 12, fontFamily: 'monospace', fontWeight: 700, color: '#fcd535' }}>
                      {f.fee_code}
                    </td>
                    <td style={{ padding: 12, fontWeight: 600 }}>{f.fee_name}</td>
                    <td style={{ padding: 12, fontSize: 11 }}>
                      <div style={{ color: '#eaecef' }}>{f.fee_type}</div>
                      <div style={{ color: '#848e9c' }}>{f.scope}</div>
                    </td>
                    <td style={{ padding: 12, fontSize: 12 }}>
                      <div>{f.calc_type === 'PERCENTAGE' ? 'Phần trăm' : 'Cố định'}</div>
                      <div style={{ color: '#848e9c', fontSize: 11 }}>
                        {f.calc_basis === 'TRANSACTION_QTY' ? 'theo số lượng' : 'theo giá trị GD'}
                      </div>
                    </td>
                    <td style={{ padding: 12, ...TABULAR }}>
                      <input
                        aria-label={`Giá trị biểu phí ${f.fee_code}`}
                        value={drafts[f.id] ?? ''}
                        onChange={(e) => setDrafts((d) => ({ ...d, [f.id]: e.target.value }))}
                        style={{
                          width: 110, padding: '5px 8px', fontSize: 12,
                          background: '#0b0e11', color: '#eaecef',
                          border: `1px solid ${dirty ? '#fcd535' : '#2b3139'}`, borderRadius: 4,
                          fontVariantNumeric: 'tabular-nums',
                        }}
                      />
                      <div style={{ fontSize: 10, color: '#5e6673', marginTop: 2 }}>{calcLabel(f)}</div>
                    </td>
                    <td style={{ padding: 12, fontSize: 11, color: '#848e9c', ...TABULAR }}>
                      {f.min_fee} … {f.max_fee}
                    </td>
                    <td style={{ padding: 12, fontSize: 11, color: '#848e9c' }}>
                      {f.details.length === 0 ? (
                        <span style={{ color: '#5e6673' }}>Áp dụng chung</span>
                      ) : (
                        f.details.map((d) => (
                          <div key={d.id} style={{ ...TABULAR }}>
                            <span style={{ fontFamily: 'monospace', color: '#fcd535' }}>{d.ref_code}</span>{' '}
                            {fmtMoney(d.fee_value)}
                          </div>
                        ))
                      )}
                    </td>
                    <td style={{ padding: 12 }}>
                      <span
                        style={{
                          padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
                          background: f.status === 'ACTIVE' ? 'rgba(14,203,129,0.15)' : 'rgba(132,142,156,0.15)',
                          color: f.status === 'ACTIVE' ? '#0ecb81' : '#848e9c',
                        }}
                      >
                        {f.status}
                      </span>
                    </td>
                    <td style={{ padding: 12, textAlign: 'right', fontSize: 12, color: '#848e9c', ...TABULAR }}>
                      {f.version_id}
                    </td>
                    <td style={{ padding: 12, textAlign: 'right' }}>
                      <button
                        onClick={() => void handleSave(f)}
                        disabled={!dirty || savingId === f.id}
                        title={dirty ? undefined : 'Chưa thay đổi'}
                        style={{
                          padding: '4px 10px', fontSize: 11, borderRadius: 4, border: 'none', fontWeight: 600,
                          cursor: dirty ? 'pointer' : 'not-allowed',
                          background: dirty ? '#fcd535' : '#2b3139', color: dirty ? '#000000' : '#5e6673',
                        }}
                      >
                        {savingId === f.id ? 'Đang lưu…' : 'Lưu'}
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