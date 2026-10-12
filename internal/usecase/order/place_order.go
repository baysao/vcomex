package order

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// PlaceOrderInput chứa dữ liệu đầu vào cho Use Case đặt lệnh
type PlaceOrderInput struct {
	OrderID       int64
	ClientOrderID string
	SubAccountNo  string
	ContractCode  string
	Side          entity.OrderSide
	OrderType     entity.OrderType
	Price         decimal.Decimal
	StopPrice     *decimal.Decimal // STP/STL/OCO: giá dừng điều kiện (12-02)
	OcoGroupID    string           // OCO: mã nhóm nếu client cung cấp (sinh tự động khi rỗng)
	TrailOffset   *decimal.Decimal // Trailing Stop: biên độ trượt (12-03)
	RefPrice      *decimal.Decimal // Trailing Stop: giá tham chiếu để khởi tạo stop (refPrice ∓ offset)
	Quantity      int64
	// TimeInForce + ExpireDate (07-17 — đóng nợ 07-15). Rỗng ⇒ DAY, giữ nguyên
	// hành vi cũ cho mọi caller hiện có (OCO/trailing cũng không khai báo).
	TimeInForce entity.TimeInForce
	ExpireDate  *time.Time
	// Paper (16-01 AC-1): true ⇒ bỏ qua venue send ở bước 6, lệnh ghi SENT với
	// mxv_order_id PAPER-<OrderID>. Mặc định false — mọi caller hiện có giữ nguyên.
	Paper bool
}

// PlaceOrderOutput chứa kết quả trả về sau khi đặt lệnh thành công
type PlaceOrderOutput struct {
	Order *entity.Order
}

// PlaceOrderUseCase thực thi quy trình điều phối đặt lệnh tuân thủ Clean Architecture
type PlaceOrderUseCase struct {
	subAccountRepo port.SubAccountRepository
	contractRepo   port.ContractRepository
	orderRepo      port.OrderRepository
	riskValidator  port.PreTradeRiskValidator
	fixGateway     port.FIXGatewayPort
	eventPublisher port.OrderEventPublisher
	spamGuard      *OrderSpamGuard      // FRD-03: nil → bỏ qua (backward-compat)
	ocon           *OcoManager          // 12-02 OCO: nil → OrderTypeOCO bị từ chối tường minh (backward-compat)
	trail          *TrailingStopManager // 12-03 trailing: nil → OrderTypeTrailingStop bị từ chối tường minh
}

// placeOrderOption là tùy chọn khởi tạo PlaceOrderUseCase. Go chỉ cho phép 1 tham số variadic —
// gộp các optional dep vào một giao diện marker để vừa giữ kiểu an toàn, vừa không phá consumer cũ.
type placeOrderOption interface{ placeOrderOption() }

func (*OrderSpamGuard) placeOrderOption()      {}
func (*OcoManager) placeOrderOption()          {}
func (*TrailingStopManager) placeOrderOption() {}

// NewPlaceOrderUseCase khởi tạo Use Case với các Ports được tiêm phụ thuộc (Dependency Injection).
// spamGuard/ocon là các optional dep — gọi với 6 tham số vẫn hợp lệ (backward-compatible).
func NewPlaceOrderUseCase(
	subAccountRepo port.SubAccountRepository,
	contractRepo port.ContractRepository,
	orderRepo port.OrderRepository,
	riskValidator port.PreTradeRiskValidator,
	fixGateway port.FIXGatewayPort,
	eventPublisher port.OrderEventPublisher,
	optionals ...placeOrderOption,
) *PlaceOrderUseCase {
	uc := &PlaceOrderUseCase{
		subAccountRepo: subAccountRepo,
		contractRepo:   contractRepo,
		orderRepo:      orderRepo,
		riskValidator:  riskValidator,
		fixGateway:     fixGateway,
		eventPublisher: eventPublisher,
	}
	for _, opt := range optionals {
		switch v := opt.(type) {
		case *OrderSpamGuard:
			uc.spamGuard = v
		case *OcoManager:
			uc.ocon = v
		case *TrailingStopManager:
			uc.trail = v
		}
	}
	return uc
}

// Execute thực thi 10 bước kiểm tra và định tuyến lệnh
func (uc *PlaceOrderUseCase) Execute(ctx context.Context, input PlaceOrderInput) (*PlaceOrderOutput, error) {
	// 0. FRD-03 OrderSpamGuard — kiểm soát spam ngay từ đầu flow (trước cả lookup),
	//    đếm mọi attempt đặt/hủy trong cửa sổ 5s per sub_account (không đổi logic tài chính).
	if uc.spamGuard != nil {
		if err := uc.spamGuard.CheckAllowed(input.SubAccountNo); err != nil {
			return nil, err
		}
		uc.spamGuard.Record(input.SubAccountNo)
	}

	// 1. Kiểm tra tồn tại và tính hợp lệ của tiểu khoản
	subAccount, err := uc.subAccountRepo.FindBySubAccountNo(ctx, input.SubAccountNo)
	if err != nil {
		return nil, fmt.Errorf("lookup sub-account %s: %w", input.SubAccountNo, err)
	}
	if subAccount.Status != "ACTIVE" {
		return nil, fmt.Errorf("%w: sub-account %s is %s", entity.ErrAccountLocked, subAccount.SubAccountNo, subAccount.Status)
	}

	// 2. Tra cứu thông số hợp đồng hàng hóa MXV
	contract, err := uc.contractRepo.FindByCode(ctx, input.ContractCode)
	if err != nil {
		return nil, fmt.Errorf("lookup contract %s: %w", input.ContractCode, err)
	}

	// 2b. OCO là lệnh ghép (2 chân TP + SL) — delegate sang OcoManager, không đi qua flow lệnh đơn.
	if input.OrderType == entity.OrderTypeOCO {
		if uc.ocon == nil {
			return nil, fmt.Errorf("OCO order type requires OcoManager support")
		}
		return uc.ocon.PlaceOco(ctx, input)
	}

	// 2c. Trailing Stop — delegate sang TrailingStopManager (hold-then-send 12-01: stop giữ
	// in-memory, risk tại KÍCH HOẠT như STP/STL). Không đi qua flow lệnh đơn (chưa gửi 35=D).
	if input.OrderType == entity.OrderTypeTrailingStop {
		if uc.trail == nil {
			return nil, fmt.Errorf("trailing stop order type requires TrailingStopManager support")
		}
		ord, err := uc.trail.PlaceTrailingStop(ctx, input)
		if err != nil {
			return nil, err
		}
		return &PlaceOrderOutput{Order: ord}, nil
	}

	// 3. Khởi tạo Entity Order ở trạng thái PENDING_SEND
	orderID := input.OrderID
	if orderID == 0 {
		orderID = time.Now().UnixNano()
	}

	ord, err := entity.NewOrder(
		orderID,
		input.ClientOrderID,
		input.SubAccountNo,
		input.ContractCode,
		input.Side,
		input.OrderType,
		input.Price,
		input.Quantity,
	)
	if err != nil {
		return nil, fmt.Errorf("create order entity: %w", err)
	}

	// 3b. Gán TimeInForce/ExpireDate TRƯỚC bước 4 (risk) để lệnh sai bị chặn sớm,
	// không tạo rác trong repo. Setter tự kiểm tra: TIF lạ / GTD thiếu ngày /
	// ngày đã qua đều trả lỗi tường minh chứ không rơi về Day âm thầm.
	if err := ord.SetTimeInForce(input.TimeInForce, input.ExpireDate); err != nil {
		return nil, fmt.Errorf("time_in_force: %w", err)
	}

	// 4. Kiểm tra Pre-trade Risk In-Memory (< 2ms)
	if err := uc.riskValidator.ValidatePreTradeRisk(ctx, ord, subAccount, contract); err != nil {
		_ = ord.Reject(err.Error())
		_ = uc.orderRepo.Save(ctx, ord)
		_ = uc.eventPublisher.PublishOrderRejected(ctx, ord, err.Error())
		if errors.Is(err, entity.ErrPreTradeRiskFailed) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %w", entity.ErrPreTradeRiskFailed, err)
	}

	// 5. Lưu Order PENDING_SEND vào Repository
	if err := uc.orderRepo.Save(ctx, ord); err != nil {
		return nil, fmt.Errorf("persist pending order: %w", err)
	}

	// 6. Gửi điện FIX 35=D (New Order Single) sang Sở MXV — trừ khi Paper
	// (16-01 AC-1: paper chặn venue, lệnh vẫn đi hết vòng đời SENT để fill/cancel
	// test được; mxv_order_id PAPER-<OrderID> phân biệt rõ với venue id thật).
	if input.Paper {
		if err := ord.MarkSent("PAPER-" + strconv.FormatInt(ord.OrderID, 10)); err != nil {
			return nil, fmt.Errorf("mark paper order sent: %w", err)
		}
		if err := uc.orderRepo.Save(ctx, ord); err != nil {
			return nil, fmt.Errorf("update paper sent order: %w", err)
		}
		_ = uc.eventPublisher.PublishOrderPlaced(ctx, ord)
		return &PlaceOrderOutput{Order: ord}, nil
	}
	mxvOrderID, err := uc.fixGateway.SendNewOrderSingle(ctx, ord)
	if err != nil {
		_ = ord.Reject("FIX Gateway error: " + err.Error())
		_ = uc.orderRepo.Save(ctx, ord)
		_ = uc.eventPublisher.PublishOrderRejected(ctx, ord, err.Error())
		return nil, fmt.Errorf("fix gateway send order: %w", err)
	}

	// 7. Cập nhật trạng thái SENT và lưu vết
	if err := ord.MarkSent(mxvOrderID); err != nil {
		return nil, fmt.Errorf("mark order sent: %w", err)
	}
	if err := uc.orderRepo.Save(ctx, ord); err != nil {
		return nil, fmt.Errorf("update sent order: %w", err)
	}

	// 8. Phát sinh sự kiện Kafka OrderPlaced
	_ = uc.eventPublisher.PublishOrderPlaced(ctx, ord)

	return &PlaceOrderOutput{Order: ord}, nil
}
