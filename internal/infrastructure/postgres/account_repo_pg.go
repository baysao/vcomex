package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

var _ port.SubAccountRepository = (*PgSubAccountRepository)(nil)

// PgSubAccountRepository thực thi port.SubAccountRepository trên PostgreSQL.
//
// Ngữ nghĩa bám theo oracle RAM
// (internal/adapter/repository/inmemory/inmemory_account_repo.go):
// copy-then-assign, FindBySubAccountNo trả lỗi "sub-account %s not found",
// UpdateBalanceWithVersion trả entity.ErrOptimisticLockConflict khi lệch
// version. Upsert qua ON CONFLICT để seed chạy lại không nhân bản.
//
// LƯU Ý ánh xạ: bảng sub_accounts KHÔNG có customer_id/account_type/
// account_sub_type (entity có các field này nhưng schema 000001 không có cột)
// nên Save/Find bỏ qua chúng — luồng tiền chỉ cần balances + version.
type PgSubAccountRepository struct {
	pool *pgxpool.Pool
}

// NewPgSubAccountRepository khởi tạo adapter Postgres cho miền SubAccount.
func NewPgSubAccountRepository(pool *pgxpool.Pool) *PgSubAccountRepository {
	return &PgSubAccountRepository{pool: pool}
}

// 09-57: 11 cột nullable bổ sung (mxv_* / name / groups / ratios / closed_at)
// quét thẳng vào field pointer của entity — NULL ⇒ nil, không panic.
const subAccountColumns = `sub_account_no, account_number,
	sub_account_type,
	COALESCE(account_type_id, ''),
	COALESCE(fee_scheme_id, ''),
	cash_balance_tvkd, cash_balance_mxv,
	pending_deposit_mxv, pending_withdraw_mxv, pending_withdraw_bank,
	version_id, status, created_at, updated_at,
	mxv_account_type_id, mxv_safe_ratio, mxv_liquidation_ratio, mxv_warning_ratio,
	sub_account_name, margin_group, limit_group,
	safe_ratio, warning_ratio, liquidation_ratio, closed_at`

func scanSubAccount(row pgx.Row) (*entity.SubAccount, error) {
	s := &entity.SubAccount{}
	var feeSchemeID *string
	err := row.Scan(
		&s.SubAccountNo,
		&s.AccountNumber,
		&s.SubAccountType,
		&s.AccountTypeID,
		&feeSchemeID,
		&s.CashBalanceTVKD,
		&s.CashBalanceMXV,
		&s.PendingDepositMXV,
		&s.PendingWithdrawMXV,
		&s.PendingWithdrawBank,
		&s.VersionID,
		&s.Status,
		&s.CreatedAt,
		&s.UpdatedAt,
		&s.MXVAccountTypeID,
		&s.MXVSafeRatio,
		&s.MXVLiquidationRatio,
		&s.MXVWarningRatio,
		&s.SubAccountName,
		&s.MarginGroup,
		&s.LimitGroup,
		&s.SafeRatio,
		&s.WarningRatio,
		&s.LiquidationRatio,
		&s.ClosedAt,
	)
	if err != nil {
		return nil, err
	}
	if feeSchemeID != nil {
		s.FeeSchemeID = feeSchemeID
	}
	return s, nil
}

// FindBySubAccountNo đọc một tiểu khoản theo số hiệu.
func (r *PgSubAccountRepository) FindBySubAccountNo(ctx context.Context, subAccountNo string) (*entity.SubAccount, error) {
	s, err := scanSubAccount(r.pool.QueryRow(ctx,
		`SELECT `+subAccountColumns+` FROM sub_accounts WHERE sub_account_no = $1`, subAccountNo))
	if isNotFound(err) {
		return nil, fmt.Errorf("sub-account %s not found", subAccountNo)
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

// Save upsert một tiểu khoản (seed chạy lại không nhân bản).
func (r *PgSubAccountRepository) Save(ctx context.Context, subAccount *entity.SubAccount) error {
	const query = `INSERT INTO sub_accounts
		(sub_account_no, account_number, sub_account_type, account_type_id,
		 fee_scheme_id, cash_balance_tvkd, cash_balance_mxv,
		 pending_deposit_mxv, pending_withdraw_mxv, pending_withdraw_bank,
		 version_id, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (sub_account_no) DO UPDATE SET
			account_number = EXCLUDED.account_number,
			sub_account_type = EXCLUDED.sub_account_type,
			account_type_id = EXCLUDED.account_type_id,
			fee_scheme_id = EXCLUDED.fee_scheme_id,
			cash_balance_tvkd = EXCLUDED.cash_balance_tvkd,
			cash_balance_mxv = EXCLUDED.cash_balance_mxv,
			pending_deposit_mxv = EXCLUDED.pending_deposit_mxv,
			pending_withdraw_mxv = EXCLUDED.pending_withdraw_mxv,
			pending_withdraw_bank = EXCLUDED.pending_withdraw_bank,
			version_id = EXCLUDED.version_id,
			status = EXCLUDED.status,
			updated_at = clock_timestamp()`
	_, err := r.pool.Exec(ctx, query,
		subAccount.SubAccountNo,
		subAccount.AccountNumber,
		string(subAccount.SubAccountType),
		nullIfEmpty(subAccount.AccountTypeID),
		nullableStr(subAccount.FeeSchemeID),
		subAccount.CashBalanceTVKD,
		subAccount.CashBalanceMXV,
		subAccount.PendingDepositMXV,
		subAccount.PendingWithdrawMXV,
		subAccount.PendingWithdrawBank,
		subAccount.VersionID,
		subAccount.Status,
	)
	return err
}

// ListByCustomerID: 09-54 — GetCustomerDetail trả sub_accounts[] theo customer_id.
func (r *PgSubAccountRepository) ListByCustomerID(ctx context.Context, customerID string) ([]*entity.SubAccount, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+subAccountColumns+`, COALESCE(customer_id,''), COALESCE(account_type,''), COALESCE(account_sub_type,'')
		 FROM sub_accounts WHERE customer_id = $1 ORDER BY sub_account_no`, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]*entity.SubAccount, 0)
	for rows.Next() {
		s := &entity.SubAccount{}
		var feeSchemeID *string
		if err := rows.Scan(
			&s.SubAccountNo, &s.AccountNumber, &s.SubAccountType,
			&s.AccountTypeID, &feeSchemeID,
			&s.CashBalanceTVKD, &s.CashBalanceMXV,
			&s.PendingDepositMXV, &s.PendingWithdrawMXV, &s.PendingWithdrawBank,
			&s.VersionID, &s.Status, &s.CreatedAt, &s.UpdatedAt,
			&s.MXVAccountTypeID, &s.MXVSafeRatio, &s.MXVLiquidationRatio, &s.MXVWarningRatio,
			&s.SubAccountName, &s.MarginGroup, &s.LimitGroup,
			&s.SafeRatio, &s.WarningRatio, &s.LiquidationRatio, &s.ClosedAt,
			&s.CustomerID, &s.AccountType, &s.AccountSubType,
		); err != nil {
			return nil, err
		}
		if feeSchemeID != nil {
			s.FeeSchemeID = feeSchemeID
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

// UpdateBalanceWithVersion ghi số dư với khóa lạc quan, đúng ngữ nghĩa RAM:
// ghi toàn bộ struct caller truyền vào (kể cả VersionID đã tự tăng ở tầng
// entity như DepositTVKD), WHERE version_id = expectedVersion.
//
// WHERE version_id = expected nên RowsAffected()==0 có hai nghĩa: không tồn
// tại (trả not-found kiểu RAM) hoặc lệch version (trả
// entity.ErrOptimisticLockConflict như RAM). Phân biệt bằng một SELECT sau.
func (r *PgSubAccountRepository) UpdateBalanceWithVersion(ctx context.Context, subAccount *entity.SubAccount, expectedVersion int64) error {
	tag, err := r.pool.Exec(ctx, `UPDATE sub_accounts SET
			cash_balance_tvkd = $2,
			cash_balance_mxv = $3,
			pending_deposit_mxv = $4,
			pending_withdraw_mxv = $5,
			pending_withdraw_bank = $6,
			status = $7,
			version_id = $8,
			updated_at = clock_timestamp()
		WHERE sub_account_no = $1 AND version_id = $9`,
		subAccount.SubAccountNo,
		subAccount.CashBalanceTVKD,
		subAccount.CashBalanceMXV,
		subAccount.PendingDepositMXV,
		subAccount.PendingWithdrawMXV,
		subAccount.PendingWithdrawBank,
		subAccount.Status,
		subAccount.VersionID,
		expectedVersion,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	var exists bool
	if err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM sub_accounts WHERE sub_account_no = $1)`,
		subAccount.SubAccountNo).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("sub-account %s not found", subAccount.SubAccountNo)
	}
	return entity.ErrOptimisticLockConflict
}

// CreateSubAccount thêm mới một tiểu khoản.
// sub_account_no phải do caller cung cấp (theo pattern {customer_code}-N).
func (r *PgSubAccountRepository) CreateSubAccount(ctx context.Context, subAccount *entity.SubAccount) error {
	// Validate sub_account_type enum (basic guard; service cũng validate)
	validTypes := map[entity.SubAccountType]bool{
		entity.SubAccountStandard: true,
		entity.SubAccountNano:     true,
		entity.SubAccountLME:      true,
		entity.SubAccountSpread:   true,
	}
	if !validTypes[subAccount.SubAccountType] {
		return fmt.Errorf("invalid sub_account_type: %s", subAccount.SubAccountType)
	}
	if subAccount.Status != "ACTIVE" && subAccount.Status != "LOCKED" && subAccount.Status != "CLOSED" {
		subAccount.Status = "ACTIVE"
	}
	if subAccount.VersionID == 0 {
		subAccount.VersionID = 1
	}
	// 09-62: account_number phải tham chiếu trading_accounts.account_number.
	// Nếu caller gửi rỗng / không tồn tại (vd. customer_code rỗng ở dev),
	// tự resolve về trading account đầu tiên của khách hàng thay vì để FK nổ.
	if subAccount.AccountNumber == "" || !tradingAccountExists(ctx, r.pool, subAccount.AccountNumber) {
		if resolved, err := firstTradingAccountByCustomer(ctx, r.pool, subAccount.CustomerID); err == nil && resolved != "" {
			subAccount.AccountNumber = resolved
		} else {
			return fmt.Errorf("không tìm thấy tài khoản giao dịch của khách hàng %s", subAccount.CustomerID)
		}
	}
	const query = `INSERT INTO sub_accounts
		(customer_id, sub_account_no, account_number, sub_account_type, account_type_id,
		 fee_scheme_id, cash_balance_tvkd, cash_balance_mxv,
		 pending_deposit_mxv, pending_withdraw_mxv, pending_withdraw_bank,
		 version_id, status,
		 mxv_account_type_id, mxv_safe_ratio, mxv_liquidation_ratio, mxv_warning_ratio,
		 sub_account_name, margin_group, limit_group,
		 safe_ratio, warning_ratio, liquidation_ratio, closed_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,
			$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24)
		ON CONFLICT (sub_account_no) DO UPDATE SET
			customer_id = EXCLUDED.customer_id,
			account_number = EXCLUDED.account_number,
			sub_account_type = EXCLUDED.sub_account_type,
			account_type_id = EXCLUDED.account_type_id,
			fee_scheme_id = EXCLUDED.fee_scheme_id,
			cash_balance_tvkd = EXCLUDED.cash_balance_tvkd,
			cash_balance_mxv = EXCLUDED.cash_balance_mxv,
			pending_deposit_mxv = EXCLUDED.pending_deposit_mxv,
			pending_withdraw_mxv = EXCLUDED.pending_withdraw_mxv,
			pending_withdraw_bank = EXCLUDED.pending_withdraw_bank,
			version_id = EXCLUDED.version_id,
			status = EXCLUDED.status,
			mxv_account_type_id = EXCLUDED.mxv_account_type_id,
			mxv_safe_ratio = EXCLUDED.mxv_safe_ratio,
			mxv_liquidation_ratio = EXCLUDED.mxv_liquidation_ratio,
			mxv_warning_ratio = EXCLUDED.mxv_warning_ratio,
			sub_account_name = EXCLUDED.sub_account_name,
			margin_group = EXCLUDED.margin_group,
			limit_group = EXCLUDED.limit_group,
			safe_ratio = EXCLUDED.safe_ratio,
			warning_ratio = EXCLUDED.warning_ratio,
			liquidation_ratio = EXCLUDED.liquidation_ratio,
			closed_at = EXCLUDED.closed_at,
			updated_at = clock_timestamp()`
	_, err := r.pool.Exec(ctx, query,
		nullIfEmpty(subAccount.CustomerID),
		subAccount.SubAccountNo,
		subAccount.AccountNumber,
		string(subAccount.SubAccountType),
		nullIfEmpty(subAccount.AccountTypeID),
		nullableStr(subAccount.FeeSchemeID),
		subAccount.CashBalanceTVKD,
		subAccount.CashBalanceMXV,
		subAccount.PendingDepositMXV,
		subAccount.PendingWithdrawMXV,
		subAccount.PendingWithdrawBank,
		subAccount.VersionID,
		subAccount.Status,
		nullableStr(subAccount.MXVAccountTypeID),
		nullableDecimal(subAccount.MXVSafeRatio),
		nullableDecimal(subAccount.MXVLiquidationRatio),
		nullableDecimal(subAccount.MXVWarningRatio),
		nullableStr(subAccount.SubAccountName),
		nullableStr(subAccount.MarginGroup),
		nullableStr(subAccount.LimitGroup),
		nullableDecimal(subAccount.SafeRatio),
		nullableDecimal(subAccount.WarningRatio),
		nullableDecimal(subAccount.LiquidationRatio),
		nullableTime(subAccount.ClosedAt),
	)
	return err
}

// UpdateSubAccount cập nhật tiểu khoản theo version_id (khóa lạc quan).
// Ghi toàn bộ 11 cột mới (MXV ratios/groups/name) + balances + status + version_id.
// Trả entity.ErrOptimisticLockConflict nếu version sai.
func (r *PgSubAccountRepository) UpdateSubAccount(ctx context.Context, subAccount *entity.SubAccount, expectedVersion int64) error {
	// Kiểm tra tồn tại trước.
	var exists bool
	if err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM sub_accounts WHERE sub_account_no = $1)`,
		subAccount.SubAccountNo).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("sub-account %s not found", subAccount.SubAccountNo)
	}
	const query = `UPDATE sub_accounts SET
			account_number = $2,
			sub_account_type = $3,
			account_type_id = $4,
			fee_scheme_id = $5,
			mxv_account_type_id = $6,
			mxv_safe_ratio = $7,
			mxv_liquidation_ratio = $8,
			mxv_warning_ratio = $9,
			sub_account_name = $10,
			margin_group = $11,
			limit_group = $12,
			safe_ratio = $13,
			warning_ratio = $14,
			liquidation_ratio = $15,
			cash_balance_tvkd = $16,
			cash_balance_mxv = $17,
			pending_deposit_mxv = $18,
			pending_withdraw_mxv = $19,
			pending_withdraw_bank = $20,
			status = $21,
			version_id = $22,
			updated_at = clock_timestamp()
		WHERE sub_account_no = $1 AND version_id = $23`
	tag, err := r.pool.Exec(ctx, query,
		subAccount.SubAccountNo,
		subAccount.AccountNumber,
		string(subAccount.SubAccountType),
		nullIfEmpty(subAccount.AccountTypeID),
		nullableStr(subAccount.FeeSchemeID),
		nullableStr(subAccount.MXVAccountTypeID),
		nullableDecimal(subAccount.MXVSafeRatio),
		nullableDecimal(subAccount.MXVLiquidationRatio),
		nullableDecimal(subAccount.MXVWarningRatio),
		nullableStr(subAccount.SubAccountName),
		nullableStr(subAccount.MarginGroup),
		nullableStr(subAccount.LimitGroup),
		nullableDecimal(subAccount.SafeRatio),
		nullableDecimal(subAccount.WarningRatio),
		nullableDecimal(subAccount.LiquidationRatio),
		subAccount.CashBalanceTVKD,
		subAccount.CashBalanceMXV,
		subAccount.PendingDepositMXV,
		subAccount.PendingWithdrawMXV,
		subAccount.PendingWithdrawBank,
		subAccount.Status,
		subAccount.VersionID,
		expectedVersion,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	return entity.ErrOptimisticLockConflict
}

// DeleteSubAccount xóa mềm tiểu khoản: status=CLOSED, closed_at=now.
func (r *PgSubAccountRepository) DeleteSubAccount(ctx context.Context, customerID, subAccountNo string) error {
	const query = `UPDATE sub_accounts SET status = 'CLOSED', closed_at = clock_timestamp(), version_id = version_id + 1 WHERE customer_id = $1 AND sub_account_no = $2`
	tag, err := r.pool.Exec(ctx, query, customerID, subAccountNo)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("sub-account %s not found", subAccountNo)
	}
	return nil
}

// ListPagedWithCustomer: 09-69 — JOIN sub_accounts + customers cho trang Nộp Sở MXV.
func (r *PgSubAccountRepository) ListPagedWithCustomer(ctx context.Context, filter port.SubAccountFilter) ([]*entity.SubAccountWithCustomer, int, error) {
	where := []string{"1=1"}
	args := []any{}
	argIdx := 1

	if filter.SubAccountType != nil {
		where = append(where, fmt.Sprintf("s.sub_account_type = $%d", argIdx))
		args = append(args, string(*filter.SubAccountType))
		argIdx++
	}
	if filter.Status != nil {
		where = append(where, fmt.Sprintf("s.status = $%d", argIdx))
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.SearchQuery != "" {
		where = append(where, fmt.Sprintf("(s.sub_account_no ILIKE $%d OR c.customer_code ILIKE $%d OR c.full_name ILIKE $%d OR c.id_number ILIKE $%d)", argIdx, argIdx, argIdx, argIdx))
		args = append(args, "%"+filter.SearchQuery+"%")
		argIdx++
	}
	whereSQL := strings.Join(where, " AND ")

	var total int
	countSQL := fmt.Sprintf(`SELECT count(*) FROM sub_accounts s LEFT JOIN customers c ON c.customer_id = s.customer_id WHERE %s`, whereSQL)
	if err := r.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	dataSQL := fmt.Sprintf(`SELECT s.sub_account_no, s.account_number, s.sub_account_type,
		COALESCE(s.account_type_id,''), COALESCE(s.fee_scheme_id,''),
		s.cash_balance_tvkd, s.cash_balance_mxv,
		s.pending_deposit_mxv, s.pending_withdraw_mxv, s.pending_withdraw_bank,
		s.version_id, s.status, s.created_at, s.updated_at,
		s.mxv_account_type_id, s.mxv_safe_ratio, s.mxv_liquidation_ratio, s.mxv_warning_ratio,
		s.sub_account_name, s.margin_group, s.limit_group,
		s.safe_ratio, s.warning_ratio, s.liquidation_ratio, s.closed_at,
		COALESCE(c.customer_code,''), COALESCE(c.full_name,''), COALESCE(c.customer_type,''), COALESCE(c.status,''), COALESCE(c.id_number,'')
		FROM sub_accounts s
		LEFT JOIN customers c ON c.customer_id = s.customer_id
		WHERE %s
		ORDER BY s.sub_account_no
		LIMIT $%d OFFSET $%d`, whereSQL, argIdx, argIdx+1)
	rows, err := r.pool.Query(ctx, dataSQL, append(args, limit, filter.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]*entity.SubAccountWithCustomer, 0)
	for rows.Next() {
		s := &entity.SubAccountWithCustomer{}
		var feeSchemeID *string
		if err := rows.Scan(
			&s.SubAccountNo, &s.AccountNumber, &s.SubAccountType,
			&s.AccountTypeID, &feeSchemeID,
			&s.CashBalanceTVKD, &s.CashBalanceMXV,
			&s.PendingDepositMXV, &s.PendingWithdrawMXV, &s.PendingWithdrawBank,
			&s.VersionID, &s.Status, &s.CreatedAt, &s.UpdatedAt,
			&s.MXVAccountTypeID, &s.MXVSafeRatio, &s.MXVLiquidationRatio, &s.MXVWarningRatio,
			&s.SubAccountName, &s.MarginGroup, &s.LimitGroup,
			&s.SafeRatio, &s.WarningRatio, &s.LiquidationRatio, &s.ClosedAt,
			&s.CustomerCode, &s.FullName, &s.CustomerType, &s.CustomerStatus, &s.IDNumber,
		); err != nil {
			return nil, 0, err
		}
		if feeSchemeID != nil {
			s.FeeSchemeID = feeSchemeID
		}
		list = append(list, s)
	}
	return list, total, rows.Err()
}

func nullableStr(s *string) any {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}

func nullableDecimal(d *decimal.Decimal) any {
	if d == nil {
		return nil
	}
	return *d
}

func nullableTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return *t
}

func tradingAccountExists(ctx context.Context, pool *pgxpool.Pool, accountNumber string) bool {
	var n int
	err := pool.QueryRow(ctx, `SELECT count(*) FROM trading_accounts WHERE account_number = $1`, accountNumber).Scan(&n)
	return err == nil && n > 0
}

func firstTradingAccountByCustomer(ctx context.Context, pool *pgxpool.Pool, customerID string) (string, error) {
	var acc string
	err := pool.QueryRow(ctx, `SELECT account_number FROM trading_accounts WHERE customer_id = $1 ORDER BY account_number LIMIT 1`, customerID).Scan(&acc)
	if err != nil {
		return "", err
	}
	return acc, nil
}
