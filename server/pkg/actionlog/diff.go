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
	if d, ok := old.(DiffStater); ok {
		old = d.DiffState()
	}
	if d, ok := updated.(DiffStater); ok {
		updated = d.DiffState()
	}
	changes, _ := revisions.DiffAny(updated, old, diffSkip...)
	return changes
}
