package port

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
)

// Quote là ảnh chụp giá của một hợp đồng tại một thời điểm.
//
// Vì sao gộp giá giao dịch với giá tham chiếu trong một struct: guide HDSD yêu cầu
// màn đặt lệnh hiện GIÁ TRẦN / GIÁ THAM CHIẾU / GIÁ SÀN ngay dưới mã (hình
// §3.2.1), tức là cùng một lần đọc phải lấy được cả hai nhóm. Tách làm hai port
// sẽ khiến mỗi màn phải gọi 2 lần cho cùng 1 hợp đồng.
//
// Quan hệ với `MarketDataPort` (margin_port.go): port đó chỉ có
// GetLatestPrice + GetPriceRange, phục vụ Mark-to-Market của margin engine và
// **chỉ** có mock trong test dùng — chưa có adapter sản xuất. `MarketQuotePort`
// bổ sung phần đầy đủ (giá giao dịch + ngưỡng + sàn + tham chiếu + volume + mốc
// thời gian) mà không phá 6 mock đang implement port cũ.
type Quote struct {
	ContractCode string
	// Nhóm 1 — giá giao dịch, nguồn bảng contract_quotes.
	LastPrice decimal.Decimal
	BidPrice  decimal.Decimal
	AskPrice  decimal.Decimal
	Volume    decimal.Decimal
	// Nhóm 2 — giá tham chiếu, nguồn bảng contracts.
	//
	// Quyết định D1 (2026-10-05): ReferencePrice đọc từ cột reference_price.
	// Cột ref_price là legacy của bộ 000002, KHÔNG đọc ở đây.
	CeilingPrice    decimal.Decimal
	FloorPrice      decimal.Decimal
	ReferencePrice  decimal.Decimal
	SettlementPrice decimal.Decimal
	UpdatedAt       time.Time
}

// MarketQuotePort đọc giá hiện tại của hợp đồng.
//
// Phạm vi: nguồn là PostgreSQL (quyết định D2) — contract_quotes cho giá giao
// dịch, contracts cho giá tham chiếu. Đây KHÔNG phải giá khớp lệnh trực tiếp
// từ MXV; khi có QuickFIX Initiator thật thì chỉ thay adapter, port giữ nguyên.
type MarketQuotePort interface {
	// Quote trả giá của một hợp đồng.
	// Mã chưa có dòng trong contract_quotes thì trả sentinel error, KHÔNG trả
	// Quote rỗng: giá 0 là dữ liệu hỏng và sẽ lọt thẳng lên UI.
	Quote(ctx context.Context, contractCode string) (Quote, error)

	// ListQuotes trả giá của mọi hợp đồng đang có dòng giá, sắp theo mã.
	ListQuotes(ctx context.Context) ([]Quote, error)
}
