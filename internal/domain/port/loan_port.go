package port

import (
	"context"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

// ==============================================================================
// Phase 14 - Margin Lending (Vay Ký quỹ, EPC-10)
// ==============================================================================
// LƯU Ý: KHÔNG có cổng thanh toán ngân hàng nào ở đây. Khoản trả nợ là BÚT NỘI BỘ
// trên `CashBalanceTVKD` — đi qua `CashRepository`/`SubAccountRepository` hiện có.
// Vì vậy file này KHÔNG cần import `decimal`: mọi số tiền đã nằm trong entity.
// ==============================================================================

// LoanProductRepository định nghĩa Driven Port cho cấu hình sản phẩm vay
type LoanProductRepository interface {
	GetByCode(ctx context.Context, productCode string) (*entity.LoanProduct, error)
	List(ctx context.Context) ([]*entity.LoanProduct, error)
	Save(ctx context.Context, product *entity.LoanProduct) error
}

// LoanFacilityRepository định nghĩa Driven Port cho hồ sơ/hạn mức vay.
//
// UpdateFacilityWithVersion nhận `expectedVersion` TỪ CALLER — repo KHÔNG tự đọc
// version hiện tại rồi ghi, vì làm vậy là mất hẳn ý nghĩa của khóa lạc quan
// (Rule #3): sẽ không bao giờ phát hiện được thay đổi xen kẽ.
type LoanFacilityRepository interface {
	GetByID(ctx context.Context, facilityID string) (*entity.LoanFacility, error)
	FindBySubAccount(ctx context.Context, subAccountNo string) ([]*entity.LoanFacility, error)
	ListByStatus(ctx context.Context, status entity.LoanStatus) ([]*entity.LoanFacility, error)
	Save(ctx context.Context, facility *entity.LoanFacility) error

	// ListAll trả MỌI hồ sơ bất kể trạng thái, sắp theo FacilityID.
	//
	// Thêm ở 14-06: màn hình Backoffice cần danh sách phân trang xuyên trạng
	// thái, mà `ListByStatus` chỉ nhận MỘT trạng thái. Cố gom bằng cách liệt kê
	// 7 trạng thái ở tầng delivery sẽ khiến trạng thái mới thêm vào mà danh
	// sách im lặng bỏ sót — lỗi kiểu "không thấy vì không hỏi" rất khó phát
	// hiện. Khai báo ở port thì thêm trạng thái mới sẽ phải sửa chỗ liệt kê.
	ListAll(ctx context.Context) ([]*entity.LoanFacility, error)

	// UpdateFacilityWithVersion ghi có kiểm tra version. Trả
	// entity.ErrOptimisticLockConflict (bọc %w) khi lệch, và KHÔNG ghi đè bản ghi.
	UpdateFacilityWithVersion(ctx context.Context, facility *entity.LoanFacility, expectedVersion int64) error
}

// LoanTransactionRepository định nghĩa Driven Port cho sổ cái tín dụng
type LoanTransactionRepository interface {
	Save(ctx context.Context, tx *entity.LoanTransaction) error
	FindByID(ctx context.Context, loanTxID int64) (*entity.LoanTransaction, error)
	ListByFacility(ctx context.Context, facilityID string) ([]*entity.LoanTransaction, error)
}

// LoanInterestAccrualRepository định nghĩa Driven Port cho bản ghi lãi tích lũy.
//
// Save phải TỪ CHỐI bản ghi trùng (facility_id, trade_date) — đây là bảo đảm
// idempotency ở tầng ứng dụng, đối ứng với ràng buộc UNIQUE ở tầng schema.
type LoanInterestAccrualRepository interface {
	Save(ctx context.Context, accrual *entity.LoanInterestAccrual) error
	FindByFacilityAndDate(ctx context.Context, facilityID string, tradeDate time.Time) (*entity.LoanInterestAccrual, error)
	ListByFacilityRange(ctx context.Context, facilityID string, from, to time.Time) ([]*entity.LoanInterestAccrual, error)
}
