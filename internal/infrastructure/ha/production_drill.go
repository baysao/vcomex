package ha

import (
	"context"
	"fmt"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

// DefaultProductionRTOBudget là ngân sách RTO cho diễn tập Production
// (DRP §2.1: RTO < 15 phút).
const DefaultProductionRTOBudget = 15 * time.Minute

// productionStepSpec mô tả một bước của quy trình 6 bước (DRP §3.1): ánh xạ sang
// khoá độ trễ mà ExecuteFailover đo, kèm SLA từng phần lấy từ
// production_dr_runbook.md §3.
type productionStepSpec struct {
	Number      int
	Name        string
	LatencyKeys []string
	SLA         time.Duration
}

// productionDrillSteps là quy trình chuyển vùng Production theo 6 bước.
// Bước 6 nằm NGOÀI cửa sổ RTO (RTO kết thúc khi bước 5 xác minh xong) nên không
// có SLA.
var productionDrillSteps = []productionStepSpec{
	{Number: 1, Name: "Fencing DC cũ", LatencyKeys: []string{"detection"}, SLA: 60 * time.Second},
	{Number: 2, Name: "Network Switchover sang DR", LatencyKeys: []string{"dns_bgp_switch"}, SLA: 45 * time.Second},
	{Number: 3, Name: "DB Promotion (Patroni)", LatencyKeys: []string{"db_promotion"}, SLA: 30 * time.Second},
	{Number: 4, Name: "Application Activation (Ingress + Engine/FIX)", LatencyKeys: []string{"ingress_redirect", "engine_recovery"}, SLA: 35 * time.Second},
	{Number: 5, Name: "Data Integrity Verification (RPO = 0)", LatencyKeys: []string{"verification"}, SLA: 10 * time.Second},
	{Number: 6, Name: "Confirmation & Market Notification", LatencyKeys: nil, SLA: 0},
}

// ProductionDrillStep là bằng chứng một bước trong quy trình: độ trễ đo được,
// ngưỡng SLA áp dụng, kết quả so ngưỡng và mốc thời gian tích luỹ từ lúc mất DC.
type ProductionDrillStep struct {
	Number      int           `json:"number"`
	Name        string        `json:"name"`
	LatencyKeys []string      `json:"latency_keys,omitempty"`
	Latency     time.Duration `json:"latency"`
	SLA         time.Duration `json:"sla"`
	WithinSLA   bool          `json:"within_sla"`
	CompletedAt time.Time     `json:"completed_at"`
}

// ProductionDrillOptions cấu hình một vòng diễn tập Scenario 1 ở chế độ Production.
type ProductionDrillOptions struct {
	// TargetDC: DC đích tiếp nhận traffic sau chuyển vùng.
	TargetDC string
	// ActiveOrders: sổ lệnh active tại thời điểm mất DC — nền tảng bằng chứng RPO = 0.
	ActiveOrders []*entity.Order
	// Precondition: bộ 6 điều kiện tiên quyết; thiếu bất kỳ điều kiện nào thì
	// diễn tập bị từ chối trước mọi side-effect.
	Precondition DrillPrecondition
	// StepLatencies: độ trễ từng bước (nil = dùng giá trị mặc định trong
	// ExecuteFailover). Cho phép luyện tập kịch bản thời gian khác nhau mà
	// không phải sửa code.
	StepLatencies map[string]time.Duration
	// StepSLAs: SLA tùy biến theo TÊN bước (nil = SLA mặc định của runbook).
	StepSLAs map[string]time.Duration
	// RTOBudget: ngân sách RTO tổng (mặc định DefaultProductionRTOBudget).
	RTOBudget time.Duration
}

// ProductionDrillReport là bằng chứng nghiệm thu của một vòng diễn tập Production.
// Nhúng DrillReport chung (vốn đã dùng cho staging ở Phase 10-04) nên các trường
// JSON được phẳng hoá, không phải định nghĩa lại logic lõi.
type ProductionDrillReport struct {
	*DrillReport
	// Steps: bằng chứng 6 bước theo thứ tự thực thi.
	Steps []ProductionDrillStep `json:"steps"`
	// Aborted: vòng diễn tập vi phạm tiêu chí DỪNG (runbook §4) — KHÔNG được
	// tuyên bố PASS khi Aborted = true.
	Aborted bool `json:"aborted"`
	// AbortStep: bước phát sinh lý do dừng (rỗng nếu lỗi ở mức toàn cục).
	AbortStep string `json:"abort_step,omitempty"`
	// AbortReason: lý do dừng bằng tiếng Việt, nêu rõ số đo và ngưỡng đã vượt.
	AbortReason string `json:"abort_reason,omitempty"`
	// SplitBrainDetected: DC cũ vẫn là primary hoặc vẫn healthy sau chuyển vùng.
	SplitBrainDetected bool `json:"split_brain_detected"`
}

// RunProductionScenario1Drill là ĐIỂM VÀO DUY NHẤT cho diễn tập Production
// Scenario 1 (Full DC Failover).
//
// Hàm bọc RunScenario1Drill của Phase 10-04 (không nhân bản logic chuyển vùng)
// và bổ sung phần nghiệm thu của chế độ Production:
//
//  1. Cổng điều kiện tiên quyết (13-01) chạy TRƯỚC mô phỏng sự cố DC — thiếu điều
//     kiện thì trả lỗi và không để lại side-effect nào.
//  2. Tách độ trễ đo được thành 6 bước kèm SLA từng phần và mốc thời gian tích luỹ.
//  3. Kiểm tra tiêu chí DỪNG của runbook §4 và ghi kết quả vào Aborted/AbortReason.
//
// Vòng chạy vẫn trả về báo cáo (kèm error = nil) khi vi phạm tiêu chí DỪNG, để lưu
// giữ đủ bằng chứng để phân tích; chỉ lỗi hệ thống mới trả error.
func RunProductionScenario1Drill(
	ctx context.Context,
	ctrl *DCFailoverController,
	opts ProductionDrillOptions,
) (*ProductionDrillReport, error) {
	if ctrl == nil {
		return nil, fmt.Errorf("dc failover controller is nil")
	}
	if opts.RTOBudget <= 0 {
		opts.RTOBudget = DefaultProductionRTOBudget
	}

	// Ghi lại DC chính TRƯỚC khi chuyển vùng: sau đó controller đã đổi primary nên
	// không tra ngược được từ report.
	oldPrimaryID := ctrl.GetActivePrimary()

	// Cổng điều kiện tiên quyết nằm trong RunScenario1Drill, trước SimulateDCCrash.
	report, err := RunScenario1Drill(
		ctx, ctrl, opts.TargetDC, opts.ActiveOrders, opts.StepLatencies,
		WithDrillMode(DrillModeProduction), WithDrillPrecondition(opts.Precondition),
	)
	if err != nil {
		return nil, err
	}

	prod := &ProductionDrillReport{DrillReport: report}
	prod.Steps = buildProductionDrillSteps(report, opts.StepSLAs)
	prod.SplitBrainDetected = detectSplitBrain(ctrl, oldPrimaryID)
	prod.Aborted, prod.AbortStep, prod.AbortReason = evaluateAbortCriteria(prod, opts.RTOBudget)
	return prod, nil
}

// buildProductionDrillSteps dựng bằng chứng 6 bước từ độ trễ đã đo, áp SLA mặc
// định của runbook hoặc SLA tùy biến theo tên bước.
func buildProductionDrillSteps(report *DrillReport, stepSLAs map[string]time.Duration) []ProductionDrillStep {
	steps := make([]ProductionDrillStep, 0, len(productionDrillSteps))
	var cumulative time.Duration

	for _, spec := range productionDrillSteps {
		var latency time.Duration
		for _, key := range spec.LatencyKeys {
			latency += report.StepLatencies[key]
		}

		sla := spec.SLA
		if override, ok := stepSLAs[spec.Name]; ok {
			sla = override
		}

		cumulative += latency
		steps = append(steps, ProductionDrillStep{
			Number:      spec.Number,
			Name:        spec.Name,
			LatencyKeys: spec.LatencyKeys,
			Latency:     latency,
			SLA:         sla,
			// SLA <= 0 nghĩa là bước không có ngưỡng (bước 6) — không cảnh báo giả.
			WithinSLA:   sla <= 0 || latency <= sla,
			CompletedAt: report.StartCrashTime.Add(cumulative),
		})
	}
	return steps
}

// detectSplitBrain phát hiện DC cũ vẫn là primary hoặc vẫn healthy sau khi đã
// chuyển vùng — hai DC cùng ghi, vi phạm runbook §4 mục 3.
func detectSplitBrain(ctrl *DCFailoverController, oldPrimaryID string) bool {
	if oldPrimaryID == "" {
		return false
	}
	site, err := ctrl.GetSite(oldPrimaryID)
	if err != nil || site == nil {
		return false
	}
	return site.IsPrimary || site.IsHealthy
}

// evaluateAbortCriteria áp dụng tiêu chí DỪNG của runbook §4 theo thứ tự ưu tiên
// vận hành: mất dữ liệu (RPO) → split-brain → SLA từng bước → ngân sách RTO tổng.
// Trả về (aborted, step, reason) cho vi phạm ĐẦU TIÊN, vì đó mới là nguyên nhân
// cần xử lý trước (ví dụ báo tên bước chậm thay vì chỉ báo tổng RTO vượt).
func evaluateAbortCriteria(rep *ProductionDrillReport, rtoBudget time.Duration) (aborted bool, step, reason string) {
	// 1. Xác minh RPO thất bại — dữ liệu lệnh có thể đã mất, không được mở cổng giao dịch.
	if !rep.RPOCompliant {
		return true, stepName(5), fmt.Sprintf(
			"RPO > 0: %d lệnh gửi nhưng chỉ %d lệnh còn lại sau chuyển vùng",
			rep.TotalOrdersSent, rep.TotalOrdersPreserved)
	}
	if !rep.OrderSequenceValid {
		return true, stepName(5), fmt.Sprintf(
			"chuỗi order_id không liền mạch: %d sai lệch (%v)",
			len(rep.SequenceDiscrepancies), rep.SequenceDiscrepancies)
	}

	// 2. Split-brain — DC cũ vẫn ghi được, phải ưu tiên fencing.
	if rep.SplitBrainDetected {
		return true, stepName(1), "phát hiện split-brain: DC cũ vẫn là primary hoặc vẫn healthy sau chuyển vùng"
	}

	// 3. SLA từng phần — chẩn đoán cụ thể hơn tổng RTO.
	for _, s := range rep.Steps {
		if !s.WithinSLA {
			return true, s.Name, fmt.Sprintf(
				"bước %d (%s) mất %s > SLA %s", s.Number, s.Name, s.Latency, s.SLA)
		}
	}

	// 4. Ngân sách RTO tổng (lưới an toàn cuối cùng).
	if rep.ActualRTO > rtoBudget {
		return true, "", fmt.Sprintf("RTO vượt ngân sách: %s > %s", rep.ActualRTO, rtoBudget)
	}

	return false, "", ""
}

// stepName trả về tên bước theo số thứ tự (dùng cho lý do dừng).
func stepName(number int) string {
	for _, spec := range productionDrillSteps {
		if spec.Number == number {
			return spec.Name
		}
	}
	return ""
}
