package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/port"
)

// PgInvestorOwnershipRepository (07-17) trả lời "tiểu khoản này của investor nào".
//
// Một truy vấn, đúng đường FK đã kiểm ở 07-16:
//
//	sub_accounts.customer_id → customers.customer_id → customers.user_id
//
// Cột NULLable phải quét qua con trỏ — bẫy đã lặp ở 09-25 ("cột NULLable trong
// schema + string ⇒ dòng không đọc được") và 09-26. Ở đây có HAI cột nullable:
// `customers.user_id` và `customers.call_pin`.
type PgInvestorOwnershipRepository struct {
	pool *pgxpool.Pool
}

func NewPgInvestorOwnershipRepository(pool *pgxpool.Pool) *PgInvestorOwnershipRepository {
	return &PgInvestorOwnershipRepository{pool: pool}
}

func (r *PgInvestorOwnershipRepository) FindOwnershipBySubAccount(ctx context.Context, subAccountNo string) (*port.InvestorOwnershipRecord, error) {
	sub := strings.TrimSpace(subAccountNo)
	if sub == "" {
		return nil, port.ErrInvestorOwnershipNotFound
	}

	var (
		customerID    string
		userID        *int64
		callPIN       *string
		isCallTrading bool
	)
	err := r.pool.QueryRow(ctx,
		`SELECT c.customer_id, c.user_id, c.call_pin, c.is_call_trading
		 FROM sub_accounts s
		 JOIN customers c ON c.customer_id = s.customer_id
		 WHERE s.sub_account_no = $1`,
		sub).Scan(&customerID, &userID, &callPIN, &isCallTrading)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, port.ErrInvestorOwnershipNotFound
	}
	if err != nil {
		return nil, err
	}

	// `customers.user_id` NULL = khách chưa gắn user ⇒ KHÔNG xác định được chủ.
	// Không được trả `UserID = 0`: 0 là user_id hợp lệ của một khác, và guard sẽ
	// so `UserID != userIDToken` — token của user 0 (nếu có) sẽ lọt.
	if userID == nil {
		return nil, port.ErrInvestorOwnershipUnresolved
	}

	rec := &port.InvestorOwnershipRecord{
		UserID:        *userID,
		CustomerID:    customerID,
		IsCallTrading: isCallTrading,
	}
	if callPIN != nil {
		rec.CallPIN = *callPIN
	}
	return rec, nil
}
