package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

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

const subAccountColumns = `sub_account_no, account_number,
	sub_account_type,
	COALESCE(account_type_id, ''),
	COALESCE(fee_scheme_id, ''),
	cash_balance_tvkd, cash_balance_mxv,
	pending_deposit_mxv, pending_withdraw_mxv, pending_withdraw_bank,
	version_id, status, created_at, updated_at`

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

func nullableStr(s *string) any {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}
