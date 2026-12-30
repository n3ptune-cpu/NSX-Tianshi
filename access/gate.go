// Package access protects the private Tianshi origin. Never mount it on Status.
package access

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/netip"
	"net/url"
	"sort"
	"strings"
	"sync"
	"tianshi/internal/membership"
	"time"
)

type Config struct {
	Origin, Issuer, ClientID, ClientSecret string
	// HomeOrigin opts into a separate Home host and proxy-only Management.
	HomeOrigin  string
	Subjects    []string
	AdminGroups []string
	UseGroups   bool
	Allowed     []netip.Prefix
	// Exact reverse proxy peers. A proxy must overwrite X-Real-IP.
	Proxies []netip.Addr
}
type Routes struct {
	Delegation                                       func(context.Context, string) (int64, bool)
	Uptime                                           http.Handler
	Delegate                                         func(context.Context, string) bool
	Manage                                           func(http.ResponseWriter, *http.Request, string, bool)
	Home, Management, Directory, Inventory, Branding http.Handler
	Editor                                           func(http.ResponseWriter, *http.Request, string)
}
type identity interface {
	start(context.Context, string, string, string) (string, error)
	finish(context.Context, string, string, string) (string, time.Time, membership.Groups, string, error)
}
type loginWindow struct {
	until  time.Time
	starts int
}
type login struct {
	client                 netip.Addr
	state, nonce, verifier string
	until                  time.Time
}
type session struct {
	groups               membership.Groups
	generation           int64
	subject, displayName string
	until                time.Time
}
type gate struct {
	csrfKey              string
	origin, host         string
	homeOrigin, homeHost string
	allowed              []netip.Prefix
	proxies              map[netip.Addr]bool
	subjects             map[string]bool
	adminGroups          membership.Groups
	routes               Routes
	id                   identity
	mu                   sync.Mutex
	starts               map[netip.Addr]loginWindow
	pending              map[string]login
	sessions             map[string]session
}

const flowCookie = "__Host-tianshi-flow"
const sessionCookie = "__Host-tianshi"

var invalid = errors.New("invalid private access configuration")

func httpsOrigin(s string) bool {
	u, e := url.Parse(s)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && s == "https://"+u.Host
}
func newGate(c Config, r Routes, id identity) (*gate, error) {
	if !httpsOrigin(c.Origin) || len(c.Allowed) == 0 || len(c.Subjects)+len(c.AdminGroups) == 0 || id == nil {
		return nil, invalid
	}
	u, _ := url.Parse(c.Origin)
	g := &gate{csrfKey: random(), origin: c.Origin, host: u.Host, allowed: append([]netip.Prefix(nil), c.Allowed...), routes: r, id: id,
		proxies: map[netip.Addr]bool{}, subjects: map[string]bool{}, pending: map[string]login{}, sessions: map[string]session{}}
	if c.HomeOrigin != "" {
		if !httpsOrigin(c.HomeOrigin) || len(c.Proxies) == 0 {
			return nil, invalid
		}
		home, _ := url.Parse(c.HomeOrigin)
		if strings.EqualFold(home.Hostname(), u.Hostname()) {
			return nil, invalid
		}
		g.homeOrigin, g.homeHost = c.HomeOrigin, home.Host
	}
	for _, p := range g.allowed {
		if !p.IsValid() || p.Bits() == 0 || p.Addr().Is4In6() {
			return nil, invalid
		}
	}
	for _, p := range c.Proxies {
		if !p.IsValid() || p.IsUnspecified() {
			return nil, invalid
		}
		g.proxies[p.Unmap()] = true
	}
	g.adminGroups = membership.Groups{}
	for _, name := range c.AdminGroups {
		if !validGroup(name) {
			return nil, invalid
		}
		g.adminGroups[name] = true
	}
	for _, s := range c.Subjects {
		if s == "" || strings.TrimSpace(s) != s {
			return nil, invalid
		}
		g.subjects[s] = true
	}
	return g, nil
}
func (g *gate) accepts(r *http.Request) bool {
	management := strings.EqualFold(r.Host, g.host)
	if !management && (g.homeHost == "" || !strings.EqualFold(r.Host, g.homeHost)) {
		return false
	}
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := peer.Addr().Unmap()
	proxied := g.proxies[ip]
	if g.homeHost != "" && management && (!proxied || r.TLS == nil || len(r.TLS.VerifiedChains) == 0) {
		return false
	}
	if proxied {
		vals := r.Header.Values("X-Real-IP")
		if len(vals) != 1 {
			return false
		}
		ip, err = netip.ParseAddr(vals[0])
		if err != nil || ip.Zone() != "" {
			return false
		}
		ip = ip.Unmap()
		if g.homeHost != "" && management {
			return !ip.IsUnspecified() && !ip.IsMulticast()
		}
	} else if r.TLS == nil {
		return false
	}
	for _, p := range g.allowed {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}
func random() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}
func cookie(w http.ResponseWriter, name, value string, seconds int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: seconds})
}
func key(r *http.Request, name string) string {
	c, e := r.Cookie(name)
	if e != nil {
		return ""
	}
	return c.Value
}
func validGroup(name string) bool {
	return len(name) > 0 && len(name) <= 512 && strings.TrimSpace(name) == name && !strings.ContainsAny(name, "\r\n\x00")
}
func (g *gate) admin(s session) bool {
	if s.subject == "" {
		return false
	}
	if g.subjects[s.subject] {
		return true
	}
	for name := range s.groups {
		if g.adminGroups[name] {
			return true
		}
	}
	return false
}
func (g *gate) authorization(ctx context.Context, subject string) (int64, bool) {
	if subject == "" {
		return 0, false
	}
	if g.admin(session{subject: subject, groups: membership.From(ctx)}) {
		return 0, true
	}
	if g.routes.Delegation != nil {
		return g.routes.Delegation(ctx, subject)
	}
	return 0, g.routes.Delegate != nil && g.routes.Delegate(ctx, subject)
}

type generationKey struct{}

// SessionGeneration lets the editor recheck access on the exact revision it edits.
func SessionGeneration(ctx context.Context) (int64, bool) {
	generation, ok := ctx.Value(generationKey{}).(int64)
	return generation, ok
}

func (g *gate) sessionFor(r *http.Request) session {
	g.mu.Lock()
	defer g.mu.Unlock()
	s := g.sessions[key(r, sessionCookie)]
	return s
}

func (g *gate) current(r *http.Request) bool {
	return g.activeSession(r).subject != ""
}

func (g *gate) activeSession(r *http.Request) session {
	s := g.sessionFor(r)
	if s.subject == "" {
		return session{}
	}
	if time.Now().Before(s.until) {
		if generation, ok := g.authorization(membership.With(r.Context(), s.groups), s.subject); ok && generation == s.generation {
			return s
		}
	}
	// Once access fails, restoring grants must require a fresh sign-in.
	g.mu.Lock()
	delete(g.sessions, key(r, sessionCookie))
	g.mu.Unlock()
	return session{}
}
func (g *gate) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data: https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons/ https://cdn.jsdelivr.net/gh/selfhst/icons@main/ https://cdn.jsdelivr.net/npm/@mdi/svg@latest/svg/ https://cdn.jsdelivr.net/npm/simple-icons@latest/icons/; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
	if !g.accepts(r) {
		http.Error(w, "Forbidden", 403)
		return
	}
	path := r.URL.EscapedPath()
	read := r.Method == "GET" || r.Method == "HEAD"
	if g.homeHost != "" {
		if strings.EqualFold(r.Host, g.homeHost) {
			switch path {
			case "/manage", "/manage/":
				if read {
					http.Redirect(w, r, g.origin+"/manage/", http.StatusSeeOther)
					return
				}
				http.NotFound(w, r)
				return
			case "/", "/app.css", "/app.js", "/api/directory", "/api/uptime":
			default:
				http.NotFound(w, r)
				return
			}
		} else {
			switch path {
			case "/api/directory", "/api/uptime", "/app.css", "/app.js":
				http.NotFound(w, r)
				return
			case "/":
				if read {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					if r.Method == "GET" {
						w.Write([]byte(`<!doctype html><meta charset="utf-8"><title>Tianshi Management</title><h1>Tianshi Management</h1><a href="/manage/">Open Management</a>`))
					}
					return
				}
			}
		}
	}
	if path == "/api/manage/config" {
		g.editor(w, r)
		return
	}
	if path == "/auth/logout" {
		if r.Method != "POST" || r.Header.Get("Origin") != g.origin || !g.current(r) {
			http.Error(w, "Forbidden", 403)
			return
		}
		g.mu.Lock()
		delete(g.sessions, key(r, sessionCookie))
		g.mu.Unlock()
		cookie(w, sessionCookie, "", -1)
		http.Redirect(w, r, "/", 303)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		http.Error(w, "Method not allowed", 405)
		return
	}

	var h http.Handler
	switch path {
	case "/auth/branding":
		h = g.routes.Branding
	case "/home":
		target := "/"
		if g.homeOrigin != "" {
			target = g.homeOrigin + "/"
		}
		http.Redirect(w, r, target, http.StatusSeeOther)
		return
	case "/", "/app.css", "/app.js":
		h = g.routes.Home
	case "/api/directory":
		h = g.routes.Directory
	case "/api/uptime":
		h = g.routes.Uptime
	case "/auth/login", "/auth/callback":
		if r.Method != "GET" {
			http.Error(w, "Method not allowed", 405)
			return
		}
		if path == "/auth/login" {
			g.begin(w, r)
		} else {
			g.callback(w, r)
		}
		return
	case "/manage":
		http.Redirect(w, r, "/manage/", http.StatusSeeOther)
		return
	case "/manage/", "/manage/app.css", "/manage/app.js":
		// The compiled shell contains no account data. Its APIs remain session-gated below.
		if g.routes.Management != nil {
			h = http.StripPrefix("/manage", g.routes.Management)
		}
	case "/api/manage/services":
		if !g.current(r) {
			http.Error(w, "Authentication required", 401)
			return
		}
		if !g.admin(g.sessionFor(r)) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		h = g.routes.Inventory
	default:
		http.NotFound(w, r)
		return
	}
	if h == nil {
		http.Error(w, "Unavailable", 503)
		return
	}
	h.ServeHTTP(w, r)
}

func (g *gate) editor(w http.ResponseWriter, r *http.Request) {
	sid := key(r, sessionCookie)
	s := g.activeSession(r)
	if s.subject == "" {
		http.Error(w, "Authentication required", 401)
		return
	}
	if (g.routes.Manage == nil && (g.routes.Editor == nil || !g.admin(s))) || g.csrfKey == "" {
		http.NotFound(w, r)
		return
	}
	mac := hmac.New(sha256.New, []byte(g.csrfKey))
	mac.Write([]byte(sid))
	token := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	switch r.Method {
	case "GET":
		w.Header().Set("X-CSRF-Token", token)
		actor := hmac.New(sha256.New, []byte(g.csrfKey))
		actor.Write([]byte("draft:" + s.subject))
		w.Header().Set("X-Tianshi-Actor", base64.RawURLEncoding.EncodeToString(actor.Sum(nil)))
	case "POST":
		if len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != g.origin ||
			len(r.Header.Values("X-CSRF-Token")) != 1 || !hmac.Equal([]byte(r.Header.Get("X-CSRF-Token")), []byte(token)) {
			http.Error(w, "Forbidden", 403)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "JSON required", 415)
			return
		}
		limit := int64(32 << 10)
		if r.Header.Get("X-Tianshi-Image") == "jpeg" {
			limit = 540 << 10
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
	default:
		http.Error(w, "Method not allowed", 405)
		return
	}
	if g.routes.Manage != nil {
		r = r.WithContext(context.WithValue(membership.With(r.Context(), s.groups), generationKey{}, s.generation))
		admin := g.admin(s)
		if admin {
			v := membership.AdminView{Name: s.displayName, Subject: s.subject, Direct: g.subjects[s.subject]}
			for name := range s.groups {
				if g.adminGroups[name] {
					v.Groups = append(v.Groups, name)
				}
			}
			sort.Strings(v.Groups)
			r = r.WithContext(membership.WithView(r.Context(), v))
		}
		g.routes.Manage(w, r, s.subject, admin)
		return
	}
	g.routes.Editor(w, r, s.subject)
}
