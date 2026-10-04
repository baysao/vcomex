package persistence

import (
	"context"
	"time"
)

// TokenRevocationStore là denylist tối thiểu cho token phiên đã logout.
// Chỉ lưu hash (không bao giờ token thô). Cả hai backend (Postgres cho DB
// mode, in-memory cho dev/test) cùng thỏa để main.go wire đồng nhất.
type TokenRevocationStore interface {
	// Revoke ghi nhận token đã chết tới thời điểm expiresAt (upsert theo hash).
	Revoke(ctx context.Context, tokenHash string, expiresAt time.Time) error
	// IsRevoked true khi hash tồn tại VÀ chưa hết hạn. Hết hạn coi như
	// không revoke (để purge lazy dọn sau), vì token đó đã chết tự nhiên.
	IsRevoked(ctx context.Context, tokenHash string) (bool, error)
	// PurgeExpired xóa các bản ghi đã hết hạn. Gọi lazy, lỗi được log và bỏ qua.
	PurgeExpired(ctx context.Context) error
}
