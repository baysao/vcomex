package security

import (
	"context"
	"fmt"
	"sync"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// HashChainService quản lý việc xâu chuỗi băm mật mã và kiểm toán tính bất biến
type HashChainService struct {
	mu         sync.RWMutex
	auditRepo  port.AuditTrailRepository
	latestHash string
}

// NewHashChainService khởi tạo service với repository và đồng bộ latestHash từ CSDL
func NewHashChainService(auditRepo port.AuditTrailRepository) (*HashChainService, error) {
	svc := &HashChainService{
		auditRepo:  auditRepo,
		latestHash: entity.GenesisHash,
	}

	if auditRepo != nil {
		latest, err := auditRepo.GetLatestLog(context.Background())
		if err == nil && latest != nil {
			svc.latestHash = latest.CurrentHash
		}
	}

	return svc, nil
}

// AppendLog thêm một bản ghi kiểm toán mới vào chuỗi với SHA-256 Hash Chain
func (s *HashChainService) AppendLog(
	ctx context.Context,
	auditUUID string,
	actor entity.AuditActor,
	action entity.AuditAction,
	beforeState any,
	afterState any,
) (*entity.AuditLog, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	prevHash := s.latestHash

	log, err := entity.NewAuditLog(auditUUID, prevHash, actor, action, beforeState, afterState)
	if err != nil {
		return nil, fmt.Errorf("create audit log entity: %w", err)
	}

	if s.auditRepo != nil {
		if err := s.auditRepo.Append(ctx, log); err != nil {
			return nil, fmt.Errorf("persist audit log to repository: %w", err)
		}
	}

	// Cập nhật đỉnh chuỗi băm
	s.latestHash = log.CurrentHash

	return log, nil
}

// LatestHash trả về giá trị băm hiện tại của đỉnh chuỗi
func (s *HashChainService) LatestHash() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.latestHash
}

// VerifyFullChain kiểm tra toàn vẹn toán học của toàn bộ danh sách bản ghi kiểm toán
// Trả về: (hợp lệ hay không, vị trí bản ghi vi phạm nếu có, lỗi chi tiết)
func (s *HashChainService) VerifyFullChain(logs []*entity.AuditLog) (bool, int, error) {
	if len(logs) == 0 {
		return true, -1, nil
	}

	// 1. Kiểm tra bản ghi đầu tiên phải trỏ về Genesis Hash
	firstLog := logs[0]
	if firstLog.PrevHash != entity.GenesisHash {
		return false, 0, fmt.Errorf("%w: first record must link to genesis hash", entity.ErrInvalidPrevHash)
	}
	if valid, err := firstLog.VerifyIntegrity(entity.GenesisHash); !valid {
		return false, 0, fmt.Errorf("first record tampered: %w", err)
	}

	// 2. Duyệt tuần tự kiểm tra từng mắt xích trong chuỗi
	for i := 1; i < len(logs); i++ {
		prevLog := logs[i-1]
		currLog := logs[i]

		// Kiểm tra liên kết hash chain
		if currLog.PrevHash != prevLog.CurrentHash {
			return false, i, fmt.Errorf("broken chain link at index %d: expected prev_hash %s, got %s",
				i, prevLog.CurrentHash, currLog.PrevHash)
		}

		// Kiểm tra tính toàn vẹn của nội dung bản ghi
		if valid, err := currLog.VerifyIntegrity(prevLog.CurrentHash); !valid {
			return false, i, fmt.Errorf("payload tampered at index %d: %w", i, err)
		}
	}

	return true, -1, nil
}
