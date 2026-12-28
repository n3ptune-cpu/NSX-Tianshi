package snapshot

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"sync"
	"tianshi/access"
	"time"

	"tianshi/store"
)

type ClusterSource struct {
	Origin, Credential string
	Roots              *x509.CertPool
	ExpectedNodes      int
}
type widgetCache struct {
	stats                                    map[string]cardReading
	mu                                       sync.RWMutex
	city                                     string
	weather                                  *store.WeatherReading
	weatherTime, weatherAttempt, clusterTime time.Time
	cluster                                  *store.ClusterReading
}

func (c *widgetCache) fill(h *store.HomeData) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, group := range h.Groups {
		for i, item := range group.Links {
			if item.ServiceKey == "" {
				continue
			}
			entry := c.stats[item.ServiceKey]
			group.Links[i].Stats = []string{"Stats unavailable"}
			if time.Since(entry.at) < 2*time.Minute && len(entry.values) > 0 {
				group.Links[i].Stats = entry.values
			}
		}
	}
	if h.Widgets.Weather && c.city == h.Widgets.City && c.weather != nil && time.Since(c.weatherTime) < 30*time.Minute {
		w := *c.weather
		w.Stale = c.weatherTime.Before(c.weatherAttempt) || time.Since(c.weatherTime) > 6*time.Minute
		h.Weather = &w
	}
	if h.Widgets.Proxmox && time.Since(c.clusterTime) < 2*time.Minute {
		h.Cluster = c.cluster
	}
}
func (c *widgetCache) refresh(ctx context.Context, w store.Widgets, source *ClusterSource, read func(context.Context, string) (*store.WeatherReading, error)) {
	now := time.Now()
	c.mu.Lock()
	if !w.Weather || c.city != w.City {
		c.weather = nil
		c.city = w.City
		c.weatherAttempt = time.Time{}
	}
	if !w.Proxmox {
		c.cluster = nil
	}
	due := w.Weather && now.Sub(c.weatherAttempt) >= 5*time.Minute
	if due {
		c.weatherAttempt = now
	}
	c.mu.Unlock()
	if due {
		weather, err := read(ctx, w.City)
		if err == nil {
			c.mu.Lock()
			c.weather = weather
			c.weatherTime = time.Now()
			c.mu.Unlock()
		}
	}
	if w.Proxmox && source != nil {
		u, err := ReadCluster(ctx, source.Origin, source.Credential, source.Roots, source.ExpectedNodes)
		c.mu.Lock()
		defer c.mu.Unlock()
		c.cluster = nil
		if err == nil {
			c.cluster = &store.ClusterReading{CPU: u.CPU, RAM: u.RAM, RootDisk: u.RootDisk, Nodes: u.Nodes}
			c.clusterTime = time.Now()
		}
	}
}

func readWeather(ctx context.Context, city string) (*store.WeatherReading, error) {
	client := http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(endpoint string, out any) error {
		req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
		if err != nil {
			return unavailable
		}
		resp, err := client.Do(req)
		if err != nil {
			return unavailable
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return unavailable
		}
		return json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(out)
	}
	var places struct {
		Results []struct {
			Name                string
			Country             string `json:"country_code"`
			Latitude, Longitude float64
		}
	}
	if get("https://geocoding-api.open-meteo.com/v1/search?count=1&name="+url.QueryEscape(city), &places) != nil || len(places.Results) == 0 {
		return nil, unavailable
	}
	p := places.Results[0]
	var forecast struct {
		Current struct {
			Temp *float64 `json:"temperature_2m"`
			Code int      `json:"weather_code"`
		}
	}
	if get(fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&current=temperature_2m,weather_code", p.Latitude, p.Longitude), &forecast) != nil || forecast.Current.Temp == nil {
		return nil, unavailable
	}
	return &store.WeatherReading{Place: p.Name + ", " + p.Country, Celsius: *forecast.Current.Temp, Code: forecast.Current.Code}, nil
}

// StartPrivate owns the widget polling lifecycle. Cancel ctx before closing db.
func StartPrivate(ctx context.Context, c access.Config, home, management fs.FS, db *store.Store, source *ClusterSource, integrations ...Integration) (http.Handler, error) {
	if db == nil {
		return nil, unavailable
	}
	cache := &widgetCache{stats: map[string]cardReading{}}
	if !validIntegrations(integrations) {
		return nil, unavailable
	}
	h, err := privateHandler(c, home, management, db, cache)
	if err != nil {
		return nil, err
	}
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for ctx.Err() == nil {
			config, _, err := db.Load(ctx)
			if err == nil {
				cache.pollCards(ctx, config, integrations)
				cache.refresh(ctx, config.Widgets, source, readWeather)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return h, nil
}
