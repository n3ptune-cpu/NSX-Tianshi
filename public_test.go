package snapshot

import (
	"errors"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestPublicRoutes(t *testing.T) {
	files := fstest.MapFS{"index.html": {Data: []byte("status")}, "app.js": {}, "app.css": {}, "private.txt": {Data: []byte("private")}}
	calls := 0
	h, err := PublicHandler(files, func() ([]byte, error) {
		calls++
		if calls > 1 {
			return nil, errors.New("private upstream error")
		}
		return []byte("{}"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		method, path string
		code         int
	}{
		{"GET", "/", 200}, {"HEAD", "/app.js", 200}, {"GET", "/app.css", 200},
		{"GET", "/private.txt", 404}, {"GET", "/socket.io/?transport=polling", 404},
		{"GET", "/api/manage/services", 404}, {"GET", "/auth/login", 404},
		{"POST", "/status.json", 405}, {"GET", "/status.json", 200}, {"GET", "/status.json", 503},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(c.method, c.path, nil))
		if w.Code != c.code || w.Header().Get("Content-Security-Policy") == "" {
			t.Error(c, w.Code)
		}
		if c.code == 503 && w.Body.String() != "Unavailable\n" {
			t.Error("unexpected error detail")
		}
	}
	if calls != 2 {
		t.Error("unexpected snapshot reads")
	}
}

func TestSeparateSites(t *testing.T) {
	build := fstest.MapFS{"index.html": {}, "app.js": {}, "app.css": {}}
	feed := fstest.MapFS{"sites.json": {Data: []byte(`{"a":{"title":"First"},"b":{"title":"Second"}}`)}}
	h, err := StatusFromFiles(build, feed)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]int{"/status/a/status.json": 200, "/sites.json": 404, "/status/missing/": 404, "/status/b/app.js": 200, "/status/a/../b/": 404} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want || path == "/status/a/status.json" && w.Body.String() != `{"title":"First"}` {
			t.Fatal(path, w.Code, w.Body.String())
		}
	}
}
