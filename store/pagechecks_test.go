package store

import (
	"context"
	"encoding/json"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func sampleRules() []PageRule {
	return []PageRule{{Limit: 1, Zone: "lab", Kind: "tcp", Port: 443, Network: netip.MustParsePrefix("192.0.2.0/24")}}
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
}
