package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// PgTradingReadRepository (07-18) — phần đọc còn thiếu cho API nhà đầu tư.
//
// CỐ Ý chỉ có MỘT method: ba phần đọc còn lại (lịch sử đặt lệnh, khớp lệnh, ngân
// hàng) đã có sẵn ở `PgOrderRepository`/`PgCustomerRepository` — viết lại là tạo
// hai đường đọc cho cùng một bảng, tức là tạo chỗ cho chúng lệch nhau. Đây là cùng
// dạng lỗi "hai bản tồn tại" đã dính nhiều lần ở dự án.
type PgTradingReadRepository struct {
	pool *pgxpool.Pool
}

func NewPgTradingReadRepository(pool *pgxpool.Pool) *PgTradingReadRepository {
	return &PgTradingReadRepository{pool: pool}
}

// cashStatementColumns là cột đọc, khớp thứ tự quét bên dưới.
const cashStatementColumns = `trans_id, sub_account_no, trans_code, amount, fee_amount,
	before_balance, after_balance, status, maker_id, description, created_at`

// ListCashStatements trả sao kê tiền MỚI NHẤT TRƯỚC (sao kê đọc từ mới về cũ thì
// khách không phải cuộn tới cuối để xem giao dịch hôm nay).
func (r *PgTradingReadRepository) ListCashStatements(ctx context.Context, subAccountNo string, limit, offset int) ([]*entity.CashTransaction, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM cash_transactions WHERE sub_account_no = $1`, subAccountNo).
		Scan(&total); err != nil {
		return nil, 0, err
	}

	// LIMIT/OFFSET ép kiểu `int` trong SQL: Postgrec suy luận kiểu của biểu thức LIMIT
	// theo tham số, truyền `int64` có thể lỗi kiểu. Bỏ ràng buộc tầng đây, handler đã
	// chặn trước (limit mặc định 50, trần 200).
	rows, err := r.pool.Query(ctx,
		`SELECT `+cashStatementColumns+`
		 FROM cash_transactions
		 WHERE sub_account_no = $1
		 ORDER BY created_at DESC, trans_id DESC
		 LIMIT $2 OFFSET $3`, subAccountNo, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	// KHÔNG trả nil: handler sẽ đưa thẳng ra JSON, `null` khác `[]` và web sẽ phải
	// phân biệt hai thứ cho cùng một ý nghĩa "không có dòng nào".
	results := []*entity.CashTransaction{}
	for rows.Next() {
		tx := &entity.CashTransaction{}
		if err := rows.Scan(
			&tx.TransID, &tx.SubAccountNo, &tx.TransCode, &tx.Amount, &tx.FeeAmount,
			&tx.BeforeBalance, &tx.AfterBalance, &tx.Status, &tx.MakerID,
			&tx.Description, &tx.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		results = append(results, tx)
	}
	return results, total, rows.Err()
}

// interface check — giữ ràng buộc với port, đổi chữ ký là biết ngay.
var _ port.TradingReadPort = (*PgTradingReadRepository)(nil)

// ---------------------------------------------------------------------------
// PgInvestorReportStore — GHÉP các repo đã có lại thành đúng interface mà handler
// cần (`delivery.InvestorReportStore`).
//
// Vì sao phải ghép thay vì bắt handler ôm 3 dependency: handler chỉ cần "đọc được 4
// loại báo cáo"; trả về một store duy nhất giữ test được một fake duy nhất thay vì 4.
// Ba phần trong đó là **tái dùng**, không copy logic — nếu copy là tạo hai đường đọc
// cho cùng một bảng.
//
// Lưu ý: `orderRepo` (RAM) là phần `entity.Order` của `PgOrderRepository`; truyền vào
// đây phải là **đúng instance** mà `main.go` đang dùng, không phải tạo mới.
// ---------------------------------------------------------------------------

type PgInvestorReportStore struct {
	cash *PgTradingReadRepository
	// Nhận INTERFACE, không nhận kiểu cụ thể: `main.go` đã có sẵn `orderBrokerRepo`
	// và `custRepo` dạng `port.*` (đổi giữa RAM/PG theo chế độ chạy). Ép kiểu cụ thể ở
	// đây sẽ bắt phải tạo thêm một instance PG — tức là **hai** adapter cho cùng bảng.
	orders    port.OrderRepository
	customers port.CustomerRepository
	// 07-19: vị thế đọc từ bảng `positions` (projection của `order_matches`). Nhận
	// interface để test handler dùng được fake, đúng như ba thành phần trên.
	positions port.PositionReadPort
}

func NewPgInvestorReportStore(
	cash *PgTradingReadRepository,
	orders port.OrderRepository,
	customers port.CustomerRepository,
	positions port.PositionReadPort,
) *PgInvestorReportStore {
	return &PgInvestorReportStore{cash: cash, orders: orders, customers: customers, positions: positions}
}

func (s *PgInvestorReportStore) ListPositions(ctx context.Context, subAccountNo string) ([]*entity.OpenPosition, error) {
	return s.positions.ListPositions(ctx, subAccountNo)
}

func (s *PgInvestorReportStore) ListCashStatements(ctx context.Context, subAccountNo string, limit, offset int) ([]*entity.CashTransaction, int, error) {
	return s.cash.ListCashStatements(ctx, subAccountNo, limit, offset)
}

func (s *PgInvestorReportStore) ListOrders(ctx context.Context, filter port.OrderFilter) ([]*entity.BrokerOrder, int, error) {
	return s.orders.ListOrders(ctx, filter)
}

func (s *PgInvestorReportStore) ListMatches(ctx context.Context, subAccountNo string, limit int) ([]*entity.OrderMatch, error) {
	return s.orders.ListMatches(ctx, subAccountNo, limit)
}

func (s *PgInvestorReportStore) GetBankAccountsByCustomerID(ctx context.Context, customerID string) ([]*entity.CustomerBankAccount, error) {
	return s.customers.GetBankAccountsByCustomerID(ctx, customerID)
}
