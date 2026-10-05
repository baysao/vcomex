package http

import (
	"net/http"
	"strings"

	"fcom-trading-platform/internal/domain/entity"
	appsec "fcom-trading-platform/internal/security"
)

// reconciliationResponse — UAT-004: ép 3 trường tiền về 4 chữ số thập phân.
type reconciliationResponse struct {
	ID                 int64  `json:"id"`
	BatchDate          string `json:"batch_date"`
	ReconciliationType string `json:"reconciliation_type"`
	SubAccountNo       string `json:"sub_account_no"`
	FcomValue          string `json:"fcom_value"`
	MxvValue           string `json:"mxv_value"`
	Difference         string `json:"difference"`
	Status             string `json:"status"`
	CheckedAt          string `json:"checked_at"`
}

func toReconciliationResponse(x *entity.ReconciliationResult) *reconciliationResponse {
	return &reconciliationResponse{
		ID:                 x.ID,
		BatchDate:          x.BatchDate.UTC().Format("2006-01-02"),
		ReconciliationType: string(x.ReconciliationType),
		SubAccountNo:       x.SubAccountNo,
		FcomValue:          money4(x.FcomValue),
		MxvValue:           money4(x.MxvValue),
		Difference:         money4(x.Difference),
		Status:             string(x.Status),
		CheckedAt:          x.CheckedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
	}
}

func toReconciliationResponses(list []*entity.ReconciliationResult) []*reconciliationResponse {
	items := make([]*reconciliationResponse, 0, len(list))
	for _, x := range list {
		items = append(items, toReconciliationResponse(x))
	}
	return items
}

// SaveReconciliationResult luu ket qua doi chieu mot dong.
func (h *OperationsHandler) SaveReconciliationResult(w http.ResponseWriter, r *http.Request) {
	var req saveReconRequest
	if !decodeBody(w, r, &req) {
		return
	}
	bd, err := parseReconDate(strings.TrimSpace(req.BatchDate))
	if err != nil {
		opsBadRequest(w, "batch_date phai dang YYYY-MM-DD")
		return
	}
	rt := entity.ReconType(strings.TrimSpace(req.ReconType))
	switch rt {
	case entity.ReconTypeCash, entity.ReconTypePosition, entity.ReconTypeOrder:
	default:
		opsBadRequest(w, "recon_type chi nhan CASH/POSITION/ORDER")
		return
	}
	fv, err := appsec.ValidateAmount(req.FcomValue)
	if err != nil {
		opsBadRequest(w, "fcom_value "+err.Error())
		return
	}
	mv, err := appsec.ValidateAmount(req.MxvValue)
	if err != nil {
		opsBadRequest(w, "mxv_value "+err.Error())
		return
	}
	df, err := appsec.ValidateAmount(req.Difference)
	if err != nil {
		opsBadRequest(w, "difference "+err.Error())
		return
	}
	st := entity.ReconStatus(strings.TrimSpace(req.Status))
	if st != entity.ReconStatusBalanced && st != entity.ReconStatusUnbalanced {
		opsBadRequest(w, "status chi nhan BALANCED/UNBALANCED")
		return
	}
	x := &entity.ReconciliationResult{
		BatchDate: bd, ReconciliationType: rt,
		SubAccountNo: strings.TrimSpace(req.SubAcct),
		FcomValue:    fv, MxvValue: mv, Difference: df, Status: st,
	}
	if err := h.repo.SaveReconciliationResult(r.Context(), x); err != nil {
		opsBusinessRule(w, "khong luu duoc: "+err.Error())
		return
	}
	WriteSuccess(w, toReconciliationResponse(x))
}

// ListReconciliationResults loc theo loai + tieu khoan.
func (h *OperationsHandler) ListReconciliationResults(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	rt := entity.ReconType(strings.TrimSpace(q.Get("recon_type")))
	subNo := strings.TrimSpace(q.Get("sub_account_no"))
	list, err := h.repo.ListReconciliationResults(r.Context(), rt, subNo)
	if err != nil {
		opsBusinessRule(w, "khong liet ke duoc: "+err.Error())
		return
	}
	WriteSuccess(w, toReconciliationResponses(list))
}
