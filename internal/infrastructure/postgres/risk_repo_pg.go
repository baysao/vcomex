package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// PgRiskRepository: đủ 13 method của `port.RiskRepository` trên 4 bảng
// (09-26 Task 1). *13, không phải 12 như PLAN ghi* — đếm từ port thật.
//
// BẢNG THẬT (đã đối chiếu `information_schema`, không đoán):
//
//	`account_risk_status` (11 cột) · `margin_violations` (9)
//	`pending_orders_for_cancel` (7) · `positions_for_force_close` (8)
//
// PLAN (Fact 5) gọi 2 bảng cuối là `pending_order_cancels` /
// `position_force_closures` — **tên đó không tồn tại** trong migration `000009`.
//
// LỆCH DUY NHẤT: `AccountRiskStatus.CustomerName` và `MarginViolation.CustomerName`
// không có cột. Thay vì thêm migration (ngoài phạm vi plan) hoặc bỏ trống,
// adapter JOIN để lấy tên thật:
//   - `account_risk_status` → `customers.full_name` qua `customer_id` (1 hop)
//   - `margin_violations`  → qua `sub_accounts` → `trading_accounts` → `customers`
//     (3 hop, vì bảng này chỉ có `sub_account_id`)
//
// Cả hai dùng LEFT JOIN: dòng không khớp vẫn trả về, tên rỗng — không mất dữ liệu.
//
// CHECK CONSTRAINT (bẫy đã dính ở 09-24-FIX, lần này kiểm TRƯỚC khi code):
// RAM **không** có CHECK nên test parity luôn xanh; PG thì từ chối. Đã đối chiếu
// hằng entity với CHECK và chúng khớp tuyệt đối:
//
//	account_risk_status.status ∈ SAFE|WARNING|CALL_MARGIN|FORCE_CLOSE
//	margin_violations.violation_type ∈ MXV_|TVKD_ × CALL_MARGIN|FORCE_CLOSE
//	margin_violations.status ∈ PENDING|ACTION_TAKEN|RESOLVED
//	pending_orders_for_cancel.status ∈ PENDING|CANCELLED|FAILED
//	positions_for_force_close.status ∈ PENDING|CLOSED|FAILED
//
// ⇒ `Update*Status` **không** tự kiểm trạng thái như PLAN yêu cầu: RAM oracle
// cũng không kiểm, thêm vào sẽ phá parity, và PG đã chặn bằng CHECK. Test
// `TestPgRiskRepository_CheckConstraintsMatchDomainContract` khoá lại điều này.
//
// Bất biến (09-25 Fact 7): **delegate thẳng, KHÔNG fallback RAM.**
type PgRiskRepository struct {
	pool *pgxpool.Pool
}

// NewPgRiskRepository khởi tạo adapter Postgres cho RiskRepository.
func NewPgRiskRepository(pool *pgxpool.Pool) *PgRiskRepository {
	return &PgRiskRepository{pool: pool}
}

// Compile-time check: adapter thỏa đủ 13 method.
var _ port.RiskRepository = (*PgRiskRepository)(nil)

// Sentinel: **cùng chữ** với `inmemory.ErrRiskStatusNotFound` /
// `ErrViolationNotFound` để tầng trên so khớp được (mỗi package tự có sentinel
// riêng — xem `system_admin_repo_pg.go`).
var (
	errRiskStatusNotFound  = errors.New("account risk status not found")
	errViolationNotFound   = errors.New("margin violation not found")
	errOrderCancelNotFound = errors.New("pending order cancel not found")
	errForceCloseNotFound  = errors.New("position force close item not found")
)

// ── 1. Account risk status (3 method) ─────────────────────────────────────────

// `a` = account_risk_status. LEFT JOIN customers để lấy `full_name` cho
// `CustomerName` (bảng không có cột này).
const arsSelect = `
SELECT a.id, a.sub_account_id, a.customer_id, c.full_name,
       a.tvkd_balance, a.mxv_balance, a.total_equity,
       a.required_margin, a.maintenance_margin, a.af_ratio, a.status, a.updated_at
FROM account_risk_status a
LEFT JOIN customers c ON c.customer_id = a.customer_id`

func scanAccountRisk(row pgx.Row) (*entity.AccountRiskStatus, error) {
	s := &entity.AccountRiskStatus{}
	// `c.full_name` từ LEFT JOIN ⇒ NULL khi không khớp khách hàng. Quét vào
	// `*string` rồi rút về zero value — quét thẳng vào `string` làm **mọi dòng
	// không đọc được** (bẫy đã dính ở 09-25 §3.5).
	var customerName *string
	err := row.Scan(&s.ID, &s.SubAccountID, &s.CustomerID, &customerName,
		&s.TVKDBalance, &s.MXVBalance, &s.TotalEquity,
		&s.RequiredMargin, &s.MaintenanceMargin, &s.AFRatio, &s.Status, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if customerName != nil {
		s.CustomerName = *customerName
	}
	return s, nil
}

// SaveAccountRiskStatus upsert theo `sub_account_id` — RAM khoá theo
// `SubAccountID` (không phải `ID`), nên phải `ON CONFLICT (sub_account_id)`.
// `id=EXCLUDED.id` vì RAM ghi đè **cả struct** (`map[k] = stat`) ⇒ `ID` đổi theo;
// `ON CONFLICT` mặc định bỏ qua khoá chính. Đã kiểm: không bảng nào
// `REFERENCES account_risk_status(id)` nên đổi PK ở đây là an toàn.
func (r *PgRiskRepository) SaveAccountRiskStatus(ctx context.Context, st *entity.AccountRiskStatus) error {
	const q = `
INSERT INTO account_risk_status
	(id, sub_account_id, customer_id, tvkd_balance, mxv_balance, total_equity,
	 required_margin, maintenance_margin, af_ratio, status, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,COALESCE($11,now()))
ON CONFLICT (sub_account_id) DO UPDATE SET
	id=EXCLUDED.id,
	customer_id=EXCLUDED.customer_id, tvkd_balance=EXCLUDED.tvkd_balance,
	mxv_balance=EXCLUDED.mxv_balance, total_equity=EXCLUDED.total_equity,
	required_margin=EXCLUDED.required_margin,
	maintenance_margin=EXCLUDED.maintenance_margin, af_ratio=EXCLUDED.af_ratio,
	status=EXCLUDED.status, updated_at=now()`
	_, err := r.pool.Exec(ctx, q,
		st.ID, st.SubAccountID, st.CustomerID, st.TVKDBalance, st.MXVBalance,
		st.TotalEquity, st.RequiredMargin, st.MaintenanceMargin, st.AFRatio,
		st.Status, nullTime(st.UpdatedAt))
	return err
}

func (r *PgRiskRepository) GetAccountRiskStatus(ctx context.Context, subAccountID string) (*entity.AccountRiskStatus, error) {
	s, err := scanAccountRisk(r.pool.QueryRow(ctx, arsSelect+` WHERE a.sub_account_id = $1`, subAccountID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errRiskStatusNotFound
	}
	return s, err
}

// ListAccountRiskStatus lọc theo mức rủi ro; chuỗi rỗng = không lọc (khớp RAM).
func (r *PgRiskRepository) ListAccountRiskStatus(ctx context.Context, riskLevel string) ([]*entity.AccountRiskStatus, error) {
	rows, err := r.pool.Query(ctx,
		arsSelect+` WHERE ($1 = '' OR a.status = $1) ORDER BY a.sub_account_id`, riskLevel)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*entity.AccountRiskStatus, 0)
	for rows.Next() {
		s, err := scanAccountRisk(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// ── 2. Margin violations (4 method) ───────────────────────────────────────────

// `v` = margin_violations. Không có `customer_id` ⇒ dựng tên qua chuỗi FK
// sub_accounts → trading_accounts → customers, LEFT JOIN để không mất dòng.
const violationSelect = `
SELECT v.id, v.sub_account_id, c.full_name, v.violation_type,
       v.af_ratio_at_violation, v.status, v.action_taken, v.action_by,
       v.action_at, v.detected_at
FROM margin_violations v
LEFT JOIN sub_accounts s      ON s.sub_account_no = v.sub_account_id
LEFT JOIN trading_accounts t  ON t.account_number  = s.account_number
LEFT JOIN customers c         ON c.customer_id     = t.customer_id`

func scanViolation(row pgx.Row) (*entity.MarginViolation, error) {
	v := &entity.MarginViolation{}
	// `c.full_name` NULLable vì LEFT JOIN — xem `scanAccountRisk`.
	var customerName *string
	err := row.Scan(&v.ID, &v.SubAccountID, &customerName, &v.ViolationType,
		&v.AFRatioAtViolation, &v.Status, &v.ActionTaken, &v.ActionBy,
		&v.ActionAt, &v.DetectedAt)
	if err != nil {
		return nil, err
	}
	if customerName != nil {
		v.CustomerName = *customerName
	}
	return v, nil
}

// CreateMarginViolation là **upsert mù** theo `id` — RAM ghi đè map không lỗi
// (khác `account_risk_status` là upsert theo khoá tự nhiên).
func (r *PgRiskRepository) CreateMarginViolation(ctx context.Context, v *entity.MarginViolation) error {
	const q = `
INSERT INTO margin_violations
	(id, sub_account_id, violation_type, af_ratio_at_violation, status,
	 action_taken, action_by, action_at, detected_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,COALESCE($9,now()))
ON CONFLICT (id) DO UPDATE SET
	sub_account_id=EXCLUDED.sub_account_id, violation_type=EXCLUDED.violation_type,
	af_ratio_at_violation=EXCLUDED.af_ratio_at_violation, status=EXCLUDED.status,
	action_taken=EXCLUDED.action_taken, action_by=EXCLUDED.action_by,
	action_at=EXCLUDED.action_at, detected_at=EXCLUDED.detected_at`
	// `status` có DEFAULT 'PENDING' trong DDL, nhưng Go `""` **không phải** NULL ⇒
	// COALESCE không bắt được và CHECK sẽ từ chối. Quy đổi `""` → NULL.
	_, err := r.pool.Exec(ctx, q, v.ID, v.SubAccountID, v.ViolationType,
		v.AFRatioAtViolation, nullStringOrEmpty(string(v.Status)), v.ActionTaken, v.ActionBy,
		v.ActionAt, nullTime(v.DetectedAt))
	return err
}

func (r *PgRiskRepository) GetMarginViolation(ctx context.Context, id string) (*entity.MarginViolation, error) {
	v, err := scanViolation(r.pool.QueryRow(ctx, violationSelect+` WHERE v.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errViolationNotFound
	}
	return v, err
}

// ListMarginViolations lọc theo loại VI phạm và trạng thái; hai chuỗi rỗng =
// không lọc (khớp RAM).
func (r *PgRiskRepository) ListMarginViolations(ctx context.Context, vType entity.ViolationType, status string) ([]*entity.MarginViolation, error) {
	rows, err := r.pool.Query(ctx,
		violationSelect+`
 WHERE ($1 = '' OR v.violation_type = $1)
   AND ($2 = '' OR v.status = $2)
 ORDER BY v.detected_at DESC`, string(vType), status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*entity.MarginViolation, 0)
	for rows.Next() {
		v, err := scanViolation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// UpdateMarginViolation thay toàn bộ dòng; không có dòng ⇒ not-found như RAM.
func (r *PgRiskRepository) UpdateMarginViolation(ctx context.Context, v *entity.MarginViolation) error {
	const q = `
UPDATE margin_violations SET
	sub_account_id=$2, violation_type=$3, af_ratio_at_violation=$4, status=$5,
	action_taken=$6, action_by=$7, action_at=$8
WHERE id=$1`
	tag, err := r.pool.Exec(ctx, q, v.ID, v.SubAccountID, v.ViolationType,
		v.AFRatioAtViolation, v.Status, v.ActionTaken, v.ActionBy, v.ActionAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errViolationNotFound
	}
	return nil
}

// ── 3. Pending orders for cancel (3 method) ───────────────────────────────────

const cancelColumns = `id, violation_id, order_id, contract_code, side, remaining_qty, status`

func scanOrderCancel(row pgx.Row) (*entity.PendingOrderCancel, error) {
	o := &entity.PendingOrderCancel{}
	err := row.Scan(&o.ID, &o.ViolationID, &o.OrderID, &o.ContractCode, &o.Side,
		&o.RemainingQty, &o.Status)
	if err != nil {
		return nil, err
	}
	return o, nil
}

func (r *PgRiskRepository) AddPendingOrderCancel(ctx context.Context, item *entity.PendingOrderCancel) error {
	const q = `
INSERT INTO pending_orders_for_cancel (` + cancelColumns + `)
VALUES ($1,$2,$3,$4,$5,$6,COALESCE($7,'PENDING'))
ON CONFLICT (id) DO UPDATE SET
	violation_id=EXCLUDED.violation_id, order_id=EXCLUDED.order_id,
	contract_code=EXCLUDED.contract_code, side=EXCLUDED.side,
	remaining_qty=EXCLUDED.remaining_qty, status=EXCLUDED.status`
	_, err := r.pool.Exec(ctx, q, item.ID, item.ViolationID, item.OrderID,
		item.ContractCode, item.Side, item.RemainingQty, nullStringOrEmpty(item.Status))
	return err
}

func (r *PgRiskRepository) ListPendingOrdersForViolation(ctx context.Context, violationID string) ([]*entity.PendingOrderCancel, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+cancelColumns+` FROM pending_orders_for_cancel
		 WHERE violation_id = $1 ORDER BY id`, violationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*entity.PendingOrderCancel, 0)
	for rows.Next() {
		o, err := scanOrderCancel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// UpdatePendingOrderCancelStatus ghi đè trạng thái như RAM (RAM **không** kiểm
// quy luật trạng thái); CHECK của PG là nơi chặn giá trị sai.
func (r *PgRiskRepository) UpdatePendingOrderCancelStatus(ctx context.Context, id, status string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE pending_orders_for_cancel SET status = $2 WHERE id = $1`, id, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errOrderCancelNotFound
	}
	return nil
}

// ── 4. Positions for force close (3 method) ───────────────────────────────────

const forceColumns = `id, violation_id, sub_account_id, contract_code,
	long_qty, short_qty, avg_cost, status`

func scanForceClose(row pgx.Row) (*entity.PositionForceClose, error) {
	p := &entity.PositionForceClose{}
	err := row.Scan(&p.ID, &p.ViolationID, &p.SubAccountID, &p.ContractCode,
		&p.LongQty, &p.ShortQty, &p.AvgCost, &p.Status)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// AddPositionForceClose — chú ý `COALESCE($5,0.0000)` chứ **không** phải `0`:
// Postgres suy luận kiểu của cả biểu thức `COALESCE` từ mặc định, nên `0` khiến
// toàn bộ cột thành `integer` và `'1180.5000'` không ép kiểu được
// (`invalid input syntax for type integer`). Mặc định phải là số thập phân.
// ponytail: bẫy này đã dính 3 lần trong phase này — mặc định số luôn viết kèm
// chữ số thập phân.
func (r *PgRiskRepository) AddPositionForceClose(ctx context.Context, item *entity.PositionForceClose) error {
	const q = `
INSERT INTO positions_for_force_close (` + forceColumns + `)
VALUES ($1,$2,$3,$4,COALESCE($5,0.0000),COALESCE($6,0.0000),COALESCE($7,0.0000),COALESCE($8,'PENDING'))
ON CONFLICT (id) DO UPDATE SET
	violation_id=EXCLUDED.violation_id, sub_account_id=EXCLUDED.sub_account_id,
	contract_code=EXCLUDED.contract_code, long_qty=EXCLUDED.long_qty,
	short_qty=EXCLUDED.short_qty, avg_cost=EXCLUDED.avg_cost,
	status=EXCLUDED.status`
	_, err := r.pool.Exec(ctx, q, item.ID, item.ViolationID, item.SubAccountID,
		item.ContractCode, item.LongQty, item.ShortQty, item.AvgCost,
		nullStringOrEmpty(item.Status))
	return err
}

func (r *PgRiskRepository) ListPositionsForViolation(ctx context.Context, violationID string) ([]*entity.PositionForceClose, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+forceColumns+` FROM positions_for_force_close
		 WHERE violation_id = $1 ORDER BY id`, violationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*entity.PositionForceClose, 0)
	for rows.Next() {
		p, err := scanForceClose(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *PgRiskRepository) UpdatePositionForceCloseStatus(ctx context.Context, id, status string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE positions_for_force_close SET status = $2 WHERE id = $1`, id, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errForceCloseNotFound
	}
	return nil
}

// nullStringOrEmpty giữ hành vi RAM: chuỗi rỗng ⇒ NULL cho cột nullable.
func nullStringOrEmpty(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}
