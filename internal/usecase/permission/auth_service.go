package permission

import (
	"context"
	"fmt"
	"strings"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

// Authenticate xác thực username + password cho đăng nhập Backoffice.
//
// Quy tắc lỗi (để handler map mã HTTP mà không đoán mò):
//   - "invalid request" → đầu vào thiếu (400)
//   - "invalid username or password" → user lạ HOẶC sai password, message
//     GIỐNG HỆT nhau để chống user enumeration (401)
//   - "account is not ACTIVE" → đúng password nhưng status khác ACTIVE (403)
//
// Thành công: cập nhật LastLoginAt rồi trả user (PasswordHash vẫn nằm trong
// entity nhưng response JSON đã có `json:"-"` nên không lọt ra ngoài).
func (s *PermissionService) Authenticate(ctx context.Context, username, password string) (*entity.BackofficeUser, error) {
	if strings.TrimSpace(username) == "" || password == "" {
		return nil, fmt.Errorf("invalid request: username and password are required")
	}

	user, err := s.repo.GetUserByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		// Cố ý che: không tiết lộ user có tồn tại không.
		return nil, fmt.Errorf("invalid username or password")
	}

	ok, err := s.passwordHasher.VerifyPassword(ctx, user.PasswordHash, password)
	if err != nil {
		return nil, fmt.Errorf("cannot verify password: %w", err)
	}
	if !ok {
		return nil, fmt.Errorf("invalid username or password")
	}

	if user.Status != entity.StatusActive {
		return nil, fmt.Errorf("account is not ACTIVE (status=%s)", user.Status)
	}

	now := time.Now().UTC()
	user.LastLoginAt = &now
	user.UpdatedAt = now
	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("cannot record login time: %w", err)
	}
	return user, nil
}
