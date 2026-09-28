'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { AUTO_CLOSE_KEY, isAutoCloseEnabled } from '../_mxvStore';

const SYNC_KEY = 'sact_mxv_auto_sync';
const REMIND_KEY = 'sact_mxv_overdue_remind';

function readFlag(key: string, fallback: boolean): boolean {
  try {
    const v = localStorage.getItem(key);
    return v === null ? fallback : v === '1';
  } catch {
    return fallback;
  }
}

function writeFlag(key: string, on: boolean) {
  try {
    localStorage.setItem(key, on ? '1' : '0');
  } catch {
    /* storage không khả dụng — giữ memory */
  }
}

interface RuleDef {
  key: string;
  title: string;
  desc: string;
  defaultOn: boolean;
}

const RULES: RuleDef[] = [
  {
    key: AUTO_CLOSE_KEY,
    title: 'Tự động đóng GD gốc sau duyệt',
    desc: 'Duyệt DC02/DC03 → DC01 PENDING cùng tiểu khoản tự đóng (ghi rõ lý do audit). TẮT thì chỉ duyệt, không đóng gì thêm.',
    defaultOn: true,
  },
  {
    key: SYNC_KEY,
    title: 'Đồng bộ trạng thái MXV (30s)',
    desc: 'Tự động làm mới danh sách chờ gửi. Hiện màn Gửi MXV có toggle riêng; đây là cấu hình chung.',
    defaultOn: false,
  },
  {
    key: REMIND_KEY,
    title: 'Nhắc GD chờ duyệt quá 24h',
    desc: 'Đánh dấu nổi bật các GD DC01/DC02/DC03 PENDING quá 24 giờ. Khung hiển thị ở bản sau.',
    defaultOn: false,
  },
];

interface LogEntry {
  at: string;
  text: string;
}

function stamp(): string {
  const d = new Date();
  return `${d.getHours().toString().padStart(2, '0')}:${d.getMinutes().toString().padStart(2, '0')}:${d.getSeconds().toString().padStart(2, '0')}`;
}

export default function AutoProcessPage() {
  const [flags, setFlags] = useState<Record<string, boolean>>(() => ({
    [AUTO_CLOSE_KEY]: readFlag(AUTO_CLOSE_KEY, true),
    [SYNC_KEY]: readFlag(SYNC_KEY, false),
    [REMIND_KEY]: readFlag(REMIND_KEY, false),
  }));
  const [log, setLog] = useState<LogEntry[]>([]);

  const toggle = (key: string, title: string) => {
    const next = !flags[key];
    writeFlag(key, next);
    setFlags((prev) => ({ ...prev, [key]: next }));
    setLog((prev) => [
      { at: stamp(), text: `${next ? 'BẬT' : 'TẮT'} quy tắc “${title}”` },
      ...prev,
    ].slice(0, 50));
  };

  // Đồng bộ hiển thị với store khi mount (tránh lệch nếu flag đổi ở tab khác).
  React.useEffect(() => {
    setFlags((prev) => ({ ...prev, [AUTO_CLOSE_KEY]: isAutoCloseEnabled() }));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return (
    <div className="bo-page">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/customers">Quản lý Khách hàng</Link>
            <span>/</span>
            <span className="cur">Tự động đóng xử lý</span>
          </div>
          <h1 className="bo-h1">Tự Động Đóng Xử Lý MXV (HDSD 2.3.6)</h1>
          <p className="bo-sub-sm">Cấu hình các quy tắc tự động trong vòng đời mở TKGD. Thay đổi có hiệu lực ngay, lưu trên trình duyệt.</p>
        </div>
      </div>

      <div className="bo-card bo-stack-sm">
        {RULES.map((r) => {
          const on = !!flags[r.key];
          return (
            <div key={r.key} className="bo-well bo-between">
              <div>
                <div style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontSize: 14 }}>{r.title}</div>
                <div className="bo-sub-sm">{r.desc}</div>
              </div>
              <button
                type="button"
                role="switch"
                aria-checked={on}
                aria-label={r.title}
                onClick={() => toggle(r.key, r.title)}
                style={{
                  width: 48, height: 24, borderRadius: 'var(--radius-pill, 9999px)',
                  padding: 4, border: 'none', cursor: 'pointer',
                  display: 'flex', alignItems: 'center',
                  justifyContent: on ? 'flex-end' : 'flex-start',
                  background: on ? 'var(--trading-up, #0ecb81)' : 'var(--surface-elevated-dark, #2b3139)',
                }}
              >
                <div style={{ width: 16, height: 16, borderRadius: '50%', background: '#ffffff' }} />
              </button>
            </div>
          );
        })}
      </div>

      <div className="bo-card bo-stack-sm">
        <h3 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-body, #eaecef)', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 8 }}>
          Nhật Ký Hoạt Động Tự Động (phiên này)
        </h3>
        {log.length === 0 ? (
          <div className="bo-empty">Chưa có hoạt động tự động nào trong phiên. Bật/tắt quy tắc để ghi nhận.</div>
        ) : (
          <div className="bo-stack-xs" style={{ fontSize: 12 }}>
            {log.map((e, i) => (
              <div key={i} className="bo-row" style={{ gap: 12 }}>
                <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', color: 'var(--text-muted, #707a8a)' }}>{e.at}</span>
                <span style={{ color: 'var(--text-body, #eaecef)' }}>{e.text}</span>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
