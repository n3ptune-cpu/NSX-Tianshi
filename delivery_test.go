package snapshot

import (
	"context"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"tianshi/store"
	"time"
)

func TestPingRegistry(t *testing.T) {
	for _, addr := range []string{"192.0.2.1:0", "[2001:db8::1]:0"} {
		ip := netip.MustParseAddrPort(addr)
		r, err := Registry([]Target{{"web", "icmp://" + addr, ip}})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if r["web"](ctx) != Unknown {
			t.Fatal("cancelled ping")
		}
		cmd := pingCommand(ctx, ip.Addr())
		if cmd.Path != "/usr/bin/ping" || cmd.Args[len(cmd.Args)-1] != ip.Addr().String() {
			t.Fatal(cmd.Args)
		}
	}
	for _, raw := range []string{"icmp://192.0.2.2:0", "icmp://192.0.2.1:0/", "icmp://example.invalid:0", "icmp://192.0.2.1:0?x"} {
		if _, err := Registry([]Target{{"web", raw, netip.MustParseAddrPort("192.0.2.1:0")}}); err == nil {
			t.Fatal(raw)
		}
	}
	for _, addr := range []string{"127.0.0.1:0", "169.254.169.254:0", "100.100.100.100:0", "192.0.2.1:22"} {
		if _, err := Registry([]Target{{"web", "icmp://" + addr, netip.MustParseAddrPort(addr)}}); err == nil {
			t.Fatal(addr)
		}
	}
}
func TestDiscordBackoff(t *testing.T) {
	for _, x := range []struct {
		body, header string
		seconds      int
		global       bool
	}{
		{`{"retry_after":2.5,"global":true}`, "1", 3, true},
		{"invalid", "65", 65, false}, {"{}", "", 30, false},
	} {
		res := &http.Response{Header: http.Header{}, Body: io.NopCloser(strings.NewReader(x.body))}
		res.Header.Set("Retry-After", x.header)
		got := discordBackoff(res).(*store.RateLimit)
		if got.Delay != time.Duration(x.seconds)*time.Second || got.Global != x.global {
			t.Fatal(got.Delay, got.Global)
		}
	}
}
