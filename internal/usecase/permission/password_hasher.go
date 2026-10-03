package permission

import (
	"context"

	"golang.org/x/crypto/bcrypt"
)

// PasswordHasher tạo hash lưu DB. Tách interface để test có thể chích hasher
// giả mà không đụng bcrypt thật.
type PasswordHasher interface {
	HashPassword(ctx context.Context, password string) (string, error)
}

// BcryptPasswordHasher là triển khai mặc định cho DB thật.
type BcryptPasswordHasher struct {
	Cost int
}

// NewBcryptPasswordHasher chuẩn hoá cost <= 0 về bcrypt.DefaultCost.
func NewBcryptPasswordHasher(cost int) BcryptPasswordHasher {
	if cost <= 0 {
		cost = bcrypt.DefaultCost
	}
	return BcryptPasswordHasher{Cost: cost}
}

// HashPassword băm mật khẩu bằng bcrypt, không bao giờ trả chuỗi giả.
func (h BcryptPasswordHasher) HashPassword(_ context.Context, password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), h.Cost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// PermissionServiceOption cho phép chích hasher mà không đổi chữ ký gọi cũ.
type PermissionServiceOption func(*PermissionService)

// WithPasswordHasher thay hasher mặc định, chủ yếu cho test.
func WithPasswordHasher(hasher PasswordHasher) PermissionServiceOption {
	return func(s *PermissionService) {
		if hasher != nil {
			s.passwordHasher = hasher
		}
	}
}
