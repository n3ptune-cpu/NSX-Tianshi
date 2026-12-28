package access

import (
	"context"
	"flag"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"testing"
	"tianshi/store"
	"time"
)

var bin = flag.String("pgbin", "", "test PostgreSQL binaries")
var python = flag.String("browserpython", "python3", "Playwright interpreter")

type loopIdentity struct{ fake }

func (id *loopIdentity) start(ctx context.Context, s, n, v string) (string, error) {
	id.fake.start(ctx, s, n, v)
	return "/auth/callback?state=" + s + "&code=owner", nil
}
func TestBrowserStore(t *testing.T) {
	if *bin == "" {
		t.Skip("use -args -pgbin /path/to/bin")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	u, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp("", "tianshi-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	// Some portable builds omit shared library aliases. Keep any links in
	// the disposable test directory, never in the installation.
	lib := filepath.Join(filepath.Dir(*bin), "lib")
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
		cmd := exec.Command(filepath.Join(*bin, name), args...)
		cmd.Env = append(os.Environ(), "LD_LIBRARY_PATH="+libraryPath)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	db := filepath.Join(dir, "db")
	run("initdb", "-D", db, "--auth-local=peer", "--auth-host=reject", "--no-locale", "-E", "UTF8")
	run("pg_ctl", "-D", db, "-l", filepath.Join(dir, "pg.log"), "-o", "-c listen_addresses= -k "+dir, "-w", "start")
	defer run("pg_ctl", "-D", db, "-m", "fast", "-w", "stop")

	database, err := store.Open(ctx, dir, u.Username, "postgres")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if err = database.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(nil)
	origin := "https://" + server.Listener.Addr().String()
	g, err := newGate(Config{Origin: origin, Subjects: []string{"owner"}, Allowed: []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}},
		Routes{Home: http.FileServerFS(os.DirFS("../frontend/dist/home")), Management: http.FileServerFS(os.DirFS("../frontend/dist/management")), Directory: http.HandlerFunc(database.Directory), Inventory: http.HandlerFunc(database.Inventory), Delegation: func(ctx context.Context, subject string) (int64, bool) {
			return database.Delegation(ctx, "https://id.example", subject)
		}, Manage: func(w http.ResponseWriter, r *http.Request, subject string, admin bool) {
			generation, ok := SessionGeneration(r.Context())
			if !ok {
				http.Error(w, "Authentication required", 401)
				return
			}
			database.ManageSession(w, r, subject, "https://id.example", admin, generation)
		}}, &loopIdentity{})
	if err != nil {
		t.Fatal(err)
	}
	server.Config.Handler = g
	server.StartTLS()
	defer server.Close()
	cmd := exec.CommandContext(ctx, *python, "../frontend/test_editor.py", origin)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	c, rev, err := database.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Four group changes, two service writes, two themes and one widget save.
	// The conflicting edit in the second tab must not increment the revision.
	if rev != 9 {
		t.Fatalf("expected 9 committed changes, got %d", rev)
	}
	if len(c.HomeGroups) != 1 || c.HomeGroups[0].Name != "Storage" {
		t.Fatal("expected Storage to be the only remaining home group")
	}
	if len(c.Services) != 1 || !c.Services[0].ClusterStats || c.Services[0].Name != "Edited" || c.Services[0].HomeGroup != c.HomeGroups[0].ID {
		t.Fatal("expected the edited service in Storage")
	}
	if c.Home.ButtonTransparency != 100 || c.Home.PanelTransparency != 35 || c.Home.ButtonInk != "#fafafa" || c.Management.PanelTransparency != 0 {
		t.Fatal("unexpected saved transparency or button text")
	}
	if !c.Widgets.Compact || !c.Widgets.Proxmox || c.Home.Background != "#112233" || c.Management.Background != "#345678" {
		t.Fatal("unexpected saved widgets or themes")
	}
	// Keep the administrator persistence checks independent of grant mutations.
	cmd = exec.CommandContext(ctx, *python, "../frontend/test_delegates.py", origin)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("delegated workflow: %v: %s", err, out)
	}
}
