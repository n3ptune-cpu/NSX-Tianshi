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

type discordPayload struct {
	Content string
	Embeds  []struct {
		Title, Description string
		Color              int
		Fields             []struct{ Name, Value string }
		Footer             struct{ Text string }
	}
	Mentions struct{ Parse []string } `json:"allowed_mentions"`
}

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
		var body discordPayload
		if json.NewDecoder(req.Body).Decode(&body) != nil || len(body.Embeds) != 1 || body.Content != "" || body.Mentions.Parse == nil || len(body.Mentions.Parse) != 0 || req.Header.Get("Authorization") != "" {
			t.Fatal("unexpected Discord request")
		}
		e := body.Embeds[0]
		if e.Title != map[bool]string{true: "🔴 ", false: "🟢 "}[down]+label || e.Color != map[bool]int{true: 0xef4444, false: 0x22c55e}[down] || e.Description != "**`web`**" || len(e.Fields) != 1 || e.Fields[0].Name != "Observed" || e.Fields[0].Value != "<t:123:F> · <t:123:R>" || e.Footer.Text != "Tianshi · Uptime" {
			t.Fatal(e)
		}
	}
}
func TestPrivateDiscordName(t *testing.T) {
	a := store.Alert{Service: "stable-id", PrivateName: "Storage", Down: true, Checked: time.Unix(123, 0)}
	req, err := notificationRequest(context.Background(), "https://discord.com", "secret", true, a)
	if err != nil {
		t.Fatal(err)
	}
	var message discordPayload
	rawBody := new(bytes.Buffer)
	if _, err := rawBody.ReadFrom(req.Body); err != nil || bytes.Contains(rawBody.Bytes(), []byte("stable-id")) || json.Unmarshal(rawBody.Bytes(), &message) != nil || len(message.Embeds) != 1 || message.Embeds[0].Description != "**`Storage`**" || message.Embeds[0].Title != "🔴 Down" || len(message.Embeds[0].Fields) != 1 || message.Embeds[0].Fields[0].Value != "<t:123:F> · <t:123:R>" {
		t.Fatal(message)
	}
	raw, _ := json.Marshal(a)
	if bytes.Contains(raw, []byte("Storage")) || !bytes.Contains(raw, []byte("stable-id")) {
		t.Fatal("webhook contract changed")
	}
}
func TestPinnedProtocols(t *testing.T) {
	for _, test := range []struct {
		raw, addr string
		valid     bool
	}{
		{"tcp://192.0.2.1:443", "192.0.2.1:443", true},
		{"tls://health.invalid:443", "192.0.2.1:443", true},
		{"dns://_health.example.invalid:53", "192.0.2.1:53", true},
		{"dns://192.0.2.1:53", "192.0.2.1:53", false},
		{"dns://example.invalid:22", "192.0.2.1:22", false},
		{"tcp://192.0.2.2:443", "192.0.2.1:443", false},
		{"tcp://127.0.0.1:22", "127.0.0.1:22", false},
		{"tls://health.invalid:443/login", "192.0.2.1:443", false},
	} {
		_, err := Registry([]Target{{"svc", test.raw, netip.MustParseAddrPort(test.addr)}})
		if (err == nil) != test.valid {
			t.Fatal(test.raw, err)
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

func TestControlExpiryDuringPublisherOutage(t *testing.T) {
	dir := t.TempDir()
	calls := 0
	check := Controlled(dir, map[string]HealthCheck{"sample": func(context.Context) Outcome { calls++; return Healthy }})["sample"]
	for _, step := range []struct {
		expires time.Duration
		want    Outcome
	}{
		{time.Minute, Healthy}, {-time.Second, Unknown}, {time.Minute, Healthy},
	} {
		raw, err := json.Marshal(Control{Expires: time.Now().Add(step.expires), Active: map[string]bool{"sample": true}})
		if err != nil {
			t.Fatal(err)
		}
		if err = atomicFile(filepath.Join(dir, "control.json"), raw); err != nil {
			t.Fatal(err)
		}
		if got := check(context.Background()); got != step.want {
			t.Fatal("control expiry", got)
		}
	}
	if calls != 2 {
		t.Fatal("ran probe without current approval")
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

func TestSiteEvents(t *testing.T) {
	now := time.Now().UTC()
	cfg := store.Config{Sites: []store.Site{{ID: "one", Slug: "first", Enabled: true, Theme: store.Theme{Title: "First"}}, {ID: "two", Slug: "second", Enabled: true, Theme: store.Theme{Title: "Second"}}}, Events: []store.Event{{ID: "a", Kind: "incident", Title: "OnlyRoot", Message: "Update", Start: now}, {ID: "b", Kind: "incident", SiteID: "one", Title: "OnlyFirst", Message: "Update", Start: now}}}
	root, err := buildFeed(cfg, nil, now, time.Minute, nil)
	if err != nil || bytes.Contains(root, []byte("OnlyFirst")) || !bytes.Contains(root, []byte("OnlyRoot")) {
		t.Fatal(err, string(root))
	}
	dir := t.TempDir()
	if err := publishSites(dir, cfg, nil, now, time.Minute, nil); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "sites.json"))
	var pages map[string]json.RawMessage
	if err != nil || json.Unmarshal(b, &pages) != nil || len(pages) != 2 || bytes.Contains(b, []byte("OnlyRoot")) || !bytes.Contains(pages["first"], []byte("OnlyFirst")) || bytes.Contains(pages["second"], []byte("OnlyFirst")) {
		t.Fatal(err, string(b))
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
