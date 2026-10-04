'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { getStoredSession } from '@/lib/authApi';
import {
  listCustomers,
  UsersApiError,
  type ApiMeta,
  type Customer,
  type CustomerStatus,
} from '@/lib/customersApi';

const PAGE_SIZE = 20;
const SEARCH_DEBOUNCE_MS = 300;

const tdStyle: React.CSSProperties = { padding: '14px 16px' };

function pillStyle(bg: string, fg: string, border: string): React.CSSProperties {
  return {
    display: 'inline-block', padding: '2px 10px', fontSize: 12, fontWeight: 600,
    borderRadius: 'var(--radius-sm, 4px)', background: bg, color: fg,
    border: `1px solid ${border}`,
  };
}

function errText(err: unknown): string {
  if (err instanceof UsersApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}

export default function BackofficeCustomersPage() {
  const [customers, setCustomers] = useState<Customer[]>([]);
  const [meta, setMeta] = useState<ApiMeta | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('ALL');
  const [typeFilter, setTypeFilter] = useState<string>('ALL');
  const [page, setPage] = useState(1);
  const limit = PAGE_SIZE;

  // Modal State for Approve/Reject (Checker Action)
  const [selectedCust, setSelectedCust] = useState<Customer | null>(null);
  const [actionType, setActionType] = useState<'APPROVE' | 'REJECT' | null>(null);
  const [currentActorID, setCurrentActorID] = useState<string>('1002'); // Default Checker ID
  const [rejectReason, setRejectReason] = useState('');
  const [errorMessage, setErrorMessage] = useState('');
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [batchReason, setBatchReason] = useState('');
  const [batchMsg, setBatchMsg] = useState('');

  // Nguồn thật từ API (đã bỏ mảng mock). Lọc/phân trang do server quyết định
  // nên mỗi thay đổi bộ lọc đều gọi lại; ô tìm kiếm debounce để không spam API.
  useEffect(() => {
    let cancelled = false;
    const timer = window.setTimeout(() => {
      const session = getStoredSession();
      const userId = session?.user.id;
      void (async () => {
        setLoading(true);
        try {
          const res = await listCustomers(
            {
              status: statusFilter === 'ALL' ? undefined : statusFilter,
              type: typeFilter === 'ALL' ? undefined : typeFilter,
              q: searchQuery.trim() || undefined,
              limit,
              offset: (page - 1) * limit,
            },
            userId,
          );
          if (cancelled) return;
          setCustomers(res.customers);
          setMeta(res.meta ?? null);
          setError(null);
          // Trang hiện tại vượt quá số trang server trả về ⇒ lùi về trang cuối.
          if (res.meta && res.meta.total_pages > 0 && page > res.meta.total_pages) {
            setPage(res.meta.total_pages);
          }
        } catch (err) {
          if (cancelled) return;
          setCustomers([]);
          setMeta(null);
          setError(errText(err));
        } finally {
          if (!cancelled) setLoading(false);
        }
      })();
    }, SEARCH_DEBOUNCE_MS);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [searchQuery, statusFilter, typeFilter, page, limit]);

  /** Đổi bộ lọc ⇒ về trang đầu và bỏ chọn cũ (dòng đã chọn có thể không còn trong kết quả). */
  const applyFilter = (setter: (v: string) => void) => (value: string) => {
    setter(value);
    setPage(1);
    setSelectedIds([]);
  };

  const handleBatch = (action: 'APPROVE' | 'REJECT') => {
    if (action === 'REJECT' && !batchReason.trim()) {
      setBatchMsg('Từ chối hàng loạt cần nhập lý do chung.');
      return;
    }
    let done = 0;
    let skippedSoD = 0;
    const updated = customers.map((c) => {
      if (!selectedIds.includes(c.customer_id)) return c;
      if (c.status !== 'PENDING_KYC' && c.status !== 'PENDING') return c;
      if (String(c.maker_id) === currentActorID) {
        skippedSoD += 1;
        return c;
      }
      done += 1;
      if (action === 'APPROVE') {
        return {
          ...c,
          status: 'ACTIVE' as CustomerStatus,
          checker_id: Number(currentActorID),
          approved_at: new Date().toISOString().replace('T', ' ').substring(0, 19),
          version_id: c.version_id + 1,
        };
      }
      return {
        ...c,
        status: 'REJECTED' as CustomerStatus,
        checker_id: Number(currentActorID),
        rejected_at: new Date().toISOString().replace('T', ' ').substring(0, 19),
        reject_reason: batchReason.trim(),
        version_id: c.version_id + 1,
      };
    });
    setCustomers(updated);
    setSelectedIds([]);
    setBatchReason('');
    setBatchMsg(
      action === 'APPROVE'
        ? `Đã duyệt hàng loạt ${done} hồ sơ${skippedSoD > 0 ? ` (bỏ qua ${skippedSoD} hồ sơ do trùng Maker — SoD)` : ''}.`
        : `Đã từ chối hàng loạt ${done} hồ sơ${skippedSoD > 0 ? ` (bỏ qua ${skippedSoD} hồ sơ do trùng Maker — SoD)` : ''}.`
    );
  };

  const pendingSelectable = customers.filter(
    (c) => c.status === 'PENDING_KYC' || c.status === 'PENDING'
  );

  const toggleSelectAll = () => {
    if (selectedIds.length > 0) {
      setSelectedIds([]);
    } else {
      setSelectedIds(pendingSelectable.map((c) => c.customer_id));
    }
  };

  const handleOpenActionModal = (cust: Customer, type: 'APPROVE' | 'REJECT') => {
    setSelectedCust(cust);
    setActionType(type);
    setRejectReason('');
    setErrorMessage('');
  };

  const handleConfirmAction = () => {
    if (!selectedCust || !actionType) return;

    // Simulate SoD Check: CheckerID != MakerID
    if (String(selectedCust.maker_id) === currentActorID) {
      setErrorMessage(
        `[SOD BREACH SEV-1]: Người duyệt (ID: ${currentActorID}) trùng với Người tạo (Maker ID: ${selectedCust.maker_id}). Vi phạm nguyên tắc Bất kiêm nhiệm!`
      );
      return;
    }

    if (actionType === 'REJECT' && !rejectReason.trim()) {
      setErrorMessage('Vui lòng nhập lý do từ chối hồ sơ khách hàng.');
      return;
    }

    const updated = customers.map((c) => {
      if (c.customer_id === selectedCust.customer_id) {
        if (actionType === 'APPROVE') {
          return {
            ...c,
            status: 'ACTIVE' as CustomerStatus,
            checker_id: Number(currentActorID),
            approved_at: new Date().toISOString().replace('T', ' ').substring(0, 19),
            version_id: c.version_id + 1,
          };
        } else {
          return {
            ...c,
            status: 'REJECTED' as CustomerStatus,
            checker_id: Number(currentActorID),
            rejected_at: new Date().toISOString().replace('T', ' ').substring(0, 19),
            reject_reason: rejectReason,
            version_id: c.version_id + 1,
          };
        }
      }
      return c;
    });

    setCustomers(updated);
    setSelectedCust(null);
    setActionType(null);
  };

  const getStatusBadge = (status: CustomerStatus) => {
    switch (status) {
      case 'ACTIVE':
        return <span style={pillStyle('var(--trading-up-bg, rgba(14,203,129,0.12))', 'var(--trading-up, #0ecb81)', 'rgba(14,203,129,0.3)')}>ĐÃ KÍCH HOẠT</span>;
      case 'PENDING_KYC':
      case 'PENDING':
        return <span style={pillStyle('rgba(252,213,53,0.12)', 'var(--primary, #fcd535)', 'rgba(252,213,53,0.3)')}>CHỜ DUYỆT KYC</span>;
      case 'REJECTED':
        return <span style={pillStyle('var(--trading-down-bg, rgba(246,70,93,0.12))', 'var(--trading-down, #f6465d)', 'rgba(246,70,93,0.3)')}>BỊ TỪ CHỐI</span>;
      case 'CLOSED':
        return <span style={pillStyle('var(--surface-elevated-dark, #2b3139)', 'var(--text-muted, #707a8a)', 'var(--hairline-on-dark, #2b3139)')}>ĐÃ ĐÓNG</span>;
    }
  };

  const filterInput: React.CSSProperties = {
    padding: '8px 12px',
    background: 'var(--canvas-dark, #0b0e11)',
    border: '1px solid var(--hairline-on-dark, #2b3139)',
    borderRadius: 'var(--radius-lg, 8px)', fontSize: 14,
    color: 'var(--text-on-dark, #ffffff)',
  };

  const statCard = (accentBorder: string): React.CSSProperties => ({
    padding: 16, borderRadius: 'var(--radius-xl, 12px)',
    background: 'var(--surface-card-dark, #1e2329)',
    border: `1px solid ${accentBorder}`,
  });

  // Tổng lấy từ meta (toàn bộ tập kết quả); các thẻ phân rã chỉ đếm được
  // trang hiện tại nên nhãn ghi rõ phạm vi, tránh đọc nhầm là số toàn hệ thống.
  const totalCount = meta?.total_records ?? customers.length;
  const pendingCount = customers.filter((c) => c.status === 'PENDING_KYC' || c.status === 'PENDING').length;
  const activeCount = customers.filter((c) => c.status === 'ACTIVE').length;
  const rejectedCount = customers.filter((c) => c.status === 'REJECTED' || c.status === 'CLOSED').length;
  const totalPages = meta?.total_pages ?? 0;

  return (
    <div className="bo-page">
      {/* Header */}
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <span>Khách hàng</span>
            <span>/</span>
            <span className="bo-sub-sm">Quản lý khách hàng</span>
          </div>
          <h1 className="bo-title">Quản lý Khách hàng & Hồ sơ KYC</h1>
          <p className="bo-micro">
            HDSD Mục 2.3 - Mở hồ sơ khách hàng, kiểm soát Maker-Checker, phân quyền SoD & đăng ký dịch vụ giao dịch MXV
          </p>
        </div>
        <Link
          href="/backoffice/customers/create"
          className="bo-btn is-primary"
        >
          <svg style={{ width: 20, height: 20 }} fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
          </svg>
          Mở hồ sơ Khách hàng mới
        </Link>
      </div>

      {/* Summary Stats Cards */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: 16 }}>
        <div style={statCard('var(--hairline-on-dark, #2b3139)')}>
          <div style={{ fontSize: 12, fontWeight: 500, color: 'var(--text-muted, #707a8a)' }}>TỔNG KHÁCH HÀNG</div>
          <div className="tabular-nums" style={{ fontSize: 24, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', fontFamily: 'var(--font-mono)', marginTop: 4 }}>
            {loading ? '…' : totalCount}
          </div>
        </div>
        <div style={statCard('rgba(252,213,53,0.3)')}>
          <div style={{ fontSize: 12, fontWeight: 500, color: 'var(--primary, #fcd535)' }}>HỒ SƠ CHỜ DUYỆT (MAKER-CHECKER) · TRANG HIỆN TẠI</div>
          <div className="tabular-nums" style={{ fontSize: 24, fontWeight: 700, color: 'var(--primary, #fcd535)', fontFamily: 'var(--font-mono)', marginTop: 4 }}>
            {pendingCount}
          </div>
        </div>
        <div style={statCard('rgba(14,203,129,0.3)')}>
          <div style={{ fontSize: 12, fontWeight: 500, color: 'var(--trading-up, #0ecb81)' }}>ĐÃ HOÀN TẤT KÍCH HOẠT · TRANG HIỆN TẠI</div>
          <div className="tabular-nums" style={{ fontSize: 24, fontWeight: 700, color: 'var(--trading-up, #0ecb81)', fontFamily: 'var(--font-mono)', marginTop: 4 }}>
            {activeCount}
          </div>
        </div>
        <div style={statCard('rgba(246,70,93,0.3)')}>
          <div style={{ fontSize: 12, fontWeight: 500, color: 'var(--trading-down, #f6465d)' }}>TỪ CHỐI / HUỶ HỒ SƠ · TRANG HIỆN TẠI</div>
          <div className="tabular-nums" style={{ fontSize: 24, fontWeight: 700, color: 'var(--trading-down, #f6465d)', fontFamily: 'var(--font-mono)', marginTop: 4 }}>
            {rejectedCount}
          </div>
        </div>
      </div>

      {/* Filter Bar */}
      <div style={{
        padding: 16, borderRadius: 'var(--radius-xl, 12px)',
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        display: 'flex', flexDirection: 'column', gap: 16,
      }}>
        <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between' }}>
          <div style={{ width: '100%', maxWidth: 384 }}>
            <input
              type="text"
              placeholder="Tìm theo Mã TK, Họ tên, CCCD/MST, Email..."
              value={searchQuery}
              onChange={(e) => applyFilter(setSearchQuery)(e.target.value)}
              style={{ ...filterInput, width: '100%' }}
            />
          </div>
          <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: 12 }}>
            <div>
              <select value={statusFilter} onChange={(e) => applyFilter(setStatusFilter)(e.target.value)} style={filterInput}>
                <option value="ALL">Tất cả Trạng thái</option>
                <option value="PENDING_KYC">Chờ duyệt KYC</option>
                <option value="ACTIVE">Đã kích hoạt</option>
                <option value="REJECTED">Bị từ chối</option>
              </select>
            </div>
            <div>
              <select value={typeFilter} onChange={(e) => applyFilter(setTypeFilter)(e.target.value)} style={filterInput}>
                <option value="ALL">Tất cả Loại KH</option>
                <option value="INDIVIDUAL">Cá nhân</option>
                <option value="CORPORATE">Doanh nghiệp</option>
              </select>
            </div>
          </div>
        </div>
      </div>

      {/* Batch Bar */}
      <div className="bo-card bo-between" style={{ marginBottom: 12 }}>
        <div className="bo-row">
          <input
            type="checkbox"
            checked={selectedIds.length > 0 && selectedIds.length >= pendingSelectable.length && pendingSelectable.length > 0}
            onChange={toggleSelectAll}
            disabled={loading || pendingSelectable.length === 0}
            className="bo-check"
            title="Chọn tất cả hồ sơ chờ duyệt"
          />
          <span className="bo-sub-sm">Đã chọn {selectedIds.length} hồ sơ</span>
          <input
            type="text"
            placeholder="Lý do chung khi từ chối hàng loạt..."
            value={batchReason}
            onChange={(e) => setBatchReason(e.target.value)}
            className="bo-field"
            style={{ maxWidth: 320 }}
          />
        </div>
        <div className="bo-row">
          <button
            disabled={selectedIds.length === 0}
            onClick={() => handleBatch('APPROVE')}
            className="bo-btn is-sm is-ok"
          >
            Chấp nhận ({selectedIds.length})
          </button>
          <button
            disabled={selectedIds.length === 0}
            onClick={() => handleBatch('REJECT')}
            className="bo-btn is-sm is-danger"
          >
            Từ chối ({selectedIds.length})
          </button>
        </div>
      </div>
      {batchMsg && (
        <div className="bo-banner is-ok" style={{ marginBottom: 12 }}>{batchMsg}</div>
      )}
      {error && (
        <div className="bo-banner is-err" style={{ marginBottom: 12 }}>{error}</div>
      )}

      {/* Table */}
      <div style={{ borderRadius: 'var(--radius-xl, 12px)', background: 'var(--surface-card-dark, #1e2329)', border: '1px solid var(--hairline-on-dark, #2b3139)', overflowX: 'auto' }}>
        <table style={{ width: '100%', textAlign: 'left', fontSize: 14, color: 'var(--text-body, #eaecef)', borderCollapse: 'collapse' }}>
          <thead style={{
            background: 'var(--canvas-dark, #0b0e11)',
            fontSize: 12, color: 'var(--text-muted, #707a8a)',
            textTransform: 'uppercase', letterSpacing: '0.5px',
            borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
          }}>
            <tr>
              <th style={tdStyle}>
                <input
                  type="checkbox"
                  checked={selectedIds.length > 0 && pendingSelectable.length > 0 && pendingSelectable.every((c) => selectedIds.includes(c.customer_id))}
                  onChange={toggleSelectAll}
                  disabled={loading || pendingSelectable.length === 0}
                  className="bo-check"
                />
              </th>
              <th style={tdStyle}>Mã Khách Hàng</th>
              <th style={tdStyle}>Tên Khách Hàng</th>
              <th style={tdStyle}>Loại KH</th>
              <th style={tdStyle}>Số Giấy Tờ / MST</th>
              <th style={tdStyle}>Liên hệ</th>
              <th style={tdStyle}>Trạng thái</th>
              <th style={tdStyle}>Maker / Checker</th>
              <th style={{ ...tdStyle, textAlign: 'right' }}>Thao tác</th>
            </tr>
          </thead>
          <tbody className="tabular-nums" style={{ fontFamily: 'var(--font-mono)' }}>
            {loading ? (
              <tr>
                <td colSpan={9} style={{ textAlign: 'center', padding: 32, color: 'var(--text-muted, #707a8a)' }}>
                  Đang tải danh sách khách hàng…
                </td>
              </tr>
            ) : customers.length === 0 ? (
              <tr>
                <td colSpan={9} style={{ textAlign: 'center', padding: 32, color: 'var(--text-muted, #707a8a)' }}>
                  Không tìm thấy hồ sơ khách hàng thỏa mãn điều kiện lọc.
                </td>
              </tr>
            ) : (
              customers.map((c) => (
                <tr key={c.customer_id} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td style={tdStyle}>
                    {(c.status === 'PENDING_KYC' || c.status === 'PENDING') && (
                      <input
                        type="checkbox"
                        checked={selectedIds.includes(c.customer_id)}
                        onChange={() => {
                          if (selectedIds.includes(c.customer_id)) {
                            setSelectedIds(selectedIds.filter((id) => id !== c.customer_id));
                          } else {
                            setSelectedIds([...selectedIds, c.customer_id]);
                          }
                        }}
                        className="bo-check"
                      />
                    )}
                  </td>
                  <td style={{ ...tdStyle, fontWeight: 700, color: 'var(--primary, #fcd535)' }}>{c.customer_code}</td>
                  <td style={{ ...tdStyle, fontWeight: 500, color: 'var(--text-on-dark, #ffffff)' }}>{c.full_name}</td>
                  <td style={{ ...tdStyle, fontSize: 12 }}>
                    {c.customer_type === 'INDIVIDUAL' ? (
                      <span style={pillStyle('rgba(59,130,246,0.12)', 'var(--info, #3b82f6)', 'rgba(59,130,246,0.3)')}>Cá nhân</span>
                    ) : (
                      <span style={pillStyle('rgba(199,125,255,0.12)', 'var(--color-ceiling, #c77dff)', 'rgba(199,125,255,0.3)')}>Doanh nghiệp</span>
                    )}
                  </td>
                  <td style={{ ...tdStyle, color: 'var(--text-body, #eaecef)' }}>{c.id_number}</td>
                  <td style={{ ...tdStyle, fontSize: 12 }}>
                    <div>{c.phone_number}</div>
                    <div style={{ color: 'var(--text-muted, #707a8a)' }}>{c.email}</div>
                  </td>
                  <td style={tdStyle}>{getStatusBadge(c.status)}</td>
                  <td style={{ ...tdStyle, fontSize: 12, color: 'var(--text-muted, #707a8a)' }}>
                    <div>Maker: #{c.maker_id || 'N/A'}</div>
                    <div>Checker: #{c.checker_id || 'Chưa duyệt'}</div>
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'right' }}>
                    <span style={{ display: 'inline-flex', gap: 8 }}>
                      <Link
                        href={`/backoffice/customers/${c.customer_id}`}
                        style={{
                          padding: '4px 10px', fontSize: 12, fontWeight: 600,
                          background: 'var(--surface-elevated-dark, #2b3139)',
                          color: 'var(--text-body, #eaecef)',
                          borderRadius: 'var(--radius-sm, 4px)',
                          border: '1px solid var(--hairline-on-dark, #2b3139)',
                          textDecoration: 'none',
                        }}
                      >
                        Chi tiết
                      </Link>
                      {(c.status === 'PENDING_KYC' || c.status === 'PENDING') && (
                        <>
                          <button
                            onClick={() => handleOpenActionModal(c, 'APPROVE')}
                            style={{
                              padding: '4px 10px', fontSize: 12, fontWeight: 600,
                              background: 'var(--trading-up, #0ecb81)', color: '#ffffff',
                              borderRadius: 'var(--radius-sm, 4px)',
                            }}
                          >
                            Duyệt
                          </button>
                          <button
                            onClick={() => handleOpenActionModal(c, 'REJECT')}
                            style={{
                              padding: '4px 10px', fontSize: 12, fontWeight: 600,
                              background: 'var(--trading-down, #f6465d)', color: '#ffffff',
                              borderRadius: 'var(--radius-sm, 4px)',
                            }}
                          >
                            Từ chối
                          </button>
                        </>
                      )}
                    </span>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {/* Pagination */}
      {meta && totalPages > 1 && (
        <div className="bo-between">
          <span className="bo-sub-sm">
            Hiển thị {customers.length} / {meta.total_records} hồ sơ
          </span>
          <div className="bo-row">
            <button
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              disabled={loading || page <= 1}
              className="bo-btn is-sm is-ghost"
            >
              ← Trang trước
            </button>
            <span className="bo-sub-sm tabular-nums">
              Trang {page} / {totalPages}
            </span>
            <button
              onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
              disabled={loading || page >= totalPages}
              className="bo-btn is-sm is-ghost"
            >
              Trang sau →
            </button>
          </div>
        </div>
      )}

      {/* Maker-Checker & SoD Action Modal */}
      {selectedCust && actionType && (
        <div style={{
          position: 'fixed', inset: 0, zIndex: 50, backgroundColor: 'rgba(0,0,0,0.75)',
          display: 'flex', alignItems: 'center', justifyContent: 'center', padding: 16, overflowY: 'auto',
        }}>
          <div style={{
            background: 'var(--surface-card-dark, #1e2329)',
            border: '1px solid var(--hairline-on-dark, #2b3139)',
            borderRadius: 16, width: '100%', maxWidth: 512, overflow: 'hidden',
          }}>
            <div style={{
              padding: 24, borderBottom: '1px solid var(--hairline-on-dark, #2b3139)',
              display: 'flex', justifyContent: 'space-between', alignItems: 'center',
            }}>
              <h3 style={{ fontSize: 18, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)' }}>
                {actionType === 'APPROVE' ? 'Duyệt Hồ Sơ Khách Hàng (Checker Approval)' : 'Từ Chối Hồ Sơ Khách Hàng'}
              </h3>
              <button onClick={() => setSelectedCust(null)} style={{ background: 'transparent', border: 'none', color: 'var(--text-muted, #707a8a)', cursor: 'pointer', fontSize: 16 }} aria-label="Đóng">
                ✕
              </button>
            </div>

            <div style={{ padding: 24, display: 'flex', flexDirection: 'column', gap: 16 }}>
              <div style={{
                padding: 12, background: 'var(--canvas-dark, #0b0e11)',
                border: '1px solid var(--hairline-on-dark, #2b3139)',
                borderRadius: 'var(--radius-lg, 8px)', fontSize: 12,
                display: 'flex', flexDirection: 'column', gap: 4,
              }}>
                <div>
                  <span style={{ color: 'var(--text-muted, #707a8a)' }}>Khách hàng:</span> <strong style={{ color: 'var(--text-on-dark, #ffffff)' }}>{selectedCust.full_name}</strong>
                </div>
                <div>
                  <span style={{ color: 'var(--text-muted, #707a8a)' }}>Mã lưu ký:</span> <strong style={{ color: 'var(--primary, #fcd535)' }}>{selectedCust.customer_code}</strong>
                </div>
                <div>
                  <span style={{ color: 'var(--text-muted, #707a8a)' }}>Maker tạo hồ sơ:</span> <strong style={{ color: 'var(--text-body, #eaecef)' }}>User #{selectedCust.maker_id}</strong>
                </div>
              </div>

              {/* Simulated Checker Actor Selection to test SoD */}
              <div>
                <label style={{ display: 'block', fontSize: 12, fontWeight: 500, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>Thực hiện bởi Checker (User ID):</label>
                <select
                  value={currentActorID}
                  onChange={(e) => {
                    setCurrentActorID(e.target.value);
                    setErrorMessage('');
                  }}
                  style={{ ...filterInput, width: '100%' }}
                >
                  <option value="1002">User #1002 (Kiểm soát viên hợp lệ)</option>
                  <option value="1001">User #1001 (Kiểm soát viên trùng Maker #1001 - Thử nghiệm SoD Error)</option>
                  <option value="1005">User #1005 (Kiểm soát viên phụ trách)</option>
                </select>
              </div>

              {actionType === 'REJECT' && (
                <div>
                  <label style={{ display: 'block', fontSize: 12, fontWeight: 500, color: 'var(--text-muted, #707a8a)', marginBottom: 4 }}>Lý do từ chối hồ sơ (*):</label>
                  <textarea
                    rows={3}
                    placeholder="Nhập lý do cụ thể (vd: Ảnh giấy tờ bị mờ, Sai số CCCD...)"
                    value={rejectReason}
                    onChange={(e) => setRejectReason(e.target.value)}
                    style={{ ...filterInput, width: '100%', fontFamily: 'inherit', resize: 'vertical' }}
                  />
                </div>
              )}

              {errorMessage && (
                <div style={{
                  padding: 12, background: 'var(--trading-down-bg, rgba(246,70,93,0.12))',
                  border: '1px solid rgba(246,70,93,0.3)',
                  borderRadius: 'var(--radius-lg, 8px)', fontSize: 12, fontWeight: 500,
                  color: 'var(--trading-down, #f6465d)',
                }}>
                  {errorMessage}
                </div>
              )}
            </div>

            <div style={{
              padding: 16, background: 'var(--canvas-dark, #0b0e11)',
              borderTop: '1px solid var(--hairline-on-dark, #2b3139)',
              display: 'flex', justifyContent: 'flex-end', gap: 12,
            }}>
              <button
                onClick={() => setSelectedCust(null)}
                style={{
                  padding: '8px 16px', background: 'var(--surface-elevated-dark, #2b3139)',
                  color: 'var(--text-muted-strong, #929aa5)',
                  fontSize: 14, fontWeight: 600, borderRadius: 'var(--radius-lg, 8px)',
                }}
              >
                Hủy
              </button>
              <button
                onClick={handleConfirmAction}
                style={{
                  padding: '8px 16px', fontSize: 14, fontWeight: 600, color: '#ffffff',
                  borderRadius: 'var(--radius-lg, 8px)',
                  background: actionType === 'APPROVE' ? 'var(--trading-up, #0ecb81)' : 'var(--trading-down, #f6465d)',
                }}
              >
                {actionType === 'APPROVE' ? 'Xác Nhận Duyệt' : 'Xác Nhận Từ Chối'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}