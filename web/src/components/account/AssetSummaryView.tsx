'use client';

import React from 'react';
import { AssetSummaryDetail, MarginStatusLevel } from '@/types/report';
import { PieChart, ShieldAlert, ShieldCheck, Percent } from 'lucide-react';

interface AssetSummaryViewProps {
  asset: AssetSummaryDetail;
}

const cardStyle: React.CSSProperties = {
  background: 'var(--surface-card-dark, #1e2329)',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-lg, 8px)', padding: 20,
  color: 'var(--text-on-dark, #ffffff)',
};

function badgeStyle(bg: string, fg: string): React.CSSProperties {
  return {
    display: 'inline-flex', alignItems: 'center', gap: 4,
    padding: '4px 10px', borderRadius: 'var(--radius-sm, 4px)',
    fontSize: 12, fontWeight: 700, background: bg, color: fg,
  };
}

export default function AssetSummaryView({ asset }: AssetSummaryViewProps) {
  const getMarginBadge = (level: MarginStatusLevel) => {
    switch (level) {
      case 'SAFE':
        return (
          <span style={badgeStyle('var(--trading-up-bg, rgba(14,203,129,0.12))', 'var(--trading-up, #0ecb81)')}>
            <ShieldCheck style={{ width: 16, height: 16, marginRight: 4 }} /> An Toàn (SAFE)
          </span>
        );
      case 'WARNING':
        return (
          <span style={badgeStyle('rgba(252,213,53,0.12)', 'var(--primary, #fcd535)')}>
            <ShieldAlert style={{ width: 16, height: 16, marginRight: 4 }} /> Cảnh Báo (WARNING)
          </span>
        );
      case 'CALL_MARGIN':
        return (
          <span className="pulse-status" style={badgeStyle('var(--trading-down-bg, rgba(246,70,93,0.12))', 'var(--trading-down, #f6465d)')}>
            <ShieldAlert style={{ width: 16, height: 16, marginRight: 4 }} /> CALL MARGIN (Bổ sung quỹ)
          </span>
        );
      case 'FORCE_CLOSE':
        return (
          <span style={badgeStyle('var(--trading-down, #f6465d)', '#ffffff')}>
            <ShieldAlert style={{ width: 16, height: 16, marginRight: 4 }} /> FORCE CLOSE (Giải chấp)
          </span>
        );
      default:
        return null;
    }
  };

  // Asset allocation percentages for Donut chart
  const tvkdPct = asset.totalEquityVND > 0 ? (asset.cashTVKDVND / asset.totalEquityVND) * 100 : 0;
  const mxvPct = asset.totalEquityVND > 0 ? (asset.cashMXVVND / asset.totalEquityVND) * 100 : 0;

  const gaugeColor =
    asset.marginRatio > 85
      ? 'var(--trading-down, #f6465d)'
      : asset.marginRatio > 70
      ? 'var(--primary, #fcd535)'
      : 'var(--trading-up, #0ecb81)';

  const metricCard: React.CSSProperties = {
    background: 'var(--surface-card-dark, #1e2329)',
    border: '1px solid var(--hairline-on-dark, #2b3139)',
    borderRadius: 'var(--radius-lg, 8px)', padding: 16,
  };

  const metricLabel: React.CSSProperties = {
    fontSize: 12, color: 'var(--text-muted, #707a8a)',
    display: 'block', fontWeight: 500,
  };

  const metricValue: React.CSSProperties = {
    fontSize: 16, fontWeight: 700, fontFamily: 'var(--font-mono)',
    display: 'block', marginTop: 4,
  };

  const metricHint: React.CSSProperties = {
    fontSize: 11, color: 'var(--text-muted, #707a8a)', display: 'block', marginTop: 4,
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
      {/* Top Banner: NAV & Margin Status */}
      <div style={{
        ...cardStyle, display: 'flex', justifyContent: 'space-between',
        alignItems: 'center', gap: 16, flexWrap: 'wrap',
      }}>
        <div>
          <span style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', display: 'block', textTransform: 'uppercase', fontWeight: 500 }}>
            Giá trị tài sản ròng (NAV - Total Equity)
          </span>
          <div style={{ display: 'flex', alignItems: 'baseline', gap: 8, marginTop: 4 }}>
            <span className="tabular-nums" style={{ fontSize: 24, fontWeight: 700, fontFamily: 'var(--font-mono)', color: 'var(--primary, #fcd535)' }}>
              {asset.totalEquityVND.toLocaleString('vi-VN')}
            </span>
            <span style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', fontWeight: 700 }}>VND</span>
          </div>
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
          <div style={{ textAlign: 'right' }}>
            <span style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', display: 'block' }}>Tỷ lệ ký quỹ (Margin Ratio):</span>
            <span className="tabular-nums" style={{ fontSize: 18, fontWeight: 700, fontFamily: 'var(--font-mono)', color: 'var(--text-on-dark, #ffffff)' }}>
              {asset.marginRatio.toFixed(1)}%
            </span>
          </div>
          <div>{getMarginBadge(asset.statusLevel)}</div>
        </div>
      </div>

      {/* Margin Gauge Bar */}
      <div style={{ ...cardStyle, display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', fontSize: 12, fontWeight: 700 }}>
          <span style={{ color: 'var(--text-body, #eaecef)', textTransform: 'uppercase', letterSpacing: '0.5px', display: 'flex', alignItems: 'center' }}>
            <Percent style={{ width: 16, height: 16, marginRight: 4, color: 'var(--primary, #fcd535)' }} /> Mức Sử Dụng Ký Quỹ (HDSD 3.5.1)
          </span>
          <span className="tabular-nums" style={{ color: 'var(--text-muted, #707a8a)', fontFamily: 'var(--font-mono)' }}>
            Ký quỹ sử dụng: <strong style={{ color: 'var(--text-on-dark, #ffffff)' }}>{asset.initialMarginVND.toLocaleString('vi-VN')} VND</strong> / Usable: <strong style={{ color: 'var(--trading-up, #0ecb81)' }}>{asset.usableMarginVND.toLocaleString('vi-VN')} VND</strong>
          </span>
        </div>

        {/* Multi-segment Progress Bar */}
        <div style={{
          width: '100%', height: 12, background: 'var(--canvas-dark, #0b0e11)',
          borderRadius: 'var(--radius-pill, 9999px)', overflow: 'hidden',
          display: 'flex', border: '1px solid var(--hairline-on-dark, #2b3139)', position: 'relative',
        }}>
          <div style={{ width: `${Math.min(100, asset.marginRatio)}%`, height: '100%', background: gaugeColor }} />
        </div>

        {/* Legend */}
        <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 11, color: 'var(--text-muted, #707a8a)', paddingTop: 4 }}>
          <span style={{ color: 'var(--trading-up, #0ecb81)' }}>0% - 70% (An Toàn)</span>
          <span style={{ color: 'var(--primary, #fcd535)' }}>70% - 85% (Cảnh Báo)</span>
          <span style={{ color: 'var(--trading-down, #f6465d)' }}>85% - 100% (Call Margin)</span>
          <span style={{ color: 'var(--trading-down, #f6465d)', fontWeight: 700 }}>&gt;100% (Force Close)</span>
        </div>
      </div>

      {/* Grid: Breakdown Cards & Asset Donut Chart */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))', gap: 24 }}>
        {/* Left Column: Financial Metric Breakdown */}
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, gridColumn: 'span 2' }}>
          <div style={metricCard}>
            <span style={metricLabel}>Tiền mặt TVKD (Cash TVKD)</span>
            <span className="tabular-nums" style={{ ...metricValue, color: 'var(--text-on-dark, #ffffff)' }}>
              {asset.cashTVKDVND.toLocaleString('vi-VN')} VND
            </span>
            <span style={metricHint}>Sẵn sàng để rút hoặc nộp MXV</span>
          </div>

          <div style={metricCard}>
            <span style={metricLabel}>Tiền ký quỹ MXV (Cash MXV)</span>
            <span className="tabular-nums" style={{ ...metricValue, color: 'var(--trading-up, #0ecb81)' }}>
              {asset.cashMXVVND.toLocaleString('vi-VN')} VND
            </span>
            <span style={metricHint}>Đang quản lý tại Sở MXV</span>
          </div>

          <div style={metricCard}>
            <span style={metricLabel}>Lãi / Lỗ vị thế mở (Open PnL)</span>
            <span
              className="tabular-nums"
              style={{
                ...metricValue,
                color: asset.openPnLVND >= 0 ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)',
              }}
            >
              {asset.openPnLVND >= 0 ? '+' : ''}
              {asset.openPnLVND.toLocaleString('vi-VN')} VND
            </span>
            <span className="tabular-nums" style={{ ...metricHint, fontFamily: 'var(--font-mono)' }}>
              ({asset.openPnLUSD >= 0 ? '+' : ''}${asset.openPnLUSD.toLocaleString('vi-VN')} USD)
            </span>
          </div>

          <div style={metricCard}>
            <span style={metricLabel}>Ký quỹ ban đầu yêu cầu (IM)</span>
            <span className="tabular-nums" style={{ ...metricValue, color: 'var(--primary, #fcd535)' }}>
              {asset.initialMarginVND.toLocaleString('vi-VN')} VND
            </span>
            <span style={metricHint}>Duy trì các vị thế mở hiện tại</span>
          </div>
        </div>

        {/* Right Column: Donut Allocation Chart */}
        <div style={{ ...metricCard, display: 'flex', flexDirection: 'column', justifyContent: 'space-between' }}>
          <div style={{
            display: 'flex', alignItems: 'center', gap: 8,
            borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
            paddingBottom: 8, marginBottom: 12,
          }}>
            <PieChart style={{ width: 16, height: 16, color: 'var(--primary, #fcd535)' }} />
            <span style={{ fontSize: 12, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase' }}>Phân Bổ Tài Sản</span>
          </div>

          {/* Simple SVG Donut representation */}
          <div style={{ position: 'relative', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: '16px 0' }}>
            <svg style={{ width: 128, height: 128, transform: 'rotate(-90deg)' }} viewBox="0 0 36 36">
              <path
                strokeWidth="3.8"
                stroke="var(--surface-elevated-dark, #2b3139)"
                fill="none"
                d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
              />
              <path
                strokeDasharray={`${mxvPct}, 100`}
                strokeWidth="3.8"
                stroke="var(--trading-up, #0ecb81)"
                fill="none"
                d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
              />
            </svg>
            <div style={{ position: 'absolute', textAlign: 'center' }}>
              <span style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', display: 'block' }}>Ký quỹ</span>
              <span style={{ fontSize: 14, fontWeight: 700, color: 'var(--trading-up, #0ecb81)' }}>{mxvPct.toFixed(0)}%</span>
            </div>
          </div>

          <div style={{ display: 'flex', flexDirection: 'column', gap: 4, fontSize: 11, paddingTop: 8, borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span style={{ display: 'flex', alignItems: 'center', color: 'var(--text-muted, #707a8a)' }}>
                <span style={{ width: 8, height: 8, borderRadius: '50%', background: '#ffffff', marginRight: 6 }} /> Tiền mặt TVKD:
              </span>
              <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', color: 'var(--text-on-dark, #ffffff)', fontWeight: 700 }}>{tvkdPct.toFixed(1)}%</span>
            </div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span style={{ display: 'flex', alignItems: 'center', color: 'var(--text-muted, #707a8a)' }}>
                <span style={{ width: 8, height: 8, borderRadius: '50%', background: 'var(--trading-up, #0ecb81)', marginRight: 6 }} /> Ký quỹ MXV:
              </span>
              <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', color: 'var(--trading-up, #0ecb81)', fontWeight: 700 }}>{mxvPct.toFixed(1)}%</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
