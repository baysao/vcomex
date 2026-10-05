package port

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

// KMSPort định nghĩa Driven Port cho dịch vụ quản lý khóa và mã hóa phong bì (Envelope Encryption)
type KMSPort interface {
	EncryptField(ctx context.Context, plaintext []byte) (ciphertext []byte, keyVersion int, err error)
	DecryptField(ctx context.Context, ciphertext []byte, keyVersion int) ([]byte, error)
	RotateMasterKey(ctx context.Context) (newVersion int, err error)
	ActiveKeyVersion(ctx context.Context) int
}

// AuditTrailRepository định nghĩa Driven Port lưu trữ và truy vấn chuỗi băm kiểm toán bất biến
type AuditTrailRepository interface {
	Append(ctx context.Context, log *entity.AuditLog) error
	GetLatestLog(ctx context.Context) (*entity.AuditLog, error)
	GetLogsByResource(ctx context.Context, resource, resourceID string, limit int) ([]*entity.AuditLog, error)
	GetPendingWORMBatch(ctx context.Context, limit int) ([]*entity.AuditLog, error)
	MarkWORMUploaded(ctx context.Context, logIDs []int64, s3URI string) error
	// GetChain trả chuỗi băm **theo đúng thứ tự mắt xích** (cũ → mới).
	//
	// Thêm ở 09-28 vì hai nhu cầu đều không đáp ứng được bằng method có sẵn:
	//  1. Màn RBAC & Audit Trail cần **danh sách tất cả** bản ghi — port cũ chỉ
	//     có `GetLogsByResource` (bắt buộc biết trước resource + id).
	//  2. `HashChainService.VerifyFullChain` chỉ xác thực được trên **toàn chuỗi
	//     liên tục**; đọc một đoạn rời rạc sẽ báo "broken link" giả.
	//
	// `limit <= 0` ⇒ không giới hạn. Thứ tự là **cũ trước** — ngược với
	// `GetLogsByResource` (mới trước), vì đây là thứ tự kiểm toán.
	GetChain(ctx context.Context, limit int) ([]*entity.AuditLog, error)
}

// WORMStoragePort định nghĩa Driven Port tương tác AWS S3 Object Lock (Compliance Mode 5 năm)
type WORMStoragePort interface {
	UploadAuditBatch(ctx context.Context, batch []*entity.AuditLog) (s3URI string, err error)
	VerifyObjectLock(ctx context.Context, s3URI string) (bool, error)
}
