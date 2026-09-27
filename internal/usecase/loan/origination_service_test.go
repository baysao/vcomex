package loan_test

import (
	"context"
	"fmt"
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
// Phase 14 - Plan 14-02: test cho vòng đời giải ngân
// ==============================================================================
// Bảng tình huống theo task 6 của PLAN:
//   (a) happy path, (b) vượt hạn mức, (c) amount <= 0, (d) maker tự duyệt,
//   (e) giải ngân lần 2, (f) tranh chấp version, (g) snapshot không đổi.
// Mỗi case validation của CreateFacility có một dòng riêng assert đúng sentinel
// (task 3 của PLAN) — không gộp vào một lỗi chung.
// ==============================================================================

const (
	testSubAccountNo = "045C-LOAN-0001"
	testFacilityID   = "FAC-LOAN-0001"
	testMakerID      = "MAKER_OPS_01"
	testCheckerID    = "CHECKER_OPS_02"
	testProductCode  = "VAY_KQ01"
)

// flakySubAccountRepo bọc port.SubAccountRepository, làm cho
// UpdateBalanceWithVersion trả lỗi xung đột phiên bản đúng `failures` lần đầu
// rồi mới uỷ thác cho repo thật.
//
// MÔ PHỎNG ĐÚNG HÀNH VI CỦA REPO THẬT: khi trả lỗi, nó KHÔNG ghi gì cả — giống
// `inmemory_account_repo.go:52` (lệch version thì trả lỗi, bản ghi giữ nguyên).
// Nhờ vậy test chứng minh được điều AC-4 thật sự quan trọng: sau khi thử lại,
// tiền cộng ĐÚNG MỘT LẦN chứ không phải hai lần.
type flakySubAccountRepo struct {
	port.SubAccountRepository
	failures int
	calls    int
}

func (r *flakySubAccountRepo) UpdateBalanceWithVersion(ctx context.Context, sub *entity.SubAccount, expected int64) error {
	r.calls++
	if r.calls <= r.failures {
		// Cố ý KHÔNG ghi vào repo thật — mô phỏng "từ chối, không ghi".
		return fmt.Errorf("%w: injected conflict on call #%d", entity.ErrOptimisticLockConflict, r.calls)
	}
	return r.SubAccountRepository.UpdateBalanceWithVersion(ctx, sub, expected)
}

// recordingCashTxRepo ghi lại mọi dòng tiền đã lưu. Cần vì
// port.CashTransactionRepository chỉ có FindPendingApproval (bỏ qua dòng
// COMPLETED như DT70), nên không đếm được số dòng đã ghi từ repo thật.
type recordingCashTxRepo struct {
	port.CashTransactionRepository
	saved []*entity.CashTransaction
}

func (r *recordingCashTxRepo) Save(ctx context.Context, tx *entity.CashTransaction) error {
	r.saved = append(r.saved, tx)
	return r.CashTransactionRepository.Save(ctx, tx)
}

// testEnv gom toàn bộ dependency cho một kịch bản test
type testEnv struct {
	svc          *loan.OriginationService
	productRepo  *inmemory.InMemoryLoanProductRepository
	facilityRepo *inmemory.InMemoryLoanFacilityRepository
	loanTxRepo   *inmemory.InMemoryLoanTransactionRepository
	subRepo      *inmemory.InMemorySubAccountRepository
	cashTx       *recordingCashTxRepo
	ctx          context.Context
}

// newTestEnv dựng môi trường với một sản phẩm vay ACTIVE và một tiểu khoản ACTIVE.
// `subRepo` có thể bọc lại bằng flakySubAccountRepo nếu cần mô phỏng tranh chấp.
func newTestEnv(t *testing.T, wrapSubRepo func(port.SubAccountRepository) port.SubAccountRepository) *testEnv {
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

	return &testEnv{
		svc: loan.NewOriginationService(
			productRepo, facilityRepo, loanTxRepo, subPort, cashTx,
			security.NewRBACGuard(nil),
		),
		productRepo:  productRepo,
		facilityRepo: facilityRepo,
		loanTxRepo:   loanTxRepo,
		subRepo:      subRepo,
		cashTx:       cashTx,
		ctx:          ctx,
	}
}

func activeProduct() *entity.LoanProduct {
	return &entity.LoanProduct{
		ProductCode:     testProductCode,
		ProductName:     "Vay ky quy TVKD 3 thang",
		AnnualRate:      decimal.RequireFromString("0.12"), // 12%/năm
		MinAmount:       decimal.RequireFromString("1000000"),
		MaxAmount:       decimal.RequireFromString("100000000"),
		TenorDays:       90,
		DayCountBasis:   entity.DayCountBasisACT365,
		RepaymentMethod: entity.RepaymentMethodBullet,
		Status:          "ACTIVE",
		MakerID:         "MAKER_PRODUCT",
		VersionID:       1,
	}
}

func activeSubAccount() *entity.SubAccount {
	return &entity.SubAccount{
		SubAccountNo:    testSubAccountNo,
		AccountNumber:   "045C000999",
		SubAccountType:  entity.SubAccountStandard,
		CashBalanceTVKD: decimal.Zero,
		CashBalanceMXV:  decimal.Zero,
		VersionID:       1,
		Status:          "ACTIVE",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
}

// approvedAndDisbursed đưa hồ sơ từ PENDING_APPROVAL tới ACTIVE và trả về
// tiểu khoản sau khi giải ngân — trạng thái mà hầu hết test cần.
func (e *testEnv) approvedAndDisbursed(t *testing.T, amount string) decimal.Decimal {
	t.Helper()
	_, err := e.svc.CreateFacility(e.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString(amount),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)
	require.NoError(t, e.svc.ApproveFacility(e.ctx, testFacilityID, testCheckerID))

	_, err = e.svc.Disburse(e.ctx, loan.DisburseInput{
		FacilityID: testFacilityID,
		Amount:     decimal.RequireFromString(amount),
	})
	require.NoError(t, err)

	sub, err := e.subRepo.FindBySubAccountNo(e.ctx, testSubAccountNo)
	require.NoError(t, err)
	return sub.CashBalanceTVKD
}

// ── CreateFacility ───────────────────────────────────────────────────────────

func TestCreateFacility_HappyPath_PendingApproval(t *testing.T) {
	env := newTestEnv(t, nil)

	facility, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})

	require.NoError(t, err)
	assert.Equal(t, entity.LoanStatusPendingApproval, facility.Status)
	assert.Equal(t, testMakerID, facility.MakerID)
	assert.Nil(t, facility.CheckerID, "PENDING_APPROVAL chưa có checker")
	assert.True(t, decimal.RequireFromString("50000000").Equal(facility.ApprovedAmount))
	assert.True(t, facility.DisbursedAmount.IsZero())
	assert.True(t, facility.OutstandingPrincipal.IsZero())
	// Số tiền chưa được cộng vào số dư khi mới lập hồ sơ
	sub, err := env.subRepo.FindBySubAccountNo(env.ctx, testSubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.CashBalanceTVKD.IsZero())
}

func TestCreateFacility_ValidationErrors_EachHasOwnSentinel(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T, e *testEnv)
		input   loan.CreateFacilityInput
		wantErr error
	}{
		{
			name:    "product not found",
			input:   loan.CreateFacilityInput{FacilityID: testFacilityID, SubAccountNo: testSubAccountNo, ProductCode: "KHONG_TON_TAI", Amount: decimal.RequireFromString("50000000"), MakerID: testMakerID},
			wantErr: entity.ErrLoanProductNotFound,
		},
		{
			name: "product not active",
			setup: func(t *testing.T, e *testEnv) {
				p := activeProduct()
				p.Status = "SUSPENDED"
				require.NoError(t, e.productRepo.Save(e.ctx, p))
			},
			input:   loan.CreateFacilityInput{FacilityID: testFacilityID, SubAccountNo: testSubAccountNo, ProductCode: testProductCode, Amount: decimal.RequireFromString("50000000"), MakerID: testMakerID},
			wantErr: entity.ErrLoanProductNotActive,
		},
		{
			name:    "amount below product minimum",
			input:   loan.CreateFacilityInput{FacilityID: testFacilityID, SubAccountNo: testSubAccountNo, ProductCode: testProductCode, Amount: decimal.RequireFromString("500000"), MakerID: testMakerID},
			wantErr: entity.ErrLoanAmountOutOfRange,
		},
		{
			name:    "amount above product maximum",
			input:   loan.CreateFacilityInput{FacilityID: testFacilityID, SubAccountNo: testSubAccountNo, ProductCode: testProductCode, Amount: decimal.RequireFromString("500000000"), MakerID: testMakerID},
			wantErr: entity.ErrLoanAmountOutOfRange,
		},
		{
			name:    "amount not positive",
			input:   loan.CreateFacilityInput{FacilityID: testFacilityID, SubAccountNo: testSubAccountNo, ProductCode: testProductCode, Amount: decimal.Zero, MakerID: testMakerID},
			wantErr: entity.ErrInvalidAmount,
		},
		{
			name:    "sub account not found",
			input:   loan.CreateFacilityInput{FacilityID: testFacilityID, SubAccountNo: "045C-KHONG-TON-TAI", ProductCode: testProductCode, Amount: decimal.RequireFromString("50000000"), MakerID: testMakerID},
			wantErr: nil, // chỉ cần lỗi, không có sentinel riêng
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newTestEnv(t, nil)
			if tc.setup != nil {
				tc.setup(t, env)
			}

			_, err := env.svc.CreateFacility(env.ctx, tc.input)

			require.Error(t, err)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			}
			// KHÔNG được tạo hồ sơ khi validation thất bại
			_, getErr := env.facilityRepo.GetByID(env.ctx, tc.input.FacilityID)
			assert.Error(t, getErr, "hồ sơ không được tạo khi validation thất bại")
		})
	}
}

func TestCreateFacility_SubAccountLocked_Rejected(t *testing.T) {
	env := newTestEnv(t, nil)

	locked := activeSubAccount()
	locked.Status = "LOCKED"
	require.NoError(t, env.subRepo.Save(env.ctx, locked))

	_, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrAccountLocked)
}

// ── ApproveFacility / RejectFacility ─────────────────────────────────────────

func TestApproveFacility_SnapshotsContractTerms(t *testing.T) {
	env := newTestEnv(t, nil)

	_, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)

	require.NoError(t, env.svc.ApproveFacility(env.ctx, testFacilityID, testCheckerID))

	facility, err := env.svc.GetFacility(env.ctx, testFacilityID)
	require.NoError(t, err)

	assert.Equal(t, entity.LoanStatusApproved, facility.Status)
	require.NotNil(t, facility.CheckerID)
	assert.Equal(t, testCheckerID, *facility.CheckerID)

	// Snapshot hợp đồng phải bị chốt
	require.NotNil(t, facility.RateSnapshot)
	assert.True(t, decimal.RequireFromString("0.12").Equal(*facility.RateSnapshot))
	require.NotNil(t, facility.DayCountSnapshot)
	assert.Equal(t, entity.DayCountBasisACT365, *facility.DayCountSnapshot)

	// due_date = origination_date + tenor_days (90 ngày)
	require.NotNil(t, facility.OriginationDate)
	require.NotNil(t, facility.DueDate)
	assert.Equal(t, 90*24*time.Hour, facility.DueDate.Sub(*facility.OriginationDate))
}

// AC-5 / kịch bản (g): đổi cấu hình sản phẩm SAU khi duyệt không được làm đổi hợp đồng
func TestApproveFacility_ProductChangeLater_DoesNotAlterSnapshot(t *testing.T) {
	env := newTestEnv(t, nil)

	_, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)
	require.NoError(t, env.svc.ApproveFacility(env.ctx, testFacilityID, testCheckerID))

	before, err := env.svc.GetFacility(env.ctx, testFacilityID)
	require.NoError(t, err)

	// Sản phẩm bị sửa lãi suất + cơ số ngày + kỳ hạn sau khi hợp đồng đã ký
	changed := activeProduct()
	changed.AnnualRate = decimal.RequireFromString("0.18")
	changed.DayCountBasis = entity.DayCountBasis30x360
	changed.TenorDays = 365
	require.NoError(t, env.productRepo.Save(env.ctx, changed))

	after, err := env.svc.GetFacility(env.ctx, testFacilityID)
	require.NoError(t, err)

	assert.True(t, before.RateSnapshot.Equal(*after.RateSnapshot), "lãi suất đã chốt không được đổi")
	assert.Equal(t, *before.DayCountSnapshot, *after.DayCountSnapshot, "cơ số ngày đã chốt không được đổi")
	assert.Equal(t, before.DueDate.Sub(*before.OriginationDate), after.DueDate.Sub(*after.OriginationDate),
		"kỳ hạn đã chốt không được đổi")
}

// AC-2: maker KHÔNG được tự phê duyệt hồ sơ của mình
func TestApproveFacility_SelfApprovalBlocked(t *testing.T) {
	env := newTestEnv(t, nil)

	_, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)

	err = env.svc.ApproveFacility(env.ctx, testFacilityID, testMakerID) // checker == maker

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrUnauthorizedChecker)

	facility, getErr := env.svc.GetFacility(env.ctx, testFacilityID)
	require.NoError(t, getErr)
	assert.Equal(t, entity.LoanStatusPendingApproval, facility.Status, "trạng thái không được đổi")
	assert.Nil(t, facility.RateSnapshot, "không được chụp snapshot khi bị chặn")
}

func TestRejectFacility_SelfApprovalBlocked(t *testing.T) {
	env := newTestEnv(t, nil)

	_, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)

	err = env.svc.RejectFacility(env.ctx, testFacilityID, testMakerID)

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrUnauthorizedChecker)

	facility, getErr := env.svc.GetFacility(env.ctx, testFacilityID)
	require.NoError(t, getErr)
	assert.Equal(t, entity.LoanStatusPendingApproval, facility.Status)
}

func TestRejectFacility_ByDifferentChecker_MovesToRejected(t *testing.T) {
	env := newTestEnv(t, nil)

	_, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)

	require.NoError(t, env.svc.RejectFacility(env.ctx, testFacilityID, testCheckerID))

	facility, getErr := env.svc.GetFacility(env.ctx, testFacilityID)
	require.NoError(t, getErr)
	assert.Equal(t, entity.LoanStatusRejected, facility.Status)
	assert.True(t, facility.Status.IsTerminal())
	require.NotNil(t, facility.CheckerID)
	assert.Equal(t, testCheckerID, *facility.CheckerID)
}

// ── Disburse ─────────────────────────────────────────────────────────────────

// AC-1 + kịch bản (a): happy path
func TestDisburse_HappyPath_CreditsCashExactlyOnceAndWritesBothLedgers(t *testing.T) {
	env := newTestEnv(t, nil)

	_, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)
	require.NoError(t, env.svc.ApproveFacility(env.ctx, testFacilityID, testCheckerID))

	amount := decimal.RequireFromString("50000000")
	result, err := env.svc.Disburse(env.ctx, loan.DisburseInput{
		FacilityID: testFacilityID,
		Amount:     amount,
	})
	require.NoError(t, err)

	// Sức mua tăng đúng bằng số tiền giải ngân
	sub, err := env.subRepo.FindBySubAccountNo(env.ctx, testSubAccountNo)
	require.NoError(t, err)
	assert.True(t, amount.Equal(sub.CashBalanceTVKD),
		"CashBalanceTVKD phải tăng đúng bằng số tiền giải ngên, got %s", sub.CashBalanceTVKD)
	assert.Equal(t, int64(2), sub.VersionID, "version_id phải tăng đúng 1 lần")

	// Đúng MỘT dòng tiền DT70, trạng thái COMPLETED, maker hệ thống
	require.Len(t, env.cashTx.saved, 1)
	cashTx := env.cashTx.saved[0]
	assert.Equal(t, entity.TransCodeDT70, cashTx.TransCode)
	assert.Equal(t, entity.TransStatusCompleted, cashTx.Status)
	assert.Equal(t, "SYSTEM", cashTx.MakerID)
	assert.True(t, cashTx.BeforeBalance.IsZero())
	assert.True(t, cashTx.AfterBalance.Equal(amount))
	assert.True(t, cashTx.Amount.Equal(amount))

	// Đúng MỘT bút toán DISBURSEMENT, trỏ về dòng tiền DT70
	loanTxs, err := env.loanTxRepo.ListByFacility(env.ctx, testFacilityID)
	require.NoError(t, err)
	require.Len(t, loanTxs, 1)
	assert.Equal(t, entity.LoanTxDisbursement, loanTxs[0].TxType)
	require.NotNil(t, loanTxs[0].RefCashTransID)
	assert.Equal(t, cashTx.TransID, *loanTxs[0].RefCashTransID)
	assert.True(t, loanTxs[0].BalanceBefore.IsZero())
	assert.True(t, loanTxs[0].BalanceAfter.Equal(amount))

	// Hạn mức cập nhật đúng, trạng thái sang ACTIVE
	assert.Equal(t, entity.LoanStatusActive, result.Facility.Status)
	assert.True(t, result.Facility.DisbursedAmount.Equal(amount))
	assert.True(t, result.Facility.OutstandingPrincipal.Equal(amount))
}

// AC-3 + kịch bản (b): vượt hạn mức bị từ chối, KHÔNG có thay đổi nào
func TestDisburse_ExceedsApprovedAmount_NoChangesAtAll(t *testing.T) {
	env := newTestEnv(t, nil)

	_, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)
	require.NoError(t, env.svc.ApproveFacility(env.ctx, testFacilityID, testCheckerID))

	// Xin giải ngân 50.000.001 trên hạn mức 50.000.000
	_, err = env.svc.Disburse(env.ctx, loan.DisburseInput{
		FacilityID: testFacilityID,
		Amount:     decimal.RequireFromString("50000001"),
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrLoanLimitExceeded)

	// Không động vào số dư
	sub, err := env.subRepo.FindBySubAccountNo(env.ctx, testSubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.CashBalanceTVKD.IsZero(), "số dư phải giữ nguyên")
	assert.Equal(t, int64(1), sub.VersionID, "version_id phải giữ nguyên")

	// Không ghi sổ cái nào
	assert.Empty(t, env.cashTx.saved, "không được ghi dòng tiền DT70")
	loanTxs, listErr := env.loanTxRepo.ListByFacility(env.ctx, testFacilityID)
	require.NoError(t, listErr)
	assert.Empty(t, loanTxs, "không được ghi bút toán tín dụng")

	// Hạn mức giữ nguyên, trạng thái vẫn chờ giải ngân
	facility, getErr := env.svc.GetFacility(env.ctx, testFacilityID)
	require.NoError(t, getErr)
	assert.Equal(t, entity.LoanStatusApproved, facility.Status)
	assert.True(t, facility.DisbursedAmount.IsZero())
	assert.True(t, facility.OutstandingPrincipal.IsZero())
}

func TestDisburse_NonPositiveAmount_Rejected(t *testing.T) {
	for _, amount := range []string{"0", "-1000000"} {
		t.Run(amount, func(t *testing.T) {
			env := newTestEnv(t, nil)
			_, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
				FacilityID:   testFacilityID,
				SubAccountNo: testSubAccountNo,
				ProductCode:  testProductCode,
				Amount:       decimal.RequireFromString("50000000"),
				MakerID:      testMakerID,
			})
			require.NoError(t, err)
			require.NoError(t, env.svc.ApproveFacility(env.ctx, testFacilityID, testCheckerID))

			_, err = env.svc.Disburse(env.ctx, loan.DisburseInput{
				FacilityID: testFacilityID,
				Amount:     decimal.RequireFromString(amount),
			})

			require.Error(t, err)
			assert.ErrorIs(t, err, entity.ErrInvalidAmount)
			assert.Empty(t, env.cashTx.saved)
		})
	}
}

// Kịch bản (e): hồ sơ đã ACTIVE không được giải ngân lần hai
func TestDisburse_SecondCallOnActiveFacility_Rejected(t *testing.T) {
	env := newTestEnv(t, nil)
	env.approvedAndDisbursed(t, "50000000")

	_, err := env.svc.Disburse(env.ctx, loan.DisburseInput{
		FacilityID: testFacilityID,
		Amount:     decimal.RequireFromString("1"),
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrInvalidLoanStateTransition)

	// Tiền không bị cộng thêm
	sub, getErr := env.subRepo.FindBySubAccountNo(env.ctx, testSubAccountNo)
	require.NoError(t, getErr)
	assert.True(t, sub.CashBalanceTVKD.Equal(decimal.RequireFromString("50000000")))
	assert.Len(t, env.cashTx.saved, 1, "vẫn chỉ có đúng một dòng DT70")
}

func TestDisburse_OnPendingApprovalFacility_Rejected(t *testing.T) {
	env := newTestEnv(t, nil)

	_, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)

	// Bỏ qua bước duyệt, thử giải ngân thẳng
	_, err = env.svc.Disburse(env.ctx, loan.DisburseInput{
		FacilityID: testFacilityID,
		Amount:     decimal.RequireFromString("1000000"),
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrInvalidLoanStateTransition)
	assert.Empty(t, env.cashTx.saved)
}

// AC-4 + kịch bản (f): tranh chấp version được retry, tiền cộng ĐÚNG MỘT LẦN
func TestDisburse_VersionConflict_RetryCreditsExactlyOnce(t *testing.T) {
	flaky := &flakySubAccountRepo{failures: 1}
	env := newTestEnv(t, func(base port.SubAccountRepository) port.SubAccountRepository {
		flaky.SubAccountRepository = base
		return flaky
	})

	_, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)
	require.NoError(t, env.svc.ApproveFacility(env.ctx, testFacilityID, testCheckerID))

	amount := decimal.RequireFromString("50000000")
	_, err = env.svc.Disburse(env.ctx, loan.DisburseInput{
		FacilityID: testFacilityID,
		Amount:     amount,
	})
	require.NoError(t, err, "tranh chấp phiên bản phải được retry thành công")

	// Lần 1 xung đột, lần 2 thành công
	assert.Equal(t, 2, flaky.calls, "phải thử lại đúng một lần")

	// ĐIỂM MẤU CHỐT: tiền cộng đúng MỘT lần, không phải hai lần
	sub, getErr := env.subRepo.FindBySubAccountNo(env.ctx, testSubAccountNo)
	require.NoError(t, getErr)
	assert.True(t, sub.CashBalanceTVKD.Equal(amount),
		"tiền phải cộng đúng một lần, got %s", sub.CashBalanceTVKD)

	// Và chỉ ghi MỘT dòng tiền + MỘT bút toán tín dụng
	assert.Len(t, env.cashTx.saved, 1, "retry không được nhân bản dòng tiền")
	loanTxs, listErr := env.loanTxRepo.ListByFacility(env.ctx, testFacilityID)
	require.NoError(t, listErr)
	assert.Len(t, loanTxs, 1, "retry không được nhân bản bút toán tín dụng")
}

// Retry có giới hạn: hết số lần thử thì trả về lỗi, không lặp vô hạn
func TestDisburse_PersistentVersionConflict_BoundedRetryThenFails(t *testing.T) {
	flaky := &flakySubAccountRepo{failures: 1000} // luôn xung đột
	env := newTestEnv(t, func(base port.SubAccountRepository) port.SubAccountRepository {
		flaky.SubAccountRepository = base
		return flaky
	})

	_, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)
	require.NoError(t, env.svc.ApproveFacility(env.ctx, testFacilityID, testCheckerID))

	_, err = env.svc.Disburse(env.ctx, loan.DisburseInput{
		FacilityID: testFacilityID,
		Amount:     decimal.RequireFromString("50000000"),
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrOptimisticLockConflict)
	assert.LessOrEqual(t, flaky.calls, 10, "retry phải có giới hạn, không được lặp vô hạn")

	// Không tiền nào được cộng, không sổ cái nào được ghi
	sub, getErr := env.subRepo.FindBySubAccountNo(env.ctx, testSubAccountNo)
	require.NoError(t, getErr)
	assert.True(t, sub.CashBalanceTVKD.IsZero())
	assert.Empty(t, env.cashTx.saved)
}

// Một hồ sơ vay CHỈ giải ngân MỘT LẦN — đó là hợp đồng của máy trạng thái 14-01
// (`APPROVED -> ACTIVE` là cạnh DUY NHẤT ra khỏi APPROVED). Giải ngân một phần
// vẫn hợp lệ; phần hạn mức chưa dùng thì không rút được nữa trên hồ sơ này.
// Muốn rút nhiều lần thì phải tạo hồ sơ mới — xem backlog 14-02.
func TestDisburse_PartialDrawdown_SucceedsAndClosesFacility(t *testing.T) {
	env := newTestEnv(t, nil)

	_, err := env.svc.CreateFacility(env.ctx, loan.CreateFacilityInput{
		FacilityID:   testFacilityID,
		SubAccountNo: testSubAccountNo,
		ProductCode:  testProductCode,
		Amount:       decimal.RequireFromString("50000000"),
		MakerID:      testMakerID,
	})
	require.NoError(t, err)
	require.NoError(t, env.svc.ApproveFacility(env.ctx, testFacilityID, testCheckerID))

	// Rút một phần: 20.000.000 trên hạn mức 50.000.000
	partial := decimal.RequireFromString("20000000")
	result, err := env.svc.Disburse(env.ctx, loan.DisburseInput{
		FacilityID: testFacilityID,
		Amount:     partial,
	})
	require.NoError(t, err)

	// Chỉ cộng đúng phần rút, không phải cả hạn mức
	sub, err := env.subRepo.FindBySubAccountNo(env.ctx, testSubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.CashBalanceTVKD.Equal(partial))

	// Hạn mức ghi nhận đúng phần đã rút
	assert.True(t, result.Facility.DisbursedAmount.Equal(partial))
	assert.True(t, result.Facility.OutstandingPrincipal.Equal(partial))
	assert.Equal(t, decimal.RequireFromString("50000000"), result.Facility.ApprovedAmount)
	assert.Equal(t, entity.LoanStatusActive, result.Facility.Status)

	// Hồ sơ đã ACTIVE nên không rút thêm được nữa, kể cả phần còn lại
	_, err = env.svc.Disburse(env.ctx, loan.DisburseInput{
		FacilityID: testFacilityID,
		Amount:     decimal.RequireFromString("30000000"), // đúng phần còn lại
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrInvalidLoanStateTransition)

	sub, err = env.subRepo.FindBySubAccountNo(env.ctx, testSubAccountNo)
	require.NoError(t, err)
	assert.True(t, sub.CashBalanceTVKD.Equal(partial), "số dư phải giữ nguyên sau khi bị chặn")
	assert.Len(t, env.cashTx.saved, 1, "vẫn chỉ có đúng một dòng DT70")
}

// DT70/DT71/DT72 phải hợp lệ theo transCodeRegex và KHÔNG được tính là tiền
// khách hàng nộp (ngoài phạm vi báo cáo DT của Phase 3). `IsDeposit`/
// `IsWithdrawal` là danh sách ĐÓNG CHỈ CỦA từng mã, nên DT7x tự nhiên bị loại —
// test này khoá lại hành vi đó để sau này không vô tình thêm DT7x vào.
func TestLoanTransCodes_AreValidButNotCustomerDeposits(t *testing.T) {
	newTx := func(code entity.TransCode) *entity.CashTransaction {
		return &entity.CashTransaction{
			TransID:       1,
			SubAccountNo:  testSubAccountNo,
			TransCode:     code,
			Amount:        decimal.RequireFromString("1000000"),
			FeeAmount:     decimal.Zero,
			BeforeBalance: decimal.Zero,
			AfterBalance:  decimal.RequireFromString("1000000"),
			MakerID:       "SYSTEM",
			CreatedAt:     time.Now(),
		}
	}

	// Cả ba mã đều hợp lệ về mặt Validate (transCodeRegex ^[D][TC][0-9]{2}$)
	for _, code := range []entity.TransCode{entity.TransCodeDT70, entity.TransCodeDT71, entity.TransCodeDT72} {
		assert.NoError(t, newTx(code).Validate(), "%s phải hợp lệ", code)
		assert.False(t, newTx(code).IsDeposit(), "%s không phải tiền khách hàng nộp", code)
		assert.False(t, newTx(code).IsWithdrawal(), "%s không phải tiền hệ thống rút", code)
		assert.False(t, newTx(code).IsAdjustment(), "%s không phải giao dịch điều chỉnh", code)
	}

	// Hành vi của mã cũ không đổi
	assert.True(t, newTx(entity.TransCodeDT01).IsDeposit())
	assert.True(t, newTx(entity.TransCodeDT02).IsDeposit())
	assert.True(t, newTx(entity.TransCodeDT60).IsWithdrawal())
}
