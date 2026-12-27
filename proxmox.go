package snapshot

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"time"
)

// ClusterUsage is private homepage data. Do not include it in Publish.
type ClusterUsage struct {
	CPU      int `json:"cpu"`
	RAM      int `json:"ram"`
	RootDisk int `json:"disk"`
	Nodes    int `json:"nodes"`
}

var unavailable = errors.New("cluster readings unavailable or incomplete")

// ReadCluster accepts only operator-provisioned settings, never request inputs.
// origin is the approved HTTPS endpoint. credential is tokenID=secret.
// Use a dedicated read-only token and enforce egress outside this process.
func ReadCluster(ctx context.Context, origin, credential string, roots *x509.CertPool, expected int) (ClusterUsage, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || credential == "" || expected < 1 {
		return ClusterUsage{}, unavailable
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}
	defer transport.CloseIdleConnections()
	client := http.Client{Timeout: 8 * time.Second, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	u.Path = "/api2/json/cluster/resources"
	u.RawQuery = "type=node"
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		return ClusterUsage{}, unavailable
	}
	req.Header.Set("Authorization", "PVEAPIToken="+credential)
	resp, err := client.Do(req)
	if err != nil {
		return ClusterUsage{}, unavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return ClusterUsage{}, unavailable
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1048577))
	if err != nil || len(raw) > 1048576 {
		return ClusterUsage{}, unavailable
	}
	return aggregateNodes(raw, expected)
}

func aggregateNodes(raw []byte, expected int) (ClusterUsage, error) {
	var response struct {
		Data []struct {
			Node, Status, Type      string
			CPU, Mem, Disk          *float64
			MaxCPU, MaxMem, MaxDisk float64
		}
	}
	if json.Unmarshal(raw, &response) != nil || expected < 1 || len(response.Data) != expected {
		return ClusterUsage{}, unavailable
	}
	seen := map[string]bool{}
	var used, total [3]float64
	for _, n := range response.Data {
		if n.Node == "" || seen[n.Node] || n.Type != "node" || n.Status != "online" || n.CPU == nil || n.Mem == nil || n.Disk == nil {
			return ClusterUsage{}, unavailable
		}
		seen[n.Node] = true
		for i, v := range []float64{*n.CPU * n.MaxCPU, *n.Mem, *n.Disk} {
			cap := []float64{n.MaxCPU, n.MaxMem, n.MaxDisk}[i]
			if cap <= 0 || v < 0 || v > cap {
				return ClusterUsage{}, unavailable
			}
			used[i] += v
			total[i] += cap
			if math.IsInf(total[i], 0) {
				return ClusterUsage{}, unavailable
			}
		}
	}
	pct := func(i int) int { return int(math.Round(used[i] / total[i] * 100)) }
	return ClusterUsage{pct(0), pct(1), pct(2), expected}, nil
}
