package snapshot

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"tianshi/store"
)

var isolatedPages = flag.Bool("isolated-pages", false, "require a private loopback-only network namespace")

// Use the real TCP probe, scheduler, control file and slot limiter. Never
// attempt the test outside the synthetic loopback-only namespace.
func TestIsolatedPageDispatch(t *testing.T) {
	if !*isolatedPages {
		t.Skip("run deploy/test-page-dispatch.sh")
	}
	interfaces, err := net.Interfaces()
	if err != nil || len(interfaces) != 1 || interfaces[0].Flags&net.FlagLoopback == 0 {
		t.Fatal("requires isolated loopback")
	}
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 85*time.Second)
	defer cancel()
	const count = 16
	var accepted [2]atomic.Int32
	var cfg store.Config
	var rules []store.PageRule
	for i, ip := range []string{"192.0.2.7", "192.0.2.8"} {
		listener, err := net.Listen("tcp4", ip+":0")
		if err != nil {
			t.Fatal(err)
		}
		defer listener.Close()
		port := listener.Addr().(*net.TCPAddr).AddrPort().Port()
		go func() {
			for {
				conn, e := listener.Accept()
				if e != nil {
					return
				}
				accepted[i].Add(1)
				conn.Close()
			}
		}()
		id := fmt.Sprintf("page-%d", i)
		rule := store.PageRule{Zone: "test", Kind: "tcp", Port: port, Network: netip.MustParsePrefix(ip + "/32"), Limit: 2 * count}
		rules = append(rules, rule)
		rule.Limit = count
		cfg.Sites = append(cfg.Sites, store.Site{ID: id, Slug: id, Theme: store.Theme{Title: id}, Zone: rule.Zone, Network: []store.PageRule{rule}})
		for j := range count {
			name := fmt.Sprintf("pc-%d-%d", i, j)
			target := store.PageCheck{Site: id, Zone: rule.Zone, Kind: "tcp", IP: ip, Port: port, Seconds: 2}
			cfg.Services = append(cfg.Services, store.Service{ID: name, Name: name, PageCheck: &target})
		}
	}
	publish := func() {
		if err := cfg.Validate(); err != nil {
			t.Fatal(err)
		}
		if err := PublishControl(ctx, sampleSettings{cfg}, dir); err != nil {
			t.Fatal(err)
		}
	}
	publish()
	c, err := NewCollector(map[string]HealthCheck{"base": func(context.Context) Outcome { return Healthy }}, 5*time.Second, 1, 16)
	if err != nil {
		t.Fatal(err)
	}
	if err = c.EnablePages(dir, rules, 8); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- c.RunLimited(ctx, 30*time.Second, 8) }()
	waitRound := func(round int32) {
		for ctx.Err() == nil {
			if accepted[1].Load() >= count*round {
				ok := true
				for _, v := range cfg.Services {
					history := c.History(v.ID)
					if len(history) < int(round) || history[len(history)-1].Outcome != Healthy {
						ok = false
						break
					}
				}
				if ok {
					return
				}
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("round %d timed out, accepted %d and %d", round, accepted[0].Load(), accepted[1].Load())
	}
	waitRound(1)
	cfg.Sites = cfg.Sites[1:]
	cfg.Services = cfg.Services[count:]
	publish()
	waitRound(2)
	waitRound(3)
	if accepted[0].Load() != count || accepted[1].Load() != 3*count || len(c.History("pc-0-0")) != 0 {
		t.Fatal("unexpected dispatch after revocation")
	}
	cancel()
	if err := <-done; err != context.Canceled {
		t.Fatal(err)
	}
	t.Logf("Real TCP accepts after revoking the first page: %d / %d", accepted[0].Load(), accepted[1].Load())
}
