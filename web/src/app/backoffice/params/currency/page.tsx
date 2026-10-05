'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listFXRates,
  saveFXRate,
  errText,
  fmtMoney,
  toMoney4,
  TABULAR,
  type CurrencyExchangeRate,
} from '@/lib/paramsApi';

/**
 * 09-25 Task 4 — màn Tỷ giá quy đổi đọc `currency_exchange_rates`.
 *
 * Kỷ luật tiền (Rule #1): TỶ GIÁ là TIỀN. Ô nhập giữ **chuỗi**, không ép kiểu
 * số; hiển thị qua `fmtMoney` + `TABULAR`; chuẩn hoá 4 chữ số bằng `toMoney4`
 * trước khi gửi. Không có `Number(...)`/`parseFloat(...)` ở đây.
 *
 * Ghi dùng optimistic lock — gửi `version_id` của bản ghi vừa đọc.
 */
type Draft = { exchange_rate: string; buy_rate: string; sell_rate: string };

export default function CurrencyPage() {
  const [rows, setRows] = useState<CurrencyExchangeRate[]>([]);
  const [drafts, setDrafts] = useState<Record<string, Draft>>({});
  const [loading, setLoading] = useState(true);
  const [savingCode, setSavingCode] = useState<string | null>(null);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const list = await listFXRates(undefined);
      setRows(list);
      const next: Record<string, Draft> = {};
      for (const r of list) {
        next[r.currency_code] = {
          exchange_rate: r.exchange_rate,
          buy_rate: r.buy_rate,
          sell_rate: r.sell_rate,
        };
      }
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

  const handleSave = async (r: CurrencyExchangeRate) => {
    const d = drafts[r.currency_code];
    if (!d) return;
    setSavingCode(r.currency_code);
    try {
      // Chuẩn hoá 4 chữ số trước khi gửi; `toMoney4` ném lỗi nếu sai định dạng
      // ⇒ báo cho người dùng biết ô nào sai, thay vì gửi chuỗi bậy lên server.
      await saveFXRate(
        r.currency_code,
        {
          exchange_rate: toMoney4(d.exchange_rate),
          buy_rate: toMoney4(d.buy_rate),
          sell_rate: toMoney4(d.sell_rate),
          version_id: r.version_id,
        },
        undefined,
      );
      setMessage({ text: `Đã cập nhật tỷ giá ${r.currency_code}.`, type: 'success' });
      await load();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setSavingCode(null);
    }
  };

  const input = (
    value: string,
    onChange: (v: string) => void,
    dirty: boolean,
    ariaLabel: string,
  ) => (
    <input
      aria-label={ariaLabel}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      style={{
        width: 120, padding: '5px 8px', fontSize: 12,
        background: '#0b0e11', color: '#eaecef',
        border: `1px solid ${dirty ? '#fcd535' : '#2b3139'}`, borderRadius: 4,
        fontVariantNumeric: 'tabular-nums',
      }}
    />
  );

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Tham số hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Tỷ Giá Quy Đổi</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>
          TỶ GIÁ QUY ĐỔI NGOẠI TỆ (HDSD 2.2.6)
        </h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Tỷ giá quy đổi sang VND dùng cho ký quỹ và báo cáo.{' '}
          <b style={{ color: '#fcd535' }}>Tiền — nhập &amp; hiển thị dạng chuỗi 4 chữ số</b>, có
          khóa lạc quan khi lưu.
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
          <div style={{ fontSize: 14, fontWeight: 600 }}>BẢNG TỶ GIÁ</div>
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
              <th style={{ padding: 12 }}>MÃ NGOẠI TỆ</th>
              <th style={{ padding: 12 }}>TỶ GIÁ HỐI ĐỔI (VND)</th>
              <th style={{ padding: 12 }}>TỶ GIÁ MUA</th>
              <th style={{ padding: 12 }}>TỶ GIÁ BÁN</th>
              <th style={{ padding: 12 }}>TRẠNG THÁI</th>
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
                  Chưa khai báo tỷ giá nào.
                </td>
              </tr>
            )}
            {!loading &&
              rows.map((r) => {
                const d = drafts[r.currency_code];
                const dirty =
                  !!d &&
                  (d.exchange_rate !== r.exchange_rate ||
                    d.buy_rate !== r.buy_rate ||
                    d.sell_rate !== r.sell_rate);
                return (
                  <tr key={r.currency_code} style={{ borderBottom: '1px solid #2b3139' }}>
                    <td style={{ padding: 12, fontFamily: 'monospace', fontWeight: 700, color: '#fcd535' }}>
                      {r.currency_code}
                    </td>
                    <td style={{ padding: 12, ...TABULAR }}>
                      {d
                        ? input(d.exchange_rate, (v) => setDrafts((x) => ({ ...x, [r.currency_code]: { ...d, exchange_rate: v } })), dirty, `Tỷ giá hối đổi ${r.currency_code}`)
                        : '—'}
                      <div style={{ fontSize: 10, color: '#5e6673', marginTop: 2 }}>
                        {fmtMoney(r.exchange_rate)}
                      </div>
                    </td>
                    <td style={{ padding: 12, ...TABULAR }}>
                      {d
                        ? input(d.buy_rate, (v) => setDrafts((x) => ({ ...x, [r.currency_code]: { ...d, buy_rate: v } })), dirty, `Tỷ giá mua ${r.currency_code}`)
                        : '—'}
                    </td>
                    <td style={{ padding: 12, ...TABULAR }}>
                      {d
                        ? input(d.sell_rate, (v) => setDrafts((x) => ({ ...x, [r.currency_code]: { ...d, sell_rate: v } })), dirty, `Tỷ giá bán ${r.currency_code}`)
                        : '—'}
                    </td>
                    <td style={{ padding: 12 }}>
                      <span
                        style={{
                          padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
                          background: r.status === 'ACTIVE' ? 'rgba(14,203,129,0.15)' : 'rgba(132,142,156,0.15)',
                          color: r.status === 'ACTIVE' ? '#0ecb81' : '#848e9c',
                        }}
                      >
                        {r.status}
                      </span>
                    </td>
                    <td style={{ padding: 12, textAlign: 'right', fontSize: 12, color: '#848e9c', ...TABULAR }}>
                      {r.version_id}
                    </td>
                    <td style={{ padding: 12, textAlign: 'right' }}>
                      <button
                        onClick={() => void handleSave(r)}
                        disabled={!dirty || savingCode === r.currency_code}
                        title={dirty ? undefined : 'Chưa thay đổi'}
                        style={{
                          padding: '4px 10px', fontSize: 11, borderRadius: 4, border: 'none',
                          fontWeight: 600, cursor: dirty ? 'pointer' : 'not-allowed',
                          background: dirty ? '#fcd535' : '#2b3139',
                          color: dirty ? '#000000' : '#5e6673',
                        }}
                      >
                        {savingCode === r.currency_code ? 'Đang lưu…' : 'Lưu'}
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