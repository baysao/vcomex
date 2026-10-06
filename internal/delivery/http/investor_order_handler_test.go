package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

// fakeOwnership là store giả cho guard. Cố ý KHÔNG dùng PG ở tầng handler: guard
// phải đúng với bất kỳ nguồn dữ liệu nào, còn tính đúng của SQL đã có test riêng
// trên PostgreSQL thật (`TestPgInvestorOwnership_*`).
type fakeOwnership struct {
	recs map[string]*port.InvestorOwnershipRecord
	err  error // nếu khác nil ⇒ mọi lời gọi trả lỗi này (mô phỏng DB down)
}

func (f *fakeOwnership) FindOwnershipBySubAccount(_ context.Context, sub string) (*port.InvestorOwnershipRecord, error) {
	if f.err != nil {
		return nil, f.err
	}
	rec, ok := f.recs[sub]
	if !ok {
		return nil, port.ErrInvestorOwnershipNotFound
	}
	return rec, nil
}

func newTradeTestHandler(t *testing.T, own port.InvestorOwnershipPort) (*InvestorOrderHandler, *security.TokenIssuer) {
	t.Helper()
	issuer, err := security.NewTokenIssuer("trade-test-secret-du-manh-01")
	if err != nil {
		t.Fatalf("NewTokenIssuer: %v", err)
	}
	return NewInvestorOrderHandler(own, issuer), issuer
}

func issueToken(t *testing.T, issuer *security.TokenIssuer, userID, role string) string {
	t.Helper()
	tok, _, err := issuer.Issue(userID, role, time.Hour)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	return tok
}

func doTradeReq(t *testing.T, h *InvestorOrderHandler, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	switch {
	case strings.HasSuffix(path, "/cancel-all"):
		h.CancelAll(rec, r)
	case strings.HasSuffix(path, "/cancel"):
		h.CancelOrder(rec, r)
	case strings.HasSuffix(path, "/modify"):
		h.ModifyOrder(rec, r)
	default:
		h.PlaceOrder(rec, r)
	}
	return rec
}

func envelopeCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	// Envelope §1.3 đặt `code` ở **cấp gốc**, không phải trong `data`.
	var env struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("response khong phai JSON hop le: %v (%s)", err, rec.Body.String())
	}
	return env.Code
}

const validPlaceBody = `{"sub_account_no":"045C100001-1","contract_code":"ZLEK25","side":"BUY","order_type":"LO","price":"1040.5","quantity":"3","time_in_force":"DAY"}`

// TestTradeOrder_AC1_CapHaiChieu — AC-1 đòi **cả hai chiều**: chủ hợp lệ thì qua
// guard, và tiểu khoản của người khác thì phải bị chặn. Chỉ kiểm chiều dễ thì
// guard có thể chặn nhầm mọi thứ mà vẫn xanh.
func TestTradeOrder_AC1_CapHaiChieu(t *testing.T) {
	own := &fakeOwnership{recs: map[string]*port.InvestorOwnershipRecord{
		// sub của investor A (user 9)
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A", IsCallTrading: false},
		// sub của investor B (user 77)
		"045C200002-1": {UserID: 77, CustomerID: "CUST-B", IsCallTrading: false},
	}}
	h, issuer := newTradeTestHandler(t, own)
	tokenA := issueToken(t, issuer, "9", InvestorRoleClaim)

	t.Run("chu tieu khan cua chinh A qua guard", func(t *testing.T) {
		rec := doTradeReq(t, h, "POST", "/api/v1/trading/orders", tokenA, validPlaceBody)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, cần 422 (đã qua guard, chưa có đường đặt lệnh)", rec.Code)
		}
		if code := envelopeCode(t, rec); code != ErrCodeTradeNotReady {
			t.Errorf("code = %q, cần %q", code, ErrCodeTradeNotReady)
		}
	})

	t.Run("A khong the dat lenh cua B", func(t *testing.T) {
		body := strings.Replace(validPlaceBody, "045C100001-1", "045C200002-1", 1)
		rec := doTradeReq(t, h, "POST", "/api/v1/trading/orders", tokenA, body)
		if rec.Code != http.StatusForbidden {
			t.Errorf("status = %d, cần 403", rec.Code)
		}
		if code := envelopeCode(t, rec); code != ErrCodeTradeForbidden {
			t.Errorf("code = %q, cần %q", code, ErrCodeTradeForbidden)
		}
	})
}

// TestTradeOrder_AC1_ChongEnumeration — tiểu khoản KHÔNG tồn tại và tiểu khoản của
// người khác phải trả **cùng status + cùng mã lỗi**. Tách mã là để client dò ra
// được tiểu khoản nào có thật.
func TestTradeOrder_AC1_ChongEnumeration(t *testing.T) {
	own := &fakeOwnership{recs: map[string]*port.InvestorOwnershipRecord{
		"045C200002-1": {UserID: 77, CustomerID: "CUST-B"},
	}}
	h, issuer := newTradeTestHandler(t, own)
	tokenA := issueToken(t, issuer, "9", InvestorRoleClaim)

	var status int
	var code string
	for i, sub := range []string{"045C999999-9", "045C200002-1"} {
		body := strings.Replace(validPlaceBody, "045C100001-1", sub, 1)
		rec := doTradeReq(t, h, "POST", "/api/v1/trading/orders", tokenA, body)
		s, c := rec.Code, envelopeCode(t, rec)
		if i == 0 {
			status = s
			code = c
			continue
		}
		if s != status || c != code {
			t.Errorf("phải giống nhau: không-tồn-tại=(%d,%s) vs của-người-khác=(%d,%s)", status, code, s, c)
		}
	}
	if status != http.StatusForbidden {
		t.Errorf("status chung = %d, cần 403", status)
	}
}

// TestTradeOrder_AC1_UnresolvedCungMa — khách chưa gắn `users.user_id` là dữ liệu
// bẩn, KHÔNG phải "không tồn tại", nhưng phía client vẫn phải thấy giống nhau.
func TestTradeOrder_AC1_UnresolvedCungMa(t *testing.T) {
	h, issuer := newTradeTestHandler(t, &unresolvedOwnership{})
	tokenA := issueToken(t, issuer, "9", InvestorRoleClaim)

	rec := doTradeReq(t, h, "POST", "/api/v1/trading/orders", tokenA, validPlaceBody)
	if rec.Code != http.StatusForbidden || envelopeCode(t, rec) != ErrCodeTradeForbidden {
		t.Errorf("got (%d,%s), cần (403,%s)", rec.Code, envelopeCode(t, rec), ErrCodeTradeForbidden)
	}
}

type unresolvedOwnership struct{}

func (unresolvedOwnership) FindOwnershipBySubAccount(context.Context, string) (*port.InvestorOwnershipRecord, error) {
	return nil, port.ErrInvestorOwnershipUnresolved
}

// TestTradeOrder_SaiQuanThe — token hợp lệ nhưng role không phải INVESTOR (ví dụ
// Backoffice) ⇒ 403. Đây là ranh giới giữa hai quần thể.
func TestTradeOrder_SaiQuanThe(t *testing.T) {
	own := &fakeOwnership{recs: map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A"},
	}}
	h, issuer := newTradeTestHandler(t, own)
	adminTok := issueToken(t, issuer, "3", "ROLE_ADMIN")

	rec := doTradeReq(t, h, "POST", "/api/v1/trading/orders", adminTok, validPlaceBody)
	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, cần 403", rec.Code)
	}
}

// TestTradeOrder_ThieuToken — không có Bearer ⇒ 401.
func TestTradeOrder_ThieuToken(t *testing.T) {
	own := &fakeOwnership{recs: map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A"},
	}}
	h, _ := newTradeTestHandler(t, own)
	rec := doTradeReq(t, h, "POST", "/api/v1/trading/orders", "", validPlaceBody)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, cần 401", rec.Code)
	}
	if code := envelopeCode(t, rec); code != ErrCodeTradeUnauthorized {
		t.Errorf("code = %q, cần %q", code, ErrCodeTradeUnauthorized)
	}
}

// TestTradeOrder_AC2_CallPIN — Q5 đã chốt: call_pin chỉ bắt buộc khi khách giao
// dịch qua điện thoại. Phải kiểm CẢ HAI nhánh, nếu không thì "luôn bắt buộc" và
// "không bao giờ bắt buộc" đều xanh.
func TestTradeOrder_AC2_CallPIN(t *testing.T) {
	cases := []struct {
		name       string
		isCallTrdg bool
		recPIN     string
		bodyPIN    string
		wantStatus int
	}{
		{"điện thoại + thiếu PIN ⇒ chặn", true, "123456", "", http.StatusUnauthorized},
		{"điện thoại + sai PIN ⇒ chặn", true, "123456", "999999", http.StatusUnauthorized},
		{"điện thoại + đúng PIN ⇒ qua guard", true, "123456", "123456", http.StatusUnprocessableEntity},
		{"không điện thoại + không PIN ⇒ qua", false, "", "", http.StatusUnprocessableEntity},
		{"không điện thoại + có PIN ⇒ vẫn qua", false, "", "123456", http.StatusUnprocessableEntity},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			own := &fakeOwnership{recs: map[string]*port.InvestorOwnershipRecord{
				"045C100001-1": {UserID: 9, CustomerID: "CUST-A", CallPIN: tc.recPIN, IsCallTrading: tc.isCallTrdg},
			}}
			h, issuer := newTradeTestHandler(t, own)
			token := issueToken(t, issuer, "9", InvestorRoleClaim)

			body := validPlaceBody
			if tc.bodyPIN != "" {
				body = strings.TrimSuffix(body, "}") + `,"call_pin":"` + tc.bodyPIN + `"}`
			}
			rec := doTradeReq(t, h, "POST", "/api/v1/trading/orders", token, body)
			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, cần %d (body=%s)", rec.Code, tc.wantStatus, body)
			}
		})
	}
}

// TestTradeOrder_LoiDauVao — body sai phải 400, KHÔNG được 500 và KHÔNG được rơi
// xuống 422 chung chung (client cần biết mình sai).
func TestTradeOrder_LoiDauVao(t *testing.T) {
	own := &fakeOwnership{recs: map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A"},
	}}
	h, issuer := newTradeTestHandler(t, own)
	token := issueToken(t, issuer, "9", InvestorRoleClaim)

	cases := map[string]string{
		"thiếu contract_code": `{"sub_account_no":"045C100001-1","side":"BUY","order_type":"LO","price":"1","quantity":"1"}`,
		"thiếu side":          `{"sub_account_no":"045C100001-1","contract_code":"ZLEK25","order_type":"LO","price":"1","quantity":"1"}`,
		"thiếu price":         `{"sub_account_no":"045C100001-1","contract_code":"ZLEK25","side":"BUY","order_type":"LO","quantity":"1"}`,
		"giá là số JSON thô":  `{"sub_account_no":"045C100001-1","contract_code":"ZLEK25","side":"BUY","order_type":"LO","price":1040.5,"quantity":"1"}`,
		"JSON hỏng":           `{khong phai json`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			rec := doTradeReq(t, h, "POST", "/api/v1/trading/orders", token, body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, cần 400", rec.Code)
			}
		})
	}
}

// TestTradeOrder_AC5_DeuFailClosed — các route hủy/sửa/hủy-tất-cả cũng phải qua
// guard thật (chặn sai chủ ở 403) rồi mới trả 422. Nếu route nào trả 422 luôn mà
// không guard thì AC-1/AC-5 chỉ là hình vẽ.
func TestTradeOrder_AC5_DeuFailClosed(t *testing.T) {
	own := &fakeOwnership{recs: map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A"},
		"045C200002-1": {UserID: 77, CustomerID: "CUST-B"},
	}}
	h, issuer := newTradeTestHandler(t, own)
	tokenA := issueToken(t, issuer, "9", InvestorRoleClaim)
	mine := `{"sub_account_no":"045C100001-1"}`
	theirs := `{"sub_account_no":"045C200002-1"}`

	routes := []struct {
		path string
	}{
		{"/api/v1/trading/orders/CLI-1/cancel"},
		{"/api/v1/trading/orders/CLI-1/modify"},
		{"/api/v1/trading/orders/cancel-all"},
	}
	for _, rt := range routes {
		t.Run(rt.path, func(t *testing.T) {
			rec := doTradeReq(t, h, "POST", rt.path, tokenA, mine)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Errorf("lệnh của chính mình: status = %d, cần 422", rec.Code)
			}
			rec = doTradeReq(t, h, "POST", rt.path, tokenA, theirs)
			if rec.Code != http.StatusForbidden {
				t.Errorf("lệnh của người khác: status = %d, cần 403 (guard phải chạy)", rec.Code)
			}
		})
	}
}

// TestTradeOrder_LoiHaTangLa500 — lỗi hạ tầng khi tra cứu quyền sở hữu KHÔNG được
// đổi thành 403 (client sẽ tưởng mình không có quyền rồi ngừng thử).
func TestTradeOrder_LoiHaTangLa500(t *testing.T) {
	own := &fakeOwnership{err: errors.New("connection refused")}
	h, issuer := newTradeTestHandler(t, own)
	token := issueToken(t, issuer, "9", InvestorRoleClaim)

	rec := doTradeReq(t, h, "POST", "/api/v1/trading/orders", token, validPlaceBody)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, cần 500 (lỗi hạ tầng ≠ mất quyền)", rec.Code)
	}
}

// TestTradeOrder_NotReadyLuonChacDienDau — sau khi qua guard, **mọi** route trả
// 422 `ERR_TRADE_005` và KHÔNG đụng lệnh nào. Test khẳng định checkpoint
// `option-b` không bị "vô tình" lái sang nhánh trả 200 ở một chỗ nào đó.
func TestTradeOrder_NotReadyLuonChacDienDau(t *testing.T) {
	own := &fakeOwnership{recs: map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A"},
	}}
	h, issuer := newTradeTestHandler(t, own)
	token := issueToken(t, issuer, "9", InvestorRoleClaim)

	// Mỗi route dùng ĐÚNG body của nó: decode bật `DisallowUnknownFields` nên
	// gửi `contract_code` tới route hủy sẽ 400 — đúng, không phải lỗi.
	cases := []struct{ path, body string }{
		{"/api/v1/trading/orders", validPlaceBody},
		{"/api/v1/trading/orders/CLI-1/cancel", `{"sub_account_no":"045C100001-1"}`},
		{"/api/v1/trading/orders/CLI-1/modify", `{"sub_account_no":"045C100001-1"}`},
		{"/api/v1/trading/orders/cancel-all", `{"sub_account_no":"045C100001-1"}`},
	}
	for _, tc := range cases {
		rec := doTradeReq(t, h, "POST", tc.path, token, tc.body)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d, cần 422 (không được có đường đặt lệnh)", tc.path, rec.Code)
		}
		if code := envelopeCode(t, rec); code != ErrCodeTradeNotReady {
			t.Errorf("%s: code = %q, cần %q", tc.path, code, ErrCodeTradeNotReady)
		}
		if !strings.Contains(rec.Body.String(), "chưa có đường đặt lệnh thật") {
			t.Errorf("%s: message phải nói rõ chưa sẵn sàng, không trả lời chung chung", tc.path)
		}
	}
}

// TestTradeOrder_UnknownFieldBiTuChoi — `DisallowUnknownFields`: route hủy nhận nhầm
// field của route đặt ⇒ 400, không bỏ qua im lặng (bỏ qua là cách client gửi sai
// mà không ai báo).
func TestTradeOrder_UnknownFieldBiTuChoi(t *testing.T) {
	own := &fakeOwnership{recs: map[string]*port.InvestorOwnershipRecord{
		"045C100001-1": {UserID: 9, CustomerID: "CUST-A"},
	}}
	h, issuer := newTradeTestHandler(t, own)
	token := issueToken(t, issuer, "9", InvestorRoleClaim)

	rec := doTradeReq(t, h, "POST", "/api/v1/trading/orders/CLI-1/cancel", token,
		`{"sub_account_no":"045C100001-1","contract_code":"ZLEK25"}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, cần 400 (field lạ phải bị từ chối)", rec.Code)
	}
}
