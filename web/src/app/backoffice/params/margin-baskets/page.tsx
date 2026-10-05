'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listMarginBaskets,
  saveMarginBasket,
  errText,
  fmtMoney,
  toMoney4,
  TABULAR,
  type MarginRatioBasket,
} from '@/lib/paramsApi';

/**
 * 09-25 Task 4 — màn Rổ hệ số ký quỹ đọc `margin_ratio_baskets` +
 * `margin_ratio_basket_items`.
 *
 * LƯU Ý về `items`: adapter PG **lưu** dòng con (RAM không lưu — xem ghi chú
 * deviation trong `product_config_repo_pg.go`). Màn này chỉ hiển thị, không cho
 * sửa `items` từng dòng: đường ghi ở mức item cần một quyết định nghiệp vụ
 * (ai duyệt thay đổi tỷ lệ ký quỹ) chưa có trong PLAN, nên không bịa.
 *
 * Tỷ lệ ký quỹ là dữ liệu tài chính ⇒ `tabular-nums` + giữ chuỗi (Rule #1).
 */
export default function MarginBasketsPage() {
  const [rows, setRows] = useState<MarginRatioBasket[]>([]);
  const [drafts, setDrafts] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(true);
  const [savingId, setSavingId] = useState<string | null>(null);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const list = await listMarginBaskets(undefined);
      setRows(list);
      const next: Record<string, string> = {};
      for (const b of list) next[b.id] = b.status;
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

  const handleSaveStatus = async (b: MarginRatioBasket) => {
    const status = drafts[b.id] ?? b.status;
    if (status === b.status) return;
    setSavingId(b.id);
    try {
      await saveMarginBasket(b.id, { status, version_id: b.version_id }, undefined);
      setMessage({ text: `Đã cập nhật trạng thái rổ ${b.basket_code}.`, type: 'success' });
      await load();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setSavingId(null);
    }
  };

  const pct = (raw: string) => {
    try {
      return `${toMoney4(raw)}%`;
    } catch {
      return `${raw}%`;
    }
  };

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Tham số hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Rổ Hệ Số Ký Quỹ</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>
          KHAI BÁO RỔ HỆ SỐ KÝ QUỸ (HDSD 2.2.9)
        </h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Rổ ký quỹ theo hợp đồng, áp dụng cho cá nhân và doanh nghiệp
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
          <div style={{ fontSize: 14, fontWeight: 600 }}>DANH SÁCH RỔ KÝ QUỸ</div>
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
              <th style={{ padding: 12 }}>MÃ RỔ</th>
              <th style={{ padding: 12 }}>TÊN RỔ KÝ QUỸ</th>
              <th style={{ padding: 12 }}>TÍNH CHẤT</th>
              <th style={{ padding: 12 }}>HỆ SỐ CÁ NHÂN</th>
              <th style={{ padding: 12 }}>HỆ SỐ DOANH NGHIỆP</th>
              <th style={{ padding: 12 }}>DUYỆT</th>
              <th style={{ padding: 12 }}>TRẠNG THÁI</th>
              <th style={{ padding: 12, textAlign: 'right' }}>VER</th>
              <th style={{ padding: 12, textAlign: 'right' }}>THAO TÁC</th>
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={9} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Đang tải dữ liệu từ máy chủ…
                </td>
              </tr>
            )}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={9} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Chưa khai báo rổ ký quỹ nào.
                </td>
              </tr>
            )}
            {!loading &&
              rows.map((b) => {
                const dirty = (drafts[b.id] ?? '') !== b.status;
                return (
                  <tr key={b.id} style={{ borderBottom: '1px solid #2b3139' }}>
                    <td style={{ padding: 12, fontFamily: 'monospace', fontWeight: 700, color: '#fcd535' }}>
                      {b.basket_code}
                    </td>
                    <td style={{ padding: 12, fontWeight: 600 }}>{b.basket_name}</td>
                    <td style={{ padding: 12, fontSize: 12 }}>{b.nature}</td>
                    <td style={{ padding: 12, fontSize: 12, ...TABULAR, color: '#eaecef' }}>
                      {b.items.length === 0 ? (
                        <span style={{ color: '#5e6673' }}>Chưa có hợp đồng</span>
                      ) : (
                        b.items.map((it) => (
                          <div key={it.id} style={{ fontSize: 11 }}>
                            <span style={{ fontFamily: 'monospace', color: '#848e9c' }}>{it.contract_code}</span>{' '}
                            <b>{pct(it.individual_margin_ratio_pct)}</b>
                          </div>
                        ))
                      )}
                    </td>
                    <td style={{ padding: 12, fontSize: 12, ...TABULAR, color: '#eaecef' }}>
                      {b.items.length === 0 ? (
                        <span style={{ color: '#5e6673' }}>—</span>
                      ) : (
                        b.items.map((it) => (
                          <div key={it.id} style={{ fontSize: 11 }}>{pct(it.corporate_margin_ratio_pct)}</div>
                        ))
                      )}
                    </td>
                    <td style={{ padding: 12, fontSize: 12 }}>
                      <span
                        style={{
                          padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
                          background: b.approval_status === 'ACTIVE' ? 'rgba(14,203,129,0.15)' : 'rgba(252,213,53,0.15)',
                          color: b.approval_status === 'ACTIVE' ? '#0ecb81' : '#fcd535',
                        }}
                      >
                        {b.approval_status}
                      </span>
                    </td>
                    <td style={{ padding: 12 }}>
                      <select
                        aria-label={`Trạng thái rổ ${b.basket_code}`}
                        value={drafts[b.id] ?? b.status}
                        onChange={(e) => setDrafts((d) => ({ ...d, [b.id]: e.target.value }))}
                        style={{
                          padding: '5px 8px', fontSize: 12, background: '#0b0e11', color: '#eaecef',
                          border: `1px solid ${dirty ? '#fcd535' : '#2b3139'}`, borderRadius: 4,
                        }}
                      >
                        <option value="ACTIVE">ACTIVE</option>
                        <option value="EXPIRED">EXPIRED</option>
                      </select>
                    </td>
                    <td style={{ padding: 12, textAlign: 'right', fontSize: 12, color: '#848e9c', ...TABULAR }}>
                      {b.version_id}
                    </td>
                    <td style={{ padding: 12, textAlign: 'right' }}>
                      <button
                        onClick={() => void handleSaveStatus(b)}
                        disabled={!dirty || savingId === b.id}
                        title={dirty ? undefined : 'Chưa thay đổi'}
                        style={{
                          padding: '4px 10px', fontSize: 11, borderRadius: 4, border: 'none', fontWeight: 600,
                          cursor: dirty ? 'pointer' : 'not-allowed',
                          background: dirty ? '#fcd535' : '#2b3139', color: dirty ? '#000000' : '#5e6673',
                        }}
                      >
                        {savingId === b.id ? 'Đang lưu…' : 'Lưu'}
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