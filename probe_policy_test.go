package snapshot

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
	"tianshi/store"
)

func TestOperatorPolicies(t *testing.T) {
	targets := []Target{{"web", "https://web.invalid/health", netip.MustParseAddrPort("192.0.2.1:443")}, {"dns", "dns://check.invalid:53", netip.MustParseAddrPort("192.0.2.2:53")}}
	for _, bad := range []map[string]ProbePolicy{
		{"other": {}}, {"web": {DNSRecord: "A"}}, {"dns": {DNSRecord: "MX"}}, {"dns": {HTTPStatuses: []int{200}}},
		{"web": {RedirectPath: "//other.invalid/path"}}, {"web": {RedirectPath: "/x?token=abc"}}, {"web": {RedirectPath: "/../admin"}},
		{"web": {HTTPStatuses: []int{}}}, {"web": {HTTPStatuses: []int{700}}}, {"web": {TimeoutMS: 48001}},
	} {
		if _, err := registry(targets, bad); err == nil {
			t.Fatal("accepted", bad)
		}
	}
	policies := map[string]ProbePolicy{"dns": {DNSRecord: "A"}, "web": {TimeoutMS: 48000, RedirectPath: "/ok", HTTPStatuses: []int{204}}}
	dir := t.TempDir()
	if _, err := NewMonitor(dir, targets, policies, 1, 1); err == nil {
		t.Fatal("insufficient slots")
	}
	c, err := NewMonitor(dir, targets, policies, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	s := c.series["web"]
	calls := 0
	s.check = func(ctx context.Context) Outcome {
		calls++
		deadline, _ := ctx.Deadline()
		if d := time.Until(deadline); d < 47*time.Second || d > 48*time.Second {
			t.Fatal(d)
		}
		return Healthy
	}
	for _, step := range []struct{ interval, lease, want int }{{30, 90, 0}, {60, 40, 0}, {60, 90, 1}} {
		raw, _ := json.Marshal(Control{Active: map[string]bool{"web": true}, Expires: time.Now().Add(time.Duration(step.lease) * time.Second), Timing: map[string]store.Timing{"web": {IntervalSeconds: step.interval}}})
		if err := atomicFile(filepath.Join(dir, "control.json"), raw); err != nil {
			t.Fatal(err)
		}
		c.measure(t.Context(), s)
		if calls != step.want {
			t.Fatal(step, calls)
		}
	}
}

func TestApprovedHTTPPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/start":
			http.Redirect(w, r, "/ok", 302)
		case "/ok":
			w.WriteHeader(204)
		case "/chain":
			http.Redirect(w, r, "/start", 301)
		case "/external":
			http.Redirect(w, r, "https://other.invalid/ok", 302)
		default:
			t.Error("unexpected request")
		}
	}))
	defer srv.Close()
	client, err := approvedClient("https://web.invalid", netip.MustParseAddrPort("192.0.2.1:443"), true)
	if err != nil {
		t.Fatal(err)
	}
	client.Transport = srv.Client().Transport
	for _, tc := range []struct {
		path, next string
		codes      []int
		want       Outcome
	}{
		{"/start", "/ok", []int{204}, Healthy}, {"/start", "/ok", []int{200}, Failed}, {"/external", "/ok", nil, Failed}, {"/chain", "/start", nil, Failed}, {"/start", "", []int{302}, Healthy},
	} {
		next := tc.next
		if next != "" {
			next = srv.URL + next
		}
		if got := probeHTTP(t.Context(), client, srv.URL+tc.path, next, tc.codes); got != tc.want {
			t.Fatal(tc, got)
		}
	}
}

func TestPinnedAResponse(t *testing.T) {
	name := dnsmessage.MustNewName("example.invalid.")
	other := dnsmessage.MustNewName("alias.invalid.")
	for _, mode := range []string{"direct", "alias", "unrelated", "wrong-id", "empty", "nxdomain"} {
		t.Run(mode, func(t *testing.T) {
			socket, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer socket.Close()
			done := make(chan error, 1)
			go func() {
				buf := make([]byte, 1024)
				n, peer, err := socket.ReadFromUDP(buf)
				if err != nil {
					done <- err
					return
				}
				var m dnsmessage.Message
				if err = m.Unpack(buf[:n]); err != nil || len(m.Questions) != 1 || m.Questions[0].Type != dnsmessage.TypeA || m.Questions[0].Name != name {
					done <- errPolicy
					return
				}
				m.Response = true
				owner := name
				if mode == "alias" || mode == "unrelated" {
					owner = other
				}
				if mode == "alias" {
					m.Answers = append(m.Answers, dnsmessage.Resource{Header: dnsmessage.ResourceHeader{Name: name, Class: dnsmessage.ClassINET}, Body: &dnsmessage.CNAMEResource{CNAME: other}})
				}
				if mode == "wrong-id" {
					m.ID++
				}
				if mode == "nxdomain" {
					m.RCode = dnsmessage.RCodeNameError
				}
				if mode != "empty" {
					m.Answers = append(m.Answers, dnsmessage.Resource{Header: dnsmessage.ResourceHeader{Name: owner, Class: dnsmessage.ClassINET}, Body: &dnsmessage.AResource{A: [4]byte{192, 0, 2, 1}}})
				}
				wire, err := m.Pack()
				if err == nil {
					_, err = socket.WriteToUDP(wire, peer)
				}
				done <- err
			}()
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			got := queryA(ctx, socket.LocalAddr().(*net.UDPAddr).AddrPort(), name)
			socket.Close()
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if (got == Healthy) != (mode == "direct" || mode == "alias") {
				t.Fatal(mode, got)
			}
		})
	}
}
