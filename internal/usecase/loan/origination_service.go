package loan

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

// ==============================================================================
// Phase 14 - Plan 14-02: OriginationService (Vay Ký quỹ tại TVKD)
// ==============================================================================
// Vòng đời: DRAFT → PENDING_APPROVAL → APPROVED → ACTIVE (giải ngân) → ...
//          (REJECTED ở bất kỳ bước nào trước khi giải ngân)
//
// BA BẤT BIẾN TIỀN ĐƯỢC TÁI SỬ DỤNG, KHÔNG PHÁT MINH LẠI:
//   1. Maker-Checker: `rbacGuard.EnforceSoD` (tiền lệ Phase 3-01). Nó trả
//      `entity.ErrUnauthorizedChecker` VÀ ghi bản ghi SEV-1 vào WORM audit chain.
//      So sánh chuỗi thủ công `checkerID != makerID` sẽ MẤT vết kiểm toán.
//   2. Khóa lạc quan (Rule #3): qua `UpdateBalanceWithVersion` và
//      `UpdateFacilityWithVersion` — không đọc-sửa-ghi mù quáng.
//
// BA QUYẾT ĐỊNH THỨ TỪ & AN TOÀN (đọc trước khi sửa):
//
//   (A) RETRY CHỈ BỌC TỪNG BƯỚC KHÓA LẠC QUAN, KHÔNG BỌC CẢ HÀM.
//       Vì sao: `Disburse` cộng tiền ở giữa chuỗi. Nếu bước SAU đó hỏng và ta
//       thử lại TOÀN BỘ hàm, tiền sẽ bị CỘNG HAI LẦN — tạo tiền từ hư ảo.
//       Retry theo từng bước chỉ an toàn vì CẢ HAI repo đều TỪ CHỐI MÀ KHÔNG GHI
//       khi version lệch (`inmemory_account_repo.go:52`, `inmemory_loan_repo.go`
//       `UpdateFacilityWithVersion`): lần thử hỏng ⇒ không đổi state ⇒ đọc lại
//       rồi áp lại là đúng.
//
//   (B) ĐẶT HẠN MỨN TRƯỚC, CỘNG TIỀN SAU.
//       PLAN liệt kê ngược lại. Nếu cộng tiền xong mới bước giữa hỏng, ta có
//       TIỀN THẬT mà không có quyền rút nó — vi phạm nghiêm trọng hơn nhiều so
//       với trường hợp "đã giữ hạn mức nhưng chưa cộng tiền", vốn chỉ cần
//       Operations huỷ giải ngân là xong.
//
//   (C) CHƯA có trần TỔNG HỢP dư nợ theo khách hàng (đã chốt 2026-09-27).
//       Hạn mức thật sự chặn ở `Disburse` theo từng hồ sơ. Xem backlog.
//
// KHÔNG có trần hạn mức vay nào ở đây bị nới: giải ngân vượt
// `approved_amount` bị từ chối và KHÔNG tạo ra thay đổi nào.
// ==============================================================================

const (
	// systemMakerID là maker của các dòng tiền do hệ thống sinh ra (giải ngân),
	// không phải do cán bộ Backoffice lập. Cán bộ đã được ghi ở facility.MakerID.
	systemMakerID = "SYSTEM"

	// maxOptimisticAttempts giới hạn số lần thử khi tranh chấp version.
	// CÓ HẠN MỨC — không lặp vô hạn (Task 1 của PLAN).
	maxOptimisticAttempts = 3

	// optimisticBackoffBase là backoff tuyến tính ngắn cho retry tranh chấp.
	// Cố ý rất nhỏ: đây là xung đột khóa trong bộ nhớ, không phải I/O chờ mạng.
	optimisticBackoffBase = 2 * time.Millisecond
)

// cashTransSeq sinh trans_id cho dòng tiền hệ thống.
// Dùng bộ đếm nguyên tử hạt giống từ UnixNano thay vì time.Now().UnixNano() thuần:
// trong test, nhiều lần ghi liên tiếp có thể rơi vào CÙNG một nanosecond và đè
// lên nhau trong map (InMemoryCashTransactionRepository lấy TransID làm key).
var cashTransSeq atomic.Int64

func init() { cashTransSeq.Store(time.Now().UnixNano()) }

func nextCashTransID() int64 { return cashTransSeq.Add(1) }

// runWithOptimisticRetry thực thi MỘT mutation có khóa lạc quan và thử lại khi
// tranh chấp version. `fn` phải tự đọc lại trạng thái mỗi lần gọi và phải
// AN TOÀN KHI THỬ LẠI — tức là cố ý "fail trước, ghi sau" (xem chú thích (A)).
// Lỗi KHÔNG phải xung đột phiên bản được trả về ngay, không retry.
func runWithOptimisticRetry[T any](fn func() (T, error)) (T, error) {
	var zero T
	var lastErr error
	for attempt := 1; attempt <= maxOptimisticAttempts; attempt++ {
		out, err := fn()
		if err == nil {
			return out, nil
		}
		if !errors.Is(err, entity.ErrOptimisticLockConflict) {
			return zero, err
		}
		lastErr = err
		if attempt < maxOptimisticAttempts {
			time.Sleep(optimisticBackoffBase * time.Duration(attempt))
		}
	}
	return zero, lastErr
}

// OriginationService điều phối nghiệp vụ cấp vay và giải ngân
type OriginationService struct {
	productRepo    port.LoanProductRepository
	facilityRepo   port.LoanFacilityRepository
	loanTxRepo     port.LoanTransactionRepository
	subAccountRepo port.SubAccountRepository
	cashTxRepo     port.CashTransactionRepository
	rbacGuard      *security.RBACGuard
	now            func() time.Time
}

// NewOriginationService khởi tạo use case với dependency injection.
//
// LƯU Ý dependency: dùng `SubAccountRepository` + `CashTransactionRepository`
// (không dùng `CashRepository`). `CashRepository.UpdateBalance` là đường ghi
// KHÔNG có khóa lạc quan của Phase 3; đi qua đó sẽ đọc-sửa-ghi mù quáng và
// có thể cộng tiền hai lần dưới tranh chấp — vi phạm Rule #3.
func NewOriginationService(
	productRepo port.LoanProductRepository,
	facilityRepo port.LoanFacilityRepository,
	loanTxRepo port.LoanTransactionRepository,
	subAccountRepo port.SubAccountRepository,
	cashTxRepo port.CashTransactionRepository,
	rbacGuard *security.RBACGuard,
) *OriginationService {
	return &OriginationService{
		productRepo:    productRepo,
		facilityRepo:   facilityRepo,
		loanTxRepo:     loanTxRepo,
		subAccountRepo: subAccountRepo,
		cashTxRepo:     cashTxRepo,
		rbacGuard:      rbacGuard,
		now:            time.Now,
	}
}

// CreateFacilityInput tham số lập hồ sơ vay
type CreateFacilityInput struct {
	FacilityID   string
	SubAccountNo string
	ProductCode  string
	Amount       decimal.Decimal // Số tiền ĐỀ NGHỊ; cũng là hạn mức của hồ sơ
	MakerID      string
}

// DisburseInput tham số giải ngân
type DisburseInput struct {
	FacilityID string
	Amount     decimal.Decimal
	TradeDate  time.Time
}

// DisburseResult kết quả giải ngân thành công
type DisburseResult struct {
	Facility        *entity.LoanFacility
	CashTransaction *entity.CashTransaction
	LoanTransaction *entity.LoanTransaction
	SubAccount      *entity.SubAccount
	BalanceBefore   decimal.Decimal
	BalanceAfter    decimal.Decimal
}

// CreateFacility lập hồ sơ vay và chuyển sang chờ phê duyệt.
//
// Số tiền đề nghị ĐƯỢC CHỐT THÀNH approved_amount ngay khi lập hồ sơ: mô hình tín
// dụng của phase này là "xin bao nhiêu thì được bao nhiêu" — phê duyệt hoặc từ chối
// trọn hồ sơ, không phê duyệt một phần. Nhờ vậy không cần thêm cột
// requested_amount (migration 000010 đã chốt ở 14-01).
func (s *OriginationService) CreateFacility(ctx context.Context, in CreateFacilityInput) (*entity.LoanFacility, error) {
	if in.FacilityID == "" {
		return nil, fmt.Errorf("%w: facility id is required", entity.ErrLoanFacilityNotFound)
	}
	if in.MakerID == "" {
		return nil, fmt.Errorf("loan facility %s: maker id is required", in.FacilityID)
	}
	if !in.Amount.IsPositive() {
		return nil, fmt.Errorf("%w: amount=%s", entity.ErrInvalidAmount, in.Amount)
	}

	// Sản phẩm vay phải tồn tại và đang ACTIVE
	product, err := s.productRepo.GetByCode(ctx, in.ProductCode)
	if err != nil {
		return nil, fmt.Errorf("lookup loan product %s: %w", in.ProductCode, err)
	}
	if product.Status != "ACTIVE" {
		return nil, fmt.Errorf("%w: product %s has status %q", entity.ErrLoanProductNotActive, product.ProductCode, product.Status)
	}
	if in.Amount.LessThan(product.MinAmount) || in.Amount.GreaterThan(product.MaxAmount) {
		return nil, fmt.Errorf("%w: amount=%s, product %s allows [%s, %s]",
			entity.ErrLoanAmountOutOfRange, in.Amount, product.ProductCode, product.MinAmount, product.MaxAmount)
	}

	// Tiểu khoản phải tồn tại và đang ACTIVE
	subAccount, err := s.subAccountRepo.FindBySubAccountNo(ctx, in.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("lookup sub-account %s: %w", in.SubAccountNo, err)
	}
	if subAccount.Status != "ACTIVE" {
		return nil, fmt.Errorf("%w: sub-account %s has status %q", entity.ErrAccountLocked, in.SubAccountNo, subAccount.Status)
	}

	// DRAFT → PENDING_APPROVAL (đi qua máy trạng thái để không tạo đường lách)
	facility := &entity.LoanFacility{
		ApprovedAmount:       in.Amount,
		DisbursedAmount:      decimal.Zero,
		OutstandingPrincipal: decimal.Zero,
		AccruedInterest:      decimal.Zero,
		FacilityID:           in.FacilityID,
		SubAccountNo:         in.SubAccountNo,
		ProductCode:          product.ProductCode,
		Status:               entity.LoanStatusDraft,
		MakerID:              in.MakerID,
		VersionID:            1,
		CreatedAt:            s.now(),
		UpdatedAt:            s.now(),
	}
	if !facility.Status.CanTransitionTo(entity.LoanStatusPendingApproval) {
		return nil, fmt.Errorf("%w: %s -> %s", entity.ErrInvalidLoanStateTransition,
			entity.LoanStatusDraft, entity.LoanStatusPendingApproval)
	}
	facility.Status = entity.LoanStatusPendingApproval

	// Chặn tạo trùng `facility_id` TRƯỚC khi `Save`.
	//
	// `facility_id` là khóa tự nhiên do CALLER cấp (`loan_facilities.facility_id
	// VARCHAR(64) PRIMARY KEY`, migration 000010 — không có sequence, không có
	// default). `Save` thì GHI ĐÈ bản ghi đang có. Hai điều đó cộng lại: POST
	// trùng `facility_id` sẽ thay thế âm thầm một hồ sơ `ACTIVE` bằng hồ sơ
	// `PENDING_APPROVAL` mới, xoá sạch `disbursed_amount` và dư nợ gốc — mất
	// tiền thật mà không có dấu vết. 14-06 gặp lỗi này khi smoke test HTTP thật
	// (`POST` trùng trả 201 và âm thầm ghi đè), không phải khi đọc test.
	//
	// `GetByID` trả về sentinel thuần khi không có; lỗi KHÁC (hỏng repo) phải
	// nổi lên chứ không được nuốt thành "không trùng".
	switch _, err := s.facilityRepo.GetByID(ctx, in.FacilityID); {
	case err == nil:
		return nil, fmt.Errorf("%w: %s", entity.ErrLoanFacilityExists, in.FacilityID)
	case !errors.Is(err, entity.ErrLoanFacilityNotFound):
		return nil, fmt.Errorf("lookup loan facility %s: %w", in.FacilityID, err)
	}

	if err := s.facilityRepo.Save(ctx, facility); err != nil {
		return nil, fmt.Errorf("save loan facility: %w", err)
	}
	return facility, nil
}

// ApproveFacility phê duyệt hồ sơ vay.
//
// Snapshot được CHỐT TẠI ĐÂY (AC-5) — từ `loan_products` tại thời điểm duyệt:
// đổi cấu hình sản phẩm về sau (lãi suất, cơ số ngày, kỳ hạn) sẽ KHÔNG làm đổi
// hợp đồng vay đã ký. Cùng lúc đó chốt `origination_date` = ngày phê duyệt và
// `due_date` = origination_date + tenor_days, nên kỳ hạn là một cửa sổ duy nhất.
func (s *OriginationService) ApproveFacility(ctx context.Context, facilityID string, checkerID string) error {
	facility, err := s.facilityRepo.GetByID(ctx, facilityID)
	if err != nil {
		return fmt.Errorf("lookup loan facility %s: %w", facilityID, err)
	}

	// Bất biến maker ≠ checker (AC-2) — qua RBACGuard để có vết kiểm toán SEV-1
	if err := s.rbacGuard.EnforceSoD(checkerID, facility.MakerID, "loan_facility"); err != nil {
		return fmt.Errorf("approve facility %s: %w", facilityID, err)
	}

	if !facility.Status.CanTransitionTo(entity.LoanStatusApproved) {
		return fmt.Errorf("%w: facility %s cannot go %s -> %s",
			entity.ErrInvalidLoanStateTransition, facilityID, facility.Status, entity.LoanStatusApproved)
	}

	product, err := s.productRepo.GetByCode(ctx, facility.ProductCode)
	if err != nil {
		return fmt.Errorf("lookup loan product %s: %w", facility.ProductCode, err)
	}

	// Chốt snapshot hợp đồng tại thời điểm duyệt
	rate := product.AnnualRate
	dayCount := product.DayCountBasis
	origination := s.now()
	due := origination.AddDate(0, 0, product.TenorDays)

	facility.Status = entity.LoanStatusApproved
	facility.CheckerID = &checkerID
	facility.RateSnapshot = &rate
	facility.DayCountSnapshot = &dayCount
	facility.OriginationDate = &origination
	facility.DueDate = &due

	if err := s.facilityRepo.UpdateFacilityWithVersion(ctx, facility, facility.VersionID); err != nil {
		return fmt.Errorf("update facility %s: %w", facilityID, err)
	}
	return nil
}

// RejectFacility từ chối hồ sơ vay (cùng bất biến maker ≠ checker).
//
// KHÔNG nhận tham số lý do từ chối: migration 000010 không có cột
// `reject_reason` trên `loan_facilities` (đã chốt ở 14-01), nên lý do sẽ là dữ
// liệu bị vứt bỏ. Ghi vào backlog thay vì thêm cột âm thầm — xem
// 14-02-SUMMARY.md.
func (s *OriginationService) RejectFacility(ctx context.Context, facilityID string, checkerID string) error {
	facility, err := s.facilityRepo.GetByID(ctx, facilityID)
	if err != nil {
		return fmt.Errorf("lookup loan facility %s: %w", facilityID, err)
	}

	if err := s.rbacGuard.EnforceSoD(checkerID, facility.MakerID, "loan_facility"); err != nil {
		return fmt.Errorf("reject facility %s: %w", facilityID, err)
	}

	if facility.Status.IsTerminal() {
		return fmt.Errorf("%w: facility %s already in terminal state %s",
			entity.ErrInvalidLoanStateTransition, facilityID, facility.Status)
	}
	if !facility.Status.CanTransitionTo(entity.LoanStatusRejected) {
		return fmt.Errorf("%w: facility %s cannot go %s -> %s",
			entity.ErrInvalidLoanStateTransition, facilityID, facility.Status, entity.LoanStatusRejected)
	}

	facility.Status = entity.LoanStatusRejected
	facility.CheckerID = &checkerID

	if err := s.facilityRepo.UpdateFacilityWithVersion(ctx, facility, facility.VersionID); err != nil {
		return fmt.Errorf("update facility %s: %w", facilityID, err)
	}
	return nil
}

// Disburse giải ngân: đặt hạn mứn → cộng CashBalanceTVKD → ghi hai sổ cái.
//
// Thứ tự cố ý (xem chú thích (B)): giữ hạn mứn TRƯỚC, cộng tiền SAU. Nếu bước
// cộng tiền hỏng thì chỉ còn "đã giữ hạn mức chưa cộng tiền" — huỷ giải ngân là xong.
// Ngược lại sẽ có tiền thật mà không có quyền rút.
func (s *OriginationService) Disburse(ctx context.Context, in DisburseInput) (*DisburseResult, error) {
	if !in.Amount.IsPositive() {
		return nil, fmt.Errorf("%w: amount=%s", entity.ErrInvalidAmount, in.Amount)
	}

	tradeDate := in.TradeDate
	if tradeDate.IsZero() {
		tradeDate = s.now()
	}

	// ── Bước 1: xác thực trạng thái + hạn mức còn lại (không ghi gì) ──────────
	facility, err := s.facilityRepo.GetByID(ctx, in.FacilityID)
	if err != nil {
		return nil, fmt.Errorf("lookup loan facility %s: %w", in.FacilityID, err)
	}
	if facility.Status != entity.LoanStatusApproved {
		return nil, fmt.Errorf("%w: facility %s must be %s to disburse, got %s",
			entity.ErrInvalidLoanStateTransition, in.FacilityID, entity.LoanStatusApproved, facility.Status)
	}
	remaining := facility.ApprovedAmount.Sub(facility.DisbursedAmount)
	if in.Amount.GreaterThan(remaining) {
		// TỪ CHỐI TRƯỚC KHI GHI BẤT CỨ THỨ GÌ (AC-3)
		return nil, fmt.Errorf("%w: facility %s remaining=%s, requested=%s",
			entity.ErrLoanLimitExceeded, in.FacilityID, remaining, in.Amount)
	}

	// ── Bước 2: ĐẶT HẠN MỨN (APPROVED → ACTIVE), retry theo từng bước ─────────
	// Mỗi lần thử đọc lại hạn mức và kiểm tra lại trần, nên lần thử hỏng không
	// thể tạo ra việc vượt hạn mứn.
	reserved, err := runWithOptimisticRetry(func() (*entity.LoanFacility, error) {
		current, err := s.facilityRepo.GetByID(ctx, in.FacilityID)
		if err != nil {
			return nil, err
		}
		if current.Status != entity.LoanStatusApproved {
			return nil, fmt.Errorf("%w: facility %s must be %s to disburse, got %s",
				entity.ErrInvalidLoanStateTransition, in.FacilityID, entity.LoanStatusApproved, current.Status)
		}
		remain := current.ApprovedAmount.Sub(current.DisbursedAmount)
		if in.Amount.GreaterThan(remain) {
			return nil, fmt.Errorf("%w: facility %s remaining=%s, requested=%s",
				entity.ErrLoanLimitExceeded, in.FacilityID, remain, in.Amount)
		}
		if !current.Status.CanTransitionTo(entity.LoanStatusActive) {
			return nil, fmt.Errorf("%w: facility %s cannot go %s -> %s",
				entity.ErrInvalidLoanStateTransition, in.FacilityID, current.Status, entity.LoanStatusActive)
		}

		expectedVersion := current.VersionID
		current.DisbursedAmount = current.DisbursedAmount.Add(in.Amount)
		current.OutstandingPrincipal = current.OutstandingPrincipal.Add(in.Amount)
		current.Status = entity.LoanStatusActive
		if err := s.facilityRepo.UpdateFacilityWithVersion(ctx, current, expectedVersion); err != nil {
			return nil, err
		}
		return current, nil
	})
	if err != nil {
		return nil, fmt.Errorf("reserve facility limit %s: %w", in.FacilityID, err)
	}

	// ── Bước 3: CỘNG CashBalanceTVKD qua khóa lạc quan ────────────────────────
	// `SubAccount.DepositTVKD` tự tăng VersionID; ta so với version ĐỌC ĐƯỢC.
	balances, err := runWithOptimisticRetry(func() ([2]decimal.Decimal, error) {
		var pair [2]decimal.Decimal
		sub, err := s.subAccountRepo.FindBySubAccountNo(ctx, facility.SubAccountNo)
		if err != nil {
			return pair, err
		}
		expectedVersion := sub.VersionID
		before := sub.CashBalanceTVKD
		if err := sub.DepositTVKD(in.Amount); err != nil {
			return pair, err
		}
		if err := s.subAccountRepo.UpdateBalanceWithVersion(ctx, sub, expectedVersion); err != nil {
			return pair, err
		}
		pair[0], pair[1] = before, sub.CashBalanceTVKD
		return pair, nil
	})
	if err != nil {
		// Tiền CHƯA được cộng. Hạn mứn đã giữ — báo lỗi để Operations xử lý,
		// không tự ý đảo ngược (đảo ngược cũng cần khóa lạc quan).
		return nil, fmt.Errorf("credit sub-account %s: %w", facility.SubAccountNo, err)
	}
	subBefore, subAfter := balances[0], balances[1]

	// ── Bước 4: ghi sổ cái tiền DT70 ──────────────────────────────────────────
	now := s.now()
	cashTx := &entity.CashTransaction{
		TransID:       nextCashTransID(),
		SubAccountNo:  facility.SubAccountNo,
		TransCode:     entity.TransCodeDT70,
		Status:        entity.TransStatusCompleted,
		Amount:        in.Amount,
		FeeAmount:     decimal.Zero,
		BeforeBalance: subBefore,
		AfterBalance:  subAfter,
		MakerID:       systemMakerID,
		Description:   fmt.Sprintf("Giải ngân vay ký quỹ %s: %s", in.FacilityID, in.Amount),
		CreatedAt:     now,
	}
	if err := s.cashTxRepo.Save(ctx, cashTx); err != nil {
		return nil, fmt.Errorf("persist cash transaction DT70: %w", err)
	}

	// ── Bước 5: ghi sổ cái tín dụng, trỏ về dòng tiền DT70 ───────────────────
	// `reserved` là bản hạn mứn ĐÃ giữ ở bước 2, nên outstanding trước = sau - amount.
	refCashTransID := cashTx.TransID
	outstandingAfter := reserved.OutstandingPrincipal
	loanTx := &entity.LoanTransaction{
		Amount:         in.Amount,
		BalanceBefore:  outstandingAfter.Sub(in.Amount),
		BalanceAfter:   outstandingAfter,
		RefCashTransID: &refCashTransID,
		FacilityID:     in.FacilityID,
		SubAccountNo:   facility.SubAccountNo,
		TxType:         entity.LoanTxDisbursement,
		TradeDate:      tradeDate,
		MakerID:        systemMakerID,
		CreatedAt:      now,
	}
	if err := s.loanTxRepo.Save(ctx, loanTx); err != nil {
		return nil, fmt.Errorf("persist loan transaction: %w", err)
	}

	// Đọc lại để trả về trạng thái sau cùng (đã gồm hạn mứn mới giữ)
	subAccount, err := s.subAccountRepo.FindBySubAccountNo(ctx, facility.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("reread sub-account %s: %w", facility.SubAccountNo, err)
	}

	return &DisburseResult{
		Facility:        reserved,
		CashTransaction: cashTx,
		LoanTransaction: loanTx,
		SubAccount:      subAccount,
		BalanceBefore:   subBefore,
		BalanceAfter:    subAfter,
	}, nil
}

// GetFacility trả về hồ sơ vay theo id (tiện ích cho lớp trên)
func (s *OriginationService) GetFacility(ctx context.Context, facilityID string) (*entity.LoanFacility, error) {
	facility, err := s.facilityRepo.GetByID(ctx, facilityID)
	if err != nil {
		return nil, fmt.Errorf("lookup loan facility %s: %w", facilityID, err)
	}
	return facility, nil
}

// ListFacilitiesBySubAccount trả về các hồ sơ vay của một tiểu khoản
func (s *OriginationService) ListFacilitiesBySubAccount(ctx context.Context, subAccountNo string) ([]*entity.LoanFacility, error) {
	facilities, err := s.facilityRepo.FindBySubAccount(ctx, subAccountNo)
	if err != nil {
		return nil, fmt.Errorf("list facilities of sub-account %s: %w", subAccountNo, err)
	}
	return facilities, nil
}

// ListFacilities trả MỌI hồ sơ vay bất kể trạng thái (thêm ở 14-06 cho màn
// hình Backoffice).
//
// Cố ý KHÔNG nhận `page`/`limit`: phân trang là khái niệm vận chuyển (`meta` của
// envelope §1.3), còn tầng use case chỉ nên lo "danh sách có thứ tự ổn định".
// `InMemoryLoanFacilityRepository.ListAll` đã sắp theo FacilityID nên trang 2
// không trùng/mất dòng so với trang 1.
func (s *OriginationService) ListFacilities(ctx context.Context) ([]*entity.LoanFacility, error) {
	facilities, err := s.facilityRepo.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list all loan facilities: %w", err)
	}
	return facilities, nil
}

// ListFacilitiesByStatus lọc theo trạng thái (thêm ở 14-06 cho màn hình
// "Hồ sơ chờ duyệt" / "Khoản vay đang chạy").
//
// VÌ SAO KHÔNG LỌC Ở TẦNG DELIVERY: `meta` của envelope là phân trang PHÍA
// SERVER. Nếu handler lấy trang 2 của danh sách ĐÃ PHÂN TRANG rồi mới lọc
// `PENDING_APPROVAL`, thì trang 2 gần như chắc chắn không còn hồ sơ chờ duyệt
// nào — người dùng thấy danh sách rỗng và tưởng hệ thống hỏng. Lọc phải xảy
// ra TRƯỚC khi cắt trang.
func (s *OriginationService) ListFacilitiesByStatus(ctx context.Context, status entity.LoanStatus) ([]*entity.LoanFacility, error) {
	facilities, err := s.facilityRepo.ListByStatus(ctx, status)
	if err != nil {
		return nil, fmt.Errorf("list loan facilities with status %s: %w", status, err)
	}
	return facilities, nil
}

// ListProducts trả cấu hình tất cả sản phẩm vay (thêm ở 14-06 cho màn hình
// tham số). CHỈ ĐỌC — xem ghi chú về việc thiếu đường ghi ở `loan_handler.go`.
func (s *OriginationService) ListProducts(ctx context.Context) ([]*entity.LoanProduct, error) {
	products, err := s.productRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list loan products: %w", err)
	}
	return products, nil
}
