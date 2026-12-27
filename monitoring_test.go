package snapshot

import (
	"context"
	"testing"
	"time"
)

func TestCollectorReadings(t *testing.T) {
	ok := false
	registry := map[string]HealthCheck{"demo": func(context.Context) bool { return ok }}
	c, err := NewCollector(registry, time.Second, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	delete(registry, "demo")
	if len(c.Readings()) != 0 || c.History("other") != nil {
		t.Fatal("unexpected initial measurements")
	}
	for i, want := range []string{"up", "degraded", "down", "down", "up", "degraded"} {
		ok = i == 0 || i == 4
		c.measure(t.Context(), c.series["demo"])
		m := c.Readings()["demo"]
		if m.State != want || m.Checked.IsZero() || m.Target != "" || m.Diagnostic != "" {
			t.Fatalf("step %d: %+v", i, m)
		}
	}
	h := c.History("demo")
	if len(h) != 3 || h[0].OK || !h[1].OK || h[2].OK || h[2].Elapsed < 0 {
		t.Fatalf("unexpected history: %+v", h)
	}
	h[1].OK = false
	delete(c.Readings(), "demo")
	if !c.History("demo")[1].OK || len(c.Readings()) != 1 {
		t.Fatal("mutating copies changed collector")
	}
}

func TestCollectorDeadline(t *testing.T) {
	check := func(ctx context.Context) bool {
		<-ctx.Done()
		return true
	}
	c, err := NewCollector(map[string]HealthCheck{"demo": check}, time.Millisecond, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	c.measure(t.Context(), c.series["demo"])
	if c.Readings()["demo"].State != "down" {
		t.Fatal("late success accepted")
	}
}

func TestCollectorShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	check := func(context.Context) bool {
		cancel()
		return false
	}
	c, err := NewCollector(map[string]HealthCheck{"demo": check}, time.Second, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Run(ctx, 2*time.Second); err != context.Canceled || len(c.Readings()) != 0 {
		t.Fatalf("shutdown: %v, readings: %v", err, c.Readings())
	}
}

func TestCollectorPolicy(t *testing.T) {
	for _, registry := range []map[string]HealthCheck{nil, {"demo": nil}, {" ": func(context.Context) bool { return true }}} {
		if _, err := NewCollector(registry, time.Second, 1, 1); err == nil {
			t.Fatal("invalid registry accepted")
		}
	}
}
