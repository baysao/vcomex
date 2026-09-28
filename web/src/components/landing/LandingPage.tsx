'use client';

import React from 'react';
import Link from 'next/link';
import { useTradingState } from '@/hooks/useTradingState';
import { ArrowRight, Zap, ShieldCheck, LayoutDashboard } from 'lucide-react';

/**
 * Public landing page (07-02-FIX UAT-001) — shown at `/` when logged out.
 * Binance-style structure, SACT brand, FDS v2.0 tokens, internal links only.
 */
export default function LandingPage() {
  const { contracts } = useTradingState();
  const topMovers = contracts.slice(0, 5);

  return (
    <div style={{
      minHeight: '100vh', background: 'var(--canvas-dark, #0b0e11)',
      color: 'var(--text-body, #eaecef)', display: 'flex', flexDirection: 'column',
      fontFamily: 'var(--font-text)',
    }}>
      {/* Top nav */}
      <header style={{
        display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        padding: '16px 32px', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 32 }}>
          <span style={{ fontSize: 22, fontWeight: 800, color: 'var(--primary, #fcd535)', letterSpacing: '-0.5px' }}>
            SACT
          </span>
          <nav style={{ display: 'flex', gap: 24, fontSize: 14 }}>
            <Link href="/trading/depth" style={{ color: 'var(--text-muted-strong, #929aa5)', textDecoration: 'none' }}>Thị trường</Link>
            <Link href="/login" style={{ color: 'var(--text-muted-strong, #929aa5)', textDecoration: 'none' }}>Giao dịch</Link>
            <Link href="/support" style={{ color: 'var(--text-muted-strong, #929aa5)', textDecoration: 'none' }}>Hỗ trợ</Link>
          </nav>
        </div>
        <div style={{ display: 'flex', gap: 12 }}>
          <Link
            href="/login"
            style={{
              padding: '8px 20px', borderRadius: 'var(--radius-md, 6px)',
              fontSize: 14, fontWeight: 600, color: 'var(--text-on-dark, #ffffff)',
              background: 'var(--surface-elevated-dark, #2b3139)', textDecoration: 'none',
            }}
          >
            Đăng nhập
          </Link>
          <Link
            href="/open-account"
            style={{
              padding: '8px 20px', borderRadius: 'var(--radius-md, 6px)',
              fontSize: 14, fontWeight: 600, color: 'var(--on-primary, #181a20)',
              background: 'var(--primary, #fcd535)', textDecoration: 'none',
            }}
          >
            Mở tài khoản
          </Link>
        </div>
      </header>

      {/* Hero */}
      <section style={{
        padding: '80px 32px 56px', textAlign: 'center',
        display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 16,
      }}>
        <div style={{
          fontSize: 12, fontWeight: 700, letterSpacing: 2, color: 'var(--primary, #fcd535)',
          textTransform: 'uppercase',
        }}>
          Sàn giao dịch hàng hóa phái sinh
        </div>
        <h1 style={{
          fontSize: 48, fontWeight: 800, lineHeight: 1.15, margin: 0,
          color: 'var(--text-on-dark, #ffffff)', letterSpacing: '-1px', maxWidth: 720,
        }}>
          Giao dịch hàng hóa phái sinh <span style={{ color: 'var(--primary, #fcd535)' }}>tốc độ cao</span>
        </h1>
        <p style={{ fontSize: 16, color: 'var(--text-muted, #707a8a)', maxWidth: 560, margin: 0 }}>
          Khớp lệnh P99 dưới 5ms, kiểm soát rủi ro thời gian thực, an toàn vốn tuyệt đối —
          không dùng số thực dấu phẩy chấm động cho tiền.
        </p>
        <div style={{ display: 'flex', gap: 12, marginTop: 8 }}>
          <Link
            href="/open-account"
            style={{
              display: 'inline-flex', alignItems: 'center', gap: 8,
              padding: '12px 32px', borderRadius: 'var(--radius-md, 6px)',
              fontSize: 15, fontWeight: 700, color: 'var(--on-primary, #181a20)',
              background: 'var(--primary, #fcd535)', textDecoration: 'none',
            }}
          >
            Bắt đầu giao dịch <ArrowRight style={{ width: 18, height: 18 }} />
          </Link>
          <Link
            href="/login"
            style={{
              padding: '12px 32px', borderRadius: 'var(--radius-md, 6px)',
              fontSize: 15, fontWeight: 600, color: 'var(--text-on-dark, #ffffff)',
              background: 'var(--surface-elevated-dark, #2b3139)', textDecoration: 'none',
            }}
          >
            Đăng nhập
          </Link>
        </div>
      </section>

      {/* Price strip */}
      <section style={{ padding: '0 32px 40px', maxWidth: 1100, width: '100%', margin: '0 auto' }}>
        <div style={{
          display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))',
          gap: 1, backgroundColor: 'var(--hairline-on-dark, #2b3139)',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
          borderRadius: 'var(--radius-lg, 8px)', overflow: 'hidden',
        }}>
          {topMovers.map((c) => {
            const up = c.changePercent >= 0;
            return (
              <div key={c.symbol} style={{ background: 'var(--surface-card-dark, #1e2329)', padding: '16px 20px' }}>
                <div style={{ fontSize: 13, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{c.symbol}</div>
                <div className="tabular-nums" style={{
                  fontSize: 20, fontWeight: 700, fontFamily: 'var(--font-mono)',
                  color: up ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)',
                }}>
                  {c.lastPrice.toFixed(2)}
                </div>
                <div className="tabular-nums" style={{
                  fontSize: 12, fontFamily: 'var(--font-mono)',
                  color: up ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)',
                }}>
                  {up ? '+' : ''}{c.changePercent.toFixed(2)}%
                </div>
              </div>
            );
          })}
        </div>
      </section>

      {/* Features */}
      <section style={{
        display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(240px, 1fr))',
        gap: 16, padding: '0 32px 56px', maxWidth: 1100, width: '100%', margin: '0 auto',
      }}>
        {[
          { icon: <Zap style={{ width: 22, height: 22 }} />, title: 'Khớp lệnh siêu tốc', desc: 'Engine khớp lệnh độ trễ P99 dưới 5ms, gateway FIX 4.4 chuẩn MXV.' },
          { icon: <ShieldCheck style={{ width: 22, height: 22 }} />, title: 'Rủi ro realtime', desc: 'Giám sát ký quỹ duy trì AF theo từng tick, cảnh báo Call Margin đa kênh.' },
          { icon: <LayoutDashboard style={{ width: 22, height: 22 }} />, title: 'Backoffice Maker-Checker', desc: 'Phân quyền 3 tầng, duyệt giao dịch tiền và đối chiếu EOD tự động.' },
        ].map((f) => (
          <div key={f.title} style={{
            background: 'var(--surface-card-dark, #1e2329)',
            border: '1px solid var(--hairline-on-dark, #2b3139)',
            borderRadius: 'var(--radius-lg, 8px)', padding: 24,
            display: 'flex', flexDirection: 'column', gap: 8,
          }}>
            <div style={{ color: 'var(--primary, #fcd535)' }}>{f.icon}</div>
            <div style={{ fontSize: 16, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{f.title}</div>
            <div style={{ fontSize: 13, color: 'var(--text-muted, #707a8a)', lineHeight: 1.6 }}>{f.desc}</div>
          </div>
        ))}
      </section>

      {/* Footer */}
      <footer style={{
        borderTop: '1px solid var(--hairline-on-dark, #2b3139)',
        padding: '24px 32px', fontSize: 12, color: 'var(--text-muted, #707a8a)',
        textAlign: 'center', marginTop: 'auto',
      }}>
        Giao dịch phái sinh hàng hóa tiềm ẩn rủi ro thua lỗ. Quý khách cần tìm hiểu kỹ trước khi giao dịch.
      </footer>
    </div>
  );
}
