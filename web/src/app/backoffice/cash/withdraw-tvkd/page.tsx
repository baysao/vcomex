'use client';
import CreateTxnForm from '../TxnForm';
export default function WithdrawTVKDPage() {
  return (
    <CreateTxnForm
      title="DT60 - Lập Yêu Cầu Rút Tiền Về TKNH"
      codeLabel="Giao dịch DT60"
      transCode="DT60"
      submitLabel="Gửi Yêu Cầu Rút Tiền Về TKNH (DT60)"
      successTitle="Lập Yêu Cầu DT60 Thành Công"
      successHint="Yêu cầu rút tiền về ngân hàng đã được tạo ở trạng thái chờ duyệt."
      balanceField="tvkd"
    />
  );
}
