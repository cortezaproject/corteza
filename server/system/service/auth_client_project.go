package service

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	// authClientProject is what a project's auth client may name: the end-user
	// roles of the chain's role version, the user groups people may be put in,
	// and the users it may act as: the project's end-users (added, or holding
	// one of those roles directly or through their group) and its members.
	authClientProject struct {
		roles  map[uint64]bool
		groups map[uint64]bool
		users  map[uint64]bool
	}
)

// clientRoleVersion is the version whose end-user roles a project's auth
// clients name: the chain's live version, or its draft before the first
// publish; nil when the chain has neither.
func clientRoleVersion(ctx context.Context, s store.Projects, rootID uint64) (*types.Project, error) {
	vv, err := loadRequestVersions(ctx, s, rootID)
	if err != nil {
		return nil, err
	}
	if vv.live != nil {
		return vv.live, nil
	}
	return vv.draft, nil
}

// loadAuthClientProject reads what the auth clients of the chain rootID names
// may name.
func (svc *authClient) loadAuthClientProject(ctx context.Context, rootID uint64) (*authClientProject, error) {
	out := &authClientProject{roles: map[uint64]bool{}, groups: map[uint64]bool{}, users: map[uint64]bool{}}

	v, err := clientRoleVersion(ctx, svc.store, rootID)
	if err != nil {
		return nil, err
	}
	if v != nil {
		rr, _, err := store.SearchRoles(ctx, svc.store, types.RoleFilter{ProjectID: v.ID})
		if err != nil {
			return nil, err
		}
		ids := make([]uint64, 0, len(rr))
		for _, r := range WithoutOwnerRoles(rr) {
			out.roles[r.ID] = true
			ids = append(ids, r.ID)
		}
		if len(ids) > 0 {
			mm, _, err := store.SearchRoleMembers(ctx, svc.store, types.RoleMemberFilter{RoleIDs: ids})
			if err != nil {
				return nil, err
			}
			for _, m := range mm {
				switch {
				case strings.HasPrefix(m.Resource, types.UserResourceType+"/"):
					out.users[rbac.ResourceID(m.Resource)] = true
				case strings.HasPrefix(m.Resource, types.UserGroupResourceType+"/"):
					uu, _, err := store.SearchUsers(ctx, svc.store, types.UserFilter{UserGroupID: rbac.ResourceID(m.Resource), AllKinds: true})
					if err != nil {
						return nil, err
					}
					for _, u := range uu {
						out.users[u.ID] = true
					}
				}
			}
		}
	}

	endUsers, _, err := store.SearchProjectEndUsers(ctx, svc.store, types.ProjectEndUserFilter{ProjectID: rootID})
	if err != nil {
		return nil, err
	}
	for _, e := range endUsers {
		out.users[e.UserID] = true
	}

	members, _, err := store.SearchProjectMembers(ctx, svc.store, types.ProjectMemberFilter{ProjectID: rootID})
	if err != nil {
		return nil, err
	}
	for _, m := range members {
		out.users[m.UserID] = true
	}

	if id, err := svc.DefaultUserGroupID(ctx); err != nil {
		return nil, err
	} else if id != 0 {
		out.groups[id] = true
	}
	gg, _, err := store.SearchUserGroups(ctx, svc.store, types.UserGroupFilter{ProjectID: rootID, Deleted: filter.StateExcluded})
	if err != nil {
		return nil, err
	}
	for _, g := range gg {
		out.groups[g.ID] = true
	}

	return out, nil
}

// checkProject refuses a project's auth client that names a role, a user
// group or a user the project may not use; a client outside a project names
// whatever its creator may.
func (svc *authClient) checkProject(ctx context.Context, c *types.AuthClient) error {
	if c.ProjectID == 0 || c.Security == nil {
		return nil
	}

	scope, err := svc.loadAuthClientProject(ctx, c.ProjectID)
	if err != nil {
		return err
	}

	sec := c.Security
	for _, rr := range [][]string{sec.PermittedRoles, sec.ProhibitedRoles, sec.ForcedRoles} {
		if slices.ContainsFunc(payload.ParseUint64s(rr), func(id uint64) bool { return id != 0 && !scope.roles[id] }) {
			return AuthClientErrRoleNotInProject()
		}
	}
	if sec.UserGroup != 0 && !scope.groups[sec.UserGroup] {
		return AuthClientErrUserGroupNotInProject()
	}
	if sec.ImpersonateUser != 0 && !scope.users[sec.ImpersonateUser] {
		return AuthClientErrImpersonateUserNotInProject()
	}

	return nil
}

// repointAuthClientRoles moves the end-user roles the chain's auth clients
// name from the outgoing version's roles to their counterparts on the version
// going live, matched by handle. A role the new version has no counterpart of
// is kept as it was: it matches nobody, so a permitted list still admits no
// one through it.
func repointAuthClientRoles(ctx context.Context, s store.Storer, rootID, fromID, toID uint64) error {
	cc, _, err := store.SearchAuthClients(ctx, s, types.AuthClientFilter{ProjectID: rootID, Deleted: filter.StateInclusive})
	if err != nil || len(cc) == 0 {
		return err
	}

	from, _, err := store.SearchRoles(ctx, s, types.RoleFilter{ProjectID: fromID, Deleted: filter.StateInclusive})
	if err != nil {
		return err
	}
	to, _, err := store.SearchRoles(ctx, s, types.RoleFilter{ProjectID: toID})
	if err != nil {
		return err
	}

	byHandle := make(map[string]uint64, len(to))
	for _, r := range to {
		byHandle[r.Handle] = r.ID
	}
	moved := make(map[uint64]uint64, len(from))
	for _, r := range from {
		if id, ok := byHandle[projectRoleHandle(toID, r.Handle)]; ok {
			moved[r.ID] = id
		}
	}

	repoint := func(ids []string) []string {
		out := make([]string, len(ids))
		for i, raw := range ids {
			out[i] = raw
			if id, ok := moved[payload.ParseUint64(raw)]; ok {
				out[i] = strconv.FormatUint(id, 10)
			}
		}
		return out
	}

	for _, c := range cc {
		if c.Security == nil {
			continue
		}
		sec := *c.Security
		sec.PermittedRoles = repoint(sec.PermittedRoles)
		sec.ProhibitedRoles = repoint(sec.ProhibitedRoles)
		sec.ForcedRoles = repoint(sec.ForcedRoles)
		if slices.Equal(sec.PermittedRoles, c.Security.PermittedRoles) &&
			slices.Equal(sec.ProhibitedRoles, c.Security.ProhibitedRoles) &&
			slices.Equal(sec.ForcedRoles, c.Security.ForcedRoles) {
			continue
		}
		c.Security = &sec
		if err = store.UpdateAuthClient(ctx, s, c); err != nil {
			return err
		}
	}

	return nil
}
