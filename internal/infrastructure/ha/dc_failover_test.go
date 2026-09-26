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

func TestExecuteScenario1Drill_FullDCFailover(t *testing.T) {
	ctx := context.Background()
	ctrl := ha.NewDCFailoverController(10 * time.Second)

	now := time.Now()
	ctrl.RegisterSite(&ha.DCSiteInfo{
		DCID:          "DC-1-HN",
		Name:          "Primary Datacenter Hanoi",
		IsPrimary:     true,
		IsHealthy:     true,
		IngressVIP:    "10.100.1.10",
		DBEndpoint:    "10.100.1.20:5432",
		LastHeartbeat: now,
	})
	ctrl.RegisterSite(&ha.DCSiteInfo{
		DCID:          "DC-2-HCM",
		Name:          "Disaster Recovery Datacenter HCM",
		IsPrimary:     false,
		IsHealthy:     true,
		IngressVIP:    "10.200.1.10",
		DBEndpoint:    "10.200.1.20:5432",
		LastHeartbeat: now,
	})

	var orders []*entity.Order
	for i := int64(1); i <= 50; i++ {
		ord, err := entity.NewOrder(
			i,
			fmt.Sprintf("CL-ORD-SC1-%04d", i),
			"045C000123-1",
			"ZCEZ24",
			entity.SideBuy,
			entity.OrderTypeLO,
			decimal.NewFromInt(1400),
			1,
		)
		require.NoError(t, err)
		orders = append(orders, ord)
	}

	report, err := ha.RunScenario1Drill(ctx, ctrl, "DC-2-HCM", orders, map[string]time.Duration{
		"detection":        10 * time.Second,
		"dns_bgp_switch":   30 * time.Second,
		"db_promotion":     20 * time.Second,
		"ingress_redirect": 15 * time.Second,
		"engine_recovery":  10 * time.Second,
		"verification":     5 * time.Second,
	})
	require.NoError(t, err)
	require.NotNil(t, report)

	// Kiểm tra RTO < 15 phút (thực tế 90s << 900s)
	assert.True(t, report.RTOCompliant)
	assert.Less(t, report.ActualRTO, 15*time.Minute)
	assert.Equal(t, 10*time.Second, report.DetectionLatency)
	assert.Equal(t, 80*time.Second, report.PromotionLatency)
	assert.Equal(t, 90*time.Second, report.ActualRTO)

	// Kiểm tra RPO = 0
	assert.True(t, report.RPOCompliant)
	assert.Equal(t, int64(50), report.TotalOrdersSent)
	assert.Equal(t, int64(50), report.TotalOrdersPreserved)

	// Kiểm tra tính hợp lệ của chuỗi lệnh
	assert.True(t, report.OrderSequenceValid)
	assert.Empty(t, report.SequenceDiscrepancies)

	// Kiểm tra Site mới là DC-2-HCM
	assert.Equal(t, "10.200.1.10", report.NewPrimaryAfterFailover)
	assert.Equal(t, "DC-2-HCM", ctrl.GetActivePrimary())
}

func TestDCFailoverController_Errors(t *testing.T) {
	ctx := context.Background()
	ctrl := ha.NewDCFailoverController(10 * time.Second)

	// Chưa có site
	_, err := ha.RunScenario1Drill(ctx, ctrl, "DC-2-HCM", nil, nil)
	assert.Error(t, err)

	// Thêm 1 site
	ctrl.RegisterSite(&ha.DCSiteInfo{
		DCID:      "DC-1-HN",
		IsPrimary: true,
		IsHealthy: true,
	})

	// Target không tồn tại
	_, err = ha.RunScenario1Drill(ctx, ctrl, "DC-UNKNOWN", nil, nil)
	assert.Error(t, err)
}
