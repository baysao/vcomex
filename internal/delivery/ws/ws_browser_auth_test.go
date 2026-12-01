package ws

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

// Test của 07-14 cho đường xác thực browser qua query `?user=`.
//
// Vì sao có đường này: `new WebSocket()` trong trình duyệt KHÔNG gửi được header
// tuỳ ý (`X-User-ID`), nên mọi client browser đều chết ở bước 1 của ServeHTTP với
// 401. Đường query là dự phòng bắt buộc — nhưng phải đi qua ĐÚNG các bước kiểm
// tra cũ (format ID, sub tồn tại, throttle), không được bỏ bước nào.
func dialWSBrowser(t *testing.T, srv *httptest.Server, queryUser, sub string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws?sub=" + sub + "&symbol=ZLEK26"
	if queryUser != "" {
		url += "&user=" + queryUser
	}
	// Cố ý KHÔNG set header — giả lập đúng thứ trình duyệt làm được.
	return websocket.DefaultDialer.Dial(url, http.Header{})
}

func TestWS_BrowserQueryUser_ValidOpens(t *testing.T) {
	g, _ := newTestGateway(1000)
	srv := httptest.NewServer(g)
	defer srv.Close()

	// Không header, có `?user=` hợp lệ ⇒ phải qua được bước auth (không 401).
	// Có thể vẫn lỗi ở bước sau (sub/throttle), nhưng KHÔNG được là 401.
	conn, resp, err := dialWSBrowser(t, srv, knownUser, testSub)
	if err == nil {
		_ = conn.Close()
		return
	}
	if resp == nil {
		t.Fatalf("dial lỗi mà không có response: %v", err)
	}
	if resp.StatusCode == http.StatusUnauthorized {
		t.Fatalf("`?user=` hợp lệ mà vẫn 401 — đường browser chưa mở")
	}
}

func TestWS_BrowserQueryUser_InvalidFormat401(t *testing.T) {
	g, _ := newTestGateway(1000)
	srv := httptest.NewServer(g)
	defer srv.Close()

	// `?user=` sai format ID ⇒ 401 đúng như header sai format.
	_, resp, err := dialWSBrowser(t, srv, "!!!-khong-phai-id", testSub)
	require.Error(t, err, "user sai format phải bị từ chối")
	require.NotNil(t, resp)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
}

func TestWS_BrowserQueryUser_MissingBoth401(t *testing.T) {
	g, _ := newTestGateway(1000)
	srv := httptest.NewServer(g)
	defer srv.Close()

	// Không header, không `?user=` ⇒ 401 như cũ (không đổi ngữ nghĩa).
	_, resp, err := dialWSBrowser(t, srv, "", testSub)
	require.Error(t, err)
	require.NotNil(t, resp)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
}

func TestWS_HeaderBeatsQuery(t *testing.T) {
	g, _ := newTestGateway(1000)
	srv := httptest.NewServer(g)
	defer srv.Close()

	// Header hợp lệ + query sai ⇒ header thắng, không 401.
	// (Query chỉ là dự phòng khi header vắng mặt.)
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws?sub=" + testSub + "&symbol=ZLEK26&user=!!!-sai"
	h := http.Header{}
	h.Set(HeaderUserID, knownUser)
	conn, resp, err := websocket.DefaultDialer.Dial(url, h)
	if err == nil {
		_ = conn.Close()
		return
	}
	if resp == nil {
		t.Fatalf("dial lỗi mà không có response: %v", err)
	}
	if resp.StatusCode == http.StatusUnauthorized {
		t.Fatalf("header hợp lệ mà vẫn 401 — header phải được ưu tiên trước query")
	}
}

func TestWS_BrowserQueryUser_UnknownSub403(t *testing.T) {
	g, _ := newTestGateway(1000)
	srv := httptest.NewServer(g)
	defer srv.Close()

	// `?user=` hợp lệ nhưng `sub` lạ ⇒ phải rớt ở bước 2 với 403 (chứng minh thứ
	// tự các bước kiểm tra không đổi: auth qua rồi mới tới sub).
	_, resp, err := dialWSBrowser(t, srv, knownUser, "SUB-KHONG-TON-TAI")
	require.Error(t, err)
	require.NotNil(t, resp)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 (sub lạ)", resp.StatusCode)
	}
}
