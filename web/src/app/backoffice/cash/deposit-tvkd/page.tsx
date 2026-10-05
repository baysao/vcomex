'use client';
import CreateTxnForm from '../TxnForm';
export default function DepositTVKDPage() {
  return (
    <CreateTxnForm
      title="DT01 - Nộp Tiền Tại TVKD"
      codeLabel="Giao dịch DT01"
      transCode="DT01"
      submitLabel="Hạch Toán Nộp Tiền (DT01)"
      successTitle="Tạo Giao Dịch DT01 Thành Công"
      successHint="Giao dịch DT01 đã được tạo và hạch toán vào số dư TVKD."
      balanceField="tvkd"
    />
  );
}
