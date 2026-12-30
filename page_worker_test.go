package snapshot

import (
	"context"
	"net/netip"
	"testing"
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
	cfg := store.Config{Services: []store.Service{{ID: "pc-one", PageCheck: &p}}}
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
