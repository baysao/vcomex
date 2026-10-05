package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

var (
	_ port.CashRepository            = (*PgCashRepository)(nil)
	_ port.CashTransactionRepository = (*PgCashRepository)(nil)
)

// PgCashRepository thực thi port.CashRepository (8 method) trên PostgreSQL,
// đồng thời thực thi port.CashTransactionRepository (Save/FindByID/
// FindPendingApproval) để MỘT instance phục vụ cả route tiền mặt lẫn loan
// services (AC-6: một nguồn sự thật, không sửa loan code).
//
// Mọi cột tiền là NUMERIC(18,4) đọc/ghi qua shopspring/decimal — tuyệt đối
// không float. Ngữ nghĩa bám oracle RAM
// (internal/adapter/repository/inmemory/inmemory_cash_repo.go): copy-then-assign,
// VersionID++, CalculateUsableBalances ở UpdateBalance, zero-default ở
// GetBalance/GetPositionCostBasis, UpdateTransactionStatus ghi ApprovedAt/
// RejectedAt + reason.
//
// LƯU Ý ánh xạ:
//   - maker_id/checker_id là VARCHAR(50) (000002; 000005 ADD COLUMN là no-op
//     vì cột đã tồn tại) — khớp entity MakerID string / CheckerID *string.
//   - cash_balances/position_cost_basis KHÔNG có sub_account_id — field
//     SubAccountID của entity luôn đọc ra 0, không phải hợp đồng.
//   - cash_balances.usable_balance_* là cột thật — ghi đúng cột, và vẫn gọi
//     CalculateUsableBalances như RAM trước khi ghi để hai bên khớp.
type PgCashRepository struct {
	pool *pgxpool.Pool
}

// NewPgCashRepository khởi tạo adapter Postgres cho miền Cash.
func NewPgCashRepository(pool *pgxpool.Pool) *PgCashRepository {
	return &PgCashRepository{pool: pool}
}

const cashTxColumns = `trans_id, sub_account_no, trans_code, status,
	amount, fee_amount,
	COALESCE(fee_type, ''),
	before_balance, after_balance,
	COALESCE(beneficiary_account, ''),
	COALESCE(beneficiary_bank, ''),
	COALESCE(beneficiary_name, ''),
	reference_transaction_id,
	maker_id, checker_id, bank_ref_no,
	COALESCE(description, ''),
	COALESCE(reject_reason, ''),
	created_at, approved_at, rejected_at`

func scanCashTx(row pgx.Row) (*entity.CashTransaction, error) {
	t := &entity.CashTransaction{}
	err := row.Scan(
		&t.TransID,
		&t.SubAccountNo,
		&t.TransCode,
		&t.Status,
		&t.Amount,
		&t.FeeAmount,
		&t.FeeType,
		&t.BeforeBalance,
		&t.AfterBalance,
		&t.BeneficiaryAccount,
		&t.BeneficiaryBank,
		&t.BeneficiaryName,
		&t.RefTransactionID,
		&t.MakerID,
		&t.CheckerID,
		&t.BankRefNo,
		&t.Description,
		&t.RejectReason,
		&t.CreatedAt,
		&t.ApprovedAt,
		&t.RejectedAt,
	)
	if err != nil {
		return nil, err
	}
	return t, nil
}

// CreateTransaction ghi một bút toán tiền mới.
//
// TransID==0: để identity sinh và write-back vào entity. TransID!=0 (luồng
// loan/cash usecase tự gán ID như RAM): chèn tường minh bằng OVERRIDING
// SYSTEM VALUE vì trans_id là GENERATED ALWAYS AS IDENTITY.
func (r *PgCashRepository) CreateTransaction(ctx context.Context, tx *entity.CashTransaction) error {
	if tx.TransID == 0 {
		const query = `INSERT INTO cash_transactions
			(sub_account_no, trans_code, status, amount, fee_amount, fee_type,
			 before_balance, after_balance, beneficiary_account, beneficiary_bank,
			 beneficiary_name, reference_transaction_id, maker_id, checker_id,
			 bank_ref_no, description, reject_reason, approved_at, rejected_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
			RETURNING trans_id, created_at`
		return r.pool.QueryRow(ctx, query, cashTxArgs(tx)...).
			Scan(&tx.TransID, &tx.CreatedAt)
	}
	const query = `INSERT INTO cash_transactions
		(trans_id, sub_account_no, trans_code, status, amount, fee_amount, fee_type,
		 before_balance, after_balance, beneficiary_account, beneficiary_bank,
		 beneficiary_name, reference_transaction_id, maker_id, checker_id,
		 bank_ref_no, description, reject_reason, approved_at, rejected_at)
		OVERRIDING SYSTEM VALUE
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20)
		RETURNING created_at`
	args := append([]any{tx.TransID}, cashTxArgs(tx)...)
	return r.pool.QueryRow(ctx, query, args...).Scan(&tx.CreatedAt)
}

func cashTxArgs(tx *entity.CashTransaction) []any {
	// fee_type NOT NULL DEFAULT 'IN': chuỗi rỗng thành 'IN' thay vì NULL.
	feeType := string(tx.FeeType)
	if feeType == "" {
		feeType = string(entity.FeeTypeIn)
	}
	return []any{
		tx.SubAccountNo,
		string(tx.TransCode),
		string(tx.Status),
		tx.Amount,
		tx.FeeAmount,
		feeType,
		tx.BeforeBalance,
		tx.AfterBalance,
		nullIfEmpty(tx.BeneficiaryAccount),
		nullIfEmpty(tx.BeneficiaryBank),
		nullIfEmpty(tx.BeneficiaryName),
		tx.RefTransactionID,
		tx.MakerID,
		tx.CheckerID,
		tx.BankRefNo,
		nullIfEmpty(tx.Description),
		nullIfEmpty(tx.RejectReason),
		tx.ApprovedAt,
		tx.RejectedAt,
	}
}

// GetTransaction đọc một bút toán theo ID.
func (r *PgCashRepository) GetTransaction(ctx context.Context, transID int64) (*entity.CashTransaction, error) {
	t, err := scanCashTx(r.pool.QueryRow(ctx,
		`SELECT `+cashTxColumns+` FROM cash_transactions WHERE trans_id = $1`, transID))
	if isNotFound(err) {
		return nil, entity.ErrTransactionNotFound
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

// ListTransactions lọc theo SubAccountNo/TransCode/Status, phân trang, trả cả
// tổng khớp bộ lọc (trước phân trang). Thứ tự created_at DESC, trans_id —
// xác định trên PG (RAM duyệt map nên ngẫu nhiên; test sắp xếp trước khi so).
func (r *PgCashRepository) ListTransactions(ctx context.Context, filter port.CashFilter) ([]*entity.CashTransaction, int, error) {
	var conditions []string
	var args []any
	if filter.SubAccountNo != "" {
		args = append(args, filter.SubAccountNo)
		conditions = append(conditions, fmt.Sprintf("sub_account_no = $%d", len(args)))
	}
	if filter.TransCode != "" {
		args = append(args, string(filter.TransCode))
		conditions = append(conditions, fmt.Sprintf("trans_code = $%d", len(args)))
	}
	if filter.Status != "" {
		args = append(args, string(filter.Status))
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}
	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM cash_transactions`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// RAM trả slice rỗng (không nil) khi không có hàng khớp.
	results := []*entity.CashTransaction{}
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
	query := `SELECT ` + cashTxColumns + ` FROM cash_transactions` + where +
		fmt.Sprintf(` ORDER BY created_at DESC, trans_id DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		t, err := scanCashTx(rows)
		if err != nil {
			return nil, 0, err
		}
		results = append(results, t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

// UpdateTransactionStatus đổi trạng thái, chặn chuyển sai quy luật
// (entity.CanTransitionTo) và ghi vết checker/approved_at/rejected_at như RAM.
func (r *PgCashRepository) UpdateTransactionStatus(ctx context.Context, transID int64, status entity.TransStatus, checkerID string, rejectReason string) error {
	current, err := r.GetTransaction(ctx, transID)
	if err != nil {
		return err
	}
	if !current.CanTransitionTo(status) {
		return fmt.Errorf("invalid status transition from %s to %s", current.Status, status)
	}
	now := time.Now()
	tag, err := r.pool.Exec(ctx, `UPDATE cash_transactions SET
			status = $2::varchar,
			checker_id = $3,
			approved_at = CASE WHEN $2::varchar IN ('APPROVED','COMPLETED') THEN $4 ELSE approved_at END,
			rejected_at = CASE WHEN $2::varchar = 'REJECTED' THEN $4 ELSE rejected_at END,
			reject_reason = CASE WHEN $2::varchar = 'REJECTED' THEN $5 ELSE reject_reason END
		WHERE trans_id = $1`,
		transID, string(status), nullIfEmpty(checkerID), now, nullIfEmpty(rejectReason))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrTransactionNotFound
	}
	return nil
}

const cashBalanceColumns = `sub_account_no,
	tvkd_balance, mxv_balance,
	pending_deposit_margin, pending_withdrawal_tvkd,
	pending_withdrawal_mxv, pending_withdrawal_nh,
	usable_balance_tvkd, usable_balance_mxv,
	updated_at, version_id`

func scanCashBalance(row pgx.Row) (*entity.CashBalance, error) {
	b := &entity.CashBalance{}
	err := row.Scan(
		&b.SubAccountNo,
		&b.TVKDBalance,
		&b.MXVBalance,
		&b.PendingDepositMargin,
		&b.PendingWithdrawalTVKD,
		&b.PendingWithdrawalMXV,
		&b.PendingWithdrawalNH,
		&b.UsableBalanceTVKD,
		&b.UsableBalanceMXV,
		&b.UpdatedAt,
		&b.VersionID,
	)
	if err != nil {
		return nil, err
	}
	return b, nil
}

// GetBalance đọc số dư; chưa có hàng trả zero-default VersionID=1 như RAM.
func (r *PgCashRepository) GetBalance(ctx context.Context, subAccountNo string) (*entity.CashBalance, error) {
	b, err := scanCashBalance(r.pool.QueryRow(ctx,
		`SELECT `+cashBalanceColumns+` FROM cash_balances WHERE sub_account_no = $1`, subAccountNo))
	if isNotFound(err) {
		return &entity.CashBalance{SubAccountNo: subAccountNo, VersionID: 1}, nil
	}
	if err != nil {
		return nil, err
	}
	return b, nil
}

// UpdateBalance read-modify-write với khóa lạc quan.
//
// Chưa có hàng: insert với version = input+1 (RAM VersionID++ cả khi tạo
// mới). Đã có: lệch version trả entity.ErrOptimisticLockConflict; gọi
// CalculateUsableBalances như RAM rồi UPDATE có điều kiện version (chốt hạ
// race bằng RowsAffected).
func (r *PgCashRepository) UpdateBalance(ctx context.Context, balance *entity.CashBalance) error {
	var exists bool
	if err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM cash_balances WHERE sub_account_no = $1)`,
		balance.SubAccountNo).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		// RAM không check version khi tạo mới, chỉ VersionID++ rồi ghi.
		balance.CalculateUsableBalances()
		balance.VersionID++
		balance.UpdatedAt = time.Now()
		_, err := r.pool.Exec(ctx, `INSERT INTO cash_balances
			(sub_account_no, tvkd_balance, mxv_balance, pending_deposit_margin,
			 pending_withdrawal_tvkd, pending_withdrawal_mxv, pending_withdrawal_nh,
			 usable_balance_tvkd, usable_balance_mxv, updated_at, version_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
			balance.SubAccountNo, balance.TVKDBalance, balance.MXVBalance,
			balance.PendingDepositMargin, balance.PendingWithdrawalTVKD,
			balance.PendingWithdrawalMXV, balance.PendingWithdrawalNH,
			balance.UsableBalanceTVKD, balance.UsableBalanceMXV,
			balance.UpdatedAt, balance.VersionID)
		return err
	}
	var curVersion int32
	if err := r.pool.QueryRow(ctx,
		`SELECT version_id FROM cash_balances WHERE sub_account_no = $1`,
		balance.SubAccountNo).Scan(&curVersion); err != nil {
		return err
	}
	if curVersion != balance.VersionID {
		return fmt.Errorf("%w: expected version %d, got %d",
			entity.ErrOptimisticLockConflict, curVersion, balance.VersionID)
	}
	balance.CalculateUsableBalances()
	tag, err := r.pool.Exec(ctx, `UPDATE cash_balances SET
			tvkd_balance = $2, mxv_balance = $3,
			pending_deposit_margin = $4, pending_withdrawal_tvkd = $5,
			pending_withdrawal_mxv = $6, pending_withdrawal_nh = $7,
			usable_balance_tvkd = $8, usable_balance_mxv = $9,
			updated_at = clock_timestamp(), version_id = version_id + 1
		WHERE sub_account_no = $1 AND version_id = $10`,
		balance.SubAccountNo, balance.TVKDBalance, balance.MXVBalance,
		balance.PendingDepositMargin, balance.PendingWithdrawalTVKD,
		balance.PendingWithdrawalMXV, balance.PendingWithdrawalNH,
		balance.UsableBalanceTVKD, balance.UsableBalanceMXV,
		balance.VersionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrOptimisticLockConflict
	}
	balance.VersionID++
	balance.UpdatedAt = time.Now()
	return nil
}

const costBasisColumns = `cost_basis_id, sub_account_no, contract_code,
	long_qty, short_qty, avg_long_cost, avg_short_cost, updated_at, version_id`

func scanCostBasis(row pgx.Row) (*entity.PositionCostBasis, error) {
	c := &entity.PositionCostBasis{}
	err := row.Scan(
		&c.CostBasisID,
		&c.SubAccountNo,
		&c.ContractCode,
		&c.LongQty,
		&c.ShortQty,
		&c.AvgLongCost,
		&c.AvgShortCost,
		&c.UpdatedAt,
		&c.VersionID,
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// GetPositionCostBasis đọc giá vốn; chưa có trả zero-default VersionID=1.
func (r *PgCashRepository) GetPositionCostBasis(ctx context.Context, subAccountNo string, contractCode string) (*entity.PositionCostBasis, error) {
	c, err := scanCostBasis(r.pool.QueryRow(ctx,
		`SELECT `+costBasisColumns+` FROM position_cost_basis WHERE sub_account_no = $1 AND contract_code = $2`,
		subAccountNo, contractCode))
	if isNotFound(err) {
		return &entity.PositionCostBasis{SubAccountNo: subAccountNo, ContractCode: contractCode, VersionID: 1}, nil
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// UpdatePositionCostBasis upsert giá vốn với khóa lạc quan (lệch version trả
// entity.ErrOptimisticLockConflict như RAM).
func (r *PgCashRepository) UpdatePositionCostBasis(ctx context.Context, cost *entity.PositionCostBasis) error {
	existing, err := r.GetPositionCostBasis(ctx, cost.SubAccountNo, cost.ContractCode)
	if err != nil {
		return err
	}
	isNew := existing.CostBasisID == 0
	if !isNew && existing.VersionID != cost.VersionID {
		return fmt.Errorf("%w: expected version %d, got %d",
			entity.ErrOptimisticLockConflict, existing.VersionID, cost.VersionID)
	}
	if isNew {
		err := r.pool.QueryRow(ctx, `INSERT INTO position_cost_basis
			(sub_account_no, contract_code, long_qty, short_qty,
			 avg_long_cost, avg_short_cost, updated_at, version_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
			ON CONFLICT (sub_account_no, contract_code) DO UPDATE SET
				long_qty = EXCLUDED.long_qty,
				short_qty = EXCLUDED.short_qty,
				avg_long_cost = EXCLUDED.avg_long_cost,
				avg_short_cost = EXCLUDED.avg_short_cost,
				updated_at = EXCLUDED.updated_at,
				version_id = position_cost_basis.version_id + 1
			RETURNING cost_basis_id, version_id, updated_at`,
			cost.SubAccountNo, cost.ContractCode, cost.LongQty, cost.ShortQty,
			cost.AvgLongCost, cost.AvgShortCost, time.Now(), cost.VersionID+1,
		).Scan(&cost.CostBasisID, &cost.VersionID, &cost.UpdatedAt)
		return err
	}
	tag, err := r.pool.Exec(ctx, `UPDATE position_cost_basis SET
			long_qty = $3, short_qty = $4,
			avg_long_cost = $5, avg_short_cost = $6,
			updated_at = clock_timestamp(), version_id = version_id + 1
		WHERE sub_account_no = $1 AND contract_code = $2 AND version_id = $7`,
		cost.SubAccountNo, cost.ContractCode, cost.LongQty, cost.ShortQty,
		cost.AvgLongCost, cost.AvgShortCost, cost.VersionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrOptimisticLockConflict
	}
	cost.VersionID++
	cost.UpdatedAt = time.Now()
	return nil
}

// --- port.CashTransactionRepository (dùng chung instance cho loan) -----------

// Save upsert bút toán theo trans_id (RAM ghi đè theo key TransID).
func (r *PgCashRepository) Save(ctx context.Context, tx *entity.CashTransaction) error {
	if tx.TransID == 0 {
		return r.CreateTransaction(ctx, tx)
	}
	const query = `INSERT INTO cash_transactions
		(trans_id, sub_account_no, trans_code, status, amount, fee_amount, fee_type,
		 before_balance, after_balance, beneficiary_account, beneficiary_bank,
		 beneficiary_name, reference_transaction_id, maker_id, checker_id,
		 bank_ref_no, description, reject_reason, approved_at, rejected_at)
		OVERRIDING SYSTEM VALUE
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20)
		ON CONFLICT (trans_id) DO UPDATE SET
			sub_account_no = EXCLUDED.sub_account_no,
			trans_code = EXCLUDED.trans_code,
			status = EXCLUDED.status,
			amount = EXCLUDED.amount,
			fee_amount = EXCLUDED.fee_amount,
			fee_type = EXCLUDED.fee_type,
			before_balance = EXCLUDED.before_balance,
			after_balance = EXCLUDED.after_balance,
			beneficiary_account = EXCLUDED.beneficiary_account,
			beneficiary_bank = EXCLUDED.beneficiary_bank,
			beneficiary_name = EXCLUDED.beneficiary_name,
			reference_transaction_id = EXCLUDED.reference_transaction_id,
			maker_id = EXCLUDED.maker_id,
			checker_id = EXCLUDED.checker_id,
			bank_ref_no = EXCLUDED.bank_ref_no,
			description = EXCLUDED.description,
			reject_reason = EXCLUDED.reject_reason,
			approved_at = EXCLUDED.approved_at,
			rejected_at = EXCLUDED.rejected_at`
	args := append([]any{tx.TransID}, cashTxArgs(tx)...)
	_, err := r.pool.Exec(ctx, query, args...)
	return err
}

// FindByID đọc bút toán (not-found message kiểu RAM "transaction %d not
// found" vì loan/cash usecase so khớp chuỗi ở vài test).
func (r *PgCashRepository) FindByID(ctx context.Context, transID int64) (*entity.CashTransaction, error) {
	t, err := scanCashTx(r.pool.QueryRow(ctx,
		`SELECT `+cashTxColumns+` FROM cash_transactions WHERE trans_id = $1`, transID))
	if isNotFound(err) {
		return nil, fmt.Errorf("transaction %d not found", transID)
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

// FindPendingApproval liệt kê giao dịch chờ duyệt (PENDING/PENDING_APPROVAL).
func (r *PgCashRepository) FindPendingApproval(ctx context.Context, limit int) ([]*entity.CashTransaction, error) {
	query := `SELECT ` + cashTxColumns + ` FROM cash_transactions
		WHERE status IN ('PENDING','PENDING_APPROVAL')
		ORDER BY created_at DESC, trans_id DESC`
	var args []any
	if limit > 0 {
		query += ` LIMIT $1`
		args = append(args, limit)
	}
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]*entity.CashTransaction, 0)
	for rows.Next() {
		t, err := scanCashTx(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}
