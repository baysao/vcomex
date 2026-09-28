'use client';

/**
 * 14-06 — Khoản vay đang chạy (Backoffice): dư nợ, thang quá hạn, trả nợ, tất toán sớm.
 *
 * NGUỒN DỮ LIỆU: `GET /loans/risk/portfolio`, KHÔNG phải `GET /loans?status=ACTIVE`.
 * Lý do: thang quá hạn (DPD) chỉ có trong báo cáo rủi ro. Nếu lấy danh sách
 * `/loans?status=ACTIVE` rồi tự tính DPD ở client thì phải gọi thêm 1 request
 * chi tiết cho TỪNG hồ sơ (N+1) và phải nhân bản lại thang 6 mức của HĐTD sang
 * frontend — chỗ dễ sinh bug khi HĐTD đổi mà UI quên đổi theo.
 *
 * `days_past_due` và `dpd_bucket_label` do server tính (`CreditRiskService` +
 * `DPDBucketRange`); màn hình này KHÔNG hề có bảng thang riêng.
 *
 * PHẠM VI: `ACTIVE` + `DEFAULTED` — đúng phạm vi 14-05 chốt. Hồ sơ `PENDING_APPROVAL`
 * chưa có tiền thật nên không có dư nợ để thu.
 */

import React, { useCallback, useEffect, useState } from 'react';

import { useBackoffice } from '../../context';
import {
  Alert, BTN, Card, CardRow, EmptyRow, INPUT, LoanScreen, Money, Num, Table, Td, Th, Tr,
} from '@/components/backoffice/LoanScreen';
import {
  FacilityRisk, LoanApiError, PortfolioReport, RepaymentResult, loanFetch,
} from '@/lib/loanApi';

type DialogKind = 'repay' | 'settle';

interface DialogState {
  kind: DialogKind;
  principal: string;
  interest: string;
  total: string;
}

export default function ActiveLoansPage() {
  const { currentUserId } = useBackoffice();

  const [report, setReport] = useState<PortfolioReport | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<React.ReactNode>(null);
  const [dialog, setDialog] = useState<{ facilityId: string; state: DialogState } | null>(null);

  const load = useCallback(async () => {
    setError(null);
    try {
      const { data } = await loanFetch<PortfolioReport>('/risk/portfolio');
      setReport(data);
    } catch (e) {
      setError(e instanceof LoanApiError ? `[${e.code}] ${e.message}` : String(e));
      setReport(null);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const open = (f: FacilityRisk, kind: DialogKind) => {
    setNotice(null);
    setError(null);
    setDialog({
      facilityId: f.facility_id,
      state: { kind, principal: f.outstanding_principal, interest: f.accrued_interest, total: f.exposure },
    });
  };

  return (
    <LoanScreen
      title="💳 Khoản Vay Đang Chạy"
      subtitle="Dư nợ gốc, lãi tích lũy, tổng phải trả, thang quá hạn và thao tác thu hồi"
      crumbCurrent="Khoản Vay Đang Chạy"
      actions={<button onClick={() => void load()} style={BTN.ghost}>⟳ Tải lại</button>}
    >
      {error && <Alert kind="error">{error}</Alert>}
      {notice && <Alert kind="ok">{notice}</Alert>}

      <CardRow>
        <Card label="Số hồ sơ đang nợ" value={<Num value={report?.facility_count ?? 0} />} />
        <Card label="Tổng dư nợ gốc" value={<Money value={report?.total_outstanding ?? '0'} />} />
        <Card label="Tổng lãi tích lũy" value={<Money value={report?.total_accrued_interest ?? '0'} color="#fcd535" />} />
        <Card label="Tổng phải thu" value={<Money value={report?.total_exposure ?? '0'} color="#0ecb81" />} />
        <Card
          label="Hồ sơ nợ xấu"
          value={<Num value={report?.bad_debt_count ?? 0} color={report?.bad_debt_count ? '#f6465d' : undefined} />}
        />
      </CardRow>

      <Table>
        <thead>
          <tr>
            <Th>Mã hồ sơ</Th>
            <Th>Tiểu khoản</Th>
            <Th align="right">Gốc còn lại</Th>
            <Th align="right">Lãi tích lũy</Th>
            <Th align="right">Tổng phải trả</Th>
            <Th align="right">Ngày trễ</Th>
            <Th>Bậc quá hạn</Th>
            <Th align="center">Trạng thái</Th>
            <Th align="center">Thao tác</Th>
          </tr>
        </thead>
        <tbody>
          {!report || report.facilities.length === 0 ? (
            <EmptyRow span={9} text="Không có khoản vay nào đang chạy" />
          ) : (
            report.facilities.map((f) => (
              <Tr key={f.facility_id} highlight={f.is_bad_debt}>
                <Td color="#fcd535" weight={700} mono>{f.facility_id}</Td>
                <Td mono>{f.sub_account_no}</Td>
                <Td align="right"><Money value={f.outstanding_principal} /></Td>
                <Td align="right"><Money value={f.accrued_interest} color="#fcd535" /></Td>
                <Td align="right"><Money value={f.exposure} color="#0ecb81" weight={700} /></Td>
                <Td align="right">
                  <Num
                    value={f.days_past_due}
                    weight={f.days_past_due > 0 ? 700 : 400}
                    color={f.days_past_due > 0 ? '#f6465d' : '#848e9c'}
                  />
                </Td>
                <Td color={f.days_past_due > 0 ? '#f6465d' : '#848e9c'}>{f.dpd_bucket_label}</Td>
                <Td align="center">
                  <span style={{
                    background: f.is_bad_debt ? 'rgba(246,70,93,0.15)' : 'rgba(14,203,129,0.15)',
                    color: f.is_bad_debt ? '#f6465d' : '#0ecb81',
                    padding: '2px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                  }}>
                    {f.is_bad_debt ? 'NỢ XẤU' : f.status}
                  </span>
                </Td>
                <Td align="center">
                  <span style={{ display: 'inline-flex', gap: 8 }}>
                    <button onClick={() => open(f, 'repay')} style={BTN.primary}>Trả nợ</button>
                    <button onClick={() => open(f, 'settle')} style={BTN.danger}>Tất toán</button>
                  </span>
                </Td>
              </Tr>
            ))
          )}
        </tbody>
      </Table>

      <p style={{ fontSize: 12, color: '#848e9c', marginTop: 16, lineHeight: 1.7 }}>
        ℹ️ Cột <b>Lãi tích lũy</b> là tổng lãi chưa thu từ đầu đến nay, không phải lãi
        của kỳ hiện tại. Lãi được cộng dồn vào hồ sơ theo lịch chạy
        <code style={{ margin: '0 4px' }}>RunAccrual</code> — hiện chưa có bộ đồng
        hồ gọi job này (xem <code>14-06-SUMMARY.md</code> §5), nên lãi sẽ bằng 0 cho
        tới khi lịch chạy được nối vào.
      </p>

      {dialog && (
        <RepayDialog
          facilityId={dialog.facilityId}
          state={dialog.state}
          userId={currentUserId}
          onClose={() => setDialog(null)}
          onDone={async (res) => {
            const kindLabel = dialog.state.kind === 'repay' ? 'Thu hồi' : 'Tất toán';
            setDialog(null);
            setNotice(
              <>
                ✅ {kindLabel} <b>{res.facility_id}</b>: gốc <Money value={res.principal_paid} /> + lãi{' '}
                <Money value={res.interest_paid} color="#fcd535" />. Số dư khách hàng:{' '}
                <Money value={res.cash_balance_before} /> → <Money value={res.cash_balance_after} />.
                Dư nợ còn lại: <Money value={res.total_payable} color="#0ecb81" weight={700} />.
              </>,
            );
            await load();
          }}
          onError={(msg) => {
            setDialog(null);
            setError(msg);
          }}
        />
      )}
    </LoanScreen>
  );
}

/**
 * `RepayDialog` gộp chung cho trả nợ và tất toán sớm.
 *
 * Ô NHẬP là `<input type="text">` CHỨ KHÔNG PHẢI `type="number"`. Với
 * `type="number"`, trình duyệt tự ép giá trị thành `number` — mất chính xác ở
 * mốc 2^53, tức mất chính xác ở trên 9.000 tỷ, và không kiểm soát được việc
 * người dùng gõ dấu phẩy thập phân kiểu Việt. Ô text giữ nguyên chuỗi, đúng
 * Rule #1.
 *
 * Ô `checker_id` là BẮT BUỘC nhập tay, không điền sẵn. Lý do: `useBackoffice()`
 * chỉ có MỘT người dùng (`user-002` hardcode — sẵn có từ trước 14-06), nên
 * không có "người thứ hai" để mà lấy làm checker. Nếu điền sẵn bằng chính
 * `currentUserId` thì mọi lần bấm đều dính SoD và server trả 422 — màn hình
 * chết. Điền sẵn một hằng số khác thì lại là dữ liệu GIẢ nằm đúng chỗ quy
 * trình SoD sẽ lấy. Ô nhập tay + chặn bằng `disabled` khi trùng người dùng là
 * lựa chọn ít sai nhất: nó nói thẳng với người dùng rằng họ cần nhập ID của
 * người duyệt thật. Chặn thật vẫn nằm ở server (`EnforceSoD` → 422).
 */
function RepayDialog(props: {
  facilityId: string;
  state: DialogState;
  userId: string;
  onClose: () => void;
  onDone: (res: RepaymentResult) => void | Promise<void>;
  onError: (msg: string) => void;
}) {
  const isSettle = props.state.kind === 'settle';
  const [principalPart, setPrincipalPart] = useState(props.state.principal);
  const [interestPart, setInterestPart] = useState(props.state.interest);
  const [checkerId, setCheckerId] = useState('');
  const [saving, setSaving] = useState(false);

  const checkerClashes = checkerId.trim() !== '' && checkerId.trim() === props.userId;
  const canSubmit = checkerId.trim() !== '' && !checkerClashes && !saving;

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      const { data } = await loanFetch<RepaymentResult>(
        `/${props.facilityId}/${isSettle ? 'settle-early' : 'repay'}`,
        {
          method: 'POST',
          userId: props.userId,
          body: isSettle
            ? { maker_id: props.userId, checker_id: checkerId.trim() }
            : {
                principal_part: principalPart.trim(),
                interest_part: interestPart.trim(),
                maker_id: props.userId,
                checker_id: checkerId.trim(),
              },
        },
      );
      await props.onDone(data);
    } catch (err) {
      props.onError(err instanceof LoanApiError ? `[${err.code}] ${err.message}` : String(err));
    } finally {
      setSaving(false);
    }
  };

  return (
    <div style={{
      position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)',
      display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100,
    }}>
      <form onSubmit={submit} style={{
        background: '#1e2329', padding: 24, borderRadius: 8, width: 480,
        border: '1px solid #2b3139',
      }}>
        <h3 style={{ margin: '0 0 4px', color: '#fcd535' }}>
          {isSettle ? 'Tất toán sớm' : 'Thu hồi khoản vay'} — {props.facilityId}
        </h3>
        <p style={{ margin: '0 0 16px', fontSize: 12, color: '#848e9c' }}>
          Tổng phải thu: <Money value={props.state.total} color="#0ecb81" weight={700} />
        </p>

        {isSettle ? (
          <p style={{ fontSize: 13, color: '#eaecef', lineHeight: 1.7 }}>
            Tất toán sớm xoá <b>toàn bộ</b> gốc + lãi trong MỘT bút toán, và chuyển
            hồ sơ sang <code>SETTLED</code>. Không thể chọn lẻ một phần.
          </p>
        ) : (
          <>
            <label style={labelStyle}>Thu gốc (VND) — để trống hoặc 0 nếu chỉ trả lãi</label>
            <input
              type="text" inputMode="decimal" value={principalPart} required
              onChange={(e) => setPrincipalPart(e.target.value)} style={{ ...INPUT, marginBottom: 12 }}
            />
            <label style={labelStyle}>Thu lãi (VND) — để trống hoặc 0 nếu chỉ trả gốc</label>
            <input
              type="text" inputMode="decimal" value={interestPart} required
              onChange={(e) => setInterestPart(e.target.value)} style={INPUT}
            />
          </>
        )}

        <label style={{ ...labelStyle, marginTop: 12 }}>
          ID người duyệt (checker) — bắt buộc, phải KHÁC người đang đăng nhập
        </label>
        <input
          type="text" value={checkerId} required placeholder={`ví dụ: user-003 (không phải ${props.userId})`}
          onChange={(e) => setCheckerId(e.target.value)} style={{ ...INPUT, borderColor: checkerClashes ? '#f6465d' : undefined }}
        />
        {checkerClashes && (
          <p style={{ margin: '6px 0 0', fontSize: 12, color: '#f6465d' }}>
            SoD: không được tự duyệt bút toán của chính mình.
          </p>
        )}

        <p style={{ margin: '10px 0 0', fontSize: 12, color: '#848e9c', lineHeight: 1.6 }}>
          ℹ️ Tiền thu hồi được ghi NỢ trực tiếp vào số dư tiền mặt của khách hàng. Nếu
          số dư không đủ, server trả 422 và giữ nguyên hồ sơ.
        </p>

        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10, marginTop: 20 }}>
          <button type="button" onClick={props.onClose} style={BTN.ghost}>Hủy</button>
          <button type="submit" disabled={!canSubmit} style={{ ...BTN.ok, opacity: canSubmit ? 1 : 0.5 }}>
            {saving ? 'Đang gửi…' : isSettle ? 'Xác nhận tất toán' : 'Xác nhận thu hồi'}
          </button>
        </div>
      </form>
    </div>
  );
}

const labelStyle: React.CSSProperties = {
  display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4,
};
