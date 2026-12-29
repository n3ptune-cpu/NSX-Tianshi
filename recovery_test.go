package snapshot

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tianshi/internal/testpg"
	"tianshi/store"
)

var pipelineBin = flag.String("pgbin", "", "PostgreSQL binaries for pipeline rehearsal")

func TestPipelineRecovery(t *testing.T) {
	if *pipelineBin == "" {
		t.Skip("requires disposable PostgreSQL binaries")
	}
	for _, size := range []int{167, 256} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			cluster := testpg.New(t, *pipelineBin)
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			defer cancel()
			db, err := store.Open(ctx, cluster.Dir, cluster.User, "postgres")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			must(db.Migrate(ctx))
			cfg := store.Config{HomeGroups: []store.Group{{ID: "home", Name: "Home"}}, StatusGroups: []store.Group{{ID: "apps", Name: "Apps"}}}
			checks := map[string]HealthCheck{}
			outcome := Healthy
			for i := range size {
				id := fmt.Sprintf("internal-%03d", i)
				checks[id] = func(context.Context) Outcome { return outcome }
				cfg.Services = append(cfg.Services, store.Service{ID: id, Name: id, URL: "https://private.invalid", HomeGroup: "home", ShowHome: true, HomeUptime: true, Published: true, StatusGroup: "apps", PublicLabel: fmt.Sprintf("App %03d", i), ShareHistory: true})
			}
			must(db.Save(ctx, cfg, 0, "fixture"))
			collector, err := NewCollector(checks, time.Second, 2, store.SamplesPerService)
			must(err)
			private, public := t.TempDir(), t.TempDir()
			handler, err := StatusFromFiles(os.DirFS("frontend/dist/status"), os.DirFS(public))
			must(err)
			check := func(state string) string {
				t.Helper()
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, httptest.NewRequest("GET", "/status.json", nil))
				raw := w.Body.String()
				if w.Code != 200 || strings.Contains(raw, "internal-") || strings.Contains(raw, "private.invalid") {
					t.Fatal("public projection", w.Code)
				}
				var feed publicFeed
				must(json.Unmarshal(w.Body.Bytes(), &feed))
				if len(feed.Services) != size {
					t.Fatal("service count", len(feed.Services))
				}
				for _, row := range feed.Services {
					if row.State != state || row.History == nil {
						t.Fatalf("%s: got %s, expected %s with history", row.Name, row.State, state)
					}
				}
				return raw
			}
			// Drive the real threshold and bounded buffer without sleeping between rounds.
			round := func(result Outcome) {
				t.Helper()
				outcome = result
				for _, series := range collector.series {
					collector.measure(ctx, series)
				}
				must(collector.Export(private))
			}
			ingest := func() { t.Helper(); must(Ingest(ctx, db, private, public)) }
			// Simulate a full handoff. The database is unavailable for the final
			// ten minutes. A short incident completes before control expires.
			cluster.Stop()
			end := time.Now().UTC()
			for _, series := range collector.series {
				for i := range store.SamplesPerService {
					state := "up"
					switch i {
					case 100:
						state = "degraded"
					case 101:
						state = "down"
					case 102:
						state = "up"
					default:
						if i > 102 {
							state = "unknown"
						}
					}
					series.samples = append(series.samples, Sample{Checked: end.Add(time.Duration(i-119) * 30 * time.Second), state: state})
				}
			}
			must(collector.Export(private))
			samples, err := readSamples(private)
			must(err)
			if len(samples) != size*store.SamplesPerService {
				t.Fatal("truncated handoff", len(samples))
			}
			if Ingest(ctx, db, private, public) == nil {
				t.Fatal("database outage ignored")
			}
			cluster.Start()
			replay := time.Now()
			ingest()
			t.Logf("%d services: ingested %d samples in %s", size, len(samples), time.Since(replay))
			check("unknown")
			ingest()
			replayed := map[string][]bool{}
			for range size * 2 {
				claimed, err := db.Deliver(ctx, func(_ context.Context, a store.Alert) error {
					if time.Since(a.Checked) < 8*time.Minute {
						t.Fatal("replaced historical timestamp")
					}
					replayed[a.Service] = append(replayed[a.Service], a.Down)
					return nil
				})
				must(err)
				if !claimed {
					t.Fatal("missing buffered incident")
				}
			}
			for id, series := range collector.series {
				seq := replayed[id]
				if len(seq) != 2 || !seq[0] || seq[1] {
					t.Fatal("buffered transition order", id, seq)
				}
				series.samples = nil
			}
			liveStart := time.Now()
			round(Healthy)
			ingest()
			check("up")
			round(Failed)
			ingest()
			check("degraded")
			round(Failed)
			ingest()
			previous := check("down")
			cluster.Stop()
			for range 10 {
				round(Healthy)
			}
			if Ingest(ctx, db, private, public) == nil {
				t.Fatal("published during database outage")
			}
			if check("down") != previous {
				t.Fatal("outage refreshed snapshot")
			}
			cluster.Start()
			started := time.Now()
			ingest()
			elapsed := time.Since(started)
			check("up")
			ingest()
			history, err := db.RecentChecks(ctx, cfg)
			must(err)
			for id := range checks {
				n := 0
				for _, x := range history[id] {
					if !x.Checked.Before(liveStart.Truncate(time.Microsecond)) {
						n++
					}
				}
				if n != 13 {
					t.Fatalf("%s: expected 3 original and 10 buffered readings, got %d", id, n)
				}
			}
			t.Logf("%d services: replayed %d samples in %s", size, 10*size, elapsed)
			states := map[string][]bool{}
			for range 2 * size {
				claimed, err := db.Deliver(ctx, func(_ context.Context, a store.Alert) error {
					states[a.Service] = append(states[a.Service], a.Down)
					return nil
				})
				must(err)
				if !claimed {
					t.Fatal("missing queued transition")
				}
			}
			for id := range checks {
				seq := states[id]
				if len(seq) != 2 || !seq[0] || seq[1] {
					t.Fatal("transition order", id, seq)
				}
			}
			if claimed, err := db.Deliver(ctx, nil); err != nil || claimed {
				t.Fatal("duplicate delivery", err)
			}
			must(os.Remove(filepath.Join(private, "measurements.json")))
			if Ingest(ctx, db, private, public) == nil {
				t.Fatal("missing worker handoff ignored")
			}
			check("unknown")
			round(Healthy)
			ingest()
			check("up")
		})
	}
}
