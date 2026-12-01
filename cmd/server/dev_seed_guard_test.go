package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestXoaDungLieuDevLaDauLieuChung chặn tái phạm lỗi 07-20.
//
// Bối cảnh: `market_seed_test.go` trước đây xoá `devCommodity`/`devContract` để
// có điểm xuất phát sạch. Vì `test-db.ps1` chạy SAU mỗi lần restart backend,
// chạy test là **xoá sạch market watch của dev** — đã tái hiện trên PostgreSQL
// thật: restart ⇒ `commodities`/`contracts`/`contract_quotes` = 1/1/1, chạy
// `TestSeedMarketReference_Postgres` ⇒ 0/0/0. Cùng loại với việc test xoá admin
// dev đã ghi trong `AGENTS.md`.
//
// Test này đọc source các file test trong cùng package và fail nếu thấy `DELETE`
// nhắm vào mã dev. Cách này rẻ và chạy không cần DB (nên fail cả khi `DB_HOST`
// unset, đúng lúc reviewer cần nhất).
//
// Ranh giới: chỉ soi file `_test.go` của package `main` trong `cmd/server`, và
// chỉ trong `DELETE FROM contracts|commodities`. `seedMarketReference` bản thân
// không xoá gì — nó check-then-insert — nên không cần kiểm tra ở `main.go`.
var devDeletePatterns = []*regexp.Regexp{
	// DELETE ... contract_code = 'ZLEK26'  (viết tay hoặc nối chuỗi)
	regexp.MustCompile(`(?i)DELETE\s+FROM\s+contracts\b[^\n;]*contract_code\s*=\s*'?\s*` + `ZLEK26`),
	regexp.MustCompile(`(?i)DELETE\s+FROM\s+commodities\b[^\n;]*commodity_code\s*=\s*'?\s*` + `ZLE`),
	// Dạng nối chuỗi: `... = '` + devContract + `'` hoặc dùng hằng trực tiếp.
	regexp.MustCompile(`(?i)DELETE\s+FROM\s+contracts\b[^\n;]*devContract`),
	regexp.MustCompile(`(?i)DELETE\s+FROM\s+commodities\b[^\n;]*devCommodity`),
}

func TestXoaDungLieuDevLaDauLieuChung(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatalf("Glob *_test.go: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("không thấy file test nào trong cmd/server — glob sai thư mục?")
	}

	for _, f := range files {
		// Chính file này chứa các mẫu regex nên phải bỏ qua, nếu không sẽ tự
		// khớp chính nó và fail vô nghĩa.
		if strings.HasSuffix(f, "dev_seed_guard_test.go") {
			continue
		}
		body, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("đọc %s: %v", f, err)
		}
		for _, re := range devDeletePatterns {
			if m := re.Find(body); m != nil {
				t.Errorf("%s xoá dữ liệu dev (%q). Mã dev là dữ liệu CHUNG với market watch "+
					"và WS giá; chạy test sẽ xoá sạch chúng. Hãy dùng mã fixture riêng rồi "+
					"chỉ dọn fixture.", f, string(m))
			}
		}
	}
}
