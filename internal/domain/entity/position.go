package entity

import (
	"fmt"

	"github.com/shopspring/decimal"
)

// Position đại diện cho vị thế mở của nhà đầu tư trên hợp đồng phái sinh
type Position struct {
	PositionID               string          `json:"position_id"`
	SubAccountNo             string          `json:"sub_account_no"`
	ContractCode             string          `json:"contract_code"`
	Side                     OrderSide       `json:"side"` // SideBuy (Long) hoặc SideSell (Short)
	OpenQuantity             int64           `json:"open_quantity"`
	AvgCostPrice             decimal.Decimal `json:"avg_cost_price"`
	Multiplier               decimal.Decimal `json:"multiplier"`
	InitialMarginPerLot      decimal.Decimal `json:"initial_margin_per_lot"`
	MaintenanceMarginPerLot  decimal.Decimal `json:"maintenance_margin_per_lot"`
	Currency                 string          `json:"currency"` // Thường là "USD" đối với hàng hóa MXV liên thông
}

// CalculateUnrealizedPnL tính toán Lãi/Lỗ Tạm tính (Unrealized PnL) theo nguyên tệ (USD)
// Công thức chuẩn theo fcom-order-engine-algorithms.md:
// - Long: (CurrentMarketPrice - AvgCostPrice) * OpenQuantity * Multiplier
// - Short: (AvgCostPrice - CurrentMarketPrice) * OpenQuantity * Multiplier
func (p *Position) CalculateUnrealizedPnL(marketPrice decimal.Decimal) decimal.Decimal {
	qtyDecimal := decimal.NewFromInt(p.OpenQuantity)
	var priceDiff decimal.Decimal

	if p.Side == SideBuy {
		// Vị thế Mua (Long)
		priceDiff = marketPrice.Sub(p.AvgCostPrice)
	} else {
		// Vị thế Bán (Short)
		priceDiff = p.AvgCostPrice.Sub(marketPrice)
	}

	return priceDiff.Mul(qtyDecimal).Mul(p.Multiplier)
}

// TotalInitialMargin tính tổng ký quỹ ban đầu yêu cầu cho vị thế
func (p *Position) TotalInitialMargin() decimal.Decimal {
	qtyDecimal := decimal.NewFromInt(p.OpenQuantity)
	return p.InitialMarginPerLot.Mul(qtyDecimal)
}

// TotalMaintenanceMargin tính tổng ký quỹ duy trì yêu cầu cho vị thế
func (p *Position) TotalMaintenanceMargin() decimal.Decimal {
	qtyDecimal := decimal.NewFromInt(p.OpenQuantity)
	return p.MaintenanceMarginPerLot.Mul(qtyDecimal)
}

// Validate kiểm tra tính hợp lệ của Position
func (p *Position) Validate() error {
	if p.OpenQuantity <= 0 {
		return fmt.Errorf("open quantity must be positive, got %d", p.OpenQuantity)
	}
	if !p.AvgCostPrice.IsPositive() {
		return fmt.Errorf("avg cost price must be positive, got %s", p.AvgCostPrice)
	}
	if !p.Multiplier.IsPositive() {
		return fmt.Errorf("multiplier must be positive, got %s", p.Multiplier)
	}
	if p.Side != SideBuy && p.Side != SideSell {
		return fmt.Errorf("invalid position side: %s", p.Side)
	}
	return nil
}
