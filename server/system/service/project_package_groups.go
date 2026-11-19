package service

import (
	"context"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	// packageRoleGrant is a role of the project given to one of its user groups
	packageRoleGrant struct {
		RoleID      uint64 `json:"roleID,string"`
		UserGroupID uint64 `json:"userGroupID,string"`
	}

	packageUserGroups interface {
		Create(ctx context.Context, new *types.UserGroup) (*types.UserGroup, error)
	}
)

// projectPackageUserGroups is what an install creates a project's user groups through
var projectPackageUserGroups = func() packageUserGroups {
	if DefaultUserGroup == nil {
		return nil
	}
	return DefaultUserGroup
}

func userGroupResource(id uint64) string {
	return types.UserGroupResourceType + "/" + strconv.FormatUint(id, 10)
}

// readPackageUserGroups reads the user groups of the project's chain: the
// groups themselves, without the people in them or their place in the
// organisation they came from
func readPackageUserGroups(ctx context.Context, s store.Storer, x *packageRead) ([]*types.UserGroup, error) {
	set, _, err := store.SearchUserGroups(ctx, s, types.UserGroupFilter{
		ProjectID: rootProjectID(ctx, s, x.project.ID),
		Deleted:   filter.StateExcluded,
		Archived:  filter.StateInclusive,
	})
	if err != nil {
		return nil, err
	}
	for _, g := range set {
		g.Config = nil
		x.userGroupIDs = append(x.userGroupIDs, g.ID)
	}
	return set, nil
}

// readPackageRoleGrants reads which of the project's roles its user groups give
func readPackageRoleGrants(ctx context.Context, s store.Storer, x *packageRead) (out []*packageRoleGrant, err error) {
	groups := make(map[string]uint64, len(x.userGroupIDs))
	for _, id := range x.userGroupIDs {
		groups[userGroupResource(id)] = id
	}
	if len(groups) == 0 {
		return nil, nil
	}

	for _, roleID := range x.roleIDs {
		mm, _, err := store.SearchRoleMembers(ctx, s, types.RoleMemberFilter{RoleID: roleID})
		if err != nil {
			return nil, err
		}
		for _, m := range mm {
			if id, ok := groups[m.Resource]; ok {
				out = append(out, &packageRoleGrant{RoleID: roleID, UserGroupID: id})
			}
		}
	}
	return
}

// attachPackageGroups gives the installed draft's chain the package's user
// groups, empty, and points the roles they give at them. A group the chain
// already has, by handle or by name, is the one used.
func (svc *project) attachPackageGroups(ctx context.Context, groups []*types.UserGroup, rev *types.Project) error {
	if len(groups) == 0 {
		return nil
	}

	rootID := rev.RootProjectID()
	have, _, err := store.SearchUserGroups(ctx, svc.store, types.UserGroupFilter{
		ProjectID: rootID,
		Deleted:   filter.StateExcluded,
		Archived:  filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	name := func(g *types.UserGroup) string {
		if g.Meta == nil {
			return ""
		}
		return strings.ToLower(strings.TrimSpace(g.Meta.Short))
	}
	var (
		byHandle = make(map[string]uint64, len(have))
		byName   = make(map[string]uint64, len(have))
	)
	for _, g := range have {
		if g.Handle != "" {
			byHandle[strings.ToLower(g.Handle)] = g.ID
		}
		if n := name(g); n != "" {
			byName[n] = g.ID
		}
	}

	// the package's group, as a role names it, to the group here
	here := make(map[string]string, len(groups))
	create := projectPackageUserGroups()
	for _, g := range groups {
		id, ok := byHandle[strings.ToLower(g.Handle)]
		if !ok || g.Handle == "" {
			id, ok = byName[name(g)]
		}
		if !ok {
			cp := &types.UserGroup{ProjectID: rootID, TenantID: rev.TenantID, ArchivedAt: g.ArchivedAt}
			if g.Meta != nil {
				cp.Meta = g.Meta.Clone()
			}
			if cp.Handle, err = freeUserGroupHandle(ctx, svc.store, g.Handle); err != nil {
				return err
			}
			if create != nil {
				made, err := create.Create(ctx, cp)
				if err != nil {
					return err
				}
				cp = made
			} else {
				cp.ID, cp.CreatedAt = nextID(), *now()
				if err = store.CreateUserGroup(ctx, svc.store, cp); err != nil {
					return err
				}
			}
			id = cp.ID
			if cp.Handle != "" {
				byHandle[strings.ToLower(cp.Handle)] = id
			}
			if n := name(cp); n != "" {
				byName[n] = id
			}
		}
		here[userGroupResource(g.ID)] = userGroupResource(id)
	}

	roles, _, err := store.SearchRoles(ctx, svc.store, types.RoleFilter{ProjectID: rev.ID, Deleted: filter.StateExcluded, Archived: filter.StateInclusive})
	if err != nil {
		return err
	}
	for _, r := range roles {
		mm, _, err := store.SearchRoleMembers(ctx, svc.store, types.RoleMemberFilter{RoleID: r.ID})
		if err != nil {
			return err
		}
		for _, m := range mm {
			to, ok := here[m.Resource]
			if !ok || to == m.Resource {
				continue
			}
			if err = store.DeleteRoleMember(ctx, svc.store, m); err != nil {
				return err
			}
			if err = store.CreateRoleMember(ctx, svc.store, &types.RoleMember{RoleID: r.ID, Resource: to}); err != nil {
				return err
			}
		}
	}
	return nil
}

// freeUserGroupHandle is the handle, or the handle with the first number that
// makes it one no user group of this instance has
func freeUserGroupHandle(ctx context.Context, s store.Storer, handle string) (string, error) {
	if handle == "" {
		return "", nil
	}
	for i := 1; ; i++ {
		try := handle
		if i > 1 {
			try = handle + "-" + strconv.Itoa(i)
		}
		g, err := store.LookupUserGroupByHandle(ctx, s, try)
		if packageNotFound(err) || (err == nil && g.DeletedAt != nil) {
			return try, nil
		} else if err != nil {
			return "", err
		}
	}
}
