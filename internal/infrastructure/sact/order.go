package sact

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/port"
)

// SACTOrderConfig cấu hình cho SACT Order Adapter.
type SACTOrderConfig struct {
	BaseURL string
	Timeout time.Duration
}

// Lỗi nghiệp vụ SACT dùng `*port.SACTOrderError` (định nghĩa ở port, chung với
// handler) — KHÔNG định nghĩa type riêng để `errors.As` ở handler khớp được
// (bài học "hai bộ từ vựng cùng tồn tại").

// NewSACTOrderAdapter tạo adapter SACT Order.
func NewSACTOrderAdapter(cfg SACTOrderConfig) (*SACTOrderAdapter, error) {
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("sact order: BaseURL bắt buộc")
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 10 * time.Second
	}
	return &SACTOrderAdapter{cfg: cfg, cli: &http.Client{Timeout: cfg.Timeout}}, nil
}

type SACTOrderAdapter struct {
	cfg SACTOrderConfig
	cli *http.Client
}

func (a *SACTOrderAdapter) doPost(ctx context.Context, path string, accessToken, username string, payload any) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.cfg.BaseURL+path, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-devicetype", "WEB")
	req.Header.Set("x-lang", "vi")
	req.Header.Set("x-username", username)
	req.Header.Set("x-via", "O")
	if accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}

	resp, err := a.cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	diffBodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		bodyStr := string(diffBodyBytes)
		var em string
		if strings.HasPrefix(strings.TrimSpace(bodyStr), "{") {
			var tmp struct {
				S  string `json:"s"`
				EC int    `json:"ec"`
				EM string `json:"em"`
			}
			if json.Unmarshal([]byte(bodyStr), &tmp) == nil {
				em = strings.TrimSpace(tmp.EM)
			}
		}
		if em == "" {
			em = fmt.Sprintf("SACT Gateway error (%d): %s", resp.StatusCode, bodyStr)
		}
		return nil, &port.SACTOrderError{EC: resp.StatusCode, EM: em}
	}
	return diffBodyBytes, nil
}

// checkSACTError bắt lỗi nghiệp vụ SACT trả HTTP 200 + `{s:"error", ec, em}`
// (đúng kiểu auth adapter — SACT không dùng HTTP status cho lỗi nghiệp vụ).
func checkSACTError(body []byte) error {
	var tmp struct {
		S  string `json:"s"`
		EC int    `json:"ec"`
		EM string `json:"em"`
	}
	if json.Unmarshal(body, &tmp) != nil || !strings.EqualFold(strings.TrimSpace(tmp.S), "error") {
		return nil
	}
	em := strings.TrimSpace(tmp.EM)
	if em == "" {
		em = "SACT Gateway từ chối (không rõ lý do)"
	}
	return &port.SACTOrderError{EC: tmp.EC, EM: em}
}

// PlaceOrder thực hiện flow 4 bước: precheck → 2FA init → calc → place.
func (a *SACTOrderAdapter) PlaceOrder(ctx context.Context, accessToken, accountId string, req port.PlaceOrderRequest) (*port.PlaceOrderResponse, error) {

	// Bước 1: Precheck
	precheckReq := map[string]any{
		"instrument": req.Instrument,
		"side":       req.Side,
		"type":       req.Type,
		"qty":        req.Qty,
		"timeType":   req.TimeType,
	}
	if req.LimitPrice != decimal.Zero {
		precheckReq["limitPrice"] = req.LimitPrice.String()
	}
	if req.StopPrice != decimal.Zero {
		precheckReq["stopPrice"] = req.StopPrice.String()
	}
	preBody, err := a.doPost(ctx, "/trade/orders/precheck", accessToken, req.Username, precheckReq)
	if err != nil {
		return nil, err
	}
	if err := checkSACTError(preBody); err != nil {
		return nil, err
	}

	// Bước 2: 2FA init
	faBody, err := a.doPost(ctx, "/trade/twofactorauth/init", accessToken, req.Username, map[string]any{})
	if err != nil {
		return nil, err
	}
	if err := checkSACTError(faBody); err != nil {
		return nil, err
	}

	// Bước 3: Calc amount
	calcReq := map[string]any{
		"instrument": req.Instrument,
		"side":       req.Side,
		"type":       req.Type,
		"qty":        req.Qty,
	}
	if req.LimitPrice != decimal.Zero {
		calcReq["limitPrice"] = req.LimitPrice.String()
	}
	if req.StopPrice != decimal.Zero {
		calcReq["stopPrice"] = req.StopPrice.String()
	}
	calcBody, err := a.doPost(ctx, "/trade/calculation/ordamt", accessToken, req.Username, calcReq)
	if err != nil {
		return nil, err
	}
	if err := checkSACTError(calcBody); err != nil {
		return nil, err
	}

	// Bước 4: Place order
	placeReq := map[string]any{
		"instrument": req.Instrument,
		"side":       req.Side,
		"type":       req.Type,
		"qty":        req.Qty,
		"timeType":   req.TimeType,
	}
	if req.LimitPrice != decimal.Zero {
		placeReq["limitPrice"] = req.LimitPrice.String()
	}
	if req.StopPrice != decimal.Zero {
		placeReq["stopPrice"] = req.StopPrice.String()
	}
	if req.ExpDate != "" {
		placeReq["expDate"] = req.ExpDate
	}
	if req.Code != "" {
		placeReq["code"] = req.Code
	}

	path := fmt.Sprintf("/trade/accounts/%s/orders/create", accountId)
	bodyBytes, err := a.doPost(ctx, path, accessToken, req.Username, placeReq)
	if err != nil {
		return nil, err
	}
	if err := checkSACTError(bodyBytes); err != nil {
		return nil, err
	}

	var respBody struct {
		OrderId  string `json:"orderid"`
		Status   string `json:"status"`
		Side     string `json:"side"`
		Quantity int    `json:"quantity"`
		Price    string `json:"price"`
	}
	if err := json.Unmarshal(bodyBytes, &respBody); err != nil {
		return nil, fmt.Errorf("decode place order response: %w", err)
	}

	return &port.PlaceOrderResponse{
		OrderId:  respBody.OrderId,
		Status:   respBody.Status,
		Side:     respBody.Side,
		Quantity: respBody.Quantity,
		Price:    respBody.Price,
	}, nil
}

// CancelOrder hủy lệnh qua SACT Gateway.
func (a *SACTOrderAdapter) CancelOrder(ctx context.Context, accessToken, accountId, username, orderId, side, instrument string) error {
	cancelReq := map[string]any{
		"orderid":    orderId,
		"side":       side,
		"instrument": instrument,
		"action":     "CANCEL",
	}
	path := fmt.Sprintf("/trade/accounts/%s/orders/cancel", accountId)
	body, err := a.doPost(ctx, path, accessToken, username, cancelReq)
	if err != nil {
		return err
	}
	return checkSACTError(body)
}
