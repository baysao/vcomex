package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// 07-15 — AC-3 (tầng HTTP): GTD phải kèm ngày hết hạn, và lỗi phải do CODE trả về
// chứ không phải do PostgreSQL từ chối bằng CHECK (bài học 09-24).

func postBrokerOrder(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	mux := ordersTestMux()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/backoffice/broker-orders", strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

const gtdBaseBody = `{
  "sub_account_no": "045C000123-1",
  "customer_id": "CUST-0001",
  "side": "BUY",
  "order_type": "LO",
  "contract_code": "ZLEK26",
  "quantity": 2,
  "price": "1040.5000",
  "time_in_force": "GTD",
  "maker_id": "user-001"
}`

// GTD thiếu expire_date => 400, không phải 422 của PostgreSQL.
func TestOrdersHandler_GTD_RequiresExpireDate(t *testing.T) {
	rec := postBrokerOrder(t, gtdBaseBody)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GTD thieu expire_date: got %d want 400; body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "expire_date") {
		t.Errorf("thong bao phai noi ro expire_date; body=%s", rec.Body.String())
	}
}

func TestOrdersHandler_GTD_RejectsMalformedExpireDate(t *testing.T) {
	rec := postBrokerOrder(t, strings.Replace(
		gtdBaseBody, `"time_in_force": "GTD"`, `"time_in_force": "GTD", "expire_date": "31/12/2026"`, 1))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expire_date sai dinh dang: got %d want 400; body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "RFC3339") {
		t.Errorf("thong bao phai noi ro dinh dang RFC3339; body=%s", rec.Body.String())
	}
}

// GTD đủ ngày hết hạn => tạo được, và response phản ánh TIF + ngày.
func TestOrdersHandler_GTD_AcceptsWithExpireDate(t *testing.T) {
	expire := time.Now().Add(72 * time.Hour).UTC().Truncate(time.Second)
	body := strings.Replace(gtdBaseBody, `"time_in_force": "GTD"`,
		`"time_in_force": "GTD", "expire_date": "`+expire.Format(time.RFC3339)+`"`, 1)

	rec := postBrokerOrder(t, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("GTD hop le bi tu choi: got %d want 200; body=%s", rec.Code, rec.Body.String())
	}

	var env struct {
		Data struct {
			TimeInForce string `json:"time_in_force"`
			ExpireDate  string `json:"expire_date"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v body=%s", err, rec.Body.String())
	}
	if env.Data.TimeInForce != "GTD" {
		t.Errorf("response time_in_force = %q, want GTD", env.Data.TimeInForce)
	}
	if env.Data.ExpireDate == "" {
		t.Error("response phai tra expire_date cho lenh GTD")
	}
}

// Hồi quy: TIF khác GTD vẫn tạo được và KHÔNG bị đòi ngày hết hạn.
func TestOrdersHandler_NonGTD_StillWorksWithoutExpireDate(t *testing.T) {
	for _, tif := range []string{"DAY", "GTC", "IOC", "FOK"} {
		t.Run("TIF="+tif, func(t *testing.T) {
			body := strings.Replace(gtdBaseBody, `"time_in_force": "GTD"`, `"time_in_force": "`+tif+`"`, 1)
			rec := postBrokerOrder(t, body)
			if rec.Code != http.StatusOK {
				t.Fatalf("TIF=%s phai tao duoc: got %d; body=%s", tif, rec.Code, rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), "expire_date") {
				t.Errorf("TIF=%s khong nen tra expire_date; body=%s", tif, rec.Body.String())
			}
		})
	}
}

// GTD với ngày đã qua => 400 (domain chặn, không phải DB).
func TestOrdersHandler_GTD_RejectsPastExpireDate(t *testing.T) {
	past := time.Now().Add(-24 * time.Hour).UTC().Truncate(time.Second)
	body := strings.Replace(gtdBaseBody, `"time_in_force": "GTD"`,
		`"time_in_force": "GTD", "expire_date": "`+past.Format(time.RFC3339)+`"`, 1)

	rec := postBrokerOrder(t, body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GTD voi ngay qua phai bi tu choi: got %d want 400; body=%s", rec.Code, rec.Body.String())
	}
}

// time_in_force lạ vẫn bị chặn như trước.
func TestOrdersHandler_UnknownTIF_Rejected(t *testing.T) {
	rec := postBrokerOrder(t, strings.Replace(
		gtdBaseBody, `"time_in_force": "GTD"`, `"time_in_force": "GTX"`, 1))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("TIF la: got %d want 400; body=%s", rec.Code, rec.Body.String())
	}
}
