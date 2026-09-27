package ha_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/ha"
)

// productionDrillOptions trả về bộ tuỳ chọn hợp lệ cho một vòng drill Production.
func productionDrillOptions(orders []*entity.Order) ha.ProductionDrillOptions {
	return ha.ProductionDrillOptions{
		TargetDC:     "DC-2-HCM",
		ActiveOrders: orders,
		Precondition: fullProductionPrecondition(),
		StepLatencies: map[string]time.Duration{
			"detection":        10 * time.Second,
			"dns_bgp_switch":   30 * time.Second,
			"db_promotion":     20 * time.Second,
			"ingress_redirect": 15 * time.Second,
			"engine_recovery":  10 * time.Second,
			"verification":     5 * time.Second,
		},
	}
}

// repairPrimary đưa DC về trạng thái primary khỏe để chạy được vòng tiếp theo
// trên CÙNG một controller — dùng để chứng minh abort không kẹt cụm HA.
func repairPrimary(t *testing.T, ctrl *ha.DCFailoverController, dcID string) {
	t.Helper()
	ctrl.RegisterSite(&ha.DCSiteInfo{
		DCID:          dcID,
		Name:          "Restored Primary",
		IsPrimary:     true,
		IsHealthy:     true,
		IngressVIP:    "10.100.1.10",
		DBEndpoint:    "10.100.1.20:5432",
		LastHeartbeat: time.Now(),
	})
}

// AC-1: thiếu điều kiện tiên quyết thì diễn tập Production bị từ chối TRƯỚC mọi
// side-effect — DC chính phải còn khỏe và vẫn là primary.
func TestRunProductionScenario1Drill_MissingPreconditionNoSideEffect(t *testing.T) {
	ctrl := newProductionDrillController()

	opts := productionDrillOptions(newDrillOrders(t, 10))
	opts.Precondition = ha.DrillPrecondition{} // chưa điều kiện nào đạt

	report, err := ha.RunProductionScenario1Drill(context.Background(), ctrl, opts)
	require.Error(t, err)
	assert.Nil(t, report)
	assert.ErrorIs(t, err, ha.ErrProductionPreconditionsNotMet)

	// Lỗi phải liệt kê đủ 6 điều kiện còn thiếu.
	for _, token := range []string{
		"maintenance_window", "outside_trading_hours", "approved_by",
		"rollback_ready", "wal_sync_within_sla", "ha_validated",
	} {
		assert.Contains(t, err.Error(), token)
	}

	// Không side-effect.
	site, siteErr := ctrl.GetSite("DC-1-HN")
	require.NoError(t, siteErr)
	assert.True(t, site.IsHealthy, "khong duoc ha DC chinh khi dien tap bi tu choi")
	assert.True(t, site.IsPrimary)
	assert.Equal(t, "DC-1-HN", ctrl.GetActivePrimary())
}

// Controller nil phải bị từ chối thay vì panic.
func TestRunProductionScenario1Drill_NilController(t *testing.T) {
	report, err := ha.RunProductionScenario1Drill(context.Background(), nil, productionDrillOptions(nil))
	require.Error(t, err)
	assert.Nil(t, report)
	assert.Contains(t, err.Error(), "controller is nil")
}

// AC-1/AC-2: đủ điều kiện -> chạy đủ 6 bước có SLA từng phần, RTO < 15 phút,
// RPO = 0, chuỗi lệnh liền mạch, không dừng, không split-brain.
func TestRunProductionScenario1Drill_HappyPathSixStepsEvidence(t *testing.T) {
	ctrl := newProductionDrillController()

	report, err := ha.RunProductionScenario1Drill(
		context.Background(), ctrl, productionDrillOptions(newDrillOrders(t, 50)))
	require.NoError(t, err)
	require.NotNil(t, report)

	// Chế độ + bằng chứng điều kiện (13-01).
	assert.Equal(t, ha.DrillModeProduction, report.DrillMode)
	require.NotNil(t, report.PreconditionSnapshot)
	assert.True(t, report.PreconditionSnapshot.MaintenanceWindow)
	assert.NotEmpty(t, report.PreconditionSnapshot.ApprovedBy)

	// Không dừng: 6 bước đều trong SLA, RPO = 0, không split-brain.
	assert.False(t, report.Aborted, "vong drill dat SLA khong duoc danh dau aborted")
	assert.Empty(t, report.AbortReason)
	assert.False(t, report.SplitBrainDetected)

	// Đủ 6 bước, đúng thứ tự, SLA từng phần lấy từ runbook §3.
	require.Len(t, report.Steps, 6)
	wantSteps := []struct {
		name    string
		latency time.Duration
		sla     time.Duration
	}{
		{"Fencing DC cũ", 10 * time.Second, 60 * time.Second},
		{"Network Switchover sang DR", 30 * time.Second, 45 * time.Second},
		{"DB Promotion (Patroni)", 20 * time.Second, 30 * time.Second},
		{"Application Activation (Ingress + Engine/FIX)", 25 * time.Second, 35 * time.Second},
		{"Data Integrity Verification (RPO = 0)", 5 * time.Second, 10 * time.Second},
		{"Confirmation & Market Notification", 0, 0},
	}
	var cumulative time.Duration
	for i, want := range wantSteps {
		step := report.Steps[i]
		assert.Equal(t, i+1, step.Number, "thu tu buoc sai o vi tri %d", i)
		assert.Equal(t, want.name, step.Name)
		assert.Equal(t, want.latency, step.Latency, "do tre buoc %d sai", step.Number)
		assert.Equal(t, want.sla, step.SLA, "SLA buoc %d sai", step.Number)
		assert.True(t, step.WithinSLA, "buoc %d vuot SLA", step.Number)
		cumulative += want.latency
		assert.Equal(t, report.StartCrashTime.Add(cumulative), step.CompletedAt,
			"moc thoi gian tich luy buoc %d sai", step.Number)
	}

	// RTO = tổng 6 bước và nằm trong SLA 15 phút (DRP §2.1).
	assert.Equal(t, 90*time.Second, report.ActualRTO)
	assert.Equal(t, cumulative, report.ActualRTO, "RTO phai bang tong do tre cac buoc")
	assert.Less(t, report.ActualRTO, ha.DefaultProductionRTOBudget)
	assert.True(t, report.RTOCompliant)

	// RPO = 0 và chuỗi lệnh liền mạch.
	assert.True(t, report.RPOCompliant)
	assert.Equal(t, int64(50), report.TotalOrdersSent)
	assert.Equal(t, report.TotalOrdersSent, report.TotalOrdersPreserved)
	assert.True(t, report.OrderSequenceValid)
	assert.Empty(t, report.SequenceDiscrepancies)

	// Trạng thái cụm HA sau chuyển vùng.
	assert.Equal(t, "DC-2-HCM", ctrl.GetActivePrimary())
	oldSite, siteErr := ctrl.GetSite("DC-1-HN")
	require.NoError(t, siteErr)
	assert.False(t, oldSite.IsPrimary, "DC cu phai bi gat primary")
	assert.False(t, oldSite.IsHealthy)
}

// AC-2: vượt SLA của một bước thì vòng drill bị đánh dấu dừng, nêu rõ bước,
// độ trễ và ngưỡng đã vượt — đồng thời bằng chứng bước vẫn được ghi lại.
func TestRunProductionScenario1Drill_StepSLABreachAborts(t *testing.T) {
	cases := []struct {
		name        string
		latencies   map[string]time.Duration
		stepSLAs    map[string]time.Duration
		wantStep    string
		wantLatency time.Duration
		wantSLA     time.Duration
	}{
		{
			name: "buoc 3 DB promotion qua SLA",
			latencies: map[string]time.Duration{
				"detection": 10 * time.Second, "dns_bgp_switch": 30 * time.Second,
				"db_promotion": 45 * time.Second, "ingress_redirect": 15 * time.Second,
				"engine_recovery": 10 * time.Second, "verification": 5 * time.Second,
			},
			wantStep: "DB Promotion (Patroni)", wantLatency: 45 * time.Second, wantSLA: 30 * time.Second,
		},
		{
			name: "buoc 4 application activation qua SLA",
			latencies: map[string]time.Duration{
				"detection": 10 * time.Second, "dns_bgp_switch": 30 * time.Second,
				"db_promotion": 20 * time.Second, "ingress_redirect": 25 * time.Second,
				"engine_recovery": 20 * time.Second, "verification": 5 * time.Second,
			},
			wantStep: "Application Activation (Ingress + Engine/FIX)", wantLatency: 45 * time.Second, wantSLA: 35 * time.Second,
		},
		{
			name: "SLA buoc 1 siet lai (tuy bien)",
			latencies: map[string]time.Duration{
				"detection": 10 * time.Second, "dns_bgp_switch": 30 * time.Second,
				"db_promotion": 20 * time.Second, "ingress_redirect": 15 * time.Second,
				"engine_recovery": 10 * time.Second, "verification": 5 * time.Second,
			},
			stepSLAs:    map[string]time.Duration{"Fencing DC cũ": 5 * time.Second},
			wantStep:    "Fencing DC cũ",
			wantLatency: 10 * time.Second, wantSLA: 5 * time.Second,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := newProductionDrillController()
			opts := productionDrillOptions(newDrillOrders(t, 20))
			opts.StepLatencies = tc.latencies
			opts.StepSLAs = tc.stepSLAs

			report, err := ha.RunProductionScenario1Drill(context.Background(), ctrl, opts)
			require.NoError(t, err, "vuot SLA la ket qua nghiem thu, khong phai loi he thong")
			require.NotNil(t, report)

			assert.True(t, report.Aborted, "vuot SLA buoc phai danh dau aborted")
			assert.Equal(t, tc.wantStep, report.AbortStep)
			assert.Contains(t, report.AbortReason, tc.wantLatency.String())
			assert.Contains(t, report.AbortReason, tc.wantSLA.String())

			// Bước vi phạm vẫn được ghi lại kèm SLA đã vượt.
			var breached *ha.ProductionDrillStep
			for i := range report.Steps {
				if report.Steps[i].Name == tc.wantStep {
					breached = &report.Steps[i]
				}
			}
			require.NotNil(t, breached, "phai tim thay buoc bi vuot SLA")
			assert.False(t, breached.WithinSLA)
			assert.Equal(t, tc.wantLatency, breached.Latency)
			assert.Equal(t, tc.wantSLA, breached.SLA)
		})
	}
}

// AC-2: xác minh RPO thất bại (gap chuỗi order_id) là tiêu chí DỪNG số 1 —
// không được tuyên bố RPO = 0.
func TestRunProductionScenario1Drill_SequenceGapAborts(t *testing.T) {
	ctrl := newProductionDrillController()

	// Bỏ mất order_id = 6 -> tạo gap giữa 5 và 7.
	orders := newDrillOrders(t, 10)
	orders = append(orders[:5], orders[6:]...)

	report, err := ha.RunProductionScenario1Drill(context.Background(), ctrl, productionDrillOptions(orders))
	require.NoError(t, err)
	require.NotNil(t, report)

	assert.True(t, report.Aborted)
	assert.Equal(t, "Data Integrity Verification (RPO = 0)", report.AbortStep)
	assert.Contains(t, report.AbortReason, "order_id")
	assert.False(t, report.OrderSequenceValid)
	assert.NotEmpty(t, report.SequenceDiscrepancies, "phai luu bang chung sai lech chuoi")
}

// AC-2: vượt ngân sách RTO tổng thì dừng, dù từng bước đều trong SLA.
func TestRunProductionScenario1Drill_RTOBudgetBreachAborts(t *testing.T) {
	ctrl := newProductionDrillController()

	opts := productionDrillOptions(newDrillOrders(t, 20))
	opts.RTOBudget = 30 * time.Second // 6 bước trong SLA nhưng tổng = 90s

	report, err := ha.RunProductionScenario1Drill(context.Background(), ctrl, opts)
	require.NoError(t, err)
	require.NotNil(t, report)

	assert.True(t, report.Aborted)
	assert.Empty(t, report.AbortStep, "vuot RTO tong khong gan vao mot buoc cu the")
	assert.Contains(t, report.AbortReason, "RTO")
	assert.Equal(t, 90*time.Second, report.ActualRTO)
	for _, step := range report.Steps {
		assert.True(t, step.WithinSLA, "buoc %d van trong SLA", step.Number)
	}
}

// AC-2: sau khi một vòng bị dừng, cụm HA KHÔNG bị kẹt — sửa nguyên nhân rồi chạy
// lại được ngay trên cùng controller.
func TestRunProductionScenario1Drill_AbortDoesNotLockController(t *testing.T) {
	ctx := context.Background()
	ctrl := newProductionDrillController()

	// Vòng 1: DB promotion quá SLA -> bị đánh dấu dừng.
	bad := productionDrillOptions(newDrillOrders(t, 10))
	bad.StepLatencies["db_promotion"] = 45 * time.Second

	first, err := ha.RunProductionScenario1Drill(ctx, ctrl, bad)
	require.NoError(t, err)
	require.NotNil(t, first)
	assert.True(t, first.Aborted)

	// Khôi phục DC chính rồi chạy lại: phải qua được (không kẹt inProgress).
	repairPrimary(t, ctrl, "DC-1-HN")

	second, err := ha.RunProductionScenario1Drill(ctx, ctrl, productionDrillOptions(newDrillOrders(t, 10)))
	require.NoError(t, err, "sau abort, controller phai chay lai duoc")
	require.NotNil(t, second)
	assert.False(t, second.Aborted, "vong lai voi SLA dat phai PASS")
	assert.True(t, second.RTOCompliant)
	assert.True(t, second.RPOCompliant)
}

// Bằng chứng JSON lưu hồ sơ (checklist mục G2): chế độ, snapshot điều kiện,
// độ trễ từng bước và 6 bước nghiệm thu đều phải xuất hiện khi marshal.
func TestRunProductionScenario1Drill_ReportJSONEvidence(t *testing.T) {
	ctrl := newProductionDrillController()

	report, err := ha.RunProductionScenario1Drill(
		context.Background(), ctrl, productionDrillOptions(newDrillOrders(t, 10)))
	require.NoError(t, err)

	raw, err := json.Marshal(report)
	require.NoError(t, err)
	payload := string(raw)

	for _, key := range []string{
		`"drill_mode":"production"`,
		`"precondition_snapshot"`,
		`"step_latencies"`,
		`"steps"`,
		`"aborted":false`,
		`"split_brain_detected":false`,
		`"rto_compliant":true`,
		`"rpo_compliant":true`,
		`"order_sequence_valid":true`,
	} {
		assert.Contains(t, payload, key)
	}

	// Không rò rỉ bí mật nào trong báo cáo (Rule #6): ApprovedBy là tên vai trò.
	assert.False(t, strings.Contains(strings.ToLower(payload), "password"), "bao cao khong duoc chua secret")
	assert.Contains(t, payload, "IC-SRE-Lead")

	// In payload khi chạy -v để lấy đúng bản JSON cần lưu hồ sơ (checklist G2).
	t.Logf("DrillReport production JSON = %s", payload)
}
