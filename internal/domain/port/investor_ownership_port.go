package port

import (
	"context"
	"errors"
)

// ---------------------------------------------------------------------------
// 07-17 — InvestorOwnership: trả lời "tiểu khoản này thuộc investor nào".
//
// VÌ SAO CẦN MỘT PORT RIÊNG: `SubAccountRepository.FindBySubAccountNo` chỉ trả
// `entity.SubAccount`, có `CustomerID` + `AccountNumber` nhưng **không** có user id.
// `CustomerRepository` cũng không có method tra ngược. Không tồn tại đường nào trong
// repo trả lời câu hỏi mà guard của nhà đầu tư cần. Nhồi method này vào
// `SubAccountRepository` sẽ ép mọi adapter thêm một method vô nghĩa với phần còn lại
// của nó — nên tách thành port hẹp, đúng khái niệm guard cần.
//
// Đây là bước xác thực **an toàn vốn**: không có nó thì bất kỳ token investor nào
// cũng đặt được lệnh cho tiểu khoản của người khác.
// ---------------------------------------------------------------------------

// Sentinel lỗi. Cố ý TÁCH HAI trường hợp dù handler gộp lại thành một mã lỗi:
//   - `ErrInvestorOwnershipNotFound`: không có tiểu khoản như vậy.
//   - `ErrInvestorOwnershipUnresolved`: tiểu khoản có, nhưng `customers.user_id` NULL
//     ⇒ không xác định được chủ (khách chưa gắn user) — đây là dữ liệu bẩn, KHÁC hẳn
//     "không tồn tại".
//
// Vì sao phải phân biệt ở tầng port mà gộp ở tầng handler: để log nội bộ còn soi
// được, còn client chỉ nhận một mã lỗi chung (chống enumeration — không để lộ
// "tiểu khoản này tồn tại" qua khác biệt mã lỗi).
var (
	ErrInvestorOwnershipNotFound   = errors.New("investor ownership: sub-account not found")
	ErrInvestorOwnershipUnresolved = errors.New("investor ownership: sub-account has no owning user")
)

// InvestorOwnershipRecord là kết quả tra cứu quyền sở hữu của một tiểu khoản.
type InvestorOwnershipRecord struct {
	// UserID là `users.user_id` của chủ tiểu khoản. KHÔNG bao giờ là 0 khi trả về
	// thành công — adapter phải trả `ErrInvestorOwnershipUnresolved` thay vì để 0
	// lọt ra, vì 0 là một user_id hợp lệ của người khác (bẫy 09-25).
	UserID int64
	// CustomerID là mã hồ sơ khách hàng (tiện khi log/đối chiếu, không phải bí mật).
	CustomerID string
	// CallPIN là mật khẩu giao dịch — dùng để so, TUYỆT ĐỐI không log và không đưa
	// vào response. Có thể rỗng (khách không giao dịch qua điện thoại).
	CallPIN string
	// IsCallTrading quyết định CallPIN có bắt buộc hay không (Q5 đã chốt).
	IsCallTrading bool
}

// InvestorOwnershipPort là driven port cho bước xác thực quyền sở hữu.
type InvestorOwnershipPort interface {
	// FindOwnershipBySubAccount trả quyền sở hữu của `subAccountNo`.
	// Không có dòng ⇒ ErrInvestorOwnershipNotFound.
	// Có dòng nhưng `customers.user_id` NULL ⇒ ErrInvestorOwnershipUnresolved.
	FindOwnershipBySubAccount(ctx context.Context, subAccountNo string) (*InvestorOwnershipRecord, error)
}
