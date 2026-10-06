package fix

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// ExecutionReportDTO chứa dữ liệu thông điệp Execution Report (35=8) chuẩn FIX 4.4
type ExecutionReportDTO struct {
	OrderID      string           `json:"order_id"`       // Tag 37: MXV Order ID
	ClOrdID      string           `json:"cl_ord_id"`      // Tag 11: Client Order ID
	OrigClOrdID  string           `json:"orig_cl_ord_id"` // Tag 41: Original ClOrdID (khi Cancel/Replace)
	ExecID       string           `json:"exec_id"`        // Tag 17: Unique Execution ID
	ExecType     string           `json:"exec_type"`      // Tag 150: 0=New, 1=Partial, 2=Fill, 4=Canceled, 8=Rejected
	OrdStatus    string           `json:"ord_status"`     // Tag 39: 0=New, 1=Partial, 2=Filled, 4=Canceled, 8=Rejected
	Symbol       string           `json:"symbol"`         // Tag 55: Mã hợp đồng
	Side         entity.OrderSide `json:"side"`           // Tag 54: 1=BUY, 2=SELL
	LastPx       decimal.Decimal  `json:"last_px"`        // Tag 31: Giá khớp lệnh gần nhất
	LastQty      int64            `json:"last_qty"`       // Tag 32: Khối lượng khớp gần nhất
	CumQty       int64            `json:"cum_qty"`        // Tag 14: Tổng khối lượng tích lũy đã khớp
	AvgPx        decimal.Decimal  `json:"avg_px"`         // Tag 6: Giá khớp trung bình
	Text         string           `json:"text"`           // Tag 58: Lý do lỗi / ghi chú
	TransactTime time.Time        `json:"transact_time"`  // Tag 60
}

// QuickFIXGatewayAdapter cài đặt cổng FIX Protocol 4.4 kết nối Sở Giao dịch Hàng hóa (MXV)
type QuickFIXGatewayAdapter struct {
	mu           sync.RWMutex
	senderCompID string
	targetCompID string
	sentOrders   map[string]string // map[ClOrdID]rawFIXMessage
}

// NewQuickFIXGatewayAdapter khởi tạo adapter
func NewQuickFIXGatewayAdapter(senderCompID, targetCompID string) *QuickFIXGatewayAdapter {
	if senderCompID == "" {
		senderCompID = "FCOM_TV045"
	}
	if targetCompID == "" {
		targetCompID = "MXV_GW"
	}
	return &QuickFIXGatewayAdapter{
		senderCompID: senderCompID,
		targetCompID: targetCompID,
		sentOrders:   make(map[string]string),
	}
}

// fixOrdType map domain -> FIX tag 40 (OrdType), chuẩn FIX 4.4.
//
// 1=Market · 2=Limit · 3=Stop · 4=Stop Limit · 5=Market on Close.
//
// LƯU Ý 07-15: trước đây code viết tay
//
//	ordTypeVal := "2"; if MKT { ordTypeVal = "1" }
//
// ⇒ STP/STL rơi vào nhánh else và bị gửi đi **40=2 (Limit)** — sai loại lệnh, im
// lặng. Lưu ý thêm: `07-BACKEND-DISCUSS.md` §4 ghi "STP=4/STL=5", đó SAI — theo
// FIX 4.4 thì 4 là Stop Limit và 5 là Market on Close; làm theo sẽ khiến STP và
// STL cùng mang mã 4. Bảng map ở đây là nguồn duy nhất, có test bảo vệ.
var fixOrdType = map[entity.OrderType]string{
	entity.OrderTypeMKT: "1",
	entity.OrderTypeLO:  "2",
	entity.OrderTypeSTP: "3",
	entity.OrderTypeSTL: "4",
}

// fixTimeInForce map domain -> FIX tag 59 (TimeInForce), chuẩn FIX 4.4.
//
// 0=Day · 1=Good Till Cancel · 2=Good Till Date · 3=Immediate or Cancel ·
// 4=Fill or Kill.
//
// LƯU Ý 07-15: trước đây code đặt cứng `timeInForce := "0"` ⇒ **mọi** lệnh, kể
// cả IOC/FOK/GTC, đều đi ra sàn với nhãn Day. Đây là lỗi tiền thật.
var fixTimeInForce = map[entity.TimeInForce]string{
	entity.TIFDay: "0",
	entity.TIFGTC: "1",
	entity.TIFGTD: "2",
	entity.TIFIOC: "3",
	entity.TIFFOK: "4",
}

// SendNewOrderSingle tạo và gửi thông điệp New Order Single (35=D)
func (g *QuickFIXGatewayAdapter) SendNewOrderSingle(ctx context.Context, order *entity.Order) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	sideVal := "1" // 1 = Buy
	if order.Side == entity.SideSell {
		sideVal = "2" // 2 = Sell
	}

	ordTypeVal, ok := fixOrdType[order.OrderType]
	if !ok {
		return "", fmt.Errorf("quickfix: khong map duoc ord_type %q sang FIX tag 40", order.OrderType)
	}

	// TIF rỗng = DAY. FIX 4.4 §59: "Absence of this field is interpreted as DAY",
	// và đây cũng là hành vi cũ nên không phá call site nào chưa khai báo TIF.
	tif := order.TimeInForce
	if tif == "" {
		tif = entity.TIFDay
	}
	timeInForce, ok := fixTimeInForce[tif]
	if !ok {
		return "", fmt.Errorf("quickfix: khong map duoc time_in_force %q sang FIX tag 59", tif)
	}
	if tif == entity.TIFGTD && order.ExpireDate == nil {
		return "", fmt.Errorf("quickfix: time_in_force=GTD thiếu ExpireDate (FIX tag 126)")
	}

	// Tag 126 (ExpireTime, UTCTimestamp `YYYYMMDD-HH:MM:SS`) CHỈ đi kèm GTD.
	// KHÁC tag 59 — 59 là TimeInForce, đã dùng ở trên. Gửi thừa field ngoài mong
	// đợi thì sàn có thể từ chối cả thông điệp.
	expireTag := ""
	if tif == entity.TIFGTD {
		expireTag = fmt.Sprintf("|126=%s", order.ExpireDate.UTC().Format("20060102-15:04:05"))
	}

	// Cấu trúc gói tin FIX 4.4 phân cách bằng delimiter '|' hoặc '\x01' (SOH)
	raw := fmt.Sprintf("8=FIX.4.4|35=D|49=%s|56=%s|11=%s|55=%s|54=%s|38=%d|40=%s|44=%s|59=%s%s|1=%s|",
		g.senderCompID,
		g.targetCompID,
		order.ClientOrderID,
		order.ContractCode,
		sideVal,
		order.Quantity,
		ordTypeVal,
		order.Price.String(),
		timeInForce,
		expireTag,
		order.SubAccountNo,
	)

	g.sentOrders[order.ClientOrderID] = raw
	return raw, nil
}

// SendOrderCancelRequest tạo và gửi thông điệp Order Cancel Request (35=F)
func (g *QuickFIXGatewayAdapter) SendOrderCancelRequest(ctx context.Context, order *entity.Order) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	sideVal := "1"
	if order.Side == entity.SideSell {
		sideVal = "2"
	}

	cancelClOrdID := "CANCEL_" + order.ClientOrderID
	raw := fmt.Sprintf("8=FIX.4.4|35=F|49=%s|56=%s|11=%s|41=%s|55=%s|54=%s|38=%d|1=%s|",
		g.senderCompID,
		g.targetCompID,
		cancelClOrdID,
		order.ClientOrderID,
		order.ContractCode,
		sideVal,
		order.RemainingQuantity,
		order.SubAccountNo,
	)

	g.sentOrders[cancelClOrdID] = raw
	return nil
}

// GetSentRawMessage tra cứu gói tin FIX đã gửi
func (g *QuickFIXGatewayAdapter) GetSentRawMessage(clOrdID string) string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.sentOrders[clOrdID]
}

// ParseExecutionReport phân tích cú pháp chuỗi FIX thô 35=8 thành DTO
func ParseExecutionReport(raw string) (*ExecutionReportDTO, error) {
	tagMap := make(map[string]string)
	// Hỗ trợ cả dấu '|' và SOH '\x01'
	normalized := strings.ReplaceAll(raw, "\x01", "|")
	tokens := strings.Split(normalized, "|")

	for _, token := range tokens {
		if token == "" {
			continue
		}
		parts := strings.SplitN(token, "=", 2)
		if len(parts) == 2 {
			tagMap[parts[0]] = parts[1]
		}
	}

	if tagMap["35"] != "8" {
		return nil, fmt.Errorf("invalid FIX MsgType: expected 8, got %s", tagMap["35"])
	}

	side := entity.SideBuy
	if tagMap["54"] == "2" {
		side = entity.SideSell
	}

	lastQty, _ := strconv.ParseInt(tagMap["32"], 10, 64)
	cumQty, _ := strconv.ParseInt(tagMap["14"], 10, 64)

	lastPx, _ := decimal.NewFromString(tagMap["31"])
	avgPx, _ := decimal.NewFromString(tagMap["6"])

	return &ExecutionReportDTO{
		OrderID:      tagMap["37"],
		ClOrdID:      tagMap["11"],
		OrigClOrdID:  tagMap["41"],
		ExecID:       tagMap["17"],
		ExecType:     tagMap["150"],
		OrdStatus:    tagMap["39"],
		Symbol:       tagMap["55"],
		Side:         side,
		LastPx:       lastPx,
		LastQty:      lastQty,
		CumQty:       cumQty,
		AvgPx:        avgPx,
		Text:         tagMap["58"],
		TransactTime: time.Now(),
	}, nil
}

// BuildExecutionReportString hỗ trợ test sinh thông điệp Execution Report chuẩn FIX
func BuildExecutionReportString(
	orderID, clOrdID, origClOrdID, execID, execType, ordStatus, symbol string,
	side entity.OrderSide, lastPx decimal.Decimal, lastQty, cumQty int64,
	avgPx decimal.Decimal, text string,
) string {
	sideVal := "1"
	if side == entity.SideSell {
		sideVal = "2"
	}
	return fmt.Sprintf("8=FIX.4.4|35=8|49=MXV_GW|56=FCOM_TV045|37=%s|11=%s|41=%s|17=%s|150=%s|39=%s|55=%s|54=%s|31=%s|32=%d|14=%d|6=%s|58=%s|",
		orderID, clOrdID, origClOrdID, execID, execType, ordStatus, symbol, sideVal, lastPx.String(), lastQty, cumQty, avgPx.String(), text)
}
