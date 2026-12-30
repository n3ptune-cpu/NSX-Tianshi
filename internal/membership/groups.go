// Package membership carries verified identity information through server-side calls.
package membership

import "context"

type key struct{}
type Groups map[string]bool

func With(ctx context.Context, groups Groups) context.Context {
	return context.WithValue(ctx, key{}, groups)
}
func From(ctx context.Context) Groups {
	g, _ := ctx.Value(key{}).(Groups)
	return g
}

// AdminView is read-only display data, never an authorization input.
type AdminView struct {
	Name, Subject string
	Direct        bool
	Groups        []string
}
type viewKey struct{}

func WithView(ctx context.Context, v AdminView) context.Context {
	return context.WithValue(ctx, viewKey{}, &v)
}
func View(ctx context.Context) *AdminView {
	v, _ := ctx.Value(viewKey{}).(*AdminView)
	return v
}
