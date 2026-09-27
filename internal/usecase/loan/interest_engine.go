package loan

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// ==============================================================================
// Phase 14 - Plan 14-04: InterestEngine (toán lãi vay thuần)
// ==============================================================================
// Hàm THUẦN: không context, không I/O, không interface, không đồng hồ. Nhập vào là
// số, ra là số — nhờ vậy test được bảng tình huống và mọi câu hỏi "sai ở đâu"
// đều trả lời được bằng phép tính tay, không cần dựng hồ sơ vay.
//
// PHÂN BIỆT KHÁI NIỆM (đọc trước khi sửa):
//
//	Đây là LÃI VAY. `DMDAY` và `INTERESTPERIOD` trong PRD mục 4.1.3 nằm ngay cạnh
//	nhau nhưng thuộc HÀNG THAM SỐ CỦA LÃI TIỀN GỬI tại TVKD/IM — khái niệm KHÁC,
//	thuộc backlog, không lẫn vào đây. PRD cũng KHÔNG đặt tả bất kỳ quy tắc điều
//	chỉnh ngày nào (kiểu ISDA 30/360: D1=31→30, EOM) cho lãi vay.
//
// MỘT PHÉP CHIA-LÀM-TRÒN, KHÔNG HAI:
//	`DivRound(360|365, 4)` làm tròn đúng MỘT lần trên phân số CHÍNH XÁC, vì
//	principal × rate × days là tích số nguyên-thập- phân chính xác. Nếu làm
//	`Div(...)` trước rồi `Round(4)` sau, ta mất chính xác ở bước giữa rồi mới
//	làm tròn — hai lần xấp xỉ, và sai ở đúng những ca sát nửa đồng.
//	LƯU Ý API: shopspring/decimal v1.4.0 (bản đang khoá trong go.mod) KHÔNG có
//	gói con `rounding`; `DivRound`/`Round` nằm ở package gốc. Chúng dùng
//	half-away-from-zero — đúng bằng `rounding.HalfUp` mà PLAN nêu.
// ==============================================================================

// interestScale là số chữ số thập phân của mọi khoản tiền trong hệ thống.
// Khớp NUMERIC(18,4) của `loan_interest_accruals.interest_amount` và
// `loan_facilities.accrued_interest` — làm tròn lệch chỗ này là vi phạm Rule #1.
const interestScale int32 = 4

// tradeDateLayout là định dạng ngày giao dịch, khớp cột kiểu DATE.
// Dùng chung cho cả gói `loan` để mọi thông báo lỗi hiển thị cùng một kiểu.
const tradeDateLayout = "2006-01-02"

// utcMidnight chuẩn hóa một mốc thời gian về 00:00:00 UTC của CHÍNH NGÀY đó.
//
// ĐỊNH NGHĨA MỘT LẦN cho cả gói `loan`, dùng bởi cả `DayCount` (số ngày tính
// lãi) và `daysPastDue` (ngày trễ hạn của 14-03). Nếu hai chỗ chuẩn hóa lệch
// nhau dù chỉ một giờ, lãi và ngày trễ hạn sẽ lệch nhau MỘT NGÀY trên cùng một
// sự kiện — và số ngày tính lãy quyết định tiền, nên đó là sai tiền chứ không
// phải sai hiển thị.
//
// Vì sao chuẩn hóa: các mốc hợp đồng (`origination_date`, `due_date`) được Go
// sinh bằng `AddDate` nên mang CẢ GIỜ. Trừ thẳng hai mốc thời gian thì hợp
// đồng đến hạn 10:00 ngày D mà đo lúc 09:00 ngày D+1 ra 0 ngày trễ, còn đo lúc
// 11:00 lại ra 1 — cùng một ngày, hai kết luận trái ngược.
func utcMidnight(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

// basisDenominators là MẪU SỐ của từng cơ số ngày — con số ngày trong một năm
// mà lãi suất năm được quy về. Cơ số thuộc về SẢN PHẨM VAY (chốt ở
// `loan_products.day_count_basis`, snapshot vào hồ sơ lúc duyệt).
var basisDenominators = map[entity.DayCountBasis]int32{
	entity.DayCountBasis30x360: 360,
	entity.DayCountBasisACT365: 365,
}

// AccrualParams là đầu vào của một phép tính lãi MỘT KỲ.
//
// `DaysCounted` là số ngày LỊCH giữa kỳ tính lãi gần nhất và ngày đang chạy
// job — xem `InterestEngine.DayCount`. `Basis` quyết định MẪU SỐ, không quyết
// định cách đếm ngày.
type AccrualParams struct {
	Principal   decimal.Decimal      // Gốc tính lãi
	AnnualRate  decimal.Decimal      // Lãi suất năm dạng phân số: 0.12 = 12%/năm
	DaysCounted int                  // Số ngày tính lãi, phải > 0
	Basis       entity.DayCountBasis // 30/360 | ACT/365
}

// InterestEngine là bộ toán lãi vay thuần.
//
// Rỗng hoàn toàn: không trạng thái, không phụ thuộc gì. Cố ý KHÔNG phải interface
// — chưa có nhu cầu thay thế, và interface rỗng ở đây chỉ thêm tầng giả. Xem
// tiền lệ `reconcile.EODReconciler` (`type EODReconciler struct{}`).
type InterestEngine struct{}

// NewInterestEngine trả về engine lãi. Không nhận dependency nào — hàm thuần thì
// không có gì để inject.
func NewInterestEngine() *InterestEngine { return &InterestEngine{} }

// Accrue tính lãi của MỘT kỳ:
//
//	30/360  : interest = principal × rate × days / 360
//	ACT/365 : interest = principal × rate × days / 365
//
// Trả về lãi đã làm tròn 4 chữ số thập phân (khớp NUMERIC(18,4)). Lỗi trả về
// kèm sentinel để test khẳng định đúng nguyên nhân, không phải `err != nil`.
func (e *InterestEngine) Accrue(p AccrualParams) (decimal.Decimal, error) {
	denominator, ok := basisDenominators[p.Basis]
	if !ok {
		return decimal.Zero, fmt.Errorf("accrue interest: %w (got %q)", entity.ErrInvalidDayCountBasis, p.Basis)
	}
	// Thứ tự kiểm tra: rẻ → đắt. `DaysCounted` kiểm trước vì đây là lỗi thường
	// gặp nhất (job chạy lệch ngày) và thông báo lỗi phải nói đúng nguyên nhân.
	if p.DaysCounted <= 0 {
		return decimal.Zero, fmt.Errorf("accrue interest: %w (got %d)", entity.ErrInvalidDaysCounted, p.DaysCounted)
	}
	if p.Principal.IsNegative() {
		return decimal.Zero, fmt.Errorf("accrue interest: %w: principal must not be negative, got %s",
			entity.ErrInvalidAmount, p.Principal)
	}
	if p.AnnualRate.IsNegative() {
		return decimal.Zero, fmt.Errorf("accrue interest: %w: annual rate must not be negative, got %s",
			entity.ErrInvalidAmount, p.AnnualRate)
	}

	days := decimal.NewFromInt(int64(p.DaysCounted))
	// Tích số là chính xác; DivRound làm tròn đúng MỘT lần trên cả phân số này.
	return p.Principal.Mul(p.AnnualRate).Mul(days).DivRound(decimal.NewFromInt(int64(denominator)), interestScale), nil
}

// DayCount trả về SỐ NGÀY LỊCH giữa `from` và `to`.
//
// CHUẨN HÓA 00:00:00 UTC Ở CẢ HAI MỐC — cùng quy ước `daysPastDue` của 14-03.
// Không chuẩn hóa thì hợp đồng đến hạn lúc 10:00 ngày D mà đo lúc 09:00 ngày D+1
// ra 0 ngày, còn kỳ tính lãi chạy lúc 17:00 lại ra 1 — cùng một sự kiện, hai
// con số. Chuẩn hóa giữ lãi và ngày trễ hạn luôn nói về cùng một bộ ngày.
//
// VỀ `basis`: tham số này KHÔNG đổi kết quả của hàm — cả hai cơ số đều đếm
// số ngày lịch, `basis` chỉ quyết định MẪU SỐ 360 hay 365 trong `Accrue`.
// Ta vẫn nhận nó vì (1) chặn sớm cơ số sai ở biên engine, (2) hợp đồng khớp với
// `LoanInterestAccrual.DayCountBasis` vốn mang cơ số theo từng bản ghi.
// Quy tắc điều chỉnh ngày kiểu ISDA 30/360 CHƯA có yêu cầu nghiệp vụ nào ở đây —
// xem backlog 14-04, KHÔNG tự phát minh.
//
// Trả về 0 (không phải lỗi) khi hai mốc cùng ngày: "chưa qua ngày nào" là kết
// quả hợp lệ, và nó là trường hợp bình thường nhất của job chạy nhiều lần/ngày.
func (e *InterestEngine) DayCount(basis entity.DayCountBasis, from, to time.Time) (int, error) {
	if !basis.Valid() {
		return 0, fmt.Errorf("day count: %w (got %q)", entity.ErrInvalidDayCountBasis, basis)
	}
	fromDay := utcMidnight(from)
	toDay := utcMidnight(to)
	if toDay.Before(fromDay) {
		return 0, fmt.Errorf("day count: %w: to %s is before from %s",
			entity.ErrInvalidDayCountRange,
			toDay.Format(tradeDateLayout), fromDay.Format(tradeDateLayout))
	}
	// Chia cho giờ rồi lấy nguyên: đã chuẩn hóa về 00:00 UTC nên hiệu luôn là bội
	// của 24h, không còn vấn đề giờ mùa hè của múi giờ địa phương.
	return int(toDay.Sub(fromDay).Hours() / 24), nil
}
