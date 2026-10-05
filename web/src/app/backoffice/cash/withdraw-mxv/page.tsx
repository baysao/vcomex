'use client';
import CreateTxnForm from '../TxnForm';
export default function WithdrawMXVPage() {
  return (
    <CreateTxnForm
      title="DT31 - Lập Yêu Cầu Rút Tiền Từ MXV"
      codeLabel="Giao dịch DT31"
      transCode="DT31"
      submitLabel="Gửi Yêu Cầu Rút Tiền MXV (DT31)"
      successTitle="Lập Yêu Cầu DT31 Thành Công"
      successHint="Yêu cầu rút tiền ký quỹ MXV đã được tạo ở trạng thái chờ duyệt."
      balanceField="mxv"
    />
  );
}
