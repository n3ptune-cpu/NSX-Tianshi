// Package testpg runs disposable, socket-only PostgreSQL clusters for integration tests.
package testpg

import (
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"testing"
)

type Cluster struct {
	Dir, User string
	Run       func(string, ...string)
	running   bool
}

func New(t *testing.T, bin string) *Cluster {
	t.Helper()
	u, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp("", "tianshi-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	// Some portable builds omit shared library aliases. Keep any links in
	// the disposable test directory, never in the installation.
	lib := filepath.Join(filepath.Dir(bin), "lib")
	for _, file := range []string{"libpq.so.5.17", "libicudata.so.60.2", "libicui18n.so.60.2", "libicuuc.so.60.2"} {
		src := filepath.Join(lib, file)
		if _, e := os.Stat(src); e == nil {
			if e = os.Symlink(src, filepath.Join(dir, file[:len(file)-len(filepath.Ext(file))])); e != nil {
				t.Fatal(e)
			}
		}
	}
	libraryPath := dir + ":" + lib
	if inherited := os.Getenv("LD_LIBRARY_PATH"); inherited != "" {
		libraryPath += ":" + inherited
	}
	run := func(name string, args ...string) {
		cmd := exec.Command(filepath.Join(bin, name), args...)
		cmd.Env = append(os.Environ(), "LD_LIBRARY_PATH="+libraryPath)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	db := filepath.Join(dir, "db")
	run("initdb", "-D", db, "--auth-local=peer", "--auth-host=reject", "--no-locale", "-E", "UTF8")
	cluster := &Cluster{Dir: dir, User: u.Username, Run: run}
	t.Cleanup(cluster.Stop)
	cluster.Start()
	return cluster
}

func (c *Cluster) Start() {
	c.Run("pg_ctl", "-D", filepath.Join(c.Dir, "db"), "-l", filepath.Join(c.Dir, "pg.log"), "-o", "-c listen_addresses= -k "+c.Dir, "-w", "start")
	c.running = true
}

func (c *Cluster) Stop() {
	if c.running {
		c.Run("pg_ctl", "-D", filepath.Join(c.Dir, "db"), "-m", "fast", "-w", "stop")
		c.running = false
	}
}
