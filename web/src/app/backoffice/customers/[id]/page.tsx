'use client';

import React, { Suspense, useEffect, useState } from 'react';
import Link from 'next/link';
import { useParams } from 'next/navigation';
import { getStoredSession } from '@/lib/authApi';
import {
  getCustomerDetail,
  type CustomerDetail,
} from '@/lib/customersApi';
import CustomerForm from '@/app/backoffice/customers/edit/CustomerForm';
import { customerInitialData } from '@/app/backoffice/customers/customerPrefill';

function errText(err: unknown): string {
  if (err instanceof Error) return err.message;
  return 'Lỗi không xác định';
}

/**
 * 09-66: màn Xem = CustomerForm readOnly (chung 10 tab với Sửa/Tạo).
 * Status row full-width (view + edit), "Lịch sử duyệt" mở modal,
 * "Thay đổi thông tin" navigate sang /edit/{id}.
 */
export default function CustomerDetailPage() {
  const params = useParams<{ id: string }>();
  const id = decodeURIComponent(params.id);
  const [detail, setDetail] = useState<CustomerDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showHistory, setShowHistory] = useState(false);

  const load = React.useCallback(async () => {
    setLoading(true);
    try {
      const session = getStoredSession();
      const d = await getCustomerDetail(id, session?.user.id);
      setDetail(d);
    } catch (e) {
      setError(errText(e));
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    void load();
  }, [load]);

  if (loading) return <div className="bo-page"><div className="bo-empty">Đang tải hồ sơ…</div></div>;
  if (error || !detail) {
    return (
      <div className="bo-page">
        <div className="bo-banner is-err">{error ?? 'Không tìm thấy hồ sơ.'}</div>
        <button onClick={() => void load()} className="bo-btn is-sm is-primary">Thử lại</button>
        <Link href="/backoffice/customers" className="bo-btn is-ghost">Quay lại danh sách</Link>
      </div>
    );
  }

  const c = detail.customer;

  // useSearchParams (CustomerForm ?tab=) bắt buộc Suspense boundary.
  return (
    <Suspense fallback={null}>
      <>
        <CustomerForm
          readOnly
          initialData={customerInitialData(detail)}
          customerId={id}
          onSave={() => undefined}
          headerActions={
            <>
              <button
                type="button"
                className="bo-btn is-ghost is-sm"
                onClick={() => setShowHistory(true)}
              >
                Lịch sử duyệt
              </button>
              <Link
                href={`/backoffice/customers/edit/${id}`}
                className="bo-btn is-primary is-sm"
              >
                Thay đổi thông tin
              </Link>
            </>
          }
          topSlot={
            <div className="bo-card bo-between">
              <div>
                <span className="bo-label">Trạng thái Hồ sơ</span>
                <span className="bo-ok-text">{c.status}</span>
              </div>
              <div className="bo-right">
                <span className="bo-label">Mã Lưu Ký TVKD</span>
                <span className="bo-code-primary">{c.customer_code}</span>
              </div>
            </div>
          }
        />

        {showHistory && (
        <div className="modal-overlay" onClick={() => setShowHistory(false)}>
          <div
            className="modal-card"
            role="dialog"
            aria-modal="true"
            aria-label="Lịch Sử Duyệt (Maker-Checker Audit)"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="bo-between">
              <h3 className="bo-card-title">Lịch Sử Duyệt (Maker-Checker Audit)</h3>
              <button
                type="button"
                className="bo-btn is-ghost is-sm"
                aria-label="Đóng"
                onClick={() => setShowHistory(false)}
              >
                ✕
              </button>
            </div>
            <div className="bo-stack-xs bo-xs">
              {c.approved_at && (
                <div className="bo-timeline">
                  <div className="bo-timeline-dot is-ok" />
                  <div className="bo-strong">Đã Phê Duyệt Hồ Sơ</div>
                  <div className="bo-sub-sm">Checker ID: #{c.checker_id ?? '—'}</div>
                  <div className="bo-sub-sm">{c.approved_at}</div>
                </div>
              )}
              <div className="bo-timeline">
                <div className="bo-timeline-dot is-warn" />
                <div className="bo-strong">Tạo Mới Hồ Sơ</div>
                <div className="bo-sub-sm">Maker ID: #{c.maker_id ?? '—'}</div>
                <div className="bo-sub-sm">{c.created_at}</div>
              </div>
            </div>
            <div className="bo-right">
              <button
                type="button"
                className="bo-btn is-ghost is-sm"
                onClick={() => setShowHistory(false)}
              >
                Đóng
              </button>
            </div>
          </div>
        </div>
        )}
      </>
    </Suspense>
  );
}
