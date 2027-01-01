package snapshot

import (
	"context"
	"encoding/json"
	"maps"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"tianshi/store"
)

type pageWorker struct {
	dir      string
	rules    []store.PageRule
	capacity int
}

// EnablePages must be called before RunLimited. Retain the static registry's
// reserved slots and check the same policy independently of the web process.
func (c *Collector) EnablePages(dir string, rules []store.PageRule, parallelism int) error {
	if len(rules) == 0 {
		return nil
	}
	capacity := parallelism*5 - len(c.series)
	for id, s := range c.series {
		if strings.HasPrefix(id, "pc-") {
			return errPolicy
		}
		if s.timeout > 5*time.Second {
			capacity -= 4
		}
	}
	budgets, err := store.PageBudgets(rules)
	if err != nil {
		return err
	}
	total := 0
	for _, limit := range budgets {
		total += limit
	}
	if total > min(capacity, 256-len(c.series)) {
		return errPolicy
	}
	c.pages = &pageWorker{dir, slices.Clone(rules), total}
	return nil
}

func (w *pageWorker) read() (ctrl Control, ok bool) {
	raw, err := os.ReadFile(filepath.Join(w.dir, "control.json"))
	if err != nil || json.Unmarshal(raw, &ctrl) != nil || time.Until(ctrl.Expires) <= 5*time.Second {
		return ctrl, false
	}
	w.restrict(&ctrl)
	return ctrl, true
}

// Count paused checks too. A malformed page cannot consume another zone's
// slots. Exclude an overcommitted zone without stopping unrelated checks.
func (w *pageWorker) restrict(ctrl *Control) {
	budgets, err := store.PageBudgets(w.rules)
	if err != nil {
		ctrl.PageChecks = nil
		ctrl.PageActive = nil
		return
	}
	remaining := make(map[string]int)
	full := maps.Clone(budgets)
	for id, scope := range ctrl.PageScopes {
		limit := full[scope.Zone]
		if len(scope.Network) > 0 {
			limits, e := store.PageBudgets(scope.Network)
			if e != nil || len(limits) != 1 || limits[scope.Zone] == 0 {
				continue
			}
			limit = limits[scope.Zone]
		}
		remaining[id] = limit
		budgets[scope.Zone] -= limit
	}
	for _, p := range ctrl.PageChecks {
		remaining[p.Site]--
	}
	for id, p := range ctrl.PageChecks {
		scope := ctrl.PageScopes[p.Site]
		if remaining[p.Site] < 0 || scope.Zone != p.Zone || budgets[p.Zone] < 0 || !p.Allowed(w.rules) || len(scope.Network) > 0 && !p.Allowed(scope.Network) {
			delete(ctrl.PageChecks, id)
		}
	}
	ctrl.PageActive = slices.DeleteFunc(ctrl.PageActive, func(id string) bool { _, ok := ctrl.PageChecks[id]; return !ok })
}

func (w *pageWorker) build(id string, p store.PageCheck) (HealthCheck, error) {
	if !strings.HasPrefix(id, "pc-") || !p.Allowed(w.rules) {
		return nil, errPolicy
	}
	addr := netip.AddrPortFrom(netip.MustParseAddr(p.IP), p.Port)
	raw := "tcp://" + addr.String()
	policy := ProbePolicy{TimeoutMS: p.Seconds * 1000}
	switch p.Kind {
	case "ping":
		raw = "icmp://" + addr.String()
		policy.TimeoutMS = 0
	case "http", "https", "dns":
		raw = p.Kind + "://" + net.JoinHostPort(p.Host, strconv.Itoa(int(p.Port))) + p.Path
		if p.Kind == "dns" {
			policy.DNSRecord = "A"
		}
	}
	h, err := registry([]Target{{ID: id, URL: raw, Address: addr}}, map[string]ProbePolicy{id: policy})
	return h[id], err
}

// Keep one loop per page check. An edit that moves a destination gets a
// new ID so buffered results cannot be attributed to the replacement.
func (c *Collector) runPages(ctx context.Context, slots chan struct{}, workers *sync.WaitGroup, build func(string, store.PageCheck) (HealthCheck, error)) {
	w := c.pages
	live := map[string]context.CancelFunc{}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if ctrl, ok := w.read(); ok {
			for id, stop := range live {
				if _, exists := ctrl.PageChecks[id]; !exists {
					stop()
					delete(live, id)
					c.mu.Lock()
					delete(c.series, id)
					c.mu.Unlock()
				}
			}
			for _, id := range ctrl.PageActive {
				if live[id] != nil || len(live) >= w.capacity {
					continue
				}
				if _, err := build(id, ctrl.PageChecks[id]); err != nil {
					continue
				}
				task, stop := context.WithCancel(ctx)
				live[id] = stop
				series := &checkSeries{}
				series.control = func() (store.Timing, bool) {
					current, ok := w.read()
					if !ok || !slices.Contains(current.PageActive, id) || !current.Timing[id].Valid() {
						return store.Timing{}, false
					}
					h, err := build(id, current.PageChecks[id])
					if err != nil {
						return store.Timing{}, false
					}
					series.check = h
					return current.Timing[id], true
				}
				c.mu.Lock()
				c.series[id] = series
				c.mu.Unlock()
				workers.Go(func() {
					for task.Err() == nil {
						select {
						case <-task.Done():
							return
						case slots <- struct{}{}:
						}
						start := time.Now()
						cadence := c.measure(task, series)
						<-slots
						if cadence == 0 {
							cadence = 30 * time.Second
						}
						select {
						case <-task.Done():
							return
						case <-time.After(max(time.Second, time.Until(start.Add(cadence)))):
						}
					}
				})
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
