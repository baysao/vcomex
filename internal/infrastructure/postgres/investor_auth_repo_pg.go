package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

// PgInvestorAuthRepository đọc/ghi trạng thái đăng nhập của NHÀ ĐẦU TƯ
// (bảng `users`), 07-14.
//
// Phân biệt rõ với `PgPermissionRepository` (bảng `backoffice_users` — nhân sự
// nội bộ, đã đóng 09-13/09-17): hai bảng là hai quần thể khác nhau, cùng một
// `TokenIssuer` phát token nhưng `role` trong token khác nhau (investor là
// `InvestorRoleClaim` trong handler, không phải ADMIN/CHECKER/MAKER).
//
// Repo này cố ý CHỈ có 3 hàm: lấy user theo username, tăng/giảm đếm sai mật khẩu.
// Quản trị user, 2FA, đổi mật khẩu KHÔNG thuộc 07-14 (xem boundary của plan).
type PgInvestorAuthRepository struct {
	pool *pgxpool.Pool
}

// NewPgInvestorAuthRepository tạo repo đăng nhập investor.
func NewPgInvestorAuthRepository(pool *pgxpool.Pool) *PgInvestorAuthRepository {
	return &PgInvestorAuthRepository{pool: pool}
}

const investorUserColumns = `user_id, username, password_hash, email, phone_number,
	status, failed_login_count, two_factor_secret, is_two_factor_enabled, created_at, updated_at`

// GetByUsername đọc user để so mật khẩu. Không tồn tại ⇒
// persistence.ErrInvestorNotFound — handler map thành 401 CHUNG (không lộ user
// có tồn tại không, chống enumeration theo tiền lệ 09-18).
func (r *PgInvestorAuthRepository) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	var u entity.User
	// `phone_number` và `two_factor_secret` NULLable trong schema nhưng entity khai
	// `string` (không `*string`) ⇒ quét thẳng là dòng không đọc được — đúng bẫy đã
	// ghi ở 09-25 ("cột NULLable + string ⇒ dòng không đọc được") và 09-26.
	// Làm theo đúng tiền lệ `scanContract`: quét qua `*string` rồi rút về zero value.
	var phone, tfa *string
	err := r.pool.QueryRow(ctx,
		`SELECT `+investorUserColumns+` FROM users WHERE username = $1`, username).
		Scan(&u.UserID, &u.Username, &u.PasswordHash, &u.Email, &phone,
			&u.Status, &u.FailedLoginCount, &tfa, &u.IsTwoFactorEnabled,
			&u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, persistence.ErrInvestorNotFound
	}
	if err != nil {
		return nil, err
	}
	if phone != nil {
		u.PhoneNumber = *phone
	}
	if tfa != nil {
		u.TwoFactorSecret = *tfa
	}
	return &u, nil
}

// TouchFailedLogin tăng đếm sai mật khẩu lên 1. Trả về số đếm mới để handler ghi
// log (không log mật khẩu — Rule #6).
func (r *PgInvestorAuthRepository) TouchFailedLogin(ctx context.Context, userID int64) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`UPDATE users SET failed_login_count = failed_login_count + 1, updated_at = now()
		  WHERE user_id = $1 RETURNING failed_login_count`, userID).Scan(&n)
	return n, err
}

// ResetFailedLogin đưa đếm sai về 0 sau một lần đăng nhập đúng.
func (r *PgInvestorAuthRepository) ResetFailedLogin(ctx context.Context, userID int64) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET failed_login_count = 0, updated_at = now() WHERE user_id = $1`, userID)
	return err
}

// UpsertSACTUser chèn user SACT lần đầu login, hoặc trả dòng đã có.
//
// Vì sao ON CONFLICT DO NOTHING + SELECT thay vì DO UPDATE: password_hash của
// tài khoản FCom trùng username PHẢI giữ nguyên (login FCom vẫn sống); email/
// phone bịa rỗng không được đè dữ liệu thật. Không có gì để update nên không
// update gì — "ghi đè" ở đây là no-op có chủ đích, không phải thiếu sót.
func (r *PgInvestorAuthRepository) UpsertSACTUser(ctx context.Context, username, email, phone string) (*entity.User, error) {
	// Email rỗng và `uq_users_email_lower` khi hàng SACT khác cùng để trống —
	// bịa email theo username (unique theo construction). Đặt tại Go vì dùng
	// `$1 ||` trong SQL làm PG deduce `$1` hai kiểu (text/varchar) → 42P08.
	if email == "" {
		email = username + "@sact.local"
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO users (username, password_hash, email, phone_number, status, failed_login_count)
		 VALUES ($1, 'SACT-EXTERNAL', $2, $3, 'ACTIVE', 0)
		 ON CONFLICT (username) DO NOTHING`,
		username, email, phone)
	if err != nil {
		return nil, err
	}
	return r.GetByUsername(ctx, username)
}

// UpsertSACTUserWithCredentials chèn hoặc cập nhật user SACT kèm credentials SACT.
func (r *PgInvestorAuthRepository) UpsertSACTUserWithCredentials(ctx context.Context, username, email, phone, sactAccessToken, sactRefreshToken string, sactTokenExpiry time.Time, sactAccountID string) (*entity.User, error) {
	if email == "" {
		email = username + "@sact.local"
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO users (username, password_hash, email, phone_number, status, failed_login_count, sact_access_token, sact_refresh_token, sact_token_expiry, sact_account_id)
		 VALUES ($1, 'SACT-EXTERNAL', $2, $3, 'ACTIVE', 0, $4, $5, $6, $7)
		 ON CONFLICT (username) DO UPDATE SET
			sact_access_token = EXCLUDED.sact_access_token,
			sact_refresh_token = EXCLUDED.sact_refresh_token,
			sact_token_expiry = EXCLUDED.sact_token_expiry,
			sact_account_id = EXCLUDED.sact_account_id,
			updated_at = now()`,
		username, email, phone, sactAccessToken, sactRefreshToken, sactTokenExpiry, sactAccountID)
	if err != nil {
		return nil, err
	}
	return r.GetByUsername(ctx, username)
}

// GetSACTCredentialsByUserID đọc token SACT đã persist của investor (07-36).
// Dòng/token thiếu ⇒ port.ErrSACTCredentialsNotFound — handler map thành 401
// "chưa login SACT" (không phải 500: đây là trạng thái, không phải lỗi hạ tầng).
func (r *PgInvestorAuthRepository) GetSACTCredentialsByUserID(ctx context.Context, userID int64) (*port.SACTCredentials, error) {
	var (
		username                string
		sactUsername            *string
		accessToken, refreshTok *string
		expiry                  *time.Time
		accountID               *string
	)
	err := r.pool.QueryRow(ctx,
		`SELECT username, sact_username, sact_access_token, sact_refresh_token,
		        sact_token_expiry, sact_account_id
		 FROM users WHERE user_id = $1`, userID).
		Scan(&username, &sactUsername, &accessToken, &refreshTok, &expiry, &accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, port.ErrSACTCredentialsNotFound
	}
	if err != nil {
		return nil, err
	}
	creds := &port.SACTCredentials{Username: username}
	if sactUsername != nil {
		creds.Username = *sactUsername
	}
	if accessToken != nil {
		creds.AccessToken = *accessToken
	}
	if refreshTok != nil {
		creds.RefreshToken = *refreshTok
	}
	if expiry != nil {
		creds.ExpiresAt = *expiry
	}
	if accountID != nil {
		creds.AccountID = *accountID
	}
	if creds.AccessToken == "" {
		return nil, port.ErrSACTCredentialsNotFound
	}
	return creds, nil
}

// SaveSACTTokens ghi đè cặp token SACT sau lazy-refresh (07-36). Chỉ chạm 3 cột
// SACT + `updated_at` — password_hash/dữ liệu FCom giữ nguyên.
func (r *PgInvestorAuthRepository) SaveSACTTokens(ctx context.Context, userID int64, accessToken, refreshToken string, expiry time.Time) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET sact_access_token = $2, sact_refresh_token = $3,
		        sact_token_expiry = $4, updated_at = now()
		 WHERE user_id = $1`,
		userID, accessToken, refreshToken, expiry)
	return err
}

// Create chèn một tài khoản mới và trả về user_id do DB sinh.
//
// `users.user_id` là cột GENERATED nên INSERT tay sẽ bị Postgres từ chối
// (SQLSTATE 428C9) — vì vậy KHÔNG nhận user_id đầu vào, luôn đọc lại bằng
// `RETURNING`. `status`/`failed_login_count` lấy giá trị caller truyền (thường là
// ACTIVE/0); `created_at`/`updated_at` để DB tự điền.
func (r *PgInvestorAuthRepository) Create(ctx context.Context, u *entity.User) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx,
		`INSERT INTO users (username, password_hash, email, phone_number, status, failed_login_count)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING user_id`,
		u.Username, u.PasswordHash, u.Email, u.PhoneNumber, u.Status, u.FailedLoginCount).Scan(&id)
	return id, err
}
