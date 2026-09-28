'use client';

/**
 * 14-06 — Khung màn hình dùng chung cho 4 màn hình vay ký quỹ.
 *
 * VÌ SAO TÁCH RA: 4 màn hình Backoffice vay cùng một bộ khung (nền, tiêu đề,
 * bảng, thanh cảnh báo). Sao chép 4 lần thì mọi sửa đổi phải làm 4 chỗ và 3
 * chỗ sẽ bị bỏ sót — đúng kiểu lỗi đã xảy ra với envelope ở 14-06 (§3).
 *
 * Mọi ô TIỀN đi qua `Money`, mọi ô SỐ đi qua `Num` — hai thành phần đó áp
 * `tabular-nums` (Rule #4) tập trung một chỗ, không phải nhớ mỗi lần thêm cột.
 */

import React from 'react';

import { TABULAR, fmtMoney } from '../../lib/loanApi';

const ACCENT = '#fcd535';
const MUTED = '#848e9c';
const BORDER = '#2b3139';
const PANEL = '#1e2329';
const BG = '#0b0e11';
const TEXT = '#eaecef';

// ── Khung trang ───────────────────────────────────────────────────────────────

export function LoanScreen(props: {
  title: string;
  subtitle: string;
  actions?: React.ReactNode;
  children: React.ReactNode;
  /** Breadcrumb: nhóm cha + trang hiện tại (Phase 09 sweep — mọi trang phải có crumb). */
  crumbParent?: string;
  crumbCurrent?: string;
}) {
  return (
    <div
      style={{
        padding: 24,
        background: BG,
        color: TEXT,
        minHeight: '100vh',
        fontFamily: "'Inter', sans-serif",
      }}
    >
      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          marginBottom: 20,
          gap: 16,
        }}
      >
        <div>
          <div className="bo-crumb">
            <span>{props.crumbParent ?? 'Vay ký quỹ'}</span>
            <span>/</span>
            <span className="bo-sub-sm">{props.crumbCurrent ?? props.title}</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: TEXT, margin: 0 }}>{props.title}</h1>
          <p style={{ fontSize: 13, color: MUTED, margin: '4px 0 0' }}>{props.subtitle}</p>
        </div>
        {props.actions}
      </div>
      {props.children}
    </div>
  );
}

// ── Thanh thông báo ───────────────────────────────────────────────────────────

/**
 * `Alert` hiện thông điệp theo mức độ.
 *
 * Riêng `warn` tồn tại vì 14-05 phát hiện một loại dữ liệu bất thường có thể
 * đi qua mà không làm hỏng giao dịch nào: hạn mức `DEFAULTED` mà không có bút
 * toán `BAD_DEBT_FLAG` (`BadDebtReport.UnflaggedDefaulted`). Loại đó không được
 * gộp vào lỗi — nó không chặn ai, nhưng phải hiện.
 */
export function Alert(props: { kind: 'error' | 'ok' | 'warn'; children: React.ReactNode }) {
  const style = {
    error: { bg: 'rgba(246,70,93,0.15)', fg: '#f6465d' },
    ok: { bg: 'rgba(14,203,129,0.15)', fg: '#0ecb81' },
    warn: { bg: 'rgba(252,213,53,0.15)', fg: ACCENT },
  }[props.kind];

  return (
    <div
      style={{
        padding: 12,
        borderRadius: 6,
        marginBottom: 16,
        fontSize: 13,
        fontWeight: 500,
        background: style.bg,
        color: style.fg,
        border: `1px solid ${style.fg}`,
      }}
    >
      {props.children}
    </div>
  );
}

// ── Bảng ──────────────────────────────────────────────────────────────────────

export function Table(props: { children: React.ReactNode }) {
  return (
    <div style={{ background: PANEL, borderRadius: 8, border: `1px solid ${BORDER}`, overflow: 'hidden' }}>
      <div style={{ overflowX: 'auto' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'left', fontSize: 13 }}>
          {props.children}
        </table>
      </div>
    </div>
  );
}

export function Th(props: { children: React.ReactNode; align?: 'left' | 'right' | 'center' }) {
  return (
    <th
      style={{
        padding: 12,
        background: '#181a20',
        borderBottom: `1px solid ${BORDER}`,
        color: MUTED,
        fontWeight: 600,
        textTransform: 'uppercase',
        letterSpacing: '0.04em',
        whiteSpace: 'nowrap',
        textAlign: props.align ?? 'left',
      }}
    >
      {props.children}
    </th>
  );
}

export function Td(props: {
  children: React.ReactNode;
  align?: 'left' | 'right' | 'center';
  color?: string;
  weight?: number;
  mono?: boolean;
}) {
  return (
    <td
      style={{
        padding: 12,
        borderBottom: `1px solid ${BORDER}`,
        textAlign: props.align ?? 'left',
        color: props.color,
        fontWeight: props.weight,
        fontFamily: props.mono ? 'ui-monospace, SFMono-Regular, Menlo, monospace' : undefined,
        whiteSpace: 'nowrap',
      }}
    >
      {props.children}
    </td>
  );
}

export function Tr(props: { children: React.ReactNode; highlight?: boolean }) {
  return (
    <tr style={{ background: props.highlight ? 'rgba(246,70,93,0.08)' : undefined }}>{props.children}</tr>
  );
}

export function EmptyRow(props: { span: number; text: string }) {
  return (
    <tr>
      <td colSpan={props.span} style={{ padding: 32, textAlign: 'center', color: MUTED, fontStyle: 'italic' }}>
        {props.text}
      </td>
    </tr>
  );
}

// ── Ô số / ô tiền ────────────────────────────────────────────────────────────

/**
 * `Money` hiển thị một số tiền (chuỗi decimal từ server) đã chèn dấu phân cách
 * nghìn, căn cột bằng `tabular-nums` (Rule #4).
 *
 * NHẬN CHUỖI, KHÔNG NHẬN `number` — xem `fmtMoney` trong `lib/loanApi.ts`.
 * Chuyển sang `number` ở đây là mất chính xác ở mốc 2^53, tức trên 9.000 tỷ.
 */
export function Money(props: { value: string; color?: string; weight?: number }) {
  return (
    <span style={{ ...TABULAR, color: props.color, fontWeight: props.weight }}>{fmtMoney(props.value)}</span>
  );
}

/** `Num` cho các số đếm (số hồ sơ, số ngày quá hạn) — cũng căn cột. */
export function Num(props: { value: number | string; color?: string; weight?: number }) {
  return (
    <span style={{ ...TABULAR, color: props.color, fontWeight: props.weight }}>{props.value}</span>
  );
}

// ── Nút ───────────────────────────────────────────────────────────────────────

export const BTN: Record<'primary' | 'ok' | 'danger' | 'ghost', React.CSSProperties> = {
  primary: { background: ACCENT, color: BG, border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' },
  ok: { background: '#0ecb81', color: '#fff', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' },
  danger: { background: '#f6465d', color: '#fff', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' },
  ghost: { background: BORDER, color: TEXT, border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' },
};

export const INPUT: React.CSSProperties = {
  width: '100%',
  padding: '8px 12px',
  background: BG,
  border: `1px solid ${BORDER}`,
  color: TEXT,
  borderRadius: 4,
  fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace',
};

/** `Card` là ô số liệu lớn ở đầu màn hình rủi ro. */
export function Card(props: { label: string; value: React.ReactNode; color?: string }) {
  return (
    <div style={{ background: PANEL, border: `1px solid ${BORDER}`, borderRadius: 8, padding: 16, minWidth: 180 }}>
      <div style={{ fontSize: 11, color: MUTED, textTransform: 'uppercase', letterSpacing: '0.04em' }}>
        {props.label}
      </div>
      <div style={{ fontSize: 20, fontWeight: 700, color: props.color ?? TEXT, marginTop: 6 }}>{props.value}</div>
    </div>
  );
}

export function CardRow(props: { children: React.ReactNode }) {
  return <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap', marginBottom: 20 }}>{props.children}</div>;
}

export { ACCENT, MUTED, BORDER, PANEL, BG, TEXT };
