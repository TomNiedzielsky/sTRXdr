// SPDX-License-Identifier: GPL-3.0-only
//
// Dostęp zdalny: lokalne okno (127.0.0.1, bez pośrednika) nie potrzebuje PIN-u.
// Każde inne połączenie (Tailscale serve, LAN) wymaga PIN-u ustawionego na komputerze -> sesja (ciasteczko).
package main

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
	"strings"
	"sync"
	"time"
)

const sessCookie = "s710sid"

// isLocalReq: żądanie z tego samego komputera, bez pośrednika (tailscale serve dodaje nagłówki).
func isLocalReq(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return false
	}
	for _, h := range []string{"X-Forwarded-For", "X-Forwarded-Host", "Forwarded", "Tailscale-User-Login", "Tailscale-User-Name", "X-Real-Ip"} {
		if r.Header.Get(h) != "" {
			return false
		}
	}
	hn := r.Host
	if h, _, err := net.SplitHostPort(r.Host); err == nil {
		hn = h
	}
	return hn == "127.0.0.1" || hn == "localhost" || hn == "::1" || hn == "[::1]"
}

func hashPin(pin, salt string) string {
	k, _ := pbkdf2.Key(sha256.New, pin, []byte(salt), 120000, 32)
	return hex.EncodeToString(k)
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func tokenHash(t string) string { s := sha256.Sum256([]byte(t)); return hex.EncodeToString(s[:]) }

func SetPin(pin string) error {
	pin = strings.TrimSpace(pin)
	if len(pin) < 4 || len(pin) > 64 {
		return errors.New("PIN/hasło: 4–64 znaki (zalecane co najmniej 6 cyfr)")
	}
	salt := randHex(16)
	h := hashPin(pin, salt)
	setConfig(func(c *Config) { c.Remote.PinSalt, c.Remote.PinHash, c.Remote.Sessions = salt, h, nil })
	return nil
}

type limiter struct {
	mu    sync.Mutex
	fails map[string][]time.Time
}

var loginLimit = &limiter{fails: map[string][]time.Time{}}

// clientIP: X-Forwarded-For tylko, gdy połączenie przyszło od zaufanego proxy (Ustawienia; domyślnie brak).
func clientIP(r *http.Request) string {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	if x := r.Header.Get("X-Forwarded-For"); x != "" && trustedProxy(h) {
		return strings.TrimSpace(strings.Split(x, ",")[0])
	}
	return h
}

func trustedProxy(ip string) bool {
	for _, p := range getConfig().Remote.TrustedProxies {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if _, n, err := net.ParseCIDR(p); err == nil {
			if a := net.ParseIP(ip); a != nil && n.Contains(a) {
				return true
			}
		} else if p == ip {
			return true
		}
	}
	return false
}

// LogoutAll: unieważnij wszystkie sesje zdalne.
func LogoutAll() { setConfig(func(c *Config) { c.Remote.Sessions = nil }) }

// blocked: po 5 błędnych próbach w 10 min – blokada 5 min.
func (l *limiter) blocked(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	var keep []time.Time
	for _, t := range l.fails[ip] {
		if time.Since(t) < 10*time.Minute {
			keep = append(keep, t)
		}
	}
	l.fails[ip] = keep
	return len(keep) >= 5 && time.Since(keep[len(keep)-1]) < 5*time.Minute
}
func (l *limiter) fail(ip string) {
	l.mu.Lock()
	l.fails[ip] = append(l.fails[ip], time.Now())
	l.mu.Unlock()
}

func checkSession(r *http.Request) bool {
	ck, err := r.Cookie(sessCookie)
	if err != nil || len(ck.Value) < 32 {
		return false
	}
	h := tokenHash(ck.Value)
	now := time.Now().Unix()
	for _, s := range getConfig().Remote.Sessions {
		if subtle.ConstantTimeCompare([]byte(s.Hash), []byte(h)) == 1 && s.Exp > now {
			return true
		}
	}
	return false
}

// authorized: lokalnie zawsze; zdalnie tylko przy włączonym dostępie zdalnym i ważnej sesji.
func authorized(r *http.Request) bool {
	if isLocalReq(r) {
		return true
	}
	c := getConfig()
	return c.Remote.Enabled && c.Remote.PinHash != "" && checkSession(r)
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST", http.StatusMethodNotAllowed)
		return
	}
	c := getConfig()
	if !c.Remote.Enabled || c.Remote.PinHash == "" {
		jsonErr(w, http.StatusForbidden, "remote_off")
		return
	}
	ip := clientIP(r)
	if loginLimit.blocked(ip) {
		jsonErr(w, http.StatusTooManyRequests, "locked")
		return
	}
	var in struct {
		Pin  string `json:"pin"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		jsonErr(w, http.StatusBadRequest, "bad")
		return
	}
	if subtle.ConstantTimeCompare([]byte(hashPin(strings.TrimSpace(in.Pin), c.Remote.PinSalt)), []byte(c.Remote.PinHash)) != 1 {
		loginLimit.fail(ip)
		time.Sleep(400 * time.Millisecond)
		jsonErr(w, http.StatusUnauthorized, "bad_pin")
		return
	}
	tok := randHex(32)
	exp := time.Now().Add(time.Duration(c.Remote.SessionDays) * 24 * time.Hour)
	name := in.Name
	if len(name) > 40 {
		name = name[:40]
	}
	setConfig(func(c *Config) {
		var keep []sess
		for _, s := range c.Remote.Sessions {
			if s.Exp > time.Now().Unix() {
				keep = append(keep, s)
			}
		}
		if len(keep) > 19 {
			keep = keep[len(keep)-19:]
		}
		c.Remote.Sessions = append(keep, sess{Hash: tokenHash(tok), Exp: exp.Unix(), Name: name})
	})
	secure := r.Header.Get("X-Forwarded-Proto") == "https" || r.TLS != nil
	http.SetCookie(w, &http.Cookie{Name: sessCookie, Value: tok, Path: "/", Expires: exp, HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode})
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"ok":true}`))
}

func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// publiczne ścieżki dla niezalogowanych zdalnych klientów
func publicPath(p string) bool {
	switch p {
	case "/login.html", "/api/login", "/api/ping", "/api/whoami", "/m/manifest.webmanifest", "/m/sw.js", "/m/icon-192.png", "/m/icon-512.png", "/m/icon-mask.png", "/m/m.css", "/favicon.ico", "/supporters.js":
		return true
	}
	return false
}

// authMiddleware: zdalni bez sesji -> strona logowania (albo 401 dla API).
// crossOrigin: 3.0.5 – blokada CSRF. Obca strona otwarta w przeglądarce nie wyśle POST do programu
// (także z 127.0.0.1). GET/HEAD i programy bez nagłówków Origin/Sec-Fetch-Site przechodzą jak dotąd.
var crossOrigin = http.NewCrossOriginProtection()

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if err := crossOrigin.Check(r); err != nil {
			jsonErr(w, http.StatusForbidden, "origin")
			return
		}
		if authorized(r) || publicPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/ws" {
			jsonErr(w, http.StatusUnauthorized, "auth")
			return
		}
		http.Redirect(w, r, "/login.html?next="+urlQueryEscape(r.URL.Path), http.StatusFound)
	})
}

func urlQueryEscape(s string) string {
	if !strings.HasPrefix(s, "/") || strings.HasPrefix(s, "//") {
		return "/m/"
	}
	r := strings.NewReplacer("&", "", "?", "", "#", "", " ", "")
	return r.Replace(s)
}

// originOK: WebSocket tylko z tej samej strony (także przez tailscale serve).
func originOK(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	o = strings.TrimPrefix(strings.TrimPrefix(o, "https://"), "http://")
	if o == r.Host {
		return true
	}
	if fh := r.Header.Get("X-Forwarded-Host"); fh != "" && o == fh {
		return true
	}
	h := o
	if hh, _, err := net.SplitHostPort(o); err == nil {
		h = hh
	}
	return strings.HasSuffix(h, ".ts.net") && checkSession(r)
}
