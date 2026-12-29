// Package membership carries only verified ID-token groups through server-side calls.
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
