package entity_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/domain/entity"
)

func TestAuditLog_GenesisAndChainLinkage(t *testing.T) {
	actor1 := entity.AuditActor{
		UserID:    1001,
		Username:  "trader_alpha",
		Role:      "INVESTOR",
		ClientIP:  "192.168.1.100",
		UserAgent: "FComWebTrading/2.0",
	}
	action1 := entity.AuditAction{
		Operation:  "PLACE_ORDER",
		Resource:   "orders",
		ResourceID: "ORD-99881",
	}
	payload1 := map[string]any{
		"contract_code": "ZLEK25",
		"price":         "62.5000",
		"quantity":      5,
		"side":          "BUY",
	}

	// 1. Genesis Record (Bản ghi khởi tạo đầu tiên)
	log1, err := entity.NewAuditLog("UUID-AUD-001", "", actor1, action1, nil, payload1)
	require.NoError(t, err)
	assert.Equal(t, entity.GenesisHash, log1.PrevHash)
	assert.NotEmpty(t, log1.CurrentHash)

	// Xác thực tính toàn vẹn bản ghi 1
	valid, err := log1.VerifyIntegrity(entity.GenesisHash)
	require.NoError(t, err)
	assert.True(t, valid)

	// 2. Chắp nối bản ghi 2 (prev_hash = log1.CurrentHash)
	actor2 := entity.AuditActor{
		UserID:    9001,
		Username:  "risk_officer",
		Role:      "RISK_MANAGER",
		ClientIP:  "10.0.0.5",
		UserAgent: "InternalRiskRadar/1.0",
	}
	action2 := entity.AuditAction{
		Operation:  "APPROVE_MARGIN_LIMIT",
		Resource:   "sub_accounts",
		ResourceID: "045C000123-1",
	}
	log2, err := entity.NewAuditLog("UUID-AUD-002", log1.CurrentHash, actor2, action2, map[string]any{"margin": "100M"}, map[string]any{"margin": "200M"})
	require.NoError(t, err)
	assert.Equal(t, log1.CurrentHash, log2.PrevHash)

	// Xác thực liên kết chuỗi
	valid, err = log2.VerifyIntegrity(log1.CurrentHash)
	require.NoError(t, err)
	assert.True(t, valid)
}

func TestAuditLog_TamperDetection(t *testing.T) {
	actor := entity.AuditActor{
		UserID:   2001,
		Username: "teller_nguyen",
		Role:     "CASHIER",
		ClientIP: "10.1.1.20",
	}
	action := entity.AuditAction{
		Operation:  "DEPOSIT_TVKD",
		Resource:   "cash_transactions",
		ResourceID: "TX-55441",
	}
	originalPayload := map[string]any{
		"amount": "50000000.0000",
		"status": "COMPLETED",
	}

	log, err := entity.NewAuditLog("UUID-AUD-TAMPER", entity.GenesisHash, actor, action, nil, originalPayload)
	require.NoError(t, err)

	// Ban đầu toàn vẹn 100%
	valid, err := log.VerifyIntegrity(entity.GenesisHash)
	require.NoError(t, err)
	assert.True(t, valid)

	// TẤN CÔNG 1: Kẻ gian can thiệp chỉnh sửa số tiền sau giao dịch trong database
	log.AfterState = map[string]any{
		"amount": "500000000.0000", // Sửa thêm một số 0
		"status": "COMPLETED",
	}

	// Hệ thống kiểm toán phát hiện băm không khớp ngay lập tức
	valid, err = log.VerifyIntegrity(entity.GenesisHash)
	assert.False(t, valid)
	assert.ErrorIs(t, err, entity.ErrHashMismatch)

	// TẤN CÔNG 2: Kẻ gian sửa đổi liên kết prev_hash
	log.AfterState = originalPayload // Phục hồi payload
	log.PrevHash = "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"
	valid, err = log.VerifyIntegrity(entity.GenesisHash)
	assert.False(t, valid)
	assert.ErrorIs(t, err, entity.ErrInvalidPrevHash)
}
