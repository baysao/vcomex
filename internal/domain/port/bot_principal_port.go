package port

import (
	"context"
	"errors"

	"fcom-trading-platform/internal/domain/entity"
)

// ErrBotPrincipalNotFound dùng chung cho "không có" — handler gộp với revoked
// thành một mã 403 (chống enumeration, cùng mẫu investor guard).
var ErrBotPrincipalNotFound = errors.New("bot principal: not found")

// ErrBotPrincipalExists cho trùng id/name — Save không bao giờ ghi đè.
var ErrBotPrincipalExists = errors.New("bot principal: already exists")

// BotPrincipalRepository là driven port cho danh tính bot (16-01 AC-1).
type BotPrincipalRepository interface {
	// Save tạo principal mới (trùng principal_id/name ⇒ lỗi, không ghi đè).
	Save(ctx context.Context, p *entity.BotPrincipal) error
	// FindByID trả principal theo id; không có ⇒ ErrBotPrincipalNotFound.
	FindByID(ctx context.Context, principalID string) (*entity.BotPrincipal, error)
	// Revoke đánh dấu thu hồi (idempotent, không có ⇒ lỗi như FindByID).
	Revoke(ctx context.Context, principalID string) error
}
