package snapshot

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"tianshi/store"
)

func TestCollectorReadings(t *testing.T) {
	outcome := Failed
	registry := map[string]HealthCheck{"demo": func(context.Context) Outcome { return outcome }}
	c, err := NewCollector(registry, time.Second, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	delete(registry, "demo")
	if len(c.Readings()) != 0 || c.History("other") != nil {
		t.Fatal("unexpected initial measurements")
	}
	for i, want := range []string{"up", "degraded", "down", "down", "up", "degraded"} {
		outcome = Failed
		if i == 0 || i == 4 {
			outcome = Healthy
		}
		c.measure(t.Context(), c.series["demo"])
		m := c.Readings()["demo"]
		if m.State != want || m.Checked.IsZero() || m.Target != "" || m.Diagnostic != "" {
			t.Fatalf("step %d: %+v", i, m)
		}
	}
	h := c.History("demo")
	if len(h) != 3 || h[0].Outcome != Failed || h[1].Outcome != Healthy || h[2].Outcome != Failed || h[2].Elapsed < 0 {
		t.Fatalf("unexpected history: %+v", h)
	}
	h[1].Outcome = Failed
	delete(c.Readings(), "demo")
	if c.History("demo")[1].Outcome != Healthy || len(c.Readings()) != 1 {
		t.Fatal("mutating copies changed collector")
	}
}

func TestCollectorDeadline(t *testing.T) {
	check := func(ctx context.Context) Outcome {
		<-ctx.Done()
		return Healthy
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
	check := func(context.Context) Outcome {
		cancel()
		return Failed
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
	for _, registry := range []map[string]HealthCheck{nil, {"demo": nil}, {" ": func(context.Context) Outcome { return Healthy }}} {
		if _, err := NewCollector(registry, time.Second, 1, 1); err == nil {
			t.Fatal("invalid registry accepted")
		}
	}
}

func TestCollectorPublicStates(t *testing.T) {
	const id = "private-service"
	cfg := store.Config{
		HomeGroups:   []store.Group{{ID: "home", Name: "Home"}},
		StatusGroups: []store.Group{{ID: "show", Name: "Platform"}},
		Services: []store.Service{{
			ID: id, HomeGroup: "home", Name: "private-name", URL: "https://private.invalid",
			Published: true, StatusGroup: "show", PublicLabel: "Files",
		}},
	}
	result := Healthy
	check := func(context.Context) Outcome { return result }
	c, err := NewCollector(map[string]HealthCheck{id: check}, time.Second, 2, 10)
	if err != nil {
		t.Fatal(err)
	}
	assertState := func(now time.Time, want string) {
		t.Helper()
		raw, err := BuildFeed(cfg, c.Readings(), now, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		var feed publicFeed
		if json.Unmarshal(raw, &feed) != nil || len(feed.Services) != 1 ||
			feed.Services[0].State != want || strings.Contains(string(raw), "private") {
			t.Fatalf("want %s, got %s", want, raw)
		}
	}
	assertState(time.Now(), "unknown")
	for _, step := range []struct {
		outcome Outcome
		want    string
	}{
		{Healthy, "up"}, {Failed, "degraded"}, {Unknown, "unknown"},
		{Failed, "degraded"}, {Failed, "down"}, {Outcome(99), "unknown"}, {Healthy, "up"},
	} {
		result = step.outcome
		c.measure(t.Context(), c.series[id])
		assertState(time.Now(), step.want)
	}
	last := c.Readings()[id].Checked
	assertState(last.Add(-time.Second), "unknown")
	assertState(last.Add(time.Minute), "unknown")
}

func TestCollectorRestartAndCapacity(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	check := func(ctx context.Context) Outcome {
		started <- struct{}{}
		select {
		case <-release:
		case <-ctx.Done():
		}
		return Healthy
	}
	c, err := NewCollector(map[string]HealthCheck{"a": check, "b": check}, 2*time.Second, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	if c.RunLimited(ctx, time.Hour, 0) == nil {
		t.Fatal("accepted zero worker capacity")
	}
	for round := range 2 {
		run, stop := context.WithCancel(ctx)
		done := make(chan error, 1)
		go func() { done <- c.RunLimited(run, time.Hour, 1) }()
		select {
		case <-started:
		case <-ctx.Done():
			stop()
			t.Fatal(ctx.Err())
		}
		if c.Run(run, time.Hour) == nil {
			stop()
			t.Fatal("duplicate start")
		}
		for _, m := range c.Readings() {
			if m.State != "unknown" {
				stop()
				t.Fatal("previous run advertised as fresh")
			}
		}
		if round == 0 {
			select {
			case release <- struct{}{}:
			case <-ctx.Done():
				stop()
				t.Fatal(ctx.Err())
			}
			select {
			case <-started:
			case <-ctx.Done():
				stop()
				t.Fatal(ctx.Err())
			}
			if len(c.Readings()) != 1 {
				stop()
				t.Fatal("second check started before first result was committed")
			}
		}
		stop()
		if err := <-done; err != context.Canceled {
			t.Fatalf("shutdown: %v", err)
		}
	}
	for _, m := range c.Readings() {
		if m.State != "unknown" {
			t.Fatal("stopped collector advertised as healthy")
		}
	}
	if len(c.History("a"))+len(c.History("b")) != 1 {
		t.Fatal("shutdown changed history")
	}
}
