package entity

import (
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"
)

// TestAccountType_RatiosAreDecimalNotFloat khoá lại Rule #1 (09-27 Fact 9).
//
// Trước 09-27 ba trường này là `float64`. Hệ quả cụ thể, không chỉ là "dễ sai":
// `80.00` khi đi qua float64 rồi serialize ra JSON có thể thành
// `79.99999999999999` — ngưỡng ký quỹ sai lệch ở chữ số cuối, và mọi phép
// so sánh ngưỡng sau đó đều dựa trên số đã hỏng.
//
// Test này kiểm **cả hành vi JSON**, không chỉ kiểu Go: đổi kiểu mà quên sửa
// formatter ở client thì vẫn lộ ra ở đây, vì JSON phải ra chuỗi chứ không phải
// số — nếu là số thì client sẽ `Number(...)` nó và tái tạo đúng lỗi float.
func TestAccountType_RatiosAreDecimalNotFloat(t *testing.T) {
	at := AccountType{
		AccountTypeID:          "STD_MARGIN",
		AccountTypeName:        "Tài khoản ký quỹ tiêu chuẩn",
		Category:               "M",
		Nature:                 "NORMAL",
		MarginMaintenanceRatio: decimal.RequireFromString("80.00"),
		MarginCallPendingRatio: decimal.RequireFromString("70.00"),
		ForceCloseRatio:        decimal.RequireFromString("30.00"),
		TargetSubAccountType:   "STANDARD",
		Status:                 "ACTIVE",
	}

	// JSON phải ra **chuỗi** — không phải số. Đây là hợp đồng với client.
	raw, err := json.Marshal(at)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, field := range []string{
		"margin_maintenance_ratio", "margin_call_pending_ratio", "force_close_ratio",
	} {
		v, ok := out[field]
		if !ok {
			t.Fatalf("thiếu trường %s trong JSON: %s", field, raw)
		}
		s, isString := v.(string)
		if !isString {
			t.Errorf("%s phải là CHUỖI (Rule #1), thực tế là %T (%v) — "+
				"client sẽ phải Number() nó và tái tạo lỗi float", field, v, v)
			continue
		}
		// Giá trị phải khớp tuyệt đối, không làm tròn.
		want := map[string]string{
			"margin_maintenance_ratio": "80",
			"margin_call_pending_ratio": "70",
			"force_close_ratio":        "30",
		}[field]
		if s != want && s != want+".00" {
			t.Errorf("%s = %q, cần %q hoặc %q — mất chữ số là hỏng ngưỡng",
				field, s, want, want+".00")
		}
	}

	// Vòng đi-về: đọc lại từ JSON phải cho đúng decimal gốc (không trôi).
	var back AccountType
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal về entity: %v", err)
	}
	if !back.MarginMaintenanceRatio.Equal(at.MarginMaintenanceRatio) ||
		!back.MarginCallPendingRatio.Equal(at.MarginCallPendingRatio) ||
		!back.ForceCloseRatio.Equal(at.ForceCloseRatio) {
		t.Errorf("vòng đi–về JSON làm lệch ngưỡng: %+v", back)
	}
}