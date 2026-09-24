package security_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
)

func TestHashChainService_ContinuousChaining(t *testing.T) {
	ctx := context.Background()
	repo := inmemory.NewInMemoryAuditTrailRepository()
	chainSvc, err := security.NewHashChainService(repo)
	require.NoError(t, err)

	// Tạo 10 bản ghi audit liên tiếp
	var createdLogs []*entity.AuditLog
	for i := 1; i <= 10; i++ {
		actor := entity.AuditActor{
			UserID:   int64(1000 + i),
			Username: fmt.Sprintf("trader_%d", i),
			Role:     "INVESTOR",
			ClientIP: "192.168.1.1",
		}
		action := entity.AuditAction{
			Operation:  "PLACE_ORDER",
			Resource:   "orders",
			ResourceID: fmt.Sprintf("ORD-%05d", i),
		}
		payload := map[string]any{
			"quantity": i * 2,
			"price":    "50.0000",
		}

		log, err := chainSvc.AppendLog(ctx, fmt.Sprintf("UUID-%05d", i), actor, action, nil, payload)
		require.NoError(t, err)
		createdLogs = append(createdLogs, log)
	}

	assert.Len(t, createdLogs, 10)

	// Kiểm tra tính toàn vẹn 100% của chuỗi 10 bản ghi
	valid, brokenIndex, err := chainSvc.VerifyFullChain(createdLogs)
	require.NoError(t, err)
	assert.True(t, valid)
	assert.Equal(t, -1, brokenIndex)

	// Kiểm tra đỉnh chuỗi băm
	assert.Equal(t, createdLogs[9].CurrentHash, chainSvc.LatestHash())
}

func TestHashChainService_TamperDetectionAtExactIndex(t *testing.T) {
	ctx := context.Background()
	repo := inmemory.NewInMemoryAuditTrailRepository()
	chainSvc, err := security.NewHashChainService(repo)
	require.NoError(t, err)

	var createdLogs []*entity.AuditLog
	for i := 1; i <= 10; i++ {
		actor := entity.AuditActor{
			UserID:   int64(i),
			Username: fmt.Sprintf("user_%d", i),
			Role:     "INVESTOR",
			ClientIP: "10.0.0.1",
		}
		action := entity.AuditAction{
			Operation:  "DEPOSIT",
			Resource:   "cash_transactions",
			ResourceID: fmt.Sprintf("TX-%d", i),
		}
		log, err := chainSvc.AppendLog(ctx, fmt.Sprintf("UUID-%d", i), actor, action, nil, map[string]any{"balance": i * 1000})
		require.NoError(t, err)
		createdLogs = append(createdLogs, log)
	}

	// Kịch bản Tấn công 1: Sửa đổi payload tại bản ghi thứ 5 (index 4)
	tamperedLogs := make([]*entity.AuditLog, len(createdLogs))
	for i, l := range createdLogs {
		copyLog := *l
		tamperedLogs[i] = &copyLog
	}

	// Sửa dữ liệu bản ghi thứ 5
	tamperedLogs[4].AfterState = map[string]any{"balance": 99999999}

	valid, brokenIndex, err := chainSvc.VerifyFullChain(tamperedLogs)
	assert.False(t, valid)
	assert.Equal(t, 4, brokenIndex, "Hệ thống kiểm toán phải chỉ điểm chính xác vị trí bị can thiệp tại index 4")
	assert.Error(t, err)

	// Kịch bản Tấn công 2: Xóa bản ghi thứ 3 (index 2) làm đứt chuỗi liên kết
	deletedLogs := append([]*entity.AuditLog{}, createdLogs[:2]...)
	deletedLogs = append(deletedLogs, createdLogs[3:]...)

	valid, brokenIndex, err = chainSvc.VerifyFullChain(deletedLogs)
	assert.False(t, valid)
	assert.Equal(t, 2, brokenIndex, "Phát hiện đứt gãy liên kết chuỗi tại index 2 nơi bản ghi bị xóa")
	assert.Error(t, err)
}
