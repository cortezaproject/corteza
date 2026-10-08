// Package projectref is the rule for references between project resources: a
// resource that belongs to a project may reference its own project's resources
// and global ones (project 0), never another project's.
package projectref

import (
	"fmt"

	"github.com/crusttech/human/server/pkg/errors"
)

// Foreign reports whether a resource of project owner may not reference one of
// project target.
func Foreign(owner, target uint64) bool {
	return owner != 0 && target != 0 && owner != target
}

// Check refuses a reference from a resource of project owner to one of project
// target. where names the referencing field, kind and id the referenced
// resource, and holder the kind of resource holding the reference.
func Check(owner, target uint64, holder, where, kind string, id uint64) error {
	if !Foreign(owner, target) {
		return nil
	}
	return errors.New(
		errors.KindInvalidData,
		fmt.Sprintf(
			"%s: %s %d belongs to project %d, not to this %s's project %d. A project %s uses its own project's resources or global ones, never another project's",
			where, kind, id, target, holder, owner, holder,
		),
		errors.Meta("type", "foreignProjectReference"),
	)
}

// CheckOwn refuses a reference from a resource of project owner to anything
// but its own project's: another project's and global ones alike.
func CheckOwn(owner, target uint64, holder, where, kind string, id uint64) error {
	if owner == 0 || owner == target {
		return nil
	}
	return errors.New(
		errors.KindInvalidData,
		fmt.Sprintf(
			"%s: %s %d is not this %s's project's. A project %s uses only its own project's %ss",
			where, kind, id, holder, holder, kind,
		),
		errors.Meta("type", "foreignProjectReference"),
	)
}
