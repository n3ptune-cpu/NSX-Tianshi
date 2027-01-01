package main

import (
	"bytes"
	"flag"
	"fmt"
	"strings"
	"testing"
	"tianshi/internal/testpg"
	"tianshi/store"
)

var bin = flag.String("pgbin", "", "disposable PostgreSQL 17 tools")

func fixture() []byte {
	var rows []string
	add := func(id, name, kind, page, group, parents, flags string) {
		rows = append(rows, fmt.Sprintf(`{"id":"%s","name":"%s","kind":"%s","page":"%s","group":"%s","parents":%s,"flags":%s,"interval":"60","retries":"2","retry_interval":"60","timeout":"48","paused":true,"published":false,"approved":false}`, id, name, kind, page, group, parents, flags))
	}
	add("1", "North", "group", "0", "0", "[]", "[]")
	add("2", "South", "group", "0", "0", "[]", "[]")
	add("3", "Edge", "group", "5", "7", `["1"]`, "[]")
	add("4", "Web", "http", "5", "7", `["3","1"]`, `["Confirm status codes and redirects"]`)
	add("5", "Web", "ping", "6", "8", `["2"]`, "[]")
	add("6", "Private", "port", "0", "0", `["1"]`, "[]")
	add("7", "Old", "http", "5", "7", `["1"]`, `["TLS checks disabled"]`)
	add("8", "Retired", "port", "5", "7", `["1"]`, "[]")
	return []byte(`{"format":"tianshi-kuma-review-v1","pages":[{"id":"5","name":"North","enabled":false,"alerts":false},{"id":"6","name":"South","enabled":false,"alerts":false}],"display_groups":[{"id":"7","page":"5","name":"Core"},{"id":"8","page":"6","name":"Servers"}],"entries":[` + strings.Join(rows, ",") + `]}`)
}

func TestScopedPlan(t *testing.T) {
	raw := fixture()
	c, counts, err := merge(store.Config{}, raw, "5:1,6:2", "8")
	if err != nil || counts != (summary{2, 2, 3, 2}) || len(c.Grants) != 0 || c.HomeGroups[0].Name != "North / Edge" {
		t.Fatal(counts, err)
	}
	for _, g := range c.HomeGroups {
		if !g.Hidden {
			t.Fatal(g)
		}
	}
	for _, s := range c.Services {
		if s.ID == "kuma-check-4" && (s.KumaKind != "http" || s.KumaSite != "kuma-page-5") || s.ID == "kuma-check-5" && (s.KumaKind != "ping" || s.KumaSite != "kuma-page-6") {
			t.Fatal("lost original check ownership")
		}
		if s.ShowHome || !s.Paused || s.Published || s.PublicLabel != "" || s.URL != "https://unconfigured.invalid/" || s.Timing != (store.Timing{IntervalSeconds: 60, FailureThreshold: 3}) {
			t.Fatal(s)
		}
	}
	for _, p := range c.Sites {
		if p.Enabled || p.Alerts || len(p.Listings) != 0 {
			t.Fatal(p)
		}
	}
	if _, _, err = merge(c, raw, "5:1,6:2", "8"); err == nil {
		t.Fatal("duplicate import")
	}
	for _, pair := range [][2]string{{`"paused":true`, `"paused":false`}, {`"published":false,`, ""}, {`"enabled":false`, `"enabled":true`}, {`"alerts":false`, `"alerts":true`}, {`"approved":false`, `"approved":true`}, {`["3","1"]`, `["3","2"]`}, {`["3","1"]`, `["2"]`}, {`"group":"7"`, `"group":"8"`}, {`"timeout":"48"`, `"url":"https://unexpected.invalid"`}} {
		modified := strings.Replace(string(raw), pair[0], pair[1], 1)
		if _, _, err = merge(store.Config{}, []byte(modified), "5:1,6:2", "8"); err == nil {
			t.Fatal(pair)
		}
	}
	for _, scope := range []string{"5:2,6:1", "5:1", "5:1,6:1", "5:3,6:2"} {
		if _, _, err = merge(store.Config{}, raw, scope, "8"); err == nil {
			t.Fatal(scope)
		}
	}
}

func TestStagePostgres(t *testing.T) {
	if *bin == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	cluster := testpg.New(t, *bin)
	ctx := t.Context()
	db, err := store.Open(ctx, cluster.Dir, cluster.User, "postgres")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	execute := func(token string) error { out.Reset(); return stage(ctx, db, fixture(), "5:1,6:2", "8", token, &out) }
	if err = execute(""); err != nil {
		t.Fatal(err)
	}
	fields := strings.Fields(out.String())
	token := fields[len(fields)-1]
	if _, rev, err := db.Load(ctx); err != nil || rev != 0 {
		t.Fatal("dry run wrote config")
	}
	if err = db.Save(ctx, store.Config{DefaultNotice: "keep"}, 0, "owner"); err != nil {
		t.Fatal(err)
	}
	if execute(token) == nil {
		t.Fatal("accepted stale approval")
	}
	if err = execute(""); err != nil {
		t.Fatal(err)
	}
	fields = strings.Fields(out.String())
	if err = execute(fields[len(fields)-1]); err != nil {
		t.Fatal(err)
	}
	c, rev, err := db.Load(ctx)
	if err != nil || rev != 2 || c.DefaultNotice != "keep" || len(c.Services) != 2 || len(c.Sites) != 2 {
		t.Fatal("unexpected saved draft", err)
	}
}
