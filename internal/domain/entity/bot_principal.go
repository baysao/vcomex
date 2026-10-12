package entity

import (
	"errors"
	"strings"
	"time"
)

// BotScopeTrade là scope duy nhất của principal bot (16-01, U2 = service account).
// Không bao giờ mở rộng sang withdraw/admin — thêm scope mới phải qua migration + review.
const BotScopeTrade = "trade"

// BotPrincipal là danh tính headless cho bot (không password, token do server cấp,
// thu hồi một lệnh qua RevokedAt). Gắn đúng 1 sub_account để guard không cần
// tra ownership investor (tránh lớp policy thứ hai).
type BotPrincipal struct {
	PrincipalID  string
	Name         string
	Scopes       string
	SubAccountNo string
	RevokedAt    *time.Time
	CreatedAt    time.Time
}

var ErrBotPrincipalInvalid = errors.New("bot principal invalid")

// NewBotPrincipal khởi tạo principal trade-only. Tên rỗng / sub rỗng / scope lạ ⇒ lỗi.
func NewBotPrincipal(principalID, name, subAccountNo string) (*BotPrincipal, error) {
	if strings.TrimSpace(principalID) == "" || strings.TrimSpace(name) == "" || strings.TrimSpace(subAccountNo) == "" {
		return nil, ErrBotPrincipalInvalid
	}
	return &BotPrincipal{
		PrincipalID:  principalID,
		Name:         strings.TrimSpace(name),
		Scopes:       BotScopeTrade,
		SubAccountNo: strings.TrimSpace(subAccountNo),
		CreatedAt:    time.Now().UTC(),
	}, nil
}

// IsRevoked cho biết principal đã bị thu hồi (token của nó phải chết ngay).
func (b *BotPrincipal) IsRevoked() bool {
	return b.RevokedAt != nil && !b.RevokedAt.IsZero()
}

// Revoke đánh dấu thu hồi. Gọi 2 lần vẫn revoked (idempotent trạng thái).
func (b *BotPrincipal) Revoke() {
	now := time.Now().UTC()
	b.RevokedAt = &now
}
