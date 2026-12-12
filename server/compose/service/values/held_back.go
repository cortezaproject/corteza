package values

import (
	"context"

	"github.com/crusttech/human/server/compose/types"
)

// heldBackKey carries the Record fields a publish copy writes after the create.
type heldBackKey struct{}

// HeldBackLinks names, per record about to be created, the Record fields whose
// value the caller writes once every record of the copy exists. Keyed by the
// record the create is handed.
type HeldBackLinks map[*types.Record]map[string]bool

// WithHeldBackLinks lets the required check pass the held-back Record fields
// of exactly those records; every other field and record is checked as usual.
// Only the publish copy sets it.
func WithHeldBackLinks(ctx context.Context, held HeldBackLinks) context.Context {
	return context.WithValue(ctx, heldBackKey{}, held)
}

// heldBack reports whether the caller writes f of r after the create.
func heldBack(ctx context.Context, r *types.Record, f *types.ModuleField) bool {
	if f.Kind != "Record" {
		return false
	}
	held, _ := ctx.Value(heldBackKey{}).(HeldBackLinks)
	return held[r][f.Name]
}
