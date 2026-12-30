package store

import (
	"strconv"
	"testing"
)

func TestEventRetention(t *testing.T) {
	var c Config
	for i := range maxEvents {
		e := Event{ID: strconv.Itoa(i), SiteID: "page" + strconv.Itoa(i/maxPageEvents)}
		if c.putEvent(e.ID, e) != nil {
			t.Fatal(i)
		}
		if i == maxPageEvents-1 && c.putEvent("extra", Event{ID: "extra", SiteID: e.SiteID}) == nil {
			t.Fatal("page limit")
		}
	}
	if c.putEvent("extra", Event{ID: "extra"}) == nil {
		t.Fatal("total limit")
	}
	if c.putEvent("0", c.Events[0]) != nil {
		t.Fatal("edit at capacity")
	}
	m := change{Kind: "delete-event", ID: "0"}
	if c.applySite(m, "", true, nil) == nil {
		t.Fatal("unconfirmed")
	}
	m.Approved = true
	if c.applySite(m, "", false, map[string]string{"page0": "responder"}) == nil {
		t.Fatal("delegated deletion")
	}
	if c.applySite(m, "", true, nil) != nil || c.applySite(m, "", true, nil) == nil || len(c.Events) != maxEvents-1 {
		t.Fatal("delete once")
	}
	if c.putEvent("extra", Event{ID: "extra"}) != nil {
		t.Fatal("space not reclaimed")
	}
}
