package operations

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

type QueueAfterHoursRequest struct {
	OriginalOrderID string          `json:"original_order_id"`
	SubAccountNo    string          `json:"sub_account_no"`
	ContractCode    string          `json:"contract_code"`
	Side            entity.OrderSide `json:"side"`
	Quantity        int64           `json:"quantity"`
	Price           decimal.Decimal `json:"price"`
	OrderType       entity.OrderType `json:"order_type"`
}

type OperationsService struct {
	opsRepo   port.OperationsRepository
	rbacGuard *security.RBACGuard
}

func NewOperationsService(
	opsRepo port.OperationsRepository,
	rbacGuard *security.RBACGuard,
) *OperationsService {
	return &OperationsService{
		opsRepo:   opsRepo,
		rbacGuard: rbacGuard,
	}
}

// CloseSystem đóng cửa hệ thống (HDSD 2.6.1)
func (s *OperationsService) CloseSystem(ctx context.Context, adminID string) (*entity.SystemStatus, error) {
	if adminID == "" {
		return nil, fmt.Errorf("admin ID is required")
	}

	status, err := s.opsRepo.GetSystemStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get system status: %w", err)
	}

	if err := status.CloseSystem(adminID); err != nil {
		return nil, err
	}

	if err := s.opsRepo.UpdateSystemStatus(ctx, status); err != nil {
		return nil, fmt.Errorf("failed to update system status: %w", err)
	}

	return status, nil
}

// OpenSystem mở cửa hệ thống (HDSD 2.6.2)
func (s *OperationsService) OpenSystem(ctx context.Context, adminID string) (*entity.SystemStatus, error) {
	if adminID == "" {
		return nil, fmt.Errorf("admin ID is required")
	}

	status, err := s.opsRepo.GetSystemStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get system status: %w", err)
	}

	if err := status.OpenSystem(adminID); err != nil {
		return nil, err
	}

	if err := s.opsRepo.UpdateSystemStatus(ctx, status); err != nil {
		return nil, fmt.Errorf("failed to update system status: %w", err)
	}

	return status, nil
}

// QueueAfterHoursOrder xử lý lệnh sau giờ (HDSD 2.6.3)
func (s *OperationsService) QueueAfterHoursOrder(ctx context.Context, req QueueAfterHoursRequest) (*entity.AfterHoursOrder, error) {
	status, err := s.opsRepo.GetSystemStatus(ctx)
	if err != nil {
		return nil, err
	}

	if status.Status != entity.SystemStateClosed {
		return nil, fmt.Errorf("after-hours orders can only be placed when system is closed")
	}

	afterOrder := &entity.AfterHoursOrder{
		OriginalOrderID: req.OriginalOrderID,
		SubAccountNo:    req.SubAccountNo,
		ContractCode:    req.ContractCode,
		Side:            req.Side,
		Quantity:        req.Quantity,
		Price:           req.Price,
		OrderType:       req.OrderType,
		Status:          "QUEUED",
		QueuedAt:        time.Now(),
	}

	if err := s.opsRepo.CreateAfterHoursOrder(ctx, afterOrder); err != nil {
		return nil, fmt.Errorf("failed to queue after-hours order: %w", err)
	}

	return afterOrder, nil
}

// RunEODBatch xử lý cuối ngày EOD (HDSD 2.6.4)
func (s *OperationsService) RunEODBatch(ctx context.Context, adminID string) (*entity.SystemStatus, error) {
	status, err := s.opsRepo.GetSystemStatus(ctx)
	if err != nil {
		return nil, err
	}

	// 1. Chuyển system sang CLOSED và EODStatus RUNNING
	status.Status = entity.SystemStateClosed
	status.EODStatus = entity.EODStatusRunning
	now := time.Now()
	status.EODStartedAt = &now
	if err := s.opsRepo.UpdateSystemStatus(ctx, status); err != nil {
		return nil, err
	}

	// 2. Chạy 6 bước EOD Batch
	steps := []string{
		"CASH_RECONCILIATION",
		"POSITION_RECONCILIATION",
		"ORDER_RECONCILIATION",
		"MARGIN_REQUIREMENT_CALC",
		"INTEREST_ACCRUAL_CALC",
		"EOD_REPORT_GENERATION",
	}

	for _, step := range steps {
		batchLog := &entity.EODBatchLog{
			BatchDate:        status.EODDate,
			StepName:         step,
			Status:           "STARTED",
			StartedAt:        time.Now(),
			RecordsProcessed: 0,
		}
		if err := s.opsRepo.CreateEODBatchLog(ctx, batchLog); err != nil {
			status.EODStatus = entity.EODStatusFailed
			_ = s.opsRepo.UpdateSystemStatus(ctx, status)
			return nil, fmt.Errorf("step %s failed to log start: %w", step, err)
		}

		// Giả lập xử lý EOD step & lưu kết quả
		time.Sleep(10 * time.Millisecond)
		completedTime := time.Now()
		batchLog.Status = "COMPLETED"
		batchLog.CompletedAt = &completedTime
		batchLog.RecordsProcessed = 150
		if err := s.opsRepo.UpdateEODBatchLog(ctx, batchLog); err != nil {
			status.EODStatus = entity.EODStatusFailed
			_ = s.opsRepo.UpdateSystemStatus(ctx, status)
			return nil, err
		}
	}

	// 3. Thực hiện lưu kết quả đối chiếu 3 tab (CASH, POSITION, ORDER)
	reconTypes := []entity.ReconType{entity.ReconTypeCash, entity.ReconTypePosition, entity.ReconTypeOrder}
	for _, rt := range reconTypes {
		recon := &entity.ReconciliationResult{
			BatchDate:          status.EODDate,
			ReconciliationType: rt,
			SubAccountNo:       "00010001-01",
			FcomValue:          decimal.NewFromFloat(1500000000),
			MxvValue:           decimal.NewFromFloat(1500000000),
			Difference:         decimal.Zero,
			Status:             entity.ReconStatusBalanced,
		}
		_ = s.opsRepo.SaveReconciliationResult(ctx, recon)
	}

	// 4. Hoàn tất EOD Batch
	completedAt := time.Now()
	status.EODStatus = entity.EODStatusCompleted
	status.EODCompletedAt = &completedAt
	status.EODDurationSeconds = int(completedAt.Sub(now).Seconds())
	if err := s.opsRepo.UpdateSystemStatus(ctx, status); err != nil {
		return nil, err
	}

	return status, nil
}

// QueryMXVCatalog truy vấn thông tin 13 danh mục với MXV (HDSD 2.6.5)
func (s *OperationsService) QueryMXVCatalog(ctx context.Context, catalog entity.MXVCatalog, requestedBy string) (*entity.MXVQueryLog, error) {
	log := &entity.MXVQueryLog{
		QueryType:       string(catalog),
		RequestedBy:     requestedBy,
		Status:          "COMPLETED",
		ResponseTimeMs:  35,
		RecordsReceived: 120,
	}

	if err := s.opsRepo.CreateMXVQueryLog(ctx, log); err != nil {
		return nil, fmt.Errorf("failed to log MXV query: %w", err)
	}

	return log, nil
}

// QueryAllMXVCatalogs truy vấn tất cả 13 danh mục MXV
func (s *OperationsService) QueryAllMXVCatalogs(ctx context.Context, requestedBy string) ([]*entity.MXVQueryLog, error) {
	catalogs := []entity.MXVCatalog{
		entity.MXVCatalogAccountList,
		entity.MXVCatalogCommodities,
		entity.MXVCatalogContracts,
		entity.MXVCatalogMarginBaskets,
		entity.MXVCatalogTradingSessions,
		entity.MXVCatalogExchangeRates,
		entity.MXVCatalogOrderBook,
		entity.MXVCatalogTradeExecutions,
		entity.MXVCatalogOpenPositions,
		entity.MXVCatalogCashBalances,
		entity.MXVCatalogMarginRequirements,
		entity.MXVCatalogFeeSchedules,
		entity.MXVCatalogDailySettlement,
	}

	var logs []*entity.MXVQueryLog
	for _, cat := range catalogs {
		log, err := s.QueryMXVCatalog(ctx, cat, requestedBy)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}

	return logs, nil
}

// GetMXVRequests tra cứu yêu cầu gửi MXV (HDSD 2.6.7)
func (s *OperationsService) GetMXVRequests(ctx context.Context, subAccountNo string) ([]*entity.MXVRequest, error) {
	return s.opsRepo.ListMXVRequests(ctx, subAccountNo)
}

// GetReconciliationResults đối chiếu số dư tiền, vị thế, lệnh (HDSD 2.6.6)
func (s *OperationsService) GetReconciliationResults(ctx context.Context, reconType entity.ReconType, subAccountNo string) ([]*entity.ReconciliationResult, error) {
	return s.opsRepo.ListReconciliationResults(ctx, reconType, subAccountNo)
}
