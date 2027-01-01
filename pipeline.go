package snapshot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	"tianshi/store"
)

// Write only measurements into a private, dedicated handoff directory.
// Never expose this file or mount this directory on the public process.
func (c *Collector) Export(dir string) error {
	c.mu.RLock()
	var samples []store.Observation
	for id, series := range c.series {
		for _, x := range series.samples {
			samples = append(samples, store.Observation{ID: id, Checked: x.Checked, State: x.state, MS: int(x.Elapsed.Milliseconds())})
		}
	}
	c.mu.RUnlock()
	raw, err := json.Marshal(samples)
	if err != nil {
		return err
	}
	return atomicFile(filepath.Join(dir, "measurements.json"), raw)
}

func readSamples(dir string) ([]store.Observation, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	f, err := root.OpenFile("measurements.json", os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, errPolicy
	}
	const maxBytes = 8 << 20
	raw, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	var samples []store.Observation
	if err != nil || len(raw) > maxBytes || json.Unmarshal(raw, &samples) != nil || len(samples) > store.MaxHandoffSamples {
		return nil, errPolicy
	}
	for _, x := range samples {
		if !monitorID.MatchString(x.ID) || x.MS < 0 || x.MS > 60000 {
			return nil, errPolicy
		}
		switch x.State {
		case "up", "down", "degraded", "unknown":
		default:
			return nil, errPolicy
		}
	}
	return samples, nil
}

func Ingest(ctx context.Context, db *store.Store, privateDir, publicDir string) error {
	cfg, _, err := db.Load(ctx)
	if err != nil {
		return err
	}
	samples, inputErr := readSamples(privateDir)
	now := time.Now().UTC()
	if err := db.Record(ctx, cfg, samples, now); err != nil {
		return err
	}
	readings := map[string]Monitor{}
	for _, x := range samples {
		if !x.Checked.After(now) && x.Checked.After(readings[x.ID].Checked) {
			readings[x.ID] = Monitor{Checked: x.Checked, State: x.State}
		}
	}
	history, err := db.Histories(ctx, now)
	if err != nil {
		return err
	}
	raw, err := buildFeed(cfg, readings, now, 90*time.Second, history)
	if err != nil {
		return err
	}
	return errors.Join(inputErr, publishSites(publicDir, cfg, readings, now, 90*time.Second, history), atomicFile(filepath.Join(publicDir, "status.json"), raw))
}

func Webhook(raw string, endpoint netip.AddrPort, token string) (func(context.Context, store.Alert) error, error) {
	return notificationSender(raw, endpoint, token, false)
}

// DiscordWebhook accepts only a numeric channel webhook ID and a separate secret.
func DiscordWebhook(id string, endpoint netip.AddrPort, token string) (func(context.Context, store.Alert) error, error) {
	if !regexp.MustCompile("^[0-9]{1,20}$").MatchString(id) || !regexp.MustCompile("^[A-Za-z0-9_-]{1,256}$").MatchString(token) {
		return nil, errPolicy
	}
	return notificationSender("https://discord.com/api/webhooks/"+id+"/"+token+"?wait=true", endpoint, token, true)
}

func notificationRequest(ctx context.Context, raw, token string, discord bool, a store.Alert) (*http.Request, error) {
	var body any = a
	if discord {
		if a.PrivateName != "" {
			a.Service = a.PrivateName
		}
		if len(a.Service) > 120 || strings.TrimSpace(a.Service) == "" {
			return nil, errPolicy
		}
		a.Service = strings.Map(func(r rune) rune {
			if unicode.IsControl(r) || r == 96 || unicode.Is(unicode.Cf, r) {
				return ' '
			}
			return r
		}, a.Service)
		title, color := "🟢 Recovered", 0x22c55e
		if a.Down {
			title, color = "🔴 Down", 0xef4444
		}
		// Only render the routed label and observation time, never transport metadata.
		body = map[string]any{
			"allowed_mentions": map[string]any{"parse": []string{}},
			"embeds": []map[string]any{{
				"title": title, "color": color,
				"description": fmt.Sprintf("**`%s`**", a.Service),
				"fields": []map[string]string{{
					"name": "Observed", "value": fmt.Sprintf("<t:%[1]d:F> · <t:%[1]d:R>", a.Checked.Unix()),
				}},
				"footer": map[string]string{"text": "Tianshi · Uptime"},
			}},
		}
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, errPolicy
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, raw, bytes.NewReader(payload))
	if err != nil {
		return nil, errPolicy
	}
	if !discord {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

func notificationSender(raw string, endpoint netip.AddrPort, token string, discord bool) (func(context.Context, store.Alert) error, error) {
	client, err := approvedClient(raw, endpoint, true)
	if err != nil || token == "" {
		return nil, errPolicy
	}
	return func(ctx context.Context, a store.Alert) error {
		req, err := notificationRequest(ctx, raw, token, discord, a)
		if err != nil {
			return err
		}
		res, err := client.Do(req)
		if err != nil {
			return errors.New("notification transport failed")
		}
		defer res.Body.Close()
		if discord && res.StatusCode == http.StatusTooManyRequests {
			return discordBackoff(res)
		}
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return errors.New("notification rejected")
		}
		return nil
	}, nil
}

// Control is private. Page destinations must also pass the worker's local rules.
type pageScope struct {
	Zone    string
	Network []store.PageRule
}
type Control struct {
	PageScopes map[string]pageScope       `json:",omitempty"`
	PageActive []string                   `json:",omitempty"`
	PageChecks map[string]store.PageCheck `json:",omitempty"`
	Expires    time.Time
	Active     map[string]bool
	Timing     map[string]store.Timing `json:",omitempty"`
}

func PublishControl(ctx context.Context, db ConfigReader, dir string) error {
	c, _, err := db.Load(ctx)
	if err != nil {
		return err
	}
	control := Control{Expires: time.Now().Add(90 * time.Second), Active: map[string]bool{}, Timing: map[string]store.Timing{}}
	control.PageScopes = map[string]pageScope{}
	for _, site := range c.Sites {
		if site.Zone != "" {
			control.PageScopes[site.ID] = pageScope{site.Zone, site.Network}
		}
	}
	for _, s := range c.Services {
		control.Active[s.ID] = !s.Paused
		if s.PageCheck != nil {
			if control.PageChecks == nil {
				control.PageChecks = map[string]store.PageCheck{}
			}
			p := *s.PageCheck
			p.Label, p.Group, p.Listed, p.History = "", "", false, false
			control.PageChecks[s.ID] = p
			control.Active[s.ID] = false
			if !s.Paused {
				control.PageActive = append(control.PageActive, s.ID)
			}
		}
		if s.Timing != (store.Timing{}) {
			control.Timing[s.ID] = s.Timing
		}
	}
	raw, err := json.Marshal(control)
	if err != nil {
		return err
	}
	return atomicFile(filepath.Join(dir, "control.json"), raw)
}

func readControl(dir, id string) (store.Timing, bool) {
	t, _, ok := readLease(dir, id)
	return t, ok
}
func readLease(dir, id string) (store.Timing, time.Time, bool) {
	raw, err := os.ReadFile(filepath.Join(dir, "control.json"))
	var c Control
	if err != nil || json.Unmarshal(raw, &c) != nil || !time.Now().Before(c.Expires) || !c.Active[id] {
		return store.Timing{}, time.Time{}, false
	}
	t := c.Timing[id]
	return t, c.Expires, t.Valid()
}

// NewMonitor reserves one slot per extended check in the capacity budget.
func NewMonitor(dir string, targets []Target, policies map[string]ProbePolicy, threshold, parallelism int) (*Collector, error) {
	checks, err := registry(targets, policies)
	if err != nil || parallelism < 1 || parallelism > 52 || threshold < 1 {
		return nil, errPolicy
	}
	extended := 0
	for _, p := range policies {
		if p.TimeoutMS > 5000 {
			extended++
		}
	}
	if len(targets)-extended > 5*(parallelism-extended) {
		return nil, errPolicy
	}
	c, err := NewControlledCollector(dir, checks, 5*time.Second, threshold, store.SamplesPerService)
	if err != nil {
		return nil, err
	}
	for id, p := range policies {
		if p.TimeoutMS == 0 {
			continue
		}
		s := c.series[id]
		s.timeout = time.Duration(p.TimeoutMS) * time.Millisecond
		s.control = func() (store.Timing, bool) {
			t, until, ok := readLease(dir, id)
			return t, ok && time.Until(until) > s.timeout
		}
	}
	return c, nil
}

// NewControlledCollector checks the publisher lease after acquiring capacity,
// immediately before each probe. Only registered checks can be selected.
func NewControlledCollector(dir string, checks map[string]HealthCheck, timeout time.Duration, threshold, limit int) (*Collector, error) {
	c, err := NewCollector(checks, timeout, threshold, limit)
	if err != nil {
		return nil, err
	}
	for id, s := range c.series {
		s.control = func() (store.Timing, bool) { return readControl(dir, id) }
	}
	return c, nil
}

func Controlled(dir string, checks map[string]HealthCheck) map[string]HealthCheck {
	out := map[string]HealthCheck{}
	for id, check := range checks {
		out[id] = func(ctx context.Context) Outcome {
			if _, ok := readControl(dir, id); !ok {
				return Unknown
			}
			return check(ctx)
		}
	}
	return out
}

func discordBackoff(res *http.Response) error {
	var body struct {
		Retry  float64 `json:"retry_after"`
		Global bool    `json:"global"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&body) != nil {
		body.Retry = 0
	}
	seconds := body.Retry
	for _, key := range []string{"Retry-After", "X-RateLimit-Reset-After"} {
		if n, err := strconv.ParseFloat(res.Header.Get(key), 64); err == nil && n > seconds {
			seconds = n
		}
	}
	if seconds <= 0 || math.IsNaN(seconds) {
		seconds = 30
	}
	return &store.RateLimit{Delay: time.Duration(math.Ceil(min(seconds, 86400))) * time.Second, Global: body.Global || res.Header.Get("X-RateLimit-Global") == "true" || res.Header.Get("X-RateLimit-Scope") == "global"}
}
