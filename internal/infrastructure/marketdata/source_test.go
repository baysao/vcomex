package marketdata

import (
	"strings"
	"testing"
)

func lookupOf(pairs map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := pairs[k]
		return v, ok
	}
}

func TestLoadMarketConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    string
		wantErr string
	}{
		{"key vang mat thi mac dinh pg (tuong thich nguoc)", map[string]string{}, SourcePG, ""},
		{"mock thuong", map[string]string{"MARKET_DATA_SOURCE": "mock"}, SourceMock, ""},
		{"SACT hoa + space thi chuan hoa (can kem URL)", map[string]string{
			"MARKET_DATA_SOURCE": " SACT ",
			"SACT_REST_URL":      "https://demo.example.com",
			"SACT_WS_URL":        "wss://demo.example.com/market/socket.io/",
		}, SourceSACT, ""},
		{"fix hop le", map[string]string{"MARKET_DATA_SOURCE": "fix"}, SourceFIX, ""},
		{"rong tuong minh thi loi fail-closed", map[string]string{"MARKET_DATA_SOURCE": "  "}, "", "pg|fix|mock|sact"},
		{"la thi loi liet ke gia tri hop le", map[string]string{"MARKET_DATA_SOURCE": "bogus"}, "", "pg|fix|mock|sact"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := LoadMarketConfig(lookupOf(tt.env))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err=%v, muon chua %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("err khong muon: %v", err)
			}
			if got.Source != tt.want {
				t.Errorf("Source=%q, muon %q", got.Source, tt.want)
			}
		})
	}
}

func TestNewSource_Switch(t *testing.T) {
	tests := []struct {
		name    string
		kind    string
		wantErr string
	}{
		{"mock ok", "mock", ""},
		{"pg ok (repo nil van tao duoc, loi o lan doc)", "pg", ""},
		{"sact thieu config thi loi ro ten key (da implement tu 07-23)", "sact", "SACT_REST_URL"},
		{"fix chua implement thi loi tuong minh", "fix", "not implemented"},
		{"rong thi loi", "", "không hợp lệ"},
		{"la thi loi", "kafka", "không hợp lệ"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := NewSource(tt.kind, Config{}, nil)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err=%v, muon chua %q", err, tt.wantErr)
				}
				if got != nil {
					t.Errorf("loi thi Source phai nil, duoc %T", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("err khong muon: %v", err)
			}
			if got == nil {
				t.Fatal("Source nil khi khong loi")
			}
			if err := got.Close(); err != nil {
				t.Errorf("Close=%v, muon nil", err)
			}
		})
	}
}
