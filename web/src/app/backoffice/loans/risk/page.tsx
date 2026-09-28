'use client';

/**
 * 14-06 — Báo cáo rủi ro tín dụng Vay Ký Quỹ (Backoffice).
 *
 * HAI NGUỒN, KHÔNG MỘT:
 *
 *   - `GET /loans/risk/exposure`  → số TỔNG HỢP theo 4 chiều (sản phẩm, tiểu
 *     khoản, trạng thái, bậc quá hạn). Trả `null` cho chiều không có dữ liệu
 *     thay vì trả mảng rỗng — frontend vẽ "chưa có dữ liệu" cho `null` và
 *     "không có gì" cho mảng rỗng, hai thứ khác nhau về mặt nghiệp vụ.
 *   - `GET /loans/risk/portfolio` → danh sách TỪNG hồ sơ để thao tác được
 *     (tìm hồ sơ nợ xấu để xử lý). Aggregate không đủ để làm việc này.
 *
 * Nhãn bậc quá hạn do server sinh (`DPDBucketRange` 14-05) — màn hình này không
 * có bảng thang riêng, để HĐTD đổi thang là UI tự đổi theo.
 *
 * CHƯA HIỂN THỊ ĐƯỢC: `BadDebtReport.UnflaggedDefaulted` (hạn mức `DEFAULTED` mà
 * chưa có bút toán `BAD_DEBT_FLAG`). Không có endpoint chạy `FlagBadDebt` nên
 * không có cách lấy số này từ client — xem `14-06-SUMMARY.md` §5.
 */

import React, { useCallback, useEffect, useState } from 'react';

import {
  Alert, BTN, Card, CardRow, EmptyRow, LoanScreen, Money, Num, Table, Td, Th, Tr,
} from '@/components/backoffice/LoanScreen';
import {
  DpdBucketItem, ExposureItem, ExposureReport, LoanApiError, PortfolioReport, loanFetch, statusColor,
} from '@/lib/loanApi';

type Dimension = {
  key: keyof Pick<ExposureReport, 'by_product' | 'by_sub_account' | 'by_status' | 'by_dpd_bucket'>;
  title: string;
  note: string;
};

const DIMENSIONS: Dimension[] = [
  { key: 'by_product', title: 'Theo sản phẩm vay', note: 'Tổng dư nợ + lãi của từng mã sản phẩm' },
  { key: 'by_sub_account', title: 'Theo tiểu khoản', note: 'Một tiểu khoản vay nhiều khoản sẽ gộp chung' },
  { key: 'by_status', title: 'Theo trạng thái hồ sơ', note: 'Chỉ ACTIVE và DEFAULTED có dư nợ' },
  { key: 'by_dpd_bucket', title: 'Theo bậc quá hạn', note: 'Ngày trễ tính từ hạn trả của từng hồ sơ' },
];

export default function LoanRiskPage() {
  const [exposure, setExposure] = useState<ExposureReport | null>(null);
  const [portfolio, setPortfolio] = useState<PortfolioReport | null>(null);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setError(null);
    // Hai lời gọi song song: chúng độc lập nhau, và nối tiếp sẽ nhân đôi độ trễ
    // cảm nhận của màn hình với dữ liệu tĩnh.
    const [exp, port] = await Promise.allSettled([
      loanFetch<ExposureReport>('/risk/exposure'),
      loanFetch<PortfolioReport>('/risk/portfolio'),
    ]);
    const failed = [exp, port].filter((r) => r.status === 'rejected') as PromiseRejectedResult[];
    if (failed.length > 0) {
      setError(failed.map((f) => (f.reason instanceof LoanApiError ? `[${f.reason.code}] ${f.reason.message}` : String(f.reason))).join(' · '));
    }
    setExposure(exp.status === 'fulfilled' ? exp.value.data : null);
    setPortfolio(port.status === 'fulfilled' ? port.value.data : null);
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <LoanScreen
      title="📉 Rủi Ro Tín Dụng Vay Ký Quỹ"
      crumbCurrent="Rủi Ro Tín Dụng Vay Ký Quỹ"
      subtitle={
        exposure
          ? `Tính đến ${exposure.as_of} — dữ liệu tức thời, chưa gồm lãi tích lũy chưa chạy`
          : 'Tính đến thời điểm truy vấn — dữ liệu tức thời'
      }
      actions={<button onClick={() => void load()} style={BTN.ghost}>⟳ Tải lại</button>}
    >
      {error && <Alert kind="error">{error}</Alert>}

      <CardRow>
        <Card label="Số hồ sơ đang nợ" value={<Num value={exposure?.facility_count ?? 0} />} />
        <Card label="Tổng dư nợ gốc" value={<Money value={exposure?.total_outstanding ?? '0'} />} />
        <Card label="Tổng lãi tích lũy" value={<Money value={exposure?.total_accrued_interest ?? '0'} color="#fcd535" />} />
        <Card label="Tổng phải thu (EPC)" value={<Money value={exposure?.total_exposure ?? '0'} color="#0ecb81" />} />
        <Card
          label="Hồ sơ nợ xấu"
          value={<Num value={portfolio?.bad_debt_count ?? 0} color={portfolio?.bad_debt_count ? '#f6465d' : undefined} />}
        />
      </CardRow>

      {DIMENSIONS.map((dim) => (
        <DimensionTable key={dim.key} dim={dim} report={exposure} />
      ))}

      <h2 style={{ fontSize: 15, color: '#fcd535', margin: '28px 0 4px' }}>
        Rủi ro theo từng hồ sơ
      </h2>
      <p style={{ fontSize: 12, color: '#848e9c', margin: '0 0 12px' }}>
        Hàng có nền đỏ là hồ sơ đã bị gắn cờ nợ xấu. Nhấp “Khoản vay đang chạy” ở
        thanh điều hướng để thu hồi hoặc tất toán.
      </p>

      <Table>
        <thead>
          <tr>
            <Th>Mã hồ sơ</Th>
            <Th>Tiểu khoản</Th>
            <Th>Sản phẩm</Th>
            <Th align="center">Trạng thái</Th>
            <Th align="right">Ngày trễ</Th>
            <Th>Bậc quá hạn</Th>
            <Th align="right">Dư nợ gốc</Th>
            <Th align="right">Lãi tích lũy</Th>
            <Th align="right">Tổng phải thu</Th>
            <Th align="center">Nợ xấu</Th>
          </tr>
        </thead>
        <tbody>
          {!portfolio || portfolio.facilities.length === 0 ? (
            <EmptyRow span={10} text="Không có khoản vay nào đang chạy" />
          ) : (
            portfolio.facilities.map((f) => {
              const c = statusColor(f.status);
              return (
                <Tr key={f.facility_id} highlight={f.is_bad_debt}>
                  <Td color="#fcd535" weight={700} mono>{f.facility_id}</Td>
                  <Td mono>{f.sub_account_no}</Td>
                  <Td mono>{f.product_code}</Td>
                  <Td align="center">
                    <span style={{ background: c.bg, color: c.fg, padding: '2px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600 }}>
                      {f.status}
                    </span>
                  </Td>
                  <Td align="right">
                    <Num
                      value={f.days_past_due}
                      weight={f.days_past_due > 0 ? 700 : 400}
                      color={f.days_past_due > 0 ? '#f6465d' : '#848e9c'}
                    />
                  </Td>
                  <Td color={f.days_past_due > 0 ? '#f6465d' : '#848e9c'}>{f.dpd_bucket_label}</Td>
                  <Td align="right"><Money value={f.outstanding_principal} /></Td>
                  <Td align="right"><Money value={f.accrued_interest} color="#fcd535" /></Td>
                  <Td align="right"><Money value={f.exposure} color="#0ecb81" weight={700} /></Td>
                  <Td align="center" color={f.is_bad_debt ? '#f6465d' : '#848e9c'} weight={700}>
                    {f.is_bad_debt ? '⚠️ CÓ' : '—'}
                  </Td>
                </Tr>
              );
            })
          )}
        </tbody>
      </Table>
    </LoanScreen>
  );
}

/**
 * `DimensionTable` vẽ MỘT chiều phân rã.
 *
 * `null` và `[]` được phân biệt có chủ đích: server trả `null` khi chiều đó
 * không có phần tử nào, còn `[]` không xảy ra với handler hiện tại. Gộp hai
 * thứ thành "không có dữ liệu" thì mất thông tin rằng chiều đã được hỏi và
 * rỗng — khác với chiều bị hỏi hỏng.
 */
function DimensionTable(props: { dim: Dimension; report: ExposureReport | null }) {
  const rows = props.report?.[props.dim.key] ?? null;

  if (props.dim.key === 'by_dpd_bucket') {
    const buckets = (rows ?? []) as DpdBucketItem[];
    return (
      <>
        <DimHeading dim={props.dim} />
        <Table>
          <thead>
            <tr>
              <Th>Bậc</Th>
              <Th>Mô tả</Th>
              <Th align="right">Tổng phải thu</Th>
              <Th align="right">Số hồ sơ</Th>
            </tr>
          </thead>
          <tbody>
            {buckets.length === 0 ? (
              <EmptyRow span={4} text="Chưa có dữ liệu" />
            ) : (
              buckets.map((b) => (
                <Tr key={b.key}>
                  <Td mono weight={700}>{b.key}</Td>
                  <Td>{b.label}</Td>
                  <Td align="right"><Money value={b.value} color="#0ecb81" weight={700} /></Td>
                  <Td align="right"><Num value={b.count} /></Td>
                </Tr>
              ))
            )}
          </tbody>
        </Table>
      </>
    );
  }

  const items = (rows ?? []) as ExposureItem[];
  return (
    <>
      <DimHeading dim={props.dim} />
      <Table>
        <thead>
          <tr>
            <Th>Khoá</Th>
            <Th align="right">Tổng phải thu</Th>
          </tr>
        </thead>
        <tbody>
          {items.length === 0 ? (
            <EmptyRow span={2} text="Chưa có dữ liệu" />
          ) : (
            items.map((it) => (
              <Tr key={it.key}>
                <Td mono weight={600}>{it.key}</Td>
                <Td align="right"><Money value={it.value} color="#0ecb81" /></Td>
              </Tr>
            ))
          )}
        </tbody>
      </Table>
    </>
  );
}

function DimHeading(props: { dim: Dimension }) {
  return (
    <>
      <h2 style={{ fontSize: 15, color: '#fcd535', margin: '24px 0 2px' }}>{props.dim.title}</h2>
      <p style={{ fontSize: 12, color: '#848e9c', margin: '0 0 10px' }}>{props.dim.note}</p>
    </>
  );
}
