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

// ---------------------------------------------------------------------------
// Phase 13-01: Production readiness — cổng điều kiện tiên quyết (precondition gate)
// ---------------------------------------------------------------------------

// newProductionDrillController dựng cụm HA 2 DC (Primary HN, DR HCM) cho diễn tập.
func newProductionDrillController() *ha.DCFailoverController {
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
	return ctrl
}

// fullProductionPrecondition trả về bộ điều kiện tiên quyết ĐẦY ĐỦ cho diễn tập Production.
func fullProductionPrecondition() ha.DrillPrecondition {
	return ha.DrillPrecondition{
		MaintenanceWindow:   true,
		OutsideTradingHours: true,
		ApprovedBy:          "IC-SRE-Lead",
		RollbackReady:       true,
		WALSyncWithinSLA:    true,
		HAValidated:         true,
	}
}

func newDrillOrders(t *testing.T, n int64) []*entity.Order {
	t.Helper()
	orders := make([]*entity.Order, 0, n)
	for i := int64(1); i <= n; i++ {
		ord, err := entity.NewOrder(
			i,
			fmt.Sprintf("CL-ORD-PROD-%04d", i),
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
	return orders
}

var prodStepLatencies = map[string]time.Duration{
	"detection":        10 * time.Second,
	"dns_bgp_switch":   30 * time.Second,
	"db_promotion":     20 * time.Second,
	"ingress_redirect": 15 * time.Second,
	"engine_recovery":  10 * time.Second,
	"verification":     5 * time.Second,
}

// AC-1: thiếu bất kỳ điều kiện tiên quyết nào ở chế độ Production đều bị chặn,
// lỗi nêu rõ điều kiện thiếu, và KHÔNG có side-effect nào lên cụm HA.
func TestRunScenario1Drill_ProductionGateRejectsMissingPrecondition(t *testing.T) {
	cases := []struct {
		name      string
		breakCond func(p *ha.DrillPrecondition)
		wantToken string
	}{
		{"thieu maintenance_window", func(p *ha.DrillPrecondition) { p.MaintenanceWindow = false }, "maintenance_window"},
		{"thieu outside_trading_hours", func(p *ha.DrillPrecondition) { p.OutsideTradingHours = false }, "outside_trading_hours"},
		{"thieu approved_by", func(p *ha.DrillPrecondition) { p.ApprovedBy = "" }, "approved_by"},
		{"thieu rollback_ready", func(p *ha.DrillPrecondition) { p.RollbackReady = false }, "rollback_ready"},
		{"thieu wal_sync_within_sla", func(p *ha.DrillPrecondition) { p.WALSyncWithinSLA = false }, "wal_sync_within_sla"},
		{"thieu ha_validated", func(p *ha.DrillPrecondition) { p.HAValidated = false }, "ha_validated"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			ctrl := newProductionDrillController()

			pre := fullProductionPrecondition()
			tc.breakCond(&pre)

			report, err := ha.RunScenario1Drill(ctx, ctrl, "DC-2-HCM", newDrillOrders(t, 10), prodStepLatencies,
				ha.WithDrillMode(ha.DrillModeProduction), ha.WithDrillPrecondition(pre))
			require.Error(t, err)
			assert.Nil(t, report)
			assert.ErrorIs(t, err, ha.ErrProductionPreconditionsNotMet)
			assert.Contains(t, err.Error(), tc.wantToken, "loi phai neu ro dieu kien bi thieu")

			// Không side-effect: DC chính phải còn khỏe và vẫn là primary.
			site, siteErr := ctrl.GetSite("DC-1-HN")
			require.NoError(t, siteErr)
			assert.True(t, site.IsHealthy, "khong duoc ha DC chinh khi dien tap bi tu choi")
			assert.True(t, site.IsPrimary)
			assert.Equal(t, "DC-1-HN", ctrl.GetActivePrimary(), "active primary khong duoc doi")
		})
	}
}

// Không truyền precondition ở chế độ Production: phải từ chối và liệt kê đủ 6 điều kiện.
func TestRunScenario1Drill_ProductionGateRequiresPrecondition(t *testing.T) {
	ctrl := newProductionDrillController()

	report, err := ha.RunScenario1Drill(context.Background(), ctrl, "DC-2-HCM", nil, nil,
		ha.WithDrillMode(ha.DrillModeProduction))
	require.Error(t, err)
	assert.Nil(t, report)
	assert.ErrorIs(t, err, ha.ErrProductionPreconditionsNotMet)

	for _, token := range []string{
		"maintenance_window", "outside_trading_hours", "approved_by",
		"rollback_ready", "wal_sync_within_sla", "ha_validated",
	} {
		assert.Contains(t, err.Error(), token)
	}

	site, siteErr := ctrl.GetSite("DC-1-HN")
	require.NoError(t, siteErr)
	assert.True(t, site.IsHealthy)
}

// Sau khi bị từ chối, sửa đủ điều kiện thì chạy được ngay (chứng minh cổng gate không
// kẹt trạng thái chuyển vùng trong controller).
func TestRunScenario1Drill_GateRejectionDoesNotLockController(t *testing.T) {
	ctx := context.Background()
	ctrl := newProductionDrillController()

	// Lần 1: thiếu điều kiện -> bị chặn.
	bad := fullProductionPrecondition()
	bad.WALSyncWithinSLA = false
	_, err := ha.RunScenario1Drill(ctx, ctrl, "DC-2-HCM", newDrillOrders(t, 10), prodStepLatencies,
		ha.WithDrillMode(ha.DrillModeProduction), ha.WithDrillPrecondition(bad))
	require.Error(t, err)
	assert.ErrorIs(t, err, ha.ErrProductionPreconditionsNotMet)

	// Lần 2: đủ điều kiện -> chạy thành công (không kẹt inProgress).
	report, err := ha.RunScenario1Drill(ctx, ctrl, "DC-2-HCM", newDrillOrders(t, 10), prodStepLatencies,
		ha.WithDrillMode(ha.DrillModeProduction), ha.WithDrillPrecondition(fullProductionPrecondition()))
	require.NoError(t, err)
	require.NotNil(t, report)
	assert.Equal(t, "DC-2-HCM", ctrl.GetActivePrimary())
}

// AC-2/AC-3: diễn tập Production đủ điều kiện chạy đủ 6 bước, RTO < 15 phút, RPO = 0,
// chuỗi lệnh liền mạch, và báo cáo mang bằng chứng (mode + snapshot + step latencies).
func TestRunScenario1Drill_ProductionWithAllPreconditions(t *testing.T) {
	ctx := context.Background()
	ctrl := newProductionDrillController()
	pre := fullProductionPrecondition()

	report, err := ha.RunScenario1Drill(ctx, ctrl, "DC-2-HCM", newDrillOrders(t, 50), prodStepLatencies,
		ha.WithDrillMode(ha.DrillModeProduction), ha.WithDrillPrecondition(pre))
	require.NoError(t, err)
	require.NotNil(t, report)

	// Chế độ + bằng chứng điều kiện tiên quyết
	assert.Equal(t, ha.DrillModeProduction, report.DrillMode)
	require.NotNil(t, report.PreconditionSnapshot)
	assert.Equal(t, pre, *report.PreconditionSnapshot)

	// RTO < 15 phút
	assert.True(t, report.RTOCompliant)
	assert.Less(t, report.ActualRTO, 15*time.Minute)
	assert.Equal(t, 90*time.Second, report.ActualRTO)

	// RPO = 0 và chuỗi lệnh liền mạch
	assert.True(t, report.RPOCompliant)
	assert.Equal(t, int64(50), report.TotalOrdersSent)
	assert.Equal(t, int64(50), report.TotalOrdersPreserved)
	assert.True(t, report.OrderSequenceValid)
	assert.Empty(t, report.SequenceDiscrepancies)

	// Bằng chứng độ trễ từng bước (tổng khớp PromotionLatency)
	require.NotNil(t, report.StepLatencies)
	for _, step := range []string{"detection", "dns_bgp_switch", "db_promotion", "ingress_redirect", "engine_recovery", "verification"} {
		assert.Contains(t, report.StepLatencies, step)
	}
	var promotionSum time.Duration
	for _, step := range []string{"dns_bgp_switch", "db_promotion", "ingress_redirect", "engine_recovery", "verification"} {
		promotionSum += report.StepLatencies[step]
	}
	assert.Equal(t, report.PromotionLatency, promotionSum)
}

// AC-2: hành vi staging mặc định của Phase 10-04 không đổi (không cổng gate, không snapshot).
func TestRunScenario1Drill_StagingDefaultSkipsGate(t *testing.T) {
	ctx := context.Background()
	ctrl := newProductionDrillController()

	report, err := ha.RunScenario1Drill(ctx, ctrl, "DC-2-HCM", newDrillOrders(t, 5), nil)
	require.NoError(t, err)
	require.NotNil(t, report)
	assert.Equal(t, ha.DrillModeStaging, report.DrillMode)
	assert.Nil(t, report.PreconditionSnapshot)
	assert.True(t, report.RTOCompliant)
	assert.True(t, report.RPOCompliant)
}

// Cổng gate cũng chặn ở tầng controller khi gọi trực tiếp ExecuteFailover (defense in depth).
func TestExecuteFailover_ProductionGateRejects(t *testing.T) {
	ctrl := newProductionDrillController()

	report, err := ctrl.ExecuteFailover(context.Background(), "DC-2-HCM", nil, nil,
		ha.WithDrillMode(ha.DrillModeProduction))
	require.Error(t, err)
	assert.Nil(t, report)
	assert.ErrorIs(t, err, ha.ErrProductionPreconditionsNotMet)
}

// Fail-safe: cụm không có primary đăng ký thì trả lỗi thay vì panic khi đọc IngressVIP.
func TestExecuteFailover_NoActivePrimaryReturnsError(t *testing.T) {
	ctrl := ha.NewDCFailoverController(10 * time.Second)
	ctrl.RegisterSite(&ha.DCSiteInfo{
		DCID:       "DC-2-HCM",
		IsPrimary:  false,
		IsHealthy:  true,
		IngressVIP: "10.200.1.10",
	})

	report, err := ctrl.ExecuteFailover(context.Background(), "DC-2-HCM", nil, nil)
	require.Error(t, err)
	assert.Nil(t, report)
	assert.ErrorIs(t, err, ha.ErrNoActivePrimary)
}
