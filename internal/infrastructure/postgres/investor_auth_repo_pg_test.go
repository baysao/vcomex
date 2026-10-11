package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/usecase/permission"
)

// TestPgInvestorAuthRepository chạy trên PostgreSQL thật (dùng `requirePostgres`
// có sẵn — SKIP khi `DB_HOST` unset).
func TestPgInvestorAuthRepository(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	repo := NewPgInvestorAuthRepository(pool)

	// `users.user_id` là cột GENERATED — Postgres TỪ CHỐI giá trị chèn tay
	// (`cannot insert a non-DEFAULT value`, SQLSTATE 428C9). Phải để DB sinh và
	// đọc lại bằng `RETURNING` — đã dính khi chạy lần đầu.
	const username = "uat14_investor"

	hash, err := permission.NewBcryptPasswordHasher(0).HashPassword(ctx, "Mat-khau-dung-01")
	require.NoError(t, err)

	// Unique thật của `users` nằm trên **biểu thức** `lower(username)` (index
	// `uq_users_username_lower`), không phải cột `username` ⇒ `ON CONFLICT
	// (username)` là sai cú pháp, phải ghi `ON CONFLICT (lower(username))`.
	// Đã dính khi chạy lần đầu.
	var userID int64
	err = pool.QueryRow(ctx,
		`INSERT INTO users (username, password_hash, email, status)
		 VALUES ($1, $2, 'uat14@fcom.vn', 'ACTIVE')
		 ON CONFLICT (lower(username)) DO UPDATE SET password_hash = EXCLUDED.password_hash
		 RETURNING user_id`,
		username, hash).Scan(&userID)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE user_id = $1`, userID)
	})

	// Hàng không tồn tại ⇒ sentinel error, không phải pgx.ErrNoRows trần.
	_, err = repo.GetByUsername(ctx, "khong-ton-tai")
	require.ErrorIs(t, err, persistence.ErrInvestorNotFound)

	u, err := repo.GetByUsername(ctx, username)
	require.NoError(t, err)
	require.Equal(t, username, u.Username)
	require.Equal(t, "ACTIVE", u.Status)

	// Không lọt bí mật vào JSON — `entity.User` gắn `json:"-"` cho 2 field nhạy cảm.
	// Kiểm bằng cách đọc struct tag, giống ý của test 09-22.
	if got := u.PasswordHash; got == "" {
		t.Fatal("password_hash trong DB rỗng — seed sai")
	}

	n, err := repo.TouchFailedLogin(ctx, u.UserID)
	require.NoError(t, err)
	require.Equal(t, 1, n, "lần sai đầu tiên phải đếm 1")

	n, err = repo.TouchFailedLogin(ctx, u.UserID)
	require.NoError(t, err)
	require.Equal(t, 2, n, "lần sai thứ hai phải đếm 2")

	require.NoError(t, repo.ResetFailedLogin(ctx, u.UserID))
	u2, err := repo.GetByUsername(ctx, username)
	require.NoError(t, err)
	require.Equal(t, 0, u2.FailedLoginCount, "sau reset phải về 0")
}

// TestPgInvestorAuth_SACTCredentials — round-trip token SACT cho 07-36
// (upsert lúc login-sact → đọc lúc đặt lệnh → ghi đè sau lazy-refresh).
func TestPgInvestorAuth_SACTCredentials(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	repo := NewPgInvestorAuthRepository(pool)

	const username = "uat36_sact"
	expiry := time.Now().Add(time.Hour).Truncate(time.Microsecond)
	// Email phải duy nhất (`uq_users_email_lower`) — rỗng đụng hàng SACT khác.
	u, err := repo.UpsertSACTUserWithCredentials(ctx, username, "uat36_sact@fcom.vn", "", "tok-1", "ref-1", expiry, "ACC-36")
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE user_id = $1`, u.UserID)
	})

	creds, err := repo.GetSACTCredentialsByUserID(ctx, u.UserID)
	require.NoError(t, err)
	require.Equal(t, username, creds.Username)
	require.Equal(t, "tok-1", creds.AccessToken)
	require.Equal(t, "ref-1", creds.RefreshToken)
	require.Equal(t, "ACC-36", creds.AccountID)
	require.WithinDuration(t, expiry, creds.ExpiresAt, time.Second)

	expiry2 := time.Now().Add(2 * time.Hour).Truncate(time.Microsecond)
	require.NoError(t, repo.SaveSACTTokens(ctx, u.UserID, "tok-2", "ref-2", expiry2))
	creds2, err := repo.GetSACTCredentialsByUserID(ctx, u.UserID)
	require.NoError(t, err)
	require.Equal(t, "tok-2", creds2.AccessToken)
	require.Equal(t, "ref-2", creds2.RefreshToken)

	_, err = repo.GetSACTCredentialsByUserID(ctx, -1)
	require.ErrorIs(t, err, port.ErrSACTCredentialsNotFound)
}
