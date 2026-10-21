'use client';

import React, { useCallback, useEffect, useState } from 'react';
import {
  listFXRates,
  saveFXRate,
  deleteFXRate,
  exportFXRatesCsv,
  errText,
  fmtMoney,
  toMoney4,
  TABULAR,
  type CurrencyExchangeRate,
} from '@/lib/paramsApi';

/**
 * 09-33 — màn Tỷ giá quy đổi đọc `currency_exchange_rates` trên PostgreSQL.
 *
 * Dựng lại theo hình: 6 cột (`Thao tác | Nguyên tệ | Tỷ giá quy đổi | Tỷ giá
 * mua | Tỷ giá bán | Trạng thái`), ô tìm kiếm dưới mỗi header (lọc client),
 * nút **Tạo mới** + **Kết xuất**, sửa qua modal 4 trường, xoá qua icon thùng
 * rác. Ô liệt kê READ-ONLY — mọi ghi đi qua modal (mẫu của `params/system`).
 *
 * Kỷ luật tiền (Rule #1): tỷ giá là **tiền** ⇒ ô nhập giữ **chuỗi**, không ép
 * kiểu số; hiển thị qua `fmtMoney` + `TABULAR`; chuẩn hoá 4 chữ số bằng
 * `toMoney4` trước khi gửi. KHÔNG có `Number(...)`/`parseFloat(...)` ở đây.
 *
 * Ghi dùng optimistic lock — gửi `version_id` của bản ghi vừa đọc (sửa);
 * tạo mới thì KHÔNG gửi ⇒ server coi là dòng mới ⇒ 201.
 */

/** Khớp `appsec.ValidateID` + cột `currency_code VARCHAR(10)` phía server. */
const CURRENCY_CODE_RE = /^[A-Za-z0-9_-]{1,10}$/;

/** "0" / "0.0000" ⇒ bằng 0 — so khớp chuỗi, KHÔNG ép Number (Rule #1). */
const ZERO_RE = /^0+(?:\.0+)?$/;

/** Nhãn trạng thái thật của `currency_exchange_rates.status` (ACTIVE/INACTIVE). */
function statusLabel(status: string): string {
  if (status === 'ACTIVE') return 'Đang áp dụng';
  if (status === 'INACTIVE') return 'Ngừng áp dụng';
  return status || '—';
}

function pillClass(status: string): string {
  return status === 'ACTIVE' ? 'is-ok' : 'is-muted';
}

type Form = {
  mode: 'create' | 'edit';
  code: string;
  exchange: string;
  buy: string;
  sell: string;
  versionId?: string;
};

export default function CurrencyPage() {
  const [rows, setRows] = useState<CurrencyExchangeRate[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);
  const [filters, setFilters] = useState({ code: '', exchange: '', buy: '', sell: '', status: '' });

  const [form, setForm] = useState<Form | null>(null);
  const [formErr, setFormErr] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [deletingCode, setDeletingCode] = useState<string | null>(null);
  const [exporting, setExporting] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      // KHÔNG setMessage(null) ở đây (09-32): load chạy sau MỌI thao tác —
      // tự xoá message sẽ làm banner thành công biến mất ngay.
      setRows(await listFXRates(undefined));
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const openCreate = () => {
    setFormErr(null);
    setForm({ mode: 'create', code: '', exchange: '', buy: '', sell: '' });
  };

  const openEdit = (r: CurrencyExchangeRate) => {
    setFormErr(null);
    setForm({
      mode: 'edit',
      code: r.currency_code,
      exchange: r.exchange_rate,
      buy: r.buy_rate,
      sell: r.sell_rate,
      versionId: r.version_id,
    });
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form) return;

    const code = form.code.trim().toUpperCase();
    if (!CURRENCY_CODE_RE.test(code)) {
      setFormErr('Mã nguyên tệ chỉ gồm chữ/số/gạch dưới/gạch ngang, tối đa 10 ký tự.');
      return;
    }
    if (form.mode === 'create' && rows.some((r) => r.currency_code === code)) {
      setFormErr('Nguyên tệ đã tồn tại');
      return;
    }

    // Chuẩn hoá 4 chữ số bằng thao tác chuỗi; `toMoney4` ném lỗi nếu sai
    // định dạng ⇒ báo lỗi ngay, không gửi chuỗi bậy lên server.
    let exchange: string;
    let buy: string;
    let sell: string;
    try {
      exchange = toMoney4(form.exchange);
      buy = toMoney4(form.buy);
      sell = toMoney4(form.sell);
    } catch (err) {
      setFormErr(errText(err));
      return;
    }
    for (const [label, v] of [
      ['Tỷ giá quy đổi', exchange],
      ['Tỷ giá mua', buy],
      ['Tỷ giá bán', sell],
    ] as const) {
      if (ZERO_RE.test(v)) {
        setFormErr(`${label} phải lớn hơn 0.`);
        return;
      }
    }

    setSubmitting(true);
    setFormErr(null);
    try {
      if (form.mode === 'create') {
        // KHÔNG gửi version_id ⇒ server tạo dòng mới ⇒ 201.
        await saveFXRate(code, { exchange_rate: exchange, buy_rate: buy, sell_rate: sell }, undefined);
        setForm(null);
        setMessage({ text: `Đã tạo tỷ giá ${code}.`, type: 'success' });
      } else {
        await saveFXRate(
          code,
          { exchange_rate: exchange, buy_rate: buy, sell_rate: sell, version_id: form.versionId },
          undefined,
        );
        setForm(null);
        setMessage({ text: `Đã cập nhật tỷ giá ${code}.`, type: 'success' });
      }
      await load();
    } catch (err) {
      setFormErr(errText(err));
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (r: CurrencyExchangeRate) => {
    if (!window.confirm(`Xoá tỷ giá "${r.currency_code}"?`)) return;
    setDeletingCode(r.currency_code);
    setMessage(null);
    try {
      await deleteFXRate(r.currency_code, r.version_id, undefined);
      setMessage({ text: `Đã xoá tỷ giá ${r.currency_code}.`, type: 'success' });
      await load();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setDeletingCode(null);
    }
  };

  const handleExport = async () => {
    setExporting(true);
    setMessage(null);
    try {
      const blob = await exportFXRatesCsv();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'ty-gia-nguyen-te.csv';
      a.click();
      URL.revokeObjectURL(url);
      setMessage({ text: 'Đã kết xuất tỷ giá.', type: 'success' });
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setExporting(false);
    }
  };

  const needle = (s: string) => s.trim().toLowerCase();
  /** Khớp cả chuỗi thô ("25400.0000") lẫn chuỗi hiển thị ("25.400,0000"). */
  const matchesRate = (raw: string, q: string) =>
    !q || raw.toLowerCase().includes(q) || fmtMoney(raw).toLowerCase().includes(q);

  const filtered = rows.filter(
    (r) =>
      r.currency_code.toLowerCase().includes(needle(filters.code)) &&
      matchesRate(r.exchange_rate, needle(filters.exchange)) &&
      matchesRate(r.buy_rate, needle(filters.buy)) &&
      matchesRate(r.sell_rate, needle(filters.sell)) &&
      statusLabel(r.status).toLowerCase().includes(needle(filters.status)),
  );

  const filterCell = (field: 'code' | 'exchange' | 'buy' | 'sell' | 'status', label: string) => (
    <th style={{ padding: '0 12px 8px' }}>
      <input
        value={filters[field]}
        onChange={(e) => setFilters((s) => ({ ...s, [field]: e.target.value }))}
        placeholder="Tìm…"
        aria-label={`Tìm theo ${label}`}
        style={{
          width: '100%', padding: '4px 8px', fontSize: 12,
          background: '#0b0e11', color: '#eaecef',
          border: '1px solid #2b3139', borderRadius: 4,
        }}
      />
    </th>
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
          <div style={{ display: 'flex', gap: 8 }}>
            <button
              onClick={openCreate}
              style={{
                padding: '8px 12px', fontSize: 13, borderRadius: 4, cursor: 'pointer',
                background: '#0ecb81', color: '#000000', fontWeight: 600, border: 'none',
              }}
            >
              Tạo mới
            </button>
            <button
              onClick={() => void handleExport()}
              disabled={exporting || loading}
              style={{
                padding: '8px 12px', fontSize: 13, borderRadius: 4,
                cursor: exporting || loading ? 'not-allowed' : 'pointer',
                background: 'transparent', color: '#0ecb81', border: '1px solid #0ecb81',
                opacity: exporting || loading ? 0.6 : 1,
              }}
            >
              {exporting ? 'Đang kết xuất…' : 'Kết xuất'}
            </button>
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
        </div>

        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, textAlign: 'left' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid #2b3139', color: '#848e9c', fontSize: 11 }}>
              <th style={{ padding: 12, width: 120 }}>Thao tác</th>
              <th style={{ padding: 12 }}>Nguyên tệ</th>
              <th style={{ padding: 12 }}>Tỷ giá quy đổi</th>
              <th style={{ padding: 12 }}>Tỷ giá mua</th>
              <th style={{ padding: 12 }}>Tỷ giá bán</th>
              <th style={{ padding: 12 }}>Trạng thái</th>
            </tr>
            <tr style={{ borderBottom: '1px solid #2b3139' }}>
              <th style={{ padding: '0 12px 8px' }} />
              {filterCell('code', 'nguyên tệ')}
              {filterCell('exchange', 'tỷ giá quy đổi')}
              {filterCell('buy', 'tỷ giá mua')}
              {filterCell('sell', 'tỷ giá bán')}
              {filterCell('status', 'trạng thái')}
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={6} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Đang tải dữ liệu từ máy chủ…
                </td>
              </tr>
            )}
            {!loading && rows.length === 0 && (
              <tr>
                <td colSpan={6} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Chưa khai báo tỷ giá nào.
                </td>
              </tr>
            )}
            {!loading && rows.length > 0 && filtered.length === 0 && (
              <tr>
                <td colSpan={6} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Không có dòng nào khớp bộ lọc.
                </td>
              </tr>
            )}
            {!loading &&
              filtered.map((r) => (
                <tr key={r.currency_code} style={{ borderBottom: '1px solid #2b3139' }}>
                  <td style={{ padding: 12 }}>
                    <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
                      <button
                        onClick={() => openEdit(r)}
                        aria-label={`Sửa ${r.currency_code}`}
                        title="Sửa"
                        style={{
                          padding: '4px 6px', borderRadius: 4, cursor: 'pointer',
                          background: '#0ecb81', border: 'none', color: '#000000', lineHeight: 0,
                        }}
                      >
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                          <path d="M12 20h9" />
                          <path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z" />
                        </svg>
                      </button>
                      <button
                        onClick={() => void handleDelete(r)}
                        disabled={deletingCode === r.currency_code}
                        aria-label={`Xoá ${r.currency_code}`}
                        title="Xoá"
                        style={{
                          padding: '4px 6px', borderRadius: 4, cursor: 'pointer',
                          background: 'transparent', border: '1px solid #2b3139',
                          color: '#f6465d', lineHeight: 0,
                          opacity: deletingCode === r.currency_code ? 0.6 : 1,
                        }}
                      >
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                          <path d="M3 6h18" />
                          <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
                          <path d="M10 11v6" />
                          <path d="M14 11v6" />
                        </svg>
                      </button>
                    </div>
                  </td>
                  <td style={{ padding: 12, fontFamily: 'monospace', fontWeight: 700, color: '#fcd535' }}>
                    {r.currency_code}
                  </td>
                  <td style={{ padding: 12, ...TABULAR }}>{fmtMoney(r.exchange_rate)}</td>
                  <td style={{ padding: 12, ...TABULAR }}>{fmtMoney(r.buy_rate)}</td>
                  <td style={{ padding: 12, ...TABULAR }}>{fmtMoney(r.sell_rate)}</td>
                  <td style={{ padding: 12 }}>
                    <span className={`bo-pill ${pillClass(r.status)}`}>{statusLabel(r.status)}</span>
                  </td>
                </tr>
              ))}
          </tbody>
        </table>

        {!loading && rows.length > 0 && (
          <div style={{ marginTop: 12, textAlign: 'right', fontSize: 12, color: '#848e9c' }}>
            Tổng: {filtered.length} tỷ giá
          </div>
        )}
      </div>

      {form && (
        <div
          style={{
            position: 'fixed', inset: 0, zIndex: 50,
            display: 'flex', alignItems: 'center', justifyContent: 'center',
            backgroundColor: 'rgba(0,0,0,0.7)', padding: 16, overflowY: 'auto',
          }}
        >
          <div
            style={{
              width: '100%', maxWidth: 512, borderRadius: 'var(--radius-xl, 12px)',
              border: '1px solid var(--hairline-on-dark, #2b3139)',
              background: 'var(--surface-card-dark, #1e2329)', padding: 24,
            }}
          >
            <div
              style={{
                display: 'flex', alignItems: 'center', gap: 12,
                background: '#0ecb81', color: '#000000', marginBottom: 16,
                borderRadius: 'var(--radius-lg, 8px)', padding: '12px 16px',
              }}
            >
              <h3 style={{ fontSize: 18, fontWeight: 700, margin: 0, color: '#000000' }}>
                {form.mode === 'create' ? 'Tạo tỷ giá nguyên tệ' : 'Sửa tỷ giá nguyên tệ'}
              </h3>
            </div>

            <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
              <div>
                <label htmlFor="fx-code" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Nguyên tệ <span style={{ color: '#f6465d' }}>*</span>
                </label>
                <input
                  id="fx-code"
                  value={form.code}
                  onChange={(e) => setForm({ ...form, code: e.target.value })}
                  disabled={form.mode === 'edit'}
                  autoFocus={form.mode === 'create'}
                  required
                  placeholder="VD: USD"
                  style={{
                    ...modalInputStyle,
                    ...(form.mode === 'edit'
                      ? { background: '#181a20', color: '#848e9c', cursor: 'not-allowed' }
                      : {}),
                  }}
                />
              </div>

              <div>
                <label htmlFor="fx-exchange" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Tỷ giá quy đổi <span style={{ color: '#f6465d' }}>*</span>
                </label>
                <input
                  id="fx-exchange"
                  value={form.exchange}
                  onChange={(e) => setForm({ ...form, exchange: e.target.value })}
                  autoFocus={form.mode === 'edit'}
                  required
                  placeholder="25400.0000"
                  style={{ ...modalInputStyle, ...TABULAR }}
                />
              </div>

              <div>
                <label htmlFor="fx-buy" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Tỷ giá mua <span style={{ color: '#f6465d' }}>*</span>
                </label>
                <input
                  id="fx-buy"
                  value={form.buy}
                  onChange={(e) => setForm({ ...form, buy: e.target.value })}
                  required
                  placeholder="25350.0000"
                  style={{ ...modalInputStyle, ...TABULAR }}
                />
              </div>

              <div>
                <label htmlFor="fx-sell" style={{ display: 'block', fontSize: 12, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>
                  Tỷ giá bán <span style={{ color: '#f6465d' }}>*</span>
                </label>
                <input
                  id="fx-sell"
                  value={form.sell}
                  onChange={(e) => setForm({ ...form, sell: e.target.value })}
                  required
                  placeholder="25450.0000"
                  style={{ ...modalInputStyle, ...TABULAR }}
                />
              </div>

              {formErr && (
                <div
                  role="alert"
                  style={{
                    padding: 12, fontSize: 13, borderRadius: 'var(--radius-lg, 8px)',
                    background: 'rgba(246,70,93,0.12)', color: '#f6465d',
                    border: '1px solid rgba(246,70,93,0.4)',
                  }}
                >
                  {formErr}
                </div>
              )}

              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 12, paddingTop: 8 }}>
                <button
                  type="button"
                  onClick={() => setForm(null)}
                  disabled={submitting}
                  style={{
                    padding: '8px 16px', background: 'var(--surface-elevated-dark, #2b3139)',
                    color: 'var(--text-muted-strong, #929aa5)', fontWeight: 500,
                    borderRadius: 'var(--radius-lg, 8px)', fontSize: 14,
                    opacity: submitting ? 0.6 : 1, cursor: submitting ? 'not-allowed' : 'pointer',
                  }}
                >
                  Đóng
                </button>
                <button
                  type="submit"
                  disabled={submitting}
                  style={{
                    padding: '8px 20px', background: '#0ecb81', color: '#000000',
                    fontWeight: 700, borderRadius: 'var(--radius-lg, 8px)', fontSize: 14,
                    opacity: submitting ? 0.7 : 1, cursor: submitting ? 'wait' : 'pointer',
                  }}
                >
                  {submitting ? 'Đang lưu…' : 'Chấp nhận'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

const modalInputStyle: React.CSSProperties = {
  width: '100%', padding: '10px 12px', fontSize: 14,
  color: 'var(--text-body, #eaecef)', background: '#0b0e11',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-lg, 8px)', fontFamily: 'inherit',
};
