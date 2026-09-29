// Package projectlink carries the project an MCP build call works for, from
// the project-scoped tool adapter to the handlers that create or list what a
// project owns.
//
// A handler reading From stamps the project on what it creates and narrows a
// listing to it; with no project on the context it behaves as it always has.
package projectlink

import "context"

type key struct{}

// With returns ctx carrying projectID.
func With(ctx context.Context, projectID uint64) context.Context {
	return context.WithValue(ctx, key{}, projectID)
}

// From returns the project ctx carries, or 0 when there is none.
func From(ctx context.Context) uint64 {
	id, _ := ctx.Value(key{}).(uint64)
	return id
}
