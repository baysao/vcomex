'use client';

import React, { useState, useEffect, useCallback, Suspense } from 'react';
import { useSearchParams } from 'next/navigation';
import { notifyNav } from '@/lib/navSync';
import { RiskViolationTable, ViolationItem } from '@/components/backoffice/RiskViolationTable';
import { ForceCloseModal } from '@/components/backoffice/ForceCloseModal';
import {
  listMarginViolations,
  cancelPendingOrders,
  forceClosePositions,
  errText,
} from '@/lib/riskApi';

// Nhãn crumb theo tab — khớp 4 mục submenu (?tab= deep-links).
const TAB_CRUMB: Record<string, string> = {
  ALL: 'Vi Phạm Ký Quỹ & Cưỡng Chế',
  MXV_CALL_MARGIN: 'DS Vi Phạm Mức Hủy Lệnh Chờ (MXV)',
  TVKD_CALL_MARGIN: 'DS Vi Phạm Mức Hủy Lệnh Chờ (TVKD)',
  MXV_FORCE_CLOSE: 'DS Vi Phạm Mức Ép Đóng Vị Thế (MXV)',
  TVKD_FORCE_CLOSE: 'DS Vi Phạm Mức Ép Đóng Vị Thế (TVKD)',
};

function MarginViolationsContent() {
  const [violations, setViolations] = useState<ViolationItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [activeTab, setActiveTab] = useState<string>('ALL');
  const [selectedViolation, setSelectedViolation] = useState<ViolationItem | null>(null);
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [notification, setNotification] = useState<string | null>(null);

  // 09-26 Task 2: dữ liệu từ PostgreSQL qua `/risk/margin-violations`. Trước đây
  // là mảng hằng `initialViolations`.
  //
  // Tải **một lần toàn bộ** rồi lọc ở client, giữ nguyên cảm giác chuyển tab tức
  // thì như bản gốc. API vẫn hỗ trợ `?violation_type=` (đã kiểm ở test handler) —
  // chuyển sang lọc server-side khi bảng đủ lớn để cần phân trang.
  const load = useCallback(async () => {
    setLoading(true);
    try {
      setViolations(await listMarginViolations({}));
      setError(null);
    } catch (err) {
      setError(errText(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  // Deep-link từ submenu ("DS Vi Phạm ..."): ?tab= preset tab tương ứng.
  // useSearchParams + dep params để sync cả khi điều hướng cùng route không
  // remount (effect mount-only [] bỏ lỡ — UAT-005). notifyNav() cho sidebar
  // (layout subtree không re-render theo query — UAT-008).
  const searchParams = useSearchParams();
  useEffect(() => {
    const tab = searchParams.get('tab');
    if (tab && TAB_CRUMB[tab]) {
      setActiveTab(tab);
    } else {
      setActiveTab('ALL');
    }
    notifyNav();
  }, [searchParams]);

  const filteredViolations = violations.filter((v) => {
    if (activeTab === 'ALL') return true;
    return v.violation_type === activeTab;
  });

  const handleCancelOrders = async (violation: ViolationItem) => {
    setBusy(violation.id);
    setError(null);
    try {
      // GHI THẬT. Trước 09-26 hàm này chỉ `setViolations` trong bộ nhớ — UI báo
      // "đã thực thi" trong khi không có gì được lưu. Nay gọi service qua API,
      // service hủy lệnh ở orderRepo và đánh dấu phiếu `ACTION_TAKEN`.
      await cancelPendingOrders(violation.id);
      await load();
      showNotification(`Đã thực thi Hủy lệnh chờ cho tài khoản ${violation.sub_account_id}`);
    } catch (err) {
      setError(errText(err));
    } finally {
      setBusy(null);
    }
  };

  const handleOpenForceCloseModal = (violation: ViolationItem) => {
    setSelectedViolation(violation);
    setIsModalOpen(true);
  };

  const handleConfirmForceClose = async (violationId: string, reason: string) => {
    setBusy(violationId);
    setError(null);
    try {
      await forceClosePositions(violationId, reason);
      await load();
      setIsModalOpen(false);
      showNotification(`Đã kích hoạt Ép đóng vị thế cho danh sách vi phạm ${violationId}`);
    } catch (err) {
      setError(errText(err));
    } finally {
      setBusy(null);
    }
  };

  const showNotification = (msg: string) => {
    setNotification(msg);
    setTimeout(() => setNotification(null), 4000);
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <div>
          <div className="bo-crumb">
            <span>Quản trị rủi ro</span>
            <span>/</span>
            <span className="bo-sub-sm">{TAB_CRUMB[activeTab] ?? TAB_CRUMB.ALL}</span>
          </div>
          <h1 style={{ fontSize: 24, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', letterSpacing: '-0.3px' }}>Xử Lý Vi Phạm Ký Quỹ</h1>
          <p style={{ fontSize: 14, color: 'var(--text-muted, #707a8a)' }}>
            Giám sát danh sách vi phạm Call Margin (AF &lt; 80%) và Force Close (AF &lt; 70%) theo quy định HDSD Section 2.8.2 - 2.8.5
          </p>
        </div>
      </div>

      {notification && (
        <div style={{
          padding: 16, borderRadius: 'var(--radius-xl, 12px)',
          background: 'var(--trading-up-bg, rgba(14,203,129,0.12))',
          border: '1px solid rgba(14,203,129,0.5)',
          color: 'var(--trading-up, #0ecb81)', fontWeight: 500, fontSize: 14,
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        }}>
          <span>{notification}</span>
          <button onClick={() => setNotification(null)} style={{ background: 'transparent', border: 'none', color: 'var(--trading-up, #0ecb81)', cursor: 'pointer', fontSize: 14 }} aria-label="Đóng thông báo">✕</button>
        </div>
      )}

      {error && (
        <div style={{
          padding: 16, borderRadius: 'var(--radius-xl, 12px)',
          background: 'var(--trading-down-bg, rgba(246,70,93,0.12))',
          border: '1px solid rgba(246,70,93,0.5)',
          color: 'var(--trading-down, #f6465d)', fontWeight: 500, fontSize: 14,
          display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12,
        }}>
          <span>{error}</span>
          <span style={{ display: 'flex', gap: 8 }}>
            <button onClick={() => void load()} disabled={loading} style={{ background: 'transparent', border: '1px solid currentColor', color: 'inherit', cursor: 'pointer', fontSize: 13, padding: '4px 10px', borderRadius: 4 }}>
              {loading ? 'Đang tải…' : 'Thử lại'}
            </button>
            <button onClick={() => setError(null)} style={{ background: 'transparent', border: 'none', color: 'inherit', cursor: 'pointer', fontSize: 14 }} aria-label="Đóng thông báo">✕</button>
          </span>
        </div>
      )}

      {/* Tabs */}
      <div style={{ display: 'flex', gap: 8, borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', paddingBottom: 8 }}>
        {[
          { key: 'ALL', label: 'Tất cả vi phạm' },
          { key: 'MXV_CALL_MARGIN', label: 'MXV Call Margin' },
          { key: 'TVKD_CALL_MARGIN', label: 'TVKD Call Margin' },
          { key: 'MXV_FORCE_CLOSE', label: 'MXV Force Close' },
          { key: 'TVKD_FORCE_CLOSE', label: 'TVKD Force Close' },
        ].map((tab) => {
          const active = activeTab === tab.key;
          return (
            <button
              key={tab.key}
              onClick={() => setActiveTab(tab.key)}
              style={{
                padding: '8px 16px', borderRadius: 'var(--radius-md, 6px) var(--radius-md, 6px) 0 0',
                fontSize: 14, fontWeight: 600,
                background: active ? 'var(--surface-elevated-dark, #2b3139)' : 'transparent',
                color: active ? 'var(--info, #3b82f6)' : 'var(--text-muted, #707a8a)',
                border: 'none',
                borderBottom: active ? '2px solid var(--info, #3b82f6)' : '2px solid transparent',
                cursor: 'pointer',
              }}
            >
              {tab.label}
            </button>
          );
        })}
      </div>

      {/* Risk Violation Table */}
      {loading && violations.length === 0 ? (
        <div style={{
          padding: 32, textAlign: 'center', borderRadius: 'var(--radius-lg, 8px)',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
          background: 'var(--surface-card-dark, #1e2329)',
          color: 'var(--text-muted, #707a8a)', fontSize: 14,
        }}>
          Đang tải dữ liệu từ máy chủ…
        </div>
      ) : (
        <RiskViolationTable
          violations={filteredViolations}
          onCancelOrders={handleCancelOrders}
          onForceClose={handleOpenForceCloseModal}
        />
      )}

      {busy && (
        <div style={{ fontSize: 13, color: 'var(--text-muted, #707a8a)' }}>
          Đang thực thi thao tác trên phiếu <span className="tabular-nums">{busy}</span>…
        </div>
      )}

      {/* Force Close Confirm Modal */}
      <ForceCloseModal
        isOpen={isModalOpen}
        violation={selectedViolation}
        onClose={() => setIsModalOpen(false)}
        onConfirm={handleConfirmForceClose}
      />
    </div>
  );
}

// useSearchParams bắt buộc Suspense boundary ở trang prerender static.
export default function MarginViolationsPage() {
  return (
    <Suspense fallback={null}>
      <MarginViolationsContent />
    </Suspense>
  );
}
