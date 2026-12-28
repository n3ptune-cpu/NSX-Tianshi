package snapshot

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"tianshi/store"
	"time"
)

type Integration struct {
	Node                                                    string
	ServiceID, Provider, Origin, Endpoint, Username, Secret string
	Environment                                             int
}
type cardReading struct {
	at     time.Time
	values []string
}

var nodeName = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9.-]{0,62}$")
var cardPaths = map[string]string{
	"proxmox": "/api2/json/nodes/%s/status",
	"adguard": "/control/stats", "pihole": "/api/stats/summary",
	"truenas": "/api/v2.0/pool", "jellyfin": "/Sessions", "plex": "/status/sessions",
	"portainer": "/api/endpoints/%d/docker/containers/json?all=1",
	"sonarr":    "/api/v3/series", "radarr": "/api/v3/movie",
	"qbittorrent": "/api/v2/torrents/info", "homeassistant": "/api/states",
}

func validIntegrations(list []Integration) bool {
	if len(list) > 16 {
		return false
	}
	seen := map[string]bool{}
	for _, src := range list {
		u, err := url.Parse(src.Origin)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || src.Origin != "https://"+u.Host {
			return false
		}
		addr, err := netip.ParseAddrPort(src.Endpoint)
		if err != nil || addr.Port() == 0 || addr.Addr().Zone() != "" || addr.Addr().IsUnspecified() || addr.Addr().IsMulticast() {
			return false
		}
		port := u.Port()
		if port == "" {
			port = "443"
		}
		if port != fmt.Sprint(addr.Port()) || cardPaths[src.Provider] == "" || src.ServiceID == "" || seen[src.ServiceID] || src.Secret == "" {
			return false
		}
		if src.Provider == "portainer" && src.Environment < 1 {
			return false
		}
		if src.Provider == "proxmox" && !nodeName.MatchString(src.Node) {
			return false
		}
		if (src.Provider == "adguard" || src.Provider == "qbittorrent") && src.Username == "" {
			return false
		}
		seen[src.ServiceID] = true
	}
	return true
}

func (c *widgetCache) pollCards(ctx context.Context, cfg store.Config, list []Integration) {
	enabled := map[string]bool{}
	for _, g := range cfg.HomeGroups {
		enabled[g.ID] = !g.Hidden
	}
	selected := map[string]bool{}
	for _, s := range cfg.Services {
		selected[s.ID] = s.ShowHome && s.HomeStats && enabled[s.HomeGroup]
	}
	var wg sync.WaitGroup
	for _, src := range list {
		if !selected[src.ServiceID] {
			continue
		}
		wg.Go(func() {
			values := src.read(ctx)
			c.mu.Lock()
			c.stats[src.ServiceID] = cardReading{time.Now(), values}
			c.mu.Unlock()
		})
	}
	wg.Wait()
}

func (src Integration) read(ctx context.Context) []string {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", src.Endpoint)
	}}
	defer transport.CloseIdleConnections()
	client := http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return src.fetch(ctx, &client)
}

func (src Integration) fetch(ctx context.Context, client *http.Client) []string {
	path := cardPaths[src.Provider]
	if src.Provider == "proxmox" {
		path = fmt.Sprintf(path, src.Node)
	}
	if src.Provider == "portainer" {
		path = fmt.Sprintf(path, src.Environment)
	}
	req, err := http.NewRequestWithContext(ctx, "GET", src.Origin+path, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Accept", "application/json")
	switch src.Provider {
	case "proxmox":
		req.Header.Set("Authorization", "PVEAPIToken="+src.Secret)
	case "adguard":
		req.SetBasicAuth(src.Username, src.Secret)
	case "jellyfin":
		req.Header.Set("X-Emby-Token", src.Secret)
	case "plex":
		req.Header.Set("X-Plex-Token", src.Secret)
	case "portainer", "radarr", "sonarr":
		req.Header.Set("X-Api-Key", src.Secret)
	case "pihole", "qbittorrent":
		login := "/api/auth"
		mime := "application/json"
		body, _ := json.Marshal(map[string]string{"password": src.Secret})
		if src.Provider == "qbittorrent" {
			login = "/api/v2/auth/login"
			mime = "application/x-www-form-urlencoded"
			body = []byte(url.Values{"username": {src.Username}, "password": {src.Secret}}.Encode())
		}
		auth, err := http.NewRequestWithContext(ctx, "POST", src.Origin+login, strings.NewReader(string(body)))
		if err != nil {
			return nil
		}
		auth.Header.Set("Content-Type", mime)
		auth.Header.Set("Origin", src.Origin)
		res, err := client.Do(auth)
		if err != nil {
			return nil
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			return nil
		}
		if src.Provider == "pihole" {
			var session struct {
				Session struct {
					SID   string
					Valid bool
				}
			}
			if json.NewDecoder(io.LimitReader(res.Body, 16384)).Decode(&session) != nil || !session.Session.Valid || session.Session.SID == "" {
				return nil
			}
			req.Header.Set("X-FTL-SID", session.Session.SID)
			defer logout(client, auth, "/api/auth", "DELETE", req.Header)
		} else {
			for _, cookie := range res.Cookies() {
				if cookie.Name == "SID" && cookie.Value != "" {
					req.AddCookie(cookie)
				}
			}
			if req.Header.Get("Cookie") == "" {
				return nil
			}
			req.Header.Set("Origin", src.Origin)
			defer logout(client, auth, "/api/v2/auth/logout", "POST", req.Header)
		}
	default:
		req.Header.Set("Authorization", "Bearer "+src.Secret)
	}
	values := cardStats(src.Provider, readCardJSON(client, req))
	if len(values) == 0 {
		return nil
	}
	req = req.Clone(ctx)
	switch src.Provider {
	case "sonarr", "radarr":
		req.URL.Path = "/api/v3/queue"
		req.URL.RawQuery = "page=1&pageSize=1"
		var queue struct{ TotalRecords *int }
		if json.Unmarshal(readCardJSON(client, req), &queue) == nil && queue.TotalRecords != nil {
			values = append(values, fmt.Sprintf("Queued %d", *queue.TotalRecords))
		}
	case "jellyfin":
		req.URL.Path = "/Items/Counts"
		var counts struct{ MovieCount, SeriesCount *int }
		if json.Unmarshal(readCardJSON(client, req), &counts) == nil && counts.MovieCount != nil && counts.SeriesCount != nil {
			values = append(values, fmt.Sprintf("Movies %d", *counts.MovieCount), fmt.Sprintf("Series %d", *counts.SeriesCount))
		}
	}
	return values
}

func readCardJSON(client *http.Client, req *http.Request) []byte {
	res, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil
	}
	const limit = 8 << 20
	raw, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || len(raw) > limit {
		return nil
	}
	return raw
}

func logout(client *http.Client, auth *http.Request, path, method string, headers http.Header) {
	req, err := http.NewRequestWithContext(auth.Context(), method, "https://"+auth.URL.Host+path, nil)
	if err != nil {
		return
	}
	req.Header = headers.Clone()
	if res, err := client.Do(req); err == nil {
		res.Body.Close()
	}
}
