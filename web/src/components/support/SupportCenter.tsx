'use client';

import React, { useState } from 'react';
import { Headphones, MapPin, Phone, MessageSquare, QrCode } from 'lucide-react';

interface MXVContractSpec {
  commodity: string;
  contractCode: string;
  exchange: string;
  contractSize: string;
  tickSize: string;
  tickValueUSD: number;
  initialMarginPct: number;
  tradingHours: string;
}

const MXV_SPECS: MXVContractSpec[] = [
  {
    commodity: 'Lúa mì (Wheat)',
    contractCode: 'ZWE',
    exchange: 'CBOT (Mỹ)',
    contractSize: '5,000 giạ (~136 tấn)',
    tickSize: '0.25 cent/giạ',
    tickValueUSD: 12.5,
    initialMarginPct: 10.0,
    tradingHours: '07:00 - 19:45 & 01:00 - 04:00',
  },
  {
    commodity: 'Dầu thô WTI (Crude Oil)',
    contractCode: 'CLE',
    exchange: 'NYMEX (Mỹ)',
    contractSize: '1,000 thùng (~159,000 lít)',
    tickSize: '0.01 USD/thùng',
    tickValueUSD: 10.0,
    initialMarginPct: 12.0,
    tradingHours: '05:00 - 04:00 (Hôm sau)',
  },
  {
    commodity: 'Ngô (Corn)',
    contractCode: 'ZCE',
    exchange: 'CBOT (Mỹ)',
    contractSize: '5,000 giạ (~127 tấn)',
    tickSize: '0.25 cent/giạ',
    tickValueUSD: 12.5,
    initialMarginPct: 10.0,
    tradingHours: '07:00 - 19:45 & 01:00 - 04:00',
  },
  {
    commodity: 'Đậu tương (Soybeans)',
    contractCode: 'ZSE',
    exchange: 'CBOT (Mỹ)',
    contractSize: '5,000 giạ (~136 tấn)',
    tickSize: '0.25 cent/giạ',
    tickValueUSD: 12.5,
    initialMarginPct: 10.0,
    tradingHours: '07:00 - 19:45 & 01:00 - 04:00',
  },
];

const cardStyle: React.CSSProperties = {
  background: 'var(--surface-card-dark, #1e2329)',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-lg, 8px)', padding: 20,
  color: 'var(--text-on-dark, #ffffff)',
  display: 'flex', flexDirection: 'column', gap: 24,
};

const tdStyle: React.CSSProperties = { padding: 10 };

export default function SupportCenter() {
  const [activeSubTab, setActiveSubTab] = useState<'HOTLINE' | 'SPECS' | 'BRANCHES'>('HOTLINE');

  const subTabStyle = (active: boolean): React.CSSProperties => ({
    padding: '8px 16px',
    border: 'none', borderBottom: active
      ? '2px solid var(--primary, #fcd535)'
      : '2px solid transparent',
    background: 'transparent',
    color: active ? 'var(--primary, #fcd535)' : 'var(--text-muted, #707a8a)',
    fontSize: 12, fontWeight: 700, cursor: 'pointer',
  });

  const wellStyle: React.CSSProperties = {
    padding: 16, background: 'var(--canvas-dark, #0b0e11)',
    border: '1px solid var(--hairline-on-dark, #2b3139)',
    borderRadius: 'var(--radius-md, 6px)',
    display: 'flex', flexDirection: 'column', gap: 12,
  };

  return (
    <div style={cardStyle}>
      <div style={{
        display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <Headphones style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
          <h2 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
            Trung Tâm Trợ Giúp &amp; Tư Vấn Khách Hàng (HDSD 3.6)
          </h2>
        </div>
      </div>

      {/* Sub Tabs */}
      <div style={{ display: 'flex', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', gap: 8, fontSize: 12, fontWeight: 700 }}>
        <button type="button" onClick={() => setActiveSubTab('HOTLINE')} style={subTabStyle(activeSubTab === 'HOTLINE')}>
          1. Tổng Đài 24/7 &amp; Môi Giới Phụ Trách
        </button>

        <button type="button" onClick={() => setActiveSubTab('SPECS')} style={subTabStyle(activeSubTab === 'SPECS')}>
          2. Sổ Tay Thông Số Hợp Đồng MXV
        </button>

        <button type="button" onClick={() => setActiveSubTab('BRANCHES')} style={subTabStyle(activeSubTab === 'BRANCHES')}>
          3. Mạng Lưới Chi Nhánh SACT
        </button>
      </div>

      {/* Tab 1: Hotline & Careby Broker */}
      {activeSubTab === 'HOTLINE' && (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))', gap: 24, fontSize: 12 }}>
          {/* Support Hotline */}
          <div style={wellStyle}>
            <div style={{ fontWeight: 700, color: 'var(--primary, #fcd535)', display: 'flex', alignItems: 'center', fontSize: 14 }}>
              <Phone style={{ width: 16, height: 16, marginRight: 8 }} /> Tổng Đài Hỗ Trợ Kỹ Thuật 24/7
            </div>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8, color: 'var(--text-body, #eaecef)' }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: 10, background: 'var(--surface-elevated-dark, #2b3139)', borderRadius: 'var(--radius-sm, 4px)' }}>
                <span>Hotline Đặt Lệnh Qua Điện Thoại:</span>
                <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--trading-up, #0ecb81)', fontSize: 14 }}>1900 6868 (Ext 1)</span>
              </div>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: 10, background: 'var(--surface-elevated-dark, #2b3139)', borderRadius: 'var(--radius-sm, 4px)' }}>
                <span>Hỗ Trợ Nộp / Rút Tiền &amp; Kế Toán:</span>
                <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontSize: 14 }}>1900 6868 (Ext 2)</span>
              </div>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: 10, background: 'var(--surface-elevated-dark, #2b3139)', borderRadius: 'var(--radius-sm, 4px)' }}>
                <span>Email Hỗ Trợ Khách Hàng:</span>
                <span style={{ fontFamily: 'var(--font-mono)', color: 'var(--primary, #fcd535)' }}>support@fcom.vn</span>
              </div>
            </div>
          </div>

          {/* Broker Careby Information */}
          <div style={wellStyle}>
            <div style={{ fontWeight: 700, color: 'var(--trading-up, #0ecb81)', display: 'flex', alignItems: 'center', fontSize: 14 }}>
              <MessageSquare style={{ width: 16, height: 16, marginRight: 8 }} /> Chuyên Viên Tư Vấn Phụ Trách (Careby)
            </div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 16, padding: 12, background: 'var(--surface-elevated-dark, #2b3139)', borderRadius: 'var(--radius-sm, 4px)' }}>
              <div style={{
                width: 48, height: 48, borderRadius: '50%',
                background: 'var(--primary, #fcd535)', color: 'var(--on-primary, #181a20)',
                fontWeight: 700, display: 'flex', alignItems: 'center', justifyContent: 'center', fontSize: 18,
              }}>
                NV
              </div>
              <div>
                <div style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontSize: 14 }}>NGUYỄN VĂN HẢI</div>
                <div style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)' }}>Mã TVKD: SACT-8899 | Trưởng Phòng Tư Vấn</div>
                <div className="tabular-nums" style={{ fontSize: 12, color: 'var(--trading-up, #0ecb81)', fontFamily: 'var(--font-mono)', fontWeight: 700, marginTop: 2 }}>SĐT: 0988.123.456</div>
              </div>
            </div>

            <div style={{
              padding: 12, background: 'rgba(252,213,53,0.08)',
              border: '1px solid var(--primary, #fcd535)',
              borderRadius: 'var(--radius-md, 6px)',
              display: 'flex', alignItems: 'center', justifyContent: 'space-between',
            }}>
              <div style={{ fontSize: 11, color: 'var(--text-on-dark, #ffffff)' }}>Quét mã QR để nhắn tin trực tiếp qua Zalo / Telegram</div>
              <QrCode style={{ width: 40, height: 40, color: 'var(--primary, #fcd535)' }} />
            </div>
          </div>
        </div>
      )}

      {/* Tab 2: MXV Contract Specs Table */}
      {activeSubTab === 'SPECS' && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
          <div style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
            Bảng quy chuẩn thông số kỹ thuật các sản phẩm Hàng hóa Phái sinh đang niêm yết tại Sở Giao dịch Hàng hóa Việt Nam (MXV).
          </div>
          <div style={{ overflowX: 'auto' }}>
            <table style={{ width: '100%', textAlign: 'left', fontSize: 12, borderCollapse: 'collapse' }}>
              <thead>
                <tr style={{
                  background: 'var(--canvas-dark, #0b0e11)',
                  color: 'var(--text-muted, #707a8a)',
                  borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
                }}>
                  <th style={tdStyle}>SẢN PHẨM HÀNG HÓA</th>
                  <th style={tdStyle}>MÃ HĐ</th>
                  <th style={tdStyle}>SỞ GD LIÊN THÔNG</th>
                  <th style={tdStyle}>QUY MÔ HỢP ĐỒNG</th>
                  <th style={tdStyle}>TICK SIZE</th>
                  <th style={{ ...tdStyle, textAlign: 'right' }}>GIÁ TRỊ TICK (USD)</th>
                  <th style={{ ...tdStyle, textAlign: 'right' }}>KÝ QUỸ BAN ĐẦU (%)</th>
                  <th style={tdStyle}>GIỜ GIAO DỊCH (VN)</th>
                </tr>
              </thead>
              <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
                {MXV_SPECS.map((spec) => (
                  <tr key={spec.contractCode} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                    <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{spec.commodity}</td>
                    <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--primary, #fcd535)' }}>{spec.contractCode}</td>
                    <td style={{ ...tdStyle, color: 'var(--text-body, #eaecef)' }}>{spec.exchange}</td>
                    <td style={{ ...tdStyle, color: 'var(--text-body, #eaecef)' }}>{spec.contractSize}</td>
                    <td style={{ ...tdStyle, color: 'var(--text-body, #eaecef)' }}>{spec.tickSize}</td>
                    <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 700, color: 'var(--trading-up, #0ecb81)' }}>
                      ${spec.tickValueUSD.toFixed(2)}
                    </td>
                    <td style={{ ...tdStyle, textAlign: 'right', fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>
                      {spec.initialMarginPct.toFixed(1)}%
                    </td>
                    <td style={{ ...tdStyle, color: 'var(--text-muted, #707a8a)', fontSize: 11 }}>{spec.tradingHours}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* Tab 3: Branch Network */}
      {activeSubTab === 'BRANCHES' && (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))', gap: 16, fontSize: 12 }}>
          <div style={{ ...wellStyle, gap: 8 }}>
            <div style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontSize: 14, display: 'flex', alignItems: 'center' }}>
              <MapPin style={{ width: 16, height: 16, marginRight: 4, color: 'var(--primary, #fcd535)' }} /> Trụ Sở Chính (Hà Nội)
            </div>
            <div style={{ color: 'var(--text-body, #eaecef)' }}>Tầng 15, Tòa nhà SACT Tower, 88 Lý Thường Kiệt, Q. Hoàn Kiếm, Hà Nội</div>
            <div className="tabular-nums" style={{ color: 'var(--text-muted, #707a8a)', fontFamily: 'var(--font-mono)' }}>Điện thoại: (024) 3988.8888</div>
          </div>

          <div style={{ ...wellStyle, gap: 8 }}>
            <div style={{ fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontSize: 14, display: 'flex', alignItems: 'center' }}>
              <MapPin style={{ width: 16, height: 16, marginRight: 4, color: 'var(--trading-up, #0ecb81)' }} /> Chi Nhánh TP. Hồ Chí Minh
            </div>
            <div style={{ color: 'var(--text-body, #eaecef)' }}>Tầng 8, Tòa nhà Saigon Centre, 65 Lê Lợi, Quận 1, TP. Hồ Chí Minh</div>
            <div className="tabular-nums" style={{ color: 'var(--text-muted, #707a8a)', fontFamily: 'var(--font-mono)' }}>Điện thoại: (028) 3899.9999</div>
          </div>
        </div>
      )}
    </div>
  );
}
