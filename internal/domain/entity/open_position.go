package entity

import "github.com/shopspring/decimal"

// OpenPosition là trạng thái vị thế ĐANG MỞ của nhà đầu tư trên một hợp đồng.
//
// 07-19 (option-a): suy ra từ chuỗi `order_matches` bằng projection, không nhập tay.
//
// KHÁC `Position` (margin) ở chỗ: `Position` có `Multiplier` và hai mức ký quỹ để
// tính P&L tạm tính. Ở đây `commodities.contract_size` đang rỗng nên **không có hệ
// số nhân**, mà bỏ `Multiplier` vào struct thì sẽ khiến lớp trên đọc một con số 0 và
// tưởng lãi/lỗ bằng 0. Vì vậy `OpenPosition` cố tình **không** mang trường suy ra
// được P&L. Muốn thêm P&L thì phải bổ sung nguồn hệ số nhân trước, không phải thêm
// một field rỗng.
type OpenPosition struct {
	SubAccountNo string
	ContractCode string
	// Side là `SideBuy` (long) hoặc `SideSell` (short). Một cặp (tiểu khoản, hợp
	// đồng) sinh **hai** `OpenPosition` nếu có cả long lẫn short.
	Side         OrderSide
	OpenQuantity int64
	AvgCostPrice decimal.Decimal
	// TotalFeeVND là tổng phí đã ghi trên `order_matches` cho cặp (tiểu khoản,
	// hợp đồng), **không** tính riêng theo phía vì bảng chỉ ghi một cột `fee`.
	TotalFeeVND decimal.Decimal
}

// IsLong cho biết đây là phía long.
func (p *OpenPosition) IsLong() bool { return p.Side == SideBuy }

// NotionalUSD là giá trị danh nghĩa `giá vốn × số lượng`.
//
// Đây **KHÔNG** phải P&L và cũng **KHÔNG** phải giá trị hợp đồng theo USD thật — nó
// thiếu hệ số nhân giống `CalculateUnrealizedPnL`. Tên gọi cố tình nói rõ để không ai
// dùng nhầm làm số báo cáo lãi/lỗ.
func (p *OpenPosition) NotionalUSD() decimal.Decimal {
	return p.AvgCostPrice.Mul(decimal.NewFromInt(p.OpenQuantity))
}
