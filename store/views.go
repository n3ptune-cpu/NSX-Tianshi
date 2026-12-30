package store

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Branding never serializes the private configuration or other page themes.
func (s *Store) Branding(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var raw []byte
	var t Theme
	if s.pool.QueryRow(ctx, "SELECT COALESCE(document->'SignIn','{}'::jsonb) FROM tianshi.config WHERE singleton").Scan(&raw) != nil || json.Unmarshal(raw, &t) != nil {
		http.Error(w, "Unavailable", 503)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Theme{Logo: t.Logo, Favicon: t.Favicon, Position: t.Position, WallpaperID: t.WallpaperID, Image: t.Image, Dimming: t.Dimming, Background: t.Background})
}

type link struct {
	ServiceKey   string   `json:"-"`
	Stats        []string `json:"stats,omitempty"`
	ClusterStats bool     `json:"clusterStats,omitempty"`
	Icon         string   `json:"icon,omitempty"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	URL          string   `json:"url"`
}
type section struct {
	Name  string `json:"name"`
	Links []link `json:"links"`
}
type entry struct {
	Name        string  `json:"name"`
	HomeGroup   string  `json:"homeGroup"`
	StatusGroup *string `json:"statusGroup"`
}

func directory(c Config) []section {
	lists := map[string][]link{}
	for _, s := range c.Services {
		if s.ShowHome {
			item := link{ClusterStats: s.ClusterStats && c.Widgets.Proxmox, Name: s.Name, Description: s.Description, URL: s.URL, Icon: s.Icon}
			if s.HomeStats {
				item.ServiceKey = s.ID
			}
			lists[s.HomeGroup] = append(lists[s.HomeGroup], item)
		}
	}
	out := []section{}
	for _, g := range c.HomeGroups {
		if !g.Hidden && len(lists[g.ID]) > 0 {
			out = append(out, section{g.Name, lists[g.ID]})
		}
	}
	return out
}
func inventory(c Config) map[string][]entry {
	home, status := map[string]string{}, map[string]string{}
	for _, g := range c.HomeGroups {
		home[g.ID] = g.Name
	}
	for _, g := range c.StatusGroups {
		if !g.Hidden {
			status[g.ID] = g.Name
		}
	}
	rows := []entry{}
	for _, s := range c.Services {
		if s.PageCheck != nil {
			continue
		}
		var label *string
		if name, ok := status[s.StatusGroup]; ok && s.Published {
			label = &name
		}
		rows = append(rows, entry{s.Name, home[s.HomeGroup], label})
	}
	return map[string][]entry{"services": rows}
}

// Directory and Inventory must only be mounted through access.New.
func (s *Store) Directory(w http.ResponseWriter, r *http.Request) { s.read(w, r, false, nil) }
func (s *Store) Inventory(w http.ResponseWriter, r *http.Request) { s.read(w, r, true, nil) }

type HomeData struct {
	Groups  []section
	Theme   Theme
	Widgets Widgets
	Weather *WeatherReading
	Cluster *ClusterReading
}
type WeatherReading struct {
	Place   string
	Celsius float64
	Code    int
	Stale   bool
}
type ClusterReading struct{ CPU, RAM, RootDisk, Nodes int }

func (s *Store) WithWidgets(fill func(*HomeData)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { s.read(w, r, false, fill) })
}
func (s *Store) read(w http.ResponseWriter, r *http.Request, admin bool, fill func(*HomeData)) {
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	c, _, err := s.Load(ctx)
	if err != nil {
		http.Error(w, "Unavailable", 503)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if admin {
		json.NewEncoder(w).Encode(inventory(c))
	} else {
		out := HomeData{Groups: directory(c), Theme: c.Home, Widgets: c.Widgets}
		if fill != nil {
			fill(&out)
		}
		json.NewEncoder(w).Encode(out)
	}
}
