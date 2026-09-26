package security

// SAST-lite scanner cho báo cáo OWASP Top 10 (A01–A10) — scan grep-pattern theo
// dòng, KHÔNG dùng tool ngoài (không gosec/nuclei...). Mục đích: tái lập được
// evidence cho docs/security-pentest-report-103.md và chặn hồi quy (float cho
// tiền, secret trong log, hardcode secret, SSRF http://).
//
// Phạm vi: mã Go backend. Pentest dynamic/on-site (TLS thật, WAF, scanner ngoài)
// là UNIFY → Go-Live checklist (10-05).

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Finding — một phát hiện của scanner (evidence dạng "file:line: text").
type Finding struct {
	Title    string // tên pattern
	Evidence string // file:line: dòng khớp
}

// ScanPattern — một pattern scan (tên + regexp).
type ScanPattern struct {
	Name  string
	Regex *regexp.Regexp
}

// DefaultScanPatterns trả về bộ pattern mặc định cho backtest:
//   - float-for-money: float32/float64 cạnh tên trường tiền/khối lượng (A02/A03)
//   - secret-in-log: password/secret/token/pin bên trong lời gọi log (A09)
//   - hardcoded-secret: gán literal chuỗi vào trường secret (A02)
//   - ssrf-http: gọi HTTP ra ngoài bằng http:// (A10)
func DefaultScanPatterns() []ScanPattern {
	return []ScanPattern{
		{Name: "float-for-money", Regex: regexp.MustCompile(`(?i)(price|amount|balance|cash|margin|equity|profit|loss|fee|qty|quantity)[A-Za-z0-9_]*\s*(?::=|[:=])?\s*float(32|64)`)},
		{Name: "secret-in-log", Regex: regexp.MustCompile(`(?i)log\.(Print|Fatal|Info|Warn|Error)\w*\([^\n]*(password|passwd|secret|api[_-]?key|token|pin)`)},
		{Name: "hardcoded-secret", Regex: regexp.MustCompile(`(?i)(password|passwd|secret|api[_-]?key|access[_-]?token|pin)\s*[:=]\s*["'][^"'\n]{3,}["']`)},
		{Name: "ssrf-http", Regex: regexp.MustCompile(`(?i)http\.(Get|Post|Head|Do|NewRequest)\([^\n]*"http://`)},
	}
}

// ScanCodebase quét các file .go (bỏ _test.go khi skipTests) dưới repoPath, áp
// dụng từng pattern theo dòng, trả về findings với evidence "file:line: text".
func ScanCodebase(repoPath string, patterns []ScanPattern, skipTests bool) ([]Finding, error) {
	var findings []Finding
	err := filepath.Walk(repoPath, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		if skipTests && strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(repoPath, path)
		if err != nil {
			return err
		}
		lines, err := readLines(path)
		if err != nil {
			return err
		}
		for i, line := range lines {
			for _, p := range patterns {
				if p.Regex.MatchString(line) {
					findings = append(findings, Finding{
						Title:    p.Name,
						Evidence: fmt.Sprintf("%s:%d: %s", rel, i+1, strings.TrimSpace(line)),
					})
				}
			}
		}
		return nil
	})
	return findings, err
}

// SecurityHeaders cần có trên response HTTP (A05).
var SecurityHeaders = []string{
	"X-Content-Type-Options",
	"X-Frame-Options",
	"Content-Security-Policy",
	"Strict-Transport-Security", // HSTS — chỉ khi có TLS thật (cho mục tiêu A05 checklist)
}

// MissingSecurityHeaders kiểm tra từng file handler/server có khai báo header bảo
// mật không; trả về map[file][]header thiếu (evidence A05).
func MissingSecurityHeaders(files []string) map[string][]string {
	missing := map[string][]string{}
	for _, f := range files {
		content, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for _, h := range SecurityHeaders {
			if !bytes.Contains(content, []byte(h)) {
				missing[f] = append(missing[f], h)
			}
		}
	}
	return missing
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines, sc.Err()
}
