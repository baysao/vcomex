package security

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

var (
	ErrWORMObjectLocked = errors.New("WORM compliance lock active: object cannot be overwritten or deleted during legal retention")
	ErrObjectNotFound   = errors.New("WORM object not found in storage")
)

// WORMObject đại diện cho một đối tượng lưu trữ S3 tuân thủ chế độ Object Lock Compliance Mode
type WORMObject struct {
	S3URI           string
	ContentSHA256   string
	PayloadBytes    []byte
	ObjectLockMode  string    // "COMPLIANCE"
	RetainUntilDate time.Time // Thời điểm hết hạn khóa (Now + 5 năm)
	CreatedAt       time.Time
}

// MockS3WORMAdapter cài đặt port.WORMStoragePort mô phỏng AWS S3 Object Lock Compliance Mode
type MockS3WORMAdapter struct {
	mu      sync.RWMutex
	bucket  string
	objects map[string]*WORMObject
}

var _ port.WORMStoragePort = (*MockS3WORMAdapter)(nil)

// NewMockS3WORMAdapter khởi tạo WORM Adapter với tên bucket
func NewMockS3WORMAdapter(bucket string) *MockS3WORMAdapter {
	if bucket == "" {
		bucket = "fcom-audit-worm-compliance"
	}
	return &MockS3WORMAdapter{
		bucket:  bucket,
		objects: make(map[string]*WORMObject),
	}
}

// UploadAuditBatch tải lên một lô bản ghi audit log và áp dụng Object Lock Compliance Mode 5 năm
func (w *MockS3WORMAdapter) UploadAuditBatch(ctx context.Context, batch []*entity.AuditLog) (string, error) {
	if len(batch) == 0 {
		return "", errors.New("cannot upload empty audit batch")
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	now := time.Now().UTC()
	retentionPeriod := now.AddDate(5, 0, 0) // Quy chuẩn pháp lý 5 năm

	dataBytes, err := json.Marshal(batch)
	if err != nil {
		return "", fmt.Errorf("marshal audit batch: %w", err)
	}

	hash := sha256.Sum256(dataBytes)
	contentHash := hex.EncodeToString(hash[:])

	// Đặt đường dẫn theo cấu trúc phân vùng thời gian S3
	firstUUID := batch[0].AuditUUID
	s3URI := fmt.Sprintf("s3://%s/year=%d/month=%02d/batch-%s.json",
		w.bucket, now.Year(), int(now.Month()), firstUUID)

	w.objects[s3URI] = &WORMObject{
		S3URI:           s3URI,
		ContentSHA256:   contentHash,
		PayloadBytes:    dataBytes,
		ObjectLockMode:  "COMPLIANCE",
		RetainUntilDate: retentionPeriod,
		CreatedAt:       now,
	}

	return s3URI, nil
}

// VerifyObjectLock kiểm tra đối tượng S3 có được bảo vệ bởi khóa pháp lý Compliance Mode hay không
func (w *MockS3WORMAdapter) VerifyObjectLock(ctx context.Context, s3URI string) (bool, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	obj, exists := w.objects[s3URI]
	if !exists {
		return false, ErrObjectNotFound
	}

	now := time.Now().UTC()
	if obj.ObjectLockMode == "COMPLIANCE" && now.Before(obj.RetainUntilDate) {
		return true, nil
	}

	return false, nil
}

// DeleteObject mô phỏng hành vi xóa đối tượng: Bắt buộc bị từ chối nếu còn trong thời hạn khóa Compliance
func (w *MockS3WORMAdapter) DeleteObject(ctx context.Context, s3URI string) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	obj, exists := w.objects[s3URI]
	if !exists {
		return ErrObjectNotFound
	}

	now := time.Now().UTC()
	if obj.ObjectLockMode == "COMPLIANCE" && now.Before(obj.RetainUntilDate) {
		return fmt.Errorf("%w: retain until %s", ErrWORMObjectLocked, obj.RetainUntilDate.Format(time.RFC3339))
	}

	delete(w.objects, s3URI)
	return nil
}
