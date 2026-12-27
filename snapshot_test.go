package snapshot

import (
	"testing"
	"time"
)

func TestPublicBoundary(t *testing.T) {
	now := time.Unix(0, 0)
	rows := []Monitor{
		{PublicLabel: "Private", State: "up", Checked: now},
		{Public: true, PublicLabel: " ", Target: "never-fallback"},
		{Public: true, PublicLabel: " Web ", Target: "internal", Diagnostic: "secret", Checked: now, State: "up"},
	}
	got, err := Publish(rows, now, time.Minute)
	if err != nil || string(got) != `{"generated_at":"1970-01-01T00:00:00Z","services":[{"name":"Web","state":"up"}]}` {
		t.Fatal(string(got), err)
	}
}

func TestUnknown(t *testing.T) {
	now := time.Unix(0, 0)
	for _, m := range []Monitor{
		{Checked: now, State: "private diagnostic"},
		{Checked: now.Add(-time.Minute), State: "up"},
		{Checked: now.Add(time.Second), State: "up"},
		{State: "up"},
	} {
		m.Public = true
		m.PublicLabel = "Web"
		got, err := Publish([]Monitor{m}, now, time.Minute)
		if err != nil || string(got) != `{"generated_at":"1970-01-01T00:00:00Z","services":[{"name":"Web","state":"unknown"}]}` {
			t.Fatal(string(got), err)
		}
	}
}
