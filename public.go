package snapshot

import (
	"bytes"
	"encoding/json"
	"regexp"
	"io/fs"
	"net/http"
	"time"
)

// PublicHandler serves only the public build. Supply a dedicated status FS,
// never a project root. current must return only the output of BuildFeed or Publish.
// This handler has no database, management or authentication dependencies.
func PublicHandler(build fs.FS, current func() ([]byte, error)) (http.Handler, error) {
	return statusHandler(build, current, nil)
}

var sitePath = regexp.MustCompile(`^/status/([a-z0-9][a-z0-9-]{0,47})/(app\.js|app\.css|status\.json)?$`)

func statusHandler(build fs.FS, current func() ([]byte, error), pages fs.FS) (http.Handler, error) {
	type file struct {
		name, mime string
		content    []byte
	}
	assets := map[string]file{
		"/":        {name: "index.html", mime: "text/html; charset=utf-8"},
		"/app.js":  {name: "app.js", mime: "text/javascript; charset=utf-8"},
		"/app.css": {name: "app.css", mime: "text/css; charset=utf-8"},
	}
	for route, f := range assets {
		b, err := fs.ReadFile(build, f.name)
		if err != nil {
			return nil, err
		}
		f.content = b
		assets[route] = f
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		if r.Method != "GET" && r.Method != "HEAD" {
			h.Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", 405)
			return
		}
		path := r.URL.EscapedPath()
		var site json.RawMessage
		if match := sitePath.FindStringSubmatch(path); match != nil && pages != nil {
			all, err := fs.ReadFile(pages, "sites.json")
			var index map[string]json.RawMessage
			if err != nil || json.Unmarshal(all, &index) != nil || len(index[match[1]]) == 0 {
				http.NotFound(w, r)
				return
			}
			site, path = index[match[1]], "/"+match[2]
		}
		f, ok := assets[path]
		if path == "/status.json" {
			var err error
			raw := []byte(site)
			if site == nil {
				raw, err = current()
			}
			if err != nil || len(raw) == 0 {
				http.Error(w, "Unavailable", 503)
				return
			}
			f = file{name: "status.json", mime: "application/json", content: raw}
		} else if !ok {
			http.NotFound(w, r)
			return
		}
		h.Set("Content-Type", f.mime)
		http.ServeContent(w, r, f.name, time.Time{}, bytes.NewReader(f.content))
	}), nil
}

// StatusFromFiles receives separate read-only asset and snapshot filesystems.
func StatusFromFiles(build, feed fs.FS) (http.Handler, error) {
	return statusHandler(build, func() ([]byte, error) { return fs.ReadFile(feed, "status.json") }, feed)
}
