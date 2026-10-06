'use client';

import React from 'react';

/**
 * 07-18 (UAT-003) — trạng thái tải của một báo cáo đọc.
 *
 * Tách `idle` khỏi `loading`: lần đầu chưa gọi API khác với đang gọi dễ xoá nháy.
 */
export type ReportState<T> =
  | { status: 'idle' | 'loading'; items: T[]; total: number; error?: string }
  | { status: 'ready'; items: T[]; total: number; error?: string }
  | { status: 'error'; items: T[]; total: number; error: string };

interface ReportSectionProps<T> {
  state: ReportState<T>;
  onReload: () => void;
  loadingLabel: string;
  emptyLabel: string;
  errorLabel: string;
  children: React.ReactNode;
}

/**
 * Bọc một báo cáo với 4 trạng thái hiển thị: đang tải / lỗi / rỗng / có dữ liệu.
 *
 * Vì sao phải phân biệt "rỗng" với "lỗi": trước đây `MOCK_*` luôn có số nên mọi
 * lỗi tải đều bị che bởi dữ liệu giả và không ai thấy. Nay lỗi tải phải hiện ra.
 */
export default function ReportSection<T>({
  state,
  onReload,
  loadingLabel,
  emptyLabel,
  errorLabel,
  children,
}: ReportSectionProps<T>) {
  const panelStyle: React.CSSProperties = {
    padding: 24,
    textAlign: 'center',
    color: 'var(--text-muted, #707a8a)',
    fontSize: 13,
  };

  if (state.status === 'error') {
    return (
      <div style={{ ...panelStyle, color: 'var(--trading-down, #ef4444)' }} role="alert">
        <div>
          {errorLabel} {state.error}
        </div>
        <button type="button" onClick={onReload} style={retryStyle}>
          Thử lại
        </button>
      </div>
    );
  }

  if (state.status === 'loading' || state.status === 'idle') {
    return <div style={panelStyle}>{loadingLabel}</div>;
  }

  if (state.items.length === 0) {
    return (
      <div style={panelStyle}>
        <div>{emptyLabel}</div>
        <div style={{ fontSize: 11, marginTop: 4 }}>
          Tổng: {state.total} bản ghi.
        </div>
      </div>
    );
  }

  return (
    <div>
      {children}
      <div style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)', padding: '6px 2px' }}>
        Tổng: {state.total} bản ghi.
        <button type="button" onClick={onReload} style={{ ...retryStyle, marginLeft: 8, display: 'inline-block' }}>
          Tải lại
        </button>
      </div>
    </div>
  );
}

const retryStyle: React.CSSProperties = {
  marginTop: 8,
  padding: '4px 12px',
  fontSize: 12,
  background: 'transparent',
  color: 'var(--primary, #fcd535)',
  border: '1px solid var(--primary, #fcd535)',
  borderRadius: 'var(--radius-sm, 4px)',
  cursor: 'pointer',
};