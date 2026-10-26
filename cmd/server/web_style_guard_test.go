package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestWebStyleDungDesignSystem chặn tái phạm lỗi 09-37.
//
// Bối cảnh: 3 màn `backoffice/params` (system/currency/members) dựng lại ở 09-33/09-34/09-36
// bằng **inline style + hex cứng** (48/51/56 hex mỗi file) ⇒ bypass class house của
// repo (`web/src/app/globals.css`) ⇒ **hỏng theme**: hex cứng không đi theo token nên
// màn KHÔNG đổi màu khi bật `.light-mode`. 09-37 đã chuyển 3 màn sang class house
// (`bo-*` + `var(--…)`) và ghi rule vào `AGENTS.md` + `LRN-2026-0024`.
//
// Test này là **cơ chế chặn** cho rule đó, đúng khuôn của
// `TestXoaDungLieuDevLaDauLieuChung` (quét source, không cần DB ⇒ fail cả khi
// `DB_HOST` unset — đúng lúc reviewer cần nhất).
//
// Ranh giới: các màn đã chuyển. `loan-products` còn hex ⇒ TODO: mở rộng
// danh sách khi màn đó được chuẩn hoá.
var fdsStyleScreens = []string{
	"params/system/page.tsx",
	"params/currency/page.tsx",
	"params/members/page.tsx",
	// 09-38: màn hàng hóa dựng lại bằng class house (`.bo-*` + `var(--…)`).
	"params/commodities/page.tsx",
	// 09-39: tab thứ 2 "Hợp đồng" (file riêng, cùng thư mục).
	"params/commodities/contracts-tab.tsx",
	// 09-41: màn "Rổ hệ số ký quỹ" (2 tab: file røi + tab con).
	"params/margin-baskets/page.tsx",
	"params/margin-baskets/items-tab.tsx",
	// 09-42: màn "Rổ hạn mức" (2 tab: file røi + tab con).
	"params/limit-baskets/page.tsx",
	"params/limit-baskets/items-tab.tsx",
	// 09-44: màn "Biểu phí" (2 tab: file røi + tab con).
	"params/fees/page.tsx",
	"params/fees/details-tab.tsx",
	// 09-47: màn "Loại hình tài khoản" (2 tab: file røi + tab con).
	"params/account-types/page.tsx",
	// 09-48: bỏ tab "Chờ duyệt" — approvals-tab.tsx XOÁ, chỉ page.tsx còn lại.
	// 09-53: màn Khách hàng dựng lại bằng class house (danh sách 18 cột +
	// form 29 trường Thông tin chung).
	"customers/page.tsx",
	"customers/create/page.tsx",
	// 09-54: màn chi tiết khách hàng (8 tab: chữ ký, SMS/Email, tiểu khoản,
	// hàng hóa tree, tài khoản NH, người ủy quyền, dịch vụ online).
	"customers/[id]/page.tsx",
	// 09-56: form 29 trường dùng chung cho tạo mới + tab "Thông tin chung".
	"customers/CustomerGeneralInfoForm.tsx",
	// 09-56: tab bar 8 tab chi tiết (controlled mode từ màn chi tiết).
	"customers/CustomerDetailTabs.tsx",
	// 09-60: CustomerForm dùng chung create+edit (10 tab) — đưa vào guard.
	"../customers/edit/CustomerForm.tsx",
}

// Mẫu cấm: màu/size viết cứng thay vì lấy từ class house / token.
var fdsStylePatterns = []*regexp.Regexp{
	// Hex literal: #fff, #0ecb81, #0ecb81ff
	regexp.MustCompile(`(?i)#[0-9a-f]{3,8}\b`),
	// Hàm màu: rgb(), rgba(), hsl(), hsla()
	regexp.MustCompile(`(?i)\b(rgba?|hsla?)\(`),
	// style={{ ... }} chứa thuộc tính màu (inline layout vẫn được phép)
	regexp.MustCompile(`(?is)style=\{\{[^}]*\b(background|backgroundColor|color|boxShadow|borderColor|border)\s*:`),
}

func TestWebStyleDungDesignSystem(t *testing.T) {
	webRoot := filepath.Join("..", "..", "web", "src", "app", "backoffice")
	if _, err := os.Stat(webRoot); err != nil {
		t.Skipf("không thấy thư mục web (%v) — bỏ qua kiểm style", err)
	}

	for _, screen := range fdsStyleScreens {
		path := filepath.Join(webRoot, filepath.FromSlash(screen))
		body, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("đọc %s: %v", path, err)
			continue
		}
		for _, re := range fdsStylePatterns {
			if m := re.Find(body); m != nil {
				line := 1 + strings.Count(string(body[:mIndex(body, m)]), "\n")
				t.Errorf("%s dòng %d: màu/size viết cứng (%q) ⇒ bypass class house "+
					"(.bo-*) và token (var(--…)) ⇒ màn KHÔNG đổi theo light-mode. "+
					"Dùng class có sẵn trong globals.css (xem docs/fcom-design-system-guidelines.md).",
					screen, line, string(m))
			}
		}
	}
}

// mIndex trả về vị trí byte đầu tiên của m trong body.
func mIndex(body []byte, m []byte) int {
	return strings.Index(string(body), string(m))
}
