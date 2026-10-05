package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
)

// PgOperationsRepository: 10 method tren 6 bang van hanh (09-24).
// Ngu nghia bam oracle RAM (inmemory_operations_repo.go).
type PgOperationsRepository struct {
	pool *pgxpool.Pool
}

// NewPgOperationsRepository khoi tao adapter Postgres cho mien van hanh.
func NewPgOperationsRepository(pool *pgxpool.Pool) *PgOperationsRepository {
	return &PgOperationsRepository{pool: pool}
}

// GetSystemStatus doc trang thai he thong (hang MAIN, seed tu 000007).
func (r *PgOperationsRepository) GetSystemStatus(ctx context.Context) (*entity.SystemStatus, error) {
	s := &entity.SystemStatus{}
	err := r.pool.QueryRow(ctx, `SELECT id, status,
		closed_at, closed_by, opened_at, opened_by,
		eod_date, eod_status, eod_started_at, eod_completed_at,
		eod_duration_seconds, version_id, updated_at
		FROM system_status WHERE id = 'MAIN'`).Scan(
		&s.ID, &s.Status,
		&s.ClosedAt, &s.ClosedBy, &s.OpenedAt, &s.OpenedBy,
		&s.EODDate, &s.EODStatus, &s.EODStartedAt, &s.EODCompletedAt,
		&s.EODDurationSeconds, &s.VersionID, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return s, nil
}

// UpdateSystemStatus ghi de trang thai (caller tu VersionID++ nhu entity).
func (r *PgOperationsRepository) UpdateSystemStatus(ctx context.Context, status *entity.SystemStatus) error {
	const query = `UPDATE system_status SET
		status = $2, closed_at = $3, closed_by = $4,
		opened_at = $5, opened_by = $6,
		eod_date = $7, eod_status = $8,
		eod_started_at = $9, eod_completed_at = $10,
		eod_duration_seconds = $11, version_id = $12,
		updated_at = clock_timestamp()
		WHERE id = $1`
	_, err := r.pool.Exec(ctx, query,
		status.ID, string(status.Status),
		status.ClosedAt, status.ClosedBy,
		status.OpenedAt, status.OpenedBy,
		status.EODDate, string(status.EODStatus),
		status.EODStartedAt, status.EODCompletedAt,
		status.EODDurationSeconds, status.VersionID,
	)
	return err
}

// CreateAfterHoursOrder ghi lenh ngoai gio, ID tu BIGSERIAL write-back.
func (r *PgOperationsRepository) CreateAfterHoursOrder(ctx context.Context, order *entity.AfterHoursOrder) error {
	const query = `INSERT INTO after_hours_orders
		(original_order_id, sub_account_no, contract_code, side,
		 quantity, price, order_type, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, queued_at`
	return r.pool.QueryRow(ctx, query,
		order.OriginalOrderID, order.SubAccountNo, order.ContractCode,
		string(order.Side), order.Quantity, order.Price,
		string(order.OrderType), order.Status,
	).Scan(&order.ID, &order.QueuedAt)
}

// ListAfterHoursOrders liet ke lenh ngoai gio theo status (rong = tat ca).
func (r *PgOperationsRepository) ListAfterHoursOrders(ctx context.Context, status string) ([]*entity.AfterHoursOrder, error) {
	query := `SELECT id, original_order_id, sub_account_no, contract_code,
		side, quantity, price, order_type, status, queued_at, processed_at
		FROM after_hours_orders`
	var args []any
	if status != "" {
		args = append(args, status)
		query += ` WHERE status = $1`
	}
	query += ` ORDER BY queued_at DESC, id DESC`
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.AfterHoursOrder
	for rows.Next() {
		o := &entity.AfterHoursOrder{}
		if err := rows.Scan(
			&o.ID, &o.OriginalOrderID, &o.SubAccountNo, &o.ContractCode,
			&o.Side, &o.Quantity, &o.Price,
			&o.OrderType, &o.Status, &o.QueuedAt, &o.ProcessedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateEODBatchLog mo mot buoc EOD, ID tu BIGSERIAL write-back.
func (r *PgOperationsRepository) CreateEODBatchLog(ctx context.Context, log *entity.EODBatchLog) error {
	const query = `INSERT INTO eod_batch_log
		(batch_date, step_name, status, records_processed, error_message)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, started_at`
	return r.pool.QueryRow(ctx, query,
		log.BatchDate, log.StepName, log.Status,
		log.RecordsProcessed, nullIfEmpty(log.ErrorMessage),
	).Scan(&log.ID, &log.StartedAt)
}

// UpdateEODBatchLog cap nhat status/completed/records/error nhu RAM.
func (r *PgOperationsRepository) UpdateEODBatchLog(ctx context.Context, log *entity.EODBatchLog) error {
	tag, err := r.pool.Exec(ctx, `UPDATE eod_batch_log SET
		status = $2, completed_at = $3,
		records_processed = $4, error_message = $5
		WHERE id = $1`,
		log.ID, log.Status, log.CompletedAt,
		log.RecordsProcessed, nullIfEmpty(log.ErrorMessage),
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("eod log id %d not found", log.ID)
	}
	return nil
}
