package entity

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const (
	// GenesisHash biểu diễn giá trị băm khởi tạo cho bản ghi kiểm toán đầu tiên
	GenesisHash = "0000000000000000000000000000000000000000000000000000000000000000"

	WORMStatusPendingUpload = "PENDING_UPLOAD"
	WORMStatusUploaded      = "UPLOADED"
	WORMStatusLocked        = "LOCKED"
)

var (
	ErrHashMismatch      = errors.New("audit log hash mismatch: record has been tampered with")
	ErrInvalidPrevHash   = errors.New("invalid previous hash link in audit chain")
	ErrMissingAuditActor = errors.New("audit log actor information is incomplete")
)

// AuditActor đại diện cho chủ thể thực thi hành động
type AuditActor struct {
	UserID    int64  `json:"user_id"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	ClientIP  string `json:"client_ip"`
	UserAgent string `json:"user_agent,omitempty"`
}

// AuditAction đại diện cho thao tác trên tài nguyên
type AuditAction struct {
	Operation  string `json:"operation"`   // PLACE_ORDER, CANCEL_ORDER, DEPOSIT, WITHDRAW, FORCE_CLOSE
	Resource   string `json:"resource"`    // orders, cash_transactions, sub_accounts
	ResourceID string `json:"resource_id"` // Khóa định danh của tài nguyên
}

// AuditLog đại diện cho bản ghi kiểm toán mật mã với liên kết băm bất biến (Hash Chain)
type AuditLog struct {
	LogID              int64       `db:"log_id" json:"log_id"`
	AuditUUID          string      `db:"audit_uuid" json:"audit_uuid"`
	Timestamp          time.Time   `db:"timestamp" json:"timestamp"`
	Actor              AuditActor  `json:"actor"`
	Action             AuditAction `json:"action"`
	BeforeState        any         `db:"before_state" json:"before_state,omitempty"`
	AfterState         any         `db:"after_state" json:"after_state,omitempty"`
	PrevHash           string      `db:"prev_hash" json:"prev_hash"`
	CurrentHash        string      `db:"current_hash" json:"current_hash"`
	WORMStatus         string      `db:"worm_status" json:"worm_status"`
	WORMS3URI          *string     `db:"worm_s3_uri" json:"worm_s3_uri,omitempty"`
	WORMRetentionUntil time.Time   `db:"worm_retention_until" json:"worm_retention_until"`
	CreatedAt          time.Time   `db:"created_at" json:"created_at"`
}

// canonicalPayload cấu trúc dùng riêng để tính chuỗi băm chuẩn tắc (Deterministic Hash)
type canonicalPayload struct {
	AuditUUID   string      `json:"audit_uuid"`
	Timestamp   string      `json:"timestamp"`
	PrevHash    string      `json:"prev_hash"`
	Actor       AuditActor  `json:"actor"`
	Action      AuditAction `json:"action"`
	BeforeState any         `json:"before_state"`
	AfterState  any         `json:"after_state"`
}

// NewAuditLog khởi tạo bản ghi kiểm toán mới và tự động tính toán SHA-256 Hash Chain
func NewAuditLog(
	auditUUID string,
	prevHash string,
	actor AuditActor,
	action AuditAction,
	beforeState any,
	afterState any,
) (*AuditLog, error) {
	if auditUUID == "" {
		return nil, errors.New("audit UUID is required")
	}
	if prevHash == "" {
		prevHash = GenesisHash
	}
	if actor.Username == "" || actor.Role == "" || actor.ClientIP == "" {
		return nil, ErrMissingAuditActor
	}
	if action.Operation == "" || action.Resource == "" || action.ResourceID == "" {
		return nil, errors.New("audit action fields are required")
	}

	// PHẢI cắt còn **microsecond** trước khi băm.
	//
	// `time.Now()` trả nanosecond, còn `TIMESTAMPTZ` của PostgreSQL chỉ lưu
	// microsecond. `CalculateHash` băm trên `Timestamp.Format(RFC3339Nano)`, nên
	// bản ghi lưu xong đọc lại sẽ có chuỗi thời gian khác ⇒ hash tính lại lệch ⇒
	// `VerifyIntegrity` báo "tampered" trên **bản ghi chưa từng bị sửa**. Lỗi này
	// vô hình khi chỉ chạy RAM (không đi qua DB); chỉ lộ khi lưu PostgreSQL
	// (phát hiện 09-28 khi làm `PgAuditTrailRepository`).
	//
	// Nguyên tắc: **chỉ băm những gì lưu trữ còn giữ được.** Cắt trước khi băm
	// còn sửa được; để adapter tự cắt lúc ghi thì hash đã tính trên giá trị khác.
	now := time.Now().UTC().Truncate(time.Microsecond)
	retentionUntil := now.AddDate(5, 0, 0) // Lưu trữ 5 năm theo quy chuẩn pháp lý

	log := &AuditLog{
		AuditUUID:          auditUUID,
		Timestamp:          now,
		Actor:              actor,
		Action:             action,
		BeforeState:        beforeState,
		AfterState:         afterState,
		PrevHash:           prevHash,
		WORMStatus:         WORMStatusPendingUpload,
		WORMRetentionUntil: retentionUntil,
		CreatedAt:          now,
	}

	// Tính toán giá trị băm hiện tại
	currentHash, err := log.CalculateHash()
	if err != nil {
		return nil, fmt.Errorf("calculate audit hash: %w", err)
	}
	log.CurrentHash = currentHash

	return log, nil
}

// CalculateHash tính toán giá trị băm SHA-256 dựa trên toàn bộ thuộc tính bất biến của bản ghi
func (a *AuditLog) CalculateHash() (string, error) {
	payload := canonicalPayload{
		AuditUUID:   a.AuditUUID,
		Timestamp:   a.Timestamp.Format(time.RFC3339Nano),
		PrevHash:    a.PrevHash,
		Actor:       a.Actor,
		Action:      a.Action,
		BeforeState: a.BeforeState,
		AfterState:  a.AfterState,
	}

	canonicalBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal canonical audit payload: %w", err)
	}

	hash := sha256.Sum256(canonicalBytes)
	return hex.EncodeToString(hash[:]), nil
}

// VerifyIntegrity xác thực tính toàn vẹn của bản ghi đối chiếu với prev_hash của bản ghi liền trước
func (a *AuditLog) VerifyIntegrity(expectedPrevHash string) (bool, error) {
	if expectedPrevHash != "" && a.PrevHash != expectedPrevHash {
		return false, fmt.Errorf("%w: expected %s, got %s", ErrInvalidPrevHash, expectedPrevHash, a.PrevHash)
	}

	recalculatedHash, err := a.CalculateHash()
	if err != nil {
		return false, fmt.Errorf("recalculate hash: %w", err)
	}

	if recalculatedHash != a.CurrentHash {
		return false, fmt.Errorf("%w: stored=%s, recalculated=%s", ErrHashMismatch, a.CurrentHash, recalculatedHash)
	}

	return true, nil
}
