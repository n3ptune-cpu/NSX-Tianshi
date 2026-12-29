package snapshot

import (
	"context"
	"io/fs"
	"net/http"
	"tianshi/access"
	"tianshi/store"
)

// PrivateHandler accepts separate compiled builds, never the demo or status FS.
func PrivateHandler(c access.Config, home, management fs.FS, db *store.Store) (http.Handler, error) {
	return privateHandler(c, home, management, db, nil)
}
func privateHandler(c access.Config, home, management fs.FS, db *store.Store, cache *widgetCache) (http.Handler, error) {
	routes := access.Routes{Home: http.FileServerFS(home), Management: http.FileServerFS(management)}
	if db != nil {
		routes.Branding = http.HandlerFunc(db.Branding)
		routes.Directory = http.HandlerFunc(db.Directory)
		routes.Uptime = http.HandlerFunc(db.Uptime)
		if cache != nil {
			routes.Directory = db.WithWidgets(cache.fill)
		}
		routes.Inventory = http.HandlerFunc(db.Inventory)
		routes.Delegation = func(ctx context.Context, actor string) (int64, bool) { return db.Delegation(ctx, c.Issuer, actor) }
		routes.Manage = func(w http.ResponseWriter, r *http.Request, actor string, admin bool) {
			generation, ok := access.SessionGeneration(r.Context())
			if !ok {
				http.Error(w, "Authentication required", 401)
				return
			}
			db.ManageSession(w, r, actor, c.Issuer, admin, generation)
		}
	}
	return access.New(c, routes)
}
