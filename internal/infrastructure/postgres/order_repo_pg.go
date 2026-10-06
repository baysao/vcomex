package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// PgOrderRepository: 8 method broker cua port.OrderRepository tren PG
// (09-24, checkpoint option-a). 4 method duong nong FIX (Save/FindByID/
// FindByClientOrderID/ListPendingBySubAccount) van giu RAM o tang wiring:
// ham duoi uy thac sang repo RAM dung chung de MỘT instance vua phuc vu
// route Backoffice vua khong lam mat duong nong (AC-4).
// Ngu nghia bam oracle RAM (inmemory_order_repo.go).
// Tien NUMERIC(18,4) qua decimal, khong float.
type PgOrderRepository struct {
	pool *pgxpool.Pool
	hot  *inmemory.InMemoryOrderRepository
}

// NewPgOrderRepository khoi tao adapter Postgres cho ho broker_orders.
// hot la repo RAM dung chung cho 4 method duong nong (khong co bang orders).
func NewPgOrderRepository(pool *pgxpool.Pool, hot *inmemory.InMemoryOrderRepository) *PgOrderRepository {
	if hot == nil {
		hot = inmemory.NewInMemoryOrderRepository()
	}
	return &PgOrderRepository{pool: pool, hot: hot}
}

const brokerOrderColumns = `order_id, sub_account_no, customer_id,
	side, order_type, contract_code, quantity,
	price, stop_price, time_in_force, expire_date, status,
	maker_id, checker_id, approved_at, rejected_at,
	COALESCE(reject_reason, ''), COALESCE(order_engine_id, ''),
	version_id, created_at, updated_at`

func scanBrokerOrder(row pgx.Row) (*entity.BrokerOrder, error) {
	o := &entity.BrokerOrder{}
	// `expire_date` quét vào `**time.Time` (con trỏ cấp hai) chứ không phải
	// `*time.Time`: pgx điền nil khi cột NULL. Quét thẳng vào `*time.Time` sẽ
	// vỡ với lệnh không phải GTD — đúng bẫy NULL lặp lần thứ 5 trong repo này
	// (09-25, 09-26, 09-27 và 2 lần trong chính 07-14).
	var expireDate *time.Time
	err := row.Scan(
		&o.OrderID, &o.SubAccountNo, &o.CustomerID, &o.Side,
		&o.OrderType, &o.ContractCode, &o.Quantity,
		&o.Price, &o.StopPrice, &o.TimeInForce, &expireDate, &o.Status,
		&o.MakerID, &o.CheckerID, &o.ApprovedAt, &o.RejectedAt,
		&o.RejectReason, &o.OrderEngineID, &o.VersionID,
		&o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if expireDate != nil {
		t := expireDate.UTC()
		o.ExpireDate = &t
	}
	return o, nil
}

// CreateOrder ghi lenh broker moi. OrderID rong thi sinh nhu RAM
// (ORD-<nanotime>); VersionID luon 1 nhu RAM.
func (r *PgOrderRepository) CreateOrder(ctx context.Context, order *entity.BrokerOrder) error {
	if strings.TrimSpace(order.OrderID) == "" {
		order.OrderID = fmt.Sprintf("ORD-%d", time.Now().UnixNano())
	}
	order.VersionID = 1
	now := time.Now()
	const query = `INSERT INTO broker_orders
		(order_id, sub_account_no, customer_id, side, order_type, contract_code,
		 quantity, price, stop_price, time_in_force, expire_date, status,
		 maker_id, checker_id, order_engine_id, version_id, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,1,$16,$16)`
	// 07-15: `expire_date` PHẢI được ghi. Bỏ nó khỏi INSERT (như trước đây) thì
	// lệnh GTD lưu xuống không có ngày hết hạn — lệnh sống vô hạn, và đọc lại
	// cũng không biết nó là GTD cho tới khi domain Validate bắt. Con trỏ nil cho
	// lệnh không phải GTD ⇒ ghi NULL, đúng với cột nullable.
	_, err := r.pool.Exec(ctx, query,
		order.OrderID, order.SubAccountNo, order.CustomerID,
		string(order.Side), string(order.OrderType), order.ContractCode,
		order.Quantity, order.Price, order.StopPrice,
		string(order.TimeInForce), order.ExpireDate, string(order.Status),
		order.MakerID, order.CheckerID,
		nullIfEmpty(order.OrderEngineID), now,
	)
	if err != nil {
		return err
	}
	order.CreatedAt = now
	order.UpdatedAt = now
	return nil
}

// --- 4 method duong nong FIX: khong co bang `orders` nen uy thac sang repo
// RAM dung chung (AC-4: khong mot dong hanh vi doi). ---

// Save luu lenh core FIX (RAM).
func (r *PgOrderRepository) Save(ctx context.Context, order *entity.Order) error {
	return r.hot.Save(ctx, order)
}

// FindByID doc lenh core FIX theo ID (RAM).
func (r *PgOrderRepository) FindByID(ctx context.Context, orderID int64) (*entity.Order, error) {
	return r.hot.FindByID(ctx, orderID)
}

// FindByClientOrderID doc lenh core FIX theo client order ID (RAM).
func (r *PgOrderRepository) FindByClientOrderID(ctx context.Context, clientOrderID string) (*entity.Order, error) {
	return r.hot.FindByClientOrderID(ctx, clientOrderID)
}

// ListPendingBySubAccount liet ke lenh core FIX cho xu ly (RAM).
func (r *PgOrderRepository) ListPendingBySubAccount(ctx context.Context, subAccountNo string) ([]*entity.Order, error) {
	return r.hot.ListPendingBySubAccount(ctx, subAccountNo)
}

// GetOrder doc mot lenh broker theo ID.
func (r *PgOrderRepository) GetOrder(ctx context.Context, orderID string) (*entity.BrokerOrder, error) {
	o, err := scanBrokerOrder(r.pool.QueryRow(ctx,
		`SELECT `+brokerOrderColumns+` FROM broker_orders WHERE order_id = $1`, orderID))
	if isNotFound(err) {
		return nil, entity.ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}
	return o, nil
}

// ListOrders loc SubAccountNo/ContractCode/Status/Side, phan trang, tra ca
// tong khop bo loc. Thu tu created_at DESC, order_id (RAM duyet map nen
// ngau nhien; test sap xep truoc khi so).
func (r *PgOrderRepository) ListOrders(ctx context.Context, filter port.OrderFilter) ([]*entity.BrokerOrder, int, error) {
	var conds []string
	var args []any
	if filter.SubAccountNo != "" {
		args = append(args, filter.SubAccountNo)
		conds = append(conds, fmt.Sprintf("sub_account_no = $%d", len(args)))
	}
	if filter.ContractCode != "" {
		args = append(args, filter.ContractCode)
		conds = append(conds, fmt.Sprintf("contract_code = $%d", len(args)))
	}
	if filter.Status != "" {
		args = append(args, string(filter.Status))
		conds = append(conds, fmt.Sprintf("status = $%d", len(args)))
	}
	if filter.Side != "" {
		args = append(args, string(filter.Side))
		conds = append(conds, fmt.Sprintf("side = $%d", len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM broker_orders`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	results := []*entity.BrokerOrder{}
	if total == 0 {
		return results, 0, nil
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = total
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}
	args = append(args, limit, offset)
	query := `SELECT ` + brokerOrderColumns + ` FROM broker_orders` + where +
		fmt.Sprintf(` ORDER BY created_at DESC, order_id DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		o, err := scanBrokerOrder(rows)
		if err != nil {
			return nil, 0, err
		}
		results = append(results, o)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

// UpdateOrderStatus doi trang thai, ghi checker/approved_at/rejected_at dung
// nhanh nhu RAM. Optimistic lock tren version_id hien tai: 0 dong ⇒ xung dot.
func (r *PgOrderRepository) UpdateOrderStatus(ctx context.Context, orderID string, status entity.OrderStatus, checkerID string, reason string) error {
	current, err := r.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}
	now := time.Now()
	// Cast ro $2 cho moi su dung: `col = $2` deduce varchar nhung
	// `$2 = 'APPROVED'` (literal unknown) deduce khac ⇒ SQLSTATE 42P08.
	tag, err := r.pool.Exec(ctx, `UPDATE broker_orders SET
			status = $2::varchar,
			checker_id = CASE WHEN $3::varchar IS NULL OR $3::varchar = '' THEN checker_id ELSE $3::varchar END,
			approved_at = CASE WHEN $2::varchar = 'APPROVED' THEN $4::timestamptz ELSE approved_at END,
			rejected_at = CASE WHEN $2::varchar = 'REJECTED' THEN $4::timestamptz ELSE rejected_at END,
			reject_reason = CASE WHEN $2::varchar = 'REJECTED' THEN $5::varchar ELSE reject_reason END,
			version_id = version_id + 1,
			updated_at = $4::timestamptz
		WHERE order_id = $1 AND version_id = $6::bigint`,
		orderID, string(status), nullIfEmpty(checkerID), now, nullIfEmpty(reason), current.VersionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("order %s version conflict: expected version %d", orderID, current.VersionID)
	}
	return nil
}

const orderModificationColumns = `id, order_id, action,
	original_quantity, new_quantity,
	original_price, new_price, original_stop_price, new_stop_price,
	status, maker_id, checker_id, created_at`

func scanOrderModification(row pgx.Row) (*entity.OrderModification, error) {
	m := &entity.OrderModification{}
	err := row.Scan(
		&m.ID, &m.OrderID, &m.Action,
		&m.OriginalQuantity, &m.NewQuantity,
		&m.OriginalPrice, &m.NewPrice,
		&m.OriginalStopPrice, &m.NewStopPrice,
		&m.Status, &m.MakerID, &m.CheckerID, &m.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return m, nil
}

// CreateModification ghi yeu cau huy/sua, ID tu BIGSERIAL write-back nhu RAM.
func (r *PgOrderRepository) CreateModification(ctx context.Context, mod *entity.OrderModification) error {
	const query = `INSERT INTO order_modifications
		(order_id, action, original_quantity, new_quantity,
		 original_price, new_price, original_stop_price, new_stop_price,
		 status, maker_id, checker_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, query,
		mod.OrderID, mod.Action,
		mod.OriginalQuantity, mod.NewQuantity,
		mod.OriginalPrice, mod.NewPrice,
		mod.OriginalStopPrice, mod.NewStopPrice,
		mod.Status, mod.MakerID, mod.CheckerID,
	).Scan(&mod.ID, &mod.CreatedAt)
}

// CreatePositionClosure ghi yeu cau tat toan/dao chieu, ID tu BIGSERIAL.
func (r *PgOrderRepository) CreatePositionClosure(ctx context.Context, closure *entity.PositionClosure) error {
	const query = `INSERT INTO position_closures
		(sub_account_no, contract_code, long_qty, short_qty,
		 close_long_qty, close_short_qty, action_type, status, maker_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, query,
		closure.SubAccountNo, closure.ContractCode,
		closure.LongQty, closure.ShortQty,
		closure.CloseLongQty, closure.CloseShortQty,
		closure.ActionType, closure.Status, closure.MakerID,
	).Scan(&closure.ID, &closure.CreatedAt)
}

const orderMatchColumns = `match_id, order_id, sub_account_no, contract_code,
	side, quantity, price, fee, matched_at`

func scanOrderMatch(row pgx.Row) (*entity.OrderMatch, error) {
	m := &entity.OrderMatch{}
	err := row.Scan(
		&m.MatchID, &m.OrderID, &m.SubAccountNo, &m.ContractCode,
		&m.Side, &m.Quantity, &m.Price, &m.Fee, &m.MatchedAt,
	)
	if err != nil {
		return nil, err
	}
	return m, nil
}

// RecordMatch ghi dong khop (upsert theo match_id nhu RAM ghi de theo key).
func (r *PgOrderRepository) RecordMatch(ctx context.Context, match *entity.OrderMatch) error {
	const query = `INSERT INTO order_matches
		(match_id, order_id, sub_account_no, contract_code, side, quantity, price, fee)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (match_id) DO UPDATE SET
			order_id = EXCLUDED.order_id,
			sub_account_no = EXCLUDED.sub_account_no,
			contract_code = EXCLUDED.contract_code,
			side = EXCLUDED.side,
			quantity = EXCLUDED.quantity,
			price = EXCLUDED.price,
			fee = EXCLUDED.fee`
	_, err := r.pool.Exec(ctx, query,
		match.MatchID, match.OrderID, match.SubAccountNo,
		match.ContractCode, string(match.Side),
		match.Quantity, match.Price, match.Fee,
	)
	return err
}

// ListMatches liet ke khop theo tieu khoan, gioi han so dong.
func (r *PgOrderRepository) ListMatches(ctx context.Context, subAccountNo string, limit int) ([]*entity.OrderMatch, error) {
	query := `SELECT ` + orderMatchColumns + ` FROM order_matches`
	var args []any
	if subAccountNo != "" {
		args = append(args, subAccountNo)
		query += ` WHERE sub_account_no = $1`
	}
	query += ` ORDER BY matched_at DESC, match_id DESC`
	if limit > 0 {
		args = append(args, limit)
		query += fmt.Sprintf(` LIMIT $%d`, len(args))
	}
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]*entity.OrderMatch, 0)
	for rows.Next() {
		m, err := scanOrderMatch(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}
