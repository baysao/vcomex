package fix

import (
	"fmt"
	"strconv"
	"sync"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// MXVTestnetSimulator giả lập phản hồi của hệ thống Gateway Sở Giao dịch Hàng hóa Việt Nam
type MXVTestnetSimulator struct {
	mu            sync.Mutex
	sessionOpen   bool
	orders        map[string]*entity.Order
	currentExecID int64
}

// NewMXVTestnetSimulator khởi tạo Simulator Sở MXV
func NewMXVTestnetSimulator() *MXVTestnetSimulator {
	return &MXVTestnetSimulator{
		orders: make(map[string]*entity.Order),
	}
}

// HandleInboundFIX tiếp nhận và phản hồi điện FIX từ FCom theo quy chuẩn MXV Testnet
func (sim *MXVTestnetSimulator) HandleInboundFIX(raw string) (string, error) {
	sim.mu.Lock()
	defer sim.mu.Unlock()

	tags := parseRawTags(raw)
	msgType := tags["35"]
	clOrdID := tags["11"]

	sim.currentExecID++
	execID := fmt.Sprintf("MXV_EXEC_%08d", sim.currentExecID)

	switch msgType {
	case "A": // Logon
		sim.sessionOpen = true
		return fmt.Sprintf("8=FIX.4.4|9=0|35=A|34=1|49=MXV_GW|56=%s|98=0|108=30|10=000|", tags["49"]), nil

	case "0": // Heartbeat
		return "", nil

	case "1": // Test Request
		testReqID := tags["112"]
		return fmt.Sprintf("8=FIX.4.4|9=0|35=0|34=2|49=MXV_GW|56=%s|112=%s|10=000|", tags["49"], testReqID), nil

	case "D": // New Order Single (Lệnh mới)
		orderQty, _ := strconv.ParseInt(tags["38"], 10, 64)
		// 07-15: đủ 4 loại theo FIX 4.4 — 1=Market, 2=Limit, 3=Stop, 4=Stop Limit.
		// Trước đây chỉ nhận 1/2 và mọi ordType khác rơi xuống lỗi
		// "unsupported OrdType" ⇒ simulator **từ chối** STP/STL dù gateway đã gửi
		// được (vì trước đó chúng bị gửi sai thành 40=2, nên lỗi này bị che).
		ordType := tags["40"]
		priceStr := tags["44"]
		if priceStr == "" {
			priceStr = "1400.00"
		}
		price, _ := decimal.NewFromString(priceStr)
		side := tags["54"]
		symbol := tags["55"]
		mxvOrderID := fmt.Sprintf("MXV_ORD_%08d", sim.currentExecID)

		if ordType == "2" || ordType == "3" || ordType == "4" {
			// LO (40=2) và STP/STL (40=3/4) đều là lệnh **nghỉm trên sàn chờ khớp**:
			// lệnh dừng chưa kích hoạt thì chưa phải lệnh thị trường, nên trả về
			// 35=8 New (OrdStatus=0, LeavesQty=OrderQty, CumQty=0) — khớp với nhánh LO.
			// Chỉ MKT (40=1) mới khớp ngay.
			//
			// STP dùng giá dừng (tag 99 StopPx), STL dùng cả 44 và 99. Simulator
			// không mô phỏng logic kích hoạt theo giá — việc đó thuộc
			// TriggerEngine, không phải tầng FIX.
			reply := fmt.Sprintf("8=FIX.4.4|9=0|35=8|34=%d|49=MXV_GW|56=%s|11=%s|37=%s|17=%s|150=0|39=0|55=%s|54=%s|38=%d|44=%s|32=0|31=0|151=%d|14=0|6=0|10=000|",
				sim.currentExecID, tags["49"], clOrdID, mxvOrderID, execID, symbol, side, orderQty, price.String(), orderQty)
			return reply, nil
		}

		if ordType == "1" {
			// Lệnh MKT: Khớp ngay toàn bộ 35=8 Filled (OrdStatus=2, LastQty=OrderQty, CumQty=OrderQty)
			reply := fmt.Sprintf("8=FIX.4.4|9=0|35=8|34=%d|49=MXV_GW|56=%s|11=%s|37=%s|17=%s|150=2|39=2|55=%s|54=%s|38=%d|44=%s|32=%d|31=%s|151=0|14=%d|6=%s|10=000|",
				sim.currentExecID, tags["49"], clOrdID, mxvOrderID, execID, symbol, side, orderQty, price.String(), orderQty, price.String(), orderQty, price.String())
			return reply, nil
		}

		return "", fmt.Errorf("unsupported OrdType: %s", ordType)

	case "F": // Order Cancel Request (Hủy lệnh)
		origClOrdID := tags["41"]
		mxvOrderID := fmt.Sprintf("MXV_ORD_C_%08d", sim.currentExecID)

		// Phản hồi 35=8 Canceled (OrdStatus=4)
		reply := fmt.Sprintf("8=FIX.4.4|9=0|35=8|34=%d|49=MXV_GW|56=%s|11=%s|41=%s|37=%s|17=%s|150=4|39=4|10=000|",
			sim.currentExecID, tags["49"], clOrdID, origClOrdID, mxvOrderID, execID)
		return reply, nil

	default:
		return "", fmt.Errorf("unhandled message type: %s", msgType)
	}
}

// TestnetVerificationResult ghi nhận kết quả nghiệm thu toàn bộ kịch bản Testnet
type TestnetVerificationResult struct {
	SessionLogonPassed bool
	HeartbeatPassed    bool
	TC_ORD_001_Passed  bool // Đặt lệnh Giới hạn hợp lệ
	TC_ORD_002_Passed  bool // Chặn lệnh do thiếu ký quỹ khả dụng
	TC_ORD_003_Passed  bool // Lệnh thị trường khớp ngay
	TC_ORD_007_Passed  bool // Hủy lệnh chờ khớp
	TC_RISK_001_Passed bool // Cảnh báo Call Margin
	TC_RISK_002_Passed bool // Tự động ép đóng vị thế (Auto Force Close)
	AllPassed          bool
}

// CheckAllPassed tổng kết trạng thái tất cả các kịch bản
func (r *TestnetVerificationResult) CheckAllPassed() bool {
	r.AllPassed = r.SessionLogonPassed &&
		r.HeartbeatPassed &&
		r.TC_ORD_001_Passed &&
		r.TC_ORD_002_Passed &&
		r.TC_ORD_003_Passed &&
		r.TC_ORD_007_Passed &&
		r.TC_RISK_001_Passed &&
		r.TC_RISK_002_Passed
	return r.AllPassed
}
