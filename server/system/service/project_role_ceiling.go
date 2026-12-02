package service

import (
	"context"
	"sort"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/system/types"
)

// projectRoleCeiling refuses giving, inside project version p, any capability
// of m the caller does not hold there themselves, except those already in
// had: a role is widened or given only by someone who holds what it grants.
// A bypass holder and the project's owners are not held to it: an owner
// appoints the roles whose duties are kept apart from theirs, the Data
// Protection Officer's among them
func (svc *project) projectRoleCeiling(ctx context.Context, p *types.Project, role types.ProjectMemberRole, m, had types.ProjectRoleMatrix) error {
	acc, err := svc.callerAccess(ctx, p)
	if err != nil {
		return err
	}

	if acc.Full {
		return nil
	}

	if owner, err := svc.callerOwns(ctx, p); err != nil || owner {
		return err
	}

	areas := make([]string, 0, len(m))
	for area := range m {
		areas = append(areas, area)
	}
	sort.Strings(areas)

	for _, area := range areas {
		for _, c := range m[area] {
			if had != nil && had.Allows(area, c) {
				continue
			}

			if !acc.Can(area, c) {
				return errors.Unauthorized(
					"refused: the %s role would give %q on %s, and you do not hold it in this project yourself; a project role can be widened or given only by someone who holds what it grants. Nothing was changed",
					role, c, area,
				)
			}
		}
	}

	return nil
}

// callerOwns is whether the caller holds the project-owner role on p's chain
func (svc *project) callerOwns(ctx context.Context, p *types.Project) (bool, error) {
	root, err := chainRoot(ctx, svc.store, p)
	if err != nil {
		return false, err
	}

	rows, err := projectMemberRows(ctx, svc.store, root.ID, a.GetIdentityFromContext(ctx).Identity())
	if err != nil {
		return false, err
	}

	for _, r := range rows {
		if r.Role == types.ProjectMemberRoleProjectOwner {
			return true, nil
		}
	}

	return false, nil
}
