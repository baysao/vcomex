'use client';
import CreateTxnForm from '../TxnForm';
export default function DepositMXVPage() {
  return (
    <CreateTxnForm
      title="DT02 - Lập Yêu Cầu Nộp Tiền Lên MXV"
      codeLabel="Giao dịch DT02"
      transCode="DT02"
      submitLabel="Gửi Yêu Cầu Nộp Tiền MXV (DT02)"
      successTitle="Lập Yêu Cầu DT02 Thành Công"
      successHint="Yêu cầu nộp tiền MXV đã được ghi nhận ở trạng thái chờ duyệt."
      balanceField="tvkd"
    />
  );
}
