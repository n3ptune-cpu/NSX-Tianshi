package snapshot

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

// Compress the 5 second timeout and 30 second interval by a factor of ten.
// All checks consume their entire timeout, including the final batch.
func TestRegistryCapacity(t *testing.T) {
	for _, total := range []int{167, 256} {
		t.Run(fmt.Sprint(total), func(t *testing.T) {
			parallel := (total + 4) / 5
			var running, peak atomic.Int32
			checks := map[string]HealthCheck{}
			for i := range total {
				checks[fmt.Sprint(i)] = func(ctx context.Context) Outcome {
					n := running.Add(1)
					defer running.Add(-1)
					for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
					}
					<-ctx.Done()
					return Failed
				}
			}
			collector, err := NewCollector(checks, 500*time.Millisecond, 2, 8)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- collector.RunLimited(ctx, 3*time.Second, parallel) }()
			for len(collector.Readings()) < total && ctx.Err() == nil {
				time.Sleep(10 * time.Millisecond)
			}
			cancel()
			<-done
			if peak.Load() > int32(parallel) || running.Load() != 0 || len(collector.Readings()) != total {
				t.Fatal("capacity", peak.Load(), len(collector.Readings()))
			}
			for id := range checks {
				history := collector.History(id)
				if len(history) != 1 || history[0].Outcome != Failed || history[0].state != "degraded" {
					t.Fatal(id, history)
				}
			}
			dir := t.TempDir()
			if err := collector.Export(dir); err != nil {
				t.Fatal(err)
			}
			if samples, err := readSamples(dir); err != nil || len(samples) != total {
				t.Fatal("handoff", len(samples), err)
			}
		})
	}
}
