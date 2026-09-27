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
// Phase 14 - Plan 14-04: test cho engine lãi và job tích lũy lãi
// ==============================================================================
// Bảng tình huống theo task 2 + task 5 của PLAN:
//   (a) một ngày, (b) chạy lại cùng ngày, (c) chạy ba lần, (d) chạy lùi ngày,
//   (e) hết gốc, (f) hồ sơ không ACTIVE, (g) cơ số ngày khác nhau,
//   (h) tranh chấp version, (i) tổng khớp tổng chi tiết.
//
// Định mức của bộ test này: KHÔNG có con số tiền nào được viết ra mà không tính
// tay trước trong hàm ý. Ví dụ `16438.3562` là 50.000.000 × 12% ÷ 365 làm tròn
// 4 chữ số — đổi công thức là đổi cả con số mong đợi, và test sẽ đỏ.
//
// Mọi khẳng định về idempotency so SỐ (`accrued_interest` trước/sau bằng nhau,
// đếm bản ghi trước/sau bằng nhau), không dựa vào `err == nil` — vì "không lỗi"
// thì đúng ngay cả khi cộng hai lần.
// ==============================================================================

const (
	accrProductACT365 = "VAY_KQ_ACT365"
	accrProduct30x360 = "VAY_KQ_30X360"
	accrSubA          = "045C-LOAN-0101"
	accrSubB          = "045C-LOAN-0102"
	accrFacilityA     = "FAC-LOAN-0101"
	accrFacilityB     = "FAC-LOAN-0102"
	accrMakerID       = "MAKER_OPS_11"
	accrCheckerID     = "CHECKER_OPS_12"

	// Gốc vay và lãi suất dùng chung cho mọi phép tính tay bên dưới.
	accrPrincipal = "50000000" // 50.000.000
	accrRate      = "0.12"     // 12%/năm
	// Cùng 50.000.000 nhưng ở dạng cột NUMERIC(18,4). Mọi khẳng định về số
	// dư đều so qua StringFixed(4) — nên hằng số so sánh cũng phải ở dạng đó.
	// So `50000000` với `50000000.0000` và test đỏ dù ý nghĩa giống nhau.
	accrPrincipalFixed = "50000000.0000"
	accrZero           = "0.0000"

	// Lãi 1 ngày: 50.000.000 × 0,12 = 6.000.000
	//   ÷ 365 = 16.438,35616438… → 16438.3562 (chữ số thứ 5 là 6 → lên)
	//   ÷ 360 = 16.666,666666…  → 16666.6667 (chữ số thứ 5 là 6 → lên)
	accrInterest1DayACT365 = "16438.3562"
	accrInterest1Day30x360 = "16666.6667"
	// Cả hai hạn mức trong một lần chạy: 16438.3562 + 16666.6667
	accrInterestBoth1Day = "33105.0229"

	// Lãi 2 ngày: 6.000.000 × 2 = 12.000.000
	//   ÷ 365 = 32.876,71232876… → 32876.7123 (chữ số thứ 5 là 2 → giữ)
	accrInterest2DayACT365 = "32876.7123"

	// Lãi 3 ngày GỘP MỘT KỲ: 18.000.000 ÷ 365 = 49.315,0684931… → 49315.0685
	// (chữ số thứ 5 là 9 → lên). Giá trị này CỐ Ý khác 3 × 16438.3562 =
	// 49315.0686 — chứng minh làm tròn MỘT lần ở cuối kỳ, không phải mỗi ngày.
	accrInterest3DayACT365 = "49315.0685"
	// 3 ngày 30/360: 18.000.000 ÷ 360 = 50.000 tròn
	accrInterest3Day30x360 = "50000.0000"
)

// ── môi trường test ──────────────────────────────────────────────────────────

// accrEnv gom dependency cho một kịch bản tích lũy lãi.
//
// Dựng RIÊNG thay vì dùng `newServEnv` của 14-03: cần thêm `LoanInterestAccrualRepository`
// và một sản phẩm thứ hai (30/360) để chứng minh cơ số ngày đến từ sản phẩm.
type accrEnv struct {
	svc       *loan.InterestAccrualService
	orig      *loan.OriginationService
	servicing *loan.ServicingService
	engine    *loan.InterestEngine

	productRepo  *inmemory.InMemoryLoanProductRepository
	facilityRepo *inmemory.InMemoryLoanFacilityRepository
	accrualRepo  port.LoanInterestAccrualRepository
	baseAccrual  *inmemory.InMemoryLoanAccrualRepository
	loanTxRepo   *inmemory.InMemoryLoanTransactionRepository
	subRepo      *inmemory.InMemorySubAccountRepository

	// `flaky` chỉ được cắm vào service lãi, KHÔNG cắm vào OriginationService —
	// nếu cắm cả hai thì test phải "nạp đạn" sau khi giải ngân, dễ quên.
	flaky *flakyFacilityRepo

	ctx context.Context
}

// flakyFacilityRepo bọc port.LoanFacilityRepository, làm
// UpdateFacilityWithVersion trả lỗi xung đột phiên bản đúng `failures` lần đầu
// rồi mới uỷ thác cho repo thật.
//
// MÔ PHỎNG ĐÚNG HÀNH VI CỦA REPO THẬT: khi trả lỗi, nó KHÔNG ghi gì cả — giống
// `inmemory_loan_repo.go:190` (lệch version thì trả lỗi, bản ghi giữ nguyên).
// Nhờ vậy test chứng minh được điều mà test 14-02 đã chứng minh cho tiền: sau khi
// thử lại, lãi cộng ĐÚNG MỘT LẦN chứ không phải 2 hay 3 lần.
type flakyFacilityRepo struct {
	port.LoanFacilityRepository
	failures int
	attempts int
}

func (r *flakyFacilityRepo) UpdateFacilityWithVersion(ctx context.Context, f *entity.LoanFacility, expected int64) error {
	r.attempts++
	if r.failures > 0 {
		r.failures--
		return fmt.Errorf("%w: facility %s expected version %d (injected conflict)",
			entity.ErrOptimisticLockConflict, f.FacilityID, expected)
	}
	return r.LoanFacilityRepository.UpdateFacilityWithVersion(ctx, f, expected)
}

// dupRejectingAccrualRepo mô phỏng HAI lần chạy job SONG SONG cùng một ngày:
// lần ghi đầu bị repo từ chối trùng đúng như `UNIQUE (facility_id, trade_date)`
// ở tầng schema. Đây là con đường DUY NHẤT tới được nhánh ALREADY_RECORDED
// trong tuần tự — mọi lần gọi tuần tự đều bị chặn sớm hơn, ở cổng idempotency.
type dupRejectingAccrualRepo struct {
	port.LoanInterestAccrualRepository
	rejectNext int
}

func (r *dupRejectingAccrualRepo) Save(ctx context.Context, a *entity.LoanInterestAccrual) error {
	if r.rejectNext > 0 {
		r.rejectNext--
		return fmt.Errorf("%w: facility %s (injected concurrent duplicate)",
			entity.ErrLoanAccrualExists, a.FacilityID)
	}
	return r.LoanInterestAccrualRepository.Save(ctx, a)
}

// droppingLoanTxRepo làm rơi (không ghi) N bút toán sổ cái `INTEREST_ACCRUAL`
// đầu tiên — mô phỏng đúng cửa sổ hỏng của bất biến (D): bản ghi tích lũy đã
// ghi, nhưng bước ghi sổ cái chết. Dùng để chứng minh trạng thái hỏng đó
// BỊ BẮT ĐƯỢC bởi ReconcileAccrual thay vì nằm im.
type droppingLoanTxRepo struct {
	port.LoanTransactionRepository
	dropped         int
	droppedInterest decimal.Decimal
}

func (r *droppingLoanTxRepo) Save(ctx context.Context, tx *entity.LoanTransaction) error {
	if tx.TxType == entity.LoanTxInterestAccrual && r.dropped > 0 {
		r.dropped--
		r.droppedInterest = r.droppedInterest.Add(tx.InterestAmount)
		return nil
	}
	return r.LoanTransactionRepository.Save(ctx, tx)
}

func newAccrEnv(t *testing.T, wrapAccrual func(port.LoanInterestAccrualRepository) port.LoanInterestAccrualRepository) *accrEnv {
	t.Helper()
	ctx := context.Background()

	productRepo := inmemory.NewInMemoryLoanProductRepository()
	facilityRepo := inmemory.NewInMemoryLoanFacilityRepository()
	loanTxRepo := inmemory.NewInMemoryLoanTransactionRepository()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashTx := &recordingCashTxRepo{CashTransactionRepository: inmemory.NewInMemoryCashTransactionRepository()}
	baseAccrual := inmemory.NewInMemoryLoanAccrualRepository()

	var accrualPort port.LoanInterestAccrualRepository = baseAccrual
	if wrapAccrual != nil {
		accrualPort = wrapAccrual(baseAccrual)
	}

	// Hai sản phẩm CHỈ khác cơ số ngày — cùng lãi suất, cùng hạn mức, cùng kỳ
	// hạn. Nhờ vậy mọi khác biệt về lãi trong test chỉ có thể do cơ số ngày.
	require.NoError(t, productRepo.Save(ctx, accrProduct(accrProductACT365, entity.DayCountBasisACT365)))
	require.NoError(t, productRepo.Save(ctx, accrProduct(accrProduct30x360, entity.DayCountBasis30x360)))

	require.NoError(t, subRepo.Save(ctx, accrSubAccount(accrSubA)))
	require.NoError(t, subRepo.Save(ctx, accrSubAccount(accrSubB)))

	var subPort port.SubAccountRepository = subRepo
	flaky := &flakyFacilityRepo{LoanFacilityRepository: facilityRepo}

	return &accrEnv{
		svc: loan.NewInterestAccrualService(flaky, accrualPort, loanTxRepo),
		orig: loan.NewOriginationService(
			productRepo, facilityRepo, loanTxRepo, subPort, cashTx,
			security.NewRBACGuard(nil),
		),
		servicing: loan.NewServicingService(
			facilityRepo, loanTxRepo, subPort, cashTx,
			security.NewRBACGuard(nil),
		),
		engine:       loan.NewInterestEngine(),
		productRepo:  productRepo,
		facilityRepo: facilityRepo,
		accrualRepo:  accrualPort,
		baseAccrual:  baseAccrual,
		loanTxRepo:   loanTxRepo,
		subRepo:      subRepo,
		flaky:        flaky,
		ctx:          ctx,
	}
}

func accrProduct(code string, basis entity.DayCountBasis) *entity.LoanProduct {
	return &entity.LoanProduct{
		ProductCode:     code,
		ProductName:     "Vay ky quy TVKD - " + string(basis),
		AnnualRate:      decimal.RequireFromString(accrRate),
		MinAmount:       decimal.RequireFromString("1000000"),
		MaxAmount:       decimal.RequireFromString("100000000"),
		TenorDays:       90,
		DayCountBasis:   basis,
		RepaymentMethod: entity.RepaymentMethodBullet,
		Status:          "ACTIVE",
		MakerID:         "MAKER_PRODUCT_14",
		VersionID:       1,
	}
}

func accrSubAccount(no string) *entity.SubAccount {
	return &entity.SubAccount{
		SubAccountNo:    no,
		AccountNumber:   "045C000" + no[len(no)-4:],
		SubAccountType:  entity.SubAccountStandard,
		CashBalanceTVKD: decimal.Zero,
		CashBalanceMXV:  decimal.Zero,
		VersionID:       1,
		Status:          "ACTIVE",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
}

// fund đưa một hồ sơ từ PENDING_APPROVAL tới ACTIVE rồi giải ngân qua đúng
// service thật của 14-02 — KHÔNG chép lệch bản ghi. Ngày giải ngân là
// `time.Now()` (14-02 chốt snapshot tại lúc duyệt), nên mọi test dùng `dayAt`
// để suy ra ngày tính lãi TƯƠNG ĐỐI so với ngày đó.
func (e *accrEnv) fund(t *testing.T, facilityID, subAccountNo, productCode, amount string) {
	t.Helper()
	ctx := e.ctx
	_, err := e.orig.CreateFacility(ctx, loan.CreateFacilityInput{
		FacilityID:   facilityID,
		SubAccountNo: subAccountNo,
		ProductCode:  productCode,
		Amount:       decimal.RequireFromString(amount),
		MakerID:      accrMakerID,
	})
	require.NoError(t, err)
	require.NoError(t, e.orig.ApproveFacility(ctx, facilityID, accrCheckerID))
	_, err = e.orig.Disburse(ctx, loan.DisburseInput{
		FacilityID: facilityID,
		Amount:     decimal.RequireFromString(amount),
	})
	require.NoError(t, err)
}

// topUpCash mô phỏng khách bỏ tiền CỦA MÌNH vào tài khoản.
//
// Bắt buộc trước mọi trả lãi: sau giải ngên, số dư CHỈ bằng đúng gốc vay, nên
// khách không bao giờ đủ tiền trả lãi nếu không tự nạp thêm. Đây là tình huống
// nghiệp vụ thật (xem `servEnv.topUpCash` của 14-03), không phải kỹ thuật test.
func (e *accrEnv) topUpCash(t *testing.T, subAccountNo, amount string) {
	t.Helper()
	sub, err := e.subRepo.FindBySubAccountNo(e.ctx, subAccountNo)
	require.NoError(t, err)
	expectedVersion := sub.VersionID
	require.NoError(t, sub.DepositTVKD(decimal.RequireFromString(amount)))
	require.NoError(t, e.subRepo.UpdateBalanceWithVersion(e.ctx, sub, expectedVersion))
}

// origination là 00:00 UTC của ngày giải ngân — mốc mà engine tính lãi kế thừa.
func (e *accrEnv) origination(t *testing.T, facilityID string) time.Time {
	t.Helper()
	facility, err := e.facilityRepo.GetByID(e.ctx, facilityID)
	require.NoError(t, err)
	require.NotNil(t, facility.OriginationDate, "hồ sơ ACTIVE phải có ngày giải ngên")
	u := facility.OriginationDate.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

// dayAt trả về ngày giao dịch thứ n kể từ ngày giải ngân, chuẩn hóa 00:00 UTC.
// Dùng ngày giải ngân thật (không hard-code) nên test không phụ thuộc vào ngày
// hệ thống chạy — chạy lúc 23:59 hay 00:01 thì kết quả như nhau.
func (e *accrEnv) dayAt(t *testing.T, facilityID string, n int) time.Time {
	t.Helper()
	return e.origination(t, facilityID).AddDate(0, 0, n)
}

func (e *accrEnv) run(t *testing.T, day time.Time) *loan.AccrualRunResult {
	t.Helper()
	res, err := e.svc.RunAccrual(e.ctx, day)
	require.NoError(t, err)
	return res
}

func (e *accrEnv) facility(t *testing.T, facilityID string) *entity.LoanFacility {
	t.Helper()
	f, err := e.facilityRepo.GetByID(e.ctx, facilityID)
	require.NoError(t, err)
	return f
}

// setDueDate ghi đè ngày đến hạn để dựng được tình huống "đã trễ hạn".
// Ghi thẳng qua repo (không qua service) vì không có use case nào cho phép đổi
// kỳ hạn sau khi duyệt — đây là dữ liệu dựng sẵn cho test, giống
// `servEnv.setDueDate` của 14-03.
func (e *accrEnv) setDueDate(t *testing.T, facilityID string, due time.Time) {
	t.Helper()
	facility, err := e.facilityRepo.GetByID(e.ctx, facilityID)
	require.NoError(t, err)
	facility.DueDate = &due
	require.NoError(t, e.facilityRepo.Save(e.ctx, facility))
}

func (e *accrEnv) accruals(t *testing.T, facilityID string) []*entity.LoanInterestAccrual {
	t.Helper()
	rows, err := e.baseAccrual.ListByFacilityRange(e.ctx, facilityID,
		time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	return rows
}

// accrualTxs lấy đúng các bút toán sổ cái loại INTEREST_ACCRUAL.
func (e *accrEnv) accrualTxs(t *testing.T, facilityID string) []*entity.LoanTransaction {
	t.Helper()
	all, err := e.loanTxRepo.ListByFacility(e.ctx, facilityID)
	require.NoError(t, err)
	var out []*entity.LoanTransaction
	for _, tx := range all {
		if tx.TxType == entity.LoanTxInterestAccrual {
			out = append(out, tx)
		}
	}
	return out
}

// detail tìm một dòng chi tiết theo facility — trả về con trỏ để assert trực tiếp.
func detailByFacility(res *loan.AccrualRunResult, facilityID string) *loan.FacilityAccrualDetail {
	for i := range res.Facilities {
		if res.Facilities[i].FacilityID == facilityID {
			return &res.Facilities[i]
		}
	}
	return nil
}

// ==============================================================================
// InterestEngine — hàm thuần, test bằng bảng tình huống và phép tính tay
// ==============================================================================

// TestInterestEngine_Accrue_TableByBasis là trái tim của AC-4.
//
// Trường hợp `3 ngày gộp một kỳ` tồn tại để bắt lỗi làm tròn từng ngày rồi cộng:
// 3 × 16438.3562 = 49315.0686, còn đúng ra phải là 49315.0685. Chênh 0.0001 VND
// trên một hồ sơ, lặp lại mỗi ngày trên mọi hồ sơ của sàn.
func TestInterestEngine_Accrue_TableByBasis(t *testing.T) {
	tests := []struct {
		name      string
		principal string
		rate      string
		days      int
		basis     entity.DayCountBasis
		want      string
	}{
		{"ACT/365 1 ngày 50tr", accrPrincipal, accrRate, 1, entity.DayCountBasisACT365, accrInterest1DayACT365},
		{"30/360 1 ngày 50tr", accrPrincipal, accrRate, 1, entity.DayCountBasis30x360, accrInterest1Day30x360},
		{"ACT/365 2 ngày", accrPrincipal, accrRate, 2, entity.DayCountBasisACT365, accrInterest2DayACT365},
		{"ACT/365 3 ngày gộp MỘT kỳ", accrPrincipal, accrRate, 3, entity.DayCountBasisACT365, accrInterest3DayACT365},
		{"30/360 3 ngày", accrPrincipal, accrRate, 3, entity.DayCountBasis30x360, accrInterest3Day30x360},
		{
			// Task 2 của PLAN: 100.000.000 × 12% × 30 ngày.
			//   360.000.000 ÷ 365 = 986.301,369863… → 986301.3699
			//   360.000.000 ÷ 360 = 1.000.000 tròn
			name: "100tr × 12% × 30 ngày ACT/365", principal: "100000000", rate: "0.12", days: 30,
			basis: entity.DayCountBasisACT365, want: "986301.3699",
		},
		{
			name: "100tr × 12% × 30 ngày 30/360", principal: "100000000", rate: "0.12", days: 30,
			basis: entity.DayCountBasis30x360, want: "1000000.0000",
		},
		{
			// Ranh giới HalfUp: 0,01825 ÷ 365 = 0,00005 CHÍNH XÁC.
			// Cắt bỏ → 0.0000; làm tròn nửa ra xa → 0.0001. Chênh đúng 0.0001,
			// và là bằng chứng ta dùng HalfUp chứ không phải cắt bỏ âm thầm.
			name: "ranh giới HalfUp: 0,01825 ÷ 365 = 0,00005", principal: "1", rate: "0.01825", days: 1,
			basis: entity.DayCountBasisACT365, want: "0.0001",
		},
		{"gốc 0 → lãi 0", "0", accrRate, 1, entity.DayCountBasisACT365, accrZero},
		{"lãi suất 0 → lãi 0", accrPrincipal, "0", 1, entity.DayCountBasisACT365, accrZero},
	}

	engine := loan.NewInterestEngine()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := engine.Accrue(loan.AccrualParams{
				Principal:   decimal.RequireFromString(tt.principal),
				AnnualRate:  decimal.RequireFromString(tt.rate),
				DaysCounted: tt.days,
				Basis:       tt.basis,
			})
			require.NoError(t, err)
			// So sánh qua StringFixed(4) để khẳng định CẢ giá trị CẢ số chữ số
			// thập phân — `0` khác `0.0000` ở cột NUMERIC(18,4).
			assert.Equal(t, tt.want, got.StringFixed(4))
		})
	}
}

// TestInterestEngine_Accrue_AssociativityIndependentOfFloat
// Chứng minh Rule #1 bằng thuộc tính toán: nhân thập phân có tính kết hợp, nên
// (a × r × d) và (a × d) × r phải ra CÙNG một con số tuyệt đối. Nếu có float lọt
// vào, thứ tự nhân sẽ đổi kết quả ở chữ số thứ 15 trở đi — đủ để làm tròn 4 chữ
// số thập phân ra hai số khác nhau ở các giá trị biên. Số tiền lớn nhất mà
// NUMERIC(18,4) cho phép (9.999.999.999.9999) là ca nhọn nhất cho float64.
func TestInterestEngine_Accrue_AssociativityIndependentOfFloat(t *testing.T) {
	const maxNumeric184 = "9999999999.9999"
	engine := loan.NewInterestEngine()

	principal := decimal.RequireFromString(maxNumeric184)
	rate := decimal.RequireFromString("0.1234")
	days := decimal.NewFromInt(7)

	a, err := engine.Accrue(loan.AccrualParams{
		Principal: principal, AnnualRate: rate, DaysCounted: 7, Basis: entity.DayCountBasisACT365,
	})
	require.NoError(t, err)
	// Cùng phép tính, thứ tự nhân KHÁC — service và engine phải cho cùng kết quả.
	b, err := engine.Accrue(loan.AccrualParams{
		Principal: principal, AnnualRate: rate.Mul(days), DaysCounted: 1, Basis: entity.DayCountBasisACT365,
	})
	require.NoError(t, err)

	// Giá trị tuyệt đối: (9999999999.9999 × 0.1234) = 1233999999.99998866
	//   × 7                    = 8637999999.99992062
	//   ÷ 365                  = 23665753.424657317...
	assert.Equal(t, "23665753.4247", a.StringFixed(4))
	assert.Equal(t, a.StringFixed(4), b.StringFixed(4))
}

// TestInterestEngine_Accrue_GuardErrors — mỗi điều kiện biên một sentinel riêng
// (Task 3 của PLAN), không gộp về một lỗi chung.
func TestInterestEngine_Accrue_GuardErrors(t *testing.T) {
	tests := []struct {
		name    string
		params  loan.AccrualParams
		wantErr error
	}{
		{
			name: "ngày bằng 0",
			params: loan.AccrualParams{
				Principal: decimal.RequireFromString(accrPrincipal), AnnualRate: decimal.RequireFromString(accrRate),
				DaysCounted: 0, Basis: entity.DayCountBasisACT365,
			},
			wantErr: entity.ErrInvalidDaysCounted,
		},
		{
			name: "ngày âm",
			params: loan.AccrualParams{
				Principal: decimal.RequireFromString(accrPrincipal), AnnualRate: decimal.RequireFromString(accrRate),
				DaysCounted: -1, Basis: entity.DayCountBasisACT365,
			},
			wantErr: entity.ErrInvalidDaysCounted,
		},
		{
			name: "gốc âm",
			params: loan.AccrualParams{
				Principal: decimal.RequireFromString("-1"), AnnualRate: decimal.RequireFromString(accrRate),
				DaysCounted: 1, Basis: entity.DayCountBasisACT365,
			},
			wantErr: entity.ErrInvalidAmount,
		},
		{
			name: "lãi suất âm",
			params: loan.AccrualParams{
				Principal: decimal.RequireFromString(accrPrincipal), AnnualRate: decimal.RequireFromString("-0.01"),
				DaysCounted: 1, Basis: entity.DayCountBasisACT365,
			},
			wantErr: entity.ErrInvalidAmount,
		},
		{
			name: "cơ số rỗng",
			params: loan.AccrualParams{
				Principal: decimal.RequireFromString(accrPrincipal), AnnualRate: decimal.RequireFromString(accrRate),
				DaysCounted: 1, Basis: entity.DayCountBasis(""),
			},
			wantErr: entity.ErrInvalidDayCountBasis,
		},
		{
			// `DMDAY` là cơ số của LÃI TIỀN GỊ GỬI theo PRD mục 4.1.3 — dùng cho
			// lãi vay là nhầm nghiệp vụ. Ở đây chỉ cần engine từ chối mọi thứ
			// ngoài 30/360 và ACT/365.
			name: "DMDAY không được phép cho lãi vay",
			params: loan.AccrualParams{
				Principal: decimal.RequireFromString(accrPrincipal), AnnualRate: decimal.RequireFromString(accrRate),
				DaysCounted: 1, Basis: entity.DayCountBasis("DMDAY"),
			},
			wantErr: entity.ErrInvalidDayCountBasis,
		},
		{
			// Thứ tự kiểm tra được ghi trong `Accrue`: cơ số sai báo trước. Với
			// ngày = 0 VÀ cơ số sai, engine nói về cơ số — vì cơ số là lỗi cấu
			// hình, còn ngày = 0 chỉ là hệ quả. Test ghim thứ tự này lại.
			name: "cơ số sai báo trước ngày bằng 0",
			params: loan.AccrualParams{
				Principal: decimal.RequireFromString(accrPrincipal), AnnualRate: decimal.RequireFromString(accrRate),
				DaysCounted: 0, Basis: entity.DayCountBasis("DMDAY"),
			},
			wantErr: entity.ErrInvalidDayCountBasis,
		},
	}

	engine := loan.NewInterestEngine()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := engine.Accrue(tt.params)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
			// Lỗi KHÔNG được đi kèm một con số lãi nào — số 0 có thể bị nuốt
			// nhầm thành "lãi bằng không" và ghi vào sổ.
			assert.True(t, got.IsZero(), "lỗi phải trả về 0, không phải một giá trị lãi")
		})
	}
}

// TestInterestEngine_DayCount_Table — chuẩn hóa 00:00 UTC và biên đảo ngược.
func TestInterestEngine_DayCount_Table(t *testing.T) {
	day := func(y int, m time.Month, d int, hh int) time.Time {
		return time.Date(y, m, d, hh, 0, 0, 0, time.UTC)
	}
	tests := []struct {
		name     string
		from, to time.Time
		want     int
	}{
		{"cùng một ngày, khác giờ", day(2026, 3, 10, 0), day(2026, 3, 10, 23), 0},
		{"sang ngày kế", day(2026, 3, 10, 0), day(2026, 3, 11, 0), 1},
		{"30 ngày", day(2026, 3, 1, 0), day(2026, 3, 31, 0), 30},
		{"qua ranh giới tháng", day(2026, 1, 31, 0), day(2026, 2, 1, 0), 1},
		{"qua ranh giới năm (2026 không nhuận)", day(2025, 12, 31, 0), day(2026, 1, 1, 0), 1},
		{"qua ranh giới năm (2024 nhuận)", day(2024, 2, 28, 0), day(2024, 3, 1, 0), 2},
		{
			// Bẫy giờ: hợp đồng đến hạn 10:00 ngày D, đo lúc 09:00 ngày D+1.
			// Trừ thẳng hai mốc thời gian ra 23 giờ → 0 ngày trễ. Đã chuẩn hóa
			// thì ra 1 ngày, đúng nghĩa "đã qua một ngày lịch".
			name: "mốc trước 10:00 ngày hôm sau vẫn là 1 ngày",
			from: day(2026, 3, 10, 10), to: day(2026, 3, 11, 9), want: 1,
		},
	}

	engine := loan.NewInterestEngine()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := engine.DayCount(entity.DayCountBasisACT365, tt.from, tt.to)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestInterestEngine_DayCount_GuardErrors(t *testing.T) {
	engine := loan.NewInterestEngine()
	day := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)

	t.Run("ngày cuối trước ngày đầu", func(t *testing.T) {
		_, err := engine.DayCount(entity.DayCountBasisACT365, day.AddDate(0, 0, 5), day)
		assert.ErrorIs(t, err, entity.ErrInvalidDayCountRange)
	})
	t.Run("cơ số không hợp lệ", func(t *testing.T) {
		_, err := engine.DayCount(entity.DayCountBasis("DMDAY"), day, day.AddDate(0, 0, 1))
		assert.ErrorIs(t, err, entity.ErrInvalidDayCountBasis)
	})
}

// TestInterestEngine_DayCount_MatchesServicingDaysPastDue ghim bất biến dùng
// chung của 14-04: `DayCount` (số ngày tính lãi) và `daysPastDue` (ngày trễ hạn
// của 14-03) phải đếm CÙNG một bộ ngày. Nếu hai chỗ chuẩn hóa lệch nhau dù
// chỉ một giờ, lãi và DPD sẽ lệch nhau MỘT NGÀY trên cùng một sự kiện — và số
// ngày tính lãy thì quyết định tiền.
func TestInterestEngine_DayCount_MatchesServicingDaysPastDue(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)

	facility := env.facility(t, accrFacilityA)
	require.NotNil(t, facility.DueDate)
	// 10:00 ngày đến hạn — giờ khác 00:00 để lỗi chuẩn hóa lộ ra ngay.
	due := time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC)
	env.setDueDate(t, accrFacilityA, due)

	asOf := time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)
	days, err := env.engine.DayCount(entity.DayCountBasisACT365, due, asOf)
	require.NoError(t, err)

	outstanding, err := env.servicing.GetOutstanding(env.ctx, accrFacilityA, asOf)
	require.NoError(t, err)

	assert.Equal(t, 1, days, "số ngày tính lãi")
	assert.Equal(t, days, outstanding.DaysPastDue, "lãi và ngày trễ hạn phải đếm cùng một bộ ngày")
}

// ==============================================================================
// InterestAccrualService — bảng tình huống (a)…(i)
// ==============================================================================

// (a) Một ngày tính lãi: số tiền, số bản ghi, số bút toán, số dư hồ sơ.
func TestRunAccrual_SingleDay_AccruesExactInterest(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)

	res := env.run(t, env.dayAt(t, accrFacilityA, 1))

	require.Equal(t, 1, res.Processed)
	assert.Equal(t, 0, res.Skipped)
	require.Len(t, res.Facilities, 1)

	d := detailByFacility(res, accrFacilityA)
	require.NotNil(t, d)
	assert.False(t, d.Skipped)
	assert.Equal(t, 1, d.DaysCounted)
	assert.Equal(t, entity.DayCountBasisACT365, d.DayCountBasis)
	assert.Equal(t, accrRate, d.AnnualRate.String())
	assert.Equal(t, accrPrincipalFixed, d.Principal.StringFixed(4))
	assert.Equal(t, accrInterest1DayACT365, d.InterestAmount.StringFixed(4))
	assert.Equal(t, accrZero, d.AccruedBefore.StringFixed(4))
	assert.Equal(t, accrInterest1DayACT365, d.AccruedAfter.StringFixed(4))
	assert.Equal(t, accrInterest1DayACT365, res.TotalInterest.StringFixed(4))

	assert.Equal(t, accrInterest1DayACT365,
		env.facility(t, accrFacilityA).AccruedInterest.StringFixed(4))

	// Một bản ghi tích lũy, một bút toán sổ cái — và bút toán đó KHÔNG đụng gốc.
	rows := env.accruals(t, accrFacilityA)
	require.Len(t, rows, 1)
	assert.Equal(t, accrInterest1DayACT365, rows[0].InterestAmount.StringFixed(4))
	assert.Equal(t, accrPrincipalFixed, rows[0].Principal.StringFixed(4))

	txs := env.accrualTxs(t, accrFacilityA)
	require.Len(t, txs, 1)
	assert.Equal(t, accrZero, txs[0].Amount.StringFixed(4), "kỳ tích lũy không dịch chuyển gốc")
	assert.Equal(t, accrInterest1DayACT365, txs[0].InterestAmount.StringFixed(4))
	assert.Nil(t, txs[0].RefCashTransID, "bản ghi lãi không sinh dòng tiền")
	// `BalanceBefore == BalanceAfter == outstanding` giữ nguyên chuỗi balance
	// mà `ReconcileLedger` của 14-03 kiểm.
	assert.Equal(t, accrPrincipalFixed, txs[0].BalanceBefore.StringFixed(4))
	assert.Equal(t, accrPrincipalFixed, txs[0].BalanceAfter.StringFixed(4))

	recon, err := env.svc.ReconcileAccrual(env.ctx, accrFacilityA)
	require.NoError(t, err)
	assert.True(t, recon.IsBalanced)
	assert.Equal(t, accrZero, recon.AccrualDelta.StringFixed(4))
	assert.Equal(t, accrZero, recon.RecordedDelta.StringFixed(4))
}

// (b) AC-1: chạy lại CÙNG ngày — không cộng thêm, không ghi thêm dòng nào.
func TestRunAccrual_SameDateTwice_NoDoubleAccrual(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)
	day := env.dayAt(t, accrFacilityA, 1)

	first := env.run(t, day)
	accruedAfterFirst := env.facility(t, accrFacilityA).AccruedInterest
	rowsAfterFirst := len(env.accruals(t, accrFacilityA))
	txsAfterFirst := len(env.accrualTxs(t, accrFacilityA))

	second := env.run(t, day)

	assert.Equal(t, 0, second.Processed)
	assert.Equal(t, 1, second.Skipped)
	assert.Equal(t, "0.0000", second.TotalInterest.StringFixed(4))
	require.Len(t, second.Facilities, 1)
	d := detailByFacility(second, accrFacilityA)
	require.NotNil(t, d)
	assert.True(t, d.Skipped)
	assert.NotEmpty(t, d.SkipReason)
	assert.Equal(t, "0.0000", d.InterestAmount.StringFixed(4))
	assert.Equal(t, d.AccruedBefore.StringFixed(4), d.AccruedAfter.StringFixed(4),
		"dòng bị bỏ qua thì số dư hồ sơ không đổi")

	// Ba bằng chứng độc lập rằng KHÔNG có gì được ghi thêm lần nữa.
	assert.Equal(t, accruedAfterFirst.StringFixed(4),
		env.facility(t, accrFacilityA).AccruedInterest.StringFixed(4),
		"accrued_interest phải giữ nguyên sau lần chạy lại")
	assert.Len(t, env.accruals(t, accrFacilityA), rowsAfterFirst, "không thêm bản ghi tích lũy")
	assert.Len(t, env.accrualTxs(t, accrFacilityA), txsAfterFirst, "không thêm bút toán sổ cái")
	assert.Equal(t, first.TotalInterest.StringFixed(4), accrInterest1DayACT365)
}

// (c) AC-1: chạy ba lần cùng ngày — hai lần sau là no-op tuyệt đối.
func TestRunAccrual_ThreeTimes_SameDate_IdenticalResult(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)
	day := env.dayAt(t, accrFacilityA, 1)

	runs := make([]*loan.AccrualRunResult, 0, 3)
	for i := 0; i < 3; i++ {
		runs = append(runs, env.run(t, day))
	}

	assert.Equal(t, 1, runs[0].Processed)
	assert.Equal(t, 0, runs[1].Processed)
	assert.Equal(t, 0, runs[2].Processed)
	assert.Equal(t, accrInterest1DayACT365, runs[0].TotalInterest.StringFixed(4))
	assert.Equal(t, "0.0000", runs[1].TotalInterest.StringFixed(4))
	assert.Equal(t, "0.0000", runs[2].TotalInterest.StringFixed(4))
	assert.Len(t, env.accruals(t, accrFacilityA), 1)
	assert.Equal(t, accrInterest1DayACT365,
		env.facility(t, accrFacilityA).AccruedInterest.StringFixed(4))
}

// (d) AC-3: chạy T+2 rồi quay lại chạy T+1 — KHÔNG sinh lãi kép.
//
// Đây là ca nguy hiểm nhất của cả phase: nếu engine chạy lùi ngày, khách bị
// tính lãi hai lần trên cùng một đoạn thời gian, và sai đó không hoàn được.
func TestRunAccrual_BackdatedDate_NoCompoundInterest(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)

	day1 := env.dayAt(t, accrFacilityA, 1)
	day2 := env.dayAt(t, accrFacilityA, 2)
	day3 := env.dayAt(t, accrFacilityA, 3)

	// Ngày 1: 1 ngày tính lãi. Ngày 3: 2 ngày (gộp luôn ngày 2).
	r1 := env.run(t, day1)
	r3 := env.run(t, day3)
	require.Equal(t, 1, r1.Processed)
	require.Equal(t, 1, r3.Processed)
	assert.Equal(t, 2, detailByFacility(r3, accrFacilityA).DaysCounted, "T+3 tính trọn 2 ngày")
	assert.Equal(t, accrInterest1DayACT365, r1.TotalInterest.StringFixed(4))
	assert.Equal(t, accrInterest2DayACT365, r3.TotalInterest.StringFixed(4))

	// Quay lại chạy T+2 — ngày này CHƯA có bản ghi, nên chỉ có cổng idempotency
	// mới chặn được. Không được sinh thêm bất kỳ lãi nào.
	backdated := env.run(t, day2)
	assert.Equal(t, 0, backdated.Processed, "chạy lùi ngày tuyệt đối không được tích lũy")
	assert.Equal(t, 1, backdated.Skipped)
	assert.Equal(t, "0.0000", backdated.TotalInterest.StringFixed(4))

	// Tổng = 1 ngày + 2 ngày, đúng bằng 3 ngày tính trong MỘT kỳ — bằng chứng
	// bằng số rằng ngày 2 đã nằm trong kỳ T+1→T+3 và không bị tính hai lần.
	want := decimal.RequireFromString(accrInterest1DayACT365).
		Add(decimal.RequireFromString(accrInterest2DayACT365))
	assert.Equal(t, accrInterest3DayACT365, want.StringFixed(4))
	assert.Equal(t, accrInterest3DayACT365,
		env.facility(t, accrFacilityA).AccruedInterest.StringFixed(4))

	// Và không có bản ghi nào cho ngày 2.
	for _, row := range env.accruals(t, accrFacilityA) {
		assert.NotEqual(t, day2.Format("2006-01-02"), row.TradeDate.Format("2006-01-02"),
			"không được tạo bản ghi tích lũy cho ngày chạy lùi")
	}
	assert.Len(t, env.accruals(t, accrFacilityA), 2)
}

// (d') Job hỏng nhiều ngày rồi chạy lại: MỘT bản ghi gộp trọn khoảng thiếu.
// Đây là lý do 14-04 chọn "bỏ qua lùi ngày" thay vì "bù lễ từng ngày": job tự
// gộp được khoảng trống thay vì đòi người chạy lại từng ngày.
func TestRunAccrual_MissedDays_CaughtUpInSinglePeriod(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)

	res := env.run(t, env.dayAt(t, accrFacilityA, 3))

	require.Equal(t, 1, res.Processed)
	d := detailByFacility(res, accrFacilityA)
	require.NotNil(t, d)
	assert.Equal(t, 3, d.DaysCounted, "3 ngày hỏng phải gộp thành MỘT kỳ 3 ngày")
	assert.Equal(t, accrInterest3DayACT365, d.InterestAmount.StringFixed(4))
	assert.Len(t, env.accruals(t, accrFacilityA), 1, "một bản ghi, không phải ba")
}

// (e) Hết gốc thì không sinh lãi — kể cả khi lãi còn kẹt trên hồ sơ.
//
// Đạt được qua ĐƯỜNG THẬT của 14-03 (không chép lệch bản ghi): khách trả hết
// gốc nhưng chỉ trả 0 đồng lãi, hồ sơ vẫn ACTIVE vì còn lãi chưa thu.
func TestRunAccrual_ZeroOutstandingPrincipal_Skipped(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)

	day1 := env.dayAt(t, accrFacilityA, 1)
	env.run(t, day1)
	accruedBefore := env.facility(t, accrFacilityA).AccruedInterest
	require.True(t, accruedBefore.IsPositive())

	// Trả hết gốc, không trả lãi. Không cần nạp thêm tiền vì số dư sau giải
	// ngên đúng bằng gốc vay.
	_, err := env.servicing.Repay(env.ctx, loan.RepayInput{
		FacilityID:    accrFacilityA,
		PrincipalPart: decimal.RequireFromString(accrPrincipal),
		InterestPart:  decimal.Zero,
		TradeDate:     day1,
		MakerID:       accrMakerID,
		CheckerID:     accrCheckerID,
	})
	require.NoError(t, err)

	facility := env.facility(t, accrFacilityA)
	require.Equal(t, entity.LoanStatusActive, facility.Status, "còn lãi kẹt thì chưa được tất toán")
	require.True(t, facility.OutstandingPrincipal.IsZero())
	accruedAfterRepay := facility.AccruedInterest

	res := env.run(t, env.dayAt(t, accrFacilityA, 2))

	assert.Equal(t, 0, res.Processed, "gốc bằng 0 thì không có gì để sinh lãi")
	assert.Equal(t, 1, res.Skipped)
	require.Len(t, res.Facilities, 1)
	d := detailByFacility(res, accrFacilityA)
	require.NotNil(t, d)
	assert.True(t, d.Skipped)
	assert.Equal(t, "NO_OUTSTANDING_PRINCIPAL", d.SkipReason)
	assert.Equal(t, accruedAfterRepay.StringFixed(4),
		env.facility(t, accrFacilityA).AccruedInterest.StringFixed(4),
		"lãi kẹt không được tự lớn thêm")
	assert.Len(t, env.accruals(t, accrFacilityA), 1)
}

// (f) Hồ sơ không ACTIVE không vào vòng lặp — chứng minh bằng việc hồ sơ còn
// lại vẫn được xử lý trong CÙNG một lần chạy.
func TestRunAccrual_SkipsNonActiveFacilities(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)
	env.fund(t, accrFacilityB, accrSubB, accrProductACT365, accrPrincipal)

	// Tất toán hồ sơ B: cần tiền trả cả gốc lẫn lãi nên phải nạp thêm.
	env.run(t, env.dayAt(t, accrFacilityB, 1))
	env.topUpCash(t, accrSubB, "10000000")
	_, err := env.servicing.SettleEarly(env.ctx, loan.SettleEarlyInput{
		FacilityID: accrFacilityB,
		TradeDate:  env.dayAt(t, accrFacilityB, 1),
		MakerID:    accrMakerID,
		CheckerID:  accrCheckerID,
	})
	require.NoError(t, err)
	require.Equal(t, entity.LoanStatusSettled, env.facility(t, accrFacilityB).Status)

	res := env.run(t, env.dayAt(t, accrFacilityA, 2))

	assert.Equal(t, 1, res.Processed)
	assert.Equal(t, 0, res.Skipped, "hồ sơ SETTLED không được tính là bị bỏ qua — nó không vào vòng lặp")
	require.Len(t, res.Facilities, 1, "báo cáo chỉ liệt kê hồ sơ ACTIVE")
	assert.Equal(t, accrFacilityA, res.Facilities[0].FacilityID)
	assert.Len(t, env.accruals(t, accrFacilityB), 1, "hồ sơ SETTLED không sinh bản ghi mới")
}

// (g) AC-2: cơ số ngày đến từ SẢN PHẨM, nên hai hồ sơ giống nhau cho hai con số.
func TestRunAccrual_BasisComesFromProduct(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)
	env.fund(t, accrFacilityB, accrSubB, accrProduct30x360, accrPrincipal)

	res := env.run(t, env.dayAt(t, accrFacilityA, 1))

	require.Equal(t, 2, res.Processed)
	dA := detailByFacility(res, accrFacilityA)
	dB := detailByFacility(res, accrFacilityB)
	require.NotNil(t, dA)
	require.NotNil(t, dB)
	assert.Equal(t, entity.DayCountBasisACT365, dA.DayCountBasis)
	assert.Equal(t, entity.DayCountBasis30x360, dB.DayCountBasis)
	assert.Equal(t, accrInterest1DayACT365, dA.InterestAmount.StringFixed(4))
	assert.Equal(t, accrInterest1Day30x360, dB.InterestAmount.StringFixed(4))
	assert.Equal(t, accrInterestBoth1Day, res.TotalInterest.StringFixed(4))

	assert.Equal(t, accrInterest1DayACT365,
		env.facility(t, accrFacilityA).AccruedInterest.StringFixed(4))
	assert.Equal(t, accrInterest1Day30x360,
		env.facility(t, accrFacilityB).AccruedInterest.StringFixed(4))
}

// (g') Sản phẩm đổi lãi suất sau ngày duyệt thì khoản vay cũ giữ lãi suất cũ.
// Điều này quan trọng với TIỀN: đọc lại sản phẩm lúc tích lũy là cách nhanh
// nhất để thu lãi sai so với hợp đồng đã ký.
func TestRunAccrual_ProductRateChangedAfterApproval_KeepsOldRate(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)

	// Nâng lãi suất sản phẩm lên 24% SAU khi hồ sơ đã được duyệt.
	updated := accrProduct(accrProductACT365, entity.DayCountBasisACT365)
	updated.AnnualRate = decimal.RequireFromString("0.24")
	require.NoError(t, env.productRepo.Save(env.ctx, updated))

	res := env.run(t, env.dayAt(t, accrFacilityA, 1))

	require.Equal(t, 1, res.Processed)
	d := detailByFacility(res, accrFacilityA)
	require.NotNil(t, d)
	assert.Equal(t, accrRate, d.AnnualRate.String(), "lãi suất phải lấy từ snapshot khi duyệt")
	assert.Equal(t, accrInterest1DayACT365, d.InterestAmount.StringFixed(4))
}

// (h) AC-4: tranh chấp version → retry, và lãi cộng ĐÚNG MỘT LẦN.
func TestRunAccrual_VersionConflict_RetriesAndAddsInterestExactlyOnce(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)

	// "Nạp đạn" SAU khi giải ngên — nếu nạp trước, lần giải ngân của 14-02 đã
	// đụng version và test thất bại vì lý do không liên quan.
	env.flaky.failures = 2

	res := env.run(t, env.dayAt(t, accrFacilityA, 1))

	assert.Equal(t, 1, res.Processed)
	assert.Equal(t, 3, env.flaky.attempts, "1 lần đụng + 2 lần thử lại")
	assert.Equal(t, accrInterest1DayACT365,
		env.facility(t, accrFacilityA).AccruedInterest.StringFixed(4),
		"lãi phải cộng đúng MỘT lần, không phải 3 lần")
	assert.Len(t, env.accruals(t, accrFacilityA), 1, "retry KHÔNG được tạo bản ghi tích lũy thứ hai")
	assert.Len(t, env.accrualTxs(t, accrFacilityA), 1, "retry KHÔNG được tạo bút toán thứ hai")
}

// (h') Tranh chấp kéo dài quá hạn mức thử lại → báo lỗi, KHÔNG im lặng.
// Và trạng thái hỏng phải BỊ BẮT ĐƯỢC, không nằm im: đây là bằng chứng cho giới
// hạn "chưa có UnitOfWork" đã ghi ở đầu file — hỏng thì THIẾU, và `ReconcileAccrual`
// thấy được ngay ngày nào thiếu.
func TestRunAccrual_PersistentVersionConflict_FailsAndIsDetectable(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)
	day := env.dayAt(t, accrFacilityA, 1)

	env.flaky.failures = 999 // vượt maxOptimisticAttempts
	res, err := env.svc.RunAccrual(env.ctx, day)

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrOptimisticLockConflict)
	assert.Nil(t, res)
	assert.Equal(t, "0.0000",
		env.facility(t, accrFacilityA).AccruedInterest.StringFixed(4),
		"số dư hồ sơ không được động khi bước cuối thất bại")

	// Bản ghi tích lũy đã ghi, nên lần chạy lại sẽ bị cổng idempotency chặn —
	// tức phần bị THIẾU là số dư hồ sơ. `ReconcileAccrual` phải bắt được.
	assert.Len(t, env.accruals(t, accrFacilityA), 1)

	recon, err := env.svc.ReconcileAccrual(env.ctx, accrFacilityA)
	require.NoError(t, err)
	assert.False(t, recon.IsBalanced, "trạng thái hỏng phải bị đối soát bắt, không được ở trạng thái im lặng")
	assert.Equal(t, accrInterest1DayACT365, recon.RecordedDelta.StringFixed(4),
		"sổ cái có lãi nhưng số dư hồ sơ chưa có")
	assert.Equal(t, "0.0000", recon.AccrualDelta.StringFixed(4), "hai sổ lãi khớp nhau")
	assert.Empty(t, recon.UnpairedDates, "cùng một ngày thì không lệch ngày — lệch ở SỐ TIỀN")

	// Lần chạy lại không được sửa được (bỏ qua theo cổng idempotency) và cũng
	// không được tích lũy thêm — lệch thì bị kẹt, thừa thì không ai gỡ được.
	again := env.run(t, day)
	assert.Equal(t, 0, again.Processed)
	assert.Equal(t, "0.0000",
		env.facility(t, accrFacilityA).AccruedInterest.StringFixed(4))
}

// (h2) Cửa sổ hỏng thứ hai: bản ghi tích lũy có, bút toán sổ cái KHÔNG.
// `ReconcileAccrual` phải ra đúng ngày bị mất.
func TestReconcileAccrual_DetectsMissingLedgerRow(t *testing.T) {
	base := inmemory.NewInMemoryLoanAccrualRepository()
	dropping := &droppingLoanTxRepo{LoanTransactionRepository: inmemory.NewInMemoryLoanTransactionRepository()}

	ctx := context.Background()
	productRepo := inmemory.NewInMemoryLoanProductRepository()
	facilityRepo := inmemory.NewInMemoryLoanFacilityRepository()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashTx := inmemory.NewInMemoryCashTransactionRepository()
	require.NoError(t, productRepo.Save(ctx, accrProduct(accrProductACT365, entity.DayCountBasisACT365)))
	require.NoError(t, subRepo.Save(ctx, accrSubAccount(accrSubA)))

	orig := loan.NewOriginationService(productRepo, facilityRepo, dropping, subRepo, cashTx, security.NewRBACGuard(nil))
	svc := loan.NewInterestAccrualService(facilityRepo, base, dropping)

	_, err := orig.CreateFacility(ctx, loan.CreateFacilityInput{
		FacilityID: accrFacilityA, SubAccountNo: accrSubA, ProductCode: accrProductACT365,
		Amount: decimal.RequireFromString(accrPrincipal), MakerID: accrMakerID,
	})
	require.NoError(t, err)
	require.NoError(t, orig.ApproveFacility(ctx, accrFacilityA, accrCheckerID))
	_, err = orig.Disburse(ctx, loan.DisburseInput{
		FacilityID: accrFacilityA, Amount: decimal.RequireFromString(accrPrincipal),
	})
	require.NoError(t, err)

	facility, err := facilityRepo.GetByID(ctx, accrFacilityA)
	require.NoError(t, err)
	u := facility.OriginationDate.UTC()
	day := time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)

	// Rơi đúng một bút toán INTEREST_ACCRUAL: bản ghi tích lũy ghi được,
	// bước ghi sổ cái thì không.
	dropping.dropped = 1
	res, err := svc.RunAccrual(ctx, day)
	require.NoError(t, err)
	require.Equal(t, 1, res.Processed)
	assert.Equal(t, accrInterest1DayACT365, dropping.droppedInterest.StringFixed(4))
	assert.Equal(t, accrInterest1DayACT365,
		facilityRepoMustGet(t, facilityRepo, accrFacilityA).AccruedInterest.StringFixed(4))

	recon, err := svc.ReconcileAccrual(ctx, accrFacilityA)
	require.NoError(t, err)
	assert.False(t, recon.IsBalanced)
	assert.Equal(t, accrInterest1DayACT365, recon.AccrualDelta.StringFixed(4),
		"bản ghi tích lũy có, sổ cái không")
	// Quy ước dấu: RecordedDelta = LedgerTotal − RecordedAccrued. Sổ cái rỗng
	// (0) còn số dư hồ sơ đã cộng lãi → delta ÂM. Dấu âm là thông tin: đây là
	// "sổ cái thiếu", đối xứng với trường hợp trước (số dư hồ sơ thiếu → dương).
	assert.Equal(t, "-"+accrInterest1DayACT365, recon.RecordedDelta.StringFixed(4),
		"số dư hồ sơ có lãi nhưng sổ cái chưa ghi")
	assert.Equal(t, []string{day.Format("2006-01-02")}, recon.UnpairedDates,
		"phải chỉ ra ĐÍCH DANH ngày bị mất, không chỉ nói tổng lệch")
}

func facilityRepoMustGet(t *testing.T, repo port.LoanFacilityRepository, id string) *entity.LoanFacility {
	t.Helper()
	f, err := repo.GetByID(context.Background(), id)
	require.NoError(t, err)
	return f
}

// (i) AC-5: tổng luôn bằng tổng các dòng chi tiết — kể cả khi có dòng bị bỏ qua.
func TestRunAccrual_TotalInterestEqualsSumOfDetails(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)
	env.fund(t, accrFacilityB, accrSubB, accrProduct30x360, accrPrincipal)

	day := env.dayAt(t, accrFacilityA, 1)
	first := env.run(t, day)
	require.Equal(t, 2, first.Processed)

	// Lần chạy thứ hai: cả hai hồ sơ đều bị bỏ qua, tổng phải bằng 0 CHỚT.
	second := env.run(t, day)
	assert.Equal(t, 2, second.Skipped)

	for _, res := range []*loan.AccrualRunResult{first, second} {
		sum := decimal.Zero
		for _, d := range res.Facilities {
			sum = sum.Add(d.InterestAmount)
		}
		assert.Equal(t, res.TotalInterest.StringFixed(4), sum.StringFixed(4),
			"TotalInterest phải bằng TỔNG các dòng chi tiết, kể cả dòng bị bỏ qua")
	}
}

// HAI lần chạy SONG SONG cùng ngày: kẻ chậm chân thua ở ràng buộc UNIQUE, báo
// "đã có rồi" chứ không làm job sập và không ghi bút toán thừa.
func TestRunAccrual_ConcurrentDuplicate_ReportsAlreadyRecorded(t *testing.T) {
	dup := &dupRejectingAccrualRepo{}
	env := newAccrEnv(t, func(base port.LoanInterestAccrualRepository) port.LoanInterestAccrualRepository {
		dup.LoanInterestAccrualRepository = base
		return dup
	})
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)

	dup.rejectNext = 1
	res := env.run(t, env.dayAt(t, accrFacilityA, 1))

	assert.Equal(t, 0, res.Processed)
	assert.Equal(t, 1, res.Skipped)
	require.Len(t, res.Facilities, 1)
	d := detailByFacility(res, accrFacilityA)
	require.NotNil(t, d)
	assert.True(t, d.Skipped)
	assert.Equal(t, "ALREADY_RECORDED", d.SkipReason)
	assert.Equal(t, "0.0000", d.InterestAmount.StringFixed(4))

	// Thua ở khoá UNIQUE thì KHÔNG được ghi tiếp bút toán sổ cái, cũng không
	// được cộng vào số dư hồ sơ — nếu không thì lỗi duy nhất lại tạo ra lãi kép.
	assert.Empty(t, env.accrualTxs(t, accrFacilityA))
	assert.Equal(t, "0.0000",
		env.facility(t, accrFacilityA).AccruedInterest.StringFixed(4))
	assert.Empty(t, env.accruals(t, accrFacilityA))
}

// Không có hồ sơ ACTIVE nào → kết quả RỖNG NHƯNG HỢP LỆ, không phải lỗi.
// Một job hằng ngày chạy trên sàn rỗng là chuyện bình thường, không phải sự cố.
func TestRunAccrual_NoActiveFacilities(t *testing.T) {
	env := newAccrEnv(t, nil)
	res := env.run(t, time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC))

	assert.Equal(t, 0, res.Processed)
	assert.Equal(t, 0, res.Skipped)
	assert.Equal(t, "0.0000", res.TotalInterest.StringFixed(4))
	assert.NotNil(t, res.Facilities, "danh sách rỗng vẫn phải khác nil để người gọi lặp không lỗi")
	assert.Empty(t, res.Facilities)
}

// `tradeDate` zero → dùng đồng hồ của service (đúng tiền lệ 14-03), và trả về
// ngày ĐÃ CHUẨN HÓA 00:00 UTC chứ không phải giờ thô của người gọi.
func TestRunAccrual_ZeroTradeDate_FallsBackToNow(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)

	before := utcMidnightUTC(time.Now())
	res, err := env.svc.RunAccrual(env.ctx, time.Time{})
	after := utcMidnightUTC(time.Now())
	require.NoError(t, err)

	// So với hai mốc trước/sau để chịu được cả trường hợp đồng hồ lăn qua nửa
	// đêm đúng lúc gọi.
	assert.True(t, res.TradeDate.Equal(before) || res.TradeDate.Equal(after),
		"ngày chạy phải là 00:00 UTC của hôm nay, nhận được %s", res.TradeDate)
	assert.Equal(t, 0, res.TradeDate.Hour())
	assert.Equal(t, 0, res.TradeDate.Minute())
}

// Giờ trong ngày KHÔNG được làm đổi con số: cùng một ngày giao dịch thì lãi
// như nhau, dù job chạy lúc 00:05 hay 23:55.
func TestRunAccrual_TimeOfDayDoesNotChangeResult(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)
	day1 := env.dayAt(t, accrFacilityA, 1)

	early := env.run(t, day1.Add(5*time.Minute))
	late := env.run(t, day1.Add(23*time.Hour+55*time.Minute))

	assert.Equal(t, accrInterest1DayACT365, early.TotalInterest.StringFixed(4))
	assert.Equal(t, "0.0000", late.TotalInterest.StringFixed(4),
		"lần thứ hai rơi vào cổng idempotency vì CÙNG một ngày giao dịch")
	assert.Equal(t, day1, early.TradeDate)
	assert.Equal(t, day1, late.TradeDate, "TradeDate phải là ngày đã chuẩn hóa")
}

// Thiếu snapshot điều khoản hợp đồng → báo lỗi, KHÔNG đoán. Đoán ở đây là bịa số
// tiền: job sẽ âm thầm thu lãi theo một lãi suất không hề có trong hợp đồng.
func TestRunAccrual_MissingSnapshot_FailsLoudlyWithNoWrites(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)

	// Dựng lại hồ sơ nhưng bỏ snapshot lãi suất (giữ nguyên version) rồi ghi lại.
	broken := *env.facility(t, accrFacilityA)
	broken.RateSnapshot = nil
	require.NoError(t, env.facilityRepo.Save(env.ctx, &broken))

	accruedBefore := env.facility(t, accrFacilityA).AccruedInterest
	res, err := env.svc.RunAccrual(env.ctx, env.dayAt(t, accrFacilityA, 1))

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrLoanContractTermsNotSnapshotted)
	assert.Nil(t, res)
	assert.Empty(t, env.accruals(t, accrFacilityA), "lỗi dữ liệu không được ghi bản ghi nào")
	assert.Empty(t, env.accrualTxs(t, accrFacilityA))
	assert.Equal(t, accruedBefore.StringFixed(4),
		env.facility(t, accrFacilityA).AccruedInterest.StringFixed(4))
}

// Hồ sơ không tồn tại trong `ReconcileAccrual` → sentinel, không phải con số 0
// khiến người đọc tưởng là "đã cân bằng".
func TestReconcileAccrual_UnknownFacility_Errors(t *testing.T) {
	env := newAccrEnv(t, nil)
	recon, err := env.svc.ReconcileAccrual(env.ctx, "FAC-KHONG-TON-TAI")

	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrLoanFacilityNotFound)
	assert.Nil(t, recon)
}

// Hồ sơ chưa từng có kỳ tính lãi nào → cân bằng (mọi vế đều bằng 0).
func TestReconcileAccrual_NoAccrualsYet_IsBalanced(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)

	recon, err := env.svc.ReconcileAccrual(env.ctx, accrFacilityA)
	require.NoError(t, err)
	assert.True(t, recon.IsBalanced)
	assert.Equal(t, 0, recon.AccrualRowCount)
	assert.Equal(t, 0, recon.LedgerRowCount)
	assert.Equal(t, "0.0000", recon.AccrualDelta.StringFixed(4))
	assert.Equal(t, "0.0000", recon.RecordedDelta.StringFixed(4))
	assert.Empty(t, recon.UnpairedDates)
}

// AC-1 mở rộng: đối soát phải CÂN BẰNG ở MỌI mốc, không chỉ sau lần chạy đầu.
func TestReconcileAccrual_BalancedAtEveryMilestone(t *testing.T) {
	env := newAccrEnv(t, nil)
	env.fund(t, accrFacilityA, accrSubA, accrProductACT365, accrPrincipal)
	env.topUpCash(t, accrSubA, "20000000")

	for n := 1; n <= 3; n++ {
		day := env.dayAt(t, accrFacilityA, n)
		env.run(t, day)

		recon, err := env.svc.ReconcileAccrual(env.ctx, accrFacilityA)
		require.NoError(t, err, "mốc ngày %d", n)
		assert.True(t, recon.IsBalanced, "mốc ngày %d", n)
		assert.Equal(t, n, recon.AccrualRowCount, "mốc ngày %d", n)
		assert.Equal(t, n, recon.LedgerRowCount, "mốc ngày %d", n)
		assert.Equal(t, "0.0000", recon.AccrualDelta.StringFixed(4), "mốc ngày %d", n)
		assert.Equal(t, "0.0000", recon.RecordedDelta.StringFixed(4), "mốc ngày %d", n)

		// Số dư hồ sơ phải bằng tổng lãi đã ghi — ba biểu diễn cùng một con số.
		assert.Equal(t, recon.AccrualTotal.StringFixed(4),
			env.facility(t, accrFacilityA).AccruedInterest.StringFixed(4), "mốc ngày %d", n)
	}

	// Trả một phần lãi: `loan_facilities.accrued_interest` giảm, nên hai vế còn
	// lệch ĐÚNG BẰNG số lãi vừa thu — và đối soát phải nói ra, không giấu.
	_, err := env.servicing.Repay(env.ctx, loan.RepayInput{
		FacilityID:   accrFacilityA,
		InterestPart: decimal.RequireFromString("10000"),
		TradeDate:    env.dayAt(t, accrFacilityA, 3),
		MakerID:      accrMakerID,
		CheckerID:    accrCheckerID,
	})
	require.NoError(t, err)

	recon, err := env.svc.ReconcileAccrual(env.ctx, accrFacilityA)
	require.NoError(t, err)
	assert.Equal(t, "0.0000", recon.AccrualDelta.StringFixed(4), "hai sổ lãi vẫn khớp nhau")
	assert.Equal(t, "10000.0000", recon.RecordedDelta.StringFixed(4),
		"số dư hồ sơ thấp hơn sổ lãi đúng bằng khoản lãi đã thu")
}

// utcMidnightUTC là bản sao chính xác của `utcMidnight` trong gói `loan`, dựng
// lại ở đây vì hàm đó unexported. Nếu hai bản lệch nhau thì test (bên trên) đỏ
// — đó chính là điều ta muốn: quy ước ngày giao dịch phải là MỘT.
func utcMidnightUTC(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}
