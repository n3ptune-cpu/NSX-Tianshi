package snapshot

import (
	"context"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"tianshi/store"
	"time"
)

func TestPageWorkerBoundary(t *testing.T) {
	dir := t.TempDir()
	rule := store.PageRule{Zone: "demo", Kind: "tcp", Port: 443, Network: netip.MustParsePrefix("192.0.2.0/24"), Limit: 2}
	c, err := NewCollector(map[string]HealthCheck{"base": func(context.Context) Outcome { return Healthy }}, time.Second, 1, 1)
	if err != nil || c.EnablePages(dir, []store.PageRule{rule}, 1) != nil {
		t.Fatal("setup", err)
	}
	p := store.PageCheck{Site: "one", Zone: "demo", Kind: "tcp", IP: "192.0.2.10", Port: 443, Seconds: 3, Listed: true, Group: "Group", Label: "Public"}
	cfg := store.Config{Sites: []store.Site{{ID: "one", Zone: "demo"}}, Services: []store.Service{{ID: "pc-one", PageCheck: &p}}}
	if err := PublishControl(context.Background(), sampleSettings{cfg}, dir); err != nil {
		t.Fatal(err)
	}
	ctrl, ok := c.pages.read()
	if !ok || ctrl.Active["pc-one"] || len(ctrl.PageActive) != 1 || ctrl.PageChecks["pc-one"].Label != "" {
		t.Fatal("wrong control")
	}
	if _, err := c.pages.build("pc-one", ctrl.PageChecks["pc-one"]); err != nil {
		t.Fatal(err)
	}
	p.Port = 80
	if _, err := c.pages.build("pc-one", p); err == nil {
		t.Fatal("unapproved port")
	}
	p.Port = 443
	p.IP = "192.0.3.10"
	if _, err := c.pages.build("pc-one", p); err == nil {
		t.Fatal("unapproved IP")
	}
	rule.Limit = 5
	if c.EnablePages(dir, []store.PageRule{rule}, 1) == nil {
		t.Fatal("worker overcommitted")
	}
}

func TestPageWorkerLifecycle(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		r := store.PageRule{Zone: "private-zone", Kind: "tcp", Port: 443, Network: netip.MustParsePrefix("192.0.2.0/24"), Limit: 2}
		a, b := r, r
		a.Limit, b.Limit = 1, 1
		a.Network = netip.MustParsePrefix("192.0.2.7/32")
		b.Network = netip.MustParsePrefix("192.0.2.8/32")
		p := store.PageCheck{Site: "one", Zone: r.Zone, Kind: "tcp", IP: "192.0.2.7", Port: 443, Seconds: 3, Listed: true, Group: "Group", Label: "Visible"}
		cfg := store.Config{Sites: []store.Site{
			{ID: "one", Slug: "one", Zone: r.Zone, Network: []store.PageRule{a}, Enabled: true, Theme: store.Theme{Title: "First"}, Listings: []store.Listing{{ServiceID: "pc-one", Label: p.Label, Group: p.Group}}},
			{ID: "two", Slug: "two", Zone: r.Zone, Network: []store.PageRule{b}, Enabled: true, Theme: store.Theme{Title: "Second"}},
		}, Services: []store.Service{{ID: "pc-one", Name: "Secret name", PageCheck: &p}}}
		publish := func() {
			if err := PublishControl(ctx, sampleSettings{cfg}, dir); err != nil {
				t.Fatal(err)
			}
		}
		publish()
		c, _ := NewCollector(map[string]HealthCheck{"base": func(context.Context) Outcome { return Healthy }}, 5*time.Second, 1, 16)
		if err := c.EnablePages(dir, []store.PageRule{r}, 1); err != nil {
			t.Fatal(err)
		}
		ctrl, ok := c.pages.read()
		if !ok || len(ctrl.PageActive) != 1 {
			t.Fatal("missing active check")
		}
		ctrl.PageChecks["pc-other"] = p
		c.pages.restrict(&ctrl)
		if len(ctrl.PageChecks) != 0 {
			t.Fatal("page quota not enforced")
		}
		calls := 0
		var wg sync.WaitGroup
		go c.runPages(ctx, make(chan struct{}, 1), &wg, func(id string, target store.PageCheck) (HealthCheck, error) {
			if _, err := c.pages.build(id, target); err != nil {
				return nil, err
			}
			return func(context.Context) Outcome { calls++; return Healthy }, nil
		})
		synctest.Wait()
		if calls != 1 || c.Readings()["pc-one"].State != "up" {
			t.Fatal("dispatch", calls)
		}
		if err := publishSites(dir, cfg, c.Readings(), time.Now(), time.Minute, nil); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(filepath.Join(dir, "sites.json"))
		if err != nil || strings.Count(string(raw), "Visible") != 1 || !strings.Contains(string(raw), `"state":"up"`) {
			t.Fatal("public output", string(raw), err)
		}
		for _, secret := range []string{"pc-one", "Secret name", p.IP, r.Zone} {
			if strings.Contains(string(raw), secret) {
				t.Fatal("leak", secret)
			}
		}
		cfg.Services[0].Paused = true
		publish()
		time.Sleep(31 * time.Second)
		synctest.Wait()
		if calls != 1 {
			t.Fatal("paused dispatch")
		}
		cfg.Services[0].Paused = false
		publish()
		time.Sleep(30 * time.Second)
		synctest.Wait()
		if calls != 2 {
			t.Fatal("resume", calls)
		}
		publish()
		time.Sleep(100 * time.Second)
		synctest.Wait()
		if calls != 4 {
			t.Fatal("stale dispatch", calls)
		}
		p.IP = "192.0.2.8"
		publish()
		time.Sleep(31 * time.Second)
		synctest.Wait()
		if calls != 4 || len(c.History("pc-one")) != 0 {
			t.Fatal("out of scope check retained")
		}
		cancel()
		synctest.Wait()
		wg.Wait()
	})
}
