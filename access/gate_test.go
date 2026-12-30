package access

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"tianshi/internal/membership"
	"time"
)

type fake struct{ state, nonce, verifier string }

func (f *fake) start(_ context.Context, s, n, v string) (string, error) {
	f.state = s
	f.nonce = n
	f.verifier = v
	return "https://id.example/login", nil
}
func (f *fake) finish(_ context.Context, code, n, v string) (string, time.Time, membership.Groups, string, error) {
	if f.nonce != n || f.verifier != v || n == "" || v == "" {
		return "", time.Time{}, nil, "", invalid
	}
	return code, time.Now().Add(time.Hour), nil, "Alex", nil
}
func TestSplitOrigins(t *testing.T) {
	c := Config{
		Origin: "https://manage.example", HomeOrigin: "https://home.example",
		Allowed:  []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")},
		Subjects: []string{"owner"}, Proxies: []netip.Addr{netip.MustParseAddr("198.51.100.1")},
	}
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	g, err := newGate(c, Routes{Home: ok, Directory: ok, Uptime: ok, Management: ok, Inventory: ok, Editor: func(w http.ResponseWriter, r *http.Request, _ string) { ok.ServeHTTP(w, r) }}, new(fake))
	if err != nil {
		t.Fatal(err)
	}
	g.sessions["owner-session"] = session{subject: "owner", until: time.Now().Add(time.Hour)}
	send := func(method, url, peer, client string, verified, signedIn bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, url, nil)
		r.RemoteAddr = peer
		r.Header.Set("X-Real-IP", client)
		if verified {
			r.TLS = &tls.ConnectionState{VerifiedChains: [][]*x509.Certificate{{{}}}}
		}
		if signedIn {
			r.AddCookie(&http.Cookie{Name: sessionCookie, Value: "owner-session"})
		}
		w := httptest.NewRecorder()
		g.ServeHTTP(w, r)
		return w
	}
	proxy, direct := "198.51.100.1:1234", "203.0.113.7:1234"
	for _, tc := range []struct {
		method, origin, path, peer, client string
		verified, signedIn                 bool
		code                               int
		location                           string
	}{
		{"GET", c.HomeOrigin, "/", proxy, "192.0.2.2", true, false, 200, ""},
		{"GET", c.HomeOrigin, "/api/directory", proxy, "203.0.113.7", true, false, 403, ""},
		{"GET", c.HomeOrigin, "/manage/", proxy, "192.0.2.2", true, false, 303, c.Origin + "/manage/"},
		{"GET", c.HomeOrigin, "/auth/callback", proxy, "192.0.2.2", true, false, 404, ""},
		{"POST", c.HomeOrigin, "/api/manage/config", proxy, "192.0.2.2", true, true, 404, ""},
		{"GET", c.Origin, "/manage/", direct, "192.0.2.2", true, true, 403, ""},
		{"GET", c.Origin, "/manage/", proxy, "203.0.113.7", false, true, 403, ""},
		{"GET", c.Origin, "/manage/", proxy, "", true, true, 403, ""},
		{"GET", c.Origin, "/manage/", proxy, "203.0.113.7", true, false, 200, ""},
		{"GET", c.Origin, "/manage/app.css", proxy, "203.0.113.7", true, false, 200, ""},
		{"GET", c.Origin, "/manage/app.js", proxy, "203.0.113.7", true, false, 200, ""},
		{"GET", c.Origin, "/api/manage/config", proxy, "203.0.113.7", true, false, 401, ""},
		{"GET", c.Origin, "/api/manage/config", proxy, "203.0.113.7", true, true, 200, ""},
		{"POST", c.Origin, "/api/manage/config", proxy, "203.0.113.7", true, true, 403, ""},
		{"GET", c.Origin, "/home", proxy, "203.0.113.7", true, true, 303, c.HomeOrigin + "/"},
		{"GET", c.Origin, "/", proxy, "203.0.113.7", true, false, 200, ""},
		{"GET", "https://other.example", "/manage/", proxy, "203.0.113.7", true, true, 403, ""},
	} {
		w := send(tc.method, tc.origin+tc.path, tc.peer, tc.client, tc.verified, tc.signedIn)
		if w.Code != tc.code || w.Header().Get("Location") != tc.location {
			t.Errorf("%s %s%s: %d %q, want %d %q", tc.method, tc.origin, tc.path, w.Code, w.Header().Get("Location"), tc.code, tc.location)
		}
	}
	for _, path := range []string{"/api/directory", "/api/uptime", "/app.js", "/app.css"} {
		if w := send("GET", c.Origin+path, proxy, "203.0.113.7", true, true); w.Code != 404 {
			t.Errorf("Home path %s leaked: %d", path, w.Code)
		}
	}
	for i := range 512 {
		w := send("GET", c.Origin+"/auth/login", proxy, "203.0.113.7", true, false)
		if (i < 8 && w.Code != 303) || (i >= 8 && w.Code != 429) {
			t.Fatalf("login %d: %d", i, w.Code)
		}
	}
	if w := send("GET", c.Origin+"/auth/login", proxy, "203.0.113.8", true, false); w.Code != 303 {
		t.Fatal("second client blocked", w.Code)
	}
	c.Proxies = nil
	if _, err := newGate(c, Routes{}, new(fake)); err == nil {
		t.Fatal("split mode accepted without a trusted proxy")
	}
}

func TestPrivate(t *testing.T) {
	c := Config{Origin: "https://private.example", Allowed: []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}, Subjects: []string{"owner"}, Proxies: []netip.Addr{netip.MustParseAddr("198.51.100.1")}}
	f := new(fake)
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	g, err := newGate(c, Routes{Home: ok, Management: ok, Directory: ok, Inventory: ok, Editor: func(w http.ResponseWriter, r *http.Request, subject string) {
		if subject != "owner" {
			t.Error("wrong actor")
		}
		w.WriteHeader(200)
	}}, f)
	if err != nil {
		t.Fatal(err)
	}
	send := func(r *http.Request, status int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		g.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s: got %d expected %d", r.URL.Path, w.Code, status)
		}
		return w
	}
	req := func(path string, cookie *http.Cookie) *http.Request {
		r := httptest.NewRequest("GET", c.Origin+path, nil)
		r.RemoteAddr = "192.0.2.25:3456"
		if cookie != nil {
			r.AddCookie(cookie)
		}
		return r
	}
	granted := true
	g.routes.Delegate = func(_ context.Context, subject string) bool { return granted && subject == "viewer" }
	g.routes.Uptime = ok
	for _, path := range []string{"/", "/app.css", "/app.js", "/api/directory", "/api/uptime"} {
		send(req(path, nil), 200)
		outside := req(path, nil)
		outside.RemoteAddr = "203.0.113.1:1234"
		send(outside, 403)
	}
	g.sessions["test-delegate"] = session{subject: "viewer", until: time.Now().Add(time.Hour)}
	viewer := &http.Cookie{Name: sessionCookie, Value: "test-delegate"}
	send(req("/manage/", viewer), 200)
	send(req("/api/manage/services", viewer), 403)
	granted = false
	send(req("/manage/", viewer), 200)
	send(req("/api/manage/services", viewer), 401)
	send(req("/", nil), 200)
	send(req("/api/directory", nil), 200)
	send(req("/manage/", nil), 200)
	send(req("/manage/app.css", nil), 200)
	send(req("/manage/app.js", nil), 200)
	send(req("/api/manage/services", nil), 401)
	send(req("/socket.io/", nil), 404)
	send(req("/manage/%2e%2e/app.js", nil), 404)
	r := req("/", nil)
	r.Host = "status.example"
	send(r, 403)
	r = req("/", nil)
	r.RemoteAddr = "203.0.113.1:123"
	r.Header.Set("X-Real-IP", "192.0.2.10")
	r.Header.Set("X-Forwarded-For", "192.0.2.10")
	send(r, 403)
	r.RemoteAddr = "198.51.100.1:123"
	send(r, 200)
	r.Header.Add("X-Real-IP", "192.0.2.11")
	send(r, 403)
	r.Header.Del("X-Real-IP")
	send(r, 403)
	r = req("/", nil)
	r.TLS = nil
	send(r, 403)
	start := func() *http.Cookie { return send(req("/auth/login", nil), 303).Result().Cookies()[0] }
	cb := func(code string) *http.Request { return req("/auth/callback?state="+f.state+"&code="+code, nil) }
	flow := start()
	send(cb("owner"), 403)
	send(req("/auth/callback?state=wrong&code=owner", flow), 403)
	r = cb("other")
	r.AddCookie(flow)
	send(r, 403)
	flow = start()
	r = cb("owner")
	r.AddCookie(flow)
	w := send(r, 303)
	send(r, 403)
	var sid *http.Cookie
	for _, k := range w.Result().Cookies() {
		if k.Name == sessionCookie {
			sid = k
		}
	}
	if sid == nil || !sid.Secure || !sid.HttpOnly || sid.Domain != "" || sid.Path != "/" || sid.SameSite != http.SameSiteLaxMode {
		t.Fatal("unsafe cookie")
	}
	send(req("/manage/", sid), 200)
	send(req("/api/manage/config", nil), 401)
	edit := req("/api/manage/config", sid)
	token := send(edit, 200).Header().Get("X-CSRF-Token")
	if token == "" {
		t.Fatal("missing CSRF token")
	}
	edit.Method = "POST"
	edit.Header.Set("Origin", c.Origin)
	send(edit, 403)
	edit.Header.Set("X-CSRF-Token", token)
	edit.Header.Set("Origin", "https://other.invalid")
	send(edit, 403)
	edit.Header.Set("Origin", c.Origin)
	send(edit, 415)
	edit.Header.Set("Content-Type", "application/json")
	send(edit, 200)
	edit.Header.Set("X-CSRF-Token", "wrong")
	send(edit, 403)
	send(req("/api/manage/services", sid), 200)
	r = req("/api/manage/services", sid)
	r.RemoteAddr = "203.0.113.2:1"
	send(r, 403)
	r = req("/auth/logout", sid)
	r.Method = "POST"
	send(r, 403)
	r.Header.Set("Origin", c.Origin)
	send(r, 303)
	send(req("/api/manage/services", sid), 401)
	g.sessions[sid.Value] = session{subject: "owner", until: time.Now().Add(-time.Minute)}
	send(req("/api/manage/services", sid), 401)
	c.Subjects = nil
	if _, err := newGate(c, Routes{}, f); err == nil {
		t.Fatal("missing subjects")
	}
}

func TestAssignedManagementAndAllowlistedHome(t *testing.T) {
	c := Config{Origin: "https://private.example", Allowed: []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}, Subjects: []string{"owner"}}
	active := true
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	g, err := newGate(c, Routes{Home: ok, Directory: ok,
		Delegate: func(_ context.Context, sub string) bool { return active && sub == "guest" },
		Manage: func(w http.ResponseWriter, _ *http.Request, sub string, admin bool) {
			if admin || sub != "guest" {
				t.Fatal("wrong role")
			}
			w.WriteHeader(200)
		},
	}, new(fake))
	if err != nil {
		t.Fatal(err)
	}
	g.sessions["test"] = session{subject: "guest", until: time.Now().Add(time.Minute)}
	check := func(path string, want int) {
		t.Helper()
		r := httptest.NewRequest("GET", c.Origin+path, nil)
		r.RemoteAddr = "192.0.2.25:3456"
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: "test"})
		w := httptest.NewRecorder()
		g.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s returned %d", path, w.Code)
		}
	}
	check("/", 200)
	check("/api/directory", 200)
	check("/api/manage/services", 403)
	check("/api/manage/config", 200)
	active = false
	check("/api/manage/config", 401)
}

func TestGroupOnlyAdministrator(t *testing.T) {
	c := Config{Origin: "https://admin.example", Allowed: []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}, AdminGroups: []string{"operators"}}
	g, err := newGate(c, Routes{}, new(fake))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := g.authorization(context.Background(), "operators"); ok {
		t.Fatal("subject treated as group")
	}
	if _, ok := g.authorization(membership.With(context.Background(), membership.Groups{"operators": true}), "person"); !ok {
		t.Fatal("missing administrator")
	}
}
