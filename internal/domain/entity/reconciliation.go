package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// ReconciliationStatus trạng thái kết quả đối chiếu
type ReconciliationStatus string

const (
	ReconciliationBalanced   ReconciliationStatus = "RECONCILED_BALANCED"
	ReconciliationUnbalanced ReconciliationStatus = "UNBALANCED"
)

// DiscrepancyType loại sai lệch phát hiện khi đối chiếu
type DiscrepancyType string

const (
	DiscrepancyCash     DiscrepancyType = "DISCREPANCY_CASH"
	DiscrepancyPosition DiscrepancyType = "DISCREPANCY_POSITION"
	DiscrepancyOrder    DiscrepancyType = "DISCREPANCY_ORDER"
)

// CatalogReconciliation kết quả đối chiếu từng danh mục MXV
type CatalogReconciliation struct {
	CatalogID      int                  `json:"catalog_id"`
	CatalogName    string               `json:"catalog_name"`
	FComRecords    int                  `json:"fcom_records"`
	MXVRecords     int                  `json:"mxv_records"`
	MatchedRecords int                  `json:"matched_records"`
	Discrepancies  []DiscrepancyDetail  `json:"discrepancies,omitempty"`
	Status         ReconciliationStatus `json:"status"`
}

// DiscrepancyDetail chi tiết một dòng lệch khi đối chiếu
type DiscrepancyDetail struct {
	SubAccountNo string          `json:"sub_account_no"`
	Field        string          `json:"field"`
	FComValue    decimal.Decimal `json:"fcom_value"`
	MXVValue     decimal.Decimal `json:"mxv_value"`
	Difference   decimal.Decimal `json:"difference"`
	Type         DiscrepancyType `json:"type"`
	ContractCode string          `json:"contract_code,omitempty"`
}

// ReconciliationReport báo cáo tổng hợp đối chiếu EOD 13 danh mục
type ReconciliationReport struct {
	ReportID      string                  `json:"report_id"`
	TradeDate     string                  `json:"trade_date"`
	OverallStatus ReconciliationStatus    `json:"overall_status"`
	Catalogs      []CatalogReconciliation `json:"catalogs"`
	TotalRecords  int                     `json:"total_records"`
	TotalMatched  int                     `json:"total_matched"`
	TotalMismatch int                     `json:"total_mismatch"`
	Alerts        []string                `json:"alerts,omitempty"`
	ProcessedAt   time.Time               `json:"processed_at"`
	DurationMs    int64                   `json:"duration_ms"`
}
