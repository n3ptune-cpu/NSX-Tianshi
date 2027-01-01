package store

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func sampleRules() []PageRule {
	return []PageRule{{Limit: 1, Zone: "lab", Kind: "tcp", Port: 443, Network: netip.MustParsePrefix("192.0.2.0/24")}}
}

func TestAdoptKuma(t *testing.T) {
	s := Store{PageRules: sampleRules()}
	c := fixture()
	c.HomeGroups = append(c.HomeGroups, Group{ID: "kuma-group-1", Name: "Hidden", Hidden: true})
	c.Sites = []Site{{ID: "kuma-page-1", Slug: "one", Zone: "lab", Theme: Theme{Title: "One"}}}
	original := Service{ID: "kuma-check-1", Name: "Reviewed private name", KumaSite: "kuma-page-1", KumaKind: "port", Timing: Timing{60, 3}, Paused: true, HomeGroup: "kuma-group-1", URL: "https://unconfigured.invalid/"}
	c.Services = append(c.Services, original)
	run := func(c *Config, p PageCheck, admin bool, confirm string) error {
		raw, _ := json.Marshal(map[string]any{"ID": original.ID, "Target": p, "ConfirmSite": confirm})
		return s.applyManaged(c, change{ID: "kuma-page-1", Kind: "adopt-kuma", Value: raw, Approved: true}, "issuer", admin, map[string]string{"kuma-page-1": "editor"})
	}
	p := PageCheck{Site: "kuma-page-1", Zone: "lab", Kind: "tcp", Port: 443, Seconds: 3, IP: "192.0.2.7"}
	if run(&c, p, false, p.Site) == nil || run(&c, p, true, "") == nil {
		t.Fatal("missing admin confirmation")
	}
	for _, mutate := range []func(*Config, *PageCheck){
		func(c *Config, _ *PageCheck) { c.Services[1].KumaSite = "kuma-page-2" },
		func(c *Config, _ *PageCheck) { c.Services[1].KumaKind = "ping" },
		func(c *Config, _ *PageCheck) { c.Services[1].Paused = false },
		func(c *Config, _ *PageCheck) { c.Services[1].ShowHome = true },
		func(c *Config, _ *PageCheck) { c.Services[1].URL = "https://web.invalid" },
		func(c *Config, _ *PageCheck) { c.Events[0].ServiceID = original.ID },
		func(c *Config, _ *PageCheck) {
			c.Sites[0].Listings = []Listing{{ServiceID: original.ID, Label: "Shared", Group: "Apps"}}
		},
		func(_ *Config, x *PageCheck) { x.Listed = true; x.Label = "Oops"; x.Group = "Apps" },
		func(_ *Config, x *PageCheck) { x.IP = "192.0.3.8" },
	} {
		raw, _ := json.Marshal(c)
		var copy Config
		if json.Unmarshal(raw, &copy) != nil {
			t.Fatal("fixture")
		}
		x := p
		mutate(&copy, &x)
		before, _ := json.Marshal(copy)
		if run(&copy, x, true, p.Site) == nil {
			t.Fatal("unsafe adoption")
		}
		after, _ := json.Marshal(copy)
		if string(before) != string(after) {
			t.Fatal("failed conversion changed config")
		}
	}
	for _, legacy := range []bool{false, true} {
		c.Services[1] = original
		if legacy {
			c.Services[1].KumaSite = ""
			c.Services[1].KumaKind = ""
		}
		if err := run(&c, p, true, p.Site); err != nil {
			t.Fatal(err)
		}
		got := c.Services[1]
		if len(c.Services) != 2 || got.PageCheck == nil || *got.PageCheck != p || !got.Paused || got.ShowHome || got.Name != original.Name || got.Timing != original.Timing || len(c.Sites[0].Listings) != 0 || run(&c, p, true, p.Site) == nil {
			t.Fatal("invalid conversion")
		}
	}
}

func TestNetworkAllocation(t *testing.T) {
	parent := sampleRules()[0]
	parent.Limit = 3
	db := Store{PageRules: []PageRule{parent}}
	cfg := fixture()
	one, two := parent, parent
	one.Network = netip.MustParsePrefix("192.0.2.7/32")
	one.Limit = 1
	two.Network = netip.MustParsePrefix("192.0.2.128/25")
	two.Limit = 2
	put := func(id string, rule PageRule, admin bool) error {
		site := Site{ID: id, Slug: id, Zone: "lab", Network: []PageRule{rule}, Theme: Theme{Title: id}}
		raw, _ := json.Marshal(site)
		next := cfg
		next.Sites = append([]Site(nil), cfg.Sites...)
		if err := db.applyManaged(&next, change{Kind: "site", ID: id, Approved: true, Value: raw}, "issuer", admin, map[string]string{id: "editor"}); err != nil {
			return err
		}
		if err := next.Validate(); err != nil {
			return err
		}
		cfg = next
		return nil
	}
	if put("one", one, false) == nil || put("one", one, true) != nil || put("two", two, true) != nil {
		t.Fatal("allocation permissions")
	}
	if put("three", one, true) == nil {
		t.Fatal("overcommitted zone")
	}
	for _, mutate := range []func(*PageRule){
		func(r *PageRule) { r.Network = netip.MustParsePrefix("192.0.0.0/16") },
		func(r *PageRule) { r.Port++ }, func(r *PageRule) { r.Host = "private.invalid" },
		func(r *PageRule) { r.Kind = "ping" }, func(r *PageRule) { r.Path = "/admin" },
		func(r *PageRule) { r.Limit++ }, func(r *PageRule) { r.Zone = "elsewhere" },
	} {
		bad := one
		mutate(&bad)
		if put("one", bad, true) == nil {
			t.Fatal("expanded scope", bad)
		}
	}
	roles := map[string]string{"one": "editor", "two": "viewer"}
	view := cfg.scoped(roles)
	if len(view.Sites[0].Network) != 1 || len(view.Sites[1].Network) != 0 {
		t.Fatal("network disclosure")
	}
	check := func(ip string) error {
		raw, _ := json.Marshal(checkInput{Name: "Web", Target: PageCheck{Site: "one", Zone: "lab", IP: ip, Kind: "tcp", Port: 443, Seconds: 3}})
		return db.applyManaged(&cfg, change{Kind: "page-check", ID: "one", Value: raw, Approved: true}, "issuer", false, roles)
	}
	if check("192.0.2.140") == nil || check("192.0.2.7") != nil {
		t.Fatal("wrong network access")
	}
	one.Network = netip.MustParsePrefix("192.0.2.8/32")
	if put("one", one, true) == nil {
		t.Fatal("stranded active check")
	}
}
func TestPageOwnership(t *testing.T) {
	c := fixture()
	c.Sites = []Site{{ID: "one", Slug: "one", Zone: "lab", Theme: Theme{Title: "One"}, Enabled: true, Alerts: true}, {ID: "two", Slug: "two", Zone: "other", Theme: Theme{Title: "Two"}}}
	s := Store{PageRules: sampleRules()}
	x := checkInput{Name: "Private", Target: PageCheck{Site: "one", Zone: "lab", Kind: "tcp", IP: "192.0.2.7", Port: 443, Seconds: 3, Listed: true, History: true, Label: "Web", Group: "Apps"}}
	changeCheck := func(site, role, kind string) error {
		raw, _ := json.Marshal(x)
		return s.applyManaged(&c, change{ID: site, Kind: kind, Value: raw, Approved: true}, "issuer", false, map[string]string{site: role})
	}
	for _, r := range []string{"viewer", "responder", ""} {
		if changeCheck("one", r, "page-check") == nil {
			t.Fatal(r)
		}
	}
	for _, addr := range []string{"127.0.0.1", "192.0.3.7", "100.100.100.100", "::ffff:192.0.2.7", "localhost"} {
		x.Target.IP = addr
		if changeCheck("one", "editor", "page-check") == nil {
			t.Fatal(addr)
		}
	}
	x.Target.IP = "192.0.2.7"
	if changeCheck("one", "editor", "page-check") != nil || c.Validate() != nil {
		t.Fatal("create")
	}
	x.Name = "extra"
	if changeCheck("one", "editor", "page-check") == nil {
		t.Fatal("quota exceeded")
	}
	x.Name = "Private"
	x.ID = c.Services[1].ID
	if len(c.destinations()[x.ID]) != 1 || c.destinations()[x.ID][0].page != "one" {
		t.Fatal("private alert cross-talk")
	}
	if len(c.scoped(map[string]string{"one": "editor"}).Services) != 1 || len(c.scoped(map[string]string{"one": "viewer", "two": "editor"}).Services) != 0 {
		t.Fatal("scoped data")
	}
	x.Target.Site = "two"
	if changeCheck("two", "editor", "page-check") == nil || changeCheck("two", "editor", "remove-check") == nil {
		t.Fatal("cross-page write")
	}
	x.Target.Site = "one"
	x.Target.IP = "192.0.2.8"
	if changeCheck("one", "editor", "page-check") != nil || c.Validate() != nil || c.Services[1].ID == x.ID {
		t.Fatal("replacement")
	}
	x.ID = c.Services[1].ID
	x.Target.Listed = false
	x.Target.History = false
	if changeCheck("one", "editor", "page-check") != nil || c.Validate() != nil || len(c.Sites[0].Listings) != 0 {
		t.Fatal("hide")
	}
	if changeCheck("one", "editor", "remove-check") != nil || len(c.Services) != 1 || c.Validate() != nil {
		t.Fatal("delete")
	}
}

func exercisePageChecks(t *testing.T, ctx context.Context, s *Store, request func(string, string, string, string, int)) {
	cfg, rev, err := s.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	s.PageRules = sampleRules()
	cfg.Sites = append(cfg.Sites, Site{ID: "demo", Zone: "lab", Slug: "demo", Theme: Theme{Title: "Demo"}})
	cfg.Grants = append(cfg.Grants, Grant{ID: "demo-editor", Issuer: "issuer", Subject: "pageuser", SiteID: "demo", Role: "editor"})
	if err := s.Save(ctx, cfg, rev, "owner"); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(map[string]any{"Revision": rev + 1, "Kind": "page-check", "Approved": true, "ID": "demo", "Value": checkInput{Name: "Page probe", Target: PageCheck{Site: "demo", Zone: "lab", IP: "192.0.2.7", Kind: "tcp", Port: 443, Seconds: 4}}})
	request("reader", "POST", "", string(raw), 403)
	request("pageuser", "POST", "", string(raw), 200)
	request("pageuser", "POST", "", string(raw), 409)
	request("pageuser", "GET", "?view=page-checks&site=one", "", 403)
	request("pageuser", "GET", "?view=page-checks&site=demo", "", 200)
	saved, _, err := s.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	id := saved.Services[len(saved.Services)-1].ID
	if !strings.HasPrefix(id, "pc-") {
		t.Fatal("monitor missing")
	}
	now := time.Now().UTC()
	if err := s.Record(ctx, saved, []Observation{{id, now, "down", 7}}, now); err != nil {
		t.Fatal(err)
	}
	rows, err := s.RecentChecks(ctx, saved)
	if err != nil || len(rows[id]) != 1 {
		t.Fatal("unlisted reading", err)
	}
	var count int
	if err := s.pool.QueryRow(ctx, "select count(*) from tianshi.outbox where service=$1", id).Scan(&count); err != nil || count != 0 {
		t.Fatal("unlisted alert", err)
	}
	exerciseKumaMove(t, ctx, s)
}

func exerciseKumaMove(t *testing.T, ctx context.Context, s *Store) {
	c, rev, err := s.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rule := sampleRules()[0]
	rule.Zone = "migration"
	s.PageRules = append(s.PageRules, rule)
	const page = "kuma-page-9"
	const source = "kuma-check-17"
	c.Sites = append(c.Sites, Site{ID: page, Zone: rule.Zone, Slug: "migrated", Theme: Theme{Title: "Sample"}})
	c.Grants = append(c.Grants, Grant{ID: "sample-grant", Issuer: "issuer", Subject: "sample-editor", SiteID: page, Role: "editor"})
	c.HomeGroups = append(c.HomeGroups, Group{ID: "kuma-group-1", Name: "Private candidates", Hidden: true})
	c.Services = append(c.Services, Service{ID: source, HomeGroup: "kuma-group-1", URL: "https://unconfigured.invalid/", Name: "Example TCP", Paused: true, Timing: Timing{60, 3}})
	if err := s.Save(ctx, c, rev, "owner"); err != nil {
		t.Fatal(err)
	}
	rev++
	call := func(method string, admin bool, body string, want int) string {
		t.Helper()
		w := httptest.NewRecorder()
		actor := "sample-editor"
		if admin {
			actor = "owner"
		}
		s.Manage(w, httptest.NewRequest(method, "/api/manage/config", strings.NewReader(body)), actor, "issuer", admin)
		if w.Code != want {
			t.Fatalf("move %s: %d want %d", method, w.Code, want)
		}
		return w.Body.String()
	}
	if !strings.Contains(call("GET", true, "", 200), `"KumaImports":["kuma-check-17"]`) {
		t.Fatal("missing candidate")
	}
	if strings.Contains(call("GET", false, "", 200), source) {
		t.Fatal("private source exposed")
	}
	target := PageCheck{Site: page, Zone: rule.Zone, Kind: "tcp", Port: 443, IP: "192.0.2.7", Seconds: 4}
	body, _ := json.Marshal(map[string]any{"Revision": rev, "Kind": "adopt-kuma", "Approved": true, "ID": page, "Value": map[string]any{"ID": source, "ConfirmSite": page, "Target": target}})
	call("POST", false, string(body), 403)
	call("POST", true, string(body), 200)
	call("POST", true, string(body), 409)
	after, updated, err := s.Load(ctx)
	if err != nil || updated != rev+1 || len(after.Services) != len(c.Services) {
		t.Fatal("non-atomic move", err)
	}
	if result := call("GET", false, "", 200); !strings.Contains(result, "Example TCP") || strings.Contains(result, source) || strings.Contains(result, "Private candidates") {
		t.Fatal("page readback")
	}
	if strings.Contains(call("GET", true, "", 200), source) {
		t.Fatal("source still registered")
	}
}
