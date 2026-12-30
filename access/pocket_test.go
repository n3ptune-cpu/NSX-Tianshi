package access

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"tianshi/internal/membership"
	"time"
)

// Local TLS issuer with an ephemeral signing key. Never contacts Pocket ID.
func TestOIDC(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	enc := base64.RawURLEncoding.EncodeToString
	part := func(v any) string { b, _ := json.Marshal(v); return enc(b) }
	var issuer string
	type challenge struct{ nonce, pkce string }
	requests := make(chan challenge, 1)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		out := json.NewEncoder(w)
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			out.Encode(map[string]any{"issuer": issuer, "authorization_endpoint": issuer + "/authorize", "token_endpoint": issuer + "/token", "jwks_uri": issuer + "/keys", "id_token_signing_alg_values_supported": []string{"RS256"}})
		case "/keys":
			out.Encode(map[string]any{"keys": []any{map[string]string{"kid": "test", "kty": "RSA", "alg": "RS256", "use": "sig", "n": enc(key.N.Bytes()), "e": "AQAB"}}})
		case "/token":
			var ch challenge
			select {
			case ch = <-requests:
			default:
				http.Error(w, "invalid request", 400)
				return
			}
			sum := sha256.Sum256([]byte(r.FormValue("code_verifier")))
			if ch.pkce != enc(sum[:]) || r.FormValue("redirect_uri") != "https://private.example/auth/callback" {
				t.Error("wrong verifier or callback")
				w.WriteHeader(400)
				return
			}
			now := time.Now()
			claims := map[string]any{"iss": issuer, "aud": "app", "nonce": ch.nonce, "sub": "owner", "iat": now.Unix(), "exp": now.Add(time.Hour).Unix()}
			switch r.FormValue("code") {
			case "group":
				claims["sub"] = "member"
				claims["groups"] = []string{"ops", "unrelated"}
				claims["preferred_username"] = "Alex"
			case "malformed":
				claims["groups"] = "ops"
			case "wrongcase":
				claims["sub"] = "member"
				claims["groups"] = []string{"Ops"}
			case "wrongnonce":
				claims["nonce"] = "no"
			case "wrongissuer":
				claims["iss"] = "https://other.invalid"
			case "wrongaud":
				claims["aud"] = "other"
			case "expired":
				claims["exp"] = now.Add(-time.Hour).Unix()
			case "unauthorised":
				claims["sub"] = "other"
			}
			payload := part(map[string]string{"alg": "RS256", "kid": "test"}) + "." + part(claims)
			hash := sha256.Sum256([]byte(payload))
			sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, hash[:])
			if err != nil {
				t.Error(err)
				return
			}
			if r.FormValue("code") == "badsig" {
				sig[0] ^= 1
			}
			out.Encode(map[string]string{"access_token": "sample", "token_type": "Bearer", "id_token": payload + "." + enc(sig)})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	issuer = server.URL
	config := Config{Origin: "https://private.example", ClientID: "app", ClientSecret: "test", Issuer: issuer, AdminGroups: []string{"ops"}, Subjects: []string{"owner"}, Allowed: []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}}
	handler, err := New(config, Routes{Inventory: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }),
		Manage: func(w http.ResponseWriter, r *http.Request, subject string, admin bool) {
			v := membership.View(r.Context())
			if !admin || v == nil || v.Subject != subject {
				t.Fatal("missing verified identity")
			}
			if subject == "member" && (v.Direct || v.Name != "Alex" || len(v.Groups) != 1 || v.Groups[0] != "ops") {
				t.Fatal("incorrect group attribution")
			}
			if subject == "owner" && (!v.Direct || len(v.Groups) != 0 || v.Name != "") {
				t.Fatal("incorrect direct attribution")
			}
			w.WriteHeader(204)
		}})
	if err != nil {
		t.Fatal(err)
	}
	handler.(*gate).id.(*pocket).client.Transport = server.Client().Transport
	for _, code := range []string{"wrongnonce", "wrongissuer", "wrongaud", "expired", "unauthorised", "badsig", "malformed", "wrongcase", "group", "valid"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", config.Origin+"/auth/login", nil))
		if w.Code != 303 {
			t.Fatalf("login %d", w.Code)
		}
		uri, _ := w.Result().Location()
		args := uri.Query()
		if args.Get("code_challenge_method") != "S256" || args.Get("nonce") == "" || args.Get("state") == "" {
			t.Fatal("missing login parameters")
		}
		requests <- challenge{args.Get("nonce"), args.Get("code_challenge")}
		req := httptest.NewRequest("GET", config.Origin+"/auth/callback?state="+args.Get("state")+"&code="+code, nil)
		req.AddCookie(w.Result().Cookies()[0])
		cb := httptest.NewRecorder()
		handler.ServeHTTP(cb, req)
		if code != "valid" && code != "group" {
			if cb.Code != 403 {
				t.Fatalf("%s returned %d", code, cb.Code)
			}
			continue
		}
		if cb.Code != 303 {
			t.Fatalf("valid callback %d", cb.Code)
		}
		api := httptest.NewRequest("GET", config.Origin+"/api/manage/services", nil)
		for _, c := range cb.Result().Cookies() {
			if c.Name == sessionCookie {
				if code == "group" && (c.MaxAge > 300 || c.MaxAge < 1) {
					t.Fatal("group session lifetime")
				}
				api.AddCookie(c)
			}
		}
		rw := httptest.NewRecorder()
		handler.ServeHTTP(rw, api)
		if rw.Code != 200 {
			t.Fatal("session missing")
		}
		api.URL.Path = "/api/manage/config"
		api.RequestURI = api.URL.Path
		view := httptest.NewRecorder()
		handler.ServeHTTP(view, api)
		if view.Code != 204 {
			t.Fatal("access view", view.Code)
		}
	}
}
