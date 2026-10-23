package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TestParamsEnumDungGiuaGoVaTS chặn **trôi lệch enum** giữa server (Go) và
// màn hàng hóa (TypeScript) — lỗi 09-38.
//
// Bối cảnh: đặc tả nghiệp vụ ghi tiền tệ gốc là "CYN" nhưng bảng
// `currency_exchange_rates` (ISO 4217) dùng "CNY" ⇒ nếu 2 bên lệch, người dùng
// chọn được giá trị mà server từ chối (400 vô lý), hoặc tệ hơn — server nhận
// giá trị sai và tính sai ký quỹ. Enum lệch cũng làm UI hiển thị mà lưu thì
// lỗi, người dùng không tin màn nữa.
//
// Cơ chế: **quét source** (không cần DB, đúng khuôn
// `TestWebStyleDungDesignSystem` / `TestXoaDungLieuDevLaDauLieuChung`) — đọc
// tập giá trị ở `params_handler.go` và ở `page.tsx`, so **tập** (không so
// thứ tự) hai bên. Không dùng import chéo (plan cấm abstraction dùng chung).
//
// Ranh giới: chỉ enum của màn hàng hóa. Màn hợp đồng (09-39) có bộ riêng.
var paramsEnumSets = []struct {
	name    string
	goVar   string
	tsConst string
	// tsFile - file TS chứa hằng (rỗng = màn hàng hóa `page.tsx`).
	tsFile string
	// tsDir - thư mục chứa file TS (rỗng = `commodities`).
	tsDir string
}{
	{"Nhóm hàng hóa", "commodityGroups", "COMMODITY_GROUPS", "", ""},
	{"Sở giao dịch", "commodityExchanges", "COMMODITY_EXCHANGES", "", ""},
	{"Tiền tệ", "commodityCurrencies", "COMMODITY_CURRENCIES", "", ""},
	{"Trạng thái", "commodityStatuses", "COMMODITY_STATUSES", "", ""},
	{"Loại biên độ", "commodityPriceLimitTypes", "PRICE_LIMIT_TYPES", "", ""},
	// 09-39: trạng thái CK của hợp đồng (file tab thứ 2).
	{"Trạng thái CK", "contractStatuses", "CONTRACT_STATUSES", "contracts-tab.tsx", ""},
	// 09-41: enum rổ hệ số ký quỹ (màn `margin-baskets`).
	{"Tính chất rổ", "marginBasketNatures", "NATURES", "page.tsx", "margin-baskets"},
	{"Trạng thái rổ", "marginBasketStatuses", "STATUSES", "page.tsx", "margin-baskets"},
	// 09-46: bỏ "Trạng thái duyệt" (APPROVALS + marginBasketApprovalStatuses) —
	// không còn đường duyệt, cột PENDING vĩnh viễn là sự thật giả.
	// 09-42: enum rổ hạn mức vị thế (màn `limit-baskets`).
	{"Tính chất rổ hạn mức", "positionLimitNatures", "NATURES", "page.tsx", "limit-baskets"},
	{"Trạng thái rổ hạn mức", "positionLimitStatuses", "STATUSES", "page.tsx", "limit-baskets"},
	{"Loại tham chiếu", "positionLimitRefTypes", "REF_TYPES", "items-tab.tsx", "limit-baskets"},
	// 09-44: enum biểu phí (màn `fees`).
	{"Loại biểu phí", "feeTypes", "FEE_TYPES", "page.tsx", "fees"},
	{"Tính chất biểu phí", "feeNatures", "FEE_NATURES", "page.tsx", "fees"},
	{"Phạm vi áp dụng", "feeScopes", "FEE_SCOPES", "page.tsx", "fees"},
	{"Loại quy định", "feeCalcTypes", "FEE_CALC_TYPES", "page.tsx", "fees"},
	{"Cách tính", "feeCalcModes", "FEE_CALC_MODES", "page.tsx", "fees"},
	{"Tính theo", "feeCalcBases", "FEE_CALC_BASES", "page.tsx", "fees"},
	{"Trạng thái biểu phí", "feeStatuses", "FEE_STATUSES", "page.tsx", "fees"},
	{"Kênh giao dịch", "feeChannels", "FEE_CHANNELS", "page.tsx", "fees"},
	{"Loại lệnh", "feeOrderSides", "FEE_ORDER_SIDES", "page.tsx", "fees"},
	{"Loại tham chiếu biểu phí", "feeRefTypes", "FEE_REF_TYPES", "details-tab.tsx", "fees"},
	// 09-47: enum loại hình tài khoản (màn `account-types`).
	{"Loại tài khoản", "accountTypeCategories", "CATEGORY_OPTIONS", "page.tsx", "account-types"},
	{"Tính chất loại hình TK", "accountTypeNatures", "NATURE_OPTIONS", "page.tsx", "account-types"},
	{"Loại TK áp dụng", "accountTypeSubtypes", "SUBTYPE_OPTIONS", "page.tsx", "account-types"},
	{"Trạng thái loại hình TK", "accountTypeStatuses", "STATUS_OPTIONS", "page.tsx", "account-types"},
}

func TestParamsEnumDungGiuaGoVaTS(t *testing.T) {
	root := filepath.Join("..", "..")
	goPath := filepath.Join(root, "internal", "delivery", "http", "params_handler.go")
	goBody, err := os.ReadFile(goPath)
	if err != nil {
		t.Skipf("không đọc được %s (%v) — bỏ qua kiểm enum", goPath, err)
	}
	// cache nội dung TS theo file (mặc định = màn hàng hóa).
	tsCache := map[string]string{}
	readTS := func(dir, file string) string {
		if file == "" {
			file = "page.tsx"
		}
		if dir == "" {
			dir = "commodities"
		}
		key := dir + "/" + file
		if body, ok := tsCache[key]; ok {
			return body
		}
		p := filepath.Join(root, "web", "src", "app", "backoffice", "params", dir, file)
		body, err := os.ReadFile(p)
		if err != nil {
			tsCache[key] = ""
			return ""
		}
		tsCache[key] = string(body)
		return tsCache[key]
	}

	for _, set := range paramsEnumSets {
		goVals := goEnumValues(string(goBody), set.goVar)
		tsVals := tsEnumValues(readTS(set.tsDir, set.tsFile), set.tsConst)
		if len(goVals) == 0 {
			t.Errorf("%s: không tìm thấy tập Go `%s` trong params_handler.go", set.name, set.goVar)
			continue
		}
		if len(tsVals) == 0 {
			t.Errorf("%s: không tìm thấy tập TS `%s` trong page.tsx", set.name, set.tsConst)
			continue
		}
		if !sameSet(goVals, tsVals) {
			t.Errorf("%s: enum lệch giữa Go và TS.\n  Go (%s): %s\n  TS (%s): %s\n"+
				"Sửa để hai bên khớp — UI chỉ chọn được giá trị server chấp nhận.",
				set.name, set.goVar, strings.Join(goVals, ", "),
				set.tsConst, strings.Join(tsVals, ", "))
		}
	}
}

// goEnumValues lấy các giá trị chuỗi trong map Go `name = map[string]bool{...}`.
func goEnumValues(body, varName string) []string {
	// Khoá có thể được gofmt căn chỉnh (`commodityStatuses        = ...`) ⇒ regex.
	loc := regexp.MustCompile(`(?m)\b` + regexp.QuoteMeta(varName) + `\s*=\s*map\[string\]bool\{`).FindStringIndex(body)
	if loc == nil {
		return nil
	}
	rest := body[loc[0]:]
	// Map có thể nằm gọn 1 dòng ⇒ cắt tại `}` ĐẦU TIÊN sau khoá.
	end := strings.Index(rest, "}")
	if end < 0 {
		return nil
	}
	block := rest[:end]
	// Bỏ dòng comment (trong comment có thể nhắc tập giá trị khác).
	var kept []string
	for _, line := range strings.Split(block, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			continue
		}
		kept = append(kept, line)
	}
	re := regexp.MustCompile(`"([^"]+)"`)
	matches := re.FindAllStringSubmatch(strings.Join(kept, "\n"), -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m[1])
	}
	return out
}

// tsEnumValues lấy giá trị trong mảng TS `const NAME = [ ... ] as const;`.
// Mảng dạng object ⇒ lấy `value: '...'`; mảng dạng chuỗi ⇒ lấy mọi literal.
func tsEnumValues(body, constName string) []string {
	start := strings.Index(body, "const "+constName+" = [")
	if start < 0 {
		return nil
	}
	rest := body[start:]
	end := strings.Index(rest, "] as const;")
	if end < 0 {
		return nil
	}
	block := rest[:end]
	re := regexp.MustCompile(`value:\s*'([^']+)'`)
	matches := re.FindAllStringSubmatch(block, -1)
	if len(matches) == 0 {
		re = regexp.MustCompile(`'([^']+)'`)
		matches = re.FindAllStringSubmatch(block, -1)
	}
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m[1])
	}
	return out
}

// sameSet so sánh hai tập giá trị (không quan tâm thứ tự, có phân biệt trùng).
func sameSet(a, b []string) bool {
	sa := append([]string(nil), a...)
	sb := append([]string(nil), b...)
	sort.Strings(sa)
	sort.Strings(sb)
	if len(sa) != len(sb) {
		return false
	}
	for i := range sa {
		if sa[i] != sb[i] {
			return false
		}
	}
	return true
}

// TestParamsKyTuThangHopDongDungGiuaGoVaTS chặn trôi lệch **bảng ký tự tháng
// đáo hạn** giữa Go và TypeScript (09-39).
//
// Vì sao cần riêng: mã HĐ = 3 ký tự HH + **ký tự tháng** + 2 số năm ⇒ tháng
// đến hạn được **diễn giải từ mã**. Lệch 1 ký tự ⇒ server nhận tháng sai mà
// UI vẫn hiển thị đúng ⇒ ký quỹ/tiêu hạn tính sai mà không ai thấy.
//
// Guard này khoá **cả tập ký tự lẫn số tháng ánh xạ** (không chỉ tập ký tự).
func TestParamsKyTuThangHopDongDungGiuaGoVaTS(t *testing.T) {
	root := filepath.Join("..", "..")
	goPath := filepath.Join(root, "internal", "delivery", "http", "params_handler.go")
	tsPath := filepath.Join(root, "web", "src", "app", "backoffice", "params", "commodities", "contracts-tab.tsx")
	goBody, err := os.ReadFile(goPath)
	if err != nil {
		t.Skipf("không đọc được %s (%v) — bỏ qua", goPath, err)
	}
	tsBody, err := os.ReadFile(tsPath)
	if err != nil {
		t.Skipf("không đọc được %s (%v) — bỏ qua", tsPath, err)
	}

	goPairs := monthCodePairs(string(goBody), "contractMonthCodes")
	tsPairs := monthCodePairs(string(tsBody), "CONTRACT_MONTH_BY_CODE")
	if len(goPairs) == 0 {
		t.Errorf("không tìm thấy bảng ký tự tháng Go `contractMonthCodes`")
		return
	}
	if len(tsPairs) == 0 {
		t.Errorf("không tìm thấy bảng ký tự tháng TS `CONTRACT_MONTH_BY_CODE`")
		return
	}
	for code, month := range goPairs {
		got, ok := tsPairs[code]
		if !ok {
			t.Errorf("ký tự tháng %q có ở Go (%d tháng) nhưng thiếu ở TS", code, month)
			continue
		}
		if got != month {
			t.Errorf("ký tự tháng %q lệch: Go = %d tháng, TS = %d tháng", code, month, got)
		}
	}
	for code, month := range tsPairs {
		if _, ok := goPairs[code]; !ok {
			t.Errorf("ký tự tháng %q có ở TS (%d tháng) nhưng thiếu ở Go", code, month)
		}
	}
}

// monthCodePairs trả cặp ký tự tháng → số tháng từ map Go (`'F': 1`) hoặc
// object TS (`F: 1`).
func monthCodePairs(body, name string) map[string]int {
	start := strings.Index(body, name)
	if start < 0 {
		return nil
	}
	rest := body[start:]
	end := strings.Index(rest, "}")
	if end < 0 {
		return nil
	}
	block := rest[:end]
	re := regexp.MustCompile(`'?([A-Z])'?\s*:\s*(\d+)`)
	matches := re.FindAllStringSubmatch(block, -1)
	out := make(map[string]int, len(matches))
	for _, m := range matches {
		n, err := strconv.Atoi(m[2])
		if err != nil {
			continue
		}
		out[m[1]] = n
	}
	return out
}
