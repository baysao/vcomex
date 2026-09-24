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

func TestMockS3WORMAdapter_ComplianceLockAndImmutableDelete(t *testing.T) {
	ctx := context.Background()
	worm := security.NewMockS3WORMAdapter("fcom-audit-worm-compliance")

	actor := entity.AuditActor{
		UserID:   1001,
		Username: "trader_demo",
		Role:     "INVESTOR",
		ClientIP: "1.2.3.4",
	}
	action := entity.AuditAction{
		Operation:  "PLACE_ORDER",
		Resource:   "orders",
		ResourceID: "ORD-001",
	}

	log1, err := entity.NewAuditLog("UUID-WORM-01", entity.GenesisHash, actor, action, nil, map[string]any{"price": "50.0"})
	require.NoError(t, err)

	log2, err := entity.NewAuditLog("UUID-WORM-02", log1.CurrentHash, actor, action, nil, map[string]any{"price": "51.0"})
	require.NoError(t, err)

	batch := []*entity.AuditLog{log1, log2}

	// 1. Tải lên S3 WORM Compliance Mode
	s3URI, err := worm.UploadAuditBatch(ctx, batch)
	require.NoError(t, err)
	assert.Contains(t, s3URI, "s3://fcom-audit-worm-compliance")

	// 2. Xác thực trạng thái Object Lock (Khóa 5 năm)
	locked, err := worm.VerifyObjectLock(ctx, s3URI)
	require.NoError(t, err)
	assert.True(t, locked)

	// 3. Hành vi xóa đối tượng BỊ TỪ CHỐI (Không ai có thể xóa kể cả root/admin)
	err = worm.DeleteObject(ctx, s3URI)
	assert.Error(t, err)
	assert.ErrorIs(t, err, security.ErrWORMObjectLocked)
}

// TestTC_SEC_003_AuditTrailIntegrity thực hiện kiểm thử an ninh TC_SEC_003:
// 1. Tạo chuỗi 100 bản ghi audit log liên tiếp
// 2. Xác thực tính toàn vẹn 100% của chuỗi SHA-256
// 3. Đóng gói lưu vào S3 WORM Storage
// 4. Giả lập kẻ gian sửa 1 bản ghi bất kỳ trong CSDL -> Báo động đỏ ngay lập tức
func TestTC_SEC_003_AuditTrailIntegrity(t *testing.T) {
	ctx := context.Background()
	auditRepo := inmemory.NewInMemoryAuditTrailRepository()
	chainSvc, err := security.NewHashChainService(auditRepo)
	require.NoError(t, err)

	wormStorage := security.NewMockS3WORMAdapter("fcom-audit-worm-compliance")

	// 1. Ghi 100 bản ghi audit log liên tiếp
	operations := []string{"PLACE_ORDER", "DEPOSIT_TVKD", "TRANSFER_MXV", "CANCEL_ORDER", "FORCE_CLOSE"}
	for i := 1; i <= 100; i++ {
		op := operations[i%len(operations)]
		actor := entity.AuditActor{
			UserID:    int64(2000 + (i % 10)),
			Username:  fmt.Sprintf("user_%d", i%10),
			Role:      "INVESTOR",
			ClientIP:  fmt.Sprintf("192.168.1.%d", i%255),
			UserAgent: "FComClient/1.0",
		}
		action := entity.AuditAction{
			Operation:  op,
			Resource:   "orders",
			ResourceID: fmt.Sprintf("RES-%06d", i),
		}
		before := map[string]any{"status": "PENDING"}
		after := map[string]any{"status": "COMPLETED", "seq": i}

		_, err := chainSvc.AppendLog(ctx, fmt.Sprintf("AUD-SEC-%06d", i), actor, action, before, after)
		require.NoError(t, err)
	}

	allLogs := auditRepo.GetAll()
	require.Len(t, allLogs, 100)

	// 2. Kiểm thử xác thực chuỗi băm 100 mắt xích toàn vẹn
	valid, brokenIndex, err := chainSvc.VerifyFullChain(allLogs)
	require.NoError(t, err)
	assert.True(t, valid, "Chuỗi 100 bản ghi phải toàn vẹn 100%")
	assert.Equal(t, -1, brokenIndex)

	// 3. Đóng gói và tải lên S3 WORM Compliance Mode
	s3URI, err := wormStorage.UploadAuditBatch(ctx, allLogs)
	require.NoError(t, err)
	locked, err := wormStorage.VerifyObjectLock(ctx, s3URI)
	require.NoError(t, err)
	assert.True(t, locked)

	// Cập nhật trạng thái WORM trong repository
	logIDs := make([]int64, len(allLogs))
	for i, l := range allLogs {
		logIDs[i] = l.LogID
	}
	require.NoError(t, auditRepo.MarkWORMUploaded(ctx, logIDs, s3URI))

	// 4. GIẢ LẬP TẤN CÔNG (CAN THIỆP SỬA DỮ LIỆU CSDL TẠI BẢN GHI THỨ 42)
	tamperedLogs := auditRepo.GetAll()
	targetTamperIndex := 41 // Bản ghi thứ 42 (0-indexed 41)
	tamperedLogs[targetTamperIndex].AfterState = map[string]any{
		"status": "COMPLETED",
		"seq":    999999, // Giá trị đã bị can thiệp
	}

	// 5. Chạy quét kiểm toán toàn trình: Phát hiện ngay lập tức vi phạm tại bản ghi thứ 42
	valid, brokenIndex, err = chainSvc.VerifyFullChain(tamperedLogs)
	assert.False(t, valid, "Hệ thống kiểm toán phải phát hiện dữ liệu đã bị can thiệp")
	assert.Equal(t, targetTamperIndex, brokenIndex, "Vị trí chỉ điểm vi phạm phải khớp chính xác với bản ghi thứ 42")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "payload tampered at index 41")
}
