package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"tianshi/internal/membership"
	"time"
)

type change struct {
	Approved bool
	Revision *int64
	Kind     string
	ID       string
	Value    json.RawMessage
}

func decodeOne(r io.Reader, dst any) error {
	d := json.NewDecoder(r)
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return ErrInvalid
	}
	return nil
}
func replace[T any](items *[]T, id string, value T, getID func(T) string) error {
	if !identifier.MatchString(id) || id != getID(value) {
		return ErrInvalid
	}
	for i, item := range *items {
		if getID(item) == id {
			(*items)[i] = value
			return nil
		}
	}
	*items = append(*items, value)
	return nil
}
func (c *Config) apply(m change) error {
	if len(m.Value) == 0 || m.Value[0] != '{' {
		return ErrInvalid
	}
	parse := func(x any) error { return decodeOne(bytes.NewReader(m.Value), x) }
	switch m.Kind {
	case "home-action", "status-action":
		var x struct{ Action, Service string }
		if parse(&x) != nil || (m.Kind == "status-action" && x.Action == "move" && !m.Approved) {
			return ErrInvalid
		}
		return c.groupAction(m.ID, m.Kind, x.Action, x.Service)
	case "service":
		var x Service
		if parse(&x) != nil || x.PageCheck != nil || (x.Published && !m.Approved) || (x.ShareHistory && !x.Published) {
			return ErrInvalid
		}
		icon, err := normalizeIcon(x.Icon)
		if err != nil {
			return err
		}
		x.Icon = icon
		x.KumaSite, x.KumaKind = "", ""
		x.Paused = false
		x.Timing = Timing{}
		for _, old := range c.Services {
			if old.ID == x.ID {
				if old.PageCheck != nil {
					return ErrInvalid
				}
				x.Paused = old.Paused
				x.KumaSite, x.KumaKind = old.KumaSite, old.KumaKind
				x.Timing = old.Timing
			}
		}
		return replace(&c.Services, m.ID, x, func(v Service) string { return v.ID })
	case "home-group", "status-group":
		var x Group
		if parse(&x) != nil {
			return ErrInvalid
		}
		groups := &c.HomeGroups
		if m.Kind == "status-group" {
			if !m.Approved {
				return ErrInvalid
			}
			groups = &c.StatusGroups
		}
		return replace(groups, m.ID, x, func(v Group) string { return v.ID })
	case "event":
		var x Event
		if !m.Approved || parse(&x) != nil {
			return ErrInvalid
		}
		return c.putEvent(m.ID, x)
	case "theme":
		var t Theme
		if parse(&t) != nil {
			return ErrInvalid
		}
		var dest *Theme
		switch m.ID {
		case "Home":
			dest = &c.Home
		case "Status":
			dest = &c.Status
		case "SignIn":
			if !m.Approved {
				return ErrInvalid
			}
			dest = &c.SignIn
		case "Management":
			dest = &c.Management
		default:
			return ErrInvalid
		}
		if t.Title != dest.Title && !m.Approved {
			return ErrInvalid
		}
		if m.ID == "Status" && !m.Approved && (t.WallpaperID == "custom" || t.Logo != dest.Logo || t.Favicon != dest.Favicon) {
			return ErrInvalid
		}
		if prepareImage(&t, *dest) != nil {
			return ErrInvalid
		}
		*dest = t
		return nil
	case "widgets":
		if m.ID == "Home" {
			return parse(&c.Widgets)
		}
	}
	return ErrInvalid
}

// Editor is registered only on access.Routes.Editor. The gate supplies actor.
func (s *Store) Editor(w http.ResponseWriter, r *http.Request, actor string) {
	s.Manage(w, r, actor, "", true)
}

func (s *Store) Manage(w http.ResponseWriter, r *http.Request, actor, issuer string, admin bool) {
	s.manage(w, r, actor, issuer, admin, nil)
}

func (s *Store) ManageSession(w http.ResponseWriter, r *http.Request, actor, issuer string, admin bool, generation int64) {
	s.manage(w, r, actor, issuer, admin, &generation)
}

func (s *Store) manage(w http.ResponseWriter, r *http.Request, actor, issuer string, admin bool, generation *int64) {
	if actor == "" {
		http.Error(w, "Forbidden", 403)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var m change
	if r.Method == "POST" {
		if decodeOne(r.Body, &m) != nil || m.Revision == nil || (r.Header.Get("X-Tianshi-Image") == "jpeg" && m.Kind != "theme" && m.Kind != "presentation") {
			http.Error(w, "Invalid change", 400)
			return
		}
	} else if r.Method != "GET" {
		http.Error(w, "Method not allowed", 405)
		return
	}
	c, rev, err := s.Load(ctx)
	if err != nil {
		http.Error(w, "Unavailable", 503)
		return
	}
	if r.Method == "GET" && r.URL.Query().Get("view") == "monitors" {
		if !admin {
			http.Error(w, "Forbidden", 403)
			return
		}
		recent, err := s.RecentChecks(ctx, c)
		if err != nil {
			http.Error(w, "Readings unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		// Keep the readings available even if the limited outbox grant is missing.
		var failed, queued int64
		if err := s.pool.QueryRow(ctx, "SELECT count(attempts) FILTER(WHERE attempts>=$1), count(attempts) FILTER(WHERE attempts<$1) FROM tianshi.outbox", deliveryAttempts).Scan(&failed, &queued); err == nil {
			w.Header().Set("X-Tianshi-Queued", strconv.FormatInt(queued, 10))
			w.Header().Set("X-Tianshi-Exhausted", strconv.FormatInt(failed, 10))
		}
		json.NewEncoder(w).Encode(recent)
		return
	}
	roles := c.groupPermissions(issuer, actor, membership.From(ctx))
	if !admin && generation != nil {
		current, ok := c.groupGeneration(issuer, actor, membership.From(ctx))
		if !ok || current != *generation {
			http.Error(w, "Authentication required", 401)
			return
		}
	}
	if !admin && (len(roles) == 0 || r.Method == "POST" && !c.delegatedChange(m, roles)) {
		http.Error(w, "Forbidden", 403)
		return
	}
	if r.Method == "GET" && r.URL.Query().Get("view") == "page-checks" {
		site := r.URL.Query().Get("site")
		if site == "" || !admin && roles[site] != "editor" {
			http.Error(w, "Forbidden", 403)
			return
		}
		var subset Config
		for _, v := range c.Services {
			if v.PageCheck != nil && v.PageCheck.Site == site {
				subset.Services = append(subset.Services, v)
			}
		}
		recent, err := s.RecentChecks(ctx, subset)
		if err != nil {
			http.Error(w, "Unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(recent)
		return
	}
	if r.Method == "POST" {
		if *m.Revision != rev {
			http.Error(w, "Reload before editing", 409)
			return
		}
		if s.applyManaged(&c, m, issuer, admin, roles) != nil {
			http.Error(w, "Invalid change", 400)
			return
		}
		action := "config.save"
		if m.Kind == "delete-event" {
			action = "event.delete:" + m.ID
		}
		err = s.save(ctx, c, rev, actor, action)
		switch {
		case errors.Is(err, ErrInvalid):
			http.Error(w, "Invalid configuration", 422)
			return
		case errors.Is(err, ErrConflict):
			http.Error(w, "Reload before editing", 409)
			return
		case err != nil:
			http.Error(w, "Save unavailable", 503)
			return
		}
		rev++
	}
	var imports []string
	if admin {
		for _, v := range c.Services {
			if c.convertibleKuma(v) {
				imports = append(imports, v.ID)
			}
		}
	} else {
		c = c.scoped(roles)
	}
	var rules []PageRule
	for _, r := range s.PageRules {
		visible := admin
		for _, p := range c.Sites {
			if p.Zone == r.Zone && len(p.Network) == 0 && roles[p.ID] == "editor" {
				visible = true
			}
		}
		if visible {
			rules = append(rules, r)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		Revision      int64
		Config        Config
		GroupsEnabled bool
		Access        *membership.AdminView `json:"Access,omitempty"`
		Admin         bool
		Roles         map[string]string
		PageRules     []PageRule `json:",omitempty"`
		KumaImports   []string   `json:",omitempty"`
	}{rev, c, admin && membership.From(ctx) != nil, membership.View(ctx), admin, roles, rules, imports})
}
