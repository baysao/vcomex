package entity

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

type SystemState string

const (
	SystemStateOpen   SystemState = "OPEN"
	SystemStateClosed SystemState = "CLOSED"
)

type EODStatus string

const (
	EODStatusPending   EODStatus = "PENDING"
	EODStatusRunning   EODStatus = "RUNNING"
	EODStatusCompleted EODStatus = "COMPLETED"
	EODStatusFailed    EODStatus = "FAILED"
)

type MXVCatalog string

const (
	MXVCatalogAccountList        MXVCatalog = "CATALOG_01_ACCOUNT_LIST"
	MXVCatalogCommodities        MXVCatalog = "CATALOG_02_COMMODITIES"
	MXVCatalogContracts          MXVCatalog = "CATALOG_03_CONTRACTS"
	MXVCatalogMarginBaskets      MXVCatalog = "CATALOG_04_MARGIN_BASKETS"
	MXVCatalogTradingSessions    MXVCatalog = "CATALOG_05_TRADING_SESSIONS"
	MXVCatalogExchangeRates      MXVCatalog = "CATALOG_06_EXCHANGE_RATES"
	MXVCatalogOrderBook          MXVCatalog = "CATALOG_07_ORDER_BOOK"
	MXVCatalogTradeExecutions    MXVCatalog = "CATALOG_08_TRADE_EXECUTIONS"
	MXVCatalogOpenPositions      MXVCatalog = "CATALOG_09_OPEN_POSITIONS"
	MXVCatalogCashBalances       MXVCatalog = "CATALOG_10_CASH_BALANCES"
	MXVCatalogMarginRequirements MXVCatalog = "CATALOG_11_MARGIN_REQUIREMENTS"
	MXVCatalogFeeSchedules       MXVCatalog = "CATALOG_12_FEE_SCHEDULES"
	MXVCatalogDailySettlement    MXVCatalog = "CATALOG_13_DAILY_SETTLEMENT"
)

type ReconType string

const (
	ReconTypeCash     ReconType = "CASH"
	ReconTypePosition ReconType = "POSITION"
	ReconTypeOrder    ReconType = "ORDER"
)

type ReconStatus string

const (
	ReconStatusBalanced   ReconStatus = "BALANCED"
	ReconStatusUnbalanced ReconStatus = "UNBALANCED"
)

type SystemStatus struct {
	ID                 string      `json:"id"`
	Status             SystemState `json:"status"`
	ClosedAt           *time.Time  `json:"closed_at,omitempty"`
	ClosedBy           *string     `json:"closed_by,omitempty"`
	OpenedAt           *time.Time  `json:"opened_at,omitempty"`
	OpenedBy           *string     `json:"opened_by,omitempty"`
	EODDate            time.Time   `json:"eod_date"`
	EODStatus          EODStatus   `json:"eod_status"`
	EODStartedAt       *time.Time  `json:"eod_started_at,omitempty"`
	EODCompletedAt     *time.Time  `json:"eod_completed_at,omitempty"`
	EODDurationSeconds int         `json:"eod_duration_seconds"`
	VersionID          int64       `json:"version_id"`
	UpdatedAt          time.Time   `json:"updated_at"`
}

type AfterHoursOrder struct {
	ID              int64       `json:"id"`
	OriginalOrderID string      `json:"original_order_id"`
	SubAccountNo    string      `json:"sub_account_no"`
	ContractCode    string      `json:"contract_code"`
	Side            OrderSide   `json:"side"`
	Quantity        int64       `json:"quantity"`
	Price           decimal.Decimal `json:"price"`
	OrderType       OrderType   `json:"order_type"`
	Status          string      `json:"status"` // QUEUED, PROCESSED, FAILED
	QueuedAt        time.Time   `json:"queued_at"`
	ProcessedAt     *time.Time  `json:"processed_at,omitempty"`
}

type EODBatchLog struct {
	ID               int64     `json:"id"`
	BatchDate        time.Time `json:"batch_date"`
	StepName         string    `json:"step_name"`
	Status           string    `json:"status"` // STARTED, COMPLETED, FAILED
	StartedAt        time.Time `json:"started_at"`
	CompletedAt      *time.Time `json:"completed_at,omitempty"`
	RecordsProcessed int       `json:"records_processed"`
	ErrorMessage     string    `json:"error_message,omitempty"`
}

type MXVQueryLog struct {
	ID              int64     `json:"id"`
	QueryType       string    `json:"query_type"`
	RequestedBy     string    `json:"requested_by"`
	RequestedAt     time.Time `json:"requested_at"`
	Status          string    `json:"status"` // PENDING, COMPLETED, FAILED
	ResponseTimeMs  int       `json:"response_time_ms"`
	RecordsReceived int       `json:"records_received"`
}

type MXVRequest struct {
	ID                   int64           `json:"id"`
	RequestCode          string          `json:"request_code"`
	GeneratedTransaction *string         `json:"generated_transaction,omitempty"`
	SubAccountNo         string          `json:"sub_account_no"`
	AccountNumber        string          `json:"account_number"`
	QuantityAmount       decimal.Decimal `json:"quantity_amount"`
	Description          string          `json:"description"`
	Status               string          `json:"status"` // PENDING, PENDING_MXV, COMPLETED, REJECTED
	MXVRejectReason      *string         `json:"mxv_reject_reason,omitempty"`
	CreatedAt            time.Time       `json:"created_at"`
	CreatedBy            string          `json:"created_by"`
	CompletedAt          *time.Time      `json:"completed_at,omitempty"`
}

type ReconciliationResult struct {
	ID                 int64           `json:"id"`
	BatchDate          time.Time       `json:"batch_date"`
	ReconciliationType ReconType       `json:"reconciliation_type"`
	SubAccountNo       string          `json:"sub_account_no"`
	FcomValue          decimal.Decimal `json:"fcom_value"`
	MxvValue           decimal.Decimal `json:"mxv_value"`
	Difference         decimal.Decimal `json:"difference"`
	Status             ReconStatus     `json:"status"`
	CheckedAt          time.Time       `json:"checked_at"`
}

func (s *SystemStatus) CloseSystem(adminID string) error {
	if s.Status == SystemStateClosed {
		return fmt.Errorf("system is already closed")
	}
	now := time.Now()
	s.Status = SystemStateClosed
	s.ClosedAt = &now
	s.ClosedBy = &adminID
	s.UpdatedAt = now
	s.VersionID++
	return nil
}

func (s *SystemStatus) OpenSystem(adminID string) error {
	if s.Status == SystemStateOpen {
		return fmt.Errorf("system is already open")
	}
	now := time.Now()
	s.Status = SystemStateOpen
	s.OpenedAt = &now
	s.OpenedBy = &adminID
	s.UpdatedAt = now
	s.VersionID++
	return nil
}
