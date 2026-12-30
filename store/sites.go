package store

import (
	"context"
	"regexp"
	"strings"
	"tianshi/internal/membership"
	"unicode"
	"unicode/utf8"
)

type Listing struct {
	ServiceID, Label, Group string
	History                 bool
}

type Site struct {
	Zone             string `json:",omitempty"`
	ID, Slug, Notice string
	Enabled, Alerts  bool
	Theme            Theme
	Listings         []Listing
}

type Grant struct {
	Group                             bool `json:",omitempty"`
	ID, Issuer, Subject, SiteID, Role string
	Generation                        int64 `json:",omitempty"`
}

// Keep a single generation while any grant survives for an issuer and subject.
// The first grant after complete revocation starts a new login interval.
func (g Grant) matches(issuer, subject string, groups membership.Groups) bool {
	return g.Issuer == issuer && ((!g.Group && g.Subject == subject) || (g.Group && groups[g.Subject]))
}
func (c Config) generation(issuer, subject string) (int64, bool) {
	return c.groupGeneration(issuer, subject, nil)
}
func (c Config) groupGeneration(issuer, subject string, groups membership.Groups) (int64, bool) {
	var newest int64
	var found bool
	for _, g := range c.Grants {
		if g.matches(issuer, subject, groups) {
			newest = max(newest, g.Generation)
			found = true
		}
	}
	return newest, found
}

func (s *Store) Delegation(ctx context.Context, issuer, actor string) (int64, bool) {
	c, _, err := s.Load(ctx)
	if err != nil {
		return 0, false
	}
	return c.groupGeneration(issuer, actor, membership.From(ctx))
}

var slugPattern = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,47}$")

func (c Config) validateSites(services map[string]bool) error {
	ids, paths := map[string]bool{}, map[string]bool{}
	for _, p := range c.Sites {
		if !identifier.MatchString(p.ID) || p.ID == "default" || ids[p.ID] || !slugPattern.MatchString(p.Slug) ||
			paths[p.Slug] || !text(p.Theme.Title, 320) || len(p.Notice) > 2000 {
			return ErrInvalid
		}
		ids[p.ID], paths[p.Slug] = true, true
		seen := map[string]bool{}
		for _, x := range p.Listings {
			if !services[x.ServiceID] || seen[x.ServiceID] || !text(x.Label, 120) || !text(x.Group, 100) {
				return ErrInvalid
			}
			seen[x.ServiceID] = true
		}
	}
	ids["default"] = true
	grants := map[string]bool{}
	type pair struct {
		issuer, name, site string
		group              bool
	}
	pairs := map[pair]bool{}
	for _, g := range c.Grants {
		k := pair{g.Issuer, g.Subject, g.SiteID, g.Group}
		if grants[g.ID] || !identifier.MatchString(g.ID) || pairs[k] || !ids[g.SiteID] || !text(g.Issuer, 512) ||
			!text(g.Subject, 512) || strings.TrimSpace(g.Subject) != g.Subject || (g.Role != "viewer" && g.Role != "editor" && g.Role != "responder") {
			return ErrInvalid
		}
		grants[g.ID], pairs[k] = true, true
	}
	return nil
}

func validStyle(t Theme) bool {
	switch t.Position {
	case "", "center", "top", "bottom", "left", "right":
	default:
		return false
	}
	for _, icon := range []string{t.Logo, t.Favicon} {
		if icon != "" && (len(icon) > 22000 || len(icon) < 5 || icon[:4] != "png:") {
			return false
		}
	}
	if t.PanelTransparency < 0 || t.PanelTransparency > 100 || t.ButtonTransparency < 0 || t.ButtonTransparency > 100 {
		return false
	}
	for _, value := range []string{t.Panel, t.Ink, t.Button, t.ButtonInk} {
		if value != "" && !colour.MatchString(value) {
			return false
		}
	}
	switch t.Font {
	case "", "system", "sans", "serif", "mono", "humanist":
	default:
		return false
	}
	return (t.Size == 0 || t.Size >= 12 && t.Size <= 20) && utf8.RuneCountInString(t.Title) <= 80 &&
		strings.IndexFunc(t.Title, unicode.IsControl) < 0
}

func (c Config) permissions(issuer, actor string) map[string]string {
	return c.groupPermissions(issuer, actor, nil)
}
func (c Config) groupPermissions(issuer, actor string, groups membership.Groups) map[string]string {
	out := map[string]string{}
	conflicts := map[string]bool{}
	for _, g := range c.Grants {
		if g.matches(issuer, actor, groups) && !conflicts[g.SiteID] {
			if old := out[g.SiteID]; old != "" && old != g.Role {
				delete(out, g.SiteID)
				conflicts[g.SiteID] = true
			} else {
				out[g.SiteID] = g.Role
			}
		}
	}
	return out
}

func (s *Store) Delegated(ctx context.Context, issuer, actor string) bool {
	_, ok := s.Delegation(ctx, issuer, actor)
	return ok
}

// Delegates receive only their presentation settings. Never return the private
// inventory, monitor IDs, grants, other themes or the default page by accident.
func (c Config) scoped(roles map[string]string) Config {
	var out Config
	for _, s := range c.Services {
		if s.PageCheck != nil && roles[s.PageCheck.Site] == "editor" {
			out.Services = append(out.Services, s)
		}
	}
	for _, e := range c.Events {
		if e.NoticeOnly && e.ServiceID == "" && roles[e.Page()] == "responder" {
			out.Events = append(out.Events, e)
		}
	}
	if roles["default"] != "" {
		out.Status = c.Status
		out.DefaultNotice = c.DefaultNotice
	}
	for _, site := range c.Sites {
		if roles[site.ID] != "" {
			site.Listings = nil
			if roles[site.ID] != "editor" {
				site.Zone = ""
			}
			site.Alerts = false
			out.Sites = append(out.Sites, site)
		}
	}
	return out
}

func prepareImage(t *Theme, old Theme) error {
	if !validStyle(*t) {
		return ErrInvalid
	}
	for _, dst := range []*string{&t.Logo, &t.Favicon} {
		if *dst != "" {
			clean, err := normalizeIcon(*dst)
			if err != nil {
				return err
			}
			*dst = clean
		}
	}
	if t.WallpaperID != "custom" {
		if t.Image != "" {
			return ErrInvalid
		}
		return nil
	}
	if t.Image == "" {
		if old.Image == "" {
			return ErrInvalid
		}
		t.Image = old.Image
		return nil
	}
	image, err := wallpaper(t.Image)
	t.Image = image
	return err
}

// Responders can post page-wide updates only. Check both the new destination
// and the stored record so a guessed ID cannot move another page's event.
func (c Config) delegatedChange(m change, roles map[string]string) bool {
	if m.Kind == "page-check" || m.Kind == "remove-check" {
		return roles[m.ID] == "editor"
	}
	if m.Kind == "presentation" {
		return roles[m.ID] == "editor"
	}
	if m.Kind != "event" {
		return false
	}
	var e Event
	if decodeOne(strings.NewReader(string(m.Value)), &e) != nil || e.ID != m.ID || e.ServiceID != "" || roles[e.Page()] != "responder" {
		return false
	}
	for _, old := range c.Events {
		if old.ID == m.ID {
			return old.NoticeOnly && old.Page() == e.Page() && old.ServiceID == ""
		}
	}
	return true
}

const maxPageEvents = 100
const maxEvents = 500

func (c *Config) putEvent(id string, e Event) error {
	count := 0
	existing := false
	for _, old := range c.Events {
		if old.ID == id {
			existing = true
		}
		if old.Page() == e.Page() {
			count++
		}
	}
	if !existing && (count >= maxPageEvents || len(c.Events) >= maxEvents) {
		return ErrInvalid
	}
	return replace(&c.Events, id, e, func(v Event) string { return v.ID })
}

func (c *Config) applySite(m change, issuer string, admin bool, roles map[string]string) error {
	if !admin && !c.delegatedChange(m, roles) {
		return ErrInvalid
	}
	parse := func(dst any) error { return decodeOne(strings.NewReader(string(m.Value)), dst) }
	switch m.Kind {
	case "page-check", "remove-check":
		return ErrInvalid // handled only by Store with its independent network policy
	case "delete-event":
		if !admin || !m.Approved {
			return ErrInvalid
		}
		for i, old := range c.Events {
			if old.ID == m.ID {
				c.Events = append(c.Events[:i], c.Events[i+1:]...)
				return nil
			}
		}
		return ErrInvalid
	case "event":
		var e Event
		if !m.Approved || parse(&e) != nil {
			return ErrInvalid
		}
		if !admin || e.Page() != "default" {
			e.NoticeOnly = true
		}
		for _, old := range c.Events {
			if old.ID == m.ID {
				if old.Page() != e.Page() {
					return ErrInvalid
				}
				e.NoticeOnly = old.NoticeOnly || e.NoticeOnly
			}
		}
		return c.putEvent(m.ID, e)
	case "unpublish":
		if !admin || !m.Approved {
			return ErrInvalid
		}
		for i, s := range c.Services {
			if s.ID != m.ID {
				continue
			}
			c.Services[i].Published = false
			c.Services[i].ShareHistory = false
			for j, site := range c.Sites {
				for k, x := range site.Listings {
					if x.ServiceID == s.ID {
						c.Sites[j].Listings = append(site.Listings[:k], site.Listings[k+1:]...)
						break
					}
				}
			}
			return nil
		}
	case "alerts":
		var x struct{ Enabled bool }
		if !admin || !m.Approved || parse(&x) != nil {
			return ErrInvalid
		}
		if m.ID == "default" {
			c.DefaultAlerts = x.Enabled
			return nil
		}
		for i, s := range c.Sites {
			if s.ID == m.ID {
				c.Sites[i].Alerts = x.Enabled
				return nil
			}
		}
	case "timing":
		var input struct{ IntervalSeconds, FailureThreshold *int }
		if !admin || parse(&input) != nil || input.IntervalSeconds == nil || input.FailureThreshold == nil {
			return ErrInvalid
		}
		policy := Timing{*input.IntervalSeconds, *input.FailureThreshold}
		if !policy.Valid() {
			return ErrInvalid
		}
		for i := range c.Services {
			if c.Services[i].ID == m.ID {
				c.Services[i].Timing = policy
				return nil
			}
		}
		return ErrInvalid
	case "monitor":
		var x struct{ Paused bool }
		if parse(&x) != nil {
			return ErrInvalid
		}
		for i := range c.Services {
			if c.Services[i].ID == m.ID {
				c.Services[i].Paused = x.Paused
				return nil
			}
		}
	case "grant":
		var g Grant
		if parse(&g) != nil || issuer == "" {
			return ErrInvalid
		}
		g.Issuer = issuer
		return replace(&c.Grants, m.ID, g, func(g Grant) string { return g.ID })
	case "revoke":
		for i, g := range c.Grants {
			if g.ID == m.ID {
				c.Grants = append(c.Grants[:i], c.Grants[i+1:]...)
				return nil
			}
		}
	case "site":
		var p Site
		if parse(&p) != nil || !m.Approved || p.Alerts || p.Theme.Image != "" || p.Theme.Logo != "" || p.Theme.Favicon != "" {
			return ErrInvalid
		}
		for _, old := range c.Sites {
			if old.ID == m.ID {
				p.Alerts = old.Alerts
				p.Theme = old.Theme
				p.Notice = old.Notice
				break
			}
		}
		return replace(&c.Sites, m.ID, p, func(p Site) string { return p.ID })
	case "presentation":
		var x struct {
			Theme  Theme
			Notice string
		}
		if !m.Approved || parse(&x) != nil || len(x.Notice) > 2000 {
			return ErrInvalid
		}
		var dest *Theme
		var notice *string
		if m.ID == "default" {
			dest, notice = &c.Status, &c.DefaultNotice
		} else {
			for i := range c.Sites {
				if c.Sites[i].ID == m.ID {
					dest, notice = &c.Sites[i].Theme, &c.Sites[i].Notice
				}
			}
		}
		if dest == nil || prepareImage(&x.Theme, *dest) != nil {
			return ErrInvalid
		}
		*dest, *notice = x.Theme, x.Notice
		return nil
	default:
		if admin {
			return c.apply(m)
		}
	}
	return ErrInvalid
}
