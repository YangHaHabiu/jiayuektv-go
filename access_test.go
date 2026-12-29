package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"ktvhome/internal/access"
	"ktvhome/internal/admin"
	"ktvhome/internal/config"
	"ktvhome/internal/db"
	"ktvhome/internal/ws"
)

func TestClientAccess(t *testing.T) {
	dataDir := t.TempDir()
	if err := db.Init(dataDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.DB.Close() })
	cfg, adm, hub, webDir = config.Load(), admin.New(), ws.NewHub(), "web"
	var err error
	gate, err = access.New(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	gate.AdminAllowed = adm.IsAuthed
	gate.OnChange = hub.DisconnectAll
	hub.Authorize = gate.Allowed
	hub.GetQueue = queuePayload
	mux := http.NewServeMux()
	registerRoutes(mux)
	server := httptest.NewServer(gate.Protect(mux))
	t.Cleanup(server.Close)
	newClient := func() *http.Client {
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	request := func(client *http.Client, method, path, body, token string, want int) []byte {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			if strings.HasPrefix(path, "/stream/") {
				req.SetBasicAuth("ktv", token)
			} else {
				req.Header.Set("Authorization", "Bearer "+token)
			}
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != want {
			t.Fatalf("%s %s: status %d, want %d: %s (%v)", method, path, resp.StatusCode, want, data, err)
		}
		if path == "/api/admin/access/password" && want == 200 && resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("revealed password must not be cached")
		}
		return data
	}

	owner, guest, browser := newClient(), newClient(), newClient()
	request(guest, "GET", "/api/queue", "", "", 200)
	request(guest, "PUT", "/api/admin/access", `{"enabled":true,"password":"example-password"}`, "", 401)
	request(owner, "POST", "/api/admin/setup", `{"password":"example-admin-password"}`, "", 200)
	request(owner, "PUT", "/api/admin/access", `{"enabled":true,"password":"short"}`, "", 400)
	request(owner, "PUT", "/api/admin/access", `{"enabled":true,"password":"example-password"}`, "", 200)
	request(guest, "GET", "/api/admin/access/password", "", "", 401)
	if data := request(owner, "GET", "/api/admin/access/password", "", "", 200); !strings.Contains(string(data), `"password":"example-password"`) {
		t.Fatal("saved password did not match")
	}
	stored, ok, err := db.GetSetting("client_access_password_encrypted")
	if err != nil || !ok || strings.Contains(stored, "example-password") {
		t.Fatal("the reveal value was not saved encrypted")
	}
	reopened, err := access.New(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	reveal := httptest.NewRecorder()
	reopened.Reveal(reveal, httptest.NewRequest("GET", "/api/admin/access/password", nil))
	if reveal.Code != 200 || !strings.Contains(reveal.Body.String(), `"password":"example-password"`) {
		t.Fatal("saved password could not be revealed after reloading settings")
	}
	request(owner, "GET", "/api/stats", "", "", 200)
	request(owner, "GET", "/tv/", "", "", 303)
	request(guest, "GET", "/admin/", "", "", 200)
	request(guest, "GET", "/access/", "", "", 200)
	for _, page := range []string{"/tv/", "/pad/", "/m/"} {
		request(guest, "GET", page, "", "", 303)
	}
	for _, path := range []string{"/api/player/state", "/api/queue", "/api/songs", "/ws", "/stream/1", "/hls/1/master.m3u8", "/hls/1/video_0000.ts"} {
		request(guest, "GET", path, "", "", 401)
	}
	request(guest, "POST", "/api/queue/next", "", "", 401)
	request(browser, "POST", "/api/access/login", `{"password":"wrong"}`, "", 401)
	request(browser, "POST", "/api/access/login", `{"password":"example-password"}`, "", 200)
	request(browser, "GET", "/tv/", "", "", 200)
	request(browser, "GET", "/pad/", "", "", 200)
	request(browser, "GET", "/m/", "", "", 200)
	request(browser, "GET", "/api/admin/access", "", "", 401)
	request(browser, "GET", "/api/admin/access/password", "", "", 401)
	login := request(guest, "POST", "/api/access/login", `{"password":"example-password","client":"android"}`, "", 200)
	var android struct{ Token string }
	if err := json.Unmarshal(login, &android); err != nil || android.Token == "" {
		t.Fatal("Android session token missing")
	}
	request(guest, "GET", "/api/player/state", "", android.Token, 200)
	request(guest, "GET", "/hls/999/master.m3u8", "", android.Token, 404)
	request(guest, "GET", "/stream/999", "", android.Token, 404)

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"Authorization": {"Bearer " + android.Token}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, msg, err := conn.ReadMessage(); err != nil || !strings.Contains(string(msg), `"type":"queue"`) {
		t.Fatalf("initial queue: %s, %v", msg, err)
	}
	request(owner, "PUT", "/api/admin/access", `{"enabled":true,"password":"replacement-password"}`, "", 200)
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, _, err := conn.ReadMessage(); err == nil {
		t.Fatal("old WebSocket remained connected after password change")
	} else if timeout, ok := err.(interface{ Timeout() bool }); ok && timeout.Timeout() {
		t.Fatal("timed out waiting for the old WebSocket to close")
	}
	request(browser, "GET", "/api/queue", "", "", 401)
	request(guest, "GET", "/api/queue", "", android.Token, 401)
	request(browser, "POST", "/api/access/login", `{"password":"example-password"}`, "", 401)
	request(browser, "POST", "/api/access/login", `{"password":"replacement-password"}`, "", 200)
	for i := 0; i < 7; i++ {
		request(guest, "POST", "/api/access/login", `{"password":"wrong"}`, "", 401)
	}
	request(guest, "POST", "/api/access/login", `{"password":"replacement-password"}`, "", 429)
	request(owner, "PUT", "/api/admin/access", `{"enabled":false}`, "", 200)
	request(owner, "GET", "/api/admin/access/password", "", "", 409)
	request(guest, "GET", "/api/queue", "", "", 200)
}
