package security

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeFixture(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
	return p
}

func TestScanCodebase_FindsPatterns(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "scanme.go", `package main

var price float64 = 10.5 // float-for-money
func main() {
	log.Printf("password=%s", pwd) // secret-in-log
}
`)
	// File test phải bị bỏ qua khi skipTests=true
	writeFixture(t, dir, "scanme_test.go", `package main
var balance := float64(1) // should be skipped
`)

	findings, err := ScanCodebase(dir, DefaultScanPatterns(), true)
	require.NoError(t, err)

	var titles []string
	for _, f := range findings {
		titles = append(titles, f.Title)
		assert.True(t, strings.Contains(f.Evidence, "scanme.go"), "evidence should point at scanme.go, got %q", f.Evidence)
	}
	assert.Contains(t, titles, "float-for-money")
	assert.Contains(t, titles, "secret-in-log")
	// skipTests=true → không có finding từ _test.go
	for _, f := range findings {
		assert.False(t, strings.Contains(f.Evidence, "_test.go"), "test file should be skipped, got %q", f.Evidence)
	}
}

func TestScanCodebase_IncludesTestsWhenRequested(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "only_test.go", `package main
func TestX(t *testing.T) {
	balance := float64(1)
}
`)

	findings, err := ScanCodebase(dir, DefaultScanPatterns(), false)
	require.NoError(t, err)
	require.Len(t, findings, 1)
	assert.Equal(t, "float-for-money", findings[0].Title)
	assert.Contains(t, findings[0].Evidence, "only_test.go:3")
}

func TestScanCodebase_NoMatches(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "clean.go", `package main
var price decimal.Decimal // money là decimal, không float
log.Printf("orders=%d", n)
`)
	findings, err := ScanCodebase(dir, DefaultScanPatterns(), true)
	require.NoError(t, err)
	assert.Empty(t, findings)
}

func TestMissingSecurityHeaders(t *testing.T) {
	dir := t.TempDir()
	p := writeFixture(t, dir, "handler.go", `package main
func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
}
`)

	missing := MissingSecurityHeaders([]string{p})
	got, ok := missing[p]
	require.True(t, ok, "file should appear in missing map")
	assert.Contains(t, got, "X-Frame-Options")
	assert.Contains(t, got, "Content-Security-Policy")
	assert.NotContains(t, got, "X-Content-Type-Options")
}

func TestMissingSecurityHeaders_AllPresent(t *testing.T) {
	dir := t.TempDir()
	p := writeFixture(t, dir, "handler.go", `package main
func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	w.Header().Set("Strict-Transport-Security", "max-age=63072000")
}
`)

	missing := MissingSecurityHeaders([]string{p})
	assert.NotContains(t, missing, p)
}
