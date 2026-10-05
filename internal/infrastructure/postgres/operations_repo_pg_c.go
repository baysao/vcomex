package postgres

import (
	"context"
	"fmt"
	"strings"

	"fcom-trading-platform/internal/domain/entity"
)

// SaveReconciliationResult luu ket qua doi chieu, ID tu BIGSERIAL.
func (r *PgOperationsRepository) SaveReconciliationResult(ctx context.Context, result *entity.ReconciliationResult) error {
	const query = `INSERT INTO reconciliation_results
		(batch_date, reconciliation_type, sub_account_no,
		 fcom_value, mxv_value, difference, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id, checked_at`
	return r.pool.QueryRow(ctx, query,
		result.BatchDate, string(result.ReconciliationType),
		result.SubAccountNo,
		result.FcomValue, result.MxvValue, result.Difference,
		string(result.Status),
	).Scan(&result.ID, &result.CheckedAt)
}

// ListReconciliationResults loc theo loai + tieu khoan (rong = tat ca).
func (r *PgOperationsRepository) ListReconciliationResults(ctx context.Context, reconType entity.ReconType, subAccountNo string) ([]*entity.ReconciliationResult, error) {
	query := `SELECT id, batch_date, reconciliation_type, sub_account_no,
		fcom_value, mxv_value, difference, status, checked_at
		FROM reconciliation_results`
	var conds []string
	var args []any
	if reconType != "" {
		args = append(args, string(reconType))
		conds = append(conds, fmt.Sprintf("reconciliation_type = $%d", len(args)))
	}
	if subAccountNo != "" {
		args = append(args, subAccountNo)
		conds = append(conds, fmt.Sprintf("sub_account_no = $%d", len(args)))
	}
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += ` ORDER BY checked_at DESC, id DESC`
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.ReconciliationResult
	for rows.Next() {
		x := &entity.ReconciliationResult{}
		if err := rows.Scan(
			&x.ID, &x.BatchDate, &x.ReconciliationType, &x.SubAccountNo,
			&x.FcomValue, &x.MxvValue, &x.Difference, &x.Status, &x.CheckedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
