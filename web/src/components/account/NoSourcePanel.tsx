'use client';

import React from 'react';
import { AlertTriangle } from 'lucide-react';

interface NoSourcePanelProps {
  title: string;
  detail: string;
}

/**
 * 07-18 (UAT-003) — bảng chưa có nguồn dữ liệu thật.
 *
 * Vì sao cần thay vì giữ `MOCK_*`: hiển thị số tài chính bịa cho khách hàng là dạng
 * lỗi nặng nhất trong nhóm này — người dùng tin là thật. Trước đây `MOCK_ASSET_SUMMARY`
 * và `MOCK_REALIZED_PNL` hiện nguyên suốt; nay thay bằng hộp nói rõ chưa có nguồn.
 *
 * Đây KHÔNG phải nơi giấu lỗi: mỗi bảng đều ghi ở comment vì sao chưa có nguồn và
 * thuộc plan nào sẽ lấp.
 */
export default function NoSourcePanel({ title, detail }: NoSourcePanelProps) {
  return (
    <div
      role="status"
      style={{
        padding: 24,
        textAlign: 'center',
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-lg, 8px)',
      }}
    >
      <AlertTriangle style={{ width: 28, height: 28, color: 'var(--primary, #fcd535)' }} />
      <h3 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', margin: '8px 0 4px' }}>
        {title}
      </h3>
      <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', maxWidth: 560, margin: '0 auto' }}>{detail}</p>
    </div>
  );
}