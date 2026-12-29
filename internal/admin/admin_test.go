package admin

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ktvhome/internal/db"
)

func TestAdminLoginThrottling(t *testing.T) {
	if err := db.Init(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.DB.Close() })
	a := New()
	if !a.EnsureInitialPassword("test-admin-password") {
		t.Fatal("could not initialize admin account")
	}
	login := func(address, password string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(`{"password":"`+password+`"}`))
		req.RemoteAddr = address
		req.Header.Set("X-Forwarded-For", "192.0.2.100")
		res := httptest.NewRecorder()
		a.Login(res, req)
		return res
	}
	for i := 0; i < loginLimitPerPeer; i++ {
		if res := login("192.0.2.1:2000", "incorrect-password"); res.Code != http.StatusUnauthorized {
			t.Fatalf("wrong password attempt %d returned %d", i+1, res.Code)
		}
	}
	if res := login("192.0.2.1:2001", "test-admin-password"); res.Code != http.StatusTooManyRequests || res.Header().Get("Retry-After") == "" {
		t.Fatalf("expected login limit across source ports, got %d", res.Code)
	}
	for i := 0; i <= loginLimitPerPeer; i++ {
		if res := login("192.0.2.2:2000", "test-admin-password"); res.Code != http.StatusOK {
			t.Fatalf("successful login for another peer returned %d", res.Code)
		}
	}
}

func TestAdminLoginWindowAndGlobalLimit(t *testing.T) {
	a := New()
	now := time.Now()
	for i := 0; i < loginLimitTotal; i++ {
		peer := string(rune(i + 'a'))
		if _, retry := a.reserveLogin(peer, now); retry != 0 {
			t.Fatalf("request %d was limited before the global threshold", i+1)
		}
	}
	if _, retry := a.reserveLogin("another-peer", now); retry != loginWindow {
		t.Fatalf("global limit returned retry %v", retry)
	}
	if _, retry := a.reserveLogin("another-peer", now.Add(loginWindow)); retry != 0 {
		t.Fatalf("new window returned retry %v", retry)
	}
}

func TestAdminCookieTransport(t *testing.T) {
	a := New()
	lan := httptest.NewRequest(http.MethodPost, "http://ktv.test/api/admin/login", nil)
	proxied := httptest.NewRequest(http.MethodPost, "http://ktv.test/api/admin/login", nil)
	proxied.Header.Set("X-Forwarded-Proto", "https")
	direct := httptest.NewRequest(http.MethodPost, "https://ktv.test/api/admin/login", nil)
	direct.TLS = &tls.ConnectionState{}

	for _, tc := range []struct {
		name   string
		req    *http.Request
		secure bool
	}{
		{"LAN HTTP", lan, false},
		{"proxied HTTPS", proxied, true},
		{"direct HTTPS", direct, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := httptest.NewRecorder()
			a.startSession(res, tc.req)
			cookies := res.Result().Cookies()
			if len(cookies) != 1 || cookies[0].Secure != tc.secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
				t.Fatal("admin session cookie flags did not match transport")
			}
			current := tc.req.Clone(tc.req.Context())
			current.AddCookie(cookies[0])
			if !a.IsAuthed(current) {
				t.Fatal("credentials were rejected on their original transport")
			}
			other := proxied.Clone(proxied.Context())
			if tc.secure {
				other = lan.Clone(lan.Context())
			}
			otherName, _ := sessionCookie(other)
			other.AddCookie(&http.Cookie{Name: otherName, Value: cookies[0].Value})
			if a.IsAuthed(other) {
				t.Fatal("the session was accepted on the other transport")
			}
			logout := httptest.NewRecorder()
			a.Logout(logout, current)
			cleared := logout.Result().Cookies()
			if len(cleared) != 1 || cleared[0].Name != cookies[0].Name || cleared[0].Secure != tc.secure || cleared[0].MaxAge >= 0 || a.IsAuthed(current) {
				t.Fatal("logout did not clear and revoke the session")
			}
		})
	}
}
