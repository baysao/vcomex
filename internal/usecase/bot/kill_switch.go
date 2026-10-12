package bot

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/usecase/order"
)

// HaltAlerter là port hẹp cho thông báo kill-switch (16-01 AC-2). Adapter thật
// (chuyển tiếp sang AlertNotifierPort) thuộc 16-03; ở đây chỉ cần hợp đồng.
type HaltAlerter interface {
	SendHaltAlert(ctx context.Context, subAccountNo, reason string, cancelled int) error
}

// HaltResult tóm tắt một lần halt: bao nhiêu lệnh đã hủy.
type HaltResult struct {
	Cancelled int
}

// KillSwitch là chốt chặn toàn cục của bot (16-01 AC-2): bật một lần là dừng
// mọi entry (caller kiểm tra IsHalted/CheckAllowed), hủy hết lệnh chờ, bắn
// alert, và GIỮ trạng thái halt tới khi Release tay — không tự resume.
type KillSwitch struct {
	mu        sync.RWMutex
	halted    bool
	reason    string
	haltedAt  time.Time
	orderRepo port.OrderRepository
	cancelUC  *order.CancelOrderUseCase
	alerter   HaltAlerter
}

// NewKillSwitch khởi tạo chốt chặn. cancelUC/alerter được phép nil trong test
// chỉ kiểm tra trạng thái (halt khi đó chỉ set cờ, không cancel/alert).
func NewKillSwitch(orderRepo port.OrderRepository, cancelUC *order.CancelOrderUseCase, alerter HaltAlerter) *KillSwitch {
	return &KillSwitch{orderRepo: orderRepo, cancelUC: cancelUC, alerter: alerter}
}

// IsHalted cho biết chốt đang bật.
func (k *KillSwitch) IsHalted() bool {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.halted
}

// Reason trả về lý do halt lần cuối (rỗng nếu chưa từng halt).
func (k *KillSwitch) Reason() string {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.reason
}

// CheckAllowed chặn entry mới khi đang halt — caller (engine 16-02) gọi trước
// mọi intent. Nil-safe để engine chạy được khi chưa gắn kill-switch.
func (k *KillSwitch) CheckAllowed() error {
	if k == nil {
		return nil
	}
	k.mu.RLock()
	defer k.mu.RUnlock()
	if k.halted {
		return fmt.Errorf("kill-switch engaged: %s", k.reason)
	}
	return nil
}

// Halt bật chốt: hủy hết lệnh chờ của sub, bắn alert, giữ halt tới Release.
// Lệnh hủy lỗi từng cái không chặn các lệnh còn lại; lỗi tổng hợp trả về
// (halt vẫn có hiệu lực — an toàn trước, báo lỗi sau).
func (k *KillSwitch) Halt(ctx context.Context, subAccountNo, reason string) (HaltResult, error) {
	pending, err := k.orderRepo.ListPendingBySubAccount(ctx, subAccountNo)
	if err != nil {
		return HaltResult{}, fmt.Errorf("kill-switch list pending: %w", err)
	}
	var res HaltResult
	var cancelErrs []error
	for _, ord := range pending {
		if ord.Status != entity.OrderStatusSent && ord.Status != entity.OrderStatusPartialFilled {
			continue
		}
		if k.cancelUC == nil {
			continue
		}
		if _, err := k.cancelUC.Execute(ctx, order.CancelOrderInput{
			ClientOrderID: ord.ClientOrderID,
			SubAccountNo:  subAccountNo,
		}); err != nil {
			cancelErrs = append(cancelErrs, err)
			continue
		}
		// CancelOrderUseCase chỉ gửi FIX, không persist trạng thái — halt tự
		// chuyển + lưu để ListPending hết thấy (không sửa usecase chung để khỏi
		// động backoffice; xem SUMMARY).
		if cerr := ord.Cancel(); cerr != nil {
			cancelErrs = append(cancelErrs, cerr)
			continue
		}
		if serr := k.orderRepo.Save(ctx, ord); serr != nil {
			cancelErrs = append(cancelErrs, serr)
			continue
		}
		res.Cancelled++
	}

	k.mu.Lock()
	k.halted = true
	k.reason = reason
	k.haltedAt = time.Now().UTC()
	k.mu.Unlock()

	if k.alerter != nil {
		if err := k.alerter.SendHaltAlert(ctx, subAccountNo, reason, res.Cancelled); err != nil {
			cancelErrs = append(cancelErrs, fmt.Errorf("halt alert: %w", err))
		}
	}
	if len(cancelErrs) > 0 {
		return res, fmt.Errorf("kill-switch halted with %d cancel/alert errors (first: %v)", len(cancelErrs), cancelErrs[0])
	}
	return res, nil
}

// Release gỡ chốt bằng tay (người vận hành). Không tự resume ở đâu khác.
func (k *KillSwitch) Release() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.halted = false
	k.reason = ""
}
