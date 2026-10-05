package http

import (
	"net/http"
	"strings"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	appsec "fcom-trading-platform/internal/security"
)

type createMXVRequestBody struct {
	RequestCode    string `json:"request_code"`
	SubAccountNo   string `json:"sub_account_no"`
	AccountNumber  string `json:"account_number"`
	QuantityAmount string `json:"quantity_amount"`
	Description    string `json:"description"`
	CreatedBy      string `json:"created_by"`
}

// mxvRequestResponse — UAT-004: ép `quantity_amount` về 4 chữ số thập phân.
type mxvRequestResponse struct {
	ID                   int64   `json:"id"`
	RequestCode          string  `json:"request_code"`
	GeneratedTransaction *string `json:"generated_transaction,omitempty"`
	SubAccountNo         string  `json:"sub_account_no"`
	AccountNumber        string  `json:"account_number"`
	QuantityAmount       string  `json:"quantity_amount"`
	Description          string  `json:"description"`
	Status               string  `json:"status"`
	MXVRejectReason      *string `json:"mxv_reject_reason,omitempty"`
	CreatedAt            string  `json:"created_at"`
	CreatedBy            string  `json:"created_by"`
	CompletedAt          string  `json:"completed_at,omitempty"`
}

func toMXVRequestResponse(m *entity.MXVRequest) *mxvRequestResponse {
	resp := &mxvRequestResponse{
		ID: m.ID, RequestCode: m.RequestCode,
		GeneratedTransaction: m.GeneratedTransaction,
		SubAccountNo:         m.SubAccountNo, AccountNumber: m.AccountNumber,
		QuantityAmount: money4(m.QuantityAmount), Description: m.Description,
		Status: m.Status, MXVRejectReason: m.MXVRejectReason,
		CreatedAt: m.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		CreatedBy: m.CreatedBy,
	}
	if m.CompletedAt != nil {
		resp.CompletedAt = m.CompletedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	return resp
}

func toMXVRequestResponses(list []*entity.MXVRequest) []*mxvRequestResponse {
	items := make([]*mxvRequestResponse, 0, len(list))
	for _, m := range list {
		items = append(items, toMXVRequestResponse(m))
	}
	return items
}

// CreateMXVRequest tao yeu cau MXV moi (PENDING).
func (h *OperationsHandler) CreateMXVRequest(w http.ResponseWriter, r *http.Request) {
	var req createMXVRequestBody
	if !decodeBody(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.RequestCode) == "" {
		opsBadRequest(w, "request_code la bat buoc")
		return
	}
	if err := appsec.ValidateID(strings.TrimSpace(req.SubAccountNo)); err != nil {
		opsBadRequest(w, "sub_account_no khong hop le: "+err.Error())
		return
	}
	qty, err := appsec.ValidateAmount(req.QuantityAmount)
	if err != nil {
		opsBadRequest(w, "quantity_amount "+err.Error())
		return
	}
	createdBy := strings.TrimSpace(req.CreatedBy)
	if createdBy == "" {
		createdBy = actorFrom(r).UserID
	}
	if err := appsec.ValidateID(createdBy); err != nil {
		opsBadRequest(w, "created_by khong hop le (bat buoc): "+err.Error())
		return
	}
	m := &entity.MXVRequest{
		RequestCode:    strings.TrimSpace(req.RequestCode),
		SubAccountNo:   strings.TrimSpace(req.SubAccountNo),
		AccountNumber:  strings.TrimSpace(req.AccountNumber),
		QuantityAmount: qty,
		Description:    appsec.SanitizeText(req.Description, appsec.MaxFreeTextLen),
		Status:         "PENDING", CreatedBy: createdBy,
	}
	if err := h.repo.CreateMXVRequest(r.Context(), m); err != nil {
		opsBusinessRule(w, "khong tao duoc yeu cau: "+err.Error())
		return
	}
	WriteSuccess(w, toMXVRequestResponse(m))
}

// ListMXVRequests liet ke yeu cau MXV theo tieu khoan.
func (h *OperationsHandler) ListMXVRequests(w http.ResponseWriter, r *http.Request) {
	subNo := strings.TrimSpace(r.URL.Query().Get("sub_account_no"))
	list, err := h.repo.ListMXVRequests(r.Context(), subNo)
	if err != nil {
		opsBusinessRule(w, "khong liet ke duoc: "+err.Error())
		return
	}
	WriteSuccess(w, toMXVRequestResponses(list))
}

type saveReconRequest struct {
	BatchDate  string `json:"batch_date"`
	ReconType  string `json:"recon_type"`
	SubAcct    string `json:"sub_account_no"`
	FcomValue  string `json:"fcom_value"`
	MxvValue   string `json:"mxv_value"`
	Difference string `json:"difference"`
	Status     string `json:"status"`
}

// parseReconDate doc YYYY-MM-DD ve time.Time (entity dung time.Time).
func parseReconDate(raw string) (time.Time, error) {
	return time.Parse("2006-01-02", raw)
}
