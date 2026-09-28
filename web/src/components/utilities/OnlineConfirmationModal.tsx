'use client';

import React, { useState } from 'react';
import { FileCheck, ShieldCheck, CheckCircle2, Lock, AlertCircle } from 'lucide-react';

export interface UnconfirmedOrder {
  orderId: string;
  orderTime: string;
  contractCode: string;
  side: 'BUY' | 'SELL';
  price: number;
  quantity: number;
  matchPrice: number;
  matchQty: number;
  status: 'FILLED' | 'PARTIAL';
}

interface OnlineConfirmationModalProps {
  unconfirmedOrders: UnconfirmedOrder[];
  onConfirmAll: (pin: string, otp: string) => void;
}

const cardStyle: React.CSSProperties = {
  background: 'var(--surface-card-dark, #1e2329)',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-lg, 8px)', padding: 20,
  color: 'var(--text-on-dark, #ffffff)',
  display: 'flex', flexDirection: 'column', gap: 16,
};

const tdStyle: React.CSSProperties = { padding: 10 };

const pinInput: React.CSSProperties = {
  width: '100%', padding: '8px 12px', fontSize: 16,
  color: 'var(--text-on-dark, #ffffff)',
  background: 'var(--surface-elevated-dark, #2b3139)',
  border: '1px solid var(--hairline-on-dark, #2b3139)',
  borderRadius: 'var(--radius-md, 6px)',
  fontFamily: 'var(--font-mono)', textAlign: 'center',
  letterSpacing: 4, fontWeight: 700,
};

export default function OnlineConfirmationModal({
  unconfirmedOrders,
  onConfirmAll,
}: OnlineConfirmationModalProps) {
  const [orders, setOrders] = useState<UnconfirmedOrder[]>(unconfirmedOrders);
  const [pin, setPin] = useState<string>('');
  const [otp, setOtp] = useState<string>('');
  const [showOtp, setShowOtp] = useState<boolean>(false);
  const [errorMsg, setErrorMsg] = useState<string>('');
  const [successMsg, setSuccessMsg] = useState<string>('');

  const handleStartSigning = () => {
    if (orders.length === 0) {
      setErrorMsg('Không có phiếu lệnh nào cần ký xác nhận.');
      return;
    }
    setErrorMsg('');
    setShowOtp(true);
  };

  const handleConfirmSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (pin.length < 6) {
      setErrorMsg('Vui lòng nhập Mật khẩu Giao dịch PIN (6 chữ số).');
      return;
    }
    if (otp.length < 6) {
      setErrorMsg('Vui lòng nhập mã OTP xác thực ký số (6 chữ số).');
      return;
    }

    onConfirmAll(pin, otp);
    setSuccessMsg(
      `Đã ký số xác nhận thành công toàn bộ ${orders.length} phiếu lệnh bằng Chứng thư / OTP!`
    );
    setOrders([]);
    setShowOtp(false);
    setPin('');
    setOtp('');
  };

  return (
    <div style={cardStyle}>
      <div style={{
        display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 12,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <FileCheck style={{ width: 20, height: 20, color: 'var(--primary, #fcd535)' }} />
          <h2 style={{ fontSize: 14, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
            Xác Nhận Lệnh Online / Ký Số Phiếu Giao Dịch (HDSD 3.4.1)
          </h2>
        </div>
        <span style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
          Cần xác nhận: <strong className="tabular-nums" style={{ color: 'var(--primary, #fcd535)' }}>{orders.length}</strong> phiếu
        </span>
      </div>

      {successMsg && (
        <div style={{
          padding: 12, background: 'var(--trading-up-bg, rgba(14,203,129,0.12))',
          border: '1px solid var(--trading-up, #0ecb81)',
          borderRadius: 'var(--radius-md, 6px)',
          color: 'var(--trading-up, #0ecb81)', fontSize: 12,
          display: 'flex', alignItems: 'center', gap: 8,
        }}>
          <CheckCircle2 style={{ width: 16, height: 16, flexShrink: 0 }} />
          <span>{successMsg}</span>
        </div>
      )}

      {errorMsg && (
        <div style={{
          padding: 12, background: 'var(--trading-down-bg, rgba(246,70,93,0.12))',
          border: '1px solid var(--trading-down, #f6465d)',
          borderRadius: 'var(--radius-md, 6px)',
          color: 'var(--trading-down, #f6465d)', fontSize: 12,
          display: 'flex', alignItems: 'center', gap: 8,
        }}>
          <AlertCircle style={{ width: 16, height: 16, flexShrink: 0 }} />
          <span>{errorMsg}</span>
        </div>
      )}

      {/* Orders Table */}
      <div style={{ overflowX: 'auto' }}>
        <table style={{ width: '100%', textAlign: 'left', fontSize: 12, borderCollapse: 'collapse' }}>
          <thead>
            <tr style={{
              background: 'var(--canvas-dark, #0b0e11)',
              color: 'var(--text-muted, #707a8a)',
              borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
            }}>
              <th style={tdStyle}>MÃ LỆNH</th>
              <th style={tdStyle}>THỜI GIAN ĐẶT</th>
              <th style={tdStyle}>HỢP ĐỒNG</th>
              <th style={tdStyle}>CHIỀU</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>GIÁ ĐẶT</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>KL KHỚP</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>GIÁ KHỚP TB</th>
              <th style={{ ...tdStyle, textAlign: 'center' }}>TRẠNG THÁI KÝ</th>
            </tr>
          </thead>
          <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            {orders.length === 0 ? (
              <tr>
                <td colSpan={8} style={{ padding: 32, textAlign: 'center', color: 'var(--text-muted, #707a8a)' }}>
                  Tất cả các phiếu lệnh giao dịch đã được ký xác nhận đầy đủ.
                </td>
              </tr>
            ) : (
              orders.map((ord) => {
                const isBuy = ord.side === 'BUY';
                return (
                  <tr key={ord.orderId} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                    <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{ord.orderId}</td>
                    <td style={{ ...tdStyle, color: 'var(--text-muted, #707a8a)', fontSize: 11 }}>{ord.orderTime}</td>
                    <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>{ord.contractCode}</td>
                    <td style={{ ...tdStyle, fontWeight: 700 }}>
                      <span style={{ color: isBuy ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)' }}>
                        {ord.side}
                      </span>
                    </td>
                    <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-on-dark, #ffffff)' }}>{ord.price.toFixed(1)}</td>
                    <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--text-on-dark, #ffffff)' }}>{ord.matchQty}</td>
                    <td style={{ ...tdStyle, textAlign: 'right', color: 'var(--primary, #fcd535)' }}>
                      {ord.matchPrice.toFixed(1)}
                    </td>
                    <td style={{ ...tdStyle, textAlign: 'center' }}>
                      <span style={{
                        display: 'inline-block', padding: '2px 8px',
                        borderRadius: 'var(--radius-sm, 4px)', fontSize: 10, fontWeight: 700,
                        background: 'rgba(252,213,53,0.12)', color: 'var(--primary, #fcd535)',
                      }}>
                        Chưa Ký
                      </span>
                    </td>
                  </tr>
                );
              })
            )}
          </tbody>
        </table>
      </div>

      {/* Signing Action Form */}
      {orders.length > 0 && !showOtp && (
        <div style={{ display: 'flex', justifyContent: 'flex-end', paddingTop: 8, borderTop: '1px solid var(--hairline-on-dark, #2b3139)' }}>
          <button
            type="button"
            onClick={handleStartSigning}
            style={{
              padding: '10px 20px', background: 'var(--primary, #fcd535)',
              color: 'var(--on-primary, #181a20)', fontWeight: 700, fontSize: 12,
              borderRadius: 'var(--radius-md, 6px)',
              display: 'flex', alignItems: 'center', gap: 4,
            }}
          >
            <ShieldCheck style={{ width: 16, height: 16, marginRight: 4 }} />
            <span>Ký Xác Nhận Hàng Loạt ({orders.length} Lệnh)</span>
          </button>
        </div>
      )}

      {showOtp && (
        <form onSubmit={handleConfirmSubmit} style={{
          padding: 16, background: 'var(--canvas-dark, #0b0e11)',
          border: '1px solid var(--primary, #fcd535)',
          borderRadius: 'var(--radius-md, 6px)',
          display: 'flex', flexDirection: 'column', gap: 16, fontSize: 12,
        }}>
          <div style={{ fontWeight: 700, color: 'var(--primary, #fcd535)', display: 'flex', alignItems: 'center' }}>
            <ShieldCheck style={{ width: 16, height: 16, marginRight: 4 }} /> Ký Số Điện Tử Xác Nhận {orders.length} Phiếu Lệnh
          </div>

          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: 16 }}>
            <div>
              <label style={{ display: 'flex', alignItems: 'center', color: 'var(--text-body, #eaecef)', marginBottom: 4, fontWeight: 500 }}>
                <Lock style={{ width: 14, height: 14, marginRight: 4, color: 'var(--primary, #fcd535)' }} /> Mật Khẩu PIN 6 Số
              </label>
              <input
                type="password"
                maxLength={6}
                value={pin}
                onChange={(e) => setPin(e.target.value.replace(/\D/g, ''))}
                placeholder="******"
                className="tabular-nums"
                style={pinInput}
              />
            </div>

            <div>
              <label style={{ display: 'flex', alignItems: 'center', color: 'var(--text-body, #eaecef)', marginBottom: 4, fontWeight: 500 }}>
                <ShieldCheck style={{ width: 14, height: 14, marginRight: 4, color: 'var(--trading-up, #0ecb81)' }} /> Mã OTP Xác Thực
              </label>
              <input
                type="text"
                maxLength={6}
                value={otp}
                onChange={(e) => setOtp(e.target.value.replace(/\D/g, ''))}
                placeholder="000000"
                className="tabular-nums"
                style={pinInput}
              />
            </div>
          </div>

          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 12, paddingTop: 8 }}>
            <button
              type="button"
              onClick={() => setShowOtp(false)}
              style={{
                padding: '8px 16px', background: 'var(--surface-elevated-dark, #2b3139)',
                color: 'var(--text-on-dark, #ffffff)', fontWeight: 500,
                borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
              }}
            >
              Hủy bỏ
            </button>
            <button
              type="submit"
              style={{
                padding: '8px 20px', background: 'var(--trading-up, #0ecb81)',
                color: '#ffffff', fontWeight: 700,
                borderRadius: 'var(--radius-md, 6px)', fontSize: 12,
              }}
            >
              Xác Nhận Ký Số
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
