package snapshot

import (
	"encoding/json"
	"strings"
	"testing"
	"tianshi/store"
	"time"
)

func TestFeedPrivacy(t *testing.T) {
	now := time.Now().UTC()
	c := store.Config{
		HomeGroups:   []store.Group{{ID: "home", Name: "PRIVATE Home"}},
		StatusGroups: []store.Group{{ID: "show", Name: "Platform"}, {ID: "hide", Name: "PRIVATE Group", Hidden: true}},
		Services: []store.Service{
			{ID: "one", HomeGroup: "home", Name: "PRIVATE hostname", URL: "https://PRIVATE.invalid", Published: true, StatusGroup: "show", PublicLabel: "Files"},
			{ID: "two", HomeGroup: "home", Name: "Internal", URL: "https://PRIVATE.invalid", Published: true, StatusGroup: "hide", PublicLabel: "PRIVATE Files"},
			{ID: "three", HomeGroup: "home", Name: "PRIVATE DNS", URL: "https://PRIVATE.invalid"}},
		Events: []store.Event{
			{ID: "e1", Kind: "incident", Start: now, Title: "File delay", Message: "Investigating", ServiceID: "one"},
			{ID: "e2", Kind: "incident", Start: now, Title: "PRIVATE event", Message: "Internal", ServiceID: "two"}},
		Home: store.Theme{Logo: "png:PRIVATEhome"}, Management: store.Theme{Favicon: "png:PRIVATEadmin"}, SignIn: store.Theme{Logo: "png:PRIVATElogin"},
		Widgets: store.Widgets{City: "PRIVATE city"}, Status: store.Theme{Logo: "png:public", Position: "top", WallpaperID: "PRIVATE_file", Accent: "#abc123"}}
	results := map[string]Monitor{"one": {Checked: now, State: "up", Target: "PRIVATE host", Diagnostic: "PRIVATE error"}}
	raw, e := BuildFeed(c, results, now, time.Minute)
	if e != nil || strings.Contains(string(raw), "PRIVATE") {
		t.Fatal("unsafe projection", e)
	}
	var out publicFeed
	if json.Unmarshal(raw, &out) != nil || len(out.Services) != 1 || out.Services[0].State != "up" || len(out.Events) != 1 || out.Events[0].Scope != "Files" || out.Theme.Logo != "png:public" || out.Theme.Position != "top" || out.Theme.Accent != "#abc123" {
		t.Fatal(string(raw))
	}
	raw, e = BuildFeed(c, results, now.Add(time.Minute), time.Minute)
	if e != nil || !strings.Contains(string(raw), "unknown") {
		t.Fatal("stale")
	}
}
