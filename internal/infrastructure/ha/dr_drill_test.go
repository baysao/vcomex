package ha_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/ha"
)

func TestExecuteScenario2Drill_RTO_RPO(t *testing.T) {
	ctx := context.Background()
	cluster := ha.NewPatroniClusterManager("fcom-db-cluster", 10*time.Second)

	now := time.Now()
	cluster.RegisterNode(&ha.NodeInfo{
		NodeID:        "db-prod-01",
		DC:            "DC-1-HN",
		Role:          ha.RoleLeader,
		Endpoint:      "10.100.1.21:5432",
		LSN:           200100,
		State:         ha.StateRunning,
		LastHeartbeat: now,
	})
	cluster.RegisterNode(&ha.NodeInfo{
		NodeID:        "db-prod-02",
		DC:            "DC-1-HN",
		Role:          ha.RoleSyncStandby,
		Endpoint:      "10.100.1.22:5432",
		LSN:           200100,
		State:         ha.StateRunning,
		LastHeartbeat: now,
	})
	cluster.RegisterNode(&ha.NodeInfo{
		NodeID:        "db-dr-01",
		DC:            "DC-2-HCM",
		Role:          ha.RoleStandby,
		Endpoint:      "10.200.1.21:5432",
		LSN:           200050,
		State:         ha.StateRunning,
		LastHeartbeat: now,
	})

	// Giả lập 100 lệnh giao dịch liên tục đang lưu trong CSDL trước thời điểm sự cố
	var activeOrders []*entity.Order
	for i := int64(1); i <= 100; i++ {
		ord, err := entity.NewOrder(
			i,
			fmt.Sprintf("CL-ORD-%04d", i),
			"045C000123-1",
			"ZCEZ24",
			entity.SideBuy,
			entity.OrderTypeLO,
			decimal.NewFromFloat(1400.00),
			1,
		)
		require.NoError(t, err)
		activeOrders = append(activeOrders, ord)
	}

	// Thực thi kịch bản Diễn tập DR Scenario 2 (Độ trễ promotion mô phỏng: 3.5 giây)
	report, err := ha.RunScenario2Drill(ctx, cluster, activeOrders, 3500*time.Millisecond)
	require.NoError(t, err)
	require.NotNil(t, report)

	// 1. Kiểm tra RTO < 30 giây (Thực tế: 10s timeout + 3.5s promotion = 13.5s)
	assert.True(t, report.RTOCompliant)
	assert.Less(t, report.ActualRTO, 30*time.Second)
	assert.Equal(t, 10*time.Second, report.DetectionLatency)
	assert.Equal(t, 3500*time.Millisecond, report.PromotionLatency)

	// 2. Kiểm tra RPO = 0 (Không thất thoát lệnh nào)
	assert.True(t, report.RPOCompliant)
	assert.Equal(t, int64(100), report.TotalOrdersSent)
	assert.Equal(t, int64(100), report.TotalOrdersPreserved)

	// 3. Kiểm tra tính liên tục của chuỗi Order Sequence
	assert.True(t, report.OrderSequenceValid)
	assert.Empty(t, report.SequenceDiscrepancies)

	// 4. Kiểm tra Standby được Promote thành Leader mới là db-prod-02
	assert.Equal(t, "db-prod-02", report.NewPrimaryAfterFailover)
	newEndpoint, err := cluster.GetPrimaryEndpoint()
	require.NoError(t, err)
	assert.Equal(t, "10.100.1.22:5432", newEndpoint)
}

func TestVerifyOrderSequence_Discrepancies(t *testing.T) {
	// Trường hợp mảng rỗng hoặc 1 phần tử
	valid, disc := ha.VerifyOrderSequence(nil)
	assert.True(t, valid)
	assert.Empty(t, disc)

	ord1, _ := entity.NewOrder(1, "ORD-1", "SUB-1", "ZCE", entity.SideBuy, entity.OrderTypeLO, decimal.NewFromInt(10), 1)
	ord2, _ := entity.NewOrder(2, "ORD-2", "SUB-1", "ZCE", entity.SideBuy, entity.OrderTypeLO, decimal.NewFromInt(10), 1)
	ord5, _ := entity.NewOrder(5, "ORD-5", "SUB-1", "ZCE", entity.SideBuy, entity.OrderTypeLO, decimal.NewFromInt(10), 1)

	// Kiểm tra chuỗi bị đứt quãng (Gap) giữa 2 và 5
	valid, disc = ha.VerifyOrderSequence([]*entity.Order{ord1, ord2, ord5})
	assert.False(t, valid)
	assert.Len(t, disc, 1)
	assert.Contains(t, disc[0], "Gap detected between OrderID 2 and 5")

	// Kiểm tra trùng lặp OrderID (Duplicate)
	ord2Dup, _ := entity.NewOrder(2, "ORD-2-DUP", "SUB-1", "ZCE", entity.SideBuy, entity.OrderTypeLO, decimal.NewFromInt(10), 1)
	valid, disc = ha.VerifyOrderSequence([]*entity.Order{ord1, ord2, ord2Dup})
	assert.False(t, valid)
	assert.Contains(t, disc[0], "Duplicate OrderID: 2")
}

func TestRunScenario2Drill_NoLeaderError(t *testing.T) {
	ctx := context.Background()
	emptyCluster := ha.NewPatroniClusterManager("empty-cluster", 10*time.Second)

	_, err := ha.RunScenario2Drill(ctx, emptyCluster, nil, 0)
	assert.Error(t, err)
}
