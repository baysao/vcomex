package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"fcom-trading-platform/internal/domain/entity"
)

var ErrSmsEmailNotFound = errors.New("không tìm thấy đăng ký SMS/Email")

type smsEmailQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type PgSmsEmailRepository struct {
	pool smsEmailQuerier
}

func NewPgSmsEmailRepository(pool smsEmailQuerier) *PgSmsEmailRepository {
	return &PgSmsEmailRepository{pool: pool}
}

const smsEmailColumns = `id, customer_id, channel, template_code, recipient,
	content, is_active, version_id, created_at, updated_at`

func scanSmsEmail(row pgx.Row) (*entity.SmsEmail, error) {
	s := &entity.SmsEmail{}
	var recipient, content *string
	err := row.Scan(
		&s.ID,
		&s.CustomerID,
		&s.Channel,
		&s.TemplateCode,
		&recipient,
		&content,
		&s.IsActive,
		&s.VersionID,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if recipient != nil {
		s.Recipient = *recipient
	}
	if content != nil {
		s.Content = *content
	}
	return s, nil
}

func (r *PgSmsEmailRepository) Create(ctx context.Context, sms *entity.SmsEmail) error {
	if strings.TrimSpace(sms.ID) == "" {
		return errors.New("sms_email id is required")
	}

	const query = `INSERT INTO customer_sms_email (id, customer_id, channel, template_code, recipient,
		content, is_active, version_id, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING created_at, updated_at, version_id`

	return r.pool.QueryRow(ctx, query,
		sms.ID,
		sms.CustomerID,
		sms.Channel,
		sms.TemplateCode,
		nullIfEmpty(sms.Recipient),
		nullIfEmpty(sms.Content),
		sms.IsActive,
		maxInt64(sms.VersionID, 1),
	).Scan(&sms.CreatedAt, &sms.UpdatedAt, &sms.VersionID)
}

func (r *PgSmsEmailRepository) GetByCustomerID(ctx context.Context, customerID string) ([]*entity.SmsEmail, error) {
	const query = `SELECT ` + smsEmailColumns + ` FROM customer_sms_email WHERE customer_id = $1 ORDER BY id`
	rows, err := r.pool.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.SmsEmail
	for rows.Next() {
		s, err := scanSmsEmail(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func (r *PgSmsEmailRepository) Save(ctx context.Context, sms *entity.SmsEmail) error {
	if strings.TrimSpace(sms.ID) == "" {
		return errors.New("sms_email id is required")
	}

	const query = `UPDATE customer_sms_email SET
		channel = $3, template_code = $4, recipient = $5, content = $6, is_active = $7,
		updated_at = now(), version_id = version_id + 1
		WHERE id = $1 AND customer_id = $2
		RETURNING version_id`

	return r.pool.QueryRow(ctx, query,
		sms.ID, sms.CustomerID,
		sms.Channel, sms.TemplateCode, nullIfEmpty(sms.Recipient), nullIfEmpty(sms.Content),
		sms.IsActive,
	).Scan(&sms.VersionID)
}

func (r *PgSmsEmailRepository) DeleteByCustomerID(ctx context.Context, customerID string) error {
	const query = `DELETE FROM customer_sms_email WHERE customer_id = $1`
	tag, err := r.pool.Exec(ctx, query, customerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrSmsEmailNotFound
	}
	return nil
}