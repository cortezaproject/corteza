// Package projectrun carries, on an automation run's context, the project the
// running TAQ or workflow belongs to.
package projectrun

import "context"

type ctxKey struct{}

// With marks ctx as a run of an automation of project projectID; 0 leaves it
// unmarked.
func With(ctx context.Context, projectID uint64) context.Context {
	if projectID == 0 {
		return ctx
	}
	return context.WithValue(ctx, ctxKey{}, projectID)
}

// From is the project whose automation is running, or 0.
func From(ctx context.Context) uint64 {
	id, _ := ctx.Value(ctxKey{}).(uint64)
	return id
}
