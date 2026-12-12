package service

import (
	"context"
	"fmt"

	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// ceilingUserRoles finds the roles of a person acted on for the role
// ceiling: every role they hold
func ceilingUserRoles(s store.Roles) rbac.UserRoles {
	return func(ctx context.Context, userID uint64) ([]uint64, error) {
		return heldRoleIDs(ctx, s, userID)
	}
}

// heldRoleIDs is every role a person holds: the ones they hold themselves, as
// a session is built at sign-in, and the ones their user group branch gives,
// as a permission check counts them
func heldRoleIDs(ctx context.Context, s store.Roles, userID uint64) ([]uint64, error) {
	rr, _, err := store.SearchRoles(ctx, s, types.RoleFilter{Resource: fmt.Sprintf("corteza::system:user/%d", userID)})
	if err != nil {
		return nil, err
	}

	out := rr.IDs()
	if g := rbac.Global(); g != nil {
		out = append(out, g.BranchRolesOfUser(userID)...)
	}

	return out, nil
}

// groupCeiling refuses placing someone in a user group whose roles, its own
// or those of a group below it, give something the caller lacks
func groupCeiling(ctx context.Context, groupID uint64) error {
	g := rbac.Global()
	if g == nil || groupID == 0 {
		return nil
	}

	return rbac.EnforceRoleCeiling(ctx, g.BranchRolesOfGroup(groupID)...)
}
