package actionlog

import "github.com/crusttech/human/server/pkg/revisions"

var diffSkip = []string{
	"createdAt", "updatedAt", "deletedAt",
	"createdBy", "updatedBy", "deletedBy",
	"createdByAgent", "ownedBy", "issues",
}

// DiffStater is a resource diffed in a shape of its own rather than as it
// serialises -- a list keyed by name, say, instead of by position.
type DiffStater interface {
	DiffState() any
}

// DiffResourceState computes a field-level diff between old and updated resource states.
func DiffResourceState(old, updated any) []*revisions.Change {
	changes, _ := revisions.DiffAny(LoggedState(updated), LoggedState(old), diffSkip...)
	return changes
}

// LoggedState is resource v as an entry keeps it, in its delta and old state.
func LoggedState(v any) any {
	if d, ok := v.(DiffStater); ok {
		return d.DiffState()
	}
	return v
}
