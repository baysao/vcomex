'use client';

import React, { useState, useEffect, Suspense } from 'react';
import { useSearchParams } from 'next/navigation';
import { notifyNav } from '@/lib/navSync';
import { useBackoffice } from '../../context';
import { SystemStatusCard } from '@/components/backoffice/SystemStatusCard';
import { getSystemStatus, updateSystemStatus, errText, type SystemStatus } from '@/lib/operationsApi';

function SystemStatusContent() {
  const { currentRole, currentUserId } = useBackoffice();
  // Trạng thái sống từ PG — đọc 1 lần khi mount, cập nhật sau mỗi PUT (AC-2).
  const [sys, setSys] = useState<SystemStatus | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [pendingStatus, setPendingStatus] = useState<'OPEN' | 'CLOSED'>('CLOSED');
  const [password, setPassword] = useState('');
  const [loginName, setLoginName] = useState('');
  const [errorMsg, setErrorMsg] = useState('');

  useEffect(() => {
    let stale = false;
    (async () => {
      try {
        const s = await getSystemStatus(currentUserId);
        if (!stale) setSys(s);
      } catch (err) {
        if (!stale) setErrorMsg(errText(err));
      } finally {
        if (!stale) setIsLoading(false);
      }
    })();
    return () => {
      stale = true;
    };
  }, [currentUserId]);

  // Deep-link từ submenu ("Đóng/Mở Cửa Hệ Thống"): ?action=close|open mở sẵn
  // modal xác nhận tương ứng. useSearchParams + dep params để sync cả khi
  // điều hướng cùng route không remount (effect mount-only [] bỏ lỡ — UAT-005
  // cùng họ). Không action → đóng modal (về route trần).
  const searchParams = useSearchParams();
  useEffect(() => {
    const action = searchParams.get('action');
    if (action === 'close' || action === 'open') {
      setPendingStatus(action === 'close' ? 'CLOSED' : 'OPEN');
      setIsModalOpen(true);
      setErrorMsg('');
    } else {
      setIsModalOpen(false);
    }
    notifyNav();
  }, [searchParams]);

  const handleToggleRequest = (newStatus: 'OPEN' | 'CLOSED') => {
    if (currentRole !== 'ROLE_ADMIN') {
      alert('Chỉ tài khoản Admin mới có quyền Thay đổi Trạng thái Hệ thống!');
      return;
    }
    setPendingStatus(newStatus);
    setIsModalOpen(true);
    setErrorMsg('');
    setLoginName(currentUserId);
    setPassword('');
  };

  const handleConfirmChange = async () => {
    if (!loginName.trim()) {
      setErrorMsg('Vui lòng nhập tên đăng nhập Admin');
      return;
    }
    if (!password) {
      setErrorMsg('Vui lòng nhập mật khẩu xác nhận Admin');
      return;
    }
    setErrorMsg('');
    try {
      // Mật khẩu chỉ là xác nhận phía client — KHÔNG gửi lên server, không log.
      const updated = await updateSystemStatus(
        { action: pendingStatus === 'CLOSED' ? 'CLOSE' : 'OPEN', admin_id: loginName.trim() },
        currentUserId,
      );
      setSys(updated);
      setIsModalOpen(false);
      setPassword('');
      setLoginName('');
    } catch (err) {
      setErrorMsg(errText(err));
    }
  };

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Quản lý vận hành</span>
          <span>/</span>
          <span className="bo-sub-sm">Đóng/Mở Hệ Thống</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>ĐÓNG / MỞ CỬA HỆ THỐNG GIAO DỊCH (HDSD 2.6.1 & 2.6.2)</h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Quản lý trạng thái mở/đóng cửa hệ thống SACT Backoffice và phiên giao dịch MXV
        </p>
      </div>

      {!isModalOpen && errorMsg && (
        <div style={{
          marginBottom: 16, padding: 12, borderRadius: 6, fontSize: 13,
          background: 'rgba(246,70,93,0.12)', border: '1px solid #f6465d', color: '#f6465d',
        }}>
          ✕ {errorMsg}
        </div>
      )}

      {isLoading ? (
        <div style={{ fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Đang tải trạng thái hệ thống...
        </div>
      ) : (
        <SystemStatusCard
          status={sys?.status ?? 'OPEN'}
          eodDate={sys?.eod_date ? sys.eod_date.slice(0, 10) : '—'}
          eodStatus={sys?.eod_status ?? 'PENDING'}
          lastClosedBy={sys?.closed_by ?? '—'}
          lastOpenedBy={sys?.opened_by ?? '—'}
          onToggleStatus={handleToggleRequest}
        />
      )}

      {/* Confirmation Modal */}
      {isModalOpen && (
        <div style={{
          position: 'fixed',
          top: 0, left: 0, right: 0, bottom: 0,
          background: 'rgba(0,0,0,0.7)',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          zIndex: 1000,
        }}>
          <div style={{
            background: 'var(--surface-card-dark, #1e2329)',
            border: '1px solid var(--hairline-on-dark, #2b3139)',
            borderRadius: 'var(--radius-md, 8px)',
            padding: 24,
            width: 400,
          }}>
            <h3 style={{ margin: '0 0 12px', fontSize: 16 }}>
              Xác Nhận {pendingStatus === 'CLOSED' ? '🔒 Đóng Cửa Hệ Thống' : '🔓 Mở Cửa Hệ Thống'}
            </h3>
            <p style={{ fontSize: 13, color: 'var(--text-secondary, #848e9c)', marginBottom: 16 }}>
              Thao tác này sẽ làm ảnh hưởng đến toàn bộ phiên giao dịch và việc tiếp nhận lệnh từ Nhà đầu tư. Vui lòng xác nhận mật khẩu Admin.
            </p>

            {errorMsg && (
              <div style={{ color: '#f6465d', fontSize: 12, marginBottom: 12 }}>{errorMsg}</div>
            )}

            <input
              type="text"
              placeholder="Tên đăng nhập Admin..."
              value={loginName}
              onChange={(e) => setLoginName(e.target.value)}
              style={{
                width: '100%',
                padding: '10px 12px',
                borderRadius: 'var(--radius-sm, 4px)',
                border: '1px solid var(--hairline-on-dark, #2b3139)',
                background: 'var(--canvas-dark, #0b0e11)',
                color: '#ffffff',
                fontSize: 13,
                marginBottom: 12,
                boxSizing: 'border-box',
              }}
            />
            <input
              type="password"
              placeholder="Nhập mật khẩu Admin..."
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              style={{
                width: '100%',
                padding: '10px 12px',
                borderRadius: 'var(--radius-sm, 4px)',
                border: '1px solid var(--hairline-on-dark, #2b3139)',
                background: 'var(--canvas-dark, #0b0e11)',
                color: '#ffffff',
                fontSize: 13,
                marginBottom: 16,
                boxSizing: 'border-box',
              }}
            />

            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button
                onClick={() => setIsModalOpen(false)}
                style={{
                  padding: '8px 16px',
                  borderRadius: 'var(--radius-sm, 4px)',
                  border: '1px solid var(--hairline-on-dark, #2b3139)',
                  background: 'transparent',
                  color: 'var(--text-secondary, #848e9c)',
                  cursor: 'pointer',
                  fontSize: 13,
                }}
              >Hủy</button>
              <button
                onClick={handleConfirmChange}
                style={{
                  padding: '8px 16px',
                  borderRadius: 'var(--radius-sm, 4px)',
                  border: 'none',
                  background: pendingStatus === 'CLOSED' ? '#f6465d' : '#0ecb81',
                  color: '#ffffff',
                  cursor: 'pointer',
                  fontSize: 13,
                  fontWeight: 600,
                }}
              >Xác Nhận</button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

// useSearchParams bắt buộc Suspense boundary ở trang prerender static.
export default function SystemStatusPage() {
  return (
    <Suspense fallback={null}>
      <SystemStatusContent />
    </Suspense>
  );
}
