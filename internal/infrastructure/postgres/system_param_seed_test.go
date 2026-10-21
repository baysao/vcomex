package postgres

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	migrationfiles "fcom-trading-platform/migrations"
)

// seedMigrationFile — migration chứa 21 dòng seed tham số hệ thống.
const seedMigrationFile = "09_31_system_parameters_defaults.sql"

// seedParam — kỳ vọng của 1 tham số sau khi seed.
type seedParam struct {
	value    string
	dataType string
	category string
}

// seedSystemParams — 21 tham số hệ thống theo HDSD §2.2.5 + giá trị mặc định.
// PHẢI khớp `migrations/09_31_system_parameters_defaults.sql`; lệch một giá trị là
// test FAIL — đó chính là lý do có test (migration không được chạy "trong đầu").
var seedSystemParams = map[string]seedParam{
	"MEMBERSTATUS":        {"A", "ENUM", "SYSTEM"},
	"MEMBERCD":            {"1", "ENUM", "SYSTEM"},
	"COMPANYCODE":         {"0001", "STRING", "SYSTEM"},
	"COMPANYNAME":         {"FCom", "STRING", "SYSTEM"},
	"HOSTATUS":            {"1", "ENUM", "SYSTEM"},
	"ADDRESS":             {"Chưa khai báo", "STRING", "SYSTEM"},
	"PHONEFAX":            {"Chưa khai báo", "STRING", "SYSTEM"},
	"DMAACTYPE_NORMAL":    {"0001", "STRING", "ACCOUNT_DEFAULT"},
	"DTAACTYPE_NORMAL":    {"0002", "STRING", "ACCOUNT_DEFAULT"},
	"DMAACTYPE_LME":       {"0001", "STRING", "ACCOUNT_DEFAULT"},
	"DTAACTYPE_LME":       {"0002", "STRING", "ACCOUNT_DEFAULT"},
	"DMAACTYPE_SPREADS":   {"0001", "STRING", "ACCOUNT_DEFAULT"},
	"DTAACTYPE_SPREADS":   {"0002", "STRING", "ACCOUNT_DEFAULT"},
	"DMAACTYPE_NANO":      {"0001", "STRING", "ACCOUNT_DEFAULT"},
	"DTAACTYPE_NANO":      {"0002", "STRING", "ACCOUNT_DEFAULT"},
	"TAX":                 {"0.10", "PERCENT", "TAX"},
	"INTERESTPERIOD":      {"DD", "ENUM", "INTEREST"},
	"INTERESTPERIODDAY":   {"25", "NUMBER", "INTEREST"},
	"IMINTERESTPERIOD":    {"DD", "ENUM", "INTEREST"},
	"IMINTERESTPERIODDAY": {"25", "NUMBER", "INTEREST"},
	"DMDAY":               {"360", "NUMBER", "INTEREST"},
}

// seedRow — 1 dòng `system_parameters` đọc từ PG.
type seedRow struct {
	value       string
	dataType    string
	category    string
	description string
	versionID   int64
}

// TestPgSystemParameterSeed chứng minh 21 tham số hệ thống HDSD §2.2.5 có trong
// `system_parameters` với giá trị mặc định, và seed là IDEMPOTENT: chạy lại đúng
// script không ghi đè giá trị đã sửa (không bump `version_id`).
//
// CHỈ ĐỌC dữ liệu: không DELETE/UPDATE dòng nào — `system_parameters` là dữ liệu
// chung với dev-server (xem AGENTS.md "Shared Dev Seed Rule").
func TestPgSystemParameterSeed(t *testing.T) {
	pool := requirePostgres(t) // chạy Migrate ⇒ migration seed đã được áp dụng

	before := readSeedParams(t, pool)
	if len(before) != len(seedSystemParams) {
		t.Fatalf("đọc được %d tham số seed, cần %d (thiếu: %v)",
			len(before), len(seedSystemParams), missingSeedKeys(before))
	}
	for key, want := range seedSystemParams {
		got, ok := before[key]
		if !ok {
			t.Errorf("thiếu tham số %s", key)
			continue
		}
		if got.value != want.value {
			t.Errorf("%s: param_value = %q, cần %q", key, got.value, want.value)
		}
		if got.dataType != want.dataType {
			t.Errorf("%s: data_type = %q, cần %q", key, got.dataType, want.dataType)
		}
		if got.category != want.category {
			t.Errorf("%s: category = %q, cần %q", key, got.category, want.category)
		}
		if got.description == "" {
			t.Errorf("%s: description rỗng — màn /backoffice/params/system sẽ hiện '—'", key)
		}
		if got.versionID < 1 {
			t.Errorf("%s: version_id = %d, cần >= 1", key, got.versionID)
		}
	}

	// Idempotent: chạy lại đúng script seed ⇒ không đổi value, không bump version_id.
	script, err := migrationfiles.FS.ReadFile(seedMigrationFile)
	if err != nil {
		t.Fatalf("đọc %s từ embedded FS: %v", seedMigrationFile, err)
	}
	if _, err := pool.Exec(context.Background(), string(script)); err != nil {
		t.Fatalf("chạy lại script seed: %v", err)
	}
	after := readSeedParams(t, pool)
	for key, beforeRow := range before {
		afterRow, ok := after[key]
		if !ok {
			t.Errorf("chạy lại script seed làm mất tham số %s", key)
			continue
		}
		if afterRow != beforeRow {
			t.Errorf("chạy lại script seed đã đổi %s: %+v -> %+v", key, beforeRow, afterRow)
		}
	}
}

// TestPgSystemParameter_NullableColumns chứng minh dòng có cột NULLable
// (`description`/`maker_id`/`checker_id`/`updated_at` = NULL) vẫn đọc được.
//
// 09-29-FIX: `scanSystemParam` quét thẳng vào `string` ⇒ `cannot scan NULL into
// *string` ⇒ `GET /params/system` trả 500 cho MỌI dòng có `checker_id` NULL —
// mà `checker_id` NULL là mặc định của bảng và là trạng thái của mọi dòng do
// màn Backoffice tạo (PUT không gửi `checker_id`).
//
// Dòng scratch dùng mã riêng `ZTSTNULL35` và được dọn trong Cleanup — KHÔNG đụng
// dữ liệu dev-seeded (xem AGENTS.md "Shared Dev Seed Rule").
func TestPgSystemParameter_NullableColumns(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const key = "ZTSTNULL35"

	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM system_parameters WHERE param_key = $1`, key)
	})
	if _, err := pool.Exec(ctx,
		`INSERT INTO system_parameters
		   (param_key, param_value, description, data_type, category, maker_id, checker_id, updated_at, version_id)
		 VALUES ($1, 'scratch', NULL, 'STRING', 'SYSTEM', NULL, NULL, NULL, 1)`, key); err != nil {
		t.Fatalf("insert dòng NULLable: %v", err)
	}

	repo := NewPgProductConfigRepository(pool)
	got, err := repo.GetSystemParam(ctx, key)
	if err != nil {
		t.Fatalf("GetSystemParam với cột NULL: %v", err)
	}
	if got.Description != "" || got.MakerID != "" || got.CheckerID != "" {
		t.Errorf("cột NULL phải rút về zero value, nhận %q/%q/%q",
			got.Description, got.MakerID, got.CheckerID)
	}
	list, err := repo.ListSystemParams(ctx)
	if err != nil {
		t.Fatalf("ListSystemParams khi có dòng NULLable: %v", err)
	}
	found := false
	for _, p := range list {
		if p.ParamKey == key {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("ListSystemParams không trả về dòng %s", key)
	}
}

// readSeedParams đọc 21 dòng seed từ `system_parameters` (chỉ đọc).
func readSeedParams(t *testing.T, pool *pgxpool.Pool) map[string]seedRow {
	t.Helper()
	keys := make([]string, 0, len(seedSystemParams))
	for k := range seedSystemParams {
		keys = append(keys, k)
	}
	rows, err := pool.Query(context.Background(),
		`SELECT param_key, param_value, data_type, category, description, version_id
		 FROM system_parameters WHERE param_key = ANY($1)`, keys)
	if err != nil {
		t.Fatalf("query system_parameters: %v", err)
	}
	defer rows.Close()

	out := make(map[string]seedRow, len(keys))
	for rows.Next() {
		var key string
		var r seedRow
		if err := rows.Scan(&key, &r.value, &r.dataType, &r.category, &r.description, &r.versionID); err != nil {
			t.Fatalf("scan system_parameters: %v", err)
		}
		out[key] = r
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows.Err: %v", err)
	}
	return out
}

// missingSeedKeys liệt kê các key trong danh sách seed chưa có trong DB.
func missingSeedKeys(got map[string]seedRow) []string {
	var missing []string
	for k := range seedSystemParams {
		if _, ok := got[k]; !ok {
			missing = append(missing, k)
		}
	}
	return missing
}
