package snapshot

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"tianshi/store"
)

type publicEvent struct {
	Kind    string     `json:"kind"`
	Title   string     `json:"title"`
	Message string     `json:"message"`
	Scope   string     `json:"scope,omitempty"`
	Start   time.Time  `json:"start"`
	End     *time.Time `json:"end,omitempty"`
}
type publicRow struct {
	History *store.History `json:"history,omitempty"`
	Name    string         `json:"name"`
	Group   string         `json:"group"`
	State   string         `json:"state"`
}
type publicAppearance struct {
	Logo                                  string `json:",omitempty"`
	Favicon                               string `json:",omitempty"`
	Position                              string `json:",omitempty"`
	PanelTransparency, ButtonTransparency int
	Button, ButtonInk                     string
	Font, Panel, Ink                      string
	Size                                  int
	Image                                 string `json:",omitempty"`
	Background                            string
	Accent                                string
	Dimming                               int
	WallpaperID                           string
}
type publicFeed struct {
	Notice    string           `json:"notice,omitempty"`
	Title     string           `json:"title,omitempty"`
	Generated time.Time        `json:"generated_at"`
	Services  []publicRow      `json:"services"`
	Events    []publicEvent    `json:"events"`
	Theme     publicAppearance `json:"theme"`
}

// BuildFeed runs on the private side. Results are indexed by internal service ID.
// Labels come only from the reviewed publication config, never from probe data.
func BuildFeed(c store.Config, results map[string]Monitor, now time.Time, ttl time.Duration) ([]byte, error) {
	return buildFeed(c, results, now, ttl, nil)
}

func buildFeed(c store.Config, results map[string]Monitor, now time.Time, ttl time.Duration, histories map[string]store.History) ([]byte, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return renderFeed(c, results, now, ttl, histories)
}

func renderFeed(c store.Config, results map[string]Monitor, now time.Time, ttl time.Duration, histories map[string]store.History) ([]byte, error) {
	feed := publicFeed{Notice: c.DefaultNotice, Title: strings.TrimSpace(c.Status.Title), Generated: now.UTC(), Services: []publicRow{}, Events: []publicEvent{},
		Theme: publicAppearance{Logo: c.Status.Logo, Favicon: c.Status.Favicon, Position: c.Status.Position, Font: c.Status.Font, Size: c.Status.Size, Ink: c.Status.Ink, Panel: c.Status.Panel, Background: c.Status.Background, Accent: c.Status.Accent, Dimming: c.Status.Dimming,
			PanelTransparency: c.Status.PanelTransparency, ButtonTransparency: c.Status.ButtonTransparency, Button: c.Status.Button, ButtonInk: c.Status.ButtonInk}}
	if c.Status.WallpaperID == "lake" || c.Status.WallpaperID == "flat" {
		feed.Theme.WallpaperID = c.Status.WallpaperID
	}
	if c.Status.WallpaperID == "custom" {
		feed.Theme.WallpaperID = "custom"
		feed.Theme.Image = c.Status.Image
	}
	names := map[string]string{}
	byGroup := map[string][]publicRow{}
	for _, s := range c.Services {
		if !s.Published {
			continue
		}
		m := results[s.ID]
		if s.Paused {
			m = Monitor{}
		}
		state := "unknown"
		if age := now.Sub(m.Checked); !m.Checked.IsZero() && age >= 0 && age < ttl {
			switch m.State {
			case "up", "down", "degraded":
				state = m.State
			}
		}
		row := publicRow{Name: strings.TrimSpace(s.PublicLabel), State: state}
		if h, ok := histories[s.ID]; ok && s.ShareHistory {
			row.History = &h
		}
		byGroup[s.StatusGroup] = append(byGroup[s.StatusGroup], row)
	}
	visible := map[string]bool{}
	for _, g := range c.StatusGroups {
		if g.Hidden {
			continue
		}
		visible[g.ID] = true
		for _, row := range byGroup[g.ID] {
			row.Group = g.Name
			feed.Services = append(feed.Services, row)
		}
	}
	for _, s := range c.Services {
		if s.Published && visible[s.StatusGroup] {
			names[s.ID] = strings.TrimSpace(s.PublicLabel)
		}
	}
	for _, e := range c.Events {
		if e.Page() != "default" {
			continue
		}
		if e.ServiceID != "" && names[e.ServiceID] == "" {
			continue
		}
		item := publicEvent{Kind: e.Kind, Title: e.Title, Message: e.Message, Scope: names[e.ServiceID], Start: e.Start.UTC()}
		if e.End != nil {
			end := e.End.UTC()
			item.End = &end
		}
		feed.Events = append(feed.Events, item)
	}
	sort.SliceStable(feed.Events, func(i, j int) bool { return feed.Events[i].Start.After(feed.Events[j].Start) })
	return json.Marshal(feed)
}

type ConfigReader interface {
	Load(context.Context) (store.Config, int64, error)
}

// PublishFile atomically replaces a sanitised snapshot in a dedicated directory.
// The public process gets read access to that directory, never to the database.
func PublishFile(ctx context.Context, db ConfigReader, dir string, results map[string]Monitor, ttl time.Duration) error {
	c, _, err := db.Load(ctx)
	if err != nil {
		return err
	}
	raw, err := BuildFeed(c, results, time.Now(), ttl)
	if err != nil {
		return err
	}
	if err := publishSites(dir, c, results, time.Now(), ttl, nil); err != nil {
		return err
	}
	return atomicFile(filepath.Join(dir, "status.json"), raw)
}

func atomicFile(path string, raw []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".snapshot-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(raw); err == nil {
		err = f.Chmod(0640)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// RunPublisher belongs in the private worker. Readings must be a point-in-time
// copy. A provider returning nil produces unknown states, never guessed uptime.
func RunPublisher(ctx context.Context, db ConfigReader, dir string, readings func() map[string]Monitor, ttl time.Duration, report func(error)) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		var results map[string]Monitor
		if readings != nil {
			results = readings()
		}
		if err := PublishFile(ctx, db, dir, results, ttl); err != nil && report != nil {
			report(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Additional sites start empty. Copy only explicitly selected public fields.
// Never inherit global events, root labels or root wallpaper.
func publishSites(dir string, cfg store.Config, readings map[string]Monitor, now time.Time, ttl time.Duration, histories map[string]store.History) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	sites := map[string]json.RawMessage{}
	paused := map[string]bool{}
	for _, s := range cfg.Services {
		paused[s.ID] = s.Paused
	}
	for _, p := range cfg.Sites {
		if !p.Enabled {
			continue
		}
		c := store.Config{Status: p.Theme, DefaultNotice: p.Notice}
		for _, event := range cfg.Events {
			if event.Page() == p.ID {
				event.SiteID = ""
				c.Events = append(c.Events, event)
			}
		}
		groups := map[string]string{}
		for _, x := range p.Listings {
			if _, found := groups[x.Group]; !found {
				id := "g" + strconv.Itoa(len(groups))
				groups[x.Group] = id
				c.StatusGroups = append(c.StatusGroups, store.Group{ID: id, Name: x.Group})
			}
			c.Services = append(c.Services, store.Service{
				ID: x.ServiceID, Paused: paused[x.ServiceID], PublicLabel: x.Label, ShareHistory: x.History, Published: true,
				StatusGroup: groups[x.Group],
			})
		}
		raw, err := renderFeed(c, readings, now, ttl, histories)
		if err != nil {
			return err
		}
		sites[p.Slug] = raw
	}
	raw, err := json.Marshal(sites)
	if err != nil {
		return err
	}
	return atomicFile(filepath.Join(dir, "sites.json"), raw)
}
