package risk

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// mockAlertNotifier ghi lại danh sách alert đã nhận
type mockAlertNotifier struct {
	mu     sync.Mutex
	alerts []*entity.RiskAlertEvent
}

func (m *mockAlertNotifier) SendRiskAlert(ctx context.Context, alert *entity.RiskAlertEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.alerts = append(m.alerts, alert)
	return nil
}

func (m *mockAlertNotifier) getAlerts() []*entity.RiskAlertEvent {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]*entity.RiskAlertEvent, len(m.alerts))
	copy(result, m.alerts)
	return result
}

// mockAuditTrailRepo ghi lại audit log
type mockAuditTrailRepo struct {
	mu   sync.Mutex
	logs []*entity.AuditLog
}

func (m *mockAuditTrailRepo) Append(ctx context.Context, log *entity.AuditLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = append(m.logs, log)
	return nil
}
func (m *mockAuditTrailRepo) GetLatestLog(ctx context.Context) (*entity.AuditLog, error) {
	return nil, nil
}
func (m *mockAuditTrailRepo) GetLogsByResource(ctx context.Context, res, resID string, limit int) ([]*entity.AuditLog, error) {
	return nil, nil
}
func (m *mockAuditTrailRepo) GetPendingWORMBatch(ctx context.Context, limit int) ([]*entity.AuditLog, error) {
	return nil, nil
}
func (m *mockAuditTrailRepo) MarkWORMUploaded(ctx context.Context, logIDs []int64, s3URI string) error {
	return nil
}

// GetChain thêm ở 09-28 khi `port.AuditTrailRepository` yêu cầu đọc cả chuỗi.
func (m *mockAuditTrailRepo) GetChain(ctx context.Context, limit int) ([]*entity.AuditLog, error) {
	return nil, nil
}

func TestAlertDispatcher_DispatchCallMargin(t *testing.T) {
	ctx := context.Background()
	notifier := &mockAlertNotifier{}
	auditRepo := &mockAuditTrailRepo{}
	dispatcher := NewAlertDispatcher(notifier, auditRepo, 100*time.Millisecond)

	evalResult := &entity.MarginEvaluationResult{
		SubAccountNo: "0001001",
		Equity: entity.AccountEquity{
			SubAccountNo:              "0001001",
			TotalEquityVND:            decimal.NewFromInt(75000000),
			TotalMaintenanceMarginVND: decimal.NewFromInt(100000000),
		},
		MarginRatio: decimal.NewFromInt(75),
		Status:      entity.MarginStatusCallMargin,
	}

	// 1. Lần đầu vi phạm -> phải phát cảnh báo
	event, err := dispatcher.DispatchCallMarginAlert(ctx, "0001001", evalResult)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if event == nil {
		t.Fatalf("expected alert event, got nil")
	}
	if len(event.ChannelsSent) != 4 {
		t.Errorf("expected 4 channels, got %d", len(event.ChannelsSent))
	}
	if len(notifier.getAlerts()) != 1 {
		t.Fatalf("expected 1 alert sent to notifier, got %d", len(notifier.getAlerts()))
	}
	if len(auditRepo.logs) != 1 {
		t.Errorf("expected 1 audit log, got %d", len(auditRepo.logs))
	}

	// 2. Gọi lại ngay lập tức (trong cooldown 100ms) -> phải bị chặn chống spam
	event2, err := dispatcher.DispatchCallMarginAlert(ctx, "0001001", evalResult)
	if err != nil {
		t.Fatalf("unexpected error on 2nd call: %v", err)
	}
	if event2 != nil {
		t.Errorf("expected nil due to cooldown, got %+v", event2)
	}
	if len(notifier.getAlerts()) != 1 {
		t.Errorf("expected notifier count to remain 1, got %d", len(notifier.getAlerts()))
	}

	// 3. Đợi hết cooldown -> phải cho phép gửi lại
	time.Sleep(120 * time.Millisecond)
	event3, err := dispatcher.DispatchCallMarginAlert(ctx, "0001001", evalResult)
	if err != nil {
		t.Fatalf("unexpected error on 3rd call: %v", err)
	}
	if event3 == nil {
		t.Fatalf("expected alert after cooldown expired, got nil")
	}
	if len(notifier.getAlerts()) != 2 {
		t.Errorf("expected 2 alerts sent in total, got %d", len(notifier.getAlerts()))
	}
}

func TestAlertDispatcher_SafeStateResetsCooldown(t *testing.T) {
	ctx := context.Background()
	notifier := &mockAlertNotifier{}
	dispatcher := NewAlertDispatcher(notifier, nil, 10*time.Minute)

	warningResult := &entity.MarginEvaluationResult{
		SubAccountNo: "0002002",
		MarginRatio:  decimal.NewFromInt(78),
		Status:       entity.MarginStatusCallMargin,
	}

	safeResult := &entity.MarginEvaluationResult{
		SubAccountNo: "0002002",
		MarginRatio:  decimal.NewFromInt(110),
		Status:       entity.MarginStatusSafe,
	}

	// Phát cảnh báo lần 1
	_, _ = dispatcher.DispatchCallMarginAlert(ctx, "0002002", warningResult)
	if len(notifier.getAlerts()) != 1 {
		t.Fatalf("expected 1 alert, got %d", len(notifier.getAlerts()))
	}

	// Tài khoản an toàn trở lại (SAFE)
	_, _ = dispatcher.DispatchCallMarginAlert(ctx, "0002002", safeResult)

	// Lập tức vi phạm lại -> Phải phát cảnh báo mới ngay vì cooldown đã được reset
	_, _ = dispatcher.DispatchCallMarginAlert(ctx, "0002002", warningResult)
	if len(notifier.getAlerts()) != 2 {
		t.Errorf("expected cooldown reset allowing immediate second alert, got %d", len(notifier.getAlerts()))
	}
}
