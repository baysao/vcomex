'use client';

import React, { useState } from 'react';
import { Bell, Mail, Smartphone, ShieldCheck } from 'lucide-react';

export default function ServiceSubscription() {
  const [smsActive, setSmsActive] = useState<boolean>(true);
  const [emailStatementActive, setEmailStatementActive] = useState<boolean>(true);
  const [callMarginSmsActive, setCallMarginSmsActive] = useState<boolean>(true);

  const toggleStyle = (active: boolean): React.CSSProperties => ({
    width: 48, height: 24, borderRadius: 'var(--radius-pill, 9999px)',
    padding: 4, border: 'none', cursor: 'pointer',
    display: 'flex', alignItems: 'center',
    justifyContent: active ? 'flex-end' : 'flex-start',
    background: active ? 'var(--trading-up, #0ecb81)' : 'var(--surface-elevated-dark, #2b3139)',
  });

  const knobStyle: React.CSSProperties = {
    width: 16, height: 16, borderRadius: '50%', background: '#ffffff',
  };

  const rowStyle: React.CSSProperties = {
    padding: 16, background: 'var(--canvas-dark, #0b0e11)',
    border: '1px solid var(--hairline-on-dark, #2b3139)',
    borderRadius: 'var(--radius-md, 6px)',
    display: 'flex', alignItems: 'center', justifyContent: 'space-between',
  };

  return (
    <div style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-lg, 8px)', padding: 20,
      color: 'var(--text-on-dark, #ffffff)',
      display: 'flex', flexDirection: 'column', gap: 20,
    }}>
      <div style={{
        display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <Bell style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
          <h2 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
            Đăng Ký Dịch Vụ Giá Trị Gia Tăng (HDSD 3.7.2)
          </h2>
        </div>
      </div>

      <div style={{ display: 'flex', flexDirection: 'column', gap: 12, fontSize: 12 }}>
        {/* SMS Notification Service */}
        <div style={rowStyle}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <Smartphone style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
            <div>
              <div style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontSize: 14 }}>Thông Báo Biến Động Số Dư &amp; Khớp Lệnh Qua SMS</div>
              <div style={{ color: 'var(--text-muted, #707a8a)', fontSize: 11 }}>
                Tự động gửi tin nhắn SMS ngay khi khớp lệnh hoặc có biến động tiền nộp/rút. (Phí 11.000 VNĐ/tháng)
              </div>
            </div>
          </div>

          <button
            type="button"
            onClick={() => setSmsActive(!smsActive)}
            role="switch"
            aria-checked={smsActive}
            aria-label="Thông báo SMS biến động số dư"
            style={toggleStyle(smsActive)}
          >
            <div style={knobStyle} />
          </button>
        </div>

        {/* Email Daily Statement */}
        <div style={rowStyle}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <Mail style={{ width: 20, height: 20, color: 'var(--trading-up, #0ecb81)' }} />
            <div>
              <div style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontSize: 14 }}>Gửi Sao Kê Tài Sản &amp; Giao Dịch Hàng Ngày Qua Email</div>
              <div style={{ color: 'var(--text-muted, #707a8a)', fontSize: 11 }}>
                Nhận file sao kê chi tiết tài sản, danh mục vị thế mở và bảng lãi/lỗ cuối mỗi ngày giao dịch. (Miễn phí)
              </div>
            </div>
          </div>

          <button
            type="button"
            onClick={() => setEmailStatementActive(!emailStatementActive)}
            role="switch"
            aria-checked={emailStatementActive}
            aria-label="Sao kê email hàng ngày"
            style={toggleStyle(emailStatementActive)}
          >
            <div style={knobStyle} />
          </button>
        </div>

        {/* Call Margin Urgent SMS */}
        <div style={rowStyle}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <ShieldCheck style={{ width: 20, height: 20, color: 'var(--trading-down, #f6465d)' }} />
            <div>
              <div style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontSize: 14 }}>Cảnh Báo Vi Phạm Tỷ Lệ Ký Quỹ Urgently (Call Margin / Force Close)</div>
              <div style={{ color: 'var(--text-muted, #707a8a)', fontSize: 11 }}>
                Gửi SMS cảnh báo khẩn cấp khi tỷ lệ ký quỹ tài khoản chạm ngưỡng Cảnh báo Vi phạm. (Miễn phí)
              </div>
            </div>
          </div>

          <button
            type="button"
            onClick={() => setCallMarginSmsActive(!callMarginSmsActive)}
            role="switch"
            aria-checked={callMarginSmsActive}
            aria-label="Cảnh báo call margin SMS"
            style={toggleStyle(callMarginSmsActive)}
          >
            <div style={knobStyle} />
          </button>
        </div>
      </div>
    </div>
  );
}
