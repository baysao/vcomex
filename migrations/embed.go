package migrations

import "embed"

// FS là nguồn SQL duy nhất cho migration runner.
//
// Không copy file .sql sang package khác: mọi thay đổi schema chỉ diễn ra ở
// thư mục migrations/ để tránh hai bản migration lệch nhau.
//
//go:embed *.sql
var FS embed.FS
