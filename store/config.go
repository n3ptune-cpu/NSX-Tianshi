// Package store holds operator configuration, never credentials or probe results.
package store

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type Group struct {
	ID, Name string
	Hidden   bool
}

// Timing is private. Zero values preserve the existing worker defaults.
type Timing struct {
	IntervalSeconds  int
	FailureThreshold int
}

func (t Timing) Valid() bool {
	return (t.IntervalSeconds == 0 || t.IntervalSeconds == 30 || t.IntervalSeconds == 60) &&
		t.FailureThreshold >= 0 && t.FailureThreshold <= 5
}

type Service struct {
	KumaSite                              string     `json:",omitempty"`
	KumaKind                              string     `json:",omitempty"`
	PageCheck                             *PageCheck `json:",omitempty"`
	Timing                                Timing     `json:",omitzero"`
	Paused                                bool
	Icon                                  string `json:",omitempty"`
	ID, Name, Description, URL, HomeGroup string
	ShowHome                              bool
	HomeUptime, HomeStats                 bool
	ClusterStats                          bool `json:",omitempty"`
	PublicLabel, StatusGroup              string
	Published, ShareHistory               bool
}
type Theme struct {
	Logo                                  string `json:",omitempty"`
	Favicon                               string `json:",omitempty"`
	Position                              string `json:",omitempty"`
	PanelTransparency, ButtonTransparency int
	Button, ButtonInk                     string
	Font, Panel, Ink                      string
	Size                                  int
	Title                                 string `json:",omitempty"`
	Image                                 string `json:",omitempty"`
	Background, Accent, WallpaperID       string
	Dimming                               int
}
type Widgets struct {
	City                                            string
	Weather, Proxmox, Compact                       bool
	Clock, Hour12, SameTab, Alphabetical, HideIcons bool
	Columns                                         int
}
type Event struct {
	ID, Kind, Title, Message string
	ServiceID                string `json:"ServiceID,omitempty"`
	SiteID                   string `json:"SiteID,omitempty"`
	NoticeOnly               bool   `json:"NoticeOnly,omitempty"`
	Start                    time.Time
	End                      *time.Time
}

// Events saved before multi-site support belong to the default page.
func (e Event) Page() string {
	if e.SiteID == "" {
		return "default"
	}
	return e.SiteID
}

type Config struct {
	Sites                            []Site
	Grants                           []Grant
	DefaultNotice                    string
	DefaultAlerts                    bool
	HomeGroups, StatusGroups         []Group
	Services                         []Service
	Home, Status, Management, SignIn Theme
	Widgets                          Widgets
	Events                           []Event
}

var identifier = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")
var colour = regexp.MustCompile("^#[a-fA-F0-9]{6}$")
var ErrInvalid = errors.New("invalid configuration")

func text(s string, n int) bool {
	return len(s) <= n && strings.TrimSpace(s) != "" && !strings.ContainsRune(s, 0)
}
func groups(list []Group) (map[string]bool, error) {
	ids := map[string]bool{}
	labels := map[string]bool{}
	for _, g := range list {
		name := strings.ToLower(strings.TrimSpace(g.Name))
		if !identifier.MatchString(g.ID) || ids[g.ID] || labels[name] || !text(g.Name, 100) {
			return nil, ErrInvalid
		}
		labels[name] = true
		ids[g.ID] = true
	}
	return ids, nil
}
func (c Config) Validate() error {
	if c.Home.Title != "" || c.Management.Title != "" || utf8.RuneCountInString(c.Status.Title) > 80 ||
		strings.IndexFunc(c.Status.Title, unicode.IsControl) >= 0 {
		return ErrInvalid
	}
	home, e := groups(c.HomeGroups)
	if e != nil {
		return e
	}
	status, e := groups(c.StatusGroups)
	if e != nil {
		return e
	}
	themes := []Theme{c.Home, c.Status, c.Management, c.SignIn}
	for _, page := range c.Sites {
		themes = append(themes, page.Theme)
	}
	for _, t := range themes {
		if !validStyle(t) || len(t.Image) > 512<<10 || (t.WallpaperID == "custom") != (t.Image != "") || t.Dimming < 0 || t.Dimming > 100 || t.Background != "" && !colour.MatchString(t.Background) || t.Accent != "" && !colour.MatchString(t.Accent) || t.WallpaperID != "" && !identifier.MatchString(t.WallpaperID) {
			return ErrInvalid
		}
	}
	if c.Widgets.Columns < 0 || c.Widgets.Columns > 6 {
		return ErrInvalid
	}
	if len(c.Widgets.City) > 120 || c.Widgets.Weather && !text(c.Widgets.City, 120) {
		return ErrInvalid
	}
	services := map[string]bool{}

	for _, s := range c.Services {
		if s.PageCheck != nil {
			if !identifier.MatchString(s.ID) || services[s.ID] || !s.Timing.Valid() || !text(s.Name, 120) ||
				s.ShowHome || s.Published || s.HomeGroup != "" || s.URL != "" || !s.PageCheck.valid() {
				return ErrInvalid
			}
			services[s.ID] = true
			continue
		}
		if !s.Timing.Valid() || !identifier.MatchString(s.ID) || services[s.ID] || !text(s.Name, 120) || len(s.Description) > 500 || !home[s.HomeGroup] {
			return ErrInvalid
		}
		u, err := url.Parse(s.URL)
		if err != nil || len(s.URL) > 2048 || u.Hostname() == "" || u.User != nil || u.Scheme != "https" && u.Scheme != "http" {
			return ErrInvalid
		}
		if s.StatusGroup != "" && !status[s.StatusGroup] {
			return ErrInvalid
		}
		if s.Published && (!status[s.StatusGroup] || !text(s.PublicLabel, 120)) {
			return ErrInvalid
		}
		services[s.ID] = true

	}
	if len(c.DefaultNotice) > 2000 || c.validateSites(services) != nil || !c.validPageChecks() {
		return ErrInvalid
	}
	ids := map[string]bool{}
	sites := map[string]bool{"default": true}
	for _, site := range c.Sites {
		sites[site.ID] = true
	}
	for _, ev := range c.Events {
		if !sites[ev.Page()] {
			return ErrInvalid
		}
		if !identifier.MatchString(ev.ID) || ids[ev.ID] || !text(ev.Title, 180) || !text(ev.Message, 2000) || ev.Start.IsZero() || ev.Kind != "incident" && ev.Kind != "maintenance" || ev.Kind == "maintenance" && ev.End == nil || ev.End != nil && !ev.End.After(ev.Start) || ev.ServiceID != "" && !services[ev.ServiceID] {
			return ErrInvalid
		}
		ids[ev.ID] = true
	}
	return nil
}
