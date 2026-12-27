package snapshot

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"time"
)

// Targets come only from the operator's private registry, never the editor.
// Pin the connection address while preserving the original HTTPS name.
type Target struct {
	ID, URL string
	Address netip.AddrPort
}

var monitorID = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")
var errPolicy = errors.New("invalid monitor policy")

func approvedClient(raw string, endpoint netip.AddrPort, secure bool) (*http.Client, error) {
	u, err := url.Parse(raw)
	ip := endpoint.Addr().Unmap()
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" ||
		(u.Scheme != "https" && (secure || u.Scheme != "http")) ||
		!ip.IsGlobalUnicast() || ip.Zone() != "" || endpoint.Port() == 0 ||
		ip == netip.MustParseAddr("100.100.100.100") {
		return nil, errPolicy
	}
	port := u.Port()
	if port == "" {
		port = "443"
		if u.Scheme == "http" {
			port = "80"
		}
	}
	_, expected, _ := net.SplitHostPort(endpoint.String())
	if expected != port {
		return nil, errPolicy
	}
	if literal, e := netip.ParseAddr(u.Hostname()); e == nil && literal.Unmap() != ip {
		return nil, errPolicy
	}
	tr := &http.Transport{
		DisableKeepAlives: true, DisableCompression: true, MaxResponseHeaderBytes: 16384,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if network != "tcp" || addr != net.JoinHostPort(u.Hostname(), port) {
				return nil, errPolicy
			}
			return (&net.Dialer{}).DialContext(ctx, "tcp", endpoint.String())
		},
	}
	return &http.Client{Transport: tr, Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, nil
}

func Registry(targets []Target) (map[string]HealthCheck, error) {
	if len(targets) == 0 || len(targets) > 256 {
		return nil, errPolicy
	}
	out := make(map[string]HealthCheck)
	for _, target := range targets {
		client, err := approvedClient(target.URL, target.Address, false)
		u, parseErr := url.Parse(target.URL)
		if err != nil || parseErr != nil || u.RawQuery != "" || !monitorID.MatchString(target.ID) || out[target.ID] != nil {
			return nil, errPolicy
		}
		out[target.ID] = func(ctx context.Context) Outcome {
			return probe(ctx, client, target.URL)
		}
	}
	return out, nil
}

func probe(ctx context.Context, client *http.Client, raw string) Outcome {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return Unknown
	}
	res, err := client.Do(req)
	if err != nil {
		return Failed
	}
	res.Body.Close()
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return Healthy
	}
	return Failed
}
