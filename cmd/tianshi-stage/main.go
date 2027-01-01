// Command tianshi-stage prepares disabled records in the dedicated staging database.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"tianshi/store"
)

type entry struct {
	ID, Name, Kind, Page, Group, Interval, Retries, Timeout string
	RetryInterval                                           string `json:"retry_interval"`
	Parents, Flags                                          []string
	Paused, Published, Approved                             *bool
}
type draft struct {
	Format string
	Pages  []struct {
		ID, Name        string
		Enabled, Alerts *bool
	}
	DisplayGroups []struct{ ID, Page, Name string } `json:"display_groups"`
	Entries       []entry
}

var idPattern = regexp.MustCompile("^[1-9][0-9]{0,15}$")

func off(b *bool) bool { return b != nil && !*b }

type summary struct{ Pages, Checks, Held, Groups int }

func merge(base store.Config, raw []byte, scope, hold string) (store.Config, summary, error) {
	var d draft
	var counts summary
	reject := func() (store.Config, summary, error) { return store.Config{}, summary{}, store.ErrInvalid }
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&d) != nil || dec.Decode(new(any)) != io.EOF || d.Format != "tianshi-kuma-review-v1" || len(d.Pages) == 0 || len(d.Entries) > 1024 {
		return reject()
	}
	owners := map[string]string{}
	roots := map[string]bool{}
	for _, pair := range strings.Split(scope, ",") {
		page, root, ok := strings.Cut(pair, ":")
		if !ok || !idPattern.MatchString(page) || !idPattern.MatchString(root) || owners[page] != "" || roots[root] {
			return reject()
		}
		owners[page] = root
		roots[root] = true
	}
	if len(owners) != len(d.Pages) {
		return reject()
	}
	// Never mutate slices shared with the original snapshot, even on rejection.
	base.Sites = slices.Clone(base.Sites)
	base.HomeGroups = slices.Clone(base.HomeGroups)
	base.Services = slices.Clone(base.Services)
	seenPages := map[string]bool{}
	for _, p := range d.Pages {
		if !off(p.Enabled) || !off(p.Alerts) || owners[p.ID] == "" || seenPages[p.ID] {
			return reject()
		}
		seenPages[p.ID] = true
		id := "kuma-page-" + p.ID
		base.Sites = append(base.Sites, store.Site{ID: id, Slug: id, Theme: store.Theme{Title: p.Name}})
		counts.Pages++
	}
	display := map[string]string{}
	for _, g := range d.DisplayGroups {
		if !seenPages[g.Page] || !idPattern.MatchString(g.ID) || display[g.ID] != "" {
			return reject()
		}
		display[g.ID] = g.Page
	}
	index := map[string]entry{}
	for _, e := range d.Entries {
		if !idPattern.MatchString(e.ID) || index[e.ID].ID != "" || !off(e.Published) || !off(e.Approved) || e.Paused == nil || !*e.Paused {
			return reject()
		}
		if e.Page == "0" {
			if e.Group != "0" {
				return reject()
			}
		} else if !seenPages[e.Page] || display[e.Group] != e.Page {
			return reject()
		}
		index[e.ID] = e
	}
	for root := range roots {
		if r := index[root]; r.Kind != "group" || len(r.Parents) != 0 {
			return reject()
		}
	}
	excluded := map[string]bool{}
	if hold != "" {
		for _, id := range strings.Split(hold, ",") {
			if index[id].ID == "" || index[id].Kind == "group" || excluded[id] {
				return reject()
			}
			excluded[id] = true
		}
	}
	groups := map[string]bool{}
	for _, e := range d.Entries {
		root := e.ID
		trail := []string{}
		for i, parent := range e.Parents {
			g := index[parent]
			if g.Kind != "group" || !slices.Equal(g.Parents, e.Parents[i+1:]) {
				return reject()
			}
			root = parent
			trail = append(trail, g.Name)
		}
		if !roots[root] || e.Page != "0" && owners[e.Page] != root {
			return reject()
		}
		if e.Kind == "group" {
			continue
		}
		// No unassigned checks, unrecognized semantics or weak TLS exceptions.
		if excluded[e.ID] || e.Page == "0" || !slices.Contains([]string{"ping", "port", "http", "dns"}, e.Kind) {
			counts.Held++
			continue
		}
		held := false
		for _, f := range e.Flags {
			if f != "Confirm status codes and redirects" && f != "DNS A needs A-record support" {
				held = true
			}
		}
		cadence, err := strconv.Atoi(e.Interval)
		retries, err2 := strconv.Atoi(e.Retries)
		if held || err != nil || err2 != nil || cadence != 30 && cadence != 60 || retries < 0 || retries > 4 || retries > 0 && e.RetryInterval != e.Interval {
			counts.Held++
			continue
		}
		if len(e.Parents) == 0 {
			return reject()
		}
		group := "kuma-group-" + e.Parents[0]
		if !groups[group] {
			slices.Reverse(trail)
			base.HomeGroups = append(base.HomeGroups, store.Group{ID: group, Name: strings.Join(trail, " / "), Hidden: true})
			groups[group] = true
			counts.Groups++
		}
		base.Services = append(base.Services, store.Service{ID: "kuma-check-" + e.ID, Name: e.Name, KumaSite: "kuma-page-" + e.Page, KumaKind: e.Kind, Paused: true, HomeGroup: group, URL: "https://unconfigured.invalid/", Timing: store.Timing{IntervalSeconds: cadence, FailureThreshold: retries + 1}})
		counts.Checks++
	}
	if counts.Checks == 0 || len(base.Services) > 256 || base.Validate() != nil {
		return reject()
	}
	return base, counts, nil
}

func run() error {
	scope := flag.String("scope", "", "comma separated page:root pairs")
	hold := flag.String("hold", "", "comma separated source check IDs to omit")
	apply := flag.String("apply", "", "exact approval from the staging dry run")
	flag.Parse()
	if flag.NArg() != 0 {
		return store.ErrInvalid
	}
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, 4<<20+1))
	if err != nil || len(raw) > 4<<20 {
		return store.ErrInvalid
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := store.Open(ctx, "/run/postgresql", "tianshi-core", "tianshi_staging")
	if err != nil {
		return err
	}
	defer db.Close()
	return stage(ctx, db, raw, *scope, *hold, *apply, os.Stdout)
}

func stage(ctx context.Context, db *store.Store, raw []byte, scope, hold, apply string, out io.Writer) error {
	base, revision, err := db.Load(ctx)
	if err != nil {
		return err
	}
	next, counts, err := merge(base, raw, scope, hold)
	if err != nil {
		return err
	}
	doc, err := json.Marshal(next)
	if err != nil || len(doc) > 4<<20 {
		return store.ErrInvalid
	}
	approval := fmt.Sprintf("%d-%x", revision, sha256.Sum256(doc))
	fmt.Fprintf(out, "Disabled pages %d, hidden groups %d, paused checks %d, held %d\n", counts.Pages, counts.Groups, counts.Checks, counts.Held)
	if apply == "" {
		fmt.Fprintln(out, "Dry run only. Approval:", approval)
		return nil
	}
	if apply != approval {
		return store.ErrConflict
	}
	if err = db.Save(ctx, next, revision, "staging-kuma-import"); err != nil {
		return err
	}
	fmt.Fprintln(out, "Saved staging revision", revision+1)
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Staging import stopped. Check input, scope, revision and peer access.")
		os.Exit(1)
	}
}
