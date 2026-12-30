package store

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http/httptest"
	"tianshi/internal/membership"

	"tianshi/internal/testpg"

	"strings"
	"testing"
	"time"
)

var bin = flag.String("pgbin", "", "directory containing PostgreSQL binaries for isolated integration tests")

func fixture() Config {
	end := time.Now().UTC().Truncate(time.Second).Add(time.Hour)
	return Config{HomeGroups: []Group{{ID: "infra", Name: "Infrastructure"}}, StatusGroups: []Group{{ID: "core", Name: "Core"}},
		Services: []Service{{ID: "test", Name: "Private host", HomeGroup: "infra", URL: "https://example.invalid", ShowHome: true, PublicLabel: "Example", Published: true, StatusGroup: "core"}},
		Home:     Theme{Accent: "#112233", WallpaperID: "lake"}, Management: Theme{Background: "#446688"}, Status: Theme{Dimming: 75},
		Widgets: Widgets{City: "Example", Weather: true, Proxmox: true},
		Events:  []Event{{ID: "a", Kind: "maintenance", Title: "Test", Message: "Scheduled", ServiceID: "test", Start: end.Add(-time.Hour), End: &end}}}
}
func TestMaintenanceScope(t *testing.T) {
	c := fixture()
	x := Observation{ID: "test", Checked: time.Now()}
	if !maintenance(c, x) {
		t.Fatal("expected maintenance")
	}
	c.Events[0].SiteID = "extra"
	if maintenance(c, x) {
		t.Fatal("site notice silenced global alerts")
	}
	c.Events[0].SiteID = ""
	c.Events[0].NoticeOnly = true
	if maintenance(c, x) {
		t.Fatal("delegated notice silenced global alerts")
	}
}
func TestResponderScope(t *testing.T) {
	c := fixture()
	c.Sites = []Site{{ID: "north", Slug: "north", Theme: Theme{Title: "North"}, Listings: []Listing{{ServiceID: "test", Label: "Web", Group: "Apps"}}}}
	roles := map[string]string{"north": "responder", "default": "viewer"}
	m := change{Kind: "event", ID: "north_event", Approved: true, Value: []byte(`{"ID":"north_event","SiteID":"north","Kind":"incident","Title":"Offline","Message":"Investigating","Start":"2026-12-01T10:00:00Z"}`)}
	if c.applySite(m, "issuer", false, roles) != nil || c.Validate() != nil || len(c.scoped(roles).Events) != 1 {
		t.Fatal("responder")
	}
	if c.delegatedChange(m, map[string]string{"north": "editor"}) {
		t.Fatal("editor escalated")
	}
	for _, bad := range []string{strings.Replace(string(m.Value), "north_event", "a", 1), strings.Replace(string(m.Value), `"north"`, `"default"`, 1), strings.Replace(string(m.Value), `"Kind"`, `"ServiceID":"test","Kind"`, 1)} {
		x := m
		x.Value = []byte(bad)
		if strings.Contains(bad, `"ID":"a"`) {
			x.ID = "a"
		}
		if c.delegatedChange(x, roles) {
			t.Fatal("cross scope", bad)
		}
	}
	remove := change{Kind: "unpublish", ID: "test", Approved: true}
	if c.applySite(remove, "issuer", false, roles) == nil || c.applySite(remove, "issuer", true, nil) != nil || c.Services[0].Published || len(c.Sites[0].Listings) != 0 || len(c.Events) != 2 || c.Validate() != nil {
		t.Fatal("global unpublish")
	}
}

func TestUnpublishWithEvent(t *testing.T) {
	c := fixture()
	c.Services[0].Published = false
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	c.Events[0].ServiceID = "missing"
	if c.Validate() == nil {
		t.Fatal("accepted event with missing service")
	}
}
func TestValidate(t *testing.T) {
	c := fixture()
	if c.Validate() != nil {
		t.Fatal("valid sample")
	}
	for _, bad := range []func(*Config){
		func(c *Config) { c.Services[0].PublicLabel = "" },
		func(c *Config) { c.Services[0].URL = "https://name:secret@example.invalid" },
		func(c *Config) { c.Services[0].URL = "javascript:alert(0)" },
		func(c *Config) { c.Services[0].HomeGroup = "missing" },
		func(c *Config) { c.HomeGroups = append(c.HomeGroups, c.HomeGroups[0]) },
		func(c *Config) { c.Events[0].End = nil },
		func(c *Config) { c.Home.Background = "url(test)" },
	} {
		c := fixture()
		bad(&c)
		if c.Validate() == nil {
			t.Error("invalid sample")
		}
	}
	if _, err := Open(context.Background(), "localhost", "test", "test"); !errors.Is(err, ErrInvalid) {
		t.Error("accepted network host")
	}
}
func TestPostgres(t *testing.T) {
	if *bin == "" {
		t.Skip("use -args -pgbin /path/to/bin")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cluster := testpg.New(t, *bin)
	open := func() *Store {
		s, e := Open(ctx, cluster.Dir, cluster.User, "postgres")
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	var err error
	s := open()
	defer func() { s.Close() }()
	for range 2 {
		if e := s.Migrate(ctx); e != nil {
			t.Fatal(e)
		}
	}
	var tcp string
	if e := s.pool.QueryRow(ctx, "show listen_addresses").Scan(&tcp); e != nil || tcp != "" {
		t.Fatal("TCP enabled", e)
	}
	c := fixture()
	if err = s.Save(ctx, c, 0, "owner"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s = open()
	got, rev, e := s.Load(ctx)
	if e != nil || rev != 1 || got.Home != c.Home || got.Widgets != c.Widgets || got.Services[0] != c.Services[0] || !got.Events[0].End.Equal(*c.Events[0].End) {
		t.Fatal("persistence", e)
	}
	result := make(chan error, 2)
	for range 2 {
		go func() { result <- s.Save(ctx, c, 1, "owner") }()
	}
	a, b := <-result, <-result
	if !(a == nil && errors.Is(b, ErrConflict) || b == nil && errors.Is(a, ErrConflict)) {
		t.Fatal(a, b)
	}
	if _, err = s.pool.Exec(ctx, "ALTER TABLE tianshi.audit ADD CONSTRAINT stop_test CHECK(revision<3)"); err != nil {
		t.Fatal(err)
	}
	if s.Save(ctx, c, 2, "owner") == nil {
		t.Fatal("save should fail")
	}
	_, rev, err = s.Load(ctx)
	if err != nil || rev != 2 {
		t.Fatal("failed rollback", rev, err)
	}
	var count int
	if err = s.pool.QueryRow(ctx, "SELECT count(*) FROM tianshi.audit WHERE actor='owner'").Scan(&count); err != nil || count != 2 {
		t.Fatal(count, err)
	}

	if _, err = s.pool.Exec(ctx, "ALTER TABLE tianshi.audit DROP CONSTRAINT stop_test"); err != nil {
		t.Fatal(err)
	}
	send := func(body string, status int) {
		t.Helper()
		r := httptest.NewRequest("POST", "/api/manage/config", strings.NewReader(body))
		w := httptest.NewRecorder()
		s.Editor(w, r, "verified-subject")
		if w.Code != status {
			t.Fatalf("expected %d got %d: %s", status, w.Code, w.Body.String())
		}
	}
	send(`{"Revision":2,"Kind":"home-group","ID":"g2","Value":{"ID":"g2","Name":"Storage"},"Actor":"forged"}`, 400)
	send(`{"Revision":2,"Kind":"home-group","ID":"g2","Value":{"ID":"g2","Name":"Storage"}}`, 200)
	send(`{"Revision":2,"Kind":"home-group","ID":"g2","Value":{"ID":"g2","Name":"Old"}}`, 409)
	send(`{"Revision":3,"Kind":"service","ID":"s2","Value":{"ID":"s2","Name":"Sample","HomeGroup":"g2","URL":"javascript:1"}}`, 422)
	send(`{"Revision":3,"Kind":"service","ID":"s2","Value":{"ID":"s2","Name":"Sample","HomeGroup":"g2","ShowHome":true,"URL":"https://storage.invalid"}}`, 200)
	send(`{"Revision":4,"Kind":"theme","ID":"Status","Value":{"Accent":"#123456"}}`, 200)
	send(`{"Revision":5,"Kind":"widgets","ID":"Home","Value":{"Compact":true}}`, 200)
	send(`{"Revision":6,"Kind":"event","ID":"evt","Value":{"ID":"evt","Kind":"incident","Title":"Outage","Message":"Investigating","Start":"2026-12-27T09:00:00Z"}}`, 400)
	send(`{"Revision":6,"Approved":true,"Kind":"event","ID":"evt","Value":{"ID":"evt","Kind":"incident","Title":"Outage","Message":"Investigating","Start":"2026-12-27T09:00:00Z"}}`, 200)
	s.Close()
	s = open()
	got, rev, e = s.Load(ctx)
	if e != nil || rev != 7 || len(directory(got)) != 2 || got.Status.Accent != "#123456" || !got.Widgets.Compact || len(got.Events) != 2 || got.Services[1].Published {
		t.Fatal("editor persistence", e)
	}
	if err = s.pool.QueryRow(ctx, "SELECT count(*) FROM tianshi.audit WHERE actor='verified-subject'").Scan(&count); err != nil || count != 5 {
		t.Fatal("invalid editor audit")
	}

	now := time.Now().UTC()
	got.Events = nil
	samples := []Observation{
		{"test", now.Add(-time.Minute), "down", 50},
		{"test", now, "up", 10},
	}
	for range 2 {
		if err := s.Record(ctx, got, samples, now); err != nil {
			t.Fatal(err)
		}
	}
	hist, err := s.Histories(ctx, now)
	if err != nil || len(hist["test"].Days) != 30 || hist["test"].Days[29] < 0 {
		t.Fatal("history unavailable", err)
	}
	var sent []bool
	for range 3 {
		_, err := s.Deliver(ctx, func(_ context.Context, a Alert) error {
			sent = append(sent, a.Down)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(sent) != 2 || !sent[0] || sent[1] {
		t.Fatal("incorrect alert sequence", sent)
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO tianshi.outbox(service,sampled,down) VALUES
	('retry',now()-interval '10 minutes',true),('retry',now()-interval '9 minutes',false),
	('sample',now()-interval '25 hours',true)`); err != nil {
		t.Fatal(err)
	}
	// Advance only the retry deadline. The recovery must stay blocked for every failed claim.
	for i, seconds := range []int{30, 60, 120, 240, 480, 900, 900} {
		claimed, err := s.Deliver(ctx, func(_ context.Context, a Alert) error {
			if a.Service != "retry" || !a.Down {
				t.Fatal("out-of-order retry", a)
			}
			return ErrInvalid
		})
		if !claimed || err != ErrInvalid {
			t.Fatal("failure lost", i, err)
		}
		var ok bool
		if err := s.pool.QueryRow(ctx, `SELECT attempts=$1 AND abs(extract(epoch from retry_at-now())-$2)<5 FROM tianshi.outbox WHERE service='retry' AND down`, i+1, seconds).Scan(&ok); err != nil || !ok {
			t.Fatal("retry backoff", i, err)
		}
		if claimed, err := s.Deliver(ctx, nil); err != nil || claimed {
			t.Fatal("recovery bypassed outage", err)
		}
		if _, err := s.pool.Exec(ctx, "UPDATE tianshi.outbox SET retry_at=now() WHERE service='retry' AND down"); err != nil {
			t.Fatal(err)
		}
	}
	for _, down := range []bool{true, false} {
		claimed, err := s.Deliver(ctx, func(_ context.Context, a Alert) error {
			if a.Service != "retry" || a.Down != down {
				t.Fatal("delivery order", a)
			}
			return nil
		})
		if !claimed || err != nil {
			t.Fatal("retry failed", err)
		}
	}
	var expired int
	if err := s.pool.QueryRow(ctx, "SELECT attempts FROM tianshi.outbox WHERE service='sample'").Scan(&expired); err != nil || expired != deliveryAttempts {
		t.Fatal("expired alert", expired, err)
	}
	report := httptest.NewRecorder()
	s.Manage(report, httptest.NewRequest("GET", "/api/manage/config?view=monitors", nil), "owner", "issuer", true)
	if report.Code != 200 || report.Header().Get("X-Tianshi-Exhausted") != "1" {
		t.Fatal("missing failed deliveries", report.Code)
	}
	got.Sites = []Site{
		{ID: "one", Slug: "studio", Theme: Theme{Title: "Studio"}, Listings: []Listing{{ServiceID: "test", Label: "Public", Group: "Group"}}},
		{ID: "two", Slug: "other", Theme: Theme{Title: "Other"}},
	}
	got.Grants = []Grant{
		{ID: "team", Group: true, Issuer: "issuer", Subject: "editors", Role: "editor", SiteID: "one"},
		{ID: "a", Issuer: "issuer", Subject: "guest", Role: "editor", SiteID: "one"},
		{ID: "b", Issuer: "issuer", Subject: "reader", Role: "viewer", SiteID: "one"},
	}
	if err := s.Save(ctx, got, rev, "owner"); err != nil {
		t.Fatal(err)
	}
	request := func(actor, method, query, body string, want int) {
		t.Helper()
		r := httptest.NewRequest(method, "/api/manage/config"+query, strings.NewReader(body))
		w := httptest.NewRecorder()
		s.Manage(w, r, actor, "issuer", false)
		if w.Code != want {
			t.Fatalf("got %d expected %d", w.Code, want)
		}
		if want == 200 {
			for _, secret := range []string{"Other", "Private host", "example.invalid", "ServiceID", "reader", "Infrastructure"} {
				if strings.Contains(w.Body.String(), secret) {
					t.Fatalf("exposed %s", secret)
				}
			}
		}
	}
	body := `{"Revision":8,"Approved":true,"Kind":"presentation","ID":"one","Value":{"Theme":{"Title":"Updated"},"Notice":"Planned work"}}`
	groupCtx := membership.With(ctx, membership.Groups{"editors": true})
	generation, allowed := s.Delegation(groupCtx, "issuer", "group-user")
	if !allowed {
		t.Fatal("group delegation denied")
	}
	if _, allowed := s.Delegation(ctx, "issuer", "editors"); allowed {
		t.Fatal("group treated as subject")
	}
	for _, check := range []struct {
		method, payload string
		want            int
	}{{"GET", "", 200}, {"POST", strings.Replace(body, "one", "two", 1), 403}} {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(check.method, "/api/manage/config", strings.NewReader(check.payload)).WithContext(groupCtx)
		s.ManageSession(rr, req, "group-user", "issuer", false, generation)
		if rr.Code != check.want || strings.Contains(rr.Body.String(), "Private host") {
			t.Fatal("group scope", rr.Code)
		}
	}
	request("guest", "GET", "", "", 200)
	request("guest", "GET", "?view=monitors", "", 403)
	request("reader", "POST", "", body, 403)
	request("guest", "POST", "", strings.Replace(body, "one", "two", 1), 403)
	request("guest", "POST", "", strings.Replace(body, "presentation", "grant", 1), 403)
	request("guest", "POST", "", body, 200)
	got, rev, err = s.Load(ctx)
	if err != nil || rev != 9 || got.Sites[0].Theme.Title != "Updated" || got.Sites[1].Theme.Title != "Other" || len(got.Sites[0].Listings) != 1 {
		t.Fatal("page isolation", err)
	}
	send(`{"Revision":9,"Kind":"revoke","ID":"a","Value":{}}`, 200)
	request("guest", "GET", "", "", 403)
	got, rev, err = s.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got.DefaultAlerts = true
	got.Sites[0].Enabled = true
	got.Sites[0].Alerts = true
	got.Sites[0].Listings[0].Label = "Public API"
	got.Sites[1].Alerts = true
	got.Sites[1].Listings = []Listing{{ServiceID: "test", Label: "Not published", Group: "Apps"}}
	if err = s.Save(ctx, got, rev, "owner"); err != nil {
		t.Fatal(err)
	}
	stamp := now.Add(time.Second)
	if err = s.Record(ctx, got, []Observation{{"test", stamp, "down", 25}}, stamp); err != nil {
		t.Fatal(err)
	}
	calls := map[string]int{}
	sink := func(id, label string) func(context.Context, Alert) error {
		return func(_ context.Context, a Alert) error {
			if id == "private" && a.PrivateName != got.Services[0].Name || id != "private" && a.PrivateName != "" {
				t.Fatal("incorrect private name", id)
			}
			if a.Service != label || !a.Down {
				t.Fatal("wrong public route", id, a)
			}
			calls[id]++
			if id == "one" {
				return ErrInvalid
			}
			return nil
		}
	}
	pages := map[string]func(context.Context, Alert) error{"one": sink("one", "Public API"), "default": sink("default", got.Services[0].PublicLabel)}
	for range 4 {
		_, err = s.DeliverRouted(ctx, sink("private", "test"), pages)
		if err != nil && err != ErrInvalid {
			t.Fatal(err)
		}
	}
	if calls["private"] != 1 || calls["one"] != 1 || calls["default"] != 1 {
		t.Fatal("delivery isolation", calls)
	}
	got.Sites[0].Enabled = false
	if err = s.Save(ctx, got, rev+1, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.pool.Exec(ctx, "UPDATE tianshi.outbox SET retry_at=now() WHERE route='one'"); err != nil {
		t.Fatal(err)
	}
	if claimed, err := s.DeliverRouted(ctx, nil, pages); err != nil || !claimed || calls["one"] != 1 {
		t.Fatal("disabled page delivery", err)
	}

	if _, err = s.pool.Exec(ctx, "INSERT INTO tianshi.outbox(service,sampled,down) VALUES('limited',now(),true)"); err != nil {
		t.Fatal(err)
	}
	slow := func(context.Context, Alert) error { return &RateLimit{Delay: time.Minute} }
	if ok, e := s.Deliver(ctx, slow); !ok || e != nil {
		t.Fatal("limit", e)
	}
	var delayed bool
	if err = s.pool.QueryRow(ctx, "SELECT attempts=0 AND retry_at>now() FROM tianshi.outbox WHERE service='limited'").Scan(&delayed); err != nil || !delayed {
		t.Fatal("retry budget", err)
	}
	if _, err = s.pool.Exec(ctx, "INSERT INTO tianshi.outbox(service,sampled,down) VALUES('new',now(),true)"); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.Deliver(ctx, slow); ok || e != nil {
		t.Fatal("cooldown ignored", e)
	}
	cfg, revision, err := s.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	empty, err := s.homeUptime(ctx, stamp)
	if err != nil || empty.Down != 0 || empty.Uptime != nil {
		t.Fatal("unexpected Home exposure", empty, err)
	}
	cfg.Services[0].HomeUptime = true
	if err = s.Save(ctx, cfg, revision, "owner"); err != nil {
		t.Fatal(err)
	}
	summary, err := s.homeUptime(ctx, stamp)
	if err != nil || summary.Down != 1 || len(summary.Outages) != 1 || summary.Outages[0] != cfg.Services[0].Name || summary.Uptime == nil || *summary.Uptime < 33 || *summary.Uptime > 34 {
		t.Fatal("Home outage", summary, err)
	}
	stale, err := s.homeUptime(ctx, stamp.Add(91*time.Second))
	if err != nil || stale.Unknown != 1 || stale.Down != 0 || len(stale.Outages) != 0 {
		t.Fatal("stale Home outage", stale, err)
	}
	timingJSON := fmt.Sprintf(`{"Revision":%d,"Kind":"timing","ID":"%s","Value":{"IntervalSeconds":60,"FailureThreshold":3}}`, revision+1, cfg.Services[0].ID)
	send(timingJSON, 200)
	send(timingJSON, 409)
	saved, _, err := s.Load(ctx)
	if err != nil || saved.Services[0].Timing != (Timing{60, 3}) {
		t.Fatal("timing round trip", err)
	}
	exercisePageChecks(t, ctx, s, request)
	rehearseStorage(t, ctx, s, cluster.Dir, cluster.User, cluster.Run)
}
