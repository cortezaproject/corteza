package service

import (
	"context"
	"strconv"
	"strings"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// --- roles ---
//
// A project has six fixed roles, each with a capability matrix per area. The
// matrices of the assignable roles can be customised per version: the override
// lives on the version's own config, is copied when a draft is branched, goes
// live when that draft is published, and changes only on a draft. Who holds a
// role lives on the chain root and is shared by every version.
// organisation-owner is implicit: its holders are the members of the bypass
// roles and it has every capability everywhere.

func (svc *project) onListRoles(ctx context.Context, aProps *projectActionProps, projectID uint64) (types.ProjectRoleSet, error) {
	p, root, err := svc.loadRoleProject(ctx, aProps, projectID)
	if err != nil {
		return nil, err
	}

	if !svc.ac.CanReadProject(ctx, p) {
		return nil, ProjectErrNotAllowedToRead()
	}

	return svc.projectRoles(ctx, root, p, types.ProjectMemberRoles...)
}

// onUpdateRole sets role's matrix on the version, refusing as stale when
// updatedAt is sent and the matrix has changed since that stamp.
func (svc *project) onUpdateRole(ctx context.Context, aProps *projectActionProps, projectID uint64, role types.ProjectMemberRole, matrix types.ProjectRoleMatrix, updatedAt *time.Time) (*types.ProjectRole, error) {
	p, root, err := svc.loadRoleProject(ctx, aProps, projectID)
	if err != nil {
		return nil, err
	}

	if !svc.ac.CanManageMembersOnProject(ctx, p) {
		return nil, ProjectErrNotAllowedToManageMembers()
	}

	if err = guardProjectWritable(ctx, svc.store, p.ID); err != nil {
		return nil, err
	}

	if err = assignableRole(role); err != nil {
		return nil, err
	}

	if isStale(updatedAt, matrixChangedAt(p, role), p.CreatedAt) {
		return nil, ProjectErrStaleData()
	}

	norm, err := matrix.Normalize()
	if err != nil {
		return nil, ProjectErrInvalidRoleCapabilities().Apply(errors.Meta("detail", err.Error()))
	}

	roles := make(map[types.ProjectMemberRole]types.ProjectRoleMatrix, len(p.Config.Roles)+1)
	for r, m := range p.Config.Roles {
		roles[r] = m
	}

	current, _ := p.Config.RoleMatrix(role)
	if err = svc.projectRoleCeiling(ctx, p, role, norm, current); err != nil {
		return nil, err
	}

	// A matrix equal to the default is no customisation at all.
	if norm.Equal(role.DefaultMatrix()) {
		delete(roles, role)
	} else {
		roles[role] = norm
	}

	if err = svc.storeRoleMatrices(ctx, p, role, roles); err != nil {
		return nil, err
	}

	return svc.projectRole(ctx, root, p, role)
}

func (svc *project) onResetRole(ctx context.Context, aProps *projectActionProps, projectID uint64, role types.ProjectMemberRole) (*types.ProjectRole, error) {
	p, root, err := svc.loadRoleProject(ctx, aProps, projectID)
	if err != nil {
		return nil, err
	}

	if !svc.ac.CanManageMembersOnProject(ctx, p) {
		return nil, ProjectErrNotAllowedToManageMembers()
	}

	if err = guardProjectWritable(ctx, svc.store, p.ID); err != nil {
		return nil, err
	}

	if err = assignableRole(role); err != nil {
		return nil, err
	}

	if current, ok := p.Config.Roles[role]; ok {
		if err = svc.projectRoleCeiling(ctx, p, role, role.DefaultMatrix(), current); err != nil {
			return nil, err
		}

		roles := make(map[types.ProjectMemberRole]types.ProjectRoleMatrix, len(p.Config.Roles))
		for r, m := range p.Config.Roles {
			if r != role {
				roles[r] = m
			}
		}

		if err = svc.storeRoleMatrices(ctx, p, role, roles); err != nil {
			return nil, err
		}
	}

	return svc.projectRole(ctx, root, p, role)
}

// loadRoleProject loads the version as asked for, which holds the role
// matrices, and its chain root, which holds the members.
func (svc *project) loadRoleProject(ctx context.Context, aProps *projectActionProps, projectID uint64) (p, root *types.Project, err error) {
	if p, err = loadProject(ctx, svc.store, projectID); err != nil {
		return
	}

	aProps.setProject(p)

	if p.DeletedAt != nil {
		return nil, nil, ProjectErrNotFound()
	}

	if root, err = chainRoot(ctx, svc.store, p); err != nil {
		return nil, nil, err
	}

	return p, root, nil
}

// storeRoleMatrices saves the version's matrices after changed's was changed
// or reset, and when that happened.
func (svc *project) storeRoleMatrices(ctx context.Context, v *types.Project, changed types.ProjectMemberRole, roles map[types.ProjectMemberRole]types.ProjectRoleMatrix) error {
	if len(roles) == 0 {
		roles = nil
	}

	at := *now()
	stamps := make(map[types.ProjectMemberRole]time.Time, len(v.Config.RolesChangedAt)+1)
	for r, t := range v.Config.RolesChangedAt {
		stamps[r] = t
	}
	stamps[changed] = at

	v.Config.Roles = roles
	v.Config.RolesChangedAt = stamps
	forgetProjectAccess(v.ID)
	v.UpdatedAt = &at
	v.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()

	return store.UpdateProject(ctx, svc.store, v)
}

// matrixChangedAt is when role's matrix last changed on version v; nil when it
// never has.
func matrixChangedAt(v *types.Project, role types.ProjectMemberRole) *time.Time {
	if t, ok := v.Config.RolesChangedAt[role]; ok {
		return &t
	}
	return nil
}

func (svc *project) projectRole(ctx context.Context, root, v *types.Project, role types.ProjectMemberRole) (*types.ProjectRole, error) {
	set, err := svc.projectRoles(ctx, root, v, role)
	if err != nil {
		return nil, err
	}
	return set[0], nil
}

// projectRoles describes the given roles on version v of root's chain, holders
// included, with when each last changed: someone given or taken the role, or
// its matrix changed.
func (svc *project) projectRoles(ctx context.Context, root, v *types.Project, roles ...types.ProjectMemberRole) (types.ProjectRoleSet, error) {
	rows, _, err := store.SearchProjectMembers(ctx, svc.store, types.ProjectMemberFilter{ProjectID: root.ID, Deleted: filter.StateInclusive})
	if err != nil {
		return nil, err
	}

	holders := make(map[types.ProjectMemberRole][]string)
	changed := make(map[types.ProjectMemberRole]time.Time)
	later := func(r types.ProjectMemberRole, t *time.Time) {
		if t != nil && t.After(changed[r]) {
			changed[r] = *t
		}
	}
	for _, m := range rows {
		later(m.Role, &m.CreatedAt)
		later(m.Role, m.DeletedAt)
		if m.DeletedAt == nil {
			holders[m.Role] = append(holders[m.Role], strconv.FormatUint(m.UserID, 10))
		}
	}
	for r, t := range v.Config.RolesChangedAt {
		later(r, &t)
	}

	out := make(types.ProjectRoleSet, 0, len(roles))
	for _, r := range roles {
		item := &types.ProjectRole{
			Role:     r,
			Defaults: r.DefaultMatrix(),
			Implicit: r.Implicit(),
			UserIDs:  holders[r],
		}
		item.Capabilities, item.Customised = v.Config.RoleMatrix(r)

		if r.Implicit() {
			if item.UserIDs, err = organisationOwnerIDs(ctx, svc.store); err != nil {
				return nil, err
			}
		}

		if item.UserIDs == nil {
			item.UserIDs = []string{}
		}

		if t, ok := changed[r]; ok && !r.Implicit() {
			item.UpdatedAt = &t
		}
		if !r.Implicit() {
			item.CapabilitiesChangedAt = matrixChangedAt(v, r)
			if item.CapabilitiesChangedAt == nil {
				created := v.CreatedAt
				item.CapabilitiesChangedAt = &created
			}
		}

		out = append(out, item)
	}

	return out, nil
}

// callerAccess is what the caller holds on version p: every role they have on
// its chain, by p's matrices, or everything when they hold a bypass role.
//
// A non-member gets nothing. That is not the same question as RBAC --
// project.publish says you may ship a revision, a role says you are one of the
// people accountable for it.
func (svc *project) callerAccess(ctx context.Context, p *types.Project) (acc types.ProjectAccess, err error) {
	ident := a.GetIdentityFromContext(ctx)
	if ident.Identity() == 0 {
		return
	}

	if holdsBypassRole(ident.Roles()) {
		return types.ProjectAccess{Full: true}, nil
	}

	root, err := chainRoot(ctx, svc.store, p)
	if err != nil {
		return
	}

	rows, err := projectMemberRows(ctx, svc.store, root.ID, ident.Identity())
	if err != nil {
		return
	}

	for _, m := range rows {
		matrix, _ := p.Config.RoleMatrix(m.Role)
		acc.Matrices = append(acc.Matrices, matrix)
	}

	return acc, nil
}

// assignableRole refuses unknown roles and the implicit one.
func assignableRole(r types.ProjectMemberRole) error {
	if !r.Valid() {
		return ProjectErrInvalidRole()
	}
	if r.Implicit() {
		return ProjectErrImplicitRole()
	}
	return nil
}

// projectMemberRows are the user's live membership rows on a chain root, one
// per role.
func projectMemberRows(ctx context.Context, s store.ProjectMembers, rootProjectID, userID uint64) (types.ProjectMemberSet, error) {
	set, _, err := store.SearchProjectMembers(ctx, s, types.ProjectMemberFilter{
		ProjectID: rootProjectID,
		UserID:    userID,
	})
	return set, err
}

func holdsBypassRole(roleIDs []uint64) bool {
	for _, r := range a.BypassRoles() {
		for _, id := range roleIDs {
			if r.ID == id {
				return true
			}
		}
	}
	return false
}

// organisationOwnerIDs are the active (not deleted, not suspended) users
// holding a bypass role.
func organisationOwnerIDs(ctx context.Context, s store.Storer) ([]string, error) {
	const userResource = "corteza::system:user/"

	var (
		ids  = []string{}
		seen = make(map[string]bool)
	)

	for _, r := range a.BypassRoles() {
		mm, _, err := store.SearchRoleMembers(ctx, s, types.RoleMemberFilter{RoleID: r.ID})
		if err != nil && !errors.IsNotFound(err) {
			return nil, err
		}

		for _, m := range mm {
			id, ok := strings.CutPrefix(m.Resource, userResource)
			if !ok || seen[id] {
				continue
			}
			seen[id] = true
			ids = append(ids, id)
		}
	}

	if len(ids) == 0 {
		return ids, nil
	}

	uu, _, err := store.SearchUsers(ctx, s, types.UserFilter{UserID: ids})
	if err != nil {
		return nil, err
	}

	active := make(map[string]bool, len(uu))
	for _, u := range uu {
		active[strconv.FormatUint(u.ID, 10)] = true
	}

	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if active[id] {
			out = append(out, id)
		}
	}

	return out, nil
}
