package snapshot

import (
	"context"
	"crypto/tls"
	"errors"
	"golang.org/x/net/dns/dnsmessage"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os/exec"
	"regexp"
	"slices"
	"strings"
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

// ProbePolicy is operator-only. It is never read from the directory or a page.
type ProbePolicy struct {
	DNSRecord    string
	HTTPStatuses []int
	RedirectPath string
	TimeoutMS    int
}

func Registry(targets []Target) (map[string]HealthCheck, error) {
	return registry(targets, nil)
}
func registry(targets []Target, policies map[string]ProbePolicy) (map[string]HealthCheck, error) {
	if len(targets) == 0 || len(targets) > 256 {
		return nil, errPolicy
	}
	out := make(map[string]HealthCheck)
	for _, target := range targets {
		if !monitorID.MatchString(target.ID) || out[target.ID] != nil {
			return nil, errPolicy
		}
		p := policies[target.ID]
		if p.TimeoutMS < 0 || p.TimeoutMS > 48000 || p.TimeoutMS != 0 && p.TimeoutMS < 1000 {
			return nil, errPolicy
		}
		timeout := 5 * time.Second
		if p.TimeoutMS != 0 {
			timeout = time.Duration(p.TimeoutMS) * time.Millisecond
		}
		httpOptions := p.HTTPStatuses != nil || p.RedirectPath != ""
		if strings.HasPrefix(target.URL, "icmp://") {
			if httpOptions || p.DNSRecord != "" || p.TimeoutMS != 0 {
				return nil, errPolicy
			}
			ip := target.Address.Addr()
			if !ip.IsGlobalUnicast() || ip.Is4In6() || ip.Zone() != "" || ip == netip.MustParseAddr("100.100.100.100") || target.Address.Port() != 0 || target.URL != "icmp://"+net.JoinHostPort(ip.String(), "0") {
				return nil, errPolicy
			}
			out[target.ID] = func(ctx context.Context) Outcome { return ping(ctx, ip) }
			continue
		}
		if u, err := url.Parse(target.URL); err == nil && (u.Scheme == "tcp" || u.Scheme == "tls" || u.Scheme == "dns") {
			if httpOptions || p.DNSRecord != "" && u.Scheme != "dns" {
				return nil, errPolicy
			}
			check, err := networkCheck(u, target.Address, p.DNSRecord, timeout)
			if err != nil {
				return nil, errPolicy
			}
			out[target.ID] = check
			continue
		}
		client, err := approvedClient(target.URL, target.Address, false)
		u, parseErr := url.Parse(target.URL)
		if err != nil || parseErr != nil || u.RawQuery != "" || u.ForceQuery || p.DNSRecord != "" {
			return nil, errPolicy
		}
		if p.HTTPStatuses != nil && (len(p.HTTPStatuses) == 0 || len(p.HTTPStatuses) > 32) {
			return nil, errPolicy
		}
		for _, code := range p.HTTPStatuses {
			if code < 200 || code > 599 {
				return nil, errPolicy
			}
		}
		p.HTTPStatuses = slices.Clone(p.HTTPStatuses)
		redirect := ""
		if p.RedirectPath != "" {
			if !approvedPath.MatchString(p.RedirectPath) || strings.Contains(p.RedirectPath, "//") || strings.Contains(p.RedirectPath, "..") {
				return nil, errPolicy
			}
			redirect = u.Scheme + "://" + u.Host + p.RedirectPath
			if redirect == target.URL {
				return nil, errPolicy
			}
		}
		client.Timeout = timeout
		out[target.ID] = func(ctx context.Context) Outcome {
			ctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			return probeHTTP(ctx, client, target.URL, redirect, p.HTTPStatuses)
		}
	}
	for id := range policies {
		if out[id] == nil {
			return nil, errPolicy
		}
	}
	return out, nil
}

var approvedPath = regexp.MustCompile("^/[a-zA-Z0-9._~/-]*$")

// The operator registry fixes every destination, including the DNS resolver.
func networkCheck(u *url.URL, addr netip.AddrPort, record string, timeout time.Duration) (HealthCheck, error) {
	host := u.Hostname()
	if !addr.IsValid() || host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Port() == "" {
		return nil, errPolicy
	}
	if _, err := approvedClient("https://"+u.Host, addr, true); err != nil {
		return nil, errPolicy
	}
	if u.Scheme == "tcp" && u.Host != addr.String() {
		return nil, errPolicy
	}
	if u.Scheme == "dns" && (addr.Port() != 53 || !strings.Contains(host, ".") || strings.HasSuffix(host, ".") || strings.Contains(host, "..") || !regexp.MustCompile("^[A-Za-z0-9_.-]+$").MatchString(host) || len(host) > 253) {
		return nil, errPolicy
	}
	if _, err := netip.ParseAddr(host); u.Scheme == "dns" && err == nil {
		return nil, errPolicy
	}
	if u.Scheme == "dns" && record != "" && record != "TXT" {
		if record != "A" {
			return nil, errPolicy
		}
		name, err := dnsmessage.NewName(host + ".")
		if err != nil {
			return nil, errPolicy
		}
		if _, err = (&dnsmessage.Message{Questions: []dnsmessage.Question{{Name: name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET}}}).Pack(); err != nil {
			return nil, errPolicy
		}
		return func(ctx context.Context) Outcome { return queryA(ctx, addr, name) }, nil
	}
	return func(ctx context.Context) Outcome {
		dial := &net.Dialer{Timeout: timeout}
		switch u.Scheme {
		case "tcp":
			conn, err := dial.DialContext(ctx, "tcp", addr.String())
			if err != nil {
				return Failed
			}
			conn.Close()
			return Healthy
		case "tls":
			d := tls.Dialer{NetDialer: dial, Config: &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}}
			conn, err := d.DialContext(ctx, "tcp", addr.String())
			if err != nil {
				return Failed
			}
			defer conn.Close()
			certs := conn.(*tls.Conn).ConnectionState().PeerCertificates
			if len(certs) > 0 && time.Until(certs[0].NotAfter) > 14*24*time.Hour {
				return Healthy
			}
			return Failed
		case "dns":
			resolver := net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
				if network != "udp" && network != "tcp" {
					return nil, errPolicy
				}
				return dial.DialContext(ctx, network, addr.String())
			}}
			answers, err := resolver.LookupTXT(ctx, host+".")
			if err == nil && len(answers) > 0 {
				return Healthy
			}
			return Failed
		}
		return Unknown
	}, nil
}

func probe(ctx context.Context, client *http.Client, raw string) Outcome {
	return probeHTTP(ctx, client, raw, "", nil)
}

func probeHTTP(ctx context.Context, client *http.Client, raw, redirect string, codes []int) Outcome {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return Unknown
	}
	res, err := client.Do(req)
	if err != nil {
		return Failed
	}
	res.Body.Close()
	if redirect != "" && slices.Contains([]int{301, 302, 303, 307, 308}, res.StatusCode) {
		loc, err := res.Location()
		if err != nil || len(res.Header.Values("Location")) != 1 || loc.String() != redirect {
			return Failed
		}
		return probeHTTP(ctx, client, redirect, "", codes)
	}
	if codes == nil && res.StatusCode >= 200 && res.StatusCode < 300 || slices.Contains(codes, res.StatusCode) {
		return Healthy
	}
	return Failed
}

// iputils uses 1 for no replies. Execution and permission failures are unknown.
func ping(ctx context.Context, ip netip.Addr) Outcome {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	cmd := pingCommand(ctx, ip)
	err := cmd.Run()
	if ctx.Err() != nil {
		return Unknown
	}
	if err == nil {
		return Healthy
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return Failed
	}
	return Unknown
}
func pingCommand(ctx context.Context, ip netip.Addr) *exec.Cmd {
	family := "-4"
	if ip.Is6() {
		family = "-6"
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/ping", family, "-n", "-c", "1", "-W", "2", ip.String())
	cmd.Env = []string{"LC_ALL=C"}
	return cmd
}
