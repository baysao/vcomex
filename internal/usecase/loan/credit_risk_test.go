package loan_test

import (
	"context"
	"strconv"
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
// Phase 14 - Plan 14-05: test cho quản trị rủi ro tín dụng
// ==============================================================================
// Bảng tình huống theo task 5 của PLAN:
//   (a) chưa đến hạn, (b) trễ 45 ngày, (c) trễ 91 ngày, (d) trễ 200 ngày,
//   (e) tổng khớp tổng chi tiết, (f) 4 chiều tổng hợp, (g) SETTLED bị loại,
//   (h) FlagBadDebt idempotent, (i) KHÔNG ghi MarginViolation.
//
// Nguyên tắc dựng dữ liệu: mọi ngày trong test đều S�UY RA từ hồ sơ thật
// (`dueAt`) chứ không hard-code, nên test không phụ thuộc ngày hệ thống chạy.
// Mọi khẳng định về idempotency so SỐ (đếm bút toán, đếm hồ sơ chuyển trạng
// thái), không dựa vào `err == nil` — vì "không lỗi" thì đúng ngay cả khi
// ghi hai lần.
// ==============================================================================

const (
	crProductACT = "VAY_KQ_ACT365"
	crProduct360 = "VAY_KQ_30X360"
	crSubA       = "045C-CR-0101"
	crSubB       = "045C-CR-0102"
	crSubC       = "045C-CR-0103"
	crFacA       = "FAC-CR-0101"
	crFacB       = "FAC-CR-0102"
	crFacC       = "FAC-CR-0103"
	crFacDraft   = "FAC-CR-0105"
	crFacPending = "FAC-CR-0106"
	crMakerID    = "MAKER_OPS_11"
	crCheckerID  = "CHECKER_OPS_12"

	// Gốc vay dùng chung. Số dư sau giải ngên = đúng gốc (không cộng lãi),
	// nên `outstanding` của mọi hồ sơ đều bằng hằng này.
	crPrincipal      = "50000000"
	crPrincipalFixed = "50000000.0000"
	// 3 hồ sơ cùng gốc: 50.000.000 × 3
	crPrincipalSum3 = "150000000.0000"
	crZero          = "0.0000"

	// Lãi 1 ngày tính sẵn để dựng `accrued_interest` khác 0: 50.000.000 × 0,12
	// ÷ 365 = 16.438,35616438… → 16438.3562. Dùng giá trị này để chứng minh
	// `total_exposure = total_outstanding + total_accrued_interest` khác hẳn
	// `total_outstanding` — nếu lãi luôn bằng 0, phép cộng ở AC-3 sẽ pass
	// một cách vô nghĩa.
	crAccrued1Day = "16438.3562"
	// Ba hồ sơ cùng lãi 1 ngày: 16438,3562 × 3 = 49.315,0686 → 49315.0686
	crAccruedAll3 = "49315.0686"
	// Một hồ sơ: 50.000.000 + 16.438,3562
	crOneFacilityExposure = "50016438.3562"
)

// ── môi trường test ──────────────────────────────────────────────────────────

// crEnv gom dependency cho một kịch bản rủi ro tín dụng.
//
// Dựng RIÊNG thay vì dùng `accrEnv` của 14-04: 14-05 cần
// `InMemoryRiskRepository` (để chứng minh KHÔNG có MarginViolation nào được
// ghi) và không cần `LoanInterestAccrualRepository` (cờ nợ xấu không ghi lãi).
type crEnv struct {
	svc     *loan.CreditRiskService
	orig    *loan.OriginationService
	serv    *loan.ServicingService
	product *inmemory.InMemoryLoanProductRepository
	facRepo *inmemory.InMemoryLoanFacilityRepository
	loanTx  *inmemory.InMemoryLoanTransactionRepository
	sub     *inmemory.InMemorySubAccountRepository
	// riskRepo CỐ Ý không nối vào svc — nó tồn tại để test soi sau khi chạy.
	riskRepo port.RiskRepository
	flaky    *flakyFacilityRepo
}

func newCrEnv(t *testing.T) *crEnv {
	t.Helper()
	ctx := context.Background()

	productRepo := inmemory.NewInMemoryLoanProductRepository()
	facilityRepo := inmemory.NewInMemoryLoanFacilityRepository()
	loanTxRepo := inmemory.NewInMemoryLoanTransactionRepository()
	subRepo := inmemory.NewInMemorySubAccountRepository()
	cashTx := &recordingCashTxRepo{CashTransactionRepository: inmemory.NewInMemoryCashTransactionRepository()}

	require.NoError(t, productRepo.Save(ctx, crProduct(crProductACT, entity.DayCountBasisACT365)))
	require.NoError(t, productRepo.Save(ctx, crProduct(crProduct360, entity.DayCountBasis30x360)))

	for _, no := range []string{crSubA, crSubB, crSubC} {
		require.NoError(t, subRepo.Save(ctx, crSubAccount(no)))
	}

	flaky := &flakyFacilityRepo{LoanFacilityRepository: facilityRepo}
	var subPort port.SubAccountRepository = subRepo

	return &crEnv{
		// KHÔNG truyền RiskRepository: constructor không có tham số đó. Đó là
		// cách AC-4 được chứng minh ở MỨC BIÊN DỊCH, chứ không phải lời hứa.
		svc:      loan.NewCreditRiskService(flaky, loanTxRepo),
		product:  productRepo,
		facRepo:  facilityRepo,
		loanTx:   loanTxRepo,
		sub:      subRepo,
		riskRepo: inmemory.NewInMemoryRiskRepository(),
		flaky:    flaky,
		orig: loan.NewOriginationService(
			productRepo, facilityRepo, loanTxRepo, subPort, cashTx,
			security.NewRBACGuard(nil),
		),
		serv: loan.NewServicingService(
			facilityRepo, loanTxRepo, subPort, cashTx,
			security.NewRBACGuard(nil),
		),
	}
}

func crProduct(code string, basis entity.DayCountBasis) *entity.LoanProduct {
	return &entity.LoanProduct{
		ProductCode: code,
		ProductName: "Vay ky quy TVKD - " + string(basis),
		AnnualRate:  decimal.RequireFromString(accrRate),
		MinAmount:   decimal.RequireFromString("1000000"),
		MaxAmount:   decimal.RequireFromString("100000000"),
		// Kỳ hạn 90 ngày ⇒ `due_date` = ngày duyệt + 90. Hồ sơ "trễ 91 ngày"
		// tức đo ~181 ngày sau ngày duyệt.
		TenorDays:       90,
		DayCountBasis:   basis,
		RepaymentMethod: entity.RepaymentMethodBullet,
		Status:          "ACTIVE",
		MakerID:         "MAKER_PRODUCT_14",
		VersionID:       1,
	}
}

func crSubAccount(no string) *entity.SubAccount {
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

// fund đưa hồ sơ từ PENDING_APPROVAL tới ACTIVE rồi giải ngân qua service thật
// của 14-02 — KHÔNG chép lệch bản ghi.
func (e *crEnv) fund(t *testing.T, facilityID, subAccountNo, productCode, amount string) {
	t.Helper()
	ctx := context.Background()
	_, err := e.orig.CreateFacility(ctx, loan.CreateFacilityInput{
		FacilityID:   facilityID,
		SubAccountNo: subAccountNo,
		ProductCode:  productCode,
		Amount:       decimal.RequireFromString(amount),
		MakerID:      crMakerID,
	})
	require.NoError(t, err)
	require.NoError(t, e.orig.ApproveFacility(ctx, facilityID, crCheckerID))
	_, err = e.orig.Disburse(ctx, loan.DisburseInput{
		FacilityID: facilityID,
		Amount:     decimal.RequireFromString(amount),
	})
	require.NoError(t, err)
}

// topUpCash mô phỏng khách bỏ tiền CỦA MÌNH vào tài khoản.
//
// Bắt buộc trước mọi khoản chi > gốc vay: sau giải ngân, số dư CHỈ bằng đúng
// gốc vay, nên khách không bao giờ đủ tiền trả lãi nếu không tự nạp thêm. Đây
// là tình huống nghiệp vụ thật (xem `accrEnv.topUpCash` của 14-04), không phải
// kỹ thuật test.
func (e *crEnv) topUpCash(t *testing.T, subAccountNo, amount string) {
	t.Helper()
	ctx := context.Background()
	sub, err := e.sub.FindBySubAccountNo(ctx, subAccountNo)
	require.NoError(t, err)
	expectedVersion := sub.VersionID
	require.NoError(t, sub.DepositTVKD(decimal.RequireFromString(amount)))
	require.NoError(t, e.sub.UpdateBalanceWithVersion(ctx, sub, expectedVersion))
}

// settle trả hết gốc + lãi đưa hồ sơ về SETTLED (14-03).
func (e *crEnv) settle(t *testing.T, facilityID string) {
	t.Helper()
	ctx := context.Background()
	_, err := e.serv.SettleEarly(ctx, loan.SettleEarlyInput{
		FacilityID: facilityID,
		MakerID:    crMakerID,
		CheckerID:  crCheckerID,
	})
	require.NoError(t, err)
}

// addInterest ghi `accrued_interest` lên facility để dựng tình huống có lãi
// phải thu. Ghi thẳng qua repo (không qua job tích lũy của 14-04) vì 14-05
// không phụ thuộc vào công thức lãi — chỉ cần một con số lãi khác 0.
func (e *crEnv) addInterest(t *testing.T, facilityID, interest string) {
	t.Helper()
	ctx := context.Background()
	f, err := e.facRepo.GetByID(ctx, facilityID)
	require.NoError(t, err)
	f.AccruedInterest = decimal.RequireFromString(interest)
	require.NoError(t, e.facRepo.Save(ctx, f))
}

func (e *crEnv) facility(t *testing.T, facilityID string) *entity.LoanFacility {
	t.Helper()
	f, err := e.facRepo.GetByID(context.Background(), facilityID)
	require.NoError(t, err)
	return f
}

func (e *crEnv) setDueDate(t *testing.T, facilityID string, due time.Time) {
	t.Helper()
	ctx := context.Background()
	f, err := e.facRepo.GetByID(ctx, facilityID)
	require.NoError(t, err)
	f.DueDate = &due
	require.NoError(t, e.facRepo.Save(ctx, f))
}

func (e *crEnv) setStatus(t *testing.T, facilityID string, status entity.LoanStatus) {
	t.Helper()
	ctx := context.Background()
	f, err := e.facRepo.GetByID(ctx, facilityID)
	require.NoError(t, err)
	f.Status = status
	require.NoError(t, e.facRepo.Save(ctx, f))
}

// dueAt trả về `due_date` thật của hồ sơ đã chuẩn hóa 00:00 UTC. Dùng làm gốc
// để dựng mọi mốc ngày trong test — KHÔNG hard-code ngày hệ thống.
func (e *crEnv) dueAt(t *testing.T, facilityID string) time.Time {
	t.Helper()
	f := e.facility(t, facilityID)
	require.NotNil(t, f.DueDate)
	return utcMidnightTest(*f.DueDate)
}

func utcMidnightTest(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

// badDebtTxs đếm bút toán loại BAD_DEBT_FLAG của một hồ sơ.
func (e *crEnv) badDebtTxs(t *testing.T, facilityID string) []*entity.LoanTransaction {
	t.Helper()
	all, err := e.loanTx.ListByFacility(context.Background(), facilityID)
	require.NoError(t, err)
	out := make([]*entity.LoanTransaction, 0)
	for _, tx := range all {
		if tx.TxType == entity.LoanTxBadDebtFlag {
			out = append(out, tx)
		}
	}
	return out
}

// flaggedIDs trả danh sách hồ sơ có dòng BAD_DEBT_FLAG, theo thứ tự FacilityID.
func (e *crEnv) flaggedIDs(t *testing.T, facilityIDs ...string) []string {
	t.Helper()
	out := make([]string, 0)
	for _, id := range facilityIDs {
		if len(e.badDebtTxs(t, id)) > 0 {
			out = append(out, id)
		}
	}
	return out
}

func detailOf(t *testing.T, report *loan.PortfolioRiskReport, facilityID string) loan.FacilityRiskDetail {
	t.Helper()
	for _, d := range report.Facilities {
		if d.FacilityID == facilityID {
			return d
		}
	}
	t.Fatalf("không thấy hồ sơ %s trong báo cáo (%d dòng)", facilityID, len(report.Facilities))
	return loan.FacilityRiskDetail{}
}

// ── AC-1: thang quá hạn 6 mức ────────────────────────────────────────────────

// TestDPDBucketOf_Boundaries kiểm TỪNG BIÊN của thang HĐTD (task 2 của PLAN).
// Đây là test quan trọng nhất của plan: lệch MỘT ngày ở một biên là sai cả báo
// cáo nợ xấu, nên ta ghi rõ kỳ vọng ở từng mốc chứ không chỉ thử vài số tùy ý.
func TestDPDBucketOf_Boundaries(t *testing.T) {
	cases := []struct {
		days   int
		bucket int
	}{
		{0, 0},    // đúng hạn
		{1, 1},    // bắt đầu bậc 1
		{29, 1},   // trong bậc 1
		{30, 1},   // BIÊN CUỐI bậc 1
		{31, 2},   // BIÊN ĐẦU bậc 2
		{60, 2},   // BIÊN CUỐI bậc 2
		{61, 3},   // BIÊN ĐẦU bậc 3
		{90, 3},   // BIÊN CUỐI bậc 3 — VÀ ĐỒNG THỜI là ngưỡng nợ xấu
		{91, 4},   // BIÊN ĐẦU bậc 4 — ngày trễ nợ xấu đầu tiên
		{180, 4},  // BIÊN CUỐI bậc 4
		{181, 5},  // BIÊN ĐẦU bậc 5
		{1000, 5}, // rất xa
	}

	for _, c := range cases {
		t.Run(strconv.Itoa(c.days), func(t *testing.T) {
			got, err := loan.DPDBucketOf(c.days)
			require.NoError(t, err)
			assert.Equal(t, c.bucket, got,
				"%d ngày trễ phải vào bậc %d", c.days, c.bucket)

			// Bảng nhãn phải THỐNG NHẤT với hàm quyết định — bảng là nguồn
			// hiển thị, hàm là nguồn quyết định, lệch nhau là báo cáo sai.
			def, ok := loan.DPDBucketRange(c.bucket)
			require.True(t, ok, "bậc %d phải có định nghĩa", c.bucket)
			assert.LessOrEqual(t, def.MinDays, c.days, "bậc %d phải nhận %d ngày", c.bucket, c.days)
			if def.MaxDays > 0 {
				assert.GreaterOrEqual(t, def.MaxDays, c.days, "bậc %d không được nhận %d ngày", c.bucket, c.days)
			}
		})
	}
}

// TestDPDBucketOf_NegativeRejected chứng minh ngày trễ âm là LỖI chứ không bị
// kẹp về 0. Kẹp về 0 sẽ biến hồ sơ hỏng thành "đúng hạn" — tức giấu hỏng
// dữ liệu khỏi báo cáo nợ xấu.
func TestDPDBucketOf_NegativeRejected(t *testing.T) {
	for _, days := range []int{-1, -30, -1000} {
		bucket, err := loan.DPDBucketOf(days)
		require.Error(t, err, "%d ngày trễ phải bị từ chối", days)
		assert.ErrorIs(t, err, entity.ErrInvalidDaysPastDue)
		assert.Equal(t, 0, bucket, "lỗi thì trả về 0, không phải bậc nào cả")
	}
}

// TestDPDBucketRange_UnknownBucket chặn việc thêm nhánh mới vào
// `DPDBucketOf` mà quên cập nhật bảng nhãn.
func TestDPDBucketRange_UnknownBucket(t *testing.T) {
	_, ok := loan.DPDBucketRange(6)
	assert.False(t, ok, "bậc 6 không tồn tại trong thang 6 mức")

	for bucket := 0; bucket <= 5; bucket++ {
		def, ok := loan.DPDBucketRange(bucket)
		require.True(t, ok)
		assert.NotEmpty(t, def.Label, "bậc %d phải có nhãn để 14-06 hiển thị", bucket)
	}
}

// ── AC-1 + AC-2: tình huống quá hạn thật ─────────────────────────────────────

// TestEvaluatePortfolio_DPDScenarios là bảng tình huống (a)-(d) của PLAN, đi
// qua service thật với `due_date` thật thay vì gọi `DPDBucketOf` trực tiếp —
// để chứng minh chuỗi `due_date → daysPastDue → bucket → is_bad_debt` khép
// kín, chứ không chỉ chứng minh hàm phân loại đúng.
func TestEvaluatePortfolio_DPDScenarios(t *testing.T) {
	env := newCrEnv(t)
	env.fund(t, crFacA, crSubA, crProductACT, crPrincipal)

	// Kịch bản (a): đo NGAY ngày đến hạn ⇒ chưa quá hạn.
	due := env.dueAt(t, crFacA)
	report, err := env.svc.EvaluatePortfolio(context.Background(), due)
	require.NoError(t, err)
	require.Len(t, report.Facilities, 1)
	d := detailOf(t, report, crFacA)
	assert.Equal(t, 0, d.DaysPastDue, "đo đúng ngày đến hạn thì chưa trễ")
	assert.Equal(t, 0, d.DPDBucket)
	assert.False(t, d.IsBadDebt)
	assert.Equal(t, "Chưa quá hạn", d.DPDBucketLabel)

	// Kịch bản (b): trễ 45 ngày ⇒ bậc 2, CHƯA phải nợ xấu.
	report, err = env.svc.EvaluatePortfolio(context.Background(), due.AddDate(0, 0, 45))
	require.NoError(t, err)
	d = detailOf(t, report, crFacA)
	assert.Equal(t, 45, d.DaysPastDue)
	assert.Equal(t, 2, d.DPDBucket, "45 ngày trễ rơi vào bậc 31-60")
	assert.False(t, d.IsBadDebt, "45 ngày chưa vượt ngưỡng 90")

	// Kịch bản (c): trễ 91 ngày ⇒ bậc 4, ĐÃ là nợ xấu.
	report, err = env.svc.EvaluatePortfolio(context.Background(), due.AddDate(0, 0, 91))
	require.NoError(t, err)
	d = detailOf(t, report, crFacA)
	assert.Equal(t, 91, d.DaysPastDue)
	assert.Equal(t, 4, d.DPDBucket, "91 ngày trễ là biên đầu bậc 4")
	assert.True(t, d.IsBadDebt, "91 > 90 nên là nợ xấu")

	// Biên NGƯỠNG đúng tại chỗ: 90 ngày CHƯA nợ xấu, 91 ngày thì có.
	report, err = env.svc.EvaluatePortfolio(context.Background(), due.AddDate(0, 0, loan.BadDebtThresholdDays))
	require.NoError(t, err)
	assert.False(t, detailOf(t, report, crFacA).IsBadDebt,
		"đúng ngưỡng %d ngày thì CHƯA nợ xấu (ngưỡng là >, không phải >=)",
		loan.BadDebtThresholdDays)

	// Kịch bản (d): trễ 200 ngày ⇒ bậc 5.
	report, err = env.svc.EvaluatePortfolio(context.Background(), due.AddDate(0, 0, 200))
	require.NoError(t, err)
	d = detailOf(t, report, crFacA)
	assert.Equal(t, 200, d.DaysPastDue)
	assert.Equal(t, 5, d.DPDBucket, "200 ngày trễ rơi vào bậc > 180")
	assert.True(t, d.IsBadDebt)
}

// TestEvaluatePortfolio_AsOfDefaultsToNow chứng minh `asOfDate` zero ⇒ hôm nay,
// đúng quy ước chung với `RepayInput.TradeDate` (14-03) và `RunAccrual` (14-04).
// Hồ sơ vừa giải ngân thì chưa thể trễ hạn, nên kết quả phải là bậc 0.
func TestEvaluatePortfolio_AsOfDefaultsToNow(t *testing.T) {
	env := newCrEnv(t)
	env.fund(t, crFacA, crSubA, crProductACT, crPrincipal)

	report, err := env.svc.EvaluatePortfolio(context.Background(), time.Time{})
	require.NoError(t, err)
	d := detailOf(t, report, crFacA)
	assert.Equal(t, 0, d.DaysPastDue)
	assert.Equal(t, 0, d.DPDBucket)
	assert.WithinDuration(t, utcMidnightTest(time.Now()), report.AsOf, time.Minute)
}

// TestEvaluatePortfolio_DPDAgreeWithServicing chứng minh 14-05 và 14-03 nói
// CÙNG một con số DPD. Đây là lý do 14-05 dùng lại hàm `daysPastDue` của 14-03
// thay vì tính lại: nếu hai bên lệch nhau, màn hình thu nợ và báo cáo nợ xấu
// sẽ tranh nhau về cùng một khoản vay.
func TestEvaluatePortfolio_DPDAgreeWithServicing(t *testing.T) {
	env := newCrEnv(t)
	env.fund(t, crFacA, crSubA, crProductACT, crPrincipal)
	due := env.dueAt(t, crFacA)

	for _, offset := range []int{0, 1, 45, 90, 91, 200} {
		asOf := due.AddDate(0, 0, offset)

		report, err := env.svc.EvaluatePortfolio(context.Background(), asOf)
		require.NoError(t, err)
		fromReport := detailOf(t, report, crFacA).DaysPastDue

		out, err := env.serv.GetOutstanding(context.Background(), crFacA, asOf)
		require.NoError(t, err)

		assert.Equal(t, out.DaysPastDue, fromReport,
			"lệch %d ngày: báo cáo rủi ro và màn hình thu nợ phải nói cùng số", offset)
	}
}

// TestEvaluatePortfolio_DefaultedStillCountsDPD là bảo vệ BẢN SỬA trong
// `daysPastDue` của 14-03: nó từng dùng `Status.IsTerminal()`, mà
// `IsTerminal()` gồm cả `DEFAULTED`. Hệ quả nếu không sửa: hồ sơ NỢ XẤU bị
// báo 0 ngày trễ — tệ nhất lại nhìn như tốt nhất.
func TestEvaluatePortfolio_DefaultedStillCountsDPD(t *testing.T) {
	env := newCrEnv(t)
	env.fund(t, crFacA, crSubA, crProductACT, crPrincipal)
	env.setStatus(t, crFacA, entity.LoanStatusDefaulted)

	asOf := env.dueAt(t, crFacA).AddDate(0, 0, 120)

	report, err := env.svc.EvaluatePortfolio(context.Background(), asOf)
	require.NoError(t, err)
	d := detailOf(t, report, crFacA)
	assert.Equal(t, 120, d.DaysPastDue, "hồ sơ DEFAULTED vẫn còn dư nợ nên vẫn trễ hạn")
	assert.Equal(t, 4, d.DPDBucket)
	assert.True(t, d.IsBadDebt)

	// Vế ngược lại: hồ sơ đã TẤT TOÁN thì thật sự không còn "ngày trễ" — dù
	// `due_date` vẫn còn nguyên trong bản ghi.
	env.setStatus(t, crFacA, entity.LoanStatusSettled)
	out, err := env.serv.GetOutstanding(context.Background(), crFacA, asOf)
	require.NoError(t, err)
	assert.Equal(t, 0, out.DaysPastDue, "SETTLED: không còn dư nợ thì không có ngày trễ")
}

// TestEvaluatePortfolio_TotalsMatchDetails là tình huống (e) của PLAN: tổng
// báo cáo phải bằng TỔNG các dòng chi tiết, và `exposure` phải bằng
// `gốc + lãi` trên TỪNG dòng.
func TestEvaluatePortfolio_TotalsMatchDetails(t *testing.T) {
	env := newCrEnv(t)
	env.fund(t, crFacA, crSubA, crProductACT, crPrincipal)
	env.fund(t, crFacB, crSubB, crProduct360, crPrincipal)
	env.fund(t, crFacC, crSubC, crProductACT, crPrincipal)
	env.addInterest(t, crFacA, crAccrued1Day)
	env.addInterest(t, crFacB, crAccrued1Day)
	env.addInterest(t, crFacC, crAccrued1Day)
	env.setDueDate(t, crFacA, utcMidnightTest(time.Now().AddDate(0, 0, -200))) // bậc 5
	env.setDueDate(t, crFacB, utcMidnightTest(time.Now().AddDate(0, 0, -91)))  // bậc 4, nợ xấu
	env.setDueDate(t, crFacC, utcMidnightTest(time.Now().AddDate(0, 0, 5)))    // bậc 0

	report, err := env.svc.EvaluatePortfolio(context.Background(), time.Time{})
	require.NoError(t, err)
	require.Len(t, report.Facilities, 3)

	sumOutstanding := decimal.Zero
	sumInterest := decimal.Zero
	sumExposure := decimal.Zero
	badDebt := 0
	for _, d := range report.Facilities {
		assert.Equal(t, d.OutstandingPrincipal.Add(d.AccruedInterest), d.Exposure,
			"dòng %s: exposure phải bằng gốc + lãi", d.FacilityID)
		sumOutstanding = sumOutstanding.Add(d.OutstandingPrincipal)
		sumInterest = sumInterest.Add(d.AccruedInterest)
		sumExposure = sumExposure.Add(d.Exposure)
		if d.IsBadDebt {
			badDebt++
		}
	}

	// 3 hồ sơ × 50.000.000 = 150.000.000 gốc; 3 × 16438,3562 = 49.315,0686 lãi.
	assert.Equal(t, crPrincipalSum3, sumOutstanding.StringFixed(4))
	assert.Equal(t, crAccruedAll3, sumInterest.StringFixed(4))
	assert.Equal(t, sumOutstanding.Add(sumInterest), report.TotalOutstanding.Add(report.TotalAccruedInterest),
		"tổng gốc + tổng lãi phải bằng tổng phơi nhiễm")

	assert.Equal(t, sumOutstanding, report.TotalOutstanding, "tổng phải khớp tổng các dòng")
	assert.Equal(t, sumInterest, report.TotalAccruedInterest)
	assert.Equal(t, sumExposure, report.TotalExposure)
	assert.Equal(t, 3, report.FacilityCount)
	assert.Equal(t, 2, badDebt, "A trễ 200 ngày và B trễ 91 ngày đều vượt ngưỡng 90; C chưa đến hạn")
	assert.Equal(t, badDebt, report.BadDebtCount)
}

// ── AC-3: tổng hợp dư nợ 4 chiều ─────────────────────────────────────────────

// TestAggregateExposure_FourDimensions là tình huống (f) của PLAN: TỔNG của
// từng chiều cộng lại phải khớp `total_exposure`, và `total_exposure` phải
// bằng `total_outstanding + total_accrued_interest`.
func TestAggregateExposure_FourDimensions(t *testing.T) {
	env := newCrEnv(t)
	env.fund(t, crFacA, crSubA, crProductACT, crPrincipal)
	env.fund(t, crFacB, crSubB, crProduct360, crPrincipal)
	env.fund(t, crFacC, crSubC, crProductACT, crPrincipal)
	env.addInterest(t, crFacA, crAccrued1Day)
	env.addInterest(t, crFacB, crAccrued1Day)
	env.addInterest(t, crFacC, crAccrued1Day)

	// Ngày đo: A trễ 200 ngày (bậc 5), B trễ 45 ngày (bậc 2), C trễ 1 ngày (bậc 1).
	asOf := utcMidnightTest(time.Now())
	env.setDueDate(t, crFacA, asOf.AddDate(0, 0, -200))
	env.setDueDate(t, crFacB, asOf.AddDate(0, 0, -45))
	env.setDueDate(t, crFacC, asOf.AddDate(0, 0, -1))

	report, err := env.svc.AggregateExposure(context.Background(), asOf)
	require.NoError(t, err)

	require.Equal(t, 3, report.FacilityCount)
	assert.Equal(t, report.TotalOutstanding.Add(report.TotalAccruedInterest), report.TotalExposure,
		"AC-3: total_exposure = total_outstanding + total_accrued_interest")
	assert.Equal(t, crAccruedAll3, report.TotalAccruedInterest.StringFixed(4))

	// Tổng theo SẢN PHẨM phải bằng tổng chung.
	assert.Equal(t, report.TotalExposure, sumOf(report.ByProduct), "tổng theo sản phẩm = tổng chung")
	assert.Equal(t, report.TotalExposure, sumOf(report.BySubAccount), "tổng theo tiểu khoản = tổng chung")
	assert.Equal(t, report.TotalExposure, sumOf(report.ByStatus), "tổng theo trạng thái = tổng chung")
	assert.Equal(t, report.TotalExposure, sumOf(report.ByDPDBucket), "tổng theo bậc DPD = tổng chung")

	// Hai sản phẩm, hai số tiền khác nhau: A và C cùng ACT/365, B là 30/360.
	require.Len(t, report.ByProduct, 2)
	exposureA := report.ByProduct[crProductACT]
	exposureB := report.ByProduct[crProduct360]
	assert.True(t, exposureA.GreaterThan(exposureB), "ACT/365 gồm 2 hồ sơ nên lớn hơn 1 hồ sơ 30/360")
	assert.Equal(t, exposureA.Add(exposureB), report.TotalExposure)

	// Mỗi tiểu khoản một hồ sơ ⇒ giá trị mỗi ô = exposure của hồ sơ đó:
	// 50.000.000 + 16.438,3562 = 50.016.438,3562.
	require.Len(t, report.BySubAccount, 3)
	assert.Equal(t, crOneFacilityExposure, report.BySubAccount[crSubA].StringFixed(4))
	assert.Equal(t, crOneFacilityExposure, report.BySubAccount[crSubB].StringFixed(4))
	assert.Equal(t, crOneFacilityExposure, report.BySubAccount[crSubC].StringFixed(4))

	// Trạng thái: cả 3 đang ACTIVE.
	require.Len(t, report.ByStatus, 1)
	assert.Equal(t, report.TotalExposure, report.ByStatus[string(entity.LoanStatusActive)])

	// Bậc DPD: 5 (A, 200 ngày), 2 (B, 45 ngày), 1 (C, 1 ngày) — mỗi bậc có
	// đúng một hồ sơ nên giá trị bằng exposure của một hồ sơ; 3 bậc còn lại
	// phải có mặt với giá trị 0.
	one := decimal.RequireFromString(crOneFacilityExposure)
	assert.Equal(t, one, report.ByDPDBucket["5"])
	assert.Equal(t, one, report.ByDPDBucket["2"])
	assert.Equal(t, one, report.ByDPDBucket["1"])
	assert.Equal(t, decimal.Zero, report.ByDPDBucket["0"])
	assert.Equal(t, decimal.Zero, report.ByDPDBucket["3"])
	assert.Equal(t, decimal.Zero, report.ByDPDBucket["4"])
	assert.Equal(t, 1, report.ByDPDBucketCount["5"])
	assert.Equal(t, 1, report.ByDPDBucketCount["2"])
	assert.Equal(t, 1, report.ByDPDBucketCount["1"])
	assert.Equal(t, 0, report.ByDPDBucketCount["0"], "bậc 0 phải hiện 0 chứ không mất khoá")

	totalCount := 0
	for _, n := range report.ByDPDBucketCount {
		totalCount += n
	}
	assert.Equal(t, report.FacilityCount, totalCount, "đếm theo bậc phải bằng tổng số hồ sơ")
}

// TestAggregateExposure_SkipsNonDisbursedStatuses là tình huống (g) của PLAN
// cộng với quyết định phạm vi dư nợ: chỉ `ACTIVE` + `DEFAULTED` có tiền thật
// đã ra khỏi TVKD, nên mọi trạng thái khác phải bị loại — kể cả `APPROVED`,
// vốn có `approved_amount` nhưng CHƯA có `due_date` và chưa giải ngân.
func TestAggregateExposure_SkipsNonDisbursedStatuses(t *testing.T) {
	env := newCrEnv(t)
	env.fund(t, crFacA, crSubA, crProductACT, crPrincipal)
	env.fund(t, crFacB, crSubB, crProductACT, crPrincipal)
	env.fund(t, crFacC, crSubC, crProductACT, crPrincipal)

	// Tất toán hồ sơ B (có lãi) và C (chỉ gốc) để có hồ sơ SETTLED. Hồ sơ B có
	// lãi tích lũy nên khách phải tự nạp thêm tiền của mình mới đủ trả.
	env.addInterest(t, crFacB, crAccrued1Day)
	env.topUpCash(t, crSubB, crAccrued1Day)
	env.settle(t, crFacB)
	env.settle(t, crFacC)

	// Dựng một hồ sơ PENDING_APPROVAL (chờ duyệt) + một APPROVED (đã duyệt,
	// CHƯA giải ngân). Cả hai đều có `approved_amount` nhưng chưa có tiền thật
	// và chưa có `due_date`.
	ctx := context.Background()
	for _, id := range []string{crFacDraft, crFacPending} {
		_, err := env.orig.CreateFacility(ctx, loan.CreateFacilityInput{
			FacilityID:   id,
			SubAccountNo: crSubA,
			ProductCode:  crProductACT,
			Amount:       decimal.RequireFromString("30000000"),
			MakerID:      crMakerID,
		})
		require.NoError(t, err)
	}
	require.NoError(t, env.orig.ApproveFacility(ctx, crFacPending, crCheckerID))

	report, err := env.svc.AggregateExposure(ctx, time.Time{})
	require.NoError(t, err)

	// Chỉ hồ sơ A còn dư nợ.
	require.Len(t, report.ByStatus, 1)
	assert.Equal(t, report.TotalExposure, report.ByStatus[string(entity.LoanStatusActive)])
	assert.Equal(t, 1, report.FacilityCount,
		"PENDING_APPROVAL, APPROVED chưa giải ngân và SETTLED đã đóng đều KHÔNG phải dư nợ")
	assert.Equal(t, crPrincipalFixed, report.TotalOutstanding.StringFixed(4))
	assert.Equal(t, crZero, report.TotalAccruedInterest.StringFixed(4))

	// Tiểu khoản A có 2 hồ sơ: một còn dư nợ, một APPROVED. Nếu hồ sơ
	// APPROVED bị gộp nhầm vào thì số dưới đây phải là 80.000.000 chứ không
	// phải 50.000.000 — đó là lý do assert bằNG GIÁ TRỊ chứ không chỉ đếm.
	assert.Equal(t, crPrincipalFixed, report.BySubAccount[crSubA].StringFixed(4),
		"hồ sơ APPROVED chưa giải ngân không được tính vào dư nợ của tiểu khoản")
	assert.Len(t, report.BySubAccount, 1, "chỉ tiểu khoản A còn dư nợ")

	// Cùng bộ lọc cho `EvaluatePortfolio`.
	portfolio, err := env.svc.EvaluatePortfolio(ctx, time.Time{})
	require.NoError(t, err)
	require.Len(t, portfolio.Facilities, 1)
	assert.Equal(t, crFacA, portfolio.Facilities[0].FacilityID)
}

// ── AC-2: gắn cờ nợ xấu ──────────────────────────────────────────────────────

// TestFlagBadDebt_TransitionsAndWritesLedger là phần "làm" của AC-2: hạn mức
// vượt ngưỡng chuyển `DEFAULTED` và ghi đúng MỘT bút toán cờ, với số tiền bằng 0
// để không phá chuỗi gốc mà `ReconcileLedger` của 14-03 kiểm.
func TestFlagBadDebt_TransitionsAndWritesLedger(t *testing.T) {
	env := newCrEnv(t)
	env.fund(t, crFacA, crSubA, crProductACT, crPrincipal)
	env.fund(t, crFacB, crSubB, crProductACT, crPrincipal)
	env.addInterest(t, crFacA, crAccrued1Day)

	asOf := utcMidnightTest(time.Now())
	env.setDueDate(t, crFacA, asOf.AddDate(0, 0, -200)) // nợ xấu
	env.setDueDate(t, crFacB, asOf.AddDate(0, 0, -45))  // chưa nợ xấu

	report, err := env.svc.FlagBadDebt(context.Background(), asOf)
	require.NoError(t, err)

	assert.Equal(t, 1, report.FlaggedCount)
	assert.Equal(t, 0, report.SkippedCount)
	require.Len(t, report.Flagged, 1)
	flag := report.Flagged[0]
	assert.Equal(t, crFacA, flag.FacilityID)
	assert.Equal(t, crSubA, flag.SubAccountNo)
	assert.Equal(t, crProductACT, flag.ProductCode)
	assert.Equal(t, 200, flag.DaysPastDue)
	assert.Equal(t, 5, flag.DPDBucket, "200 ngày trễ rơi vào bậc > 180")
	assert.Equal(t, flag.OutstandingPrincipal.Add(flag.AccruedInterest), flag.Exposure)
	assert.NotZero(t, flag.LoanTxID, "báo cáo phải trả về id bút toán đã ghi")

	// Chỉ hồ sơ A đổi trạng thái.
	assert.Equal(t, entity.LoanStatusDefaulted, env.facility(t, crFacA).Status)
	assert.Equal(t, entity.LoanStatusActive, env.facility(t, crFacB).Status,
		"hồ sơ chưa vượt ngưỡng thì không được gắn cờ")

	// Bút toán cờ có hình dạng đúng.
	txs := env.badDebtTxs(t, crFacA)
	require.Len(t, txs, 1)
	tx := txs[0]
	assert.Equal(t, entity.LoanTxBadDebtFlag, tx.TxType)
	assert.Equal(t, crZero, tx.Amount.StringFixed(4), "gắn cờ KHÔNG động vào gốc")
	assert.Equal(t, crZero, tx.InterestAmount.StringFixed(4), "gắn cờ KHÔNG động vào lãi")
	assert.Equal(t, tx.BalanceBefore, tx.BalanceAfter, "balance trước/sau phải bằng nhau")
	assert.Equal(t, crPrincipalFixed, tx.BalanceAfter.StringFixed(4), "balance = gốc còn lại")
	assert.Nil(t, tx.RefCashTransID, "gắn cờ không có dòng tiền đối ứng")
	assert.Equal(t, asOf, tx.TradeDate.UTC())

	// Chuỗi gốc của 14-03 phải VẪN CÒN KHỚP sau khi gắn cờ.
	rec, err := env.serv.ReconcileLedger(context.Background(), crFacA)
	require.NoError(t, err)
	assert.True(t, rec.IsBalanced, "gắn cờ nợ xấu không được phá chuỗi gốc: %+v", rec)
	assert.Equal(t, 0, rec.ChainBreaks, "bút toán cờ có balance trước = balance sau nên không phá chuỗi")
	assert.Equal(t, crPrincipalFixed, rec.ComputedOutstanding.StringFixed(4))
	assert.Equal(t, crPrincipalFixed, rec.RecordedOutstanding.StringFixed(4))

	// Lãi tích lũy KHÔNG bị đụng tới.
	assert.Equal(t, crAccrued1Day, env.facility(t, crFacA).AccruedInterest.StringFixed(4))
}

// TestFlagBadDebt_IsIdempotent là tình huống (h) của PLAN: chạy lại vô hại.
// Đây là điều kiện sống còn vì `FlagBadDebt` là job theo lịch, sẽ chạy mỗi ngày.
func TestFlagBadDebt_IsIdempotent(t *testing.T) {
	env := newCrEnv(t)
	env.fund(t, crFacA, crSubA, crProductACT, crPrincipal)
	env.fund(t, crFacB, crSubB, crProductACT, crPrincipal)
	env.fund(t, crFacC, crSubC, crProductACT, crPrincipal)
	asOf := utcMidnightTest(time.Now())
	env.setDueDate(t, crFacA, asOf.AddDate(0, 0, -200))
	env.setDueDate(t, crFacB, asOf.AddDate(0, 0, -91))
	env.setDueDate(t, crFacC, asOf.AddDate(0, 0, -45))
	ids := []string{crFacA, crFacB, crFacC}

	first, err := env.svc.FlagBadDebt(context.Background(), asOf)
	require.NoError(t, err)
	assert.Equal(t, 2, first.FlaggedCount, "chỉ A và B vượt ngưỡng")
	assert.Empty(t, first.UnflaggedDefaulted, "vừa gắn cờ xong thì không hồ sơ nào thiếu dòng cờ")
	assert.Equal(t, []string{crFacA, crFacB}, env.flaggedIDs(t, ids...))

	// Chạy lại lần 2 và lần 3: không thêm dòng cờ nào, không đổi số tiền.
	for run := 2; run <= 3; run++ {
		again, err := env.svc.FlagBadDebt(context.Background(), asOf)
		require.NoError(t, err, "lần chạy %d", run)
		assert.Equal(t, 0, again.FlaggedCount, "lần chạy %d không được gắn cờ thêm", run)
		assert.Equal(t, 2, again.SkippedCount, "lần chạy %d phải bỏ qua 2 hồ sơ đã DEFAULTED", run)
		assert.Equal(t, []string{crFacA, crFacB}, env.flaggedIDs(t, ids...), "lần chạy %d", run)
	}

	// Tổng dư nợ vẫn nguyên vẹn sau ba lần chạy.
	for _, id := range ids {
		assert.Equal(t, crPrincipalFixed, env.facility(t, id).OutstandingPrincipal.StringFixed(4),
			"hồ sơ %s: gắn cờ lặp lại không được đụng vào gốc còn lại", id)
	}

	// Sau khi DEFAULTED, hồ sơ vẫn CÒN trong báo cáo phơi nhiễm — đây chính là
	// nợ xấu mà TVKD phải nhìn thấy.
	exposure, err := env.svc.AggregateExposure(context.Background(), asOf)
	require.NoError(t, err)
	assert.Equal(t, 2, len(exposure.ByStatus), "phải thấy cả ACTIVE lẫn DEFAULTED")
	assert.Equal(t, exposure.TotalExposure,
		exposure.ByStatus[string(entity.LoanStatusActive)].Add(exposure.ByStatus[string(entity.LoanStatusDefaulted)]))
}

// TestFlagBadDebt_DetectsUnflaggedDefaulted chứng minh lỗ hổng "không có
// UnitOfWork" của 14-05 ĐƯỢC BÁO CÁO thay vì im lặng.
//
// Bằng chứng rằng `Report.UnflaggedDefaulted` không phải trường chết: ta dựng
// đúng trạng thái hỏng bằng cách ép facility sang `DEFAULTED` mà không ghi bút
// toán cờ (giống hệt khi tiến trình chết giữa bước (1) và bước (2)).
func TestFlagBadDebt_DetectsUnflaggedDefaulted(t *testing.T) {
	env := newCrEnv(t)
	env.fund(t, crFacA, crSubA, crProductACT, crPrincipal)
	env.fund(t, crFacB, crSubB, crProductACT, crPrincipal)
	asOf := utcMidnightTest(time.Now())
	env.setDueDate(t, crFacA, asOf.AddDate(0, 0, -200))
	env.setDueDate(t, crFacB, asOf.AddDate(0, 0, -91))

	// Mô phỏng tiến trình chết: status đã DEFAULTED, dòng cờ chưa ghi.
	env.setStatus(t, crFacA, entity.LoanStatusDefaulted)

	report, err := env.svc.FlagBadDebt(context.Background(), asOf)
	require.NoError(t, err)

	assert.Equal(t, 1, report.FlaggedCount, "chỉ hồ sơ B được gắn cờ")
	require.Len(t, report.UnflaggedDefaulted, 1)
	assert.Equal(t, crFacA, report.UnflaggedDefaulted[0], "phải báo đúng hồ sơ hỏng")
	assert.Empty(t, env.badDebtTxs(t, crFacA), "hồ sơ hỏng KHÔNG được tự sinh dòng cờ giả")

	// Hồ sơ hỏng vẫn nằm trong phơi nhiễm — dư nợ thật là thật, không mất vì cờ
	// nợ xấu chưa ghi.
	exposure, err := env.svc.AggregateExposure(context.Background(), asOf)
	require.NoError(t, err)
	assert.Equal(t, 2, exposure.FacilityCount)
}

// TestFlagBadDebt_RetriesOnVersionConflict chứng minh bước chuyển trạng thái
// thử lại được khi tranh chấp version, VÀ việc thử lại không sinh dòng cờ trùng.
func TestFlagBadDebt_RetriesOnVersionConflict(t *testing.T) {
	env := newCrEnv(t)
	env.fund(t, crFacA, crSubA, crProductACT, crPrincipal)
	asOf := utcMidnightTest(time.Now())
	env.setDueDate(t, crFacA, asOf.AddDate(0, 0, -200))

	env.flaky.failures = 2 // tranh chấp 2 lần, lần 3 thành công
	report, err := env.svc.FlagBadDebt(context.Background(), asOf)
	require.NoError(t, err)
	assert.Equal(t, 1, report.FlaggedCount)
	assert.Equal(t, 3, env.flaky.attempts, "phải thử đúng 3 lần (maxOptimisticAttempts)")
	require.Len(t, env.badDebtTxs(t, crFacA), 1, "thử lại 3 lần mà chỉ sinh MỘT dòng cờ")
	assert.Equal(t, entity.LoanStatusDefaulted, env.facility(t, crFacA).Status)

	// Hết hạn mức thử lại ⇒ trả lỗi, và KHÔNG được ghi dòng cờ nào.
	env.fund(t, crFacB, crSubB, crProductACT, crPrincipal)
	env.setDueDate(t, crFacB, asOf.AddDate(0, 0, -200))
	env.flaky.failures = 999

	_, err = env.svc.FlagBadDebt(context.Background(), asOf)
	require.Error(t, err)
	assert.ErrorIs(t, err, entity.ErrOptimisticLockConflict)
	assert.Empty(t, env.badDebtTxs(t, crFacB), "chuyển trạng thái thất bại thì KHÔNG được ghi dòng cờ")
	assert.Equal(t, entity.LoanStatusActive, env.facility(t, crFacB).Status,
		"trạng thái phải giữ nguyên ACTIVE khi không ghi được")
}

// TestFlagBadDebt_AsOfDefaultsToNow khớp quy ước chung: zero ⇒ hôm nay.
func TestFlagBadDebt_AsOfDefaultsToNow(t *testing.T) {
	env := newCrEnv(t)
	env.fund(t, crFacA, crSubA, crProductACT, crPrincipal)
	env.setDueDate(t, crFacA, utcMidnightTest(time.Now().AddDate(0, 0, -200)))

	report, err := env.svc.FlagBadDebt(context.Background(), time.Time{})
	require.NoError(t, err)
	assert.Equal(t, 1, report.FlaggedCount)
	assert.WithinDuration(t, utcMidnightTest(time.Now()), report.AsOf, time.Minute)
}

// ── AC-4: ranh giới với rủi ro ký quỹ phía sàn ───────────────────────────────

// TestCreditRisk_NeverWritesMarginViolation là tình huống (i) của PLAN — thằng
// cuối, và là thằng quan trọng nhất về mặt nghiệp vụ.
//
// Rủi ro tín dụng (TVKD nợ khách hàng) KHÁC hoàn toàn rủi ro ký quỹ (khách hàng
// nợ sàn). Nếu ta gắn cờ một khoản vay quá hạn thành `MarginViolation`, hệ
// thống sẽ xử lý nó như vi phạm ký quỹ — tức buộc bán tài sản của chính TVKD.
func TestCreditRisk_NeverWritesMarginViolation(t *testing.T) {
	env := newCrEnv(t)
	env.fund(t, crFacA, crSubA, crProductACT, crPrincipal)
	env.fund(t, crFacB, crSubB, crProductACT, crPrincipal)
	asOf := utcMidnightTest(time.Now())
	env.setDueDate(t, crFacA, asOf.AddDate(0, 0, -200))
	env.setDueDate(t, crFacB, asOf.AddDate(0, 0, -91))

	before, err := env.riskRepo.ListMarginViolations(context.Background(), "", "")
	require.NoError(t, err)
	require.Empty(t, before)

	// Chạy TRỌN vẹn cả ba đường đọc-ghi của 14-05.
	_, err = env.svc.EvaluatePortfolio(context.Background(), asOf)
	require.NoError(t, err)
	_, err = env.svc.AggregateExposure(context.Background(), asOf)
	require.NoError(t, err)
	flagReport, err := env.svc.FlagBadDebt(context.Background(), asOf)
	require.NoError(t, err)
	require.Equal(t, 2, flagReport.FlaggedCount, "cả hai hồ sơ đều phải được gắn cờ nợ xấu")

	after, err := env.riskRepo.ListMarginViolations(context.Background(), "", "")
	require.NoError(t, err)
	assert.Empty(t, after,
		"credit risk KHÔNG được ghi MarginViolation — vi phạm ranh giới (A) trong doc comment")

	// Ngoài ra: không có cả trạng thái rủi ro tài khoản nào bị đụng tới.
	statuses, err := env.riskRepo.ListAccountRiskStatus(context.Background(), "")
	require.NoError(t, err)
	assert.Empty(t, statuses)

	// Cờ nợ xấu nằm ở kênh RIÊNG: facility + loan_transactions.
	assert.Equal(t, []string{crFacA, crFacB}, env.flaggedIDs(t, crFacA, crFacB))
	for _, id := range []string{crFacA, crFacB} {
		assert.Equal(t, entity.LoanStatusDefaulted, env.facility(t, id).Status)
	}
}

// TestCreditRiskService_HasNoRiskDependency chứng minh AC-4 ở MỨC BIÊN DỊCH:
// constructor của `CreditRiskService` không nhận `RiskRepository` nên không
// thể với tới `MarginViolation` — không phải chỉ "test chạy thì không gọi".
func TestCreditRiskService_HasNoRiskDependency(t *testing.T) {
	// Compile-time: hàm này chỉ biên dịch được nếu `CreditRiskService` nhận
	// đúng dependency đã duyệt. Thêm một `RiskRepository` vào đây là thêm
	// vào constructor ⇒ test này đỏ, và cả repo phải sửa lại.
	svc := loan.NewCreditRiskService(
		inmemory.NewInMemoryLoanFacilityRepository(),
		inmemory.NewInMemoryLoanTransactionRepository(),
	)
	require.NotNil(t, svc)
}

// ── AC-6: không có số thực ───────────────────────────────────────────────────

// TestCreditRisk_EmptyPortfolio: danh mục rỗng phải trả báo cáo có trường số
// thật bằng 0, KHÔNG phải nil — vì 14-06 sẽ cộng trực tiếp các trường này.
func TestCreditRisk_EmptyPortfolio(t *testing.T) {
	env := newCrEnv(t)

	portfolio, err := env.svc.EvaluatePortfolio(context.Background(), time.Time{})
	require.NoError(t, err)
	assert.Equal(t, 0, portfolio.FacilityCount)
	assert.Equal(t, crZero, portfolio.TotalOutstanding.StringFixed(4))
	assert.Equal(t, crZero, portfolio.TotalAccruedInterest.StringFixed(4))
	assert.Equal(t, crZero, portfolio.TotalExposure.StringFixed(4))
	assert.Equal(t, 0, portfolio.BadDebtCount)
	assert.Empty(t, portfolio.Facilities)
	assert.NotNil(t, portfolio.Facilities, "slice rỗng phải được khởi tạo để marshal thành [] chứ không null")

	exposure, err := env.svc.AggregateExposure(context.Background(), time.Time{})
	require.NoError(t, err)
	assert.Equal(t, 0, exposure.FacilityCount)
	assert.Equal(t, crZero, exposure.TotalExposure.StringFixed(4))
	assert.Len(t, exposure.ByDPDBucket, 6, "CẢ 6 bậc phải hiện mặt kể cả khi rỗng")

	flags, err := env.svc.FlagBadDebt(context.Background(), time.Time{})
	require.NoError(t, err)
	assert.Equal(t, 0, flags.FlaggedCount)
	assert.Equal(t, 0, flags.SkippedCount)
	assert.Empty(t, flags.UnflaggedDefaulted)
}

// ── phụ trợ ──────────────────────────────────────────────────────────────────

func sumOf(m map[string]decimal.Decimal) decimal.Decimal {
	total := decimal.Zero
	for _, v := range m {
		total = total.Add(v)
	}
	return total
}
