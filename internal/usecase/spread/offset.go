package spread

import (
	"fmt"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// OffsetRequiredMargin tinh ky quy cap spread (EPC-11, 15-03).
// Tang spread RIENG — MarginEngine.CalculateAccountEquity KHONG bi goi o day;
// AF engine doc ket qua nay neu can (wire la viec cua 15-04/backlog).
//
// Hai method (config tren SpreadPair, khong hardcode):
//
//	MAX_LEG       = max(imA, imB)            — ky quy bang chan nang hon
//	SUM_DISCOUNT  = (imA+imB) x (1 - rho)    — bu tru theo he so tuong quan
//
// decimal o moi buoc (Rule 1). Khong float. Mau ket qua 4 chu so thap phan
// khop NUMERIC(18,4) cua margin engine.
func OffsetRequiredMargin(imA, imB decimal.Decimal, method entity.SpreadOffsetMethod, rho decimal.Decimal) (decimal.Decimal, error) {
	if imA.IsNegative() || imB.IsNegative() {
		return decimal.Zero, fmt.Errorf("spread offset: margin khong duoc am (imA=%s, imB=%s)", imA, imB)
	}
	if rho.IsNegative() || rho.GreaterThan(decimal.NewFromInt(1)) {
		return decimal.Zero, fmt.Errorf("spread offset: %w (got %s)", entity.ErrInvalidCorrelationRatio, rho)
	}
	switch method {
	case entity.SpreadOffsetMaxLeg:
		if imA.GreaterThanOrEqual(imB) {
			return imA, nil
		}
		return imB, nil
	case entity.SpreadOffsetSumDiscount:
		sum := imA.Add(imB)
		discount := decimal.NewFromInt(1).Sub(rho)
		return sum.Mul(discount), nil
	default:
		return decimal.Zero, fmt.Errorf("spread offset: offset_method invalid (got %q)", method)
	}
}
