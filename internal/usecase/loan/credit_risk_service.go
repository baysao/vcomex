package loan

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// ==============================================================================
// 14-05 — Quản trị rủi ro tín dụng (TVKD là CHỦ NỢ)
//
// BA ĐIỀU PHẢI NÊU RÕ TRƯỚC KHI ĐỌC FILE NÀY
//
// (A) Rủi ro tín dụng KHÁC `MarginViolation` — và cố ý không ghi vào đó.
//     `MarginViolation` (xem `internal/domain/entity/risk.go:18-24`, KHÔNG phải
//     `margin.go`) mô tả rủi ro KÝ QUỶ phía sàn: khách hàng nợ MXV thiếu ký
//     quỹ. Rủi ro của `MarginViolation` NẰM Ở CHỖ KHÁCH NỢ SÀN.
//     Phase 14 sinh ra rủi ro ngược lại: TVKD NỢ KHÁCH HÀNG. Hai loại này là
//     hai chủ thể khác nhau, trộn vào là sai ngay từ gốc.
//
// (B) KHÔNG tự kích hoạt force-close. `ForceClose` là hành vi của rủi ro sàn:
//     MXV buộc bán vị thế của khách hàng nợ sàn. Áp nó vào khoản TVKD cho
//     vay sẽ thành bán cưỡng hàng nợ của CHÍNH TVKD. Lệnh kích hoạt thật sự
//     nằm ở `internal/usecase/risk/risk_service.go:140-175`
//     (`EvaluateAndTriggerViolations`) — 14-05 không gọi tới đó.
//
// (C) `violation_type` là `VARCHAR(64)` CHECK đúng 4 giá trị, xem
//     `migrations/000009_risk_management.up.sql:24`:
//         CHECK (violation_type IN ('MXV_CALL_MARGIN','TVKD_CALL_MARGIN',
//                                   'MXV_FORCE_CLOSE','TVKD_FORCE_CLOSE'))
//     Mở rộng CHECK này để nhét thêm "NỢ_XẤU" là NON-GOAL của phase. Nợ xấu
//     đi qua kênh riêng: cờ nội bộ `LoanStatusDefaulted` + bút toán
//     `LoanTxBadDebtFlag` trên sổ cái tín dụng.
//
// Hệ quả thiết kế: service này CHỈ nhận `LoanFacilityRepository` +
// `LoanTransactionRepository`, KHÔNG nhận `RiskRepository` — bằng cả tính
// chất không thể với tới `MarginViolation` (không phải chỉ "không gọi").
// ==============================================================================

const (
	// BadDebtThresholdDays là ngưỡng quá hạn tối thiểu để coi là nợ xấu.
	// HẰNG SỐ chứ không phải cấu hình: chưa có yêu cầu nghiệp vụ nào cho phép
	// đổi, và đổi ngưỡng nợ xấu là việc phải có phê duyệt + hiệu lực từ ngày,
	// không phải một biến môi trường lúc 3h sáng.
	BadDebtThresholdDays = 90
)

// DPDBucketDef mô tả một bậc của thang quá hạn (Days Past Due).
//
// Đây là QUY ƯỚC NGHIỆP VỤ (thang HĐTD tiếng Việt), không phải chi tiết hiển
// thị: nó thuộc về domain nên khai báo ở đây một lần, thay vì để 14-06 hardcode
// lại ở frontend — nơi dễ sinh bug "31 ngày rơi vào bucket 1 vì nhãn là 1-30".
type DPDBucketDef struct {
	// Bucket là mã bậc, 0 = chưa quá hạn. Dùng làm khóa của `by_dpd_bucket`.
	Bucket int
	// MinDays/MaxDays là khoảng ngày trễ; MaxDays = 0 nghĩa là không chặn trên.
	MinDays int
	MaxDays int
	// Label là nhãn hiển thị, ví dụ "1-30", ">180".
	Label string
}

// dpdBucketRanges là thang quá hạn 6 mức. Biên KHỚP CHẶT với `DPDBucketOf` và
// có test bắt buộc hai bên phải thống nhất — bảng là nguồn hiển thị, hàm là
// nguồn quyết định, lệch nhau là báo cáo sai.
var dpdBucketRanges = []DPDBucketDef{
	{Bucket: 0, MinDays: 0, MaxDays: 0, Label: "Chưa quá hạn"},
	{Bucket: 1, MinDays: 1, MaxDays: 30, Label: "1-30 ngày"},
	{Bucket: 2, MinDays: 31, MaxDays: 60, Label: "31-60 ngày"},
	{Bucket: 3, MinDays: 61, MaxDays: 90, Label: "61-90 ngày"},
	{Bucket: 4, MinDays: 91, MaxDays: 180, Label: "91-180 ngày"},
	{Bucket: 5, MinDays: 181, MaxDays: 0, Label: "> 180 ngày"},
}

// DPDBucketRange trả định nghĩa một bậc quá hạn. Trả `ok = false` nếu mã bậc
// không tồn tại. Trả về BẢN SAO để bên gọi không sửa được bảng dùng chung.
func DPDBucketRange(bucket int) (DPDBucketDef, bool) {
	for _, d := range dpdBucketRanges {
		if d.Bucket == bucket {
			return d, true
		}
	}
	return DPDBucketDef{}, false
}

// DPDBucketOf xếp bậc quá hạn từ số ngày trễ (ngày LỊCH, không phải 24 giờ).
//
// Biên khớp với thang HĐTD:
//
//	0  = 0 ngày (chưa quá hạn)
//	1  = 1–30      2 = 31–60     3 = 61–90
//	4  = 91–180    5 = > 180
//
// Ngày trễ ÂM là lỗi dữ liệu (đo trước hạn) — trả `ErrInvalidDaysPastDue`
// thay vì âm thầm kẹp về 0, vì "0 ngày trễ" là một khẳng định đúng-sai rõ
// ràng còn "số âm" là dữ liệu hỏng, hai thứ phải phân biệt được.
func DPDBucketOf(daysPastDue int) (int, error) {
	if daysPastDue < 0 {
		return 0, fmt.Errorf("days past due: %w (got %d)", entity.ErrInvalidDaysPastDue, daysPastDue)
	}
	switch {
	case daysPastDue == 0:
		return 0, nil
	case daysPastDue <= 30:
		return 1, nil
	case daysPastDue <= 60:
		return 2, nil
	case daysPastDue <= 90:
		return 3, nil
	case daysPastDue <= 180:
		return 4, nil
	default:
		return 5, nil
	}
}

// CreditRiskService báo cáo rủi ro tín dụng và gắn cờ nợ xấu.
//
// Phạm vi dư nợ = `ACTIVE` + `DEFAULTED` — đúng hai trạng thái có tiền thật
// đã ra khỏi TVKD. `ListByStatus` nhận MỘT trạng thái nên phải liệt kê cả hai.
// Ba trạng thái còn lại bị loại có lý do, không phải cho tiện:
//   - `DRAFT`/`PENDING_APPROVAL`/`APPROVED`: CHƯA giải ngân, chưa có tiền thật,
//     chưa có `due_date` (chốt lúc duyệt) ⇒ dư nợ bằng 0. Gộp vào sẽ khiến
//     hồ sơ chờ xét duyệt hiện ra như dư nợ trên màn hình Backoffice.
//   - `SETTLED`/`REJECTED`: đã đóng, không còn dư nợ.
type CreditRiskService struct {
	facilityRepo port.LoanFacilityRepository
	loanTxRepo   port.LoanTransactionRepository
	now          func() time.Time
}

// NewCreditRiskService khởi tạo use case với dependency injection.
//
// LƯU Ý dependency: KHÔNG nhận `port.LoanProductRepository` (như PLAN ghi) và
// KHÔNG nhận `port.RiskRepository`.
//   - Sản phẩm vay: không chỗ nào cần đến. Tổng hợp nhóm theo `facility.ProductCode`
//     — đã được chốt ở lúc duyệt, không cần tra cứu lại để biết nó là gì.
//   - Risk: xem mục (A)-(C) ở đầu file. Bỏ dependency còn đúng hơn là giữ
//     dependency rồi "tự nhắc mình đừng gọi".
func NewCreditRiskService(
	facilityRepo port.LoanFacilityRepository,
	loanTxRepo port.LoanTransactionRepository,
) *CreditRiskService {
	return &CreditRiskService{
		facilityRepo: facilityRepo,
		loanTxRepo:   loanTxRepo,
		now:          time.Now,
	}
}

// exposureStatuses là các trạng thái có dư nợ thật, theo thứ tự ổn định.
var exposureStatuses = []entity.LoanStatus{entity.LoanStatusActive, entity.LoanStatusDefaulted}

// listExposed trả về hạn mức đang có dư nợ (ACTIVE + DEFAULTED).
//
// `InMemoryLoanFacilityRepository.ListByStatus` đã sẵn xếp theo FacilityID nên
// thứ tự đầu ra là ổn định giữa các lần chạy — quan trọng vì `FlagBadDebt` là
// job theo lịch và phải soát kết quả giữa hai lần chạy.
func (s *CreditRiskService) listExposed(ctx context.Context) ([]*entity.LoanFacility, error) {
	var out []*entity.LoanFacility
	for _, status := range exposureStatuses {
		list, err := s.facilityRepo.ListByStatus(ctx, status)
		if err != nil {
			return nil, fmt.Errorf("credit risk: list facilities with status %s: %w", status, err)
		}
		out = append(out, list...)
	}
	return out, nil
}

// resolveAsOf chuẩn hóa ngày báo cáo: zero ⇒ `s.now()`.
//
// Cùng quy ước với `RepayInput.TradeDate` (14-03) và `RunAccrual` (14-04): job
// thường không truyền ngày, muốn dùng hôm nay.
func (s *CreditRiskService) resolveAsOf(asOfDate time.Time) time.Time {
	if asOfDate.IsZero() {
		return s.now()
	}
	return asOfDate
}

// FacilityRiskDetail là chi tiết rủi ro của MỘT hạn mức.
type FacilityRiskDetail struct {
	FacilityID           string            `json:"facility_id"`
	SubAccountNo         string            `json:"sub_account_no"`
	ProductCode          string            `json:"product_code"`
	Status               entity.LoanStatus `json:"status"`
	DaysPastDue          int               `json:"days_past_due"`
	DPDBucket            int               `json:"dpd_bucket"`
	DPDBucketLabel       string            `json:"dpd_bucket_label"`
	IsBadDebt            bool              `json:"is_bad_debt"`
	OutstandingPrincipal decimal.Decimal   `json:"outstanding_principal"`
	AccruedInterest      decimal.Decimal   `json:"accrued_interest"`
	// Exposure = OutstandingPrincipal + AccruedInterest: tổng số tiền TVKD còn
	// phải thu, xuất theo HĐTD.
	Exposure decimal.Decimal `json:"exposure"`
}

// PortfolioRiskReport là báo cáo rủi ro toàn danh mục tại một ngày.
type PortfolioRiskReport struct {
	AsOf                 time.Time            `json:"as_of"`
	FacilityCount        int                  `json:"facility_count"`
	TotalOutstanding     decimal.Decimal      `json:"total_outstanding"`
	TotalAccruedInterest decimal.Decimal      `json:"total_accrued_interest"`
	TotalExposure        decimal.Decimal      `json:"total_exposure"`
	BadDebtCount         int                  `json:"bad_debt_count"`
	Facilities           []FacilityRiskDetail `json:"facilities"`
}

// EvaluatePortfolio dựng báo cáo rủi ro danh mục tại `asOfDate` (zero ⇒ hôm nay).
//
// CHỈ ĐỌC — không chuyển trạng thái, không ghi bút toán. Việc gắn cờ nợ xấu là
// `FlagBadDebt`, tách riêng để có thể chạy độc lập và kiểm chứng trước/sau.
func (s *CreditRiskService) EvaluatePortfolio(ctx context.Context, asOfDate time.Time) (*PortfolioRiskReport, error) {
	asOf := s.resolveAsOf(asOfDate)

	facilities, err := s.listExposed(ctx)
	if err != nil {
		return nil, err
	}

	report := &PortfolioRiskReport{
		AsOf:                 utcMidnight(asOf),
		FacilityCount:        len(facilities),
		TotalOutstanding:     decimal.Zero,
		TotalAccruedInterest: decimal.Zero,
		TotalExposure:        decimal.Zero,
		Facilities:           make([]FacilityRiskDetail, 0, len(facilities)),
	}

	for _, f := range facilities {
		detail, err := s.describe(f, asOf)
		if err != nil {
			return nil, err
		}
		report.Facilities = append(report.Facilities, detail)
		report.TotalOutstanding = report.TotalOutstanding.Add(detail.OutstandingPrincipal)
		report.TotalAccruedInterest = report.TotalAccruedInterest.Add(detail.AccruedInterest)
		report.TotalExposure = report.TotalExposure.Add(detail.Exposure)
		if detail.IsBadDebt {
			report.BadDebtCount++
		}
	}

	return report, nil
}

// describe tính DPD, bậc quá hạn và mức phơi nhiễm của MỘT hạn mức.
//
// `daysPastDue` là hàm CÙNG PACKAGE của 14-03 (xem `servicing_service.go`) —
// dùng lại chứ không tính lại, để báo cáo nợ xấu và màn hình thu nợ luôn nói
// cùng một con số DPD.
func (s *CreditRiskService) describe(f *entity.LoanFacility, asOf time.Time) (FacilityRiskDetail, error) {
	dpd := daysPastDue(f, asOf)

	bucket, err := DPDBucketOf(dpd)
	if err != nil {
		// Với `daysPastDue` hiện tại là KHÔNG xảy ra (nó không bao giờ trả âm),
		// nhưng ta vẫn phải kiểm — nếu ai đó đổi hàm kia sau này, lỗi sẽ lộ ra
		// ở đây thay vì âm thầm xếp nhầm bậc.
		return FacilityRiskDetail{}, fmt.Errorf("credit risk: facility %s: %w", f.FacilityID, err)
	}
	label, ok := DPDBucketRange(bucket)
	if !ok {
		return FacilityRiskDetail{}, fmt.Errorf("credit risk: facility %s: dpd bucket %d: %w", f.FacilityID, bucket, entity.ErrLoanDPDBucketUnknown)
	}

	return FacilityRiskDetail{
		FacilityID:           f.FacilityID,
		SubAccountNo:         f.SubAccountNo,
		ProductCode:          f.ProductCode,
		Status:               f.Status,
		DaysPastDue:          dpd,
		DPDBucket:            bucket,
		DPDBucketLabel:       label.Label,
		IsBadDebt:            dpd > BadDebtThresholdDays,
		OutstandingPrincipal: f.OutstandingPrincipal,
		AccruedInterest:      f.AccruedInterest,
		Exposure:             f.OutstandingPrincipal.Add(f.AccruedInterest),
	}, nil
}

// BadDebtFlag là một hồ sơ vừa được gắn cờ nợ xấu trong một lần chạy.
type BadDebtFlag struct {
	FacilityID           string          `json:"facility_id"`
	SubAccountNo         string          `json:"sub_account_no"`
	ProductCode          string          `json:"product_code"`
	DaysPastDue          int             `json:"days_past_due"`
	DPDBucket            int             `json:"dpd_bucket"`
	OutstandingPrincipal decimal.Decimal `json:"outstanding_principal"`
	AccruedInterest      decimal.Decimal `json:"accrued_interest"`
	Exposure             decimal.Decimal `json:"exposure"`
	LoanTxID             int64           `json:"loan_tx_id"`
}

// BadDebtReport là kết quả một lần chạy `FlagBadDebt`.
type BadDebtReport struct {
	AsOf         time.Time `json:"as_of"`
	FlaggedCount int       `json:"flagged_count"`
	// SkippedCount là số hạn mức quá ngưỡng nhưng KHÔNG gắn cờ vì đã `DEFAULTED`
	// từ lần chạy trước — đây là số bình thường khi job chạy lại, không phải lỗi.
	SkippedCount int           `json:"skipped_count"`
	Flagged      []BadDebtFlag `json:"flagged"`
	// UnflaggedDefaulted là hạn mức `DEFAULTED` mà KHÔNG có bút toán
	// `BAD_DEBT_FLAG` nào. Về mặt dữ liệu đây là THẰNG BẤT THƯỜNG, xem
	// chú thích thứ tự ghi bên dưới. Báo cáo ra để lỗi hiện ra chứ không im lặng.
	UnflaggedDefaulted []string `json:"unflagged_defaulted"`
}

// FlagBadDebt gắn cờ nợ xấu cho mọi hạn mức quá hạn quá `BadDebtThresholdDays`.
//
// IDEMPOTENT (AC-2): job theo lịch sẽ chạy nhiều lần. Hạn mức đã `DEFAULTED`
// bị BỎ QUA, không ghi thêm bút toán nào.
//
// THỨ TỰ GHI: (1) chuyển trạng thái `ACTIVE → DEFAULTED`, (2) ghi bút toán
// `BAD_DEBT_FLAG`. CỐ Ý như vậy, và đây là cùng bất biến với (D) của 14-04
// ("ghi bản ghi idempotent trước, rồi tới sổ cái, rồi tới balance"):
//   - Hỏng giữa chừng (sau (1), trước (2)) ⇒ `DEFAULTED` mà thiếu dòng cờ.
//     Đây là TRƯỚC khi ghi ⇒ phát hiện được qua `UnflaggedDefaulted`.
//   - Ghi ngược lại (tx trước, status sau) thì lần chạy sau sẽ thấy status
//     vẫn `ACTIVE`, gắn cờ lại, và sinh dòng `BAD_DEBT_FLAG` thứ hai ⇒ GHI
//     THỪA, không phục hồi được.
//
// Bút toán `BAD_DEBT_FLAG` có `Amount = InterestAmount = 0` và
// `BalanceBefore = BalanceAfter = outstanding` để KHÔNG phá chuỗi gốc mà
// `ReconcileLedger` của 14-03 kiểm (cộng `DISBURSEMENT`, trừ `REPAYMENT_PRINCIPAL`
// và `EARLY_SETTLEMENT`). Nó cố ý không xuất hiện trong chuỗi đó.
func (s *CreditRiskService) FlagBadDebt(ctx context.Context, asOfDate time.Time) (*BadDebtReport, error) {
	asOf := s.resolveAsOf(asOfDate)

	facilities, err := s.listExposed(ctx)
	if err != nil {
		return nil, err
	}

	report := &BadDebtReport{
		AsOf:               utcMidnight(asOf),
		Flagged:            make([]BadDebtFlag, 0),
		UnflaggedDefaulted: make([]string, 0),
	}

	// Ghi trước mọi hồ sơ BAD_DEBT_FLAG đã có sẵn: sau khi gắn cờ xong mới
	// quét được "defaulted mà không có dòng cờ" một cách xác định, thay vì
	// phải so với trạng thái ban đầu trong bộ nhớ.
	existingFlagged, err := s.flaggedFacilityIDs(ctx, facilities)
	if err != nil {
		return nil, err
	}

	for _, f := range facilities {
		detail, err := s.describe(f, asOf)
		if err != nil {
			return nil, err
		}

		if !detail.IsBadDebt {
			continue
		}

		if f.Status == entity.LoanStatusDefaulted {
			// Đã gắn cờ ở lần chạy trước — bỏ qua, KHÔNG ghi thêm.
			report.SkippedCount++
			continue
		}

		if !f.Status.CanTransitionTo(entity.LoanStatusDefaulted) {
			return nil, fmt.Errorf("credit risk: facility %s cannot be flagged as bad debt from status %s: %w",
				f.FacilityID, f.Status, entity.ErrInvalidLoanStateTransition)
		}

		txID, err := s.flagOne(ctx, f, asOf)
		if err != nil {
			return nil, err
		}

		existingFlagged[f.FacilityID] = struct{}{}
		report.Flagged = append(report.Flagged, BadDebtFlag{
			FacilityID:           f.FacilityID,
			SubAccountNo:         f.SubAccountNo,
			ProductCode:          f.ProductCode,
			DaysPastDue:          detail.DaysPastDue,
			DPDBucket:            detail.DPDBucket,
			OutstandingPrincipal: detail.OutstandingPrincipal,
			AccruedInterest:      detail.AccruedInterest,
			Exposure:             detail.Exposure,
			LoanTxID:             txID,
		})
	}

	report.FlaggedCount = len(report.Flagged)

	// Phát hiện hố sau: DEFAULTED nhưng không có dòng BAD_DEBT_FLAG. Chỉ
	// dùng được dependency đã có sẵn, không cần UnitOfWork.
	for _, f := range facilities {
		if f.Status != entity.LoanStatusDefaulted {
			continue
		}
		if _, ok := existingFlagged[f.FacilityID]; !ok {
			report.UnflaggedDefaulted = append(report.UnflaggedDefaulted, f.FacilityID)
		}
	}

	return report, nil
}

// flagOne chuyển MỘT hạn mức sang `DEFAULTED` rồi ghi bút toán cờ nợ xấu.
//
// Bước chuyển trạng thái bọc trong `runWithOptimisticRetry`; bước ghi bút toán
// KHÔNG bọc — vì bọc cả hai bên trong một vòng thử lại sẽ sinh dòng cờ trùng
// mỗi lần thử lại. Đây là cùng bài học 14-02 rút ra: retry CHỈ bọc từng
// bước có khóa lạc quan, KHÔNG bọc cả luồng nhiều ghi.
func (s *CreditRiskService) flagOne(ctx context.Context, f *entity.LoanFacility, asOf time.Time) (int64, error) {
	_, err := runWithOptimisticRetry(func() (struct{}, error) {
		current, err := s.facilityRepo.GetByID(ctx, f.FacilityID)
		if err != nil {
			return struct{}{}, err
		}
		if !current.Status.CanTransitionTo(entity.LoanStatusDefaulted) {
			// Có tiến trình khác đã chuyển trạng thái (ví dụ thu nợ xong khoản
			// này trong lúc ta xoay sống) — coi như đã xử lý, không phải lỗi.
			return struct{}{}, nil
		}

		current.Status = entity.LoanStatusDefaulted
		current.UpdatedAt = s.now()
		return struct{}{}, s.facilityRepo.UpdateFacilityWithVersion(ctx, current, current.VersionID)
	})
	if err != nil {
		return 0, fmt.Errorf("credit risk: flag facility %s as defaulted: %w", f.FacilityID, err)
	}

	final, err := s.facilityRepo.GetByID(ctx, f.FacilityID)
	if err != nil {
		return 0, fmt.Errorf("credit risk: reload facility %s after flagging: %w", f.FacilityID, err)
	}

	// `LoanTxID` để 0: repo cấp (GENERATED ALWAYS AS IDENTITY ở
	// `loan_transactions`) và gán ngược vào chính con trỏ này, nên đọc được
	// `tx.LoanTxID` sau `Save`. Cùng cách 14-02/14-03/14-04 dùng.
	tx := &entity.LoanTransaction{
		Amount:         decimal.Zero,
		BalanceBefore:  final.OutstandingPrincipal,
		BalanceAfter:   final.OutstandingPrincipal,
		InterestAmount: decimal.Zero,
		RefCashTransID: nil, // gắn cờ nợ xấu KHÔNG động vào tiền
		FacilityID:     final.FacilityID,
		SubAccountNo:   final.SubAccountNo,
		TxType:         entity.LoanTxBadDebtFlag,
		TradeDate:      utcMidnight(asOf),
		MakerID:        systemMakerID,
		CheckerID:      nil,
		CreatedAt:      s.now(),
	}
	if err := s.loanTxRepo.Save(ctx, tx); err != nil {
		return 0, fmt.Errorf("credit risk: save bad debt flag tx for facility %s: %w", f.FacilityID, err)
	}
	return tx.LoanTxID, nil
}

// flaggedFacilityIDs trả tập hạn mức đã có ít nhất một bút toán
// `BAD_DEBT_FLAG` trong sổ cái tín dụng.
func (s *CreditRiskService) flaggedFacilityIDs(ctx context.Context, facilities []*entity.LoanFacility) (map[string]struct{}, error) {
	// `LoanTransactionRepository` KHÔNG có truy vấn theo loại bút toán, nên ta
	// lấy sổ cái theo từng facility. Danh sách này nhỏ (chỉ hồ sơ
	// ACTIVE/DEFAULTED) nên chấp nhận được; nếu vượt ngưỡng thì đúng việc
	// thêm một truy vấn `ListByType` vào port — xem backlog.
	out := make(map[string]struct{})
	for _, f := range facilities {
		txs, err := s.loanTxRepo.ListByFacility(ctx, f.FacilityID)
		if err != nil {
			return nil, fmt.Errorf("credit risk: list ledger of facility %s: %w", f.FacilityID, err)
		}
		for _, tx := range txs {
			if tx.TxType == entity.LoanTxBadDebtFlag {
				out[f.FacilityID] = struct{}{}
				break
			}
		}
	}
	return out, nil
}

// ExposureReport là bảng tổng hợp dư nợ theo 4 chiều.
//
// Các chiều dùng `map[string]decimal.Decimal` thay vì slice: tổng theo chiều
// KHÔNG phải là con số dùng để ký báo cáo mà là dữ liệu để vẽ bảng, nên thứ
// tự duyệt map (ngẫu nhiên trong Go) không làm sai con số. 14-06 khi vẽ màn
// hình Backoffice phải TỰ SẮP XẾP khoá trước khi hiển thị.
type ExposureReport struct {
	AsOf                 time.Time                  `json:"as_of"`
	FacilityCount        int                        `json:"facility_count"`
	TotalOutstanding     decimal.Decimal            `json:"total_outstanding"`
	TotalAccruedInterest decimal.Decimal            `json:"total_accrued_interest"`
	TotalExposure        decimal.Decimal            `json:"total_exposure"`
	ByProduct            map[string]decimal.Decimal `json:"by_product"`
	BySubAccount         map[string]decimal.Decimal `json:"by_sub_account"`
	ByStatus             map[string]decimal.Decimal `json:"by_status"`
	ByDPDBucket          map[string]decimal.Decimal `json:"by_dpd_bucket"`
	ByDPDBucketCount     map[string]int             `json:"by_dpd_bucket_count"`
}

// AggregateExposure tổng hợp dư nợ tại `asOfDate` (zero ⇒ hôm nay) theo
// sản phẩm / tiểu khoản / trạng thái / bậc quá hạn.
//
// PLAN ghi `AggregateExposure(ctx)` không có tham số ngày, nhưng báo cáo lại
// có `by_dpd_bucket` — tức là tự nó đã phụ thuộc ngày. Vì vậy ở đây có
// `asOfDate`, cùng quy ước zero ⇒ `s.now()` với `RepayInput.TradeDate` (14-03)
// và `RunAccrual` (14-04).
//
// Hàm CHỈ ĐỌC. `TotalExposure` luôn bằng `TotalOutstanding + TotalAccruedInterest`
// và bằng tổng của từng chiều, nhờ cộng dồn từ cùng một nguồn
// (`FacilityRiskDetail.Exposure`) thay vì tính lại ở mỗi chiều.
func (s *CreditRiskService) AggregateExposure(ctx context.Context, asOfDate time.Time) (*ExposureReport, error) {
	asOf := s.resolveAsOf(asOfDate)

	facilities, err := s.listExposed(ctx)
	if err != nil {
		return nil, err
	}

	report := &ExposureReport{
		AsOf:                 utcMidnight(asOf),
		FacilityCount:        len(facilities),
		TotalOutstanding:     decimal.Zero,
		TotalAccruedInterest: decimal.Zero,
		TotalExposure:        decimal.Zero,
		ByProduct:            make(map[string]decimal.Decimal),
		BySubAccount:         make(map[string]decimal.Decimal),
		ByStatus:             make(map[string]decimal.Decimal),
		ByDPDBucket:          make(map[string]decimal.Decimal),
		ByDPDBucketCount:     make(map[string]int),
	}

	// Bảo đảm mọi bậc đều xuất hiện với giá trị 0 kể cả khi không có hồ sơ nào
	// rơi vào — màn hình Backoffice không nên để trống ô "0–30 ngày" rồi mất
	// dòng so với các bậc khác.
	for _, d := range dpdBucketRanges {
		report.ByDPDBucket[strconv.Itoa(d.Bucket)] = decimal.Zero
		report.ByDPDBucketCount[strconv.Itoa(d.Bucket)] = 0
	}

	for _, f := range facilities {
		detail, err := s.describe(f, asOf)
		if err != nil {
			return nil, err
		}

		report.TotalOutstanding = report.TotalOutstanding.Add(detail.OutstandingPrincipal)
		report.TotalAccruedInterest = report.TotalAccruedInterest.Add(detail.AccruedInterest)
		report.TotalExposure = report.TotalExposure.Add(detail.Exposure)

		report.ByProduct[detail.ProductCode] = report.ByProduct[detail.ProductCode].Add(detail.Exposure)
		report.BySubAccount[detail.SubAccountNo] = report.BySubAccount[detail.SubAccountNo].Add(detail.Exposure)
		report.ByStatus[string(detail.Status)] = report.ByStatus[string(detail.Status)].Add(detail.Exposure)

		key := strconv.Itoa(detail.DPDBucket)
		report.ByDPDBucket[key] = report.ByDPDBucket[key].Add(detail.Exposure)
		report.ByDPDBucketCount[key]++
	}

	return report, nil
}
