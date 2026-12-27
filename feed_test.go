package snapshot

import (
	"context"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"tianshi/store"
	"time"
)

type sampleSettings struct{ c store.Config }

func (s sampleSettings) Load(context.Context) (store.Config, int64, error) { return s.c, 1, nil }

func TestPublishedFile(t *testing.T) {
	dir := t.TempDir()
	assets := fstest.MapFS{"index.html": {}, "app.css": {}, "app.js": {}}
	h, e := StatusFromFiles(assets, os.DirFS(dir))
	if e != nil {
		t.Fatal(e)
	}
	get := func(want int) string {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/status.json", nil))
		if w.Code != want {
			t.Fatal(w.Code)
		}
		return w.Body.String()
	}
	get(503)
	settings := sampleSettings{store.Config{Status: store.Theme{Background: "#123456"}, Widgets: store.Widgets{City: "secret-location"}, Events: []store.Event{{ID: "notice", Title: "Update", Message: "Investigating", Kind: "incident", Start: time.Now()}}}}
	publish := func() {
		if e := PublishFile(context.Background(), settings, dir, nil, time.Minute); e != nil {
			t.Fatal(e)
		}
	}
	publish()
	raw := get(200)
	if !strings.Contains(raw, "Investigating") || !strings.Contains(raw, "#123456") || strings.Contains(raw, "secret-location") {
		t.Fatal("unexpected public body")
	}
	settings.c.Events = nil
	publish()
	if strings.Contains(get(200), "Investigating") {
		t.Fatal("removed event persisted")
	}
	if e = os.Remove(dir + "/status.json"); e != nil {
		t.Fatal(e)
	}
	get(503)
}
