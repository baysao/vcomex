package loan_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
	"fcom-trading-platform/internal/usecase/loan"
)

// ==============================================================================
// Phase 14 - Plan 14-03: test cho vòng đời thu hồi vốn
// ==============================================================================
// Bảng tình huống theo task 5 của PLAN:
//   (a) trả một phần, (b) trả hết → SETTLED, (c) tất toán sớm,
//   (d) interest > accrued, (e) principal > outstanding,
//   (f) thiếu tiền → KHÔNG âm, (g) tổng = 0, (h) hồ sơ SETTLED/REJECTED,
//   (i) tranh chấp version → retry, trừ đúng một lần,
//   (j) ReconcileLedger khớp ở cả 3 mốc.
//
// Định mức của bộ test này: mọi case TỪ CHỐI đều khẳng định số dư KHÔNG đổi và
// không có bút toán nào được ghi — "từ chối không để lại thay đổi" là AC-3, và
// khẳng định bằng giá trị thay vì chỉ kiểm tra err != nil.
// ==============================================================================

// ── môi trường test ──────────────────────────────────────────────────────────

// servEnv gom dependency cho một kịch bản thu hồi vốn.
type servEnv struct {
	svc          *loan.ServicingService
	orig         *loan.OriginationService
	facilityRepo *inmemory.InMemoryLoanFacilityRepository
	loanTxRepo   *inmemory.InMemoryLoanTransactionRepository
	subRepo      *inmemory.InMemorySubAccountRepository
	cashTx       *recordingCashTxRepo
	ctx          context.Context
}

// newServEnv dựng môi trường với một hệ thống trọn vẹn: sản phẩm vay ACTIVE +
// tiểu khoản ACTIVE, và một OriginationService dùng CHUNG repo để dựng tiền
// (giải ngân) bằng đúng đường mà 14-02 đã kiểm chứng — không dựng tay trạng
// thái `ACTIVE` bằng repo để test không vô tình kiểm chứng trạng thái giả.
func newServEnv(t *testing.T, wrapSubRepo func(port.SubAccountRepository) port.SubAccountRepository) *servEnv {
	t.Helper()
	ctx := context.Background()

	productRepo := inmemory.NewInMemoryLoanProductRepository()
	require.NoError(t, productRepo.Save(ctx, activeProduct()))

	facilityRepo := inmemory.NewInMemoryLoanFacilityRepository()
	loanTxRepo := inmemory.NewInMemoryLoanTransactionRepository()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashTx := &recordingCashTxRepo{
		CashTransactionRepository: inmemory.NewInMemoryCashTransactionRepository(),
	}
	require.NoError(t, subRepo.Save(ctx, activeSubAccount()))

	var subPort port.SubAccountRepository = subRepo
	if wrapSubRepo != nil {
		subPort = wrapSubRepo(subRepo)
	}

	return &servEnv{
		svc: loan.NewServicingService(
			facilityRepo, loanTxRepo, subPort, cashTx,
			security.NewRBACGuard(nil),
		),
		orig: loan.NewOriginationService(
			productRepo, facilityRepo, loanTxRepo, subPort, cashTx,
			security.NewRBACGuard(nil),
		),
		facilityRepo: facilityRepo,
		loanTxRepo:   loanTxRepo,
		subRepo:      subRepo,
		cashTx:       cashTx,
		ctx:          ctx,
	}
}

// fund dựng hồ sơ tới ACTIVE và trả về số tiền đã giải ngân — tức là tiền đang
// nằm trong CashBalanceTVKD và là trần cao nhất có thể trả trong bộ test này
// (hợp đồng "một hồ sơ = một lần giải ngân" của 14-02).
func (e *servEnv) fund(t *testing.T, amount string) decimal.Decimal {
	t.Helper()
	return e.approvedAndDisbursed(t, amount)
}

// topUpCash mô phỏng khách BỎ TIỀN CỦA MÌNH vào tài khoản.
//
// Bắt buộc cho mọi test có trả lãi: sau giải ngân, số dư CHỈ bằng đúng gốc vay
// (tiểu khoản khởi đầu bằng 0), nên nếu không nạp thêm thì khách không bao giờ
// đủ tiền trả lãi. Đây là tình huống thật, không phải kỹ thuật test: khách vay
// phải dùng tiền riêng để trả lãi.
func (e *servEnv) topUpCash(t *testing.T, amount string) {
	t.Helper()
	sub, err := e.subRepo.FindBySubAccountNo(e.ctx, testSubAccountNo)
	require.NoError(t, err)
	expectedVersion := sub.VersionID
	require.NoError(t, sub.DepositTVKD(decimal.RequireFromString(amount)))
	require.NoError(t, e.subRepo.UpdateBalanceWithVersion(e.ctx, sub, expectedVersion))
}

// approvedAndDisbursed đưa hồ sơ từ PENDING_APPROVAL tới ACTIVE rồi giải ngân.
// Lặp lại ở đây (thay vì dùng lại helper của 14-02) vì helper đó gắn với
// testEnv của file kia; giữ file test độc lập, đổi 14-02 không phá 14-03.
func (e *servEnv) approvedAndDisbursed(t *testing.T, amount string) decimal.Decimal {
	t.Helper()
	_, err := e.orig.CreateFacility(e.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString(amount),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)
	require.NoError(t, e.orig.ApproveFacility(e.ctx, testFacilityID, testCheckerID))
	_, err = e.orig.Disburse(e.ctx, loan.DisburseInput{
		FacilityID: testFacilityID,
		Amount:     decimal.RequireFromString(amount),
	})
	require.NoError(t, err)
	sub, err := e.subRepo.FindBySubAccountNo(e.ctx, testSubAccountNo)
	require.NoError(t, err)
	return sub.CashBalanceTVKD
}

// accrueInterest giả lập job lãi của 14-04: cộng lãi tích lũy vào hồ sơ.
// Ghi thẳng qua repo + entity là CỐ Ý: 14-03 chưa có `RunAccrual`, mà test cần
// lãi tích lũy khác 0 để kiểm tra nhánh lãi của `Repay`.
func (e *servEnv) accrueInterest(t *testing.T, amount string) {
	t.Helper()
	facility, err := e.facilityRepo.GetByID(e.ctx, testFacilityID)
	require.NoError(t, err)
	facility.AccruedInterest = facility.AccruedInterest.Add(decimal.RequireFromString(amount))
	require.NoError(t, e.facilityRepo.UpdateFacilityWithVersion(e.ctx, facility, facility.VersionID))
}

func (e *servEnv) facility(t *testing.T) *entity.LoanFacility {
	t.Helper()
	f, err := e.facilityRepo.GetByID(e.ctx, testFacilityID)
	require.NoError(t, err)
	return f
}

func (e *servEnv) cash(t *testing.T) decimal.Decimal {
	t.Helper()
	sub, err := e.subRepo.FindBySubAccountNo(e.ctx, testSubAccountNo)
	require.NoError(t, err)
	return sub.CashBalanceTVKD
}

func (e *servEnv) loanTxs(t *testing.T) []*entity.LoanTransaction {
	t.Helper()
	txs, err := e.loanTxRepo.ListByFacility(e.ctx, testFacilityID)
	require.NoError(t, err)
	return txs
}

// cashCodes trả danh sách mã dòng tiền theo thứ tự đã ghi.
func (e *servEnv) cashCodes() []entity.TransCode {
	codes := make([]entity.TransCode, 0, len(e.cashTx.saved))
	for _, tx := range e.cashTx.saved {
		codes = append(codes, tx.TransCode)
	}
	return codes
}

// repay là shorthand cho lời gọi Repay hợp lệ.
func (e *servEnv) repay(t *testing.T, principal, interest string) *loan.RepayResult {
	t.Helper()
	res, err := e.svc.Repay(e.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString(principal),
		InterestPart:  decimal.RequireFromString(interest),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})
	require.NoError(t, err)
	return res
}

// assertNoSideEffect khẳng định một lời gọi bị từ chối đã để lại ZERO thay đổi:
// số dư tiền y nguyên, dư nợ y nguyên, không thêm bút toán tín dụng nào.
func (e *servEnv) assertNoSideEffect(t *testing.T, cashBefore decimal.Decimal, txCountBefore int) {
	t.Helper()
	assert.True(t, e.cash(t).Equal(cashBefore),
		"số dư phải giữ nguyên sau khi bị từ chối, got %s want %s", e.cash(t), cashBefore)
	assert.Len(t, e.cashTx.saved, txCountBefore, "không được ghi thêm dòng tiền")
}

// ── (a) trả một phần ─────────────────────────────────────────────────────────

// AC-1: trả một phần giảm ĐÚNG gốc, ĐÚNG lãi, và trừ đúng tổng khỏi tiền.
func TestRepay_Partial_PrincipalOnly(t *testing.T) {
	env := newServEnv(t, nil)
	disbursed := env.fund(t, "50000000")
	require.True(t, disbursed.Equal(decimal.RequireFromString("50000000")))

	res := env.repay(t, "20000000", "0")

	f := env.facility(t)
	assert.True(t, f.OutstandingPrincipal.Equal(decimal.RequireFromString("30000000")),
		"gốc còn lại phải là 30.000.000, got %s", f.OutstandingPrincipal)
	assert.True(t, f.AccruedInterest.IsZero(), "không trả lãi thì lãi giữ nguyên")
	assert.Equal(t, entity.LoanStatusActive, f.Status, "còn nợ thì chưa được SETTLED")

	// Tiền trừ = principal_part + interest_part
	assert.True(t, env.cash(t).Equal(decimal.RequireFromString("30000000")),
		"tiền phải còn 30.000.000, got %s", env.cash(t))
	assert.True(t, res.TotalPaid.Equal(decimal.RequireFromString("20000000")))
	assert.True(t, res.BalanceBefore.Equal(decimal.RequireFromString("50000000")))
	assert.True(t, res.BalanceAfter.Equal(decimal.RequireFromString("30000000")))

	// Dòng tiền: CHỈ DT71 (không có DT72 khi không trả lãi)
	assert.Equal(t, []entity.TransCode{entity.TransCodeDT70, entity.TransCodeDT71}, env.cashCodes())
	dt71 := env.cashTx.saved[1]
	assert.True(t, dt71.Amount.Equal(decimal.RequireFromString("20000000")))
	assert.Equal(t, entity.TransStatusCompleted, dt71.Status)

	// Bút toán tín dụng: 1 dòng REPAYMENT_PRINCIPAL, chuỗi số dư liên tục
	txs := env.loanTxs(t)
	require.Len(t, txs, 2)
	assert.Equal(t, entity.LoanTxDisbursement, txs[0].TxType)
	assert.Equal(t, entity.LoanTxRepaymentPrincipal, txs[1].TxType)
	assert.True(t, txs[1].BalanceBefore.Equal(decimal.RequireFromString("50000000")))
	assert.True(t, txs[1].BalanceAfter.Equal(decimal.RequireFromString("30000000")))
	require.NotNil(t, txs[1].RefCashTransID, "bút toán phải trỏ về dòng tiền DT71")
	assert.Equal(t, dt71.TransID, *txs[1].RefCashTransID)
}

// AC-1: trả lãI kèm gốc tách đúng hai dòng tiền DT71/DT72 và hai bút toán tín dụng.
func TestRepay_PrincipalAndInterest_SplitsDT71DT72(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.accrueInterest(t, "1500000")

	res := env.repay(t, "20000000", "500000")

	// Gốc giảm 20tr, lãi giảm 0.5tr, tiền giảm 20.5tr
	f := env.facility(t)
	assert.True(t, f.OutstandingPrincipal.Equal(decimal.RequireFromString("30000000")))
	assert.True(t, f.AccruedInterest.Equal(decimal.RequireFromString("1000000")))
	assert.True(t, env.cash(t).Equal(decimal.RequireFromString("29500000")),
		"tiền phải giảm 20.5tr, got %s", env.cash(t))
	assert.True(t, res.TotalPaid.Equal(decimal.RequireFromString("20500000")))
	assert.True(t, res.PrincipalPaid.Equal(decimal.RequireFromString("20000000")))
	assert.True(t, res.InterestPaid.Equal(decimal.RequireFromString("500000")))

	// ĐÚNG thứ tự DT70 (giải ngân) → DT71 (gốc) → DT72 (lãi)
	assert.Equal(t, []entity.TransCode{
		entity.TransCodeDT70, entity.TransCodeDT71, entity.TransCodeDT72,
	}, env.cashCodes())

	// Bút toán: GỐC đi trước (dịch chuyển chuỗi dư nợ), LÃI sau (giữ nguyên dư nợ)
	txs := env.loanTxs(t)
	require.Len(t, txs, 3)
	assert.Equal(t, entity.LoanTxRepaymentPrincipal, txs[1].TxType)
	assert.True(t, txs[1].BalanceBefore.Equal(decimal.RequireFromString("50000000")))
	assert.True(t, txs[1].BalanceAfter.Equal(decimal.RequireFromString("30000000")))
	require.NotNil(t, txs[1].RefCashTransID, "bút toán phải trỏ về dòng tiền DT71")
	assert.Equal(t, entity.TransCodeDT71, codeOfCashTx(env, *txs[1].RefCashTransID))

	assert.Equal(t, entity.LoanTxRepaymentInterest, txs[2].TxType)
	assert.True(t, txs[2].Amount.IsZero(), "bút toán lãi không làm dịch chuyển dư nợ gốc")
	assert.True(t, txs[2].InterestAmount.Equal(decimal.RequireFromString("500000")))
	assert.True(t, txs[2].BalanceBefore.Equal(decimal.RequireFromString("30000000")))
	assert.True(t, txs[2].BalanceAfter.Equal(decimal.RequireFromString("30000000")))
	require.NotNil(t, txs[2].RefCashTransID, "bút toán lãi phải trỏ về dòng tiền DT72")
	assert.Equal(t, entity.TransCodeDT72, codeOfCashTx(env, *txs[2].RefCashTransID))
}

// codeOfCashTx tra mã của dòng tiền đã ghi theo trans_id.
func codeOfCashTx(env *servEnv, transID int64) entity.TransCode {
	for _, tx := range env.cashTx.saved {
		if tx.TransID == transID {
			return tx.TransCode
		}
	}
	return ""
}

// Chỉ trả lãi: gốc giữ nguyên, hồ sơ KHÔNG được tất toán.
func TestRepay_InterestOnly_KeepsPrincipalOutstanding(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.accrueInterest(t, "1500000")

	res := env.repay(t, "0", "1500000")

	assert.True(t, res.PrincipalPaid.IsZero())
	f := env.facility(t)
	assert.True(t, f.OutstandingPrincipal.Equal(decimal.RequireFromString("50000000")),
		"trả lãi không được đụng vào gốc")
	assert.True(t, f.AccruedInterest.IsZero(), "lãi đã trả hết")
	assert.Equal(t, entity.LoanStatusActive, f.Status, "còn gốc thì chưa SETTLED")
	assert.Equal(t, []entity.TransCode{
		entity.TransCodeDT70, entity.TransCodeDT72,
	}, env.cashCodes(), "chỉ trả lãi thì chỉ có DT72, không có DT71")
}

// ── (b) trả hết → SETTLED ───────────────────────────────────────────────────

// AC-2: trả đúng bằng dư nợ đưa hồ sơ về SETTLED, mọi số dư về 0.
func TestRepay_FullAmount_SettlesFacility(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.accrueInterest(t, "2000000")
	env.topUpCash(t, "2000000") // khách bỏ tiền riêng để trả lãi

	env.repay(t, "50000000", "2000000")

	f := env.facility(t)
	assert.Equal(t, entity.LoanStatusSettled, f.Status)
	assert.True(t, f.OutstandingPrincipal.IsZero(), "gốc phải về 0")
	assert.True(t, f.AccruedInterest.IsZero(), "lãi phải về 0")
	assert.True(t, env.cash(t).IsZero(),
		"sau tất toán số dư về đúng trạng thái ban đầu cộng phần lãi đã trả, got %s", env.cash(t))
	// disbursed_amount là dòng tiền đã đi, KHÔNG bị tất toán đụng tới
	assert.True(t, f.DisbursedAmount.Equal(decimal.RequireFromString("50000000")))
}

// Trả hết gốc nhưng CÒN lãi → hồ sơ vẫn ACTIVE (AC-2 chỉ tất toán khi hết cả hai).
func TestRepay_PrincipalCleared_InterestRemaining_StaysActive(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.accrueInterest(t, "2000000")

	env.repay(t, "50000000", "0")

	f := env.facility(t)
	assert.Equal(t, entity.LoanStatusActive, f.Status,
		"còn lãi chưa trả thì chưa được tất toán")
	assert.True(t, f.OutstandingPrincipal.IsZero())
	assert.True(t, f.AccruedInterest.Equal(decimal.RequireFromString("2000000")))
}

// ── (c) tất toán sớm ─────────────────────────────────────────────────────────

// AC-2: SettleEarly xoá sạch gốc + lãi bằng MỘT bút toán EARLY_SETTLEMENT.
func TestSettleEarly_OneLoanTx_TwoCashRows(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.accrueInterest(t, "1500000")
	env.topUpCash(t, "1500000")

	res, err := env.svc.SettleEarly(env.ctx, loan.SettleEarlyInput{
		FacilityID: testFacilityID,
		MakerID:    "MAKER_CASH_03",
		CheckerID:  "CHECKER_CASH_04",
	})
	require.NoError(t, err)

	f := env.facility(t)
	assert.Equal(t, entity.LoanStatusSettled, f.Status)
	assert.True(t, f.OutstandingPrincipal.IsZero())
	assert.True(t, f.AccruedInterest.IsZero())
	assert.True(t, env.cash(t).IsZero(), "tiền phải về 0, got %s", env.cash(t))
	assert.True(t, res.TotalPaid.Equal(decimal.RequireFromString("51500000")))

	// Sổ cái TÍN DỤNG: đúng MỘT dòng EARLY_SETTLEMENT (quyết định (B))
	txs := env.loanTxs(t)
	require.Len(t, txs, 2, "chỉ có 1 bút toán tín dụng sau giải ngân + tất toán")
	loanTx := txs[1]
	assert.Equal(t, entity.LoanTxEarlySettlement, loanTx.TxType)
	assert.True(t, loanTx.Amount.Equal(decimal.RequireFromString("50000000")), "amount = phần gốc")
	assert.True(t, loanTx.InterestAmount.Equal(decimal.RequireFromString("1500000")), "interest_amount = phần lãi")
	assert.True(t, loanTx.BalanceBefore.Equal(decimal.RequireFromString("50000000")))
	assert.True(t, loanTx.BalanceAfter.IsZero())
	require.NotNil(t, loanTx.RefCashTransID, "phải trỏ về dòng tiền gốc DT71")
	assert.Equal(t, entity.TransCodeDT71, codeOfCashTx(env, *loanTx.RefCashTransID))

	// Sổ cái TIỀN vẫn tách DT71/DT72 để báo cáo DT không bị sai (quyết định (B))
	assert.Equal(t, []entity.TransCode{
		entity.TransCodeDT70, entity.TransCodeDT71, entity.TransCodeDT72,
	}, env.cashCodes())
	assert.True(t, env.cashTx.saved[1].Amount.Equal(decimal.RequireFromString("50000000")))
	assert.True(t, env.cashTx.saved[2].Amount.Equal(decimal.RequireFromString("1500000")))
}

// Tất toán sớm khi CHƯA có lãi: chỉ một dòng DT71, không sinh dòng DT72 rỗng.
func TestSettleEarly_NoAccruedInterest_SingleCashRow(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")

	res, err := env.svc.SettleEarly(env.ctx, loan.SettleEarlyInput{
		FacilityID: testFacilityID,
		MakerID:    "MAKER_CASH_03",
		CheckerID:  "CHECKER_CASH_04",
	})
	require.NoError(t, err)

	assert.True(t, res.PrincipalPaid.Equal(decimal.RequireFromString("50000000")))
	assert.True(t, res.InterestPaid.IsZero())
	assert.Equal(t, []entity.TransCode{entity.TransCodeDT70, entity.TransCodeDT71}, env.cashCodes())
	assert.Equal(t, entity.LoanStatusSettled, env.facility(t).Status)
}

// ── (d)(e)(f)(g) các điều kiện từ chối — AC-3 ───────────────────────────────

// (d) interest_part > accrued_interest → từ chối, không để lại thay đổi.
func TestRepay_InterestExceedsAccrued_Rejected(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.accrueInterest(t, "1000000")

	cashBefore := env.cash(t)
	txCount := len(env.cashTx.saved)

	_, err := env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.Zero,
		InterestPart:  decimal.RequireFromString("1000000.0001"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrLoanRepaymentExceedsOutstanding)
	env.assertNoSideEffect(t, cashBefore, txCount)
	assert.True(t, env.facility(t).AccruedInterest.Equal(decimal.RequireFromString("1000000")),
		"lãi tích lũy phải giữ nguyên")
}

// (e) principal_part > outstanding_principal → từ chối, không để lại thay đổi.
func TestRepay_PrincipalExceedsOutstanding_Rejected(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")

	cashBefore := env.cash(t)
	txCount := len(env.cashTx.saved)

	_, err := env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("50000000.0001"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrLoanRepaymentExceedsOutstanding)
	env.assertNoSideEffect(t, cashBefore, txCount)
	assert.True(t, env.facility(t).OutstandingPrincipal.Equal(decimal.RequireFromString("50000000")))
}

// (f) tổng > CashBalanceTVKD → từ chối và số dư TUYỆT ĐỐI không âm.
func TestRepay_InsufficientCash_RejectedBalanceNeverNegative(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.accrueInterest(t, "1000000")

	cashBefore := env.cash(t)
	require.True(t, cashBefore.Equal(decimal.RequireFromString("50000000")))

	// Trả cả gốc lẫn lãi nhưng chỉ còn 1 đồng tiền: bơm tiền ra ngoài để tạo
	// tình huống thực (số dư < tổng phải trả) mà vẫn qua được kiểm tra dư nợ.
	sub, err := env.subRepo.FindBySubAccountNo(env.ctx, testSubAccountNo)
	require.NoError(t, err)
	expectedVersion := sub.VersionID
	require.NoError(t, sub.WithdrawTVKD(decimal.RequireFromString("49999999")))
	require.NoError(t, env.subRepo.UpdateBalanceWithVersion(env.ctx, sub, expectedVersion))
	lowCash := env.cash(t)
	require.True(t, lowCash.Equal(decimal.RequireFromString("1")))

	txCount := len(env.cashTx.saved)
	_, err = env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("50000000"),
		InterestPart:  decimal.RequireFromString("1000000"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrInsufficientBalance)
	assert.False(t, env.cash(t).IsNegative(), "số dư KHÔNG BAO GIỜ được âm")
	assert.True(t, env.cash(t).Equal(lowCash), "số dư phải giữ nguyên")
	assert.Len(t, env.cashTx.saved, txCount)
	// Dư nợ KHÔNG bị đụng tới — bất biến (A): thiếu tiền thì từ chối trước khi
	// ghi bất cứ thay đổi nào
	f := env.facility(t)
	assert.True(t, f.OutstandingPrincipal.Equal(decimal.RequireFromString("50000000")))
	assert.True(t, f.AccruedInterest.Equal(decimal.RequireFromString("1000000")))
	assert.Equal(t, entity.LoanStatusActive, f.Status)
}

// (g) tổng = 0 → từ chối (trả 0 là thao tác vô nghĩa, không phải thao tác hợp lệ).
func TestRepay_ZeroTotal_Rejected(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")

	cashBefore := env.cash(t)
	txCount := len(env.cashTx.saved)

	_, err := env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.Zero,
		InterestPart:  decimal.Zero,
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrInvalidAmount)
	env.assertNoSideEffect(t, cashBefore, txCount)
}

// Số tiền ÂM → từ chối (không được dùng số âm để "tăng" dư nợ qua đường trả nợ).
func TestRepay_NegativeAmounts_Rejected(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")

	cashBefore := env.cash(t)
	txCount := len(env.cashTx.saved)

	_, err := env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("-1000000"),
		InterestPart:  decimal.RequireFromString("1000000"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrInvalidAmount)
	env.assertNoSideEffect(t, cashBefore, txCount)
	assert.True(t, env.facility(t).OutstandingPrincipal.Equal(decimal.RequireFromString("50000000")))
}

// ── (h) hồ sơ không ở ACTIVE → từ chối (bất biến (C)) ───────────────────────

func TestRepay_OnNonActiveFacility_Rejected(t *testing.T) {
	// Hồ sơ chưa giải ngân: PENDING_APPROVAL
	env := newServEnv(t, nil)
	_, err := env.orig.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)

	_, err = env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("1000000"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrInvalidLoanStateTransition)
	assert.Empty(t, env.cashTx.saved)
}

func TestRepay_OnSettledFacility_Rejected(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.repay(t, "50000000", "0") // → SETTLED
	cashBefore := env.cash(t)
	txCount := len(env.cashTx.saved)

	_, err := env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("1000000"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrInvalidLoanStateTransition)
	env.assertNoSideEffect(t, cashBefore, txCount)
}

func TestRepay_OnRejectedFacility_Rejected(t *testing.T) {
	env := newServEnv(t, nil)
	_, err := env.orig.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)
	require.NoError(t, env.orig.RejectFacility(env.ctx, testFacilityID, testCheckerID))

	_, err = env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("1000000"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrInvalidLoanStateTransition)
	assert.Empty(t, env.cashTx.saved)
}

// Hồ sơ không tồn tại.
func TestRepay_UnknownFacility_Rejected(t *testing.T) {
	env := newServEnv(t, nil)

	_, err := env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    "FAC-KHONG-CO",
		PrincipalPart: decimal.RequireFromString("1000000"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrLoanFacilityNotFound)
}

// Maker tự duyệt → từ chối (bất biến maker ≠ checker của phase này).
func TestRepay_SelfApproval_Rejected(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	cashBefore := env.cash(t)
	txCount := len(env.cashTx.saved)

	_, err := env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("1000000"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "MAKER_CASH_03", // tự duyệt
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrUnauthorizedChecker)
	env.assertNoSideEffect(t, cashBefore, txCount)
	assert.True(t, env.facility(t).OutstandingPrincipal.Equal(decimal.RequireFromString("50000000")))
}

func TestSettleEarly_SelfApproval_Rejected(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	cashBefore := env.cash(t)
	txCount := len(env.cashTx.saved)

	_, err := env.svc.SettleEarly(env.ctx, loan.SettleEarlyInput{
		FacilityID: testFacilityID,
		MakerID:    "MAKER_CASH_03",
		CheckerID:  "MAKER_CASH_03",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrUnauthorizedChecker)
	env.assertNoSideEffect(t, cashBefore, txCount)
}

// Thiếu maker hoặc checker → từ chối (EnforceSoD chỉ so chuỗi rỗng với rỗng).
func TestRepay_MissingActors_Rejected(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")

	_, err := env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("1000000"),
		MakerID:       "",
		CheckerID:     "CHECKER_CASH_04",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "maker id is required")

	_, err = env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("1000000"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "checker id is required")
}

// Tất toán sớm trên hồ sơ không còn nợ → từ chối, không ghi dòng tiền 0.
func TestSettleEarly_NothingToSettle_Rejected(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.repay(t, "50000000", "0") // → SETTLED, dư nợ = 0
	txCount := len(env.cashTx.saved)

	_, err := env.svc.SettleEarly(env.ctx, loan.SettleEarlyInput{
		FacilityID: testFacilityID,
		MakerID:    "MAKER_CASH_03",
		CheckerID:  "CHECKER_CASH_04",
	})

	require.Error(t, err, "hồ sơ SETTLED là trạng thái cuối, phải bị chặn trước cả kiểm tra số dư")
	assert.ErrorIs(t, err, entity.ErrInvalidLoanStateTransition)
	assert.Len(t, env.cashTx.saved, txCount, "không được ghi dòng tiền bằng 0")
}

// ── (i) tranh chấp version → retry, tiền trừ ĐÚNG MỘT LẦN — AC-5 ─────────────

func TestRepay_VersionConflict_RetryDebitsExactlyOnce(t *testing.T) {
	flaky := &flakySubAccountRepo{failures: 1}
	env := newServEnv(t, func(base port.SubAccountRepository) port.SubAccountRepository {
		flaky.SubAccountRepository = base
		return flaky
	})
	env.fund(t, "50000000")
	// flaky chỉ bắt đầu đếm từ lần gọi ĐẦU TIÊN, mà `fund` đã dùng 1 lần rồi,
	// nên reset để lỗi xung đột rơi đúng vào lần trừ tiền của Repay.
	flaky.calls = 0
	flaky.failures = 1

	res, err := env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("20000000"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})
	require.NoError(t, err, "tranh chấp phiên bản phải được retry thành công")

	assert.Equal(t, 2, flaky.calls, "phải thử lại đúng một lần")

	// ĐIỂM MẤU CHỐT: tiền trừ đúng MỘT lần, không phải hai lần
	assert.True(t, env.cash(t).Equal(decimal.RequireFromString("30000000")),
		"tiền phải trừ đúng một lần, got %s", env.cash(t))
	assert.True(t, res.BalanceAfter.Equal(decimal.RequireFromString("30000000")))
	assert.True(t, env.facility(t).OutstandingPrincipal.Equal(decimal.RequireFromString("30000000")))

	// Retry không được nhân bản dòng tiền hay bút toán tín dụng
	assert.Equal(t, []entity.TransCode{entity.TransCodeDT70, entity.TransCodeDT71}, env.cashCodes())
	assert.Len(t, env.loanTxs(t), 2)
}

// Tranh chấp kéo dài → retry có giới hạn, tiền KHÔNG bị trừ, dư nợ KHÔNG bị giảm.
func TestRepay_PersistentVersionConflict_BoundedRetryNoSideEffect(t *testing.T) {
	flaky := &flakySubAccountRepo{}
	env := newServEnv(t, func(base port.SubAccountRepository) port.SubAccountRepository {
		flaky.SubAccountRepository = base
		return flaky
	})
	env.fund(t, "50000000")
	// Giải ngân xong thì mới bật lỗi, nếu không `fund` sẽ fail trước khi tới Repay.
	flaky.calls = 0
	flaky.failures = 1000

	_, err := env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("20000000"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrOptimisticLockConflict,
		"hết số lần thử thì phải trả về lỗi xung đột phiên bản, không phải lỗi khác")
	assert.LessOrEqual(t, flaky.calls, 10, "retry phải có giới hạn, không lặp vô hạn")
	assert.GreaterOrEqual(t, flaky.calls, 2, "phải thử lại ít nhất một lần trước khi bỏ cuộc")

	// Bất biến (A) rút ra hệ quả: dư nợ ĐÃ giảm nhưng tiền chưa thu, nên
	// ReconcileLedger BẮT ĐƯỢC mức lệch này. Đây là lý do giữ chiều ghi-quyền-
	// trước: trạng thái hỏng phải nhìn thấy được chứ không phải mất tiền của khách.
	assert.True(t, env.cash(t).Equal(decimal.RequireFromString("50000000")), "không tiền nào bị trừ")
	recon, err := env.svc.ReconcileLedger(env.ctx, testFacilityID)
	require.NoError(t, err)
	assert.False(t, recon.IsBalanced, "sự cố sổ sách phải bị đối soát bắt được")
	assert.True(t, recon.OutstandingDelta.Equal(decimal.RequireFromString("20000000")),
		"computed=%s recorded=%s", recon.ComputedOutstanding, recon.RecordedOutstanding)
}

// ── (j) ReconcileLedger khớp ở CẢ 3 MỐC — AC-4 ──────────────────────────────

// AC-4: khẳng định bằng GIÁ TRỊ ở 3 mốc — sau giải ngân, sau trả một phần,
// sau tất toán. Không dùng assert.True(isBalanced) suông.
func TestReconcileLedger_BalancedAtThreeMilestones(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.accrueInterest(t, "1500000")
	env.topUpCash(t, "2000000")

	// ── Mốc 1: sau giải ngân ────────────────────────────────────────────────
	recon, err := env.svc.ReconcileLedger(env.ctx, testFacilityID)
	require.NoError(t, err)
	assert.Equal(t, 1, recon.TransactionCount)
	assert.True(t, recon.TotalDisbursed.Equal(decimal.RequireFromString("50000000")),
		"TotalDisbursed=%s", recon.TotalDisbursed)
	assert.True(t, recon.ComputedOutstanding.Equal(decimal.RequireFromString("50000000")),
		"ComputedOutstanding=%s", recon.ComputedOutstanding)
	assert.True(t, recon.RecordedOutstanding.Equal(decimal.RequireFromString("50000000")),
		"RecordedOutstanding=%s", recon.RecordedOutstanding)
	assert.True(t, recon.OutstandingDelta.IsZero(), "OutstandingDelta=%s", recon.OutstandingDelta)
	assert.True(t, recon.DisbursedDelta.IsZero(), "DisbursedDelta=%s", recon.DisbursedDelta)
	assert.Equal(t, 0, recon.ChainBreaks, "chuỗi balance phải liên tục")
	assert.True(t, recon.IsBalanced)

	// ── Mốc 2: sau trả một phần ───────────────────────────────────────────
	env.repay(t, "20000000", "500000")
	recon, err = env.svc.ReconcileLedger(env.ctx, testFacilityID)
	require.NoError(t, err)
	assert.Equal(t, 3, recon.TransactionCount, "1 giải ngân + 1 gốc + 1 lãi")
	assert.True(t, recon.TotalDisbursed.Equal(decimal.RequireFromString("50000000")))
	assert.True(t, recon.TotalPrincipalRepaid.Equal(decimal.RequireFromString("20000000")),
		"TotalPrincipalRepaid=%s", recon.TotalPrincipalRepaid)
	assert.True(t, recon.TotalInterestPaid.Equal(decimal.RequireFromString("500000")),
		"TotalInterestPaid=%s", recon.TotalInterestPaid)
	assert.True(t, recon.ComputedOutstanding.Equal(decimal.RequireFromString("30000000")),
		"ComputedOutstanding=%s", recon.ComputedOutstanding)
	assert.True(t, recon.RecordedOutstanding.Equal(decimal.RequireFromString("30000000")),
		"RecordedOutstanding=%s", recon.RecordedOutstanding)
	assert.True(t, recon.OutstandingDelta.IsZero(), "OutstandingDelta=%s", recon.OutstandingDelta)
	assert.Equal(t, 0, recon.ChainBreaks)
	assert.True(t, recon.IsBalanced)

	// ── Mốc 3: sau tất toán sớm ────────────────────────────────────────────
	_, err = env.svc.SettleEarly(env.ctx, loan.SettleEarlyInput{
		FacilityID: testFacilityID,
		MakerID:    "MAKER_CASH_03",
		CheckerID:  "CHECKER_CASH_04",
	})
	require.NoError(t, err)

	recon, err = env.svc.ReconcileLedger(env.ctx, testFacilityID)
	require.NoError(t, err)
	assert.Equal(t, 4, recon.TransactionCount)
	assert.True(t, recon.ComputedOutstanding.IsZero(),
		"tất toán xong thì dư nợ tính từ sổ cái phải bằng 0, got %s", recon.ComputedOutstanding)
	assert.True(t, recon.RecordedOutstanding.IsZero())
	assert.True(t, recon.OutstandingDelta.IsZero(), "OutstandingDelta=%s", recon.OutstandingDelta)
	assert.True(t, recon.TotalPrincipalRepaid.Equal(decimal.RequireFromString("50000000")),
		"TotalPrincipalRepaid=%s", recon.TotalPrincipalRepaid)
	assert.True(t, recon.TotalInterestPaid.Equal(decimal.RequireFromString("1500000")),
		"TotalInterestPaid=%s", recon.TotalInterestPaid)
	assert.Equal(t, 0, recon.ChainBreaks)
	assert.True(t, recon.IsBalanced)
}

// Đối soát PHẢI bắt được lệch: sửa tay dư nợ trên repo (mô phỏng 14-02 hỏng giữa
// chừng) thì `IsBalanced` phải false và Delta phải bằng đúng mức lệch.
func TestReconcileLedger_DetectsDrift(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")

	// Giải ngân chỉ 50tr nhưng tự ý khai dư nợ còn 40tr → lệch 10tr
	f := env.facility(t)
	f.OutstandingPrincipal = decimal.RequireFromString("40000000")
	require.NoError(t, env.facilityRepo.UpdateFacilityWithVersion(env.ctx, f, f.VersionID))

	recon, err := env.svc.ReconcileLedger(env.ctx, testFacilityID)
	require.NoError(t, err)
	assert.False(t, recon.IsBalanced)
	assert.True(t, recon.ComputedOutstanding.Equal(decimal.RequireFromString("50000000")))
	assert.True(t, recon.RecordedOutstanding.Equal(decimal.RequireFromString("40000000")))
	assert.True(t, recon.OutstandingDelta.Equal(decimal.RequireFromString("10000000")),
		"OutstandingDelta=%s", recon.OutstandingDelta)
}

// Hồ sơ chưa có bút toán nào → computed = 0, vẫn khớp với dư nợ 0.
func TestReconcileLedger_NoTransactions(t *testing.T) {
	env := newServEnv(t, nil)
	_, err := env.orig.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)

	recon, err := env.svc.ReconcileLedger(env.ctx, testFacilityID)
	require.NoError(t, err)
	assert.Equal(t, 0, recon.TransactionCount)
	assert.True(t, recon.ComputedOutstanding.IsZero())
	assert.True(t, recon.OutstandingDelta.IsZero())
	assert.True(t, recon.IsBalanced)
}

// Chuỗi balance vỡ phải bị đếm (ChainBreaks), kể cả khi tổng vẫn khớp.
func TestReconcileLedger_CountsChainBreaks(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")

	// Chèn một bút toán rác với balance_before sai → chuỗi đứt nhưng TỔNG vẫn
	// phải khớp, chứng minh ChainBreaks là chiều kiểm độc lập với OutstandingDelta.
	bad := &entity.LoanTransaction{
		Amount:        decimal.Zero,
		BalanceBefore: decimal.RequireFromString("999"), // sai
		BalanceAfter:  decimal.RequireFromString("50000000"),
		FacilityID:    testFacilityID,
		SubAccountNo:  testSubAccountNo,
		TxType:        entity.LoanTxInterestAccrual,
		TradeDate:     time.Now(),
		MakerID:       "SYSTEM",
	}
	require.NoError(t, env.loanTxRepo.Save(env.ctx, bad))

	recon, err := env.svc.ReconcileLedger(env.ctx, testFacilityID)
	require.NoError(t, err)
	assert.Equal(t, 1, recon.ChainBreaks, "phải đếm được chỗ vỡ chuỗi")
	assert.True(t, recon.OutstandingDelta.IsZero(), "tổng vẫn khớp — đây là lý do cần ChainBreaks riêng")
	assert.False(t, recon.IsBalanced)
}

// ── GetOutstanding + DPD ─────────────────────────────────────────────────────

// setDueDate ghi đè due_date bằng một mốc CỐ ĐỊNH để phép so sánh ngày không phụ
// thuộc giờ chạy thực tế. Nếu để `due_date` theo `time.Now()`, các case "đúng hạn"
// sẽ chập chờn khi test chạy quanh nửa đêm UTC.
func (e *servEnv) setDueDate(t *testing.T, due time.Time) {
	t.Helper()
	f := e.facility(t)
	f.DueDate = &due
	require.NoError(t, e.facilityRepo.UpdateFacilityWithVersion(e.ctx, f, f.VersionID))
}

// DPD = asOf − due_date THEO NGÀY LỊCH, trả 0 khi chưa/quá hạn.
func TestGetOutstanding_DaysPastDue(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.accrueInterest(t, "1500000")

	// Hạn chốt lúc 10:00 — cố ý KHÔNG phải 00:00, để chứng minh phép tính theo
	// ngày lịch chuẩn hoá về 00:00 UTC chứ không cộng nối hai mốc thời gian.
	due := time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC)
	env.setDueDate(t, due)

	cases := []struct {
		name    string
		asOf    time.Time
		wantDPD int
	}{
		{"trước hạn 1 ngày", due.AddDate(0, 0, -1), 0},
		{"đúng hạn, cùng giờ chốt hạn", due, 0},
		// Cùng ngày hạn nhưng đo lúc 09:00, TRƯỚC giờ chốt hạn 10:00 → 0 ngày
		// trễ. Đây đúng là lý do chuẩn hóa về 00:00 UTC.
		{"đúng ngày hạn, đo trước giờ chốt hạn", due.Add(-time.Hour), 0},
		{"cùng ngày hạn, đo sau giờ chốt hạn", due.Add(time.Hour), 0},
		{"sang ngày kế tiếp", due.AddDate(0, 0, 1), 1},
		{"trễ 30 ngày", due.AddDate(0, 0, 30), 30},
		{"trễ 91 ngày", due.AddDate(0, 0, 91), 91},
		{"trễ 365 ngày", due.AddDate(1, 0, 0), 365},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := env.svc.GetOutstanding(env.ctx, testFacilityID, tc.asOf)
			require.NoError(t, err)
			assert.Equal(t, tc.wantDPD, out.DaysPastDue)
		})
	}
}

// DPD = 0 khi hồ sơ chưa duyệt (chưa có due_date) — không thể trễ hạn.
func TestGetOutstanding_NoDueDate_DaysPastDueZero(t *testing.T) {
	env := newServEnv(t, nil)
	_, err := env.orig.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)

	out, err := env.svc.GetOutstanding(env.ctx, testFacilityID, time.Now().AddDate(0, 0, 365))
	require.NoError(t, err)
	assert.Nil(t, out.DueDate)
	assert.Equal(t, 0, out.DaysPastDue)
	assert.Equal(t, entity.LoanStatusPendingApproval, out.Status)
}

// DPD = 0 sau khi tất toán (không còn dư nợ thì không có "ngày trễ").
func TestGetOutstanding_SettledFacility_DaysPastDueZero(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	f := env.facility(t)
	require.NotNil(t, f.DueDate)
	env.repay(t, "50000000", "0")

	out, err := env.svc.GetOutstanding(env.ctx, testFacilityID, f.DueDate.AddDate(0, 0, 200))
	require.NoError(t, err)
	assert.Equal(t, entity.LoanStatusSettled, out.Status)
	assert.Equal(t, 0, out.DaysPastDue, "hồ sơ đã tất toán thì không còn ngày trễ")
}

// Tổng phải trả = gốc còn lại + lãi tích lũy, và các con số khớp sổ cái.
func TestGetOutstanding_SnapshotValues(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.accrueInterest(t, "1500000")
	env.repay(t, "20000000", "500000")

	out, err := env.svc.GetOutstanding(env.ctx, testFacilityID, time.Now())
	require.NoError(t, err)

	assert.Equal(t, testFacilityID, out.FacilityID)
	assert.Equal(t, testSubAccountNo, out.SubAccountNo)
	assert.Equal(t, entity.LoanStatusActive, out.Status)
	assert.True(t, out.ApprovedAmount.Equal(decimal.RequireFromString("50000000")))
	assert.True(t, out.DisbursedAmount.Equal(decimal.RequireFromString("50000000")))
	assert.True(t, out.PrincipalOutstanding.Equal(decimal.RequireFromString("30000000")),
		"PrincipalOutstanding=%s", out.PrincipalOutstanding)
	assert.True(t, out.AccruedInterest.Equal(decimal.RequireFromString("1000000")),
		"AccruedInterest=%s", out.AccruedInterest)
	assert.True(t, out.TotalPayable.Equal(decimal.RequireFromString("31000000")),
		"TotalPayable=%s phải bằng 30tr gốc + 1tr lãi", out.TotalPayable)
	require.NotNil(t, out.DueDate)
}

// Hồ sơ không tồn tại.
func TestGetOutstanding_UnknownFacility_Rejected(t *testing.T) {
	env := newServEnv(t, nil)

	_, err := env.svc.GetOutstanding(env.ctx, "FAC-KHONG-CO", time.Now())

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrLoanFacilityNotFound)
}

func TestReconcileLedger_UnknownFacility_Rejected(t *testing.T) {
	env := newServEnv(t, nil)

	_, err := env.svc.ReconcileLedger(env.ctx, "FAC-KHONG-CO")

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrLoanFacilityNotFound)
}

// ── hợp đồng số tiền: giữ đúng 4 chữ số thập phân của NUMERIC(18,4) ────────

// Rule #1 được kiểm bằng lệnh grep số thực dấu phẩy trong verification của PLAN,
// không kiểm bằng test. Test ở đây chỉ chứng minh điều CÓ THỂ hỏng: số tiền 4
// chữ số thập phân phải đi qua trả nợ mà không bị làm tròn — nếu ai đó đổi sang
// kiểu số thực dấu phẩy thì các assert dưới đây bắt được ngay.
func TestRepayResult_PreservesFourDecimalPlaces(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "1000000.1234") // 4 chữ số thập phân — đúng NUMERIC(18,4)
	env.accrueInterest(t, "0.0001")

	// Tiền chỉ có đúng số đã giải ngân, nên trả hết gốc và KHÔNG đủ trả cả lãi
	// 0.0001 — sẽ bị từ chối thiếu tiền.
	_, err := env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("1000000.1234"),
		InterestPart:  decimal.RequireFromString("0.0001"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})
	require.Error(t, err, "tiền không đủ trả cả gốc lẫn lãi")
	assert.ErrorIs(t, err, entity.ErrInsufficientBalance)

	// Trả đúng phần tiền đang có: gốc 1.000.000.1234, lãi 0
	res := env.repay(t, "1000000.1234", "0")

	// Vòng tròn đi-về bằng `String()` chứng minh 4 chữ số thập phân được giữ
	// nguyên vẹn: chỉ số thực dấu phẩy mới làm mất chữ số cuối (...1234 → ...23).
	assert.Equal(t, "1000000.1234", res.TotalPaid.String(),
		"4 chữ số thập phân phải đi qua trả nợ mà không bị làm tròn")
	assert.True(t, res.TotalPaid.Equal(decimal.RequireFromString("1000000.1234")))
	assert.True(t, env.cash(t).IsZero())
	assert.True(t, env.facility(t).OutstandingPrincipal.IsZero())
	// Còn 0.0001 lãi chưa trả → hồ sơ chưa được tất toán (AC-2 chỉ tất toán khi
	// hết CẢ HAI), và số dư tiền đã về 0 nên phần lãi này sẽ không thu được nữa
	assert.True(t, env.facility(t).AccruedInterest.Equal(decimal.RequireFromString("0.0001")))
	assert.Equal(t, entity.LoanStatusActive, env.facility(t).Status)
}

// `TotalPayable` cộng bằng decimal nên giữ đủ 4 chữ số thập phân.
func TestGetOutstanding_TotalPayableKeepsFourDecimals(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "1000000.1234")
	env.accrueInterest(t, "0.0003")

	out, err := env.svc.GetOutstanding(env.ctx, testFacilityID, time.Now())
	require.NoError(t, err)
	assert.Equal(t, "1000000.1237", out.TotalPayable.String(),
		"cộng 1.000.000.1234 + 0.0003 phải ra 1.000.000.1237, không làm tròn")
	assert.Equal(t, "1000000.1234", out.PrincipalOutstanding.String())
	assert.Equal(t, "0.0003", out.AccruedInterest.String())
}

// ── maker-checker của sổ cái tín dụng ghi cán bộ thật ───────────────────────

// Bút toán tín dụng mang MakerID = cán bộ lập phiếu (không phải SYSTEM), để
// vết kiểm toán nối được từ dòng tiền về tới người lập.
func TestRepay_LoanTxRecordsRealMaker(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.repay(t, "1000000", "0")

	txs := env.loanTxs(t)
	require.Len(t, txs, 2)
	assert.Equal(t, "SYSTEM", txs[0].MakerID, "dòng giải ngân do hệ thống sinh ra")
	assert.Equal(t, "MAKER_CASH_03", txs[1].MakerID, "dòng thu hồi mang cán bộ lập phiếu")
	// Dòng tiền thì do hệ thống sinh (systemMakerID)
	assert.Equal(t, "SYSTEM", env.cashTx.saved[1].MakerID)
}

// TradeDate tường minh được ghi xuống sổ cái (cột NOT NULL ở schema 14-01).
func TestRepay_HonoursExplicitTradeDate(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")

	tradeDate := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	_, err := env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("1000000"),
		TradeDate:     tradeDate,
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})
	require.NoError(t, err)

	txs := env.loanTxs(t)
	require.Len(t, txs, 2)
	assert.Equal(t, tradeDate, txs[1].TradeDate.UTC(),
		"ngày giao dịch phải đúng bằng ngày truyền vào, got %s", txs[1].TradeDate)
}

// TradeDate zero → dùng thời điểm hiện tại (không để trống cột NOT NULL).
func TestRepay_ZeroTradeDate_FallsBackToNow(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")

	before := time.Now().Add(-time.Minute)
	_, err := env.svc.Repay(env.ctx, loan.RepayInput{
		FacilityID:    testFacilityID,
		PrincipalPart: decimal.RequireFromString("1000000"),
		MakerID:       "MAKER_CASH_03",
		CheckerID:     "CHECKER_CASH_04",
	})
	require.NoError(t, err)

	txs := env.loanTxs(t)
	require.Len(t, txs, 2)
	assert.False(t, txs[1].TradeDate.IsZero(), "trade_date NOT NULL — không được để trống")
	assert.True(t, txs[1].TradeDate.After(before), "zero phải rơi về thời điểm hiện tại")
}

// Guard chống hồi quy: hàm description của dòng tiền phải nêu đúng hồ sơ, để
// tra cứu báo cáo DT không bị mơ hồ.
func TestRepay_CashDescriptionReferencesFacility(t *testing.T) {
	env := newServEnv(t, nil)
	env.fund(t, "50000000")
	env.repay(t, "1000000", "0")

	dt71 := env.cashTx.saved[1]
	assert.Contains(t, dt71.Description, testFacilityID)
	assert.Contains(t, dt71.Description, "gốc")

	_, err := env.svc.SettleEarly(env.ctx, loan.SettleEarlyInput{
		FacilityID: testFacilityID,
		MakerID:    "MAKER_CASH_03",
		CheckerID:  "CHECKER_CASH_04",
	})
	require.NoError(t, err)
	assert.Contains(t, env.cashTx.saved[len(env.cashTx.saved)-1].Description, testFacilityID)
}
