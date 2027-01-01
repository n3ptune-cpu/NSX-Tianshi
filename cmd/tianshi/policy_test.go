package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPagePolicy(t *testing.T) {
	dir := t.TempDir()
	var core, worker settings
	if err := core.loadPagePolicy("core", dir); err != nil || core.PageRules != nil {
		t.Fatal("absent credential must leave monitoring disabled by default")
	}
	write := func(body string) {
		if err := os.WriteFile(filepath.Join(dir, "page-policy"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"PageRules":[{"Zone":"lab","Kind":"tcp","Network":"192.0.2.0/28","Limit":2,"Port":443}]}`)
	if core.loadPagePolicy("core", dir) != nil || worker.loadPagePolicy("monitor", dir) != nil ||
		len(core.PageRules) != 1 || len(worker.PageRules) != 1 || core.PageRules[0] != worker.PageRules[0] {
		t.Fatal("roles did not receive the same policy")
	}
	if core.loadPagePolicy("core", dir) == nil || new(settings).loadPagePolicy("status", dir) == nil {
		t.Fatal("accepted conflicting sources or unrelated role")
	}
	for _, body := range []string{
		`{}`, `{"PageRules":null}`, `{"PageRules":[]} {}`, `{"PageRules":[],"Targets":[]}`,
		`{"PageRules":[{"Zone":"lab","Limit":1,"Network":"0.0.0.0/0"}]}`,
	} {
		write(body)
		if new(settings).loadPagePolicy("monitor", dir) == nil {
			t.Fatal("invalid policy accepted")
		}
	}
	write(`{"PageRules":[]}`)
	if new(settings).loadPagePolicy("monitor", dir) != nil {
		t.Fatal("explicit empty policy rejected")
	}
	if err := core.loadPagePolicy("core", t.TempDir()); err != nil || len(core.PageRules) != 1 {
		t.Fatal("legacy inline settings lost")
	}
}
