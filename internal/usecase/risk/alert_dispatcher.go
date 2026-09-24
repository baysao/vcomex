package risk

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// AlertDispatcher điều phối gửi thông báo cảnh báo ký quỹ đa kênh với cơ chế chống spam (Cooldown/Deduplication)
type AlertDispatcher struct {
	notifier         port.AlertNotifierPort
	auditRepo        port.AuditTrailRepository
	cooldownDuration time.Duration
	mu               sync.RWMutex
	lastAlerts       map[string]time.Time // key: subAccountNo:status -> time
}

// NewAlertDispatcher khởi tạo AlertDispatcher
func NewAlertDispatcher(
	notifier port.AlertNotifierPort,
	auditRepo port.AuditTrailRepository,
	cooldownDuration time.Duration,
) *AlertDispatcher {
	if cooldownDuration <= 0 {
		cooldownDuration = 5 * time.Minute
	}
	return &AlertDispatcher{
		notifier:         notifier,
		auditRepo:        auditRepo,
		cooldownDuration: cooldownDuration,
		lastAlerts:       make(map[string]time.Time),
	}
}

// DispatchCallMarginAlert phân tích kết quả đánh giá ký quỹ và gửi thông báo đa kênh nếu vi phạm
func (d *AlertDispatcher) DispatchCallMarginAlert(
	ctx context.Context,
	subAccountNo string,
	result *entity.MarginEvaluationResult,
) (*entity.RiskAlertEvent, error) {
	if result == nil {
		return nil, fmt.Errorf("margin evaluation result is nil")
	}

	// Nếu tài khoản ở mức SAFE, xóa cooldown để sẵn sàng kích hoạt lại khi có biến động mới
	if result.Status == entity.MarginStatusSafe {
		d.ResetCooldown(subAccountNo)
		return nil, nil
	}

	// Chỉ phát cảnh báo khi trạng thái là WARNING, CALL_MARGIN hoặc FORCE_CLOSE
	if result.Status != entity.MarginStatusCallMargin &&
		result.Status != entity.MarginStatusWarning &&
		result.Status != entity.MarginStatusForceClose {
		return nil, nil
	}

	key := fmt.Sprintf("%s:%s", subAccountNo, result.Status)

	d.mu.Lock()
	lastSent, exists := d.lastAlerts[key]
	if exists && time.Since(lastSent) < d.cooldownDuration {
		d.mu.Unlock()
		// Đang trong thời gian cooldown, không spam tin nhắn tới khách hàng
		return nil, nil
	}
	d.lastAlerts[key] = time.Now()
	d.mu.Unlock()

	msg := fmt.Sprintf(
		"CẢNH BÁO KÝ QUỸ: Tiểu khoản %s có Tỷ lệ Ký quỹ %s%%, dưới mức an toàn. Vui lòng bổ sung ký quỹ để tránh bị cưỡng chế đóng vị thế.",
		subAccountNo,
		result.MarginRatio.StringFixed(2),
	)

	event := &entity.RiskAlertEvent{
		AlertID:      fmt.Sprintf("ALT-%s-%d", subAccountNo, time.Now().UnixNano()),
		SubAccountNo: subAccountNo,
		Status:       result.Status,
		MarginRatio:  result.MarginRatio,
		TotalEquity:  result.Equity.TotalEquityVND,
		RequiredMM:   result.Equity.TotalMaintenanceMarginVND,
		Message:      msg,
		ChannelsSent: []entity.AlertChannel{
			entity.ChannelSMS,
			entity.ChannelPush,
			entity.ChannelEmail,
			entity.ChannelBackoffice,
		},
		CreatedAt: time.Now(),
	}

	if d.notifier != nil {
		if err := d.notifier.SendRiskAlert(ctx, event); err != nil {
			return nil, fmt.Errorf("send risk alert failed: %w", err)
		}
	}

	if d.auditRepo != nil {
		actor := entity.AuditActor{
			UserID:    0,
			Username:  "SYSTEM_RISK",
			Role:      "SYSTEM",
			ClientIP:  "127.0.0.1",
			UserAgent: "FCom-RiskEngine/2.0",
		}
		action := entity.AuditAction{
			Operation:  "RISK_ALERT_DISPATCHED",
			Resource:   "sub_accounts",
			ResourceID: subAccountNo,
		}
		latest, _ := d.auditRepo.GetLatestLog(ctx)
		prevHash := entity.GenesisHash
		if latest != nil && latest.CurrentHash != "" {
			prevHash = latest.CurrentHash
		}
		auditLog, err := entity.NewAuditLog(
			fmt.Sprintf("AUDIT-%s-%d", subAccountNo, time.Now().UnixNano()),
			prevHash,
			actor,
			action,
			nil,
			map[string]string{
				"status":       string(result.Status),
				"margin_ratio": result.MarginRatio.StringFixed(4),
			},
		)
		if err == nil {
			_ = d.auditRepo.Append(ctx, auditLog)
		}
	}

	return event, nil
}

// ResetCooldown xóa lịch sử cảnh báo của tiểu khoản khi tài khoản trở về mức SAFE
func (d *AlertDispatcher) ResetCooldown(subAccountNo string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for k := range d.lastAlerts {
		if len(k) >= len(subAccountNo) && k[:len(subAccountNo)] == subAccountNo {
			delete(d.lastAlerts, k)
		}
	}
}

// LastAlertTime lấy thời điểm cảnh báo gần nhất phục vụ kiểm tra
func (d *AlertDispatcher) LastAlertTime(subAccountNo string, status entity.MarginHealthStatus) (time.Time, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	t, exists := d.lastAlerts[fmt.Sprintf("%s:%s", subAccountNo, status)]
	return t, exists
}
