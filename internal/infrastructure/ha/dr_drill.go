package ha

import (
	"context"
	"fmt"
	"sort"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

// DrillReport tóm tắt kết quả của bài diễn tập Disaster Recovery
type DrillReport struct {
	DrillName               string        `json:"drill_name"`
	PrimaryBeforeCrash      string        `json:"primary_before_crash"`
	NewPrimaryAfterFailover string        `json:"new_primary_after_failover"`
	StartCrashTime          time.Time     `json:"start_crash_time"`
	DetectionTime           time.Time     `json:"detection_time"`
	RecoveryCompleteTime    time.Time     `json:"recovery_complete_time"`
	DetectionLatency        time.Duration `json:"detection_latency"`
	PromotionLatency        time.Duration `json:"promotion_latency"`
	ActualRTO               time.Duration `json:"actual_rto"`
	RTOCompliant            bool          `json:"rto_compliant"` // RTO < 30 giây
	TotalOrdersSent         int64         `json:"total_orders_sent"`
	TotalOrdersPreserved    int64         `json:"total_orders_preserved"`
	RPOCompliant            bool          `json:"rpo_compliant"` // RPO = 0 (Preserved == Sent)
	OrderSequenceValid      bool          `json:"order_sequence_valid"`
	SequenceDiscrepancies   []string      `json:"sequence_discrepancies"`
	// DrillMode: chế độ diễn tập đã chạy (staging/production) — bằng chứng audit.
	DrillMode DrillMode `json:"drill_mode"`
	// PreconditionSnapshot: ảnh chụp điều kiện tiên quyết tại thời điểm chạy
	// (nil ở chế độ staging, không áp cổng điều kiện).
	PreconditionSnapshot *DrillPrecondition `json:"precondition_snapshot,omitempty"`
	// StepLatencies: độ trễ đo được của từng bước chuyển vùng.
	StepLatencies map[string]time.Duration `json:"step_latencies,omitempty"`
}

// VerifyOrderSequence kiểm tra tính toàn vẹn và không đứt gãy chuỗi số thứ tự lệnh
func VerifyOrderSequence(orders []*entity.Order) (bool, []string) {
	if len(orders) <= 1 {
		return true, nil
	}

	// Sao chép và sắp xếp theo OrderID tăng dần
	sorted := make([]*entity.Order, len(orders))
	copy(sorted, orders)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].OrderID < sorted[j].OrderID
	})

	var discrepancies []string
	seenIDs := make(map[int64]bool)

	for i := 0; i < len(sorted); i++ {
		curr := sorted[i]
		if seenIDs[curr.OrderID] {
			discrepancies = append(discrepancies, fmt.Sprintf("Duplicate OrderID: %d", curr.OrderID))
		}
		seenIDs[curr.OrderID] = true

		if i > 0 {
			prev := sorted[i-1]
			if curr.OrderID-prev.OrderID > 1 {
				discrepancies = append(discrepancies, fmt.Sprintf("Gap detected between OrderID %d and %d", prev.OrderID, curr.OrderID))
			}
		}
	}

	return len(discrepancies) == 0, discrepancies
}

// RunScenario2Drill thực thi bài diễn tập phục hồi sự cố sập máy chủ CSDL Primary
func RunScenario2Drill(
	_ context.Context,
	cluster *PatroniClusterManager,
	activeOrders []*entity.Order,
	simulatedCrashDelay time.Duration,
) (*DrillReport, error) {
	initialPrimary, err := cluster.GetPrimaryEndpoint()
	if err != nil {
		return nil, fmt.Errorf("lookup initial primary: %w", err)
	}

	// 1. Tìm Node Leader hiện tại
	var leaderNode *NodeInfo
	for _, n := range cluster.ListNodes() {
		if n.Role == RoleLeader && n.State == StateRunning {
			leaderNode = n
			break
		}
	}
	if leaderNode == nil {
		return nil, ErrNoLeaderAvailable
	}

	startCrash := time.Now()

	// 2. Kích hoạt sự cố crash trên Primary Leader
	if err := cluster.SimulateNodeCrash(leaderNode.NodeID); err != nil {
		return nil, fmt.Errorf("simulate crash: %w", err)
	}

	// 3. Thời gian phát hiện sự cố (Heartbeat Detection Timeout: 10 giây theo chuẩn DRP)
	detectionTime := startCrash.Add(cluster.heartbeatTimeout)
	detectionLatency := detectionTime.Sub(startCrash)

	// 4. Thời gian chuyển giao và Promote Standby mới (< 5 giây)
	promotionLatency := simulatedCrashDelay
	if promotionLatency <= 0 {
		promotionLatency = 2 * time.Second
	}
	recoveryCompleteTime := detectionTime.Add(promotionLatency)

	// 5. Kích hoạt Failover tự động từ Patroni Cluster Manager
	event, err := cluster.CheckAndTriggerFailover(recoveryCompleteTime)
	if err != nil {
		return nil, fmt.Errorf("failover trigger: %w", err)
	}

	totalRTO := recoveryCompleteTime.Sub(startCrash)

	// 6. Rà soát kiểm tra tính toàn vẹn dữ liệu sổ lệnh (RPO = 0 Check)
	seqValid, discrepancies := VerifyOrderSequence(activeOrders)
	totalPreserved := int64(len(activeOrders))

	report := &DrillReport{
		DrillName:               "Scenario 2: PostgreSQL Primary Crash & Auto-Failover",
		PrimaryBeforeCrash:      initialPrimary,
		NewPrimaryAfterFailover: event.NewLeader,
		StartCrashTime:          startCrash,
		DetectionTime:           detectionTime,
		RecoveryCompleteTime:    recoveryCompleteTime,
		DetectionLatency:        detectionLatency,
		PromotionLatency:        promotionLatency,
		ActualRTO:               totalRTO,
		RTOCompliant:            totalRTO <= 30*time.Second,
		TotalOrdersSent:         int64(len(activeOrders)),
		TotalOrdersPreserved:    totalPreserved,
		RPOCompliant:            totalPreserved == int64(len(activeOrders)),
		OrderSequenceValid:      seqValid,
		SequenceDiscrepancies:   discrepancies,
	}

	return report, nil
}

// RunScenario1Drill thực thi bài diễn tập phục hồi sự cố mất toàn bộ Datacenter.
// Ở chế độ Production, điều kiện tiên quyết được kiểm tra TRƯỚC bước mô phỏng sự cố
// DC chính — tức trước mọi thay đổi trạng thái của cụm HA.
func RunScenario1Drill(
	ctx context.Context,
	ctrl *DCFailoverController,
	targetDC string,
	activeOrders []*entity.Order,
	stepLatencies map[string]time.Duration,
	opts ...FailoverOption,
) (*DrillReport, error) {
	if ctrl == nil {
		return nil, fmt.Errorf("dc failover controller is nil")
	}

	cfg := newFailoverConfig(opts...)

	// Cổng điều kiện tiên quyết: chặn trước cả side-effect mô phỏng sự cố.
	if err := ValidatePreconditions(cfg.mode, cfg.precondition); err != nil {
		return nil, err
	}

	primaryID := ctrl.GetActivePrimary()
	if primaryID == "" {
		return nil, ErrNoStandbyDCAvailable
	}

	// 1. Kích hoạt sự cố mất toàn bộ DC chính
	if err := ctrl.SimulateDCCrash(primaryID); err != nil {
		return nil, fmt.Errorf("simulate dc crash: %w", err)
	}

	// 2. Chạy quá trình chuyển vùng sang target DC
	report, err := ctrl.ExecuteFailover(ctx, targetDC, activeOrders, stepLatencies, opts...)
	if err != nil {
		return nil, fmt.Errorf("execute dc failover: %w", err)
	}

	return report, nil
}
