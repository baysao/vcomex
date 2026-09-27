package loan

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// ==============================================================================
// Phase 14 - Plan 14-04: InterestAccrualService (tích lũy lãi hằng ngày)
// ==============================================================================
// Đây là phần SINH RA TIỀN LÃI của Phase 14. Rủi ro lớn nhất không phải "tính
// sai" mà là "cộng hai lần" — cả hai đều làm hỏng số dư thật. Ba điều phải nói
// rõ TRƯỚC khi đọc code:
//
// (1) LÃI VAY, KHÔNG PHẢI LÃI TIỀN GỬI.
//     `DMDAY`/`INTERESTPERIOD` (PRD mục 4.1.3) là tham số của lãi TIỀN GỬI tại
//     TVKD/IM — thuộc backlog, không dùng ở đây. Cơ số ngày của lãi vay nằm ở
//     `loan_products.day_count_basis`, chụp vào `day_count_snapshot` lúc duyệt.
//     Không đụng `FeeScheduleConfig` cũng vì lý do đó.
//
// (2) JOB CHẠY ĐỘC LẬP, CẦN SCHEDULER BÊN NGOÀI — CHƯA CÓ TRONG REPO.
//     `RunAccrual` KHÔNG được đấu vào `RunEODBatch`
//     (`internal/usecase/operations/operations_service.go`): đó là scaffold giả
//     lập (6 bước viết cứng, `time.Sleep`, `RecordsProcessed = 150`) và là
//     NON-GOAL của phase này. Plan này không sửa file đó; đấu job vào EOD là
//     việc của 14-06/UNIFY, kèm quyết định về tính lịch thật.
//
// (3) CHẠY LẠI CÙNG NGÀY AN TOÀN — và đây là HÀNH VI ĐƯỢC KIỂM CHỨNG BẰNG SỐ.
//     Bảo đảm idempotent nằm sẵn ở tầng schema từ 14-01
//     (`uq_loan_accrual_facility_date`) và ở tầng ứng dụng
//     (`InMemoryLoanAccrualRepository.Save` từ chối trùng). Ở đây ta TÔN TRỌNG
//     nó, không lách: lần chạy sau thấy `tradeDate` không đi sau ngày đã tích lũy
//     thì BỎ QUA và đếm vào `Skipped` — KHÔNG phải trả lỗi, vì chạy lại là hành vi
//     bình thường. Xem cổng idempotency tại bước (4) của `accrueOne`.
//
// MỘT BẤT BIẾN THỨ TỰ GHI (đọc trước khi sửa):
//
//	(D) BẢN GHI TÍCH LŨY GHI TRƯỚC, SỔ CÁI SAU, HỒ SƠ CUỐI — lý do đầy đủ tại
//	    bước (6) của `accrueOne`. Tóm lại: `loan_interest_accruals` là khoá
//	    idempotent DUY NHẤT, nên nó phải là lần ghi ĐẦU để chặn trước mọi thứ
//	    khác. Chiều thứ tự này làm cho mọi trạng thái hỏng đều THIẾU một phần
//	    chứ không bao giờ THỪA — thiếu thì `ReconcileAccrual` bắt được, thừa thì
//	    không ai gỡ được. Cùng lý do 14-02 chọn "chặn hạn mức trước, cộng tiền sau"
//	    và 14-03 chọn "giảm nợ trước, trừ tiền sau".
//
// HẠN CHẾ ĐÃ BIẾT (không giấu, đã ghi backlog ở 14-02/14-03 và sẽ ghi lại ở
// 14-04-SUMMARY): CHƯA có `UnitOfWork`. Một lần chạy ghi 3 nơi, nên vẫn tồn tại
// cửa sổ hỏng giữa các bước. Bất biến (D) chỉ bảo đảm hỏng thì THIẾU chứ không
// đảm bảo không hỏng. `ReconcileAccrual` là công cụ đo lại cửa sổ đó.
// ==============================================================================

// Lý do bỏ qua một hạn mức trong `RunAccrual`.
//
// `ALREADY_RECORDED` và `NO_ELAPSED_DAYS` phải tách nhau: test AC-1 của PLAN
// chạy lại cùng ngày và đòi `Skipped = 1`, nhưng nguyên nhân phải nói rõ —
// "đã có bản ghi rồi" (chống cộng hai lần) khác "hôm nay chưa qua ngày nào".
const (
	// accrualSkipAlreadyRecorded: (facility_id, trade_date) đã có bản ghi tích lũy
	// và lần ghi bị repo từ chối. CHỈ xảy ra khi HAI lần chạy SONG SONG cùng một
	// ngày — kẻ chậm chân thua ở ràng buộc UNIQUE. Đây là nhánh bảo vệ
	// chống-cộng-hai-lần cuối cùng, và là cách duy nhất tới được nó: mọi lần gọi
	// tuần tự đều bị chặn sớm hơn, ở bước (4).
	accrualSkipAlreadyRecorded = "ALREADY_RECORDED"

	// accrualSkipNoElapsedDays: `tradeDate` <= ngày tích lũy gần nhất. Đây là
	// CỔNG IDEMPOTENCY CHÍNH của cả file: chạy lại trong ngày, chạy lùi ngày,
	// và chạy ngày cũ đều dừng ở đây. KHÔNG phải lỗi — gọi lại là hành vi bình
	// thường của job hằng ngày.
	accrualSkipNoElapsedDays = "NO_ELAPSED_DAYS"

	// accrualSkipNoPrincipal: dư nợ gốc = 0 thì không có gì để sinh lãi. Đạt được
	// trong nghiệp vụ thật: khách trả hết gốc còn kẹt lãi (xem 14-03
	// `TestRepay_PrincipalCleared_InterestRemaining_StaysActive`).
	accrualSkipNoPrincipal = "NO_OUTSTANDING_PRINCIPAL"
)

// accrualEpoch / accrualFuture là hai mốc bao trọn mọi ngày giao dịch, dùng cho
// các truy vấn "toàn bộ lịch sử tích lũy". `ListByFacilityRange` so chuỗi
// "2006-01-02" nên chỉ cần nhỏ hơn / lớn hơn mọi ngày thật.
var (
	accrualEpoch  = time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	accrualFuture = time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)
)

// InterestAccrualService chạy job tích lũy lãi cho các hạn mức đang `ACTIVE`.
//
// KHÔNG có `SubAccountRepository`/`CashTransactionRepository`: job này KHÔNG
// động vào tiền. Nó chỉ cộng một khoản phải thu — `accrued_interest` — nên
// không có và không cần khóa lạc quan trên số dư tiền.
type InterestAccrualService struct {
	facilityRepo port.LoanFacilityRepository
	accrualRepo  port.LoanInterestAccrualRepository
	loanTxRepo   port.LoanTransactionRepository
	engine       *InterestEngine
	now          func() time.Time
}

// NewInterestAccrualService khởi tạo use case với dependency injection.
func NewInterestAccrualService(
	facilityRepo port.LoanFacilityRepository,
	accrualRepo port.LoanInterestAccrualRepository,
	loanTxRepo port.LoanTransactionRepository,
) *InterestAccrualService {
	return &InterestAccrualService{
		facilityRepo: facilityRepo,
		accrualRepo:  accrualRepo,
		loanTxRepo:   loanTxRepo,
		engine:       NewInterestEngine(),
		now:          time.Now,
	}
}

// FacilityAccrualDetail là KẾT QUẢ CHI TIẾT của một hạn mức trong một lần chạy.
//
// PLAN yêu cầu trả chi tiết từng hạn mức (AC-5) để test khẳng định bằng số thay
// vì chỉ kiểm tra tổng. Bất biến mà test dựa vào: `InterestAmount` bằng 0 với
// mọi dòng bị bỏ qua, nên `AccrualRunResult.TotalInterest` LUÔN bằng tổng các
// dòng chi tiết — bất kể có bao nhiêu dòng bị bỏ qua.
type FacilityAccrualDetail struct {
	FacilityID     string
	SubAccountNo   string
	ProductCode    string
	TradeDate      time.Time
	Principal      decimal.Decimal // Gốc dùng để tính lãi
	AnnualRate     decimal.Decimal // Lãi suất lấy từ rate_snapshot
	DayCountBasis  entity.DayCountBasis
	DaysCounted    int
	InterestAmount decimal.Decimal // 0 nếu bị bỏ qua
	AccruedBefore  decimal.Decimal // accrued_interest trước lần chạy
	AccruedAfter   decimal.Decimal // accrued_interest sau lần chạy
	Skipped        bool
	SkipReason     string
}

// AccrualRunResult là báo cáo một lần chạy job.
//
// `TradeDate` là ngày đã CHUẨN HÓA 00:00 UTC (khớp cột DATE) — trả về giá trị
// đã xử lý, không trả về giá trị người gọi truyền vào, để người đọc báo cáo
// không phải tự chuẩn hóa lần nữa.
type AccrualRunResult struct {
	TradeDate     time.Time
	Processed     int
	Skipped       int
	TotalInterest decimal.Decimal
	Facilities    []FacilityAccrualDetail
}

// RunAccrual tích lũy lãi cho mọi hạn mức `ACTIVE` còn dư nợ, tính đến `tradeDate`.
//
// `tradeDate` zero → `s.now()` (đúng tiền lệ `RepayInput.TradeDate` của 14-03).
// Mọi mốc so sánh trong hàm đều đã chuẩn hóa 00:00 UTC, nên gọi lúc 08:00 hay
// 23:00 đều cho cùng một kết quả.
func (s *InterestAccrualService) RunAccrual(ctx context.Context, tradeDate time.Time) (*AccrualRunResult, error) {
	if tradeDate.IsZero() {
		tradeDate = s.now()
	}
	day := utcMidnight(tradeDate)

	facilities, err := s.facilityRepo.ListByStatus(ctx, entity.LoanStatusActive)
	if err != nil {
		return nil, fmt.Errorf("list active loan facilities for interest accrual: %w", err)
	}

	result := &AccrualRunResult{
		TradeDate:     day,
		TotalInterest: decimal.Zero,
		Facilities:    make([]FacilityAccrualDetail, 0, len(facilities)),
	}
	for _, facility := range facilities {
		detail, err := s.accrueOne(ctx, facility, day)
		if err != nil {
			return nil, err
		}
		result.Facilities = append(result.Facilities, *detail)
		if detail.Skipped {
			result.Skipped++
			continue
		}
		result.Processed++
		result.TotalInterest = result.TotalInterest.Add(detail.InterestAmount)
	}
	return result, nil
}

// accrueOne xử lý đúng một hạn mức. Tách riêng khỏi vòng lặp để thứ tự kiểm tra
// đọc như một danh sách, và để mỗi nhánh bỏ qua đều là `return` sạch.
func (s *InterestAccrualService) accrueOne(ctx context.Context, facility *entity.LoanFacility, day time.Time) (*FacilityAccrualDetail, error) {
	detail := &FacilityAccrualDetail{
		FacilityID:    facility.FacilityID,
		SubAccountNo:  facility.SubAccountNo,
		ProductCode:   facility.ProductCode,
		TradeDate:     day,
		Principal:     facility.OutstandingPrincipal,
		AccruedBefore: facility.AccruedInterest,
	}

	// (1) Không còn gốc thì không có lãi để sinh. Kiểm TRƯỚC cả khi lấy snapshot:
	// hồ sơ đã trả hết gốc thì coi như hết việc với job, đừng đòi nó có đủ giấy tờ.
	if !facility.OutstandingPrincipal.IsPositive() {
		return skipDetail(detail, accrualSkipNoPrincipal), nil
	}

	// (2) Lãi suất và cơ số ngày lấy từ SNAPSHOT chốt lúc duyệt, TUYỆT ĐỐI không
	// đọc lại sản phẩm: nếu sản phẩm đổi lãi suất sau ngày duyệt thì khoản vay
	// cũ phải giữ lãi suất cũ. Thiếu snapshot là hỏng dữ liệu — ta báo lỗi chứ
	// không đoán, vì đoán ở đây là bịa số tiền.
	if facility.RateSnapshot == nil || facility.DayCountSnapshot == nil {
		return nil, fmt.Errorf("accrue interest facility %s: %w", facility.FacilityID,
			entity.ErrLoanContractTermsNotSnapshotted)
	}
	detail.AnnualRate = *facility.RateSnapshot
	detail.DayCountBasis = *facility.DayCountSnapshot

	// (3) Mốc tính lãi: bản ghi tích lũy GẦN NHẤT; chưa có bản ghi nào thì mặc
	// định là ngày giải ngân — lãi tính từ khoản vay thực sự có mặt.
	lastDate, err := s.lastAccrualDate(ctx, facility)
	if err != nil {
		return nil, err
	}

	// (4) CỔNG IDEMPOTENCY — `tradeDate` phải ĐI SAU ngày tích lũy gần nhất.
	//
	//     `!day.After(lastDate)` gộp cả hai trường hợp, và CỐ Ý so sánh với mốc
	//     ĐÃ GHI NHẤT chứ không phải với mốc giới hạn `<= day`:
	//
	//     · Chạy lại CÙNG ngày (AC-1 của PLAN) → day == lastDate → bỏ qua.
	//     · Chạy LÙI ngày (test (d) của PLAN: đã chạy T+2 rồi gọi lại T+1) →
	//       day < lastDate → bỏ qua. Đây là chống LÃI KÉP: lần chạy T+2 đã tính
	//       cho cả khoảng T→T+2, nên tính thêm T→T+1 là thu lãi hai lần trên
	//       cùng một đoạn thời gian. Thu THỪA là loại sai tiền không bù được
	//       (khách bị tính lãi cho khoản vay họ không vay), nên ở đây ta chọn
	//       bỏ qua dù có thể bỏ sót: thiếu thì lần chạy kế tiếp vẫn tính bù
	//       được — job hỏng 5 ngày rồi chạy lại sẽ gộp thành MỘT kỳ 5 ngày —
	//       còn thừa thì không có cách nào gỡ.
	// So sánh ở đÂY, trước khi gọi `DayCount`, để không phải bắt và nuốt lỗi:
	// `DayCount` trả lỗi khi đảo ngược là lỗi dữ liệu THẬT ở biên engine, còn
	// chạy lùi ngày là hành vi hợp lệ của job và phải bị bỏ qua chứ không nổ.
	if !day.After(lastDate) {
		return skipDetail(detail, accrualSkipNoElapsedDays), nil
	}
	elapsed, err := s.engine.DayCount(detail.DayCountBasis, lastDate, day)
	if err != nil {
		return nil, fmt.Errorf("accrue interest facility %s: %w", facility.FacilityID, err)
	}
	detail.DaysCounted = elapsed

	// (5) Tính lãi.
	interest, err := s.engine.Accrue(AccrualParams{
		Principal:   facility.OutstandingPrincipal,
		AnnualRate:  detail.AnnualRate,
		DaysCounted: elapsed,
		Basis:       detail.DayCountBasis,
	})
	if err != nil {
		return nil, fmt.Errorf("accrue interest facility %s date %s: %w",
			facility.FacilityID, day.Format(tradeDateLayout), err)
	}
	detail.InterestAmount = interest

	// (6) Ghi theo bất biến (D): bản ghi tích lũy → sổ cái → hồ sơ.
	//
	// Bản ghi tích lũy là KHOÁ IDEMPOTENT DUY NHẤT (`UNIQUE (facility_id,
	// trade_date)`, đặt từ 14-01) và là lần ghi ĐẦU TIÊN, nên nó chặn được đúng
	// những gì cần chặn. Nếu ghi nó SỐ CUỐI thì một lần chạy hỏng giữa chừng sẽ
	// để lại bút toán sổ cái / số dư hồ sơ mà lần chạy lại KHÔNG nhìn thấy — tức
	// tích lũy hai lần. Lỗi đó KHÔNG THỂ BÙ VÀ KHÔNG AI BẮT ĐƯỢC.
	//
	// Với thứ tự này, mọi trạng thái hỏng đều là THIẾU một phần chứ không bao giờ
	// THỪA: thiếu thì `ReconcileAccrual` bắt được, thừa thì không ai gỡ được.
	// Cùng lý do 14-02 chọn "chặn hạn mức trước, cộng tiền sau" và 14-03 chọn
	// "giảm nợ trước, trừ tiền sau": chiều thứ tự quyết định lỗi hỏng là VÔ HÌNH
	// hay TỰ BÁO.
	if err := s.accrualRepo.Save(ctx, &entity.LoanInterestAccrual{
		FacilityID:     facility.FacilityID,
		TradeDate:      day,
		Principal:      facility.OutstandingPrincipal,
		AnnualRate:     detail.AnnualRate,
		DayCountBasis:  detail.DayCountBasis,
		DaysCounted:    elapsed,
		InterestAmount: interest,
	}); err != nil {
		// Hai lần chạy SONG SONG cùng một ngày thì kẻ chậm chân sẽ thua ở khoá
		// UNIQUE. Đây là kết quả ĐÚNG của idempotency, không phải lỗi — nên ta
		// báo "đã có rồi" thay vì làm job sập.
		if errors.Is(err, entity.ErrLoanAccrualExists) {
			return skipDetail(detail, accrualSkipAlreadyRecorded), nil
		}
		return nil, fmt.Errorf("save loan accrual facility %s date %s: %w",
			facility.FacilityID, day.Format(tradeDateLayout), err)
	}

	if err := s.loanTxRepo.Save(ctx, &entity.LoanTransaction{
		FacilityID:   facility.FacilityID,
		SubAccountNo: facility.SubAccountNo,
		TxType:       entity.LoanTxInterestAccrual,
		TradeDate:    day,
		// `Amount = 0`: kỳ tích lũy KHÔNG dịch chuyển dư nợ gốc, tiền nằm ở
		// `InterestAmount`. Nhờ vậy chuỗi balance của `ReconcileLedger` (14-03) giữ
		// nguyên vẹn — dòng này rơi ngoài `switch` nên `running` không đổi, và
		// `BalanceBefore == BalanceAfter == outstanding` là đúng.
		Amount:         decimal.Zero,
		BalanceBefore:  facility.OutstandingPrincipal,
		BalanceAfter:   facility.OutstandingPrincipal,
		InterestAmount: interest,
		// Maker là hệ thống: đây là job, không phải cán bộ lập phiếu. Cán bộ đã
		// nằm ở `loan_facilities.maker_id` / `checker_id`.
		MakerID:        systemMakerID,
		RefCashTransID: nil, // bản ghi lãi KHÔNG sinh dòng tiền
	}); err != nil {
		return nil, fmt.Errorf("save interest accrual loan transaction facility %s date %s: %w",
			facility.FacilityID, day.Format(tradeDateLayout), err)
	}

	updated, err := s.addAccruedInterest(ctx, facility.FacilityID, interest)
	if err != nil {
		return nil, err
	}
	detail.AccruedAfter = updated.AccruedInterest
	return detail, nil
}

// addAccruedInterest cộng lãi vào hồ sơ qua khóa lạc quan (Rule #3).
//
// An toàn khi thử lại: mỗi lần thử đọc LẠI hồ sơ rồi cộng vào giá trị vừa đọc,
// nên lần thử bị tranh chấp không thể cộng hai lần. Đây là cùng mẫu
// `runWithOptimisticRetry` mà 14-02/14-03 đã dùng cho từng bước — không bọc cả
// `RunAccrual`, vì bọc cả hàm sẽ nhân đôi mọi thứ đã ghi trước đó.
func (s *InterestAccrualService) addAccruedInterest(ctx context.Context, facilityID string, interest decimal.Decimal) (*entity.LoanFacility, error) {
	updated, err := runWithOptimisticRetry(func() (*entity.LoanFacility, error) {
		facility, err := s.facilityRepo.GetByID(ctx, facilityID)
		if err != nil {
			return nil, fmt.Errorf("lookup loan facility %s: %w", facilityID, err)
		}
		expectedVersion := facility.VersionID
		facility.AccruedInterest = facility.AccruedInterest.Add(interest)
		if err := s.facilityRepo.UpdateFacilityWithVersion(ctx, facility, expectedVersion); err != nil {
			return nil, err
		}
		return facility, nil
	})
	if err != nil {
		return nil, fmt.Errorf("add accrued interest to facility %s: %w", facilityID, err)
	}
	return updated, nil
}

// lastAccrualDate trả về mốc để bắt đầu kỳ tính lãi kế tiếp: NGÀY của bản ghi tích
// lũy gần nhất, hoặc ngày giải ngân nếu chưa có bản ghi nào.
//
// Cố ý KHÔNG giới hạn trên bởi `tradeDate`. Đây là điểm khác biệt quan trọng nhất
// so với cách hiểu "chạy lùi ngày thì bù lễ": bản ghi SAU ngày đang chạy vẫn phải
// được nhìn thấy, vì nếu không thì lần chạy T+2 (đã tính trọn khoảng T→T+2) sẽ
// không chặn được lần chạy T+1 chồng lên, và ta thu lãi hai lần trên cùng một
// đoạn thời gian. Xem bất biến tại bước (4) của `accrueOne`.
func (s *InterestAccrualService) lastAccrualDate(ctx context.Context, facility *entity.LoanFacility) (time.Time, error) {
	accruals, err := s.accrualRepo.ListByFacilityRange(ctx, facility.FacilityID, accrualEpoch, accrualFuture)
	if err != nil {
		return time.Time{}, fmt.Errorf("list loan accruals of facility %s: %w", facility.FacilityID, err)
	}
	if len(accruals) > 0 {
		// `ListByFacilityRange` đã trả theo ngày tăng dần → phần tử cuối là mới nhất.
		return utcMidnight(accruals[len(accruals)-1].TradeDate), nil
	}
	if facility.OriginationDate == nil {
		return time.Time{}, fmt.Errorf("accrue interest facility %s: %w (no origination date, no prior accrual)",
			facility.FacilityID, entity.ErrLoanContractTermsNotSnapshotted)
	}
	return utcMidnight(*facility.OriginationDate), nil
}

// skipDetail đánh dấu một dòng chi tiết là bị bỏ qua, kèm lý do.
//
// `InterestAmount` giữ nguyên 0 (bất biến tổng khớp tổng) và `AccruedAfter`
// để bằng `AccruedBefore` — dòng bị bỏ qua thì số dư hồ sơ không đổi, đúng nghĩa.
func skipDetail(detail *FacilityAccrualDetail, reason string) *FacilityAccrualDetail {
	detail.Skipped = true
	detail.SkipReason = reason
	detail.InterestAmount = decimal.Zero
	detail.AccruedAfter = detail.AccruedBefore
	return detail
}

// ==============================================================================
// Đối soát lãi tích lũy
// ==============================================================================

// AccrualReconciliation kết quả đối soát ba nơi lưu CÙNG một con số lãi:
//
//  1. loan_interest_accruals.interest_amount        (chi tiết từng kỳ)
//  2. loan_transactions[INTEREST_ACCRUAL]           (sổ cái tín dụng)
//  3. loan_facilities.accrued_interest              (số dư ghi nhận)
//
// 14-04 tạo ra BA biểu diễn cho cùng một tiền. Không có gì buộc chúng với nhau
// thì lệch là lệch âm thầm. Đây là công cụ đo lại cửa sổ hỏng của bất biến (D) —
// xem hạn chế "chưa có UnitOfWork" trên đầu file.
type AccrualReconciliation struct {
	FacilityID      string
	AccrualRowCount int
	LedgerRowCount  int
	// AccrualTotal = Σ loan_interest_accruals.interest_amount
	AccrualTotal decimal.Decimal
	// LedgerTotal = Σ loan_transactions[INTEREST_ACCRUAL].interest_amount
	LedgerTotal decimal.Decimal
	// RecordedAccrued = loan_facilities.accrued_interest
	RecordedAccrued decimal.Decimal
	// AccrualDelta = AccrualTotal - LedgerTotal: hai sổ khác nhau đã lệch chưa.
	AccrualDelta decimal.Decimal
	// RecordedDelta = LedgerTotal - RecordedAccrued: sổ cái với số dư đã lệch chưa.
	RecordedDelta decimal.Decimal
	// UnpairedDates là các ngày có ở một nơi mà không có ở nơi kia — chỉ ra
	// CHÍNH XÁC ngày nào lệch, vì chỉ có tổng thì không truy được nguồn.
	UnpairedDates []string
	IsBalanced    bool
}

// ReconcileAccrual đối soát lãi tích lũy của một hạn mức.
//
// Phạm vi CỐ Ý HẸP: hàm này KHÔNG lặp lại `ReconcileLedger` của 14-03. Chuỗi
// balance của sổ cái tín dụng do 14-03 kiểm, và kiểm ở đây lần nữa là chép code.
// `ReconcileLedger` vốn duyệt MỌI loại bút toán (kể cả `INTEREST_ACCRUAL`, vốn
// rơi ngoài `switch` nên không đổi `running`) nên dòng ghi sai balance vẫn bị nó
// bắt. Hai hàm bổ sung nhau: 14-03 bảo vệ GỐC, 14-04 bảo vệ LÃI.
func (s *InterestAccrualService) ReconcileAccrual(ctx context.Context, facilityID string) (*AccrualReconciliation, error) {
	facility, err := s.facilityRepo.GetByID(ctx, facilityID)
	if err != nil {
		return nil, fmt.Errorf("lookup loan facility %s: %w", facilityID, err)
	}
	accruals, err := s.accrualRepo.ListByFacilityRange(ctx, facilityID, accrualEpoch, accrualFuture)
	if err != nil {
		return nil, fmt.Errorf("list loan accruals of facility %s: %w", facilityID, err)
	}
	loanTxs, err := s.loanTxRepo.ListByFacility(ctx, facilityID)
	if err != nil {
		return nil, fmt.Errorf("list loan transactions of facility %s: %w", facilityID, err)
	}

	recon := &AccrualReconciliation{
		FacilityID:      facilityID,
		RecordedAccrued: facility.AccruedInterest,
		AccrualTotal:    decimal.Zero,
		LedgerTotal:     decimal.Zero,
		UnpairedDates:   []string{},
	}

	// Khoá theo NGÀY đã chuẩn hóa: cùng một ngày giao dịch thì là cùng một dòng,
	// bất kể giờ ghi lệch nhau.
	accrualDates := make(map[string]bool, len(accruals))
	for _, accrual := range accruals {
		recon.AccrualRowCount++
		recon.AccrualTotal = recon.AccrualTotal.Add(accrual.InterestAmount)
		accrualDates[utcMidnight(accrual.TradeDate).Format(tradeDateLayout)] = true
	}
	ledgerDates := make(map[string]bool)
	for _, tx := range loanTxs {
		if tx.TxType != entity.LoanTxInterestAccrual {
			continue
		}
		recon.LedgerRowCount++
		recon.LedgerTotal = recon.LedgerTotal.Add(tx.InterestAmount)
		ledgerDates[utcMidnight(tx.TradeDate).Format(tradeDateLayout)] = true
	}
	for d := range accrualDates {
		if !ledgerDates[d] {
			recon.UnpairedDates = append(recon.UnpairedDates, d)
		}
	}
	for d := range ledgerDates {
		if !accrualDates[d] {
			recon.UnpairedDates = append(recon.UnpairedDates, d)
		}
	}
	sort.Strings(recon.UnpairedDates)

	recon.AccrualDelta = recon.AccrualTotal.Sub(recon.LedgerTotal)
	recon.RecordedDelta = recon.LedgerTotal.Sub(recon.RecordedAccrued)
	recon.IsBalanced = recon.AccrualDelta.IsZero() && recon.RecordedDelta.IsZero() && len(recon.UnpairedDates) == 0
	return recon, nil
}
