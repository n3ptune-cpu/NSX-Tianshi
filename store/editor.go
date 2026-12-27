package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

type change struct {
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
	case "service":
		var x Service
		if parse(&x) != nil {
			return ErrInvalid
		}
		return replace(&c.Services, m.ID, x, func(v Service) string { return v.ID })
	case "home-group", "status-group":
		var x Group
		if parse(&x) != nil {
			return ErrInvalid
		}
		groups := &c.HomeGroups
		if m.Kind == "status-group" {
			groups = &c.StatusGroups
		}
		return replace(groups, m.ID, x, func(v Group) string { return v.ID })
	case "event":
		var x Event
		if parse(&x) != nil {
			return ErrInvalid
		}
		return replace(&c.Events, m.ID, x, func(v Event) string { return v.ID })
	case "theme":
		switch m.ID {
		case "Home":
			return parse(&c.Home)
		case "Status":
			return parse(&c.Status)
		case "Management":
			return parse(&c.Management)
		}
	case "widgets":
		if m.ID == "Home" {
			return parse(&c.Widgets)
		}
	}
	return ErrInvalid
}

// Editor is registered only on access.Routes.Editor. The gate supplies actor.
func (s *Store) Editor(w http.ResponseWriter, r *http.Request, actor string) {
	if actor == "" {
		http.Error(w, "Forbidden", 403)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var m change
	if r.Method == "POST" {
		if decodeOne(r.Body, &m) != nil || m.Revision == nil {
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
	if r.Method == "POST" {
		if *m.Revision != rev {
			http.Error(w, "Reload before editing", 409)
			return
		}
		if c.apply(m) != nil {
			http.Error(w, "Invalid change", 400)
			return
		}
		err = s.Save(ctx, c, rev, actor)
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
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		Revision int64
		Config   Config
	}{rev, c})
}
