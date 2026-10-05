package service

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// An owner role is the one kind of context role a project role may be: it
// applies to a record the user owns while the user holds one other role of
// the same project version, its base role. Build › Permissions gives a base
// role "only their own" records through it.

// OwnerRoleSuffix ends an owner role's handle, after its base role's suffix.
const OwnerRoleSuffix = "_own"

var ownerRoleExprRx = regexp.MustCompile(`^has\(memberOf, "([1-9][0-9]*)"\) && userID != 0 && resource\.ownedBy == userID$`)

// OwnerRoleExpr is the condition of the owner role of baseRoleID.
func OwnerRoleExpr(baseRoleID uint64) string {
	return fmt.Sprintf(`has(memberOf, "%d") && userID != 0 && resource.ownedBy == userID`, baseRoleID)
}

// OwnerRoleBase is the base role an owner role is for, and false for any
// other role.
func OwnerRoleBase(r *types.Role) (uint64, bool) {
	if r == nil || r.Meta == nil || r.Meta.Context == nil {
		return 0, false
	}

	m := ownerRoleExprRx.FindStringSubmatch(r.Meta.Context.Expr)
	if m == nil {
		return 0, false
	}

	id, err := strconv.ParseUint(m[1], 10, 64)
	return id, err == nil
}

// IsOwnerRole is true for an owner role.
func IsOwnerRole(r *types.Role) bool {
	_, ok := OwnerRoleBase(r)
	return ok
}

// ownerRoleContext is the context an owner role of baseRoleID carries.
func ownerRoleContext(baseRoleID uint64) *types.RoleContext {
	return &types.RoleContext{
		Resource: []string{composeTypes.RecordResourceType},
		Expr:     OwnerRoleExpr(baseRoleID),
	}
}

// guardProjectRoleContext refuses a project role with a context other than an
// owner role's. A context role applies to every user its condition matches,
// so any other condition would hand the role's rules to people who hold none
// of the project's roles.
func guardProjectRoleContext(ctx context.Context, s store.Storer, r *types.Role) error {
	if r.ProjectID == 0 || r.Meta == nil || r.Meta.Context == nil {
		return nil
	}

	c := r.Meta.Context
	if c.Expr == "" && len(c.Resource) == 0 {
		return nil
	}

	baseID, ok := OwnerRoleBase(r)
	if !ok || baseID == r.ID || len(c.Resource) != 1 || c.Resource[0] != composeTypes.RecordResourceType {
		return projectRoleContextErr()
	}

	base, err := store.LookupRoleByID(ctx, s, baseID)
	if errors.IsNotFound(err) {
		return projectRoleContextErr()
	}
	if err != nil {
		return err
	}

	if base.ProjectID != r.ProjectID || base.DeletedAt != nil || IsOwnerRole(base) {
		return projectRoleContextErr()
	}

	return nil
}

func projectRoleContextErr() error {
	return errors.New(
		errors.KindInvalidData,
		"a project role's condition can only be its version's owner-role condition: the user owns the record and holds a role of the same version",
		errors.Meta("type", "invalidProjectRoleContext"),
		errors.Meta("resource", "system:role"),
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.invalidProjectRoleContext"),
	)
}

// ownerRolesOf are the owner roles of a project role.
func ownerRolesOf(ctx context.Context, s store.Storer, base *types.Role, deleted filter.State) (types.RoleSet, error) {
	if base.ProjectID == 0 || IsOwnerRole(base) {
		return nil, nil
	}

	rr, _, err := store.SearchRoles(ctx, s, types.RoleFilter{
		ProjectID: base.ProjectID,
		Deleted:   deleted,
		Archived:  filter.StateInclusive,
	})
	if err != nil {
		return nil, err
	}

	var out types.RoleSet
	for _, r := range rr {
		if id, ok := OwnerRoleBase(r); ok && id == base.ID {
			out = append(out, r)
		}
	}
	return out, nil
}

// WithoutOwnerRoles leaves the owner roles out of a list of roles.
func WithoutOwnerRoles(rr types.RoleSet) types.RoleSet {
	out := make(types.RoleSet, 0, len(rr))
	for _, r := range rr {
		if !IsOwnerRole(r) {
			out = append(out, r)
		}
	}
	return out
}

// EnsureOwnerRole is the owner role of a project role, created when it has
// none yet.
func (svc *role) EnsureOwnerRole(ctx context.Context, baseRoleID uint64) (*types.Role, error) {
	base, err := svc.findByID(ctx, baseRoleID)
	if err != nil {
		return nil, err
	}

	if base.ProjectID == 0 || IsOwnerRole(base) || svc.IsContextual(base) {
		return nil, projectRoleContextErr()
	}

	rr, err := ownerRolesOf(ctx, svc.store, base, filter.StateExcluded)
	if err != nil {
		return nil, err
	}
	if len(rr) > 0 {
		return rr[0], nil
	}

	return svc.Create(ctx, &types.Role{
		Name:      base.Name + " (own records)",
		Handle:    projectRoleHandle(base.ProjectID, base.Handle) + OwnerRoleSuffix,
		ProjectID: base.ProjectID,
		Meta:      &types.RoleMeta{Context: ownerRoleContext(base.ID)},
	})
}

// OwnerRoleOf is the owner role of a project role, or nil when it has none.
func (svc *role) OwnerRoleOf(ctx context.Context, baseRoleID uint64) (*types.Role, error) {
	base, err := svc.findByID(ctx, baseRoleID)
	if err != nil {
		return nil, err
	}

	rr, err := ownerRolesOf(ctx, svc.store, base, filter.StateExcluded)
	if err != nil || len(rr) == 0 {
		return nil, err
	}
	return rr[0], nil
}
