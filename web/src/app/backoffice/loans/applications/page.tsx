'use client';

/**
 * 14-06 — Hồ sơ vay chờ duyệt (Backoffice).
 *
 * Phạm vi trang này là `PENDING_APPROVAL`. Lọc được đẩy XUỐNG SERVER
 * (`?status=PENDING_APPROVAL`) chứ không lọc ở client: `meta` là phân trang phía
 * server, nếu lấy trang 2 của danh sách đã phân trang rồi mới lọc thì trang 2
 * gần như chắc chắn rỗng và người dùng tưởng hệ thống hỏng.
 *
 * Nút Duyệt chỉ bật khi người đang đăng nhập KHÁC maker của hồ sơ (Rule maker-
 * checker). Đây là chặn ở tầng UI để trải nghiệm dễ chịu — CHẶN THẬT vẫn nằm
 * ở server (`EnforceSoD` trả 422), vì UI không phải hàng rào bảo mật.
 */

import React, { useCallback, useEffect, useState } from 'react';

import { useBackoffice } from '../../context';
import {
  Alert, BTN, EmptyRow, LoanScreen, Money, Num, Table, Td, Th, Tr,
} from '@/components/backoffice/LoanScreen';
import { ApiMeta, Facility, LoanApiError, loanFetch } from '@/lib/loanApi';

const PAGE_SIZE = 20;

export default function LoanApplicationsPage() {
  const { currentUserId } = useBackoffice();

  const [rows, setRows] = useState<Facility[]>([]);
  const [meta, setMeta] = useState<ApiMeta | null>(null);
  const [page, setPage] = useState(1);
  const [busy, setBusy] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const load = useCallback(async (targetPage: number) => {
    setError(null);
    try {
      const { data, meta: m } = await loanFetch<Facility[]>(
        `?status=PENDING_APPROVAL&page=${targetPage}&limit=${PAGE_SIZE}`,
      );
      setRows(data);
      setMeta(m ?? null);
    } catch (e) {
      setError(e instanceof LoanApiError ? `[${e.code}] ${e.message}` : String(e));
      setRows([]);
      setMeta(null);
    }
  }, []);

  useEffect(() => {
    void load(page);
  }, [load, page]);

  /** `act` gọi approve/reject rồi báo lại đúng mã lỗi của server (Rule #5). */
  const act = async (facilityId: string, action: 'approve' | 'reject') => {
    setBusy(facilityId);
    setError(null);
    setNotice(null);
    try {
      await loanFetch<{ facility_id: string; status: string }>(
        `/${facilityId}/${action}`,
        { method: 'POST', body: { checker_id: currentUserId }, userId: currentUserId },
      );
      setNotice(
        action === 'approve'
          ? `✅ Đã phê duyệt hồ sơ ${facilityId}. Bước tiếp theo: giải ngân.`
          : `✅ Đã từ chối hồ sơ ${facilityId}.`,
      );
      await load(page);
    } catch (e) {
      setError(e instanceof LoanApiError ? `[${e.code}] ${e.message}` : String(e));
    } finally {
      setBusy(null);
    }
  };

  const totalPages = meta?.total_pages ?? 0;

  return (
    <LoanScreen
      title="📝 Hồ Sơ Vay Ký Quỹ Chờ Duyệt"
      subtitle={`Maker-checker theo quy định HDSD — người đang đăng nhập: ${currentUserId}`}
      crumbCurrent="Hồ Sơ Vay Ký Quỹ Chờ Duyệt"
      actions={
        <button onClick={() => void load(page)} style={BTN.ghost}>⟳ Tải lại</button>
      }
    >
      {error && <Alert kind="error">{error}</Alert>}
      {notice && <Alert kind="ok">{notice}</Alert>}

      {rows.length > 0 && (
        <p style={{ fontSize: 12, color: '#848e9c', marginTop: 0, marginBottom: 12 }}>
          Không có hồ sơ nào mà bạn có thể tự duyệt — nút Duyệt bị khoá với hồ sơ do
          chính bạn tạo. Đây là chặn ở UI; server vẫn chặn lại và trả 422 nếu vòng qua.
        </p>
      )}

      <Table>
        <thead>
          <tr>
            <Th>Mã hồ sơ</Th>
            <Th>Tiểu khoản</Th>
            <Th>Sản phẩm</Th>
            <Th align="right">Số tiền đề nghị</Th>
            <Th>Maker</Th>
            <Th>Ngày tạo</Th>
            <Th align="center">Thao tác</Th>
          </tr>
        </thead>
        <tbody>
          {rows.length === 0 ? (
            <EmptyRow span={7} text="Không có hồ sơ nào đang chờ duyệt" />
          ) : (
            rows.map((f) => {
              const isOwn = f.maker_id === currentUserId;
              const locked = isOwn || busy === f.facility_id;
              return (
                <Tr key={f.facility_id}>
                  <Td color="#fcd535" weight={700} mono>{f.facility_id}</Td>
                  <Td mono>{f.sub_account_no}</Td>
                  <Td mono>{f.product_code}</Td>
                  <Td align="right"><Money value={f.approved_amount} color="#0ecb81" weight={600} /></Td>
                  <Td mono>{f.maker_id}</Td>
                  <Td color="#848e9c">{f.created_at ? f.created_at.slice(0, 10) : '—'}</Td>
                  <Td align="center">
                    <span style={{ display: 'inline-flex', gap: 8 }}>
                      <button
                        onClick={() => void act(f.facility_id, 'approve')}
                        disabled={locked}
                        title={isOwn ? 'Không thể tự duyệt hồ sơ của mình (SoD)' : undefined}
                        style={{ ...BTN.ok, opacity: locked ? 0.4 : 1, cursor: locked ? 'not-allowed' : 'pointer' }}
                      >
                        {isOwn ? '🔒 Duyệt' : 'Duyệt'}
                      </button>
                      <button
                        onClick={() => void act(f.facility_id, 'reject')}
                        disabled={locked}
                        style={{ ...BTN.danger, opacity: locked ? 0.4 : 1, cursor: locked ? 'not-allowed' : 'pointer' }}
                      >
                        Từ chối
                      </button>
                    </span>
                  </Td>
                </Tr>
              );
            })
          )}
        </tbody>
      </Table>

      <Pager meta={meta} page={page} totalPages={totalPages} onPage={setPage} />

      {meta && meta.total_records > 0 && (
        <p style={{ fontSize: 12, color: '#848e9c', marginTop: 10 }}>
          Hiển thị <Num value={rows.length} /> / <Num value={meta.total_records} /> hồ sơ
          chờ duyệt.
        </p>
      )}
    </LoanScreen>
  );
}

/** `Pager` chỉ hiện khi thực sự có nhiều trang — `total_pages = 0` nghĩa là danh
 *  sách rỗng, vẽ khung phân trang cho trường hợp đó chỉ gây nhầm. */
function Pager(props: {
  meta: ApiMeta | null;
  page: number;
  totalPages: number;
  onPage: (p: number) => void;
}) {
  if (!props.meta || props.totalPages <= 1) return null;
  return (
    <div style={{ display: 'flex', gap: 10, alignItems: 'center', marginTop: 16 }}>
      <button
        onClick={() => props.onPage(props.page - 1)}
        disabled={props.page <= 1}
        style={{ ...BTN.ghost, opacity: props.page <= 1 ? 0.4 : 1 }}
      >
        ← Trang trước
      </button>
      <span style={{ fontSize: 13, color: '#eaecef' }}>
        Trang <Num value={props.page} weight={700} /> / <Num value={props.totalPages} />
      </span>
      <button
        onClick={() => props.onPage(props.page + 1)}
        disabled={props.page >= props.totalPages}
        style={{ ...BTN.ghost, opacity: props.page >= props.totalPages ? 0.4 : 1 }}
      >
        Trang sau →
      </button>
    </div>
  );
}
