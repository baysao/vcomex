'use client';

import React, { useState, useEffect } from 'react';
import Link from 'next/link';
import { useMxvStore, sendToMxv, nanoSendBlockReason, type MxvStatus } from '../_mxvStore';

const tdStyle: React.CSSProperties = { padding: '12px 16px' };

export default function MxvSubmitPage() {
  const { accounts } = useMxvStore();
  const [searchQuery, setSearchQuery] = useState('');
  const [typeFilter, setTypeFilter] = useState<'NANO' | 'ALL'>('NANO');
  const [selected, setSelected] = useState<string | null>(null);
  const [successMsg, setSuccessMsg] = useState('');
  const [errorMsg, setErrorMsg] = useState('');
  const [autoRefresh, setAutoRefresh] = useState(false);
  const [lastSync, setLastSync] = useState<string | null>(null);

  // 2.3.6 Tự động: polling mock 30s — chỉ chạm updated tick, KHÔNG đổi trạng thái nghiệp vụ.
  useEffect(() => {
    if (!autoRefresh) return;
    const id = setInterval(() => {
      const now = new Date();
      const tick = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`;
      setLastSync(tick);
    }, 30000);
    return () => clearInterval(id);
  }, [autoRefresh]);

  const filtered = accounts.filter(
    (a) =>
      (typeFilter === 'ALL' || a.account_type === typeFilter) &&
      (a.sub_account_no.toLowerCase().includes(searchQuery.toLowerCase()) ||
        a.customer_name.toLowerCase().includes(searchQuery.toLowerCase()))
  );

  const handleConfirmSend = () => {
    if (!selected) return;
    const res = sendToMxv(selected);
    if (!res.ok) {
      setSuccessMsg('');
      setErrorMsg(res.error);
      setSelected(null);
      return;
    }
    setErrorMsg('');
    setSuccessMsg(`Đã gửi yêu cầu mở TKGD ${selected} lên MXV — sinh GD ${res.dc_id} chờ duyệt.`);
    setSelected(null);
  };

  const selectedAcc = accounts.find((a) => a.sub_account_no === selected) ?? null;

  const mxvPill = (s: MxvStatus) => {
    const base: React.CSSProperties = {
      display: 'inline-block', padding: '2px 10px', fontSize: 12, fontWeight: 600,
      borderRadius: 'var(--radius-sm, 4px)', border: '1px solid transparent',
    };
    switch (s) {
      case 'CHUA_GUI':
        return <span style={{ ...base, background: 'var(--surface-elevated-dark, #2b3139)', color: 'var(--text-muted, #707a8a)', borderColor: 'var(--hairline-on-dark, #2b3139)' }}>Chưa gửi</span>;
      case 'DA_GUI':
        return <span style={{ ...base, background: 'rgba(252,213,53,0.12)', color: 'var(--primary, #fcd535)', borderColor: 'rgba(252,213,53,0.3)' }}>Đã gửi MXV</span>;
      case 'HOAT_DONG':
        return <span style={{ ...base, background: 'var(--trading-up-bg, rgba(14,203,129,0.12))', color: 'var(--trading-up, #0ecb81)', borderColor: 'rgba(14,203,129,0.3)' }}>Hoạt động</span>;
      case 'TU_CHOI':
        return <span style={{ ...base, background: 'var(--trading-down-bg, rgba(246,70,93,0.12))', color: 'var(--trading-down, #f6465d)', borderColor: 'rgba(246,70,93,0.3)' }}>Từ chối</span>;
    }
  };

  return (
    <div className="bo-page">
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/customers">Quản lý Khách hàng</Link>
            <span>/</span>
            <span className="cur">Gửi MXV</span>
          </div>
          <h1 className="bo-h1">Gửi Thông Tin Mở TKGD Lên MXV (HDSD 2.3.2)</h1>
          <p className="bo-sub-sm">Danh sách tài khoản FUTURE, NANO chờ gửi yêu cầu — gửi FUTURE trước, xác nhận xong mới gửi NANO. Giao dịch DC01 sinh ra chờ Duyệt/Từ chối.</p>
        </div>
        <label style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12, color: 'var(--text-muted, #707a8a)', cursor: 'pointer' }}>
          <input
            type="checkbox"
            checked={autoRefresh}
            onChange={(e) => setAutoRefresh(e.target.checked)}
            className="bo-check"
          />
          Tự động đồng bộ (30s)
          {lastSync && (
            <span className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>· đồng bộ lúc {lastSync}</span>
          )}
        </label>
      </div>

      {successMsg && (
        <div className="bo-banner is-ok">{successMsg}</div>
      )}

      {errorMsg && (
        <div className="bo-banner is-err">{errorMsg}</div>
      )}

      <div className="bo-card">
        <div className="bo-row" style={{ marginBottom: 12 }}>
          <div style={{ maxWidth: 384, flex: 1 }}>
            <input
              type="text"
              placeholder="Tìm theo tiểu khoản, tên khách hàng..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="bo-field"
            />
          </div>
          <div className="bo-tabs">
            <button
              type="button"
              onClick={() => setTypeFilter('NANO')}
              className={typeFilter === 'NANO' ? 'bo-tab active' : 'bo-tab'}
              title="HDSD: màn này chỉ hiển thị tiểu khoản Nano"
            >
              Chỉ Nano
            </button>
            <button
              type="button"
              onClick={() => setTypeFilter('ALL')}
              className={typeFilter === 'ALL' ? 'bo-tab active' : 'bo-tab'}
            >
              Hiện cả FUTURE
            </button>
          </div>
        </div>

        <div className="bo-table-wrap">
          <table className="bo-table">
            <thead>
              <tr>
                <th>Tiểu khoản</th>
                <th>Khách hàng</th>
                <th>Loại TK</th>
                <th>Trạng thái MXV</th>
                <th>Đã gửi lúc</th>
                <th className="ctr">Thao tác</th>
              </tr>
            </thead>
            <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
              {filtered.length === 0 ? (
                <tr>
                  <td colSpan={6} className="bo-empty">Không có tài khoản nào khớp.</td>
                </tr>
              ) : (
                filtered.map((a) => (
                  <tr key={a.sub_account_no}>
                    <td className="strong">{a.sub_account_no}</td>
                    <td>{a.customer_name}</td>
                    <td>
                      <span className="bo-pill is-info">{a.account_type}</span>
                    </td>
                    <td>{mxvPill(a.mxv_status)}</td>
                    <td className="muted">{a.sent_at || '-'}</td>
                    <td className="ctr">
                      {a.mxv_status === 'CHUA_GUI' && (() => {
                        const block = nanoSendBlockReason(a.sub_account_no);
                        return (
                          <button
                            onClick={() => { setSelected(a.sub_account_no); setSuccessMsg(''); setErrorMsg(''); }}
                            disabled={block !== null}
                            title={block ?? 'Gửi yêu cầu mở TKGD lên MXV'}
                            className="bo-btn is-sm is-primary"
                          >
                            Gửi MXV
                          </button>
                        );
                      })()}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {selectedAcc && (
        <div className="modal-overlay" onClick={() => setSelected(null)}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <h3 style={{ fontSize: 18, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', marginBottom: 16 }}>
              Xác nhận gửi TKGD lên MXV
            </h3>
            <div className="bo-well bo-stack-xs" style={{ marginBottom: 16, fontSize: 13 }}>
              <div><span className="bo-sub-sm">Tiểu khoản: </span><strong className="tabular-nums" style={{ fontFamily: 'var(--font-mono)', color: 'var(--text-on-dark, #ffffff)' }}>{selectedAcc.sub_account_no}</strong></div>
              <div><span className="bo-sub-sm">Khách hàng: </span><strong style={{ color: 'var(--text-on-dark, #ffffff)' }}>{selectedAcc.customer_name}</strong></div>
              <div><span className="bo-sub-sm">Loại: </span><strong style={{ color: 'var(--text-on-dark, #ffffff)' }}>{selectedAcc.account_type}</strong></div>
            </div>
            <p className="bo-sub-sm" style={{ marginBottom: 16 }}>
              Chấp nhận sẽ sinh giao dịch DC01 (Tạo yêu cầu mở tài khoản lên MXV) chờ Duyệt/Từ chối.
            </p>
            <div className="bo-row" style={{ justifyContent: 'flex-end', gap: 12 }}>
              <button onClick={() => setSelected(null)} className="bo-btn is-ghost">Quay lại</button>
              <button onClick={handleConfirmSend} className="bo-btn is-primary">Chấp nhận gửi MXV</button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
