package store

import (
	"encoding/json"
	"testing"
)

func TestTimingPermissions(t *testing.T) {
	c := fixture()
	c.Services[0].Paused = true
	changeTiming := change{Kind: "timing", ID: "test", Value: json.RawMessage(`{"IntervalSeconds":60,"FailureThreshold":3}`)}
	if c.applySite(changeTiming, "", false, map[string]string{"default": "editor"}) == nil {
		t.Fatal("delegated user changed timing")
	}
	if c.applySite(changeTiming, "", true, nil) != nil || !c.Services[0].Paused || c.Services[0].Timing != (Timing{60, 3}) {
		t.Fatal("timing edit")
	}
	for _, bad := range []string{`{}`, `{"IntervalSeconds":20,"FailureThreshold":3}`, `{"IntervalSeconds":60,"FailureThreshold":6}`, `{"IntervalSeconds":30,"FailureThreshold":-1}`, `{"IntervalSeconds":30,"FailureThreshold":2,"URL":"https://example.invalid"}`} {
		changeTiming.Value = json.RawMessage(bad)
		if c.applySite(changeTiming, "", true, nil) == nil {
			t.Fatal("bad timing accepted", bad)
		}
	}
	edit := c.Services[0]
	edit.Timing = Timing{30, 1}
	edit.Paused = false
	raw, _ := json.Marshal(edit)
	if c.apply(change{Kind: "service", Approved: true, ID: "test", Value: raw}) != nil || c.Services[0].Timing != (Timing{60, 3}) || !c.Services[0].Paused {
		t.Fatal("ordinary edits must preserve policy")
	}
	c.Services[0].Timing = Timing{10, 0}
	if c.Validate() == nil {
		t.Fatal("invalid stored timing")
	}
}
