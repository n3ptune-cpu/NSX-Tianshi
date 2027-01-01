package access

import (
	"context"
	"flag"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"os/exec"
	"tianshi/internal/testpg"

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
	cluster := testpg.New(t, *bin)

	database, err := store.Open(ctx, cluster.Dir, cluster.User, "postgres")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	database.PageRules = []store.PageRule{{Zone: "lab", Kind: "tcp", Port: 443, Network: netip.MustParsePrefix("192.0.2.0/24"), Limit: 4}}
	if err = database.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(nil)
	origin := "https://" + server.Listener.Addr().String()
	g, err := newGate(Config{Origin: origin, Subjects: []string{"owner"}, Allowed: []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}},
		Routes{Branding: http.HandlerFunc(database.Branding), Home: http.FileServerFS(os.DirFS("../frontend/dist/home")), Management: http.FileServerFS(os.DirFS("../frontend/dist/management")), Directory: http.HandlerFunc(database.Directory), Inventory: http.HandlerFunc(database.Inventory), Delegation: func(ctx context.Context, subject string) (int64, bool) {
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
	c, rev, err = database.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	c.HomeGroups = append(c.HomeGroups, store.Group{ID: "kuma-group-1", Name: "Offline inventory", Hidden: true})
	c.Services = append(c.Services, store.Service{ID: "kuma-check-17", Name: "Synthetic endpoint", HomeGroup: "kuma-group-1", Paused: true, Timing: store.Timing{IntervalSeconds: 60, FailureThreshold: 3}, URL: "https://unconfigured.invalid/"})
	c.Sites = append(c.Sites, store.Site{ID: "kuma-page-8", Slug: "example", Theme: store.Theme{Title: "Sample migration"}})
	c.Grants = append(c.Grants, store.Grant{ID: "example-editor", Subject: "guest", Issuer: "https://id.example", Role: "editor", SiteID: "kuma-page-8"})
	if err = database.Save(ctx, c, rev, "owner"); err != nil {
		t.Fatal(err)
	}
	cmd = exec.CommandContext(ctx, *python, "../frontend/test_page_move.py", origin)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("page move: %v: %s", err, out)
	}
	updated, version, err := database.Load(ctx)
	if err != nil || version != rev+4 || len(updated.Services) != len(c.Services) {
		t.Fatal("unexpected page migration revision", version, err)
	}
	check := updated.Services[len(updated.Services)-1]
	if check.PageCheck == nil || check.PageCheck.Site != "kuma-page-8" || check.PageCheck.IP != "192.0.2.7" || check.PageCheck.Listed || !check.Paused || check.Name != "Renamed endpoint" {
		t.Fatal("page check not preserved")
	}
}
