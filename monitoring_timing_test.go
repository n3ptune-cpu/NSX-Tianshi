package snapshot

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"testing/synctest"
	"tianshi/store"
	"time"
)

func TestCollectorTimingControl(t *testing.T) {
	dir := t.TempDir()
	calls := 0
	c, err := NewControlledCollector(dir, map[string]HealthCheck{"app": func(context.Context) Outcome { calls++; return Failed }}, time.Second, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	step := func(seconds, threshold int, active bool, expected string, delay time.Duration) {
		t.Helper()
		ctl := Control{Expires: time.Now().Add(time.Minute), Active: map[string]bool{"app": active}, Timing: map[string]store.Timing{"app": {IntervalSeconds: seconds, FailureThreshold: threshold}}}
		raw, _ := json.Marshal(ctl)
		if err := atomicFile(filepath.Join(dir, "control.json"), raw); err != nil {
			t.Fatal(err)
		}
		if d := c.measure(t.Context(), c.series["app"]); d != delay || c.Readings()["app"].State != expected {
			t.Fatal(d, c.Readings())
		}
	}
	step(0, 0, true, "degraded", 0)
	step(0, 0, true, "down", 0)
	step(60, 3, true, "degraded", time.Minute)
	step(60, 3, true, "degraded", time.Minute)
	step(60, 3, true, "down", time.Minute)
	step(30, 1, false, "unknown", 0)
	step(10, 1, true, "unknown", 0)
	step(30, 1, true, "down", 30*time.Second)
	if calls != 6 {
		t.Fatal(calls)
	}
}

func TestCollectorMixedIntervals(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		fast, slow := 0, 0
		c, err := NewCollector(map[string]HealthCheck{
			"fast": func(context.Context) Outcome { fast++; return Healthy },
			"slow": func(context.Context) Outcome { slow++; return Healthy },
		}, 5*time.Second, 2, 10)
		if err != nil {
			t.Fatal(err)
		}
		c.series["slow"].control = func() (store.Timing, bool) { return store.Timing{IntervalSeconds: 60}, true }
		done := make(chan error, 1)
		go func() { done <- c.RunLimited(ctx, 30*time.Second, 2) }()
		synctest.Wait()
		time.Sleep(91 * time.Second)
		synctest.Wait()
		stop()
		if err := <-done; err != context.Canceled {
			t.Fatal(err)
		}
		if fast != 4 || slow != 2 || c.History("slow")[1].Checked.Sub(start) != time.Minute {
			t.Fatal(fast, slow)
		}
	})
}

func TestPolicyThroughPublisher(t *testing.T) {
	dir := t.TempDir()
	cfg := store.Config{Services: []store.Service{{ID: "demo", Timing: store.Timing{IntervalSeconds: 60, FailureThreshold: 3}}}}
	if err := PublishControl(t.Context(), sampleSettings{cfg}, dir); err != nil {
		t.Fatal(err)
	}
	if timing, ok := readControl(dir, "demo"); !ok || timing != cfg.Services[0].Timing {
		t.Fatal("missing policy")
	}
	if _, ok := readControl(dir, "other"); ok {
		t.Fatal("unknown target")
	}
	cfg.Services[0].Paused = true
	if err := PublishControl(t.Context(), sampleSettings{cfg}, dir); err != nil {
		t.Fatal(err)
	}
	if _, ok := readControl(dir, "demo"); ok {
		t.Fatal("paused target")
	}
}
