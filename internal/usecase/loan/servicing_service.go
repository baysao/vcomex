package loan

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

// ==============================================================================
// Phase 14 - Plan 14-03: ServicingService (Thu hồi vốn vay ký quỹ)
// ==============================================================================
// Vòng đời tiền khép kín ở plan này: giải ngân (14-02) → trả nợ → tất toán.
// Không có đường nào tạo ra số dư âm: mọi điều kiện vượt hạn / thiếu tiền bị từ
// chối TRƯỚC lần ghi đầu tiên.
//
// BA BẤT BIẾN TÁI SỬ DỤNG TỪ 14-02 (KHÔNG phát minh lại):
//   1. Maker-Checker: `rbacGuard.EnforceSoD` — trả `entity.ErrUnauthorizedChecker`
//      VÀ ghi bản ghi SEV-1 vào WORM audit chain. So sánh chuỗi thủ công sẽ mất
//      vết kiểm toán.
//   2. Khóa lạc quan (Rule #3): `UpdateBalanceWithVersion` +
//      `UpdateFacilityWithVersion`.
//   3. `runWithOptimisticRetry` retry TỪNG BƯỚC, không bọc cả hàm (xem (A)).
//
// BA QUYẾT ĐỊNH THỨ TỰ & AN TOÀN (đọc trước khi sửa):
//
//   (A) GHI QUYỀN TRƯỚC, CHUYỂN TIỀN SAU — đảo NGƯỢC thứ tự PLAN liệt kê.
//       PLAN ghi "trừ tiền → ghi DT71 → ghi bút toán → giảm dư nợ", tức tiền trước.
//       Ta làm ngược lại: giảm dư nợ (ghi quyền) TRƯỚC, mới trừ tiền.
//
//       Lý do không phải sở thích mà là khả năng PHÁT HIỆN, kiểm chứng được:
//
//       · Nếu tiền đã trừ mà bước "giảm dư nợ" hỏng → khách mất tiền mà vẫn còn nợ.
//         Đây là hại bên thứ ba, không tự khắc phục được, và KHÔNG bị bất kỳ hàm
//         đối soát nào bắt được: hồ sơ vẫn khớp với sổ cái tín dụng (delta = 0).
//
//       · Nếu dư nợ đã giảm mà bước trừ tiền hỏng → sổ cái tín dượng lệch với
//         dư nợ ghi nhận. `ReconcileLedger` (chính trong file này) BẮT ĐƯỢC, vì
//         outstanding_principal < Σ(DISBURSEMENT) − Σ(REPAYMENT).
//
//       Nói cách khác: chiều đảo ngược biến trạng thái hỏng từ "vô hình" thành
//       "tự báo". Đây cũng là lý do PLAN yêu cầu `ReconcileLedger` trả về giá trị
//       chứ không chỉ trả boolean — cơ sở để UNIFY nghiệm thu EC-2.
//
//   (B) SỔ CÁI TIỀN TÁCH DÒNG DT71 / DT72 Ở CẢ `Repay` LẦN `SettleEarly`.
//       PLAN nói "gộp một dòng ở SettleEarly" — câu đó nói về SỔ CÁI TÍN DỤNG
//       (một bút toán `EARLY_SETTLEMENT`), KHÔNG nói về sổ cái tiền. Ta gộp đúng
//       một bút toán tín dụng, nhưng vẫn tách hai dòng tiền DT71/DT72, vì
//       `DT71` = "trả nợ — gốc" và `DT72` = "trả lãi": dồn lãi vào dòng DT71 sẽ
//       làm sai báo cáo DT. Cùng lý do 14-02 đã loại DT7x khỏi IsDeposit/IsWithdrawal.
//
//   (C) CHỈ `ACTIVE` MỚI ĐƯỢC TRẢ NỢ. Máy trạng thái 14-01 coi `DEFAULTED` là
//       CUỐI CÙNG (`DEFAULTED: {}`), nên hồ sơ nợ xấu không thể chuyển `SETTLED`.
//       Không sửa bảng chuyển trạng thái ở plan này (ngoài phạm vi); thu hồi nợ xấu
//       để cho 14-05 — xem backlog.
// ==============================================================================

// loanRepaymentResource là nhãn tài nguyên dùng cho maker-checker của thao tác
// phục vụ khoản vay. Tách khỏi "loan_facility" (14-02) để vết kiểm toán phân biệt
// được thao tác PHÊ DUYỆT hồ sơ với thao tác THU HỒI khoản vay.
const loanRepaymentResource = "loan_repayment"

// ServicingService điều phối nghiệp vụ thu hồi vốn vay (trả nợ, tất toán sớm,
// tra cứu dư nợ, đối soát sổ cái).
type ServicingService struct {
	facilityRepo   port.LoanFacilityRepository
	loanTxRepo     port.LoanTransactionRepository
	subAccountRepo port.SubAccountRepository
	cashTxRepo     port.CashTransactionRepository
	rbacGuard      *security.RBACGuard
	now            func() time.Time
}

// NewServicingService khởi tạo use case với dependency injection.
//
// LƯU Ý dependency: dùng `SubAccountRepository` + `CashTransactionRepository`
// (không dùng `CashRepository`) — cùng lý do 14-02: `CashRepository.UpdateBalance`
// là đường ghi KHÔNG có khóa lạc quan của Phase 3, dùng vào sẽ vi phạm Rule #3.
//
// PLAN có liệt kê thêm `port.LoanInterestAccrualRepository`; ta CỐ Ý không nhận.
// Không hàm nào ở plan này đọc bản ghi lãi tích lũy (`GetOutstanding` đọc
// `accrued_interest` đã gộp trên hồ sơ, `ReconcileLedger` đọc sổ cái tín dụng).
// Nhận dependency không dùng là mã chết — `loan_interest_accruals` là đầu vào của
// 14-04.
func NewServicingService(
	facilityRepo port.LoanFacilityRepository,
	loanTxRepo port.LoanTransactionRepository,
	subAccountRepo port.SubAccountRepository,
	cashTxRepo port.CashTransactionRepository,
	rbacGuard *security.RBACGuard,
) *ServicingService {
	return &ServicingService{
		facilityRepo:   facilityRepo,
		loanTxRepo:     loanTxRepo,
		subAccountRepo: subAccountRepo,
		cashTxRepo:     cashTxRepo,
		rbacGuard:      rbacGuard,
		now:            time.Now,
	}
}

// RepayInput tham số thu hồi khoản vay (một phần hoặc toàn phần)
type RepayInput struct {
	FacilityID    string
	PrincipalPart decimal.Decimal // Phần gốc muốn trả; 0 = chỉ trả lãi
	InterestPart  decimal.Decimal // Phần lãi muốn trả;  0 = chỉ trả gốc
	TradeDate     time.Time       // Ngày giao dịch; zero = now
	MakerID       string          // Cán bộ lập phiếu thu
	CheckerID     string          // Cán bộ Backoffice duyệt thu (khác MakerID)
}

// RepayResult kết quả thu hồi thành công
type RepayResult struct {
	Facility         *entity.LoanFacility
	CashTransactions []*entity.CashTransaction
	LoanTransactions []*entity.LoanTransaction
	SubAccount       *entity.SubAccount
	PrincipalPaid    decimal.Decimal
	InterestPaid     decimal.Decimal
	TotalPaid        decimal.Decimal
	BalanceBefore    decimal.Decimal // CashBalanceTVKD trước khi trừ
	BalanceAfter     decimal.Decimal // CashBalanceTVKD sau khi trừ
}

// SettleEarlyResult kết quả tất toán sớm
type SettleEarlyResult struct {
	Facility         *entity.LoanFacility
	CashTransactions []*entity.CashTransaction
	LoanTransaction  *entity.LoanTransaction
	SubAccount       *entity.SubAccount
	PrincipalPaid    decimal.Decimal
	InterestPaid     decimal.Decimal
	TotalPaid        decimal.Decimal
	BalanceBefore    decimal.Decimal
	BalanceAfter     decimal.Decimal
}

// Outstanding là ảnh chụp dư nợ tại một thời điểm
type Outstanding struct {
	FacilityID           string
	SubAccountNo         string
	Status               entity.LoanStatus
	ApprovedAmount       decimal.Decimal
	DisbursedAmount      decimal.Decimal
	PrincipalOutstanding decimal.Decimal // Gốc còn lại
	AccruedInterest      decimal.Decimal // Lãi tích lũy chưa trả
	TotalPayable         decimal.Decimal // principal_outstanding + accrued_interest
	DueDate              *time.Time
	DaysPastDue          int // Số ngày trễ; 0 khi chưa/quá hạn
	AsOf                 time.Time
}

// LedgerReconciliation là kết quả đối soát sổ cái tín dụng với dư nợ ghi nhận.
//
// Trả về CẢ HAI vế để test khẳng định bằng GIÁ TRỊ (AC-4), không chỉ `IsBalanced`.
type LedgerReconciliation struct {
	FacilityID           string
	TransactionCount     int
	TotalDisbursed       decimal.Decimal
	TotalPrincipalRepaid decimal.Decimal
	TotalInterestPaid    decimal.Decimal
	ComputedOutstanding  decimal.Decimal // Σ(DISBURSEMENT) − Σ(gốc đã trả)
	RecordedOutstanding  decimal.Decimal // outstanding_principal trên hồ sơ
	OutstandingDelta     decimal.Decimal // Computed − Recorded; 0 = khớp
	RecordedDisbursed    decimal.Decimal // disbursed_amount trên hồ sơ
	DisbursedDelta       decimal.Decimal // TotalDisbursed − RecordedDisbursed
	ChainBreaks          int             // Số bút toán vi phạm chuỗi balance_before/after
	IsBalanced           bool
}

// Repay thu hồi một phần hoặc toàn phần khoản vay (DT71 gốc + DT72 lãi).
//
// Thứ tự theo bất biến (A): GIẢM DƯ NỢ TRƯỚC, TRỪ TIỀN SAU. Mỗi bước có khóa lạc
// quan được retry RIÊNG, và mỗi lần thử đọc lại trạng thái nên không thể vô tình
// trả quá dư nợ khi tranh chấp.
func (s *ServicingService) Repay(ctx context.Context, in RepayInput) (*RepayResult, error) {
	principalPart := in.PrincipalPart
	interestPart := in.InterestPart

	// ── Bước 0: kiểm tra input, KHÔNG ghi gì ─────────────────────────────────
	if in.MakerID == "" {
		return nil, fmt.Errorf("repay facility %s: maker id is required", in.FacilityID)
	}
	if in.CheckerID == "" {
		return nil, fmt.Errorf("repay facility %s: checker id is required", in.FacilityID)
	}
	if principalPart.IsNegative() || interestPart.IsNegative() {
		return nil, fmt.Errorf("%w: principal_part=%s, interest_part=%s (must not be negative)",
			entity.ErrInvalidAmount, principalPart, interestPart)
	}
	total := principalPart.Add(interestPart)
	if !total.IsPositive() {
		return nil, fmt.Errorf("%w: total repaid=%s", entity.ErrInvalidAmount, total)
	}

	// Maker ≠ checker — qua RBACGuard để có vết kiểm toán SEV-1
	if err := s.rbacGuard.EnforceSoD(in.CheckerID, in.MakerID, loanRepaymentResource); err != nil {
		return nil, fmt.Errorf("repay facility %s: %w", in.FacilityID, err)
	}

	tradeDate := in.TradeDate
	if tradeDate.IsZero() {
		tradeDate = s.now()
	}

	// ── Bước 1: tra cứu + kiểm tra toàn vẹn, KHÔNG ghi gì ────────────────────
	facility, err := s.facilityRepo.GetByID(ctx, in.FacilityID)
	if err != nil {
		return nil, fmt.Errorf("lookup loan facility %s: %w", in.FacilityID, err)
	}
	if err := validateRepayable(facility); err != nil {
		return nil, err
	}
	if err := validateRepayParts(facility, principalPart, interestPart); err != nil {
		return nil, err
	}
	if err := s.ensureCashAvailable(ctx, facility.SubAccountNo, total); err != nil {
		return nil, err
	}

	// ── Bước 2: GIẢM DƯ NỢ (ghi quyền trước — bất biến (A)), retry từng bước ──
	// Mỗi lần thử đọc lại hồ sơ và kiểm tra lại trần, nên lần thử hỏng không thể
	// dẫn tới trả quá số nợ còn lại.
	updated, err := runWithOptimisticRetry(func() (*entity.LoanFacility, error) {
		current, err := s.facilityRepo.GetByID(ctx, in.FacilityID)
		if err != nil {
			return nil, err
		}
		if err := validateRepayable(current); err != nil {
			return nil, err
		}
		if err := validateRepayParts(current, principalPart, interestPart); err != nil {
			return nil, err
		}

		expectedVersion := current.VersionID
		outstandingAfter := current.OutstandingPrincipal.Sub(principalPart)
		accruedAfter := current.AccruedInterest.Sub(interestPart)
		current.OutstandingPrincipal = outstandingAfter
		current.AccruedInterest = accruedAfter
		// Tất toán khi KHÔNG còn khoản nào (bất biến AC-2)
		if outstandingAfter.IsZero() && accruedAfter.IsZero() {
			if !current.Status.CanTransitionTo(entity.LoanStatusSettled) {
				return nil, fmt.Errorf("%w: facility %s cannot go %s -> %s",
					entity.ErrInvalidLoanStateTransition, current.FacilityID,
					current.Status, entity.LoanStatusSettled)
			}
			current.Status = entity.LoanStatusSettled
		}
		if err := s.facilityRepo.UpdateFacilityWithVersion(ctx, current, expectedVersion); err != nil {
			return nil, err
		}
		return current, nil
	})
	if err != nil {
		return nil, fmt.Errorf("reduce facility debt %s: %w", in.FacilityID, err)
	}

	// ── Bước 3: TRỪ CashBalanceTVKD qua khóa lạc quan ─────────────────────────
	balances, err := s.debitCashTVKD(ctx, facility.SubAccountNo, total)
	if err != nil {
		// Dư nợ ĐÃ giảm, tiền CHƯA thu. Sự cố sổ sách nội bộ, KHÔNG phải khách mất
		// tiền — `ReconcileLedger` sẽ báo lệch. Operations xử lý, không tự đảo
		// ngược (đảo ngược cũng cần khóa lạc quan). Nêu rõ trạng thái để lỗi dùng
		// được ngay, thay vì một message chung chung.
		return nil, fmt.Errorf("debit sub-account %s for repayment: %w "+
			"(dư nợ %s ĐÃ giảm còn %s nhưng tiền chưa thu — ReconcileLedger sẽ báo lệch, cần xử lý bù)",
			facility.SubAccountNo, err, in.FacilityID, updated.OutstandingPrincipal)
	}
	balanceBefore, balanceAfter := balances[0], balances[1]

	// ── Bước 4: ghi sổ cái tiền DT71 (gốc) và/hoặc DT72 (lãi) ────────────────
	now := s.now()
	var cashTxs []*entity.CashTransaction
	var loanTxs []*entity.LoanTransaction

	// Bút toán GỐC đi trước: nó làm dịch chuyển chuỗi balance_before/balance_after,
	// bút toán LÃI sau giữ nguyên dư nợ. Thứ tự này giữ chuỗi sổ cái liên tục —
	// `ReconcileLedger` kiểm tra đúng bằng chuỗi đó.
	if principalPart.IsPositive() {
		dt71 := s.buildCashTx(facility.SubAccountNo, entity.TransCodeDT71, principalPart,
			balanceBefore, balanceAfter, systemMakerID,
			fmt.Sprintf("Trả nợ vay ký quỹ %s - gốc: %s", in.FacilityID, principalPart), now)
		if err := s.cashTxRepo.Save(ctx, dt71); err != nil {
			return nil, fmt.Errorf("persist cash transaction DT71: %w", err)
		}
		ref := dt71.TransID
		loanTxs = append(loanTxs, &entity.LoanTransaction{
			Amount:         principalPart,
			BalanceBefore:  updated.OutstandingPrincipal.Add(principalPart),
			BalanceAfter:   updated.OutstandingPrincipal,
			InterestAmount: decimal.Zero,
			RefCashTransID: &ref,
			FacilityID:     in.FacilityID,
			SubAccountNo:   facility.SubAccountNo,
			TxType:         entity.LoanTxRepaymentPrincipal,
			TradeDate:      tradeDate,
			MakerID:        in.MakerID,
			CreatedAt:      now,
		})
		cashTxs = append(cashTxs, dt71)
	}

	if interestPart.IsPositive() {
		dt72 := s.buildCashTx(facility.SubAccountNo, entity.TransCodeDT72, interestPart,
			balanceBefore, balanceAfter, systemMakerID,
			fmt.Sprintf("Trả lãi vay ký quỹ %s: %s", in.FacilityID, interestPart), now)
		if err := s.cashTxRepo.Save(ctx, dt72); err != nil {
			return nil, fmt.Errorf("persist cash transaction DT72: %w", err)
		}
		ref := dt72.TransID
		loanTxs = append(loanTxs, &entity.LoanTransaction{
			// Số tiền chính của bút toán LÃI là 0: bút toán này KHÔNG làm dịch
			// chuyển dư nợ gốc, phần tiền nằm ở interest_amount.
			Amount:         decimal.Zero,
			BalanceBefore:  updated.OutstandingPrincipal,
			BalanceAfter:   updated.OutstandingPrincipal,
			InterestAmount: interestPart,
			RefCashTransID: &ref,
			FacilityID:     in.FacilityID,
			SubAccountNo:   facility.SubAccountNo,
			TxType:         entity.LoanTxRepaymentInterest,
			TradeDate:      tradeDate,
			MakerID:        in.MakerID,
			CreatedAt:      now,
		})
		cashTxs = append(cashTxs, dt72)
	}

	// ── Bước 5: ghi sổ cái tín dụng ──────────────────────────────────────────
	for _, loanTx := range loanTxs {
		if err := s.loanTxRepo.Save(ctx, loanTx); err != nil {
			return nil, fmt.Errorf("persist loan transaction: %w", err)
		}
	}

	subAccount, err := s.subAccountRepo.FindBySubAccountNo(ctx, facility.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("reread sub-account %s: %w", facility.SubAccountNo, err)
	}

	return &RepayResult{
		Facility:         updated,
		CashTransactions: cashTxs,
		LoanTransactions: loanTxs,
		SubAccount:       subAccount,
		PrincipalPaid:    principalPart,
		InterestPaid:     interestPart,
		TotalPaid:        total,
		BalanceBefore:    balanceBefore,
		BalanceAfter:     balanceAfter,
	}, nil
}

// SettleEarlyInput tham số tất toán sớm toàn bộ dư nợ
type SettleEarlyInput struct {
	FacilityID string
	TradeDate  time.Time
	MakerID    string
	CheckerID  string
}

// settleAmounts là kết quả của MỘT lần thử xoá dư nợ trong SettleEarly: hồ sơ đã
// ghi kèm hai khoản tiền thực sự bị xoá. Số tiền phải lấy từ đây chứ không từ lần
// đọc ở bước 1, vì giữa hai lần thử dư nợ có thể đã đổi.
type settleAmounts struct {
	facility  *entity.LoanFacility
	principal decimal.Decimal
	interest  decimal.Decimal
}

// SettleEarly tất toán sớm TOÀN BỘ gốc + lãi bằng MỘT bút toán
// `EARLY_SETTLEMENT`, rồi chuyển hồ sơ sang `SETTLED`.
//
// Bất biến (A) áp dụng y hệt `Repay`: giảm dư nợ trước, trừ tiền sau.
func (s *ServicingService) SettleEarly(ctx context.Context, in SettleEarlyInput) (*SettleEarlyResult, error) {
	if in.MakerID == "" {
		return nil, fmt.Errorf("settle facility %s: maker id is required", in.FacilityID)
	}
	if in.CheckerID == "" {
		return nil, fmt.Errorf("settle facility %s: checker id is required", in.FacilityID)
	}
	if err := s.rbacGuard.EnforceSoD(in.CheckerID, in.MakerID, loanRepaymentResource); err != nil {
		return nil, fmt.Errorf("settle facility %s: %w", in.FacilityID, err)
	}

	tradeDate := in.TradeDate
	if tradeDate.IsZero() {
		tradeDate = s.now()
	}

	// ── Bước 1: tra cứu + kiểm tra, KHÔNG ghi gì ─────────────────────────────
	facility, err := s.facilityRepo.GetByID(ctx, in.FacilityID)
	if err != nil {
		return nil, fmt.Errorf("lookup loan facility %s: %w", in.FacilityID, err)
	}
	if err := validateRepayable(facility); err != nil {
		return nil, err
	}
	// SettleEarly luôn trả TOÀN BỘ, nên không nhận tham số số tiền: số tiền lấy từ
	// hồ sơ tại thời điểm giao dịch. Trả cả hai vế nên có thể "tất toán" trên hồ
	// sơ không còn nợ — đó là lỗi dữ liệu, không phải thao tác hợp lệ.
	principalPart := facility.OutstandingPrincipal
	interestPart := facility.AccruedInterest
	total := principalPart.Add(interestPart)
	if !total.IsPositive() {
		return nil, fmt.Errorf("%w: facility %s has nothing to settle (principal=%s, interest=%s)",
			entity.ErrInvalidAmount, in.FacilityID, principalPart, interestPart)
	}
	if err := s.ensureCashAvailable(ctx, facility.SubAccountNo, total); err != nil {
		return nil, err
	}

	// ── Bước 2: xoá sạch dư nợ, chuyển SETTLED, retry từng bước ─────────────
	// Số tiền thu phải BẰNG ĐÚNG số dư đã xoá ở lần thử thành công, nên closure
	// trả về cả hai khoản đã xoá. Nếu 14-04 vừa ghi thêm lãi tích lũy giữa hai
	// lần thử, tất toán vẫn phải xoá hết và thu đúng số đó — không bỏ sót, không
	// thu thừa. (Đối chiếu với `Repay`: ở đó số tiền do người dùng quy định nên
	// dư nợ có thể còn lại.)
	cleared, err := runWithOptimisticRetry(func() (*settleAmounts, error) {
		current, err := s.facilityRepo.GetByID(ctx, in.FacilityID)
		if err != nil {
			return nil, err
		}
		if err := validateRepayable(current); err != nil {
			return nil, err
		}
		out := &settleAmounts{
			facility:  current,
			principal: current.OutstandingPrincipal,
			interest:  current.AccruedInterest,
		}
		if out.principal.Add(out.interest).IsZero() {
			return nil, fmt.Errorf("%w: facility %s has nothing to settle",
				entity.ErrInvalidAmount, current.FacilityID)
		}
		if !current.Status.CanTransitionTo(entity.LoanStatusSettled) {
			return nil, fmt.Errorf("%w: facility %s cannot go %s -> %s",
				entity.ErrInvalidLoanStateTransition, current.FacilityID,
				current.Status, entity.LoanStatusSettled)
		}

		expectedVersion := current.VersionID
		current.OutstandingPrincipal = decimal.Zero
		current.AccruedInterest = decimal.Zero
		current.Status = entity.LoanStatusSettled
		if err := s.facilityRepo.UpdateFacilityWithVersion(ctx, current, expectedVersion); err != nil {
			return nil, err
		}
		return out, nil
	})
	if err != nil {
		return nil, fmt.Errorf("clear facility debt %s: %w", in.FacilityID, err)
	}
	updated := cleared.facility
	principalPart = cleared.principal
	interestPart = cleared.interest
	total = principalPart.Add(interestPart)

	// ── Bước 3: trừ tiền ─────────────────────────────────────────────────────
	balances, err := s.debitCashTVKD(ctx, facility.SubAccountNo, total)
	if err != nil {
		return nil, fmt.Errorf("debit sub-account %s for early settlement: %w", facility.SubAccountNo, err)
	}
	balanceBefore, balanceAfter := balances[0], balances[1]

	// ── Bước 4: sổ cái tiền DT71 (gốc) + DT72 (lãi) — bất biến (B) ───────────
	now := s.now()
	var cashTxs []*entity.CashTransaction
	// Bút toán tín dụng gộp MỘT dòng EARLY_SETTLEMENT, nhưng cột
	// `ref_cash_trans_id` chỉ nhận MỘT giá trị (schema 14-01). Ta trỏ dòng gốc;
	// dòng DT72 đứng độc lập với mã riêng nên báo cáo DT vẫn đúng, và số tiền
	// của nó khớp `interest_amount` của bút toán. Xem backlog 14-03.
	var refCashTransID *int64

	if principalPart.IsPositive() {
		dt71 := s.buildCashTx(facility.SubAccountNo, entity.TransCodeDT71, principalPart,
			balanceBefore, balanceAfter, systemMakerID,
			fmt.Sprintf("Tất toán sớm vay ký quỹ %s - gốc: %s", in.FacilityID, principalPart), now)
		if err := s.cashTxRepo.Save(ctx, dt71); err != nil {
			return nil, fmt.Errorf("persist cash transaction DT71: %w", err)
		}
		ref := dt71.TransID
		refCashTransID = &ref
		cashTxs = append(cashTxs, dt71)
	}
	if interestPart.IsPositive() {
		dt72 := s.buildCashTx(facility.SubAccountNo, entity.TransCodeDT72, interestPart,
			balanceBefore, balanceAfter, systemMakerID,
			fmt.Sprintf("Tất toán sớm vay ký quỹ %s - lãi: %s", in.FacilityID, interestPart), now)
		if err := s.cashTxRepo.Save(ctx, dt72); err != nil {
			return nil, fmt.Errorf("persist cash transaction DT72: %w", err)
		}
		cashTxs = append(cashTxs, dt72)
	}

	// ── Bước 5: MỘT bút toán tín dụng EARLY_SETTLEMENT ──────────────────────
	loanTx := &entity.LoanTransaction{
		Amount:         principalPart,
		BalanceBefore:  principalPart,
		BalanceAfter:   decimal.Zero,
		InterestAmount: interestPart,
		RefCashTransID: refCashTransID,
		FacilityID:     in.FacilityID,
		SubAccountNo:   facility.SubAccountNo,
		TxType:         entity.LoanTxEarlySettlement,
		TradeDate:      tradeDate,
		MakerID:        in.MakerID,
		CreatedAt:      now,
	}
	if err := s.loanTxRepo.Save(ctx, loanTx); err != nil {
		return nil, fmt.Errorf("persist loan transaction: %w", err)
	}

	subAccount, err := s.subAccountRepo.FindBySubAccountNo(ctx, facility.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("reread sub-account %s: %w", facility.SubAccountNo, err)
	}

	return &SettleEarlyResult{
		Facility:         updated,
		CashTransactions: cashTxs,
		LoanTransaction:  loanTx,
		SubAccount:       subAccount,
		PrincipalPaid:    principalPart,
		InterestPaid:     interestPart,
		TotalPaid:        total,
		BalanceBefore:    balanceBefore,
		BalanceAfter:     balanceAfter,
	}, nil
}

// GetOutstanding trả ảnh chụp dư nợ tại `asOf` (zero = now), kèm số ngày trễ.
//
// `asOf` là tham số tường minh thay vì dùng đồng hồ của service: DPD là số đo
// theo NGÀY GIAO DỊCH, và job chạy hằng ngày của 14-05 vốn đã có ngày cần đo.
// Theo đúng tiền lệ `DisburseInput.TradeDate`.
func (s *ServicingService) GetOutstanding(ctx context.Context, facilityID string, asOf time.Time) (*Outstanding, error) {
	facility, err := s.facilityRepo.GetByID(ctx, facilityID)
	if err != nil {
		return nil, fmt.Errorf("lookup loan facility %s: %w", facilityID, err)
	}
	if asOf.IsZero() {
		asOf = s.now()
	}
	return &Outstanding{
		FacilityID:           facility.FacilityID,
		SubAccountNo:         facility.SubAccountNo,
		Status:               facility.Status,
		ApprovedAmount:       facility.ApprovedAmount,
		DisbursedAmount:      facility.DisbursedAmount,
		PrincipalOutstanding: facility.OutstandingPrincipal,
		AccruedInterest:      facility.AccruedInterest,
		TotalPayable:         facility.OutstandingPrincipal.Add(facility.AccruedInterest),
		DueDate:              facility.DueDate,
		DaysPastDue:          daysPastDue(facility, asOf),
		AsOf:                 asOf,
	}, nil
}

// ReconcileLedger đối soát sổ cái tín dụng với dư nợ ghi nhận trên hồ sơ.
//
// Đây là hàm EC-2. Nó trả về CẢ HAI VẾ (ComputedOutstanding / RecordedOutstanding)
// cùng hiệu, để test khẳng định bằng giá trị chứ không phải boolean rỗng.
func (s *ServicingService) ReconcileLedger(ctx context.Context, facilityID string) (*LedgerReconciliation, error) {
	facility, err := s.facilityRepo.GetByID(ctx, facilityID)
	if err != nil {
		return nil, fmt.Errorf("lookup loan facility %s: %w", facilityID, err)
	}
	loanTxs, err := s.loanTxRepo.ListByFacility(ctx, facilityID)
	if err != nil {
		return nil, fmt.Errorf("list loan transactions of facility %s: %w", facilityID, err)
	}

	recon := &LedgerReconciliation{
		FacilityID:          facilityID,
		TransactionCount:    len(loanTxs),
		RecordedOutstanding: facility.OutstandingPrincipal,
		RecordedDisbursed:   facility.DisbursedAmount,
	}

	// `ListByFacility` trả theo LoanTxID tăng dần = thứ tự phát sinh, nên `running`
	// là dư nợ sau mỗi bút toán và chuỗi balance_before/balance_after có thể kiểm
	// từng bước.
	running := decimal.Zero
	for _, tx := range loanTxs {
		if !tx.BalanceBefore.Equal(running) {
			recon.ChainBreaks++
		}
		switch tx.TxType {
		case entity.LoanTxDisbursement:
			recon.TotalDisbursed = recon.TotalDisbursed.Add(tx.Amount)
			running = running.Add(tx.Amount)
		case entity.LoanTxRepaymentPrincipal:
			recon.TotalPrincipalRepaid = recon.TotalPrincipalRepaid.Add(tx.Amount)
			running = running.Sub(tx.Amount)
		case entity.LoanTxEarlySettlement:
			recon.TotalPrincipalRepaid = recon.TotalPrincipalRepaid.Add(tx.Amount)
			recon.TotalInterestPaid = recon.TotalInterestPaid.Add(tx.InterestAmount)
			running = running.Sub(tx.Amount)
		case entity.LoanTxRepaymentInterest:
			// Bút toán lãi: KHÔNG dịch chuyển dư nợ gốc, phần tiền nằm ở
			// interest_amount — vẫn cộng vào số lãi đã trả để đối soát.
			recon.TotalInterestPaid = recon.TotalInterestPaid.Add(tx.InterestAmount)
		}
		if !tx.BalanceAfter.Equal(running) {
			recon.ChainBreaks++
		}
	}

	recon.ComputedOutstanding = running
	recon.OutstandingDelta = recon.ComputedOutstanding.Sub(recon.RecordedOutstanding)
	recon.DisbursedDelta = recon.TotalDisbursed.Sub(recon.RecordedDisbursed)
	recon.IsBalanced = recon.OutstandingDelta.IsZero() && recon.DisbursedDelta.IsZero() && recon.ChainBreaks == 0
	return recon, nil
}

// ── helpers ──────────────────────────────────────────────────────────────────

// validateRepayable kiểm tra hồ sơ có ở trạng thái được phép thu hồi hay không.
//
// CHỈ `ACTIVE`: xem bất biến (C). `SETTLED`/`REJECTED`/`DEFAULTED` đều là trạng
// thái cuối nên `CanTransitionTo(SETTLED)` đã trả false cho chúng; nhưng ta kiểm
// tử tường minh để lỗi trả về nói đúng nguyên nhân.
func validateRepayable(facility *entity.LoanFacility) error {
	if facility.Status.IsTerminal() {
		return fmt.Errorf("%w: facility %s is in terminal state %s",
			entity.ErrInvalidLoanStateTransition, facility.FacilityID, facility.Status)
	}
	if facility.Status != entity.LoanStatusActive {
		return fmt.Errorf("%w: facility %s must be %s to collect, got %s",
			entity.ErrInvalidLoanStateTransition, facility.FacilityID,
			entity.LoanStatusActive, facility.Status)
	}
	return nil
}

// validateRepayParts kiểm tra hai khoản thu không vượt quá phần còn lại (AC-3).
func validateRepayParts(facility *entity.LoanFacility, principalPart, interestPart decimal.Decimal) error {
	if principalPart.GreaterThan(facility.OutstandingPrincipal) {
		return fmt.Errorf("%w: facility %s outstanding_principal=%s, principal_part=%s",
			entity.ErrLoanRepaymentExceedsOutstanding, facility.FacilityID,
			facility.OutstandingPrincipal, principalPart)
	}
	if interestPart.GreaterThan(facility.AccruedInterest) {
		return fmt.Errorf("%w: facility %s accrued_interest=%s, interest_part=%s",
			entity.ErrLoanRepaymentExceedsOutstanding, facility.FacilityID,
			facility.AccruedInterest, interestPart)
	}
	return nil
}

// ensureCashAvailable kiểm tra số dư đủ trước khi ghi bất kỳ thay đổi nào.
func (s *ServicingService) ensureCashAvailable(ctx context.Context, subAccountNo string, total decimal.Decimal) error {
	sub, err := s.subAccountRepo.FindBySubAccountNo(ctx, subAccountNo)
	if err != nil {
		return fmt.Errorf("lookup sub-account %s: %w", subAccountNo, err)
	}
	if sub.CashBalanceTVKD.LessThan(total) {
		return fmt.Errorf("%w: sub-account %s cash_balance_tvkd=%s, required=%s",
			entity.ErrInsufficientBalance, subAccountNo, sub.CashBalanceTVKD, total)
	}
	return nil
}

// debitCashTVKD trừ tiền qua khóa lạc quan, trả về {trước, sau}.
//
// An toàn khi thử lại: mỗi lần thử đọc lại tiểu khoản và `WithdrawTVKD` tự kiểm
// số dư TRƯỚC khi trừ, nên lần thử hỏng không thể trừ hai lần.
func (s *ServicingService) debitCashTVKD(ctx context.Context, subAccountNo string, total decimal.Decimal) ([2]decimal.Decimal, error) {
	return runWithOptimisticRetry(func() ([2]decimal.Decimal, error) {
		var pair [2]decimal.Decimal
		sub, err := s.subAccountRepo.FindBySubAccountNo(ctx, subAccountNo)
		if err != nil {
			return pair, err
		}
		expectedVersion := sub.VersionID
		before := sub.CashBalanceTVKD
		if err := sub.WithdrawTVKD(total); err != nil {
			return pair, err
		}
		if err := s.subAccountRepo.UpdateBalanceWithVersion(ctx, sub, expectedVersion); err != nil {
			return pair, err
		}
		pair[0], pair[1] = before, sub.CashBalanceTVKD
		return pair, nil
	})
}

// buildCashTx dựng một dòng tiền hoàn tất (COMPLETED) — maker là SYSTEM vì
// dòng tiền do hệ thống sinh ra khi thu nợ, cán bộ đã nằm ở loan_transactions.
func (s *ServicingService) buildCashTx(subAccountNo string, code entity.TransCode, amount, before, after decimal.Decimal, makerID, description string, now time.Time) *entity.CashTransaction {
	return &entity.CashTransaction{
		TransID:       nextCashTransID(),
		SubAccountNo:  subAccountNo,
		TransCode:     code,
		Status:        entity.TransStatusCompleted,
		Amount:        amount,
		FeeAmount:     decimal.Zero,
		BeforeBalance: before,
		AfterBalance:  after,
		MakerID:       makerID,
		Description:   description,
		CreatedAt:     now,
	}
}

// daysPastDue tính số ngày trễ theo LỊCH, không theo 24 giờ.
//
// `due_date` lưu kèm giờ (Go sinh bằng `AddDate`), nên nếu trừ thẳng hai mốc
// thời gian thì hợp đồng đến hạn lúc 10:00 mà đo lúc 09:00 hôm sau sẽ ra 0 ngày
// trễ. Ta chuẩn hóa CẢ HAI về 00:00:00 UTC rồi mới lấy hiệu, nên "đúng hạn" luôn
// là 0 ngày trễ và 14-05 nhận được DPD ổn định bất kể giờ giao dịch.
//
// `utcMidnight` là ĐỊNH NGHĨA DÙNG CHUNG với `InterestEngine.DayCount` của 14-04
// (xem `interest_engine.go`) — cùng một quy tắc chuẩn hóa cho lãi lẫn ngày trễ.
func daysPastDue(facility *entity.LoanFacility, asOf time.Time) int {
	if facility.DueDate == nil {
		// Chưa duyệt thì chưa có kỳ hạn — không thể trễ hạn.
		return 0
	}
	// CHỈ coi `SETTLED`/`REJECTED` là "không còn dư nợ" — KHÔNG dùng
	// `IsTerminal()`, vì `IsTerminal()` còn gồm `DEFAULTED` (xem `loan.go:73`).
	// Một khoản vay `DEFAULTED` vẫn CÒN dư nợ và vẫn quá hạn: nếu kẹp ở đây,
	// báo cáo nợ xấu của 14-05 sẽ báo 0 ngày trễ cho đúng những hồ sơ tệ nhất —
	// tệ nhất lại nhìn như tốt nhất. `SETTLED`/`REJECTED` mới thật sự không
	// còn dư nợ nên không có "ngày trễ".
	if facility.Status == entity.LoanStatusSettled || facility.Status == entity.LoanStatusRejected {
		return 0
	}
	due := utcMidnight(*facility.DueDate)
	asOfDay := utcMidnight(asOf)
	if !asOfDay.After(due) {
		return 0
	}
	return int(asOfDay.Sub(due).Hours() / 24)
}
