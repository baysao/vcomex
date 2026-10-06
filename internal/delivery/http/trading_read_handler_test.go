package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

// fakeReportStore là store giả cho handler đọc. Ghi lại `filter` để test khẳng
// định handler **truyền đúng** tiểu khoản đã qua guard — nếu handler lỡ truyền
// tiểu khoản rỗng thì store trả mọi thứ, và test vẫn xanh.
type fakeReportStore struct {
	gotSub      string
	gotCustomer string
	gotLimit    int
	gotOffset   int
	gotStatus   entity.OrderStatus
	cashRows    []*entity.CashTransaction
	cashTotal   int
	orders      []*entity.BrokerOrder
	ordersTotal int
	matches     []*entity.OrderMatch
	banks       []*entity.CustomerBankAccount
	// 07-19: vị thế đang mở.
	positions []*entity.OpenPosition
}

func (f *fakeReportStore) ListCashStatements(_ context.Context, sub string, limit, offset int) ([]*entity.CashTransaction, int, error) {
	f.gotSub, f.gotLimit, f.gotOffset = sub, limit, offset
	return f.cashRows, f.cashTotal, nil
}

func (f *fakeReportStore) ListOrders(_ context.Context, filter port.OrderFilter) ([]*entity.BrokerOrder, int, error) {
	f.gotSub, f.gotLimit, f.gotOffset, f.gotStatus = filter.SubAccountNo, filter.Limit, filter.Offset, filter.Status
	return f.orders, f.ordersTotal, nil
}

func (f *fakeReportStore) ListMatches(_ context.Context, sub string, limit int) ([]*entity.OrderMatch, error) {
	f.gotSub, f.gotLimit = sub, limit
	return f.matches, nil
}

func (f *fakeReportStore) GetBankAccountsByCustomerID(_ context.Context, customerID string) ([]*entity.CustomerBankAccount, error) {
	f.gotCustomer = customerID
	return f.banks, nil
}

func (f *fakeReportStore) ListPositions(_ context.Context, sub string) ([]*entity.OpenPosition, error) {
	f.gotSub = sub
	return f.positions, nil
}

func newReadHandler(t *testing.T, store *fakeReportStore, recs map[string]*port.InvestorOwnershipRecord) (*TradingReadHandler, string) {
	t.Helper()
	issuer, err := security.NewTokenIssuer("trade-test-secret-du-manh-01")
	if err != nil {
		t.Fatalf("issuer: %v", err)
	}
	tok, _, err := issuer.Issue("9", InvestorRoleClaim, time.Hour)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	return NewTradingReadHandler(store, &fakeOwnership{recs: recs}, issuer), tok
}

// doRead gọi qua mux THẬT của handler, không gọi thẳng method.
//
// Bản đầu rẽ nhánh bằng `strings.Contains(path, ...)` và `default` gọi `TradeHistory`.
// Nhánh `default` đó nuốt luôn route mới (`/positions`) ⇒ test báo thiếu dữ liệu trong
// khi thật ra request chưa hề tới handler được thêm, tức test tự xác nhận sai.
// Gọi qua mux giúp mọi route cũng được kiểm tra luôn đúng chỗ đăng ký.
func doRead(t *testing.T, h *TradingReadHandler, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("GET", path, nil)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	// Mux mới mỗi lần: `ServeMux` panic nếu đăng ký trùng pattern.
	mux := http.NewServeMux()
	h.Register(mux)
	mux.ServeHTTP(rec, r)
	return rec
}

func decodePage(t *testing.T, rec *httptest.ResponseRecorder) (code string, items []map[string]any, page reportPage) {
	t.Helper()
	var env struct {
		Code string `json:"code"`
		Data struct {
			Items []map[string]any `json:"items"`
			Page  reportPage       `json:"page"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("JSON không hợp lệ: %v (%s)", err, rec.Body.String())
	}
	return env.Code, env.Data.Items, env.Data.Page
}

// TestTradingRead_TienLaString — Rule #1: server KHÔNG được gửi tiền dạng số JSON
// thô. JSON number sẽ mất chữ số 0 cuối (0.0000 → 0) và không phân biệt được với
// số nguyên — đúng lý do envelope §1.3 bắt decimal string.
func TestTradingRead_TienLaString(t *testing.T) {
	store := &fakeReportStore{
		cashRows: []*entity.CashTransaction{{
			TransID: 1, SubAccountNo: "045C100001-1", TransCode: entity.TransCodeDT01,
			Amount: decimal.RequireFromString("500000000.0000"), FeeAmount: decimal.RequireFromString("0.0000"),
			AfterBalance: decimal.RequireFromString("500000000.0000"),
			MakerID:      "seed-dev", CreatedAt: time.Now(),
		}},
		cashTotal: 1,
	}
	h, tok := newReadHandler(t, store, map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A"},
	})
	rec := doRead(t, h, "/api/v1/trading/reports/cash-statement?sub_account_no=045C100001-1", tok)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, cần 200 (%s)", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"amount_vnd":5`) {
		t.Errorf("tiền bị gửi dạng số JSON thô: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"amount_vnd":"500000000.0000"`) {
		t.Errorf("phải là decimal string: %s", rec.Body.String())
	}
}

// TestTradingRead_KhongRoDuLieuNguoiKhac — điều quan trọng nhất của API đọc:
// tiểu khoản đã qua guard phải được truyền xuống store. Nếu handler truyền
// sub_account_no rỗng, store sẽ trả MỌI hàng — và bài test này là chỗ bắt điều đó.
func TestTradingRead_KhongRoDuLieuNguoiKhac(t *testing.T) {
	store := &fakeReportStore{
		orders:      []*entity.BrokerOrder{{OrderID: "O-1", SubAccountNo: "045C100001-1"}},
		ordersTotal: 1,
	}
	h, tok := newReadHandler(t, store, map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A"},
		"045C200002-1": {UserID: 77, CustomerID: "CUST-B"},
	})
	if rec := doRead(t, h, "/api/v1/trading/reports/orders?sub_account_no=045C100001-1", tok); rec.Code != http.StatusOK {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body.String())
	}
	if store.gotSub != "045C100001-1" {
		t.Errorf("store nhận sub_account_no = %q, cần %q — rò dữ liệu tiểu khoản khác", store.gotSub, "045C100001-1")
	}

	// Ngân hàng: customer_id phải lấy từ guard, không phải đoán từ tên sub.
	store2 := &fakeReportStore{banks: []*entity.CustomerBankAccount{{AccountNumber: "0041", CustomerID: "CUST-A"}}}
	h2, tok2 := newReadHandler(t, store2, map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A"},
	})
	if rec := doRead(t, h2, "/api/v1/trading/reports/bank-accounts?sub_account_no=045C100001-1", tok2); rec.Code != http.StatusOK {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body.String())
	}
	if store2.gotCustomer != "CUST-A" {
		t.Errorf("store nhận customer_id = %q, cần CUST-A (lấy từ guard)", store2.gotCustomer)
	}
}

// TestTradingRead_GuardDungChung — dùng CÙNG mã lỗi như API đặt lệnh 07-17, và
// tiểu khoản của người khác / không tồn tại phải trùng nhau (chống enumeration).
func TestTradingRead_GuardDungChung(t *testing.T) {
	store := &fakeReportStore{}
	h, tok := newReadHandler(t, store, map[string]*port.InvestorOwnershipRecord{
		"045C200002-1": {UserID: 77, CustomerID: "CUST-B"},
	})

	var codes []string
	for _, sub := range []string{"045C200002-1", "045C999999-9"} {
		rec := doRead(t, h, "/api/v1/trading/reports/orders?sub_account_no="+sub, tok)
		if rec.Code != http.StatusForbidden {
			t.Errorf("sub=%s status = %d, cần 403", sub, rec.Code)
		}
		code, _, _ := decodePage(t, rec)
		codes = append(codes, code)
	}
	if codes[0] != codes[1] {
		t.Errorf("hai trường hợp phải cùng mã lỗi: %q vs %q", codes[0], codes[1])
	}
	if codes[0] != ErrCodeTradeForbidden {
		t.Errorf("mã lỗi = %q, cần %q (dùng chung với 07-17)", codes[0], ErrCodeTradeForbidden)
	}

	// Không token ⇒ 401.
	if rec := doRead(t, h, "/api/v1/trading/reports/orders?sub_account_no=045C200002-1", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("thiếu token: status = %d, cần 401", rec.Code)
	}
	// Thiếu sub_account_no ⇒ 400.
	if rec := doRead(t, h, "/api/v1/trading/reports/orders", tok); rec.Code != http.StatusBadRequest {
		t.Errorf("thiếu sub_account_no: status = %d, cần 400", rec.Code)
	}
}

// TestTradingRead_PhanTrang — limit/offset đọc đúng và truyền xuống store.
func TestTradingRead_PhanTrang(t *testing.T) {
	store := &fakeReportStore{cashTotal: 7}
	h, tok := newReadHandler(t, store, map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A"},
	})
	rec := doRead(t, h, "/api/v1/trading/reports/cash-statement?sub_account_no=045C100001-1&limit=2&offset=4", tok)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body.String())
	}
	if store.gotLimit != 2 || store.gotOffset != 4 {
		t.Errorf("store nhận limit=%d offset=%d, cần 2 và 4", store.gotLimit, store.gotOffset)
	}
	_, _, page := decodePage(t, rec)
	if page.Total != 7 || page.Limit != 2 || page.Offset != 4 {
		t.Errorf("page = %+v, cần total=7 limit=2 offset=4", page)
	}
}

// TestTradingRead_ThamSoSai — tham số sai phải 400 tường minh, không âm thầm sửa.
func TestTradingRead_ThamSoSai(t *testing.T) {
	store := &fakeReportStore{}
	h, tok := newReadHandler(t, store, map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A"},
	})
	cases := map[string]string{
		"limit=0":         "?sub_account_no=045C100001-1&limit=0",
		"limit âm":        "?sub_account_no=045C100001-1&limit=-5",
		"limit không số":  "?sub_account_no=045C100001-1&limit=abc",
		"limit vượt trần": "?sub_account_no=045C100001-1&limit=9999",
		"offset âm":       "?sub_account_no=045C100001-1&offset=-1",
	}
	for name, q := range cases {
		t.Run(name, func(t *testing.T) {
			rec := doRead(t, h, "/api/v1/trading/reports/cash-statement"+q, tok)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, cần 400", rec.Code)
			}
		})
	}
}

// TestTradingRead_ItemsRongKhongPhaiNull — khách chưa có gì là bình thường: phải
// trả `items: []` + `total: 0`, KHÔNG phải `null` và KHÔNG phải lỗi.
func TestTradingRead_ItemsRongKhongPhaiNull(t *testing.T) {
	store := &fakeReportStore{}
	h, tok := newReadHandler(t, store, map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A"},
	})
	rec := doRead(t, h, "/api/v1/trading/reports/trades?sub_account_no=045C100001-1", tok)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, cần 200", rec.Code)
	}
	if strings.Contains(rec.Body.String(), `"items":null`) {
		t.Errorf("items null — web phải phân biệt null với []: %s", rec.Body.String())
	}
	_, items, page := decodePage(t, rec)
	if len(items) != 0 || page.Total != 0 {
		t.Errorf("items=%d total=%d, cần 0 và 0", len(items), page.Total)
	}
}

// TestTradingRead_ViThe — 07-19. Route vị thế dùng **đúng** guard của 07-17 và
// trả giá vốn/phí dạng decimal string.
func TestTradingRead_ViThe(t *testing.T) {
	store := &fakeReportStore{
		positions: []*entity.OpenPosition{
			{
				SubAccountNo: "045C100001-1", ContractCode: "ZLEK25", Side: entity.SideBuy,
				OpenQuantity: 1, AvgCostPrice: decimal.RequireFromString("1040.5"),
				TotalFeeVND: decimal.RequireFromString("25"),
			},
		},
	}
	h, tok := newReadHandler(t, store, map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A"},
	})

	t.Run("tiền và giá vốn là string, có 4 chữ số thập phân", func(t *testing.T) {
		rec := doRead(t, h, "/api/v1/trading/reports/positions?sub_account_no=045C100001-1", tok)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d (%s)", rec.Code, rec.Body.String())
		}
		// Giá trị LITERAL: `decimal.String()` sẽ ra "1040.5" và mất scale.
		for _, want := range []string{`"avg_cost_price":"1040.5000"`, `"total_fee_vnd":"25.0000"`} {
			if !strings.Contains(rec.Body.String(), want) {
				t.Errorf("thiếu %s trong body: %s", want, rec.Body.String())
			}
		}
		if !strings.Contains(rec.Body.String(), `"side":"BUY"`) {
			t.Errorf("thiếu side BUY: %s", rec.Body.String())
		}
		// Handler phải truyền đúng tiểu khoản đã qua guard xuống store.
		if store.gotSub != "045C100001-1" {
			t.Errorf("store nhận sub = %q, cần 045C100001-1", store.gotSub)
		}
	})

	t.Run("không có trường P&L trong DTO", func(t *testing.T) {
		rec := doRead(t, h, "/api/v1/trading/reports/positions?sub_account_no=045C100001-1", tok)
		// Thiếu hệ số nhân (`commodities.contract_size` rỗng) nên báo P&L = 0 là
		// khẳng định sai. Trường đó không được tồn tại trong API.
		for _, banned := range []string{"pnl", "PnL", "unrealized", "realized"} {
			if strings.Contains(rec.Body.String(), banned) {
				t.Errorf("DTO chứa %q dù chưa có hệ số nhân: %s", banned, rec.Body.String())
			}
		}
	})

	t.Run("tiểu khoản của người khác thì 403, cùng mã", func(t *testing.T) {
		a := doRead(t, h, "/api/v1/trading/reports/positions?sub_account_no=045C999999-9", tok)
		if a.Code != http.StatusForbidden {
			t.Fatalf("status = %d, cần 403", a.Code)
		}
		code, _, _ := decodePage(t, a)
		if code != ErrCodeTradeForbidden {
			t.Errorf("mã lỗi = %q, cần %q", code, ErrCodeTradeForbidden)
		}
	})

	t.Run("thiếu token thì 401", func(t *testing.T) {
		rec := doRead(t, h, "/api/v1/trading/reports/positions?sub_account_no=045C100001-1", "")
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, cần 401", rec.Code)
		}
	})
}
