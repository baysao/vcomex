package sact

// 07-35 — test adaptor SACT auth trên stub httptest. KHÔNG gọi SACT thật:
// password/secret thật không bao giờ xuất hiện ở đây (quy tắc Live SACT
// Verification trong AGENTS.md — credential chỉ từ env lúc verify tay).

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fcom-trading-platform/internal/domain/port"
)

func newTestAuth(t *testing.T, mux *http.ServeMux) *SACTAuth {
	t.Helper()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	a, err := NewSACTAuth(Config{
		BaseURL:      srv.URL,
		ClientID:     "TRADINGSACT",
		ClientSecret: "test-secret-khong-phai-that",
		Timeout:      2 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewSACTAuth: %v", err)
	}
	return a
}

// stubToken là SACT stub: đúng user/pass ⇒ token; sai ⇒ HTTP 200 + {s:error}.
func stubToken(user, pass string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("x-username") == "" || r.Header.Get("x-devicetype") != "WEB" {
			stubErr(w, "thiếu header station")
			return
		}
		if body["grant_type"] == "refresh_token" {
			if body["refresh_token"] == "refresh-tot" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"access_token": "access-moi", "refresh_token": "refresh-moi", "expires_in": 86400,
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"s": "error", "ec": -108, "em": "Refresh token hết hạn"})
			return
		}
		if body["username"] == user && body["password"] == pass &&
			body["client_id"] == "TRADINGSACT" && body["grant_type"] == "password" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "access-tot", "refresh_token": "refresh-tot", "expires_in": 86400,
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"s": "ok-nhung-loi", "ec": -107, "em": "Tên đăng nhập hoặc mật khẩu không đúng",
		})
	}
}

func stubErr(w http.ResponseWriter, msg string) {
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]any{"s": "error", "ec": -1, "em": msg})
}

func TestSACTAuth_LoginThanhCong(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/sso/oauth/token", stubToken("002C222002", "mat-khau-dung"))
	mux.HandleFunc("/trade/user/info", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"s": "ok", "ec": "0", "em": "Thành công",
			"d": map[string]any{"userinfo": map[string]any{
				"username": "002C222002", "fullname": "Nguyễn Thị Âu",
				"custodycd": "002C222002", "role": "C",
			}},
		})
	})
	a := newTestAuth(t, mux)
	tok, info, err := a.Login(context.Background(), "002C222002", "mat-khau-dung")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if tok.AccessToken != "access-tot" || tok.RefreshToken != "refresh-tot" {
		t.Errorf("token sai: %+v", tok)
	}
	if time.Until(tok.ExpiresAt) < 23*time.Hour {
		t.Errorf("ExpiresAt phải ~+86400s, được %v", tok.ExpiresAt)
	}
	if info.Fullname != "Nguyễn Thị Âu" || info.CustodyCD != "002C222002" {
		t.Errorf("userinfo sai: %+v", info)
	}
}

func TestSACTAuth_LoginSaiGiuNguyenMessageSACT(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/sso/oauth/token", stubToken("002C222002", "mat-khau-dung"))
	a := newTestAuth(t, mux)
	_, _, err := a.Login(context.Background(), "002C222002", "sai")
	var se *port.SACTAuthError
	if !errors.As(err, &se) {
		t.Fatalf("cần *SACTAuthError, được %T (%v)", err, err)
	}
	// Bẫy station: HTTP 200 nhưng lỗi — message gốc phải tới được client.
	if !strings.Contains(se.EM, "Tên đăng nhập hoặc mật khẩu không đúng") {
		t.Errorf("mất message gốc SACT: %q", se.EM)
	}
}

func TestSACTAuth_LoginTuChoiDemo(t *testing.T) {
	a, _ := NewSACTAuth(Config{BaseURL: "https://x.invalid", ClientID: "C", ClientSecret: "S"})
	for _, u := range []string{"DEMO0000005", "CA123", "demo999"} {
		if _, _, err := a.Login(context.Background(), u, "x"); err == nil {
			t.Errorf("username %q phải bị từ chối (live-only)", u)
		}
	}
}

func TestSACTAuth_LoginUserInfoLoiVanLinkDuoc(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/sso/oauth/token", stubToken("002C222002", "mat-khau-dung"))
	mux.HandleFunc("/trade/user/info", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("not json"))
	})
	a := newTestAuth(t, mux)
	_, info, err := a.Login(context.Background(), "002C222002", "mat-khau-dung")
	if err != nil {
		t.Fatalf("userinfo lỗi không được chặn link: %v", err)
	}
	if !strings.Contains(info.Fullname, "002C222002") {
		t.Errorf("cần fallback tên hiển thị, được %q", info.Fullname)
	}
}

func TestSACTAuth_Refresh(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/sso/oauth/token", stubToken("u", "p"))
	a := newTestAuth(t, mux)
	tok, err := a.Refresh(context.Background(), "refresh-tot", "002C222002")
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if tok.AccessToken != "access-moi" {
		t.Errorf("token mới sai: %+v", tok)
	}
	if _, err := a.Refresh(context.Background(), "het-han", "002C222002"); err == nil {
		t.Error("refresh hết hạn phải lỗi")
	}
}

func TestSACTAuth_TradeAccountID_UuTienNANO(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/trade/accounts", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"s": "ok", "d": []any{
				map[string]any{"id": "FUT-1", "typename": "FUTURE"},
				map[string]any{"id": "NANO-9", "typename": "NANO_SACT"},
			},
		})
	})
	a := newTestAuth(t, mux)
	if id := a.TradeAccountID(context.Background(), "tok", "002C222002"); id != "NANO-9" {
		t.Errorf("phải ưu tiên NANO, được %q", id)
	}
}

func TestSACTAuth_AssetBalance_ThuTuUuTien(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/inq/accounts/ACC/getAsset", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"s": "ok", "d": map[string]any{"nav": "11671214", "tv_cash_mxv": "0"},
		})
	})
	a := newTestAuth(t, mux)
	if bal, ok := a.AssetBalance(context.Background(), "tok", "u", "ACC"); !ok || bal.String() != "11671214" {
		t.Errorf("nav phải thắng, được %s ok=%v", bal.String(), ok)
	}
}

func TestNewSACTAuth_FailFastKhiThieuSecret(t *testing.T) {
	if _, err := NewSACTAuth(Config{BaseURL: "https://sact.vn", ClientID: "TRADINGSACT"}); err == nil {
		t.Error("thiếu ClientSecret phải lỗi (cấm default cứng kiểu station)")
	}
	if _, err := NewSACTAuth(Config{}); err == nil {
		t.Error("config rỗng phải lỗi")
	}
}
