package snapshot

import (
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
		routes.Directory = http.HandlerFunc(db.Directory)
		if cache != nil {
			routes.Directory = db.WithWidgets(cache.fill)
		}
		routes.Inventory = http.HandlerFunc(db.Inventory)
		routes.Editor = db.Editor
	}
	return access.New(c, routes)
}
