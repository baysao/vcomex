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

// SendNewOrderSingle tạo và gửi thông điệp New Order Single (35=D)
func (g *QuickFIXGatewayAdapter) SendNewOrderSingle(ctx context.Context, order *entity.Order) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	sideVal := "1" // 1 = Buy
	if order.Side == entity.SideSell {
		sideVal = "2" // 2 = Sell
	}

	ordTypeVal := "2" // 2 = Limit (LO)
	if order.OrderType == entity.OrderTypeMKT {
		ordTypeVal = "1" // 1 = Market (MKT)
	}

	timeInForce := "0" // 0 = Day

	// Cấu trúc gói tin FIX 4.4 phân cách bằng delimiter '|' hoặc '\x01' (SOH)
	raw := fmt.Sprintf("8=FIX.4.4|35=D|49=%s|56=%s|11=%s|55=%s|54=%s|38=%d|40=%s|44=%s|59=%s|1=%s|",
		g.senderCompID,
		g.targetCompID,
		order.ClientOrderID,
		order.ContractCode,
		sideVal,
		order.Quantity,
		ordTypeVal,
		order.Price.String(),
		timeInForce,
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
