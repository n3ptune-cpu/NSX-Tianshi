package snapshot

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"tianshi/store"
)

// Outcome distinguishes a failed target from a check that could not run.
type Outcome uint8

const (
	Unknown Outcome = iota
	Healthy
	Failed
)

// HealthCheck is bound to an independently approved destination by the operator.
// It must respect cancellation. No directory URL or database access is supplied.
type HealthCheck func(context.Context) Outcome

type Sample struct {
	Checked time.Time
	Elapsed time.Duration
	Outcome Outcome
	state   string
}

type checkSeries struct {
	timeout  time.Duration
	control  func() (store.Timing, bool)
	policy   store.Timing
	check    HealthCheck
	samples  []Sample
	failures int
	state    string
}

type Collector struct {
	pages     *pageWorker
	mu        sync.RWMutex
	series    map[string]*checkSeries
	threshold int
	timeout   time.Duration
	limit     int
	running   bool
}

// NewCollector copies the registry. Recreate it when approvals change.
// History is private, in memory, and bounded per service.
func NewCollector(approved map[string]HealthCheck, timeout time.Duration, threshold, limit int) (*Collector, error) {
	if len(approved) == 0 || timeout <= 0 || threshold < 1 || limit < 1 {
		return nil, errors.New("invalid monitoring policy")
	}
	c := &Collector{series: make(map[string]*checkSeries), timeout: timeout, threshold: threshold, limit: limit}
	for id, check := range approved {
		if strings.TrimSpace(id) == "" || check == nil {
			return nil, errors.New("invalid approved check")
		}
		c.series[id] = &checkSeries{check: check}
	}
	return c, nil
}

// Run starts one sequential loop per approved service. Slow checks never overlap
// for the same service. Shutdown is not recorded as an outage.
func (c *Collector) Run(ctx context.Context, interval time.Duration) error {
	return c.RunLimited(ctx, interval, 8)
}

// RunLimited caps active checks across services. Waiting for capacity does
// not consume a check's timeout or inflate its measured duration.
func (c *Collector) RunLimited(ctx context.Context, interval time.Duration, parallelism int) error {
	if parallelism < 1 {
		return errors.New("invalid parallelism")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	if c.running || interval <= c.timeout {
		c.mu.Unlock()
		return errors.New("collector already running or interval too short")
	}
	c.running = true
	for _, s := range c.series {
		s.failures = 0
		s.state = "unknown"
	}
	slots := make(chan struct{}, min(parallelism, 256))
	c.mu.Unlock()
	var workers sync.WaitGroup
	for _, series := range c.series {
		workers.Go(func() {
			for ctx.Err() == nil {
				select {
				case <-ctx.Done():
					return
				case slots <- struct{}{}:
				}
				if ctx.Err() != nil {
					<-slots
					return
				}
				started := time.Now()
				cadence := c.measure(ctx, series)
				<-slots
				if cadence == 0 {
					cadence = interval
				}
				// Schedule from actual dispatch. A delayed slot never causes a catch-up burst.
				delay := time.Until(started.Add(cadence))
				if delay <= 0 {
					delay = cadence
				}
				timer := time.NewTimer(delay)
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-timer.C:
				}
			}
		})
	}
	if c.pages != nil {
		c.runPages(ctx, slots, &workers, c.pages.build)
	}
	workers.Wait()
	c.mu.Lock()
	c.running = false
	if c.pages != nil {
		for id := range c.series {
			if strings.HasPrefix(id, "pc-") {
				delete(c.series, id)
			}
		}
	}
	for _, s := range c.series {
		s.state = "unknown"
	}
	c.mu.Unlock()
	return ctx.Err()
}

func (c *Collector) measure(parent context.Context, s *checkSeries) time.Duration {
	var policy store.Timing
	allowed := true
	if s.control != nil {
		policy, allowed = s.control()
	}
	if !allowed {
		policy = store.Timing{}
	}
	cadence := time.Duration(policy.IntervalSeconds) * time.Second
	threshold := policy.FailureThreshold
	if threshold == 0 {
		threshold = c.threshold
	}
	timeout := s.timeout
	if timeout == 0 {
		timeout = c.timeout
	}
	if timeout > 25*time.Second && s.timeout > 0 && cadence != time.Minute {
		allowed = false
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	start := time.Now()
	result := Unknown
	if allowed && ctx.Err() == nil {
		result = s.check(ctx)
	}
	end := time.Now()
	deadline, _ := ctx.Deadline()
	c.mu.Lock()
	defer c.mu.Unlock()
	if parent.Err() != nil {
		return cadence
	}
	if policy != s.policy {
		s.failures = 0
		s.policy = policy
	}
	if result != Unknown && !end.Before(deadline) {
		result = Failed
	} else if result != Healthy && result != Failed {
		result = Unknown
	}
	if len(s.samples) == c.limit {
		s.samples = s.samples[1:]
	}
	switch result {
	case Unknown:
		s.failures = 0
		s.state = "unknown"
	case Healthy:
		s.failures = 0
		s.state = "up"
	case Failed:
		if s.failures < threshold {
			s.failures++
		}
		s.state = "degraded"
		if s.failures >= threshold {
			s.state = "down"
		}
	}
	s.samples = append(s.samples, Sample{end.UTC(), end.Sub(start), result, s.state})
	return cadence
}

// Readings can be passed directly to RunPublisher. Missing readings stay
// unknown. BuildFeed applies its existing freshness check to Checked.
func (c *Collector) Readings() map[string]Monitor {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]Monitor)
	for id, s := range c.series {
		if n := len(s.samples); n > 0 {
			out[id] = Monitor{Checked: s.samples[n-1].Checked, State: s.state}
		}
	}
	return out
}

// History returns a private copy, oldest first. Gaps are not successful checks.
func (c *Collector) History(id string) []Sample {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if s := c.series[id]; s != nil {
		return append([]Sample(nil), s.samples...)
	}
	return nil
}
