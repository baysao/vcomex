'use client';

/**
 * 14-06 — Màn hình tham số sản phẩm vay ký quỹ (CHỈ ĐỌC).
 *
 * CỐ Ý KHÔNG CÓ NÚT TẠO/SỬA. Cấu hình sản phẩm vay quyết định lãi suất mà
 * khách hàng được ký, nên đường ghi bắt buộc phải đi qua maker-checker + audit
 * như mọi tham số Backoffice khác. Thêm nút sửa ở đây (hoặc thêm endpoint
 * `POST /loans/products`) mà chưa có SoD sẽ là lỗ hổng: bất kỳ ai đăng nhập
 * cũng đổi được lãi suất. Đường ghi là backlog, xem `14-06-SUMMARY.md` §5.
 *
 * Mọi con số tiền hiển thị bằng `tabular-nums` (Rule #4) qua `<Money>`.
 */

import React, { useCallback, useEffect, useState } from 'react';

import {
  Alert, Card, CardRow, EmptyRow, LoanScreen, Money, Num, Table, Td, Th, Tr,
} from '@/components/backoffice/LoanScreen';
import { LoanApiError, fmtRate, loanFetch, statusColor } from '@/lib/loanApi';

interface ProductRow {
  product_code: string;
  product_name: string;
  annual_rate: string;
  min_amount: string;
  max_amount: string;
  tenor_days: number;
  day_count_basis: string;
  repayment_method: string;
  status: string;
  version_id: number;
}

const DAY_COUNT_LABEL: Record<string, string> = {
  '30/360': '30/360 (ngày lãi theo tháng 30 ngày)',
  'ACT/365': 'ACT/365 (số ngày thực tế / 365)',
};

const REPAYMENT_LABEL: Record<string, string> = {
  BULLET: 'Trả một lần cuối kỳ (BULLET)',
  AMORTIZING: 'Trả dần theo kỳ (AMORTIZING)',
};

export default function LoanProductsPage() {
  const [products, setProducts] = useState<ProductRow[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const { data } = await loanFetch<ProductRow[]>('/products');
      setProducts(data);
    } catch (e) {
      setError(e instanceof LoanApiError ? `[${e.code}] ${e.message}` : String(e));
      setProducts([]);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const activeCount = products.filter((p) => p.status === 'ACTIVE').length;

  return (
    <LoanScreen
      title="🏦 Sản Phẩm Vay Ký Quỹ (EPC-10)"
      subtitle="Cấu hình lãi suất, hạn mức, kỳ hạn và cơ số ngày tính lãi — CHỈ ĐỌC, sửa qua maker-checker"
      crumbParent="Tham số hệ thống"
      crumbCurrent="Sản Phẩm Vay Ký Quỹ (EPC-10)"
      actions={
        <button onClick={() => void load()} style={{
          background: '#2b3139', color: '#eaecef', border: 'none', padding: '8px 16px',
          borderRadius: 4, cursor: 'pointer',
        }}>
          ⟳ Tải lại
        </button>
      }
    >
      {error && <Alert kind="error">{error}</Alert>}

      <CardRow>
        <Card label="Tổng số sản phẩm" value={<Num value={products.length} />} />
        <Card label="Đang áp dụng" value={<Num value={activeCount} color="#0ecb81" />} />
        <Card
          label="Trạng thái tải"
          value={<span style={{ fontSize: 14, color: loading ? '#fcd535' : '#848e9c' }}>{loading ? 'Đang tải…' : 'Sẵn sàng'}</span>}
        />
      </CardRow>

      <Table>
        <thead>
          <tr>
            <Th>Mã</Th>
            <Th>Tên sản phẩm</Th>
            <Th align="right">Lãi suất năm</Th>            <Th align="right">Hạn mức tối thiểu</Th>
            <Th align="right">Hạn mức tối đa</Th>
            <Th align="right">Kỳ hạn (ngày)</Th>
            <Th>Cơ số ngày</Th>
            <Th>Phương thức trả nợ</Th>
            <Th align="center">Trạng thái</Th>
            <Th align="right">Phiên bản</Th>
          </tr>
        </thead>
        <tbody>
          {products.length === 0 ? (
            <EmptyRow span={10} text={loading ? 'Đang tải cấu hình sản phẩm vay…' : 'Chưa có sản phẩm vay nào trong hệ thống'} />
          ) : (
            products.map((p) => {
              const sc = statusColor(p.status);
              return (
                <Tr key={p.product_code}>
                  <Td color="#fcd535" weight={700} mono>{p.product_code}</Td>
                  <Td>{p.product_name}</Td>
                  <Td align="right">
                    <span style={{ fontVariantNumeric: 'tabular-nums', color: '#0ecb81', fontWeight: 600 }}>
                      {fmtRate(p.annual_rate)}
                    </span>
                  </Td>
                  <Td align="right"><Money value={p.min_amount} color="#848e9c" /></Td>
                  <Td align="right"><Money value={p.max_amount} color="#848e9c" /></Td>
                  <Td align="right"><Num value={p.tenor_days} /></Td>
                  <Td color="#848e9c">{DAY_COUNT_LABEL[p.day_count_basis] ?? p.day_count_basis}</Td>
                  <Td color="#848e9c">{REPAYMENT_LABEL[p.repayment_method] ?? p.repayment_method}</Td>
                  <Td align="center">
                    <span style={{ background: sc.bg, color: sc.fg, padding: '2px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600 }}>
                      {p.status}
                    </span>
                  </Td>
                  <Td align="right"><Num value={p.version_id} color="#848e9c" /></Td>
                </Tr>
              );
            })
          )}
        </tbody>
      </Table>

      <p style={{ fontSize: 12, color: '#848e9c', marginTop: 16, lineHeight: 1.7 }}>
        ℹ️ Lãi suất hiển thị ở đây là cấu hình <b>sản phẩm</b>. Khi hồ sơ vay được
        phê duyệt, lãi suất và cơ số ngày được <b>chốt vào hợp đồng</b> (snapshot)
        và không đổi kể từ đó — nên sửa cấu hình sản phẩm không làm thay đổi các
        hợp đồng đang chạy. Xem{' '}
        <a href="/backoffice/loans/active" style={{ color: '#fcd535' }}>Khoản vay đang chạy</a> để
        xem lãi suất đã chốt của từng hồ sơ.
      </p>
    </LoanScreen>
  );
}
