package risk

import (
	"context"
	"fmt"
	"sync"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// MarginEvaluator định nghĩa giao diện đánh giá tỷ lệ ký quỹ tài khoản
type MarginEvaluator interface {
	EvaluateMarginRatio(ctx context.Context, subAccountNo string) (*entity.MarginEvaluationResult, error)
}

// RealtimeRiskScanner lắng nghe luồng giá Tick-by-tick và tự động kích hoạt Cảnh báo hoặc Bán xử lý cưỡng chế
type RealtimeRiskScanner struct {
	streamPort        port.MarketDataStreamPort
	positionQueryPort port.PositionQueryPort
	marginEvaluator   MarginEvaluator
	alertDispatcher   *AlertDispatcher
	forceCloseEngine  *AutoForceCloseEngine

	mu         sync.Mutex
	cancelFunc context.CancelFunc
	wg         sync.WaitGroup
	running    bool
}

// NewRealtimeRiskScanner khởi tạo scanner
func NewRealtimeRiskScanner(
	streamPort port.MarketDataStreamPort,
	positionQueryPort port.PositionQueryPort,
	marginEvaluator MarginEvaluator,
	alertDispatcher *AlertDispatcher,
	forceCloseEngine *AutoForceCloseEngine,
) *RealtimeRiskScanner {
	return &RealtimeRiskScanner{
		streamPort:        streamPort,
		positionQueryPort: positionQueryPort,
		marginEvaluator:   marginEvaluator,
		alertDispatcher:   alertDispatcher,
		forceCloseEngine:  forceCloseEngine,
	}
}

// Start kích hoạt background worker lắng nghe stream giá thị trường
func (s *RealtimeRiskScanner) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return fmt.Errorf("risk scanner is already running")
	}

	tickChan, err := s.streamPort.SubscribeTicks(ctx)
	if err != nil {
		return fmt.Errorf("subscribe market ticks failed: %w", err)
	}

	scannerCtx, cancel := context.WithCancel(ctx)
	s.cancelFunc = cancel
	s.running = true

	s.wg.Add(1)
	go s.workerLoop(scannerCtx, tickChan)

	return nil
}

// Stop dừng background worker an toàn
func (s *RealtimeRiskScanner) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	if s.cancelFunc != nil {
		s.cancelFunc()
	}
	s.mu.Unlock()

	s.wg.Wait()
}

// workerLoop vòng lặp tiếp nhận tick giá từ channel
func (s *RealtimeRiskScanner) workerLoop(ctx context.Context, tickChan <-chan port.PriceTick) {
	defer s.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case tick, ok := <-tickChan:
			if !ok {
				return
			}
			_ = s.HandlePriceTick(ctx, tick)
		}
	}
}

// HandlePriceTick xử lý một sự kiện cập nhật giá cho mã hợp đồng
func (s *RealtimeRiskScanner) HandlePriceTick(ctx context.Context, tick port.PriceTick) error {
	if s.positionQueryPort == nil || s.marginEvaluator == nil {
		return nil
	}

	// 1. Tìm các tiểu khoản đang mở vị thế trên hợp đồng có biến động giá
	accounts, err := s.positionQueryPort.ListAccountsWithPositionsInContract(ctx, tick.ContractCode)
	if err != nil {
		return fmt.Errorf("list accounts for %s failed: %w", tick.ContractCode, err)
	}

	// 2. Tái tính toán Mark-to-Market và phân loại rủi ro cho từng tài khoản
	for _, subAccountNo := range accounts {
		result, err := s.marginEvaluator.EvaluateMarginRatio(ctx, subAccountNo)
		if err != nil {
			continue
		}

		// 3. Kích hoạt hành động phù hợp theo mức độ vi phạm
		switch result.Status {
		case entity.MarginStatusForceClose:
			// Vi phạm nghiêm trọng (Margin Ratio <= 40%) -> Ép đóng vị thế tự động
			if s.forceCloseEngine != nil {
				_, _ = s.forceCloseEngine.ExecuteForceClose(ctx, subAccountNo, result)
			}
		case entity.MarginStatusCallMargin, entity.MarginStatusWarning:
			// Vi phạm cảnh báo (Margin Ratio < 80% / 70%) -> Dispatch cảnh báo đa kênh
			if s.alertDispatcher != nil {
				_, _ = s.alertDispatcher.DispatchCallMarginAlert(ctx, subAccountNo, result)
			}
		case entity.MarginStatusSafe:
			// Tài khoản an toàn -> giải phóng cooldown cảnh báo
			if s.alertDispatcher != nil {
				s.alertDispatcher.ResetCooldown(subAccountNo)
			}
		}
	}

	return nil
}
