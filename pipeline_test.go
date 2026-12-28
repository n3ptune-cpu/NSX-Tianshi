package snapshot

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"tianshi/store"
)

func TestDiscordNotification(t *testing.T) {
	endpoint := netip.MustParseAddrPort("192.0.2.1:443")
	if _, err := DiscordWebhook("123", endpoint, "secret"); err != nil {
		t.Fatal(err)
	}
	if _, err := DiscordWebhook("123", endpoint, "secret/other"); err == nil {
		t.Fatal("invalid secret")
	}
	for down, label := range map[bool]string{true: "Down", false: "Recovered"} {
		req, err := notificationRequest(context.Background(), "https://discord.com", "secret", true, store.Alert{Service: "web", Down: down, Checked: time.Unix(123, 0)})
		if err != nil {
			t.Fatal(err)
		}
		var body struct {
			Content  string
			Mentions struct{ Parse []string } `json:"allowed_mentions"`
		}
		if json.NewDecoder(req.Body).Decode(&body) != nil || body.Content != "**"+label+"** · `web` · <t:123:F>" || body.Mentions.Parse == nil || len(body.Mentions.Parse) != 0 || req.Header.Get("Authorization") != "" {
			t.Fatal("unexpected Discord request")
		}
	}
}
func TestTargetPolicy(t *testing.T) {
	target := Target{"demo", "https://health.invalid/ready", netip.MustParseAddrPort("192.0.2.1:443")}
	if _, err := Registry([]Target{target}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []Target{
		{"demo", "https://a:b@health.invalid/", target.Address},
		{"demo", "https://health.invalid/?token=test", target.Address},
		{"demo", "https://health.invalid:9000/", target.Address},
		{"demo", "https://health.invalid/", netip.MustParseAddrPort("127.0.0.1:443")},
		{"demo", "https://health.invalid/", netip.MustParseAddrPort("[fe80::1]:443")},
		{"demo", "file:///test", target.Address},
	} {
		if _, err := Registry([]Target{bad}); err == nil {
			t.Fatalf("unexpected approval for %v", bad)
		}
	}
	if _, err := Registry([]Target{target, target}); err == nil {
		t.Fatal("duplicate id accepted")
	}
	if _, err := Webhook("http://alerts.invalid", netip.MustParseAddrPort("192.0.2.1:80"), "test"); err == nil {
		t.Fatal("plaintext webhook accepted")
	}
}

func TestProbeResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.WriteHeader(204)
		case "/redirect":
			http.Redirect(w, r, "/ok", 302)
		default:
			w.WriteHeader(503)
		}
	}))
	defer srv.Close()
	client, err := approvedClient("http://sample.invalid", netip.MustParseAddrPort("192.0.2.1:80"), false)
	if err != nil {
		t.Fatal(err)
	}
	// Keep the redirect policy but replace the dialer for this loopback fixture.
	client.Transport = srv.Client().Transport
	for path, want := range map[string]Outcome{"/ok": Healthy, "/redirect": Failed, "/fail": Failed} {
		if probe(t.Context(), client, srv.URL+path) != want {
			t.Fatal(path)
		}
	}
}

func TestMeasurementHandoff(t *testing.T) {
	dir := t.TempDir()
	c, err := NewCollector(map[string]HealthCheck{"demo": func(context.Context) Outcome { return Healthy }}, time.Second, 2, 8)
	if err != nil {
		t.Fatal(err)
	}
	c.measure(t.Context(), c.series["demo"])
	if err := c.Export(dir); err != nil {
		t.Fatal(err)
	}
	samples, err := readSamples(dir)
	if err != nil || len(samples) != 1 || samples[0].State != "up" || samples[0].ID != "demo" {
		t.Fatal(samples, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "measurements.json"), []byte(`[{"ID":"demo","State":"bad"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readSamples(dir); err == nil {
		t.Fatal("accepted invalid reading")
	}
}

func TestHistoryOptIn(t *testing.T) {
	c := store.Config{HomeGroups: []store.Group{{ID: "home", Name: "Home"}},
		StatusGroups: []store.Group{{ID: "pub", Name: "Status"}},
		Services: []store.Service{{ID: "hidden_id", Name: "hidden_name", URL: "https://host.invalid",
			HomeGroup: "home", StatusGroup: "pub", Published: true, PublicLabel: "Example"}}}
	c.Status.Title = "Example Network"
	c.Services[0].Icon = "Shield"
	h := map[string]store.History{"hidden_id": {Days: make([]int, 30), MS: 15}}
	for _, share := range []bool{false, true} {
		c.Services[0].ShareHistory = share
		raw, err := buildFeed(c, nil, time.Now(), time.Minute, h)
		if err != nil || !json.Valid(raw) || bytes.Contains(raw, []byte("hidden")) ||
			bytes.Contains(raw, []byte("Shield")) || !bytes.Contains(raw, []byte(`"title":"Example Network"`)) ||
			bytes.Contains(raw, []byte("history")) != share {
			t.Fatal(string(raw), err)
		}
	}
}
