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

	// ErrOrderExpireDateRequired phát sinh khi lệnh GTD thiếu ngày hết hạn (07-15).
	// Không có ngày thì FIX tag 59 không có dữ liệu và lệnh sống vô hạn.
	ErrOrderExpireDateRequired = errors.New("ERR_ORDER_EXPIRE_REQUIRED: Lệnh GTD bắt buộc có ngày hết hạn")

	// ErrOrderExpireDateInPast phát sinh khi ngày hết hạn của lệnh GTD đã qua (07-15)
	ErrOrderExpireDateInPast = errors.New("ERR_ORDER_EXPIRE_PAST: Ngày hết hạn của lệnh GTD phải nằm ở tương lai")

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

	// ── Phase 14: Margin Lending (Vay Ký quỹ, EPC-10) ─────────────────────────

	// ErrLoanProductNotFound phát sinh khi không tìm thấy sản phẩm vay
	ErrLoanProductNotFound = errors.New("loan product not found")

	// ErrLoanFacilityNotFound phát sinh khi không tìm thấy hồ sơ/hạn mức vay
	ErrLoanFacilityNotFound = errors.New("loan facility not found")

	// ErrLoanFacilityExists phát sinh khi tạo hồ sơ vay với `facility_id` đã
	// có sẵn. KHÔNG ghi đè — `LoanFacilityRepository.Save` ghi đè bản ghi đang
	// có, nên tạo trùng sẽ xoá sạch trạng thái giải ngân của một khoản vay đang
	// chạy. 14-06 phát hiện lỗ hổng này khi smoke test HTTP thật; nó chưa từng
	// thấy được trước đó vì chưa tồn tại đường ghi nào nhận `facility_id`.
	ErrLoanFacilityExists = errors.New("loan facility id already exists")

	// ErrLoanTransactionNotFound phát sinh khi không tìm thấy giao dịch tín dụng
	ErrLoanTransactionNotFound = errors.New("loan transaction not found")

	// ErrLoanAccrualNotFound phát sinh khi không tìm thấy bản ghi lãi tích lũy theo ngày
	ErrLoanAccrualNotFound = errors.New("loan interest accrual not found for facility and trade date")

	// ErrLoanAccrualExists phát sinh khi lưu trùng (facility_id, trade_date) — idempotent,
	// KHÔNG ghi đè. Đây là bảo đảm idempotency ở tầng ứng dụng, bổ sung cho ràng buộc
	// UNIQUE ở tầng schema (uq_loan_accrual_facility_date).
	ErrLoanAccrualExists = errors.New("loan interest accrual already exists for facility and trade date")

	// ErrInvalidLoanStateTransition phát sinh khi chuyển trạng thái hồ sơ vay không hợp lệ
	ErrInvalidLoanStateTransition = errors.New("invalid loan facility state transition")

	// ErrInvalidDayCountBasis phát sinh khi cơ số ngày không thuộc 30/360 hoặc ACT/365
	ErrInvalidDayCountBasis = errors.New("invalid loan day count basis: must be 30/360 or ACT/365")

	// ErrInvalidRepaymentMethod phát sinh khi phương thức trả nợ không hợp lệ
	ErrInvalidRepaymentMethod = errors.New("invalid loan repayment method: must be BULLET or AMORTIZING")

	// ErrLoanProductNotActive phát sinh khi sản phẩm vay không ở trạng thái ACTIVE
	ErrLoanProductNotActive = errors.New("loan product is not active")

	// ErrLoanAmountOutOfRange phát sinh khi số tiền vay nằm ngoài [min_amount, max_amount]
	// của sản phẩm vay tương ứng
	ErrLoanAmountOutOfRange = errors.New("loan amount outside product min/max range")

	// ErrLoanLimitExceeded phát sinh khi giải ngân vượt hạn mức được duyệt của hồ sơ
	// (disbursed_amount + amount > approved_amount). CHƯA có trần TỔNG HỢP theo
	// khách hàng — xem backlog 14-02.
	ErrLoanLimitExceeded = errors.New("loan disbursement exceeds approved facility limit")

	// ErrLoanRepaymentExceedsOutstanding phát sinh khi khách trả nhiều hơn phần
	// còn lại: principal_part > outstanding_principal, hoặc
	// interest_part > accrued_interest. Từ chối TRƯỚC khi ghi bất kỳ thay đổi nào
	// nên không thể vô tình xoá sạch nợ.
	ErrLoanRepaymentExceedsOutstanding = errors.New("loan repayment exceeds outstanding principal or accrued interest")

	// ── 14-04: engine lãi & tích lũy ─────────────────────────────────────────

	// ErrInvalidDaysCounted phát sinh khi engine lãi nhận days_counted <= 0.
	// Ngày tính lãi phải là số ngày NGUYÊN DƯƠNG; 0 hoặc âm là lỗi dữ liệu.
	ErrInvalidDaysCounted = errors.New("loan interest: days counted must be strictly positive")

	// ErrInvalidDayCountRange phát sinh khi ngày cuối TRƯỚC ngày đầu — tức
	// chạy tích lũy theo chiều ngược thời gian. Phải chặn ở biên engine để
	// không bao giờ sinh ra số ngày âm.
	ErrInvalidDayCountRange = errors.New("invalid loan day count range: end date is before start date")

	// ErrLoanContractTermsNotSnapshotted phát sinh khi hồ sơ ACTIVE thiếu điều khoản
	// hợp đồng đã chốt (rate_snapshot / day_count_snapshot / origination_date).
	// Job lãi KHÔNG tự đọc lại sản phẩm: nếu sản phẩm đổi lãi suất sau ngày duyệt
	// thì khoản vay cũ phải giữ lãi suất cũ. Thiếu snapshot là hỏng dữ liệu, ta
	// báo lỗi chứ không đoán — đoán ở đây là bịa số tiền.
	ErrLoanContractTermsNotSnapshotted = errors.New("loan facility is missing the contract terms frozen at approval")

	// ── 14-05: quản trị rủi ro tín dụng ───────────────────────────────────────

	// ErrInvalidDaysPastDue phát sinh khi xếp bậc quá hạn mà nhận số ngày trễ
	// ÂM — tức đo trước hạn, là lỗi dữ liệu chứ không phải "đúng hạn". Ta báo
	// lỗi thay vì kẹp về 0, vì "0 ngày trễ" là một khẳng định đúng-sai rõ
	// ràng: kẹp về 0 sẽ giấu hồ sơ hỏng khỏi báo cáo nợ xấu.
	ErrInvalidDaysPastDue = errors.New("days past due must not be negative")

	// ErrLoanDPDBucketUnknown phát sinh khi `DPDBucketOf` trả về một mã bậc
	// không có trong bảng `dpdBucketRanges` (14-05). Chỉ xảy ra nếu ai đó thêm
	// nhánh mới vào hàm mà quên cập nhật bảng — bắt ở đây để lỗi lộ ra ngay
	// thay vì hồ sơ bị gán nhãn rỗng trên màn hình Backoffice.
	ErrLoanDPDBucketUnknown = errors.New("unknown loan dpd bucket")

	// ── 15-01: spread correlation ───────────────────────────────────────────

	// ErrSpreadPairNotFound phát sinh khi không tìm thấy cặp spread.
	ErrSpreadPairNotFound = errors.New("spread pair not found")

	// ErrSpreadPairExists phát sinh khi cặp legs đã có (UNIQUE).
	ErrSpreadPairExists = errors.New("spread pair already exists for legs")

	// ErrInvalidCorrelationRatio phát sinh khi rho ngoài [0,1].
	ErrInvalidCorrelationRatio = errors.New("invalid correlation ratio: must be 0-1")
)
