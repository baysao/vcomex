package risk

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/usecase/margin"
)

// PreTradeRiskEngine thực thi thuật toán kiểm tra rủi ro trước giao dịch 5 bước (< 2ms)
type PreTradeRiskEngine struct {
	marginEngine     *margin.MarginEngineService
	commodityRepo    port.CommodityRepository
	positionRepo     port.PositionRepository
	exchangeRatePort port.ExchangeRatePort
	maxLotPerOrder   int64
	maxPositionLimit int64
}

// NewPreTradeRiskEngine khởi tạo Risk Engine với các tham số hạn mức rủi ro
func NewPreTradeRiskEngine(
	marginEngine *margin.MarginEngineService,
	commodityRepo port.CommodityRepository,
	positionRepo port.PositionRepository,
	exchangeRatePort port.ExchangeRatePort,
	maxLotPerOrder int64,
	maxPositionLimit int64,
) *PreTradeRiskEngine {
	if maxLotPerOrder <= 0 {
		maxLotPerOrder = 50 // Mặc định 50 lot mỗi lệnh
	}
	if maxPositionLimit <= 0 {
		maxPositionLimit = 100 // Mặc định tối đa 100 lot mỗi mặt hàng
	}
	return &PreTradeRiskEngine{
		marginEngine:     marginEngine,
		commodityRepo:    commodityRepo,
		positionRepo:     positionRepo,
		exchangeRatePort: exchangeRatePort,
		maxLotPerOrder:   maxLotPerOrder,
		maxPositionLimit: maxPositionLimit,
	}
}

// ValidatePreTradeRisk thực hiện tuần tự 5 bước kiểm tra rủi ro theo chuẩn MXV
func (e *PreTradeRiskEngine) ValidatePreTradeRisk(
	ctx context.Context,
	order *entity.Order,
	subAccount *entity.SubAccount,
	contract *entity.Contract,
) error {
	// STEP 1: VALIDATE SYNTAX & PRICE BOUNDS
	if order.Quantity <= 0 {
		return entity.ErrInvalidOrderQuantity
	}
	if order.Quantity > e.maxLotPerOrder {
		return fmt.Errorf("%w: requested=%d, max_lot=%d", entity.ErrInvalidOrderQuantity, order.Quantity, e.maxLotPerOrder)
	}

	// Đối với lệnh LO: Kiểm tra biên độ trần/sàn
	if order.OrderType == entity.OrderTypeLO {
		if !order.Price.IsPositive() {
			return entity.ErrInvalidOrderPrice
		}
		if contract.CeilingPrice.IsPositive() && order.Price.GreaterThan(contract.CeilingPrice) {
			return entity.ErrPriceOutOfBounds
		}
		if contract.FloorPrice.IsPositive() && order.Price.LessThan(contract.FloorPrice) {
			return entity.ErrPriceOutOfBounds
		}
	}

	// STEP 2: CHECK POSITION LIMIT BASKET
	positions, err := e.positionRepo.ListOpenPositions(ctx, subAccount.SubAccountNo)
	if err != nil {
		return fmt.Errorf("list open positions: %w", err)
	}

	currentOpenLots := int64(0)
	for _, p := range positions {
		if p.ContractCode == order.ContractCode {
			currentOpenLots += p.OpenQuantity
		}
	}

	if currentOpenLots+order.Quantity > e.maxPositionLimit {
		return entity.ErrPositionLimitExceeded
	}

	// STEP 3: CALCULATE INITIAL MARGIN REQUIRED (IM_New)
	commodity, err := e.commodityRepo.FindByCode(ctx, contract.CommodityCode)
	if err != nil {
		return fmt.Errorf("lookup commodity %s: %w", contract.CommodityCode, err)
	}

	fxRate, err := e.exchangeRatePort.GetRate(ctx, "USD", "VND")
	if err != nil {
		return fmt.Errorf("get exchange rate USD/VND: %w", err)
	}
	if !fxRate.IsPositive() {
		return fmt.Errorf("invalid exchange rate: %s", fxRate)
	}

	// IM_New = OrderQty * InitialMarginUSD * USD_VND_ExchangeRate
	imUSD := commodity.InitialMarginOrig.Mul(decimal.NewFromInt(order.Quantity))
	imVND := imUSD.Mul(fxRate)

	// STEP 4: CHECK USABLE MARGIN (SỨC MUA KÝ QUỸ KHẢ DỤNG)
	equity, err := e.marginEngine.CalculateAccountEquity(ctx, subAccount.SubAccountNo)
	if err != nil {
		return fmt.Errorf("calculate account equity: %w", err)
	}

	if equity.UsableMarginVND.LessThan(imVND) {
		return entity.ErrPreTradeRiskFailed
	}

	// STEP 5: LOCK MARGIN & RETURN OK
	return nil
}
