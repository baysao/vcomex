package port

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

// ---------------------------------------------------------------------------
// 07-18 — phần đọc còn THIẾU cho API nhà đầu tư.
//
// Vì sao tách riêng: `CashTransactionRepository` phục vụ quy trình phê duyệt
// (Save / FindByID / FindPendingApproval) và thiếu hẳn truy vấn liệt kê theo tiểu
// khoản có phân trang. Nhồi vào đó sẽ ép mọi adapter phải mang một phần không liên
// quan tới vai trò phê duyệt.
//
// Phần ĐÃ CÓ SẴN, không viết lại (07-18 khảo sát trực tiếp trên code):
//   - lịch sử đặt lệnh: `OrderRepository.ListOrders` đã có `filter.SubAccountNo` + total
//   - lịch sử khớp lệnh: `OrderRepository.ListMatches(subAccountNo, limit)`
//   - ngân hàng: `CustomerRepository.GetBankAccountsByCustomerID`
// ---------------------------------------------------------------------------

// TradingReadPort là driven port cho báo cáo đọc của nhà đầu tư.
type TradingReadPort interface {
	// ListCashStatements liệt kê sao kê tiền của một tiểu khoản, MỚI NHẤT TRƯỚC.
	// Trả về (dòng, tổng số dòng khớp điều kiện) — tổng đếm RIÊNG khỏi truy vấn dữ
	// liệu, đúng khuôn `OrderRepository.ListOrders`.
	//
	// Tiểu khoản không có dòng nào ⇒ (mảng rỗng, 0, nil), KHÔNG phải lỗi: khách mới
	// mở tài khoản là trường hợp bình thường, không phải sự cố.
	ListCashStatements(ctx context.Context, subAccountNo string, limit, offset int) ([]*entity.CashTransaction, int, error)
}
