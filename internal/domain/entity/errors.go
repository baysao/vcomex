package entity

import "errors"

// Các lỗi định danh nghiệp vụ Domain (Sentinel Errors)
var (
	// ErrOptimisticLockConflict phát sinh khi version_id không khớp (bị cập nhật bởi tiến trình khác)
	ErrOptimisticLockConflict = errors.New("optimistic lock conflict: sub-account version mismatch")

	// ErrInsufficientBalance phát sinh khi số dư khả dụng không đủ để rút tiền hoặc ký quỹ
	ErrInsufficientBalance = errors.New("insufficient balance for requested financial operation")

	// ErrInvalidAmount phát sinh khi số tiền giao dịch không hợp lệ (<= 0)
	ErrInvalidAmount = errors.New("transaction amount must be strictly positive")

	// ErrAccountLocked phát sinh khi tài khoản/tiểu khoản đang ở trạng thái bị khóa
	ErrAccountLocked = errors.New("account or sub-account is not in active status")

	// ErrInvalidTransCode phát sinh khi mã nghiệp vụ giao dịch tiền không nằm trong quy chuẩn DT/DC
	ErrInvalidTransCode = errors.New("invalid cash transaction code")

	// ErrOrderNotFound phát sinh khi không tìm thấy lệnh trong hệ thống
	ErrOrderNotFound = errors.New("order not found")

	// ErrInvalidOrderPrice phát sinh khi giá lệnh không hợp lệ (<= 0 hoặc sai bước giá)
	ErrInvalidOrderPrice = errors.New("invalid order price: must be strictly positive and align with tick size")

	// ErrInvalidStopPrice phát sinh khi giá dừng (stop_price) không hợp lệ: <= 0, sai quan hệ với
	// giá đặt (STL: Mua price>=stop / Bán price<=stop) hoặc ngược biên độ Giá TT (kiểm tra tại ArmOrder)
	ErrInvalidStopPrice = errors.New("invalid stop price: must be strictly positive and correctly related to order price")

	// ErrInvalidOrderQuantity phát sinh khi khối lượng đặt lệnh <= 0 hoặc vượt trần
	ErrInvalidOrderQuantity = errors.New("invalid order quantity: must be at least 1 lot")

	// ErrInvalidOrderStateTransition phát sinh khi chuyển trạng thái lệnh bất hợp lệ
	ErrInvalidOrderStateTransition = errors.New("invalid order state transition")

	// ErrPreTradeRiskFailed phát sinh khi kiểm tra rủi ro trước giao dịch thất bại (thiếu ký quỹ, vượt hạn mức)
	ErrPreTradeRiskFailed = errors.New("ERR_RISK_001: Ký quỹ khả dụng không đủ để đặt lệnh")

	// ErrPriceOutOfBounds phát sinh khi giá đặt lệnh LO vượt ngoài biên độ trần/sàn
	ErrPriceOutOfBounds = errors.New("ERR_PRICE_OUT_OF_BOUNDS: Giá đặt vượt biên độ trần/sàn")

	// ErrPositionLimitExceeded phát sinh khi khối lượng lệnh làm vượt hạn mức vị thế rổ
	ErrPositionLimitExceeded = errors.New("ERR_LIMIT_EXCEEDED: Vượt hạn mức vị thế rổ tối đa")

	// ErrWithdrawalViolatesMargin phát sinh khi rút tiền vi phạm tỷ lệ ký quỹ an toàn (TC_CASH_003)
	ErrWithdrawalViolatesMargin = errors.New("ERR_CASH_003: Số tiền yêu cầu rút vượt quá hạn mức rút an toàn")

	// ErrUnauthorizedChecker phát sinh khi checker trùng với maker hoặc không đủ thẩm quyền
	ErrUnauthorizedChecker = errors.New("unauthorized checker: maker cannot approve own transaction")

	// ErrTransactionNotFound phát sinh khi không tìm thấy giao dịch tiền
	ErrTransactionNotFound = errors.New("cash transaction not found")

	// ErrInstructionNotFound phát sinh khi không tìm thấy chỉ lệnh ngân hàng
	ErrInstructionNotFound = errors.New("bank instruction not found")

	// ErrInstructionExists phát sinh khi lưu trùng IdempotencyKey — idempotent, không ghi đè
	ErrInstructionExists = errors.New("bank instruction already exists for idempotency key")

	// ErrOptimisticLocking bí danh cho ErrOptimisticLockConflict
	ErrOptimisticLocking = ErrOptimisticLockConflict
)
