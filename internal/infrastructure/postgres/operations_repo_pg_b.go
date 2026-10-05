package postgres

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

// ListEODBatchLogs liet ke log EOD theo ngay (YYYY-MM-DD; rong = tat ca).
func (r *PgOperationsRepository) ListEODBatchLogs(ctx context.Context, batchDate string) ([]*entity.EODBatchLog, error) {
	query := `SELECT id, batch_date, step_name, status, started_at,
		completed_at, records_processed, COALESCE(error_message, '')
		FROM eod_batch_log`
	var args []any
	if batchDate != "" {
		args = append(args, batchDate)
		query += ` WHERE batch_date = $1::date`
	}
	query += ` ORDER BY started_at DESC, id DESC`
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.EODBatchLog
	for rows.Next() {
		l := &entity.EODBatchLog{}
		if err := rows.Scan(
			&l.ID, &l.BatchDate, &l.StepName, &l.Status, &l.StartedAt,
			&l.CompletedAt, &l.RecordsProcessed, &l.ErrorMessage,
		); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateMXVQueryLog ghi log truy van MXV, ID tu BIGSERIAL write-back.
func (r *PgOperationsRepository) CreateMXVQueryLog(ctx context.Context, log *entity.MXVQueryLog) error {
	const query = `INSERT INTO mxv_query_log
		(query_type, requested_by, status, response_time_ms, records_received)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, requested_at`
	return r.pool.QueryRow(ctx, query,
		log.QueryType, log.RequestedBy, log.Status,
		log.ResponseTimeMs, log.RecordsReceived,
	).Scan(&log.ID, &log.RequestedAt)
}

// CreateMXVRequest tao yeu cau MXV, ID tu BIGSERIAL write-back.
func (r *PgOperationsRepository) CreateMXVRequest(ctx context.Context, req *entity.MXVRequest) error {
	const query = `INSERT INTO mxv_requests
		(request_code, generated_transaction, sub_account_no, account_number,
		 quantity_amount, description, status, mxv_reject_reason,
		 created_by, completed_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, query,
		req.RequestCode, req.GeneratedTransaction, req.SubAccountNo,
		req.AccountNumber, req.QuantityAmount, req.Description,
		req.Status, req.MXVRejectReason,
		req.CreatedBy, req.CompletedAt,
	).Scan(&req.ID, &req.CreatedAt)
}

// ListMXVRequests liet ke yeu cau MXV theo tieu khoan (rong = tat ca).
func (r *PgOperationsRepository) ListMXVRequests(ctx context.Context, subAccountNo string) ([]*entity.MXVRequest, error) {
	query := `SELECT id, request_code, generated_transaction, sub_account_no,
		account_number, quantity_amount, description, status,
		mxv_reject_reason, created_at, created_by, completed_at
		FROM mxv_requests`
	var args []any
	if subAccountNo != "" {
		args = append(args, subAccountNo)
		query += ` WHERE sub_account_no = $1`
	}
	query += ` ORDER BY created_at DESC, id DESC`
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.MXVRequest
	for rows.Next() {
		q := &entity.MXVRequest{}
		if err := rows.Scan(
			&q.ID, &q.RequestCode, &q.GeneratedTransaction, &q.SubAccountNo,
			&q.AccountNumber, &q.QuantityAmount, &q.Description, &q.Status,
			&q.MXVRejectReason, &q.CreatedAt, &q.CreatedBy, &q.CompletedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
