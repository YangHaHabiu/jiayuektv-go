// Package access protects player, controller, and media endpoints with a shared password.
package access

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"ktvhome/internal/db"
)

const (
	settingKey       = "client_access_password"
	revealSettingKey = "client_access_password_encrypted"
	cookieName       = "ktv_access_session"
	sessionTTL       = 7 * 24 * time.Hour
	iterations       = 600_000
)

type Gate struct {
	AdminAllowed func(*http.Request) bool
	OnChange     func()

	mu          sync.Mutex
	dataDir     string
	password    string
	reveal      string
	sessions    map[string]time.Time
	windowStart time.Time
	attempts    map[string]int
	total       int
}

func New(dataDir string) (*Gate, error) {
	password, _, err := db.GetSetting(settingKey)
	if err != nil {
		return nil, err
	}
	stored, _, err := db.GetSetting(revealSettingKey)
	if err != nil {
		return nil, err
	}
	verifier, reveal, _ := strings.Cut(stored, "|")
	if password == "" || verifier != password {
		reveal = ""
	}
	return &Gate{dataDir: dataDir, password: password, reveal: reveal, sessions: make(map[string]time.Time)}, nil
}

func (g *Gate) Enabled() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.password != ""
}

func (g *Gate) Allowed(r *http.Request) bool {
	if g.AdminAllowed != nil {
		p := path.Clean(r.URL.Path)
		switch {
		case p == "/api/stats", p == "/api/scan", p == "/api/welcome", p == "/api/library-sources",
			strings.HasPrefix(p, "/api/library-sources/"), strings.HasPrefix(p, "/api/admin/"),
			p == "/api/songs", strings.HasPrefix(p, "/api/songs/"):
			if g.AdminAllowed(r) {
				return true
			}
		}
	}
	token, bearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !bearer {
		token = ""
	}
	if strings.HasPrefix(r.URL.Path, "/stream/") {
		// VLC's HTTP input supports Basic credentials supplied by the media URI.
		if user, password, ok := r.BasicAuth(); ok && user == "ktv" {
			token = password
		}
	}
	if token == "" {
		if cookie, err := r.Cookie(cookieName); err == nil {
			token = cookie.Value
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.password == "" || g.sessions[token].After(time.Now())
}

func (g *Gate) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := path.Clean(r.URL.Path)
		switch p {
		case "/", "/index.html", "/admin", "/admin/index.html",
			"/access", "/access/index.html", "/access/session.js",
			"/api/admin/session", "/api/admin/setup", "/api/admin/login", "/api/admin/logout",
			"/api/access/status", "/api/access/login":
			next.ServeHTTP(w, r)
			return
		}
		if !g.Allowed(r) {
			w.Header().Set("Cache-Control", "no-store")
			if (r.Method == http.MethodGet || r.Method == http.MethodHead) &&
				(p == "/tv" || p == "/tv/index.html" || p == "/pad" || p == "/pad/index.html" || p == "/m" || p == "/m/index.html") {
				http.Redirect(w, r, "/access/?next="+url.QueryEscape("/"+strings.Split(p, "/")[1]+"/"), http.StatusSeeOther)
				return
			}
			if strings.HasPrefix(p, "/stream/") {
				w.Header().Set("WWW-Authenticate", `Basic realm="Jiayue KTV"`)
			}
			respond(w, http.StatusUnauthorized, map[string]string{"error": "请验证服务器访问密码"})
			return
		}
		if g.Enabled() {
			w.Header().Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

func (g *Gate) Status(w http.ResponseWriter, r *http.Request) {
	respond(w, http.StatusOK, map[string]any{
		"service": "jiayuektv", "required": g.Enabled(), "authorized": g.Allowed(r),
	})
}

func (g *Gate) Settings(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	settings := map[string]bool{"enabled": g.password != "", "canReveal": g.reveal != ""}
	g.mu.Unlock()
	respond(w, http.StatusOK, settings)
}

func (g *Gate) Update(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Enabled  *bool  `json:"enabled"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input); err != nil || input.Enabled == nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "无效的访问设置"})
		return
	}
	if err := g.configure(*input.Enabled, input.Password); err != nil {
		code := http.StatusBadRequest
		if !errors.Is(err, errPasswordLength) {
			code = http.StatusInternalServerError
		}
		respond(w, code, map[string]string{"error": err.Error()})
		return
	}
	g.Settings(w, r)
}

var errPasswordLength = errors.New("访问密码至少需要 12 个字符，最多 256 字节")

func (g *Gate) configure(enabled bool, password string) error {
	changed := false
	g.mu.Lock()
	defer func() {
		g.mu.Unlock()
		if changed && g.OnChange != nil {
			g.OnChange()
		}
	}()
	if (enabled && password == "" && g.password != "") || (!enabled && g.password == "") {
		return nil
	}
	var encoded, reveal, stored string
	if enabled {
		if utf8.RuneCountInString(password) < 12 || len(password) > 256 {
			return errPasswordLength
		}
		salt := make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			return errors.New("无法生成密码校验数据")
		}
		digest, err := pbkdf2.Key(sha256.New, password, salt, iterations, sha256.Size)
		if err != nil {
			return errors.New("无法生成密码校验数据")
		}
		encoded = hex.EncodeToString(salt) + ":" + hex.EncodeToString(digest)
		reveal, err = g.encryptPassword(password, encoded)
		if err != nil {
			return errors.New("无法加密保存访问密码")
		}
		stored = encoded + "|" + reveal
	}
	if _, err := db.DB.Exec(`INSERT INTO settings (key, value) VALUES (?, ?), (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, settingKey, encoded, revealSettingKey, stored); err != nil {
		return errors.New("无法保存访问设置")
	}
	g.password = encoded
	g.reveal = reveal
	clear(g.sessions)
	g.windowStart = time.Time{}
	changed = true
	return nil
}

func (g *Gate) Login(w http.ResponseWriter, r *http.Request) {
	// Browsers must submit from the same site. Android requests have no Origin.
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || !strings.EqualFold(u.Host, r.Host) || (u.Scheme != "https" && u.Scheme != "http") {
			respond(w, http.StatusForbidden, map[string]string{"error": "请求来源不匹配"})
			return
		}
	}
	var input struct {
		Password string `json:"password"`
		Client   string `json:"client"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input); err != nil || len(input.Password) > 256 {
		respond(w, http.StatusBadRequest, map[string]string{"error": "无效的密码请求"})
		return
	}
	peer, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		peer = r.RemoteAddr
	}
	stored, limited := g.reserveAttempt(peer)
	if stored == "" {
		respond(w, http.StatusOK, map[string]bool{"authorized": true})
		return
	}
	if limited {
		w.Header().Set("Retry-After", "60")
		respond(w, http.StatusTooManyRequests, map[string]string{"error": "尝试次数过多，请稍后再试"})
		return
	}
	if !passwordMatches(input.Password, stored) {
		respond(w, http.StatusUnauthorized, map[string]string{"error": "访问密码错误"})
		return
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "无法创建访问会话"})
		return
	}
	token := hex.EncodeToString(secret[:])
	g.mu.Lock()
	if g.password != stored {
		g.mu.Unlock()
		respond(w, http.StatusUnauthorized, map[string]string{"error": "访问设置已更新，请重新验证"})
		return
	}
	now := time.Now()
	for id, expiry := range g.sessions {
		if !expiry.After(now) {
			delete(g.sessions, id)
		}
	}
	g.sessions[token] = now.Add(sessionTTL)
	// Successful authentications do not consume a peer's failed-attempt budget.
	if g.attempts[peer] > 0 {
		g.attempts[peer]--
	}
	g.mu.Unlock()
	if input.Client == "android" {
		respond(w, http.StatusOK, map[string]any{"authorized": true, "token": token})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", MaxAge: int(sessionTTL.Seconds()),
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"),
	})
	respond(w, http.StatusOK, map[string]bool{"authorized": true})
}

func (g *Gate) reserveAttempt(peer string) (string, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.password == "" {
		return "", false
	}
	now := time.Now()
	if now.Sub(g.windowStart) >= time.Minute {
		g.windowStart = now
		g.attempts = make(map[string]int)
		g.total = 0
	}
	if g.attempts[peer] >= 8 || g.total >= 60 {
		return g.password, true
	}
	g.attempts[peer]++
	g.total++
	return g.password, false
}

func passwordMatches(password, encoded string) bool {
	saltHex, digestHex, ok := strings.Cut(encoded, ":")
	if !ok {
		return false
	}
	salt, saltErr := hex.DecodeString(saltHex)
	digest, digestErr := hex.DecodeString(digestHex)
	if saltErr != nil || digestErr != nil || len(salt) != 16 || len(digest) != sha256.Size {
		return false
	}
	actual, err := pbkdf2.Key(sha256.New, password, salt, iterations, sha256.Size)
	return err == nil && subtle.ConstantTimeCompare(actual, digest) == 1
}

func respond(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}
