package snapshot

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tianshi/internal/testpg"
	"tianshi/store"
)

// Opt-in wall-clock rehearsal. Never uses operator settings or external targets.
func TestStagingTiming(t *testing.T) {
	if *pipelineBin == "" {
		t.Skip("requires disposable PostgreSQL binaries")
	}
	cluster := testpg.New(t, *pipelineBin)
	ctx, cancel := context.WithTimeout(t.Context(), 115*time.Second)
	defer cancel()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.Open(ctx, cluster.Dir, cluster.User, "postgres")
	must(err)
	defer db.Close()
	must(db.Migrate(ctx))
	cfg := store.Config{HomeGroups: []store.Group{{ID: "home", Name: "Home"}}, StatusGroups: []store.Group{{ID: "status", Name: "Status"}}}
	checks := map[string]HealthCheck{}
	for i := range 256 {
		id := fmt.Sprintf("internal-%03d", i)
		cfg.Services = append(cfg.Services, store.Service{ID: id, Name: id, URL: "https://private.invalid", HomeGroup: "home", StatusGroup: "status", Published: true, PublicLabel: fmt.Sprintf("Example %03d", i), ShareHistory: true, Timing: store.Timing{IntervalSeconds: 30 + 30*(i%2), FailureThreshold: 1 + i%5}})
		checks[id] = func(ctx context.Context) Outcome {
			select {
			case <-ctx.Done():
				return Unknown
			case <-time.After(4 * time.Second):
				return Healthy
			}
		}
	}
	must(db.Save(ctx, cfg, 0, "fixture"))
	control, private, public := t.TempDir(), t.TempDir(), t.TempDir()
	must(PublishControl(ctx, db, control))
	c, err := NewControlledCollector(control, checks, 5*time.Second, 2, store.SamplesPerService)
	must(err)
	// Seed a full handoff, but leave a gap so only new checks can satisfy freshness.
	start := time.Now().UTC()
	for _, s := range c.series {
		for i := range store.SamplesPerService {
			s.samples = append(s.samples, Sample{Checked: start.Add(time.Duration(i-124) * 30 * time.Second), state: "up"})
		}
	}
	must(c.Export(private))
	done := make(chan error, 1)
	go func() { done <- c.RunLimited(ctx, 30*time.Second, 52) }()
	defer func() {
		cancel()
		if err := <-done; err != context.Canceled {
			t.Errorf("collector: %v", err)
		}
	}()
	for tick := 0; tick <= 18; tick++ {
		due := start.Add(time.Duration(tick) * 5 * time.Second)
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(time.Until(due)):
		}
		must(c.Export(private))
		if tick%6 != 0 {
			continue
		}
		must(PublishControl(ctx, db, control))
		must(Ingest(ctx, db, private, public))
		raw, err := os.ReadFile(filepath.Join(public, "status.json"))
		must(err)
		var feed publicFeed
		must(json.Unmarshal(raw, &feed))
		if len(feed.Services) != 256 || strings.Contains(string(raw), "internal-") || strings.Contains(string(raw), "FailureThreshold") {
			t.Fatal("unexpected projection")
		}
		for _, row := range feed.Services {
			if tick > 0 && row.State != "up" {
				t.Fatalf("tick %d: %s is %s", tick, row.Name, row.State)
			}
		}
		lag := time.Since(due)
		if feed.Generated.Before(due) || lag >= 30*time.Second {
			t.Fatal("missed publication deadline", lag)
		}
		t.Logf("scheduled %s, published after %s, %d rows", due.Sub(start), lag, len(feed.Services))
	}
	for _, svc := range cfg.Services {
		var times []time.Time
		for _, s := range c.History(svc.ID) {
			if s.Checked.After(start) {
				times = append(times, s.Checked)
			}
		}
		cadence := time.Duration(svc.Timing.IntervalSeconds) * time.Second
		want := 3
		if cadence == time.Minute {
			want = 2
		}
		if len(times) != want {
			t.Fatalf("%s: got %d checks, want %d", svc.ID, len(times), want)
		}
		for i := 1; i < len(times); i++ {
			gap := times[i].Sub(times[i-1])
			if gap < cadence-time.Second || gap > cadence+5*time.Second {
				t.Fatalf("%s: interval %s, expected %s", svc.ID, gap, cadence)
			}
		}
	}
}
