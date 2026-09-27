package inmemory_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// newTestProduct tạo cấu hình sản phẩm vay hợp lệ cho test
func newTestProduct(code string) *entity.LoanProduct {
	return &entity.LoanProduct{
		ProductCode:     code,
		ProductName:     "Vay ký quỹ 12 tháng",
		AnnualRate:      decimal.RequireFromString("0.12"),
		MinAmount:       decimal.RequireFromString("10000000"),
		MaxAmount:       decimal.RequireFromString("500000000"),
		TenorDays:       365,
		DayCountBasis:   entity.DayCountBasisACT365,
		RepaymentMethod: entity.RepaymentMethodBullet,
		Status:          "ACTIVE",
		MakerID:         "1001",
	}
}

// newTestFacility tạo hồ sơ vay hợp lệ cho test
func newTestFacility(id, subAccountNo, productCode string) *entity.LoanFacility {
	return &entity.LoanFacility{
		FacilityID:       id,
		SubAccountNo:     subAccountNo,
		ProductCode:      productCode,
		ApprovedAmount:   decimal.RequireFromString("100000000"),
		Status:           entity.LoanStatusDraft,
		MakerID:          "1001",
		DayCountSnapshot: dayCountPtr(entity.DayCountBasisACT365),
		RateSnapshot:     ratePtr(decimal.RequireFromString("0.12")),
		OriginationDate:  timePtr(time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)),
		DueDate:          timePtr(time.Date(2027, 9, 1, 0, 0, 0, 0, time.UTC)),
	}
}

func dayCountPtr(b entity.DayCountBasis) *entity.DayCountBasis { return &b }
func ratePtr(d decimal.Decimal) *decimal.Decimal               { return &d }
func timePtr(t time.Time) *time.Time                           { return &t }
func strPtr(s string) *string                                  { return &s }

// ── Compile-time check: các repo phải thỏa mãn đúng interface của port ──────
var (
	_ port.LoanProductRepository         = (*inmemory.InMemoryLoanProductRepository)(nil)
	_ port.LoanFacilityRepository        = (*inmemory.InMemoryLoanFacilityRepository)(nil)
	_ port.LoanTransactionRepository     = (*inmemory.InMemoryLoanTransactionRepository)(nil)
	_ port.LoanInterestAccrualRepository = (*inmemory.InMemoryLoanAccrualRepository)(nil)
)

// ── LoanProductRepository ────────────────────────────────────────────────────

func TestInMemoryLoanProductRepository_CRUD(t *testing.T) {
	repo := inmemory.NewInMemoryLoanProductRepository()
	ctx := context.Background()

	product := newTestProduct("VAY_KQ01")
	require.NoError(t, repo.Save(ctx, product))
	assert.Equal(t, int64(1), product.VersionID, "Save phải khởi tạo version_id = 1")

	found, err := repo.GetByCode(ctx, "VAY_KQ01")
	require.NoError(t, err)
	assert.Equal(t, "Vay ký quỹ 12 tháng", found.ProductName)
	// Lãi suất phải đi trọn vẹn qua decimal, không mất chính xác
	assert.True(t, decimal.RequireFromString("0.12").Equal(found.AnnualRate))
	assert.Equal(t, entity.DayCountBasisACT365, found.DayCountBasis)

	_, err = repo.GetByCode(ctx, "KHONG_TON_TAI")
	assert.ErrorIs(t, err, entity.ErrLoanProductNotFound)
}

func TestInMemoryLoanProductRepository_List_SortedByCode(t *testing.T) {
	repo := inmemory.NewInMemoryLoanProductRepository()
	ctx := context.Background()

	require.NoError(t, repo.Save(ctx, newTestProduct("VAY_KQ03")))
	require.NoError(t, repo.Save(ctx, newTestProduct("VAY_KQ01")))
	require.NoError(t, repo.Save(ctx, newTestProduct("VAY_KQ02")))

	list, err := repo.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 3)
	// Thứ tự phải xác định để phân trang ở 14-06 không bị lỗi
	assert.Equal(t, []string{"VAY_KQ01", "VAY_KQ02", "VAY_KQ03"},
		[]string{list[0].ProductCode, list[1].ProductCode, list[2].ProductCode})
}

func TestInMemoryLoanProductRepository_RejectsInvalid(t *testing.T) {
	repo := inmemory.NewInMemoryLoanProductRepository()
	ctx := context.Background()

	// Lãi suất <= 0
	invalid := newTestProduct("VAY_X1")
	invalid.AnnualRate = decimal.Zero
	assert.Error(t, repo.Save(ctx, invalid))

	// max < min
	invalid = newTestProduct("VAY_X2")
	invalid.MaxAmount = decimal.NewFromInt(1)
	assert.Error(t, repo.Save(ctx, invalid))

	// Cơ số ngày không hợp lệ (DMDAY của lãi tiền gửi KHÔNG được phép dùng ở đây)
	invalid = newTestProduct("VAY_X3")
	invalid.DayCountBasis = "DMDAY"
	assert.ErrorIs(t, repo.Save(ctx, invalid), entity.ErrInvalidDayCountBasis)
}

// ── LoanFacilityRepository: khóa lạc quan (Rule #3) ───────────────────────────

func TestInMemoryLoanFacilityRepository_OptimisticLock_Success_IncrementsVersion(t *testing.T) {
	repo := inmemory.NewInMemoryLoanFacilityRepository()
	ctx := context.Background()

	facility := newTestFacility("FAC-001", "045C000123-1", "VAY_KQ01")
	require.NoError(t, repo.Save(ctx, facility))
	assert.Equal(t, int64(1), facility.VersionID)

	// Caller đọc ở version 1, đưa expectedVersion = 1
	read, err := repo.GetByID(ctx, "FAC-001")
	require.NoError(t, err)
	require.Equal(t, int64(1), read.VersionID)

	read.OutstandingPrincipal = decimal.RequireFromString("100000000")
	require.NoError(t, repo.UpdateFacilityWithVersion(ctx, read, 1))

	stored, err := repo.GetByID(ctx, "FAC-001")
	require.NoError(t, err)
	assert.Equal(t, int64(2), stored.VersionID, "version phải tăng đúng 1")
	assert.True(t, decimal.RequireFromString("100000000").Equal(stored.OutstandingPrincipal))
}

func TestInMemoryLoanFacilityRepository_OptimisticLock_StaleVersionRejected_AndDataUnchanged(t *testing.T) {
	repo := inmemory.NewInMemoryLoanFacilityRepository()
	ctx := context.Background()

	facility := newTestFacility("FAC-002", "045C000123-1", "VAY_KQ01")
	require.NoError(t, repo.Save(ctx, facility))

	// Tiến trình A đọc ở version 1
	stale, err := repo.GetByID(ctx, "FAC-002")
	require.NoError(t, err)

	// Tiến trình B ghi trước, đưa version lên 2
	fresh, err := repo.GetByID(ctx, "FAC-002")
	require.NoError(t, err)
	fresh.OutstandingPrincipal = decimal.RequireFromString("50000000")
	require.NoError(t, repo.UpdateFacilityWithVersion(ctx, fresh, 1))

	// Tiến trình A giờ ghi với expectedVersion = 1 (cũ) -> phải bị từ chối
	stale.OutstandingPrincipal = decimal.RequireFromString("999999999")
	err = repo.UpdateFacilityWithVersion(ctx, stale, 1)
	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrOptimisticLockConflict)

	// BẰNG CHỨNG: bản ghi đã lưu KHÔNG bị ghi đè
	after, err := repo.GetByID(ctx, "FAC-002")
	require.NoError(t, err)
	assert.True(t, decimal.RequireFromString("50000000").Equal(after.OutstandingPrincipal),
		"ghi thất bại không được làm thay đổi dữ liệu đã lưu")
	assert.Equal(t, int64(2), after.VersionID, "version phải giữ nguyên ở 2")
}

func TestInMemoryLoanFacilityRepository_UpdateFacilityWithVersion_NotFound(t *testing.T) {
	repo := inmemory.NewInMemoryLoanFacilityRepository()
	ctx := context.Background()

	facility := newTestFacility("FAC-KHONG", "045C000123-1", "VAY_KQ01")
	err := repo.UpdateFacilityWithVersion(ctx, facility, 1)
	assert.ErrorIs(t, err, entity.ErrLoanFacilityNotFound)
}

func TestInMemoryLoanFacilityRepository_FindAndList(t *testing.T) {
	repo := inmemory.NewInMemoryLoanFacilityRepository()
	ctx := context.Background()

	f1 := newTestFacility("FAC-A", "045C000123-1", "VAY_KQ01")
	f2 := newTestFacility("FAC-B", "045C000123-1", "VAY_KQ02")
	f2.Status = entity.LoanStatusActive
	f3 := newTestFacility("FAC-C", "045C000123-2", "VAY_KQ01")
	f3.Status = entity.LoanStatusActive

	require.NoError(t, repo.Save(ctx, f1))
	require.NoError(t, repo.Save(ctx, f2))
	require.NoError(t, repo.Save(ctx, f3))

	bySub, err := repo.FindBySubAccount(ctx, "045C000123-1")
	require.NoError(t, err)
	require.Len(t, bySub, 2)
	assert.Equal(t, "FAC-A", bySub[0].FacilityID)
	assert.Equal(t, "FAC-B", bySub[1].FacilityID)

	byStatus, err := repo.ListByStatus(ctx, entity.LoanStatusActive)
	require.NoError(t, err)
	require.Len(t, byStatus, 2)
	assert.Equal(t, "FAC-B", byStatus[0].FacilityID)
	assert.Equal(t, "FAC-C", byStatus[1].FacilityID)

	none, err := repo.ListByStatus(ctx, entity.LoanStatusSettled)
	require.NoError(t, err)
	assert.Empty(t, none)

	_, err = repo.GetByID(ctx, "KHONG_TON_TAI")
	assert.ErrorIs(t, err, entity.ErrLoanFacilityNotFound)
}

func TestInMemoryLoanFacilityRepository_RejectsNegativeAndOverLimit(t *testing.T) {
	repo := inmemory.NewInMemoryLoanFacilityRepository()
	ctx := context.Background()

	// Số dư âm
	bad := newTestFacility("FAC-N1", "045C000123-1", "VAY_KQ01")
	bad.OutstandingPrincipal = decimal.NewFromInt(-1)
	assert.ErrorIs(t, repo.Save(ctx, bad), entity.ErrInvalidAmount)

	// Giải ngân vượt hạn mức được duyệt
	bad = newTestFacility("FAC-N2", "045C000123-1", "VAY_KQ01")
	bad.DisbursedAmount = decimal.RequireFromString("200000000")
	assert.Error(t, repo.Save(ctx, bad), "disbursed_amount > approved_amount phải bị từ chối")

	// Trạng thái không hợp lệ
	bad = newTestFacility("FAC-N3", "045C000123-1", "VAY_KQ01")
	bad.Status = "HOAN"
	assert.Error(t, repo.Save(ctx, bad))
}

// ── LoanTransactionRepository ────────────────────────────────────────────────

func TestInMemoryLoanTransactionRepository_CRUD(t *testing.T) {
	repo := inmemory.NewInMemoryLoanTransactionRepository()
	ctx := context.Background()

	tradeDate := time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC)
	tx1 := &entity.LoanTransaction{
		FacilityID:    "FAC-001",
		SubAccountNo:  "045C000123-1",
		TxType:        entity.LoanTxDisbursement,
		Amount:        decimal.RequireFromString("100000000"),
		BalanceBefore: decimal.Zero,
		BalanceAfter:  decimal.RequireFromString("100000000"),
		TradeDate:     tradeDate,
		MakerID:       "SYSTEM",
	}
	require.NoError(t, repo.Save(ctx, tx1))
	assert.NotZero(t, tx1.LoanTxID)

	found, err := repo.FindByID(ctx, tx1.LoanTxID)
	require.NoError(t, err)
	assert.Equal(t, entity.LoanTxDisbursement, found.TxType)
	assert.True(t, tx1.TxType.IsCashMovement(), "DISBURSEMENT phải là động tiền thật")

	tx2 := &entity.LoanTransaction{
		FacilityID:     "FAC-001",
		SubAccountNo:   "045C000123-1",
		TxType:         entity.LoanTxInterestAccrual,
		Amount:         decimal.Zero,
		InterestAmount: decimal.RequireFromString("822191.7808"),
		TradeDate:      tradeDate.AddDate(0, 0, 1),
		MakerID:        "SYSTEM",
	}
	require.NoError(t, repo.Save(ctx, tx2))

	list, err := repo.ListByFacility(ctx, "FAC-001")
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.Equal(t, entity.LoanTxDisbursement, list[0].TxType, "thứ tự phải theo thời điểm phát sinh")
	assert.False(t, list[1].TxType.IsCashMovement(), "INTEREST_ACCRUAL KHÔNG đụng tiền thật")

	other, err := repo.ListByFacility(ctx, "FAC-KHONG")
	require.NoError(t, err)
	assert.Empty(t, other)

	_, err = repo.FindByID(ctx, 999999)
	assert.ErrorIs(t, err, entity.ErrLoanTransactionNotFound)
}

func TestInMemoryLoanTransactionRepository_RejectsInvalid(t *testing.T) {
	repo := inmemory.NewInMemoryLoanTransactionRepository()
	ctx := context.Background()

	bad := &entity.LoanTransaction{FacilityID: "F", SubAccountNo: "S", TxType: entity.LoanTxDisbursement,
		Amount: decimal.RequireFromString("-5"), TradeDate: time.Now(), MakerID: "M"}
	assert.ErrorIs(t, repo.Save(ctx, bad), entity.ErrInvalidAmount)

	bad = &entity.LoanTransaction{FacilityID: "F", SubAccountNo: "S", TxType: entity.LoanTxDisbursement,
		Amount: decimal.NewFromInt(5), MakerID: "M"} // thiếu trade date
	assert.Error(t, repo.Save(ctx, bad))
}

// ── LoanInterestAccrualRepository: idempotency (EC-3) ─────────────────────────

func TestInMemoryLoanAccrualRepository_SaveAndFind(t *testing.T) {
	repo := inmemory.NewInMemoryLoanAccrualRepository()
	ctx := context.Background()

	tradeDate := time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC)
	accrual := &entity.LoanInterestAccrual{
		FacilityID:     "FAC-001",
		TradeDate:      tradeDate,
		DaysCounted:    1,
		Principal:      decimal.RequireFromString("100000000"),
		AnnualRate:     decimal.RequireFromString("0.12"),
		InterestAmount: decimal.RequireFromString("328876.7123"),
		DayCountBasis:  entity.DayCountBasisACT365,
	}
	require.NoError(t, repo.Save(ctx, accrual))
	assert.NotZero(t, accrual.AccrualID)

	found, err := repo.FindByFacilityAndDate(ctx, "FAC-001", tradeDate)
	require.NoError(t, err)
	assert.Equal(t, 1, found.DaysCounted)
	assert.True(t, decimal.RequireFromString("328876.7123").Equal(found.InterestAmount))
}

func TestInMemoryLoanAccrualRepository_DuplicateFacilityDateRejected_AndNotOverwritten(t *testing.T) {
	repo := inmemory.NewInMemoryLoanAccrualRepository()
	ctx := context.Background()

	tradeDate := time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC)
	first := &entity.LoanInterestAccrual{
		FacilityID:     "FAC-001",
		TradeDate:      tradeDate,
		DaysCounted:    1,
		Principal:      decimal.RequireFromString("100000000"),
		AnnualRate:     decimal.RequireFromString("0.12"),
		InterestAmount: decimal.RequireFromString("328876.7123"),
		DayCountBasis:  entity.DayCountBasisACT365,
	}
	require.NoError(t, repo.Save(ctx, first))

	// Chạy lại job cho CÙNG ngày giao dịch -> phải bị từ chối, không cộng dồn
	second := &entity.LoanInterestAccrual{
		FacilityID:     "FAC-001",
		TradeDate:      tradeDate,
		DaysCounted:    1,
		Principal:      decimal.RequireFromString("100000000"),
		AnnualRate:     decimal.RequireFromString("0.12"),
		InterestAmount: decimal.RequireFromString("999999999"),
		DayCountBasis:  entity.DayCountBasisACT365,
	}
	err := repo.Save(ctx, second)
	require.Error(t, err)
	assert.True(t, errors.Is(err, entity.ErrLoanAccrualExists))

	// BẰNG CHỨNG: bản ghi gốc KHÔNG bị ghi đè
	found, err := repo.FindByFacilityAndDate(ctx, "FAC-001", tradeDate)
	require.NoError(t, err)
	assert.True(t, decimal.RequireFromString("328876.7123").Equal(found.InterestAmount),
		"ghi trùng phải bị từ chối, không được ghi đè bản ghi cũ")
}

func TestInMemoryLoanAccrualRepository_NotFound(t *testing.T) {
	repo := inmemory.NewInMemoryLoanAccrualRepository()
	ctx := context.Background()

	_, err := repo.FindByFacilityAndDate(ctx, "FAC-001", time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC))
	assert.ErrorIs(t, err, entity.ErrLoanAccrualNotFound)
}

func TestInMemoryLoanAccrualRepository_ListByRange_SortedInclusive(t *testing.T) {
	repo := inmemory.NewInMemoryLoanAccrualRepository()
	ctx := context.Background()

	base := time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC)
	mk := func(facilityID string, d time.Time, amount string) *entity.LoanInterestAccrual {
		return &entity.LoanInterestAccrual{
			FacilityID: facilityID, TradeDate: d, DaysCounted: 1,
			Principal:      decimal.RequireFromString("100000000"),
			AnnualRate:     decimal.RequireFromString("0.12"),
			InterestAmount: decimal.RequireFromString(amount),
			DayCountBasis:  entity.DayCountBasisACT365,
		}
	}
	// Cố tình tạo KHÔNG theo thứ tự ngày
	require.NoError(t, repo.Save(ctx, mk("FAC-001", base.AddDate(0, 0, 2), "300000")))
	require.NoError(t, repo.Save(ctx, mk("FAC-001", base, "100000")))
	require.NoError(t, repo.Save(ctx, mk("FAC-001", base.AddDate(0, 0, 1), "200000")))
	require.NoError(t, repo.Save(ctx, mk("FAC-999", base, "999999"))) // hạn mức khác

	list, err := repo.ListByFacilityRange(ctx, "FAC-001", base, base.AddDate(0, 0, 1))
	require.NoError(t, err)
	require.Len(t, list, 2, "khoảng [from,to] phải bao gồm cả hai đầu")
	assert.True(t, decimal.RequireFromString("100000").Equal(list[0].InterestAmount))
	assert.True(t, decimal.RequireFromString("200000").Equal(list[1].InterestAmount))
}

func TestInMemoryLoanAccrualRepository_RejectsInvalid(t *testing.T) {
	repo := inmemory.NewInMemoryLoanAccrualRepository()
	ctx := context.Background()

	bad := &entity.LoanInterestAccrual{FacilityID: "F", TradeDate: time.Now(), DaysCounted: 0,
		Principal: decimal.NewFromInt(100), AnnualRate: decimal.RequireFromString("0.12"),
		DayCountBasis: entity.DayCountBasisACT365}
	assert.Error(t, repo.Save(ctx, bad), "days_counted <= 0 phải bị từ chối")

	bad = &entity.LoanInterestAccrual{FacilityID: "F", TradeDate: time.Now(), DaysCounted: 1,
		Principal: decimal.NewFromInt(100), AnnualRate: decimal.RequireFromString("0.12"),
		InterestAmount: decimal.NewFromInt(-1), DayCountBasis: entity.DayCountBasisACT365}
	assert.ErrorIs(t, repo.Save(ctx, bad), entity.ErrInvalidAmount)
}

// ── Trạng thái hồ sơ vay ─────────────────────────────────────────────────────

func TestLoanStatus_Transitions(t *testing.T) {
	valid := []struct{ from, to entity.LoanStatus }{
		{entity.LoanStatusDraft, entity.LoanStatusPendingApproval},
		{entity.LoanStatusPendingApproval, entity.LoanStatusApproved},
		{entity.LoanStatusPendingApproval, entity.LoanStatusRejected},
		{entity.LoanStatusApproved, entity.LoanStatusActive},
		{entity.LoanStatusActive, entity.LoanStatusSettled},
		{entity.LoanStatusActive, entity.LoanStatusDefaulted},
	}
	for _, tc := range valid {
		assert.True(t, tc.from.CanTransitionTo(tc.to), "%s -> %s phải hợp lệ", tc.from, tc.to)
	}

	invalid := []struct{ from, to entity.LoanStatus }{
		{entity.LoanStatusDraft, entity.LoanStatusActive},     // không được bỏ qua duyệt
		{entity.LoanStatusDraft, entity.LoanStatusSettled},    // chưa giải ngân mà tất toán?
		{entity.LoanStatusSettled, entity.LoanStatusActive},   // trạng thái cuối
		{entity.LoanStatusRejected, entity.LoanStatusActive},  // trạng thái cuối
		{entity.LoanStatusDefaulted, entity.LoanStatusActive}, // trạng thái cuối
		{entity.LoanStatusApproved, entity.LoanStatusSettled}, // phải giải ngân trước
		{entity.LoanStatusActive, entity.LoanStatusApproved},  // không được lùi trạng thái
	}
	for _, tc := range invalid {
		assert.False(t, tc.from.CanTransitionTo(tc.to), "%s -> %s phải bị chặn", tc.from, tc.to)
	}

	for _, terminal := range []entity.LoanStatus{entity.LoanStatusSettled, entity.LoanStatusRejected, entity.LoanStatusDefaulted} {
		assert.True(t, terminal.IsTerminal(), "%s phải là trạng thái cuối", terminal)
	}
	for _, live := range []entity.LoanStatus{entity.LoanStatusDraft, entity.LoanStatusPendingApproval,
		entity.LoanStatusApproved, entity.LoanStatusActive} {
		assert.False(t, live.IsTerminal(), "%s không phải trạng thái cuối", live)
	}
}

func TestDayCountBasis_Valid(t *testing.T) {
	assert.True(t, entity.DayCountBasis30x360.Valid())
	assert.True(t, entity.DayCountBasisACT365.Valid())
	// DMDAY là cơ số của LÃI TIỀN GỬI — không được dùng cho lãi vay
	assert.False(t, entity.DayCountBasis("DMDAY").Valid())
	assert.False(t, entity.DayCountBasis("").Valid())
}
